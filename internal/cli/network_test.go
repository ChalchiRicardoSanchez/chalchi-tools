package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ChalchiRicardoSanchez/chalchi-tools/internal/network"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func fakeNetwork() network.Engine {
	return network.Engine{
		Interfaces: func() ([]net.Interface, error) {
			return []net.Interface{
				{Index: 4, Name: "if4", Flags: net.FlagUp | net.FlagRunning},
				{Index: 1, Name: "lo0", Flags: net.FlagUp | net.FlagLoopback},
			}, nil
		},
		Addresses: func(i net.Interface) ([]net.Addr, error) {
			if i.Index == 1 {
				return []net.Addr{&net.IPAddr{IP: net.ParseIP("::1")}}, nil
			}
			return []net.Addr{&net.IPNet{IP: net.ParseIP("10.0.0.42"), Mask: net.CIDRMask(24, 32)}}, nil
		},
		Routes:    func(context.Context) ([]network.Candidate, error) { return []network.Candidate{{Index: 4}}, nil },
		Transport: transportFunc(func(*http.Request) (*http.Response, error) { return publicResponse(), nil }),
	}
}

func publicResponse() *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("8.8.8.8"))}
}

func networkRun(ctx context.Context, e network.Engine, args ...string) (int, string, string) {
	var out, diag bytes.Buffer
	status := run(ctx, append([]string{"network"}, args...), &out, &diag, e)
	return status, out.String(), diag.String()
}

func TestNoOutbound(t *testing.T) {
	isolated(t)
	e := fakeNetwork()
	calls := 0
	e.Transport = transportFunc(func(*http.Request) (*http.Response, error) { calls++; return nil, errors.New("unexpected call") })
	for _, a := range [][]string{
		nil, {"ip"},
		{"ip", "--local"},
		{"ip", "--public=false"},
		{"ip", "--all=false"},
		{"interfaces"},
		{"ip", "--interface", "lo0"},
		{"ip", "--local", "--interface", "if4"},
		{"ip", "--public", "--help", "--json", "--config", "bad"},
	} {
		if status, out, diag := networkRun(t.Context(), e, a...); status != 0 || out == "" || diag != "" {
			t.Errorf("%q: %d %q %q", a, status, out, diag)
		}
	}
	for _, a := range [][]string{
		{"ip", "--public", "--local"},
		{"ip", "--all", "--local"},
		{"ip", "--public", "--all"},
		{"ip", "--all", "--interface", "if4"},
		{"ip", "--public", "--interface", "if4"},
		{"ip", "--interface="},
		{"ip", "--interface", "   "},
		{"interfaces", "--public"},
		{"ip", "--timeout", "2s", "--all"},
		{"ip", "--public", "extra"},
		{"ip", "--public", "--provider", "test"},
		{"ip", "--public", "--config="},
		{"ip", "--public", "--unknown"},
	} {
		if status, out, diag := networkRun(t.Context(), e, a...); status != 2 || out != "" || !strings.Contains(diag, "Invalid arguments") {
			t.Errorf("%q: %d %q %q", a, status, out, diag)
		}
	}
	if status, _, _ := networkRun(t.Context(), e, "ip", "--all", "--config", "missing"); status != 1 {
		t.Fatal(status)
	}
	if err := os.WriteFile("bad.yaml", []byte("version: 1\nnetwork: {public_ip_provider: http://invalid}"), 0600); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := networkRun(t.Context(), e, "ip", "--public", "--config", "bad.yaml"); status != 2 {
		t.Fatal(status)
	}
	if calls != 0 {
		t.Fatal("unexpected outbound requests", calls)
	}
}

func TestNetworkContract(t *testing.T) {
	isolated(t)
	e := fakeNetwork()
	const local = `{"schema_version":1,"status":"ok","command":"network.ip","local":{"interfaces":[{"name":"if4","index":4,"up":true,"running":true,"loopback":false,"point_to_point":false,"addresses":[{"address":"10.0.0.42","prefix_length":24,"family":"ipv4","scope":"private"}]}],"routes":{"ipv4":{"status":"resolved","interfaces":["if4"],"scoped_interfaces":[]},"ipv6":{"status":"none","interfaces":[],"scoped_interfaces":[]}}}}`
	const public = `{"schema_version":1,"status":"ok","command":"network.ip","public":{"address":"8.8.8.8","family":"ipv4"}}`
	for _, lang := range []string{"en", "es"} {
		for _, tc := range []struct {
			args   []string
			status int
			want   string
		}{
			{[]string{"ip"}, 0, local},
			{[]string{"ip", "--local"}, 0, local},
			{[]string{"ip", "--public"}, 0, public},
			{[]string{"ip", "--interface", "missing"}, 1, `{"schema_version":1,"status":"error","command":"network.ip","code":"interface_not_found"}`},
			{[]string{"ip", "--public", "--local"}, 2, `{"schema_version":1,"status":"error","code":"invalid_arguments"}`},
		} {
			status, out, diag := networkRun(t.Context(), e, append(tc.args, "--json", "--lang", lang)...)
			if status != tc.status || out != tc.want+"\n" || (diag == "") != (status == 0) {
				t.Errorf("%s %q: %d %q %q", lang, tc.args, status, out, diag)
			}
		}
		for _, tc := range []struct {
			args   []string
			en, es string
		}{
			{[]string{}, "Network utilities", "Utilidades de red"},
			{[]string{"ip", "--help"}, "Only --public", "Solo --public"},
			{[]string{"ip"}, "Local IP addresses", "Direcciones IP locales"},
			{[]string{"ip", "--all"}, "Public IP", "IP pública"},
			{[]string{"interfaces"}, "Network interfaces", "Interfaces de red"},
		} {
			status, out, diag := networkRun(t.Context(), e, append(tc.args, "--lang", lang)...)
			want := tc.en
			if lang == "es" {
				want = tc.es
			}
			if status != 0 || diag != "" || !strings.Contains(out, want) {
				t.Errorf("%v: %d %q %q", tc.args, status, out, diag)
			}
		}
	}
}

func TestNetworkResultsAndPrivacy(t *testing.T) {
	isolated(t)
	secret := errors.New("https://user:password@proxy.invalid 192.0.2.50\x1b")
	for _, tc := range []struct {
		localFail, publicFail bool
		status                int
		state                 string
		count                 int
	}{
		{false, false, 0, "ok", 0}, {true, false, 1, "partial", 1}, {false, true, 1, "partial", 1}, {true, true, 1, "error", 2},
	} {
		e := fakeNetwork()
		calls := 0
		if tc.localFail {
			e.Interfaces = func() ([]net.Interface, error) { return nil, secret }
		}
		e.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
			calls++
			if tc.publicFail {
				return nil, secret
			}
			return publicResponse(), nil
		})
		status, out, diag := networkRun(t.Context(), e, "ip", "--all", "--json", "--lang", "es", "--log-level", "debug")
		var result networkResponse
		if err := json.Unmarshal([]byte(out), &result); err != nil {
			t.Fatal(err)
		}
		if status != tc.status || result.Status != tc.state || len(result.Errors) != tc.count || calls != 1 || (result.Local == nil) != tc.localFail || (result.Public == nil) != tc.publicFail {
			t.Fatal(tc, status, out, diag)
		}
		if result.Local != nil && len(result.Local.Interfaces) != 2 {
			t.Fatal("incomplete inventory")
		}
		if tc.localFail && !strings.Contains(diag, "enumerar") || tc.publicFail && !strings.Contains(diag, "Falló") {
			t.Fatal(diag)
		}
		if tc.count == 2 && result.Code != network.NetworkFailed {
			t.Fatal(result.Code)
		}
		if (status == 0) != (diag == "{\"level\":\"DEBUG\",\"msg\":\"command_completed\"}\n") {
			t.Fatal(diag)
		}
		for _, s := range []string{"password", "proxy.invalid", "192.0.2.50", "\x1b", "https://"} {
			if strings.Contains(out+diag, s) {
				t.Fatal("sensitive value leaked")
			}
		}
		for _, s := range []string{"if4", "10.0.0.42", "8.8.8.8", "lo0"} {
			if strings.Contains(diag, s) {
				t.Fatal("network data in diagnostic")
			}
		}
	}
	e := fakeNetwork()
	e.Interfaces = func() ([]net.Interface, error) {
		return []net.Interface{{Name: "bad\x1b[31m\nname", Index: 4, Flags: net.FlagUp}}, nil
	}
	e.Addresses = func(net.Interface) ([]net.Addr, error) { return nil, secret }
	status, out, diag := networkRun(t.Context(), e, "interfaces")
	if status != 1 || strings.Contains(out+diag, "\x1b") || strings.Contains(out+diag, "password") || strings.Contains(diag, "name") || !strings.Contains(out, "\\nname") {
		t.Fatal("unsafe interface rendering")
	}
}

func TestNetworkSelectionAndSignals(t *testing.T) {
	isolated(t)
	if err := os.WriteFile("settings", []byte("version: 1\ngeneral: {language: es}\nnetwork: {timeout: 2s, public_ip_provider: https://api.ipify.org}"), 0400); err != nil {
		t.Fatal(err)
	}
	e := network.Engine{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		deadline, ok := r.Context().Deadline()
		if !ok || time.Until(deadline) > 2*time.Second || r.URL.String() != network.IPv4Provider {
			t.Fatal("wrong configuration")
		}
		return publicResponse(), nil
	})}
	t.Setenv("CHALCHI_LANG", "es")
	if status, out, diag := networkRun(t.Context(), e, "ip", "--public", "--config", "settings"); status != 0 || !strings.Contains(out, "IP pública") || diag != "" {
		t.Fatal(status, out, diag)
	}
	for _, tc := range []struct {
		cause  error
		status int
		code   string
	}{{context.Canceled, 130, "interrupted"}, {ErrTerminated, 143, "terminated"}} {
		ctx, cancel := context.WithCancelCause(t.Context())
		e := fakeNetwork()
		e.Transport = transportFunc(func(*http.Request) (*http.Response, error) { cancel(tc.cause); return publicResponse(), nil })
		status, out, diag := networkRun(ctx, e, "ip", "--all", "--json")
		if status != tc.status || out != `{"schema_version":1,"status":"error","code":"`+tc.code+`"}`+"\n" || diag == "" {
			t.Fatal(status, out, diag)
		}
	}
	if exit, code := failure(errors.New("unknown")); exit != 1 || code != "operation_failed" {
		t.Fatal(exit, code)
	}
}

func TestNetworkOutputBoundaries(t *testing.T) {
	isolated(t)
	e := fakeNetwork()
	for _, jsonMode := range []string{"--json", "--json=false"} {
		var diag bytes.Buffer
		status := run(t.Context(), []string{"network", "ip", "--all", jsonMode}, brokenWriter{}, &diag, e)
		if status != 1 || diag.String() != "Could not write the result.\n" {
			t.Fatal(status, diag.String())
		}
	}
	e.Transport = transportFunc(func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded })
	status, out, diag := networkRun(t.Context(), e, "ip", "--public", "--json")
	if status != 1 || out != `{"schema_version":1,"status":"error","command":"network.ip","code":"public_ip_timeout"}`+"\n" || !strings.Contains(diag, "timed out") {
		t.Fatal(status, out, diag)
	}
	e.Interfaces = func() ([]net.Interface, error) { return nil, nil }
	if status, out, _ := networkRun(t.Context(), e, "interfaces", "--json"); status != 0 || !strings.Contains(out, `"interfaces":[]`) {
		t.Fatal(status, out)
	}
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 0 {
		t.Fatal("unexpected persistence")
	}
}

func TestAddressDiagnostics(t *testing.T) {
	isolated(t)
	e := fakeNetwork()
	original := e.Addresses
	e.Addresses = func(i net.Interface) ([]net.Addr, error) {
		if i.Index == 1 {
			return nil, errors.New("private address read failure")
		}
		return original(i)
	}
	for _, tc := range []struct{ lang, label, diag string }{
		{"en", "Addresses unavailable", "Could not read all interface addresses."},
		{"es", "Direcciones no disponibles", "No se pudieron leer todas las direcciones de interfaz."},
	} {
		status, out, diag := networkRun(t.Context(), e, "interfaces", "--lang", tc.lang)
		if status != 1 || diag != tc.diag+"\n" || strings.Contains(out, tc.diag) || strings.Contains(out, "private address read failure") ||
			strings.Count(out, tc.label) != 1 || !strings.Contains(out, "\n  "+tc.label+"\nif4") || !strings.Contains(out, "10.0.0.42/24") {
			t.Errorf("%s: expected one stderr diagnostic, a local availability label and the good address", tc.lang)
		}
		status, out, diag = networkRun(t.Context(), e, "interfaces", "--lang", tc.lang, "--json")
		var v networkResponse
		if err := json.Unmarshal([]byte(out), &v); err != nil {
			t.Fatal(err)
		}
		if status != 1 || diag != tc.diag+"\n" || v.Status != "partial" || v.Local == nil || len(v.Local.Interfaces) != 2 ||
			v.Local.Interfaces[0].AddressError != network.AddressesFailed || len(v.Errors) != 1 ||
			v.Errors[0] != (network.Failure{Operation: "local", Code: network.AddressesFailed}) {
			t.Fatal("changed partial JSON contract")
		}
		multiple := e
		multiple.Addresses = func(net.Interface) ([]net.Addr, error) {
			return nil, errors.New("private address read failure")
		}
		status, out, diag = networkRun(t.Context(), multiple, "interfaces", "--lang", tc.lang)
		if status != 1 || diag != tc.diag+"\n" || strings.Count(out, tc.label) != 2 || strings.Contains(out, tc.diag) {
			t.Errorf("%s: expected two labels and one address diagnostic", tc.lang)
		}
	}
}

func TestProxyAuthenticationAndRedaction(t *testing.T) {
	isolated(t)
	var connects, dials atomic.Int32
	proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connects.Add(1)
		want := "Basic " + base64.StdEncoding.EncodeToString([]byte("test-user:private-password"))
		if r.Method != http.MethodConnect || r.Host != "api64.ipify.org:443" || r.Header.Get("Proxy-Authorization") != want {
			t.Error("unexpected proxy CONNECT")
		}
		w.Header().Set("Proxy-Authenticate", `Basic realm="private-realm"`)
		w.WriteHeader(http.StatusProxyAuthRequired)
		io.WriteString(w, "private response")
	}))
	proxy.Config.ErrorLog = log.New(io.Discard, "", 0)
	proxy.StartTLS()
	defer proxy.Close()
	u, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal("invalid test proxy")
	}
	u.User = url.UserPassword("test-user", "private-password")
	tr := proxy.Client().Transport.(*http.Transport)
	tr.Proxy = http.ProxyURL(u)
	tr.DialContext = func(ctx context.Context, _, addr string) (net.Conn, error) {
		dials.Add(1)
		if addr != proxy.Listener.Addr().String() {
			return nil, errors.New("unexpected dial target")
		}
		return (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	}
	e := fakeNetwork()
	e.Transport = tr
	status, out, diag := networkRun(t.Context(), e, "ip", "--public", "--json", "--log-level", "debug")
	if dials.Load() != 1 || connects.Load() != 1 {
		t.Fatal("expected a single HTTPS proxy attempt and no direct fallback")
	}
	if status != 1 || out != `{"schema_version":1,"status":"error","command":"network.ip","code":"public_ip_request_failed"}`+"\n" ||
		diag != "Public IP request failed.\n" {
		t.Fatal("proxy rejection must produce only the fixed error and diagnostic")
	}

	// A failed proxy TLS handshake must stop before sending credentials.
	badTLS := tr.Clone()
	badTLS.TLSClientConfig.ServerName = "private-name.invalid"
	e.Transport = badTLS
	status, out, diag = networkRun(t.Context(), e, "ip", "--public", "--json", "--log-level", "debug")
	if dials.Load() != 2 || connects.Load() != 1 {
		t.Fatal("unexpected CONNECT or fallback after proxy TLS failure")
	}
	if status != 1 || out != `{"schema_version":1,"status":"error","command":"network.ip","code":"public_ip_tls_error"}`+"\n" ||
		diag != "TLS connection failed during public IP lookup.\n" {
		t.Fatal("TLS failure must produce only the fixed error and diagnostic")
	}
}

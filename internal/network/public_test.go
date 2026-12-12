package network

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const good4 = "8.8.8.8"
const good6 = "2001:4860:4860::8888"

func TestPublicParser(t *testing.T) {
	for _, tc := range []struct {
		provider, body, want string
		code                 Code
	}{
		{IPv4Provider, " \r\n" + good4 + "\t", good4, ""},
		{IPv6Provider, "2001:4860:4860:0:0:0:0:8888", good6, ""},
		{DualProvider, good6, good6, ""},
		{DualProvider, good4 + strings.Repeat(" ", 128-len(good4)), good4, ""},
		{DualProvider, good4 + strings.Repeat(" ", 129-len(good4)), "", TooLarge},
		{IPv4Provider, good6, "", InvalidResponse},
		{IPv6Provider, good4, "", InvalidResponse},
		{"https://invalid.example", good4, "", InvalidResponse},
	} {
		p, code := parsePublic([]byte(tc.body), tc.provider)
		if code != tc.code || (p == nil) != (tc.want == "") || p != nil && p.Address != tc.want {
			t.Errorf("case %+v: %v %s", tc, p, code)
		}
	}
	for _, body := range []string{"", " ", "garbage", "<html>", "{\"ip\":\"8.8.8.8\"}", good4 + "\n" + good6, good4 + "/32", good4 + ":80", good4 + "\x00", good6 + "%en1", "::ffff:" + good4, "::ffff:808:808", "::ffff:127.0.0.1", "::ffff:100.64.0.1", "::ffff:192.0.2.1", "08.8.8.8", "\x1b" + good4} {
		for _, provider := range []string{DualProvider, IPv4Provider, IPv6Provider} {
			if p, c := parsePublic([]byte(body), provider); p != nil || c != InvalidResponse {
				t.Errorf("accepted %q", body)
			}
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error { b.closed = true; return nil }

func publicOptions() Options {
	return Options{Public: true, Provider: DualProvider, Timeout: time.Second}
}

func TestPublicTransport(t *testing.T) {
	for _, tc := range []struct {
		status         int
		body, encoding string
		length         int64
		code           Code
	}{
		{200, good4, "", -1, ""},
		{200, good6, "identity", -1, ""},
		{301, good4, "", -1, Redirect},
		{307, good4, "", -1, Redirect},
		{204, "", "", 0, HTTPFailed},
		{403, "", "", 0, HTTPFailed},
		{503, "", "", 0, HTTPFailed},
		{200, good4, "gzip", -1, InvalidResponse},
		{200, good4, "br", -1, InvalidResponse},
		{200, "bad", "", -1, InvalidResponse},
		{200, good4, "", 129, TooLarge},
		{200, strings.Repeat("x", 1024), "", -1, TooLarge},
	} {
		calls := 0
		reader := strings.NewReader(tc.body)
		body := &trackedBody{Reader: reader}
		e := Engine{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			calls++
			_, deadline := r.Context().Deadline()
			if r.Method != "GET" || r.URL.String() != DualProvider || r.Header.Get("Accept-Encoding") != "identity" || r.Header.Get("Accept") != "text/plain" || !deadline || r.Body != nil {
				t.Fatal("unexpected request")
			}
			h := http.Header{"Location": {"https://unapproved.invalid"}}
			if tc.encoding != "" {
				h.Set("Content-Encoding", tc.encoding)
			}
			return &http.Response{StatusCode: tc.status, Body: body, Header: h, ContentLength: tc.length}, nil
		})}
		p, code := e.public(t.Context(), publicOptions())
		if calls != 1 || !body.closed || len(tc.body)-reader.Len() > 129 || code != tc.code || (p == nil) != (tc.code != "") {
			t.Errorf("%+v: calls=%d closed=%t code=%s", tc, calls, body.closed, code)
		}
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, syntheticError }

func TestPublicFailures(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code Code
	}{
		{fmt.Errorf("wrapped: %w", &tls.CertificateVerificationError{Err: syntheticError}), TLSFailed},
		{tls.RecordHeaderError{}, TLSFailed},
		{tls.AlertError(40), TLSFailed},
		{syntheticError, RequestFailed},
		{context.DeadlineExceeded, Timeout},
	} {
		calls := 0
		e := Engine{Transport: roundTrip(func(*http.Request) (*http.Response, error) { calls++; return nil, tc.err })}
		if p, c := e.public(t.Context(), publicOptions()); p != nil || c != tc.code || calls != 1 {
			t.Fatal(c, calls)
		}
	}
	body := &trackedBody{Reader: failingReader{}}
	e := Engine{Transport: roundTrip(func(*http.Request) (*http.Response, error) { return &http.Response{Body: body, StatusCode: 200}, nil })}
	if _, code := e.public(t.Context(), publicOptions()); code != RequestFailed || !body.closed {
		t.Fatal(code)
	}
	o := publicOptions()
	o.Provider += "?bad"
	e.Transport = roundTrip(func(*http.Request) (*http.Response, error) { t.Fatal("unauthorized"); return nil, nil })
	if _, c := e.public(t.Context(), o); c != RequestFailed {
		t.Fatal(c)
	}
}

func TestProxyPolicy(t *testing.T) {
	// Set all four variables before the first cached ProxyFromEnvironment call.
	t.Setenv("HTTPS_PROXY", "http://user:secret@proxy.invalid:3128")
	t.Setenv("NO_PROXY", "api6.ipify.org")
	t.Setenv("https_proxy", "")
	t.Setenv("no_proxy", "")
	tr := publicTransport()
	if tr.TLSClientConfig != nil || !tr.DisableCompression || !tr.DisableKeepAlives {
		t.Fatal("unsafe transport")
	}
	req, _ := http.NewRequest("GET", IPv6Provider, nil)
	if proxy, err := tr.Proxy(req); err != nil || proxy != nil {
		t.Fatal("NO_PROXY was ignored")
	}
	var targets []string
	tr.DialContext = func(_ context.Context, _, target string) (net.Conn, error) {
		targets = append(targets, target)
		return nil, syntheticError
	}
	e := Engine{Transport: tr}
	req, _ = http.NewRequest("GET", DualProvider, nil)
	if p, err := tr.Proxy(req); err != nil || p == nil || p.Host != "proxy.invalid:3128" {
		t.Fatal("missing proxy")
	}
	if p, c := e.public(t.Context(), publicOptions()); p != nil || c != RequestFailed || len(targets) != 1 || targets[0] != "proxy.invalid:3128" {
		t.Fatal("unexpected proxy dial sequence")
	}
	t.Setenv("HTTPS_PROXY", "http://%xx")
	if _, c := e.public(t.Context(), publicOptions()); c != RequestFailed || len(targets) != 1 {
		t.Fatal("invalid proxy was bypassed")
	}
}

func TestTimeoutAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := publicOptions()
		o.Timeout = 10 * time.Millisecond
		e := Engine{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			<-r.Context().Done()
			return nil, r.Context().Err()
		})}
		r, err := e.Inspect(t.Context(), o)
		if err != nil || len(r.Errors) != 1 || r.Errors[0].Code != Timeout {
			t.Fatal(err, r)
		}
		ctx, cancel := context.WithCancel(t.Context())
		e.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			cancel()
			<-r.Context().Done()
			return nil, r.Context().Err()
		})
		if r, err := e.Inspect(ctx, publicOptions()); !errors.Is(err, context.Canceled) || len(r.Errors) != 0 {
			t.Fatal(err, r)
		}
		ctx, cancel = context.WithCancel(t.Context())
		defer cancel()
		o.Local = true
		e.Interfaces = func() ([]net.Interface, error) { cancel(); return fixtures(), nil }
		e.Transport = roundTrip(func(*http.Request) (*http.Response, error) { t.Fatal("lookup after cancellation"); return nil, nil })
		if _, err = e.Inspect(ctx, o); err != context.Canceled {
			t.Fatal(err)
		}
	})
}

func FuzzPublicIP(f *testing.F) {
	for _, seed := range []string{good4, good6, "::ffff:8.8.8.8", "fe80::1%en0", "\xff", strings.Repeat(" ", 129)} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		p, c := parsePublic(b, DualProvider)
		if c != "" {
			if p != nil || (c != InvalidResponse && c != TooLarge) {
				t.Fatal("invalid failure")
			}
			return
		}
		ip, err := netip.ParseAddr(p.Address)
		if err != nil || len(b) > 128 || ip.Zone() != "" || ip.Is4In6() || ip.IsPrivate() || !ip.IsGlobalUnicast() || family(ip) != p.Family {
			t.Fatal("unsafe result")
		}
		again, code := parsePublic([]byte(p.Address), DualProvider)
		if code != "" || *again != *p {
			t.Fatal("unstable normalization")
		}
	})
}

type blockedReader struct{ ctx context.Context }

func (b blockedReader) Read([]byte) (int, error) {
	<-b.ctx.Done()
	return 0, b.ctx.Err()
}

func TestBodyDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		body := &trackedBody{}
		e := Engine{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
			body.Reader = blockedReader{req.Context()}
			return &http.Response{StatusCode: 200, Body: body}, nil
		})}
		start := time.Now()
		p, code := e.public(t.Context(), publicOptions())
		if p != nil || code != Timeout || !body.closed || time.Since(start) != time.Second {
			t.Fatal("body deadline/close failed")
		}
	})
}

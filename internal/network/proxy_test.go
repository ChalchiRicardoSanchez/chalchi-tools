package network

import (
	"context"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestProxySyntax(t *testing.T) {
	for i, raw := range []string{
		"proxy", "proxy.local:3128", "proxy-1.example.:65535/", "127.0.0.1:1",
		"[::1]", "[2001:db8::1]:8080/", "http://[fe80::1%25en0]:8080",
		"http://proxy.invalid", "HTTPS://proxy.invalid:443/", "socks5://proxy.invalid",
		"socks5h://[::1]:1080", "http://user@proxy.invalid/",
		"https://user:p%40ss%2F%23%3Fword@proxy.invalid:443", "user:pass@proxy.invalid:80",
	} {
		if !validProxy(raw) {
			t.Errorf("valid proxy case %d rejected", i)
		}
	}

	// Every rejected value goes through the production proxy hook too.
	// No failed parse may reach DNS, a proxy or a direct provider dial.
	tr := publicTransport()
	var calls atomic.Int32
	tr.DialContext = func(context.Context, string, string) (net.Conn, error) {
		calls.Add(1)
		return nil, syntheticError
	}
	t.Setenv("https_proxy", "other.invalid")
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	for i, raw := range []string{
		"http://proxy.invalid/path", "proxy.invalid:8080/path", "https://proxy.invalid//",
		"http://proxy.invalid/%2F", "proxy.invalid?", "proxy.invalid/?query", "proxy.invalid#", "proxy.invalid/#fragment",
		"ftp://proxy.invalid", "socks4://proxy.invalid", "//proxy.invalid", "http:/proxy.invalid",
		"http://", "http://:80", "http://user:pass@", "proxy.invalid:", "proxy.invalid:0", "proxy.invalid:65536",
		"proxy.invalid:+80", "proxy.invalid:-1", "proxy.invalid:12x", "proxy.invalid:80:81", "proxy.invalid: 80",
		"[::1", "::1", "2001:db8::1:80", "[proxy.invalid]:80", "[127.0.0.1]", "[::1]:", "[::1%25bad%20zone]",
		"999.1.2.3", "127.1", "0177.0.0.1", "0x7f000001", "12345", "host_name", "host..invalid", ".host", "-host", "host-",
		strings.Repeat("a", 64) + ".invalid", strings.Repeat("host.", 51) + "invalid",
		" proxy.invalid", "proxy.invalid\n", "proxy.invalid\\path", "proxy.invalid%xx",
		"http://@proxy.invalid", "http://user:p@ss@proxy.invalid", "http://user:%zz@proxy.invalid",
		"http://user%3Apass@proxy.invalid", "http://user:%0D%0A@proxy.invalid", "http://user:%FF@proxy.invalid",
	} {
		t.Setenv("HTTPS_PROXY", raw)
		if validProxy(raw) {
			t.Errorf("invalid proxy case %d accepted", i)
		}
		result, code := (Engine{Transport: tr}).public(t.Context(), publicOptions())
		if result != nil || code != RequestFailed || calls.Load() != 0 {
			t.Fatalf("invalid proxy case %d did not fail before dialing", i)
		}
	}
}

// Go snapshots proxy variables on first use. Each scenario gets a fresh
// process and a dialer that cannot resolve or connect to any real address.
func TestProxyEnvironment(t *testing.T) {
	if want := os.Getenv("CHALCHI_TEST_PROXY_TARGET"); want != "" {
		tr := publicTransport()
		var calls atomic.Int32
		tr.DialContext = func(_ context.Context, _, target string) (net.Conn, error) {
			calls.Add(1)
			if target != want {
				t.Error("unexpected dial target")
			}
			return nil, syntheticError
		}
		result, code := (Engine{Transport: tr}).public(t.Context(), publicOptions())
		count := int32(1)
		if want == "reject" {
			count = 0
		}
		if result != nil || code != RequestFailed || calls.Load() != count {
			t.Fatalf("got %d dial attempts, want %d, code %q", calls.Load(), count, code)
		}
		return
	}
	for _, tc := range []struct {
		name, want string
		env        []string
	}{
		{"unset", "api64.ipify.org:443", nil},
		{"upper", "proxy.invalid:3128", []string{"HTTPS_PROXY=http://proxy.invalid:3128"}},
		{"lower", "proxy.invalid:3128", []string{"https_proxy=proxy.invalid:3128/"}},
		{"empty_upper", "proxy.invalid:443", []string{"HTTPS_PROXY=", "https_proxy=https://user:p%40ss@proxy.invalid/"}},
		{"ipv6", "[::1]:1080", []string{"HTTPS_PROXY=socks5h://[::1]"}},
		{"bare_ipv6", "[::1]:3128", []string{"HTTPS_PROXY=[::1]:3128"}},
		{"socks5", "proxy.invalid:1080", []string{"HTTPS_PROXY=socks5://proxy.invalid"}},
		{"precedence", "upper.invalid:80", []string{"HTTPS_PROXY=upper.invalid", "https_proxy=lower.invalid", "NO_PROXY=unrelated.invalid", "no_proxy=*"}},
		{"excluded", "api64.ipify.org:443", []string{"HTTPS_PROXY=proxy.invalid", "NO_PROXY=.ipify.org"}},
		{"excluded_lower", "api64.ipify.org:443", []string{"https_proxy=proxy.invalid", "no_proxy=api64.ipify.org:443"}},
		{"wildcard", "api64.ipify.org:443", []string{"HTTPS_PROXY=proxy.invalid", "NO_PROXY=*"}},
		{"bad_suffix", "reject", []string{"HTTPS_PROXY=http://user:pass@proxy.invalid:3128/ignored?fixture=1#note"}},
		{"bad_bare_suffix", "reject", []string{"https_proxy=proxy.invalid:3128/ignored?fixture=1#note"}},
		{"invalid_encoding", "reject", []string{"HTTPS_PROXY=http://%xx"}},
		{"invalid_port", "reject", []string{"HTTPS_PROXY=proxy.invalid:65536"}},
		{"invalid_upper", "reject", []string{"HTTPS_PROXY=proxy.invalid?", "https_proxy=lower.invalid"}},
		{"invalid_before_exclusions", "reject", []string{"HTTPS_PROXY=proxy.invalid#", "NO_PROXY=*"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProxyEnvironment$")
			cmd.Env = append(tc.env, "CHALCHI_TEST_PROXY_TARGET="+tc.want, "GORACE=atexit_sleep_ms=0", "HOME="+t.TempDir())
			if testing.CoverMode() != "" {
				cmd.Env = append(cmd.Env, "GOCOVERDIR="+t.TempDir())
			}
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, output)
			}
		})
	}
}

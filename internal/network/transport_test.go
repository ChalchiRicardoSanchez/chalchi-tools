package network

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"testing"
	"testing/synctest"
	"time"
)

// Keep the real HTTP transport and its TLS verification. Dial only this
// fixture's loopback address, regardless of the URL or host proxy environment.
func loopbackTransport(addr string) *http.Transport {
	tr := publicTransport()
	tr.Proxy = nil
	tr.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	}
	return tr
}

func TestTCPHandshakeFailures(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply []byte
	}{
		{"invalid_record", []byte("HTTP/1.1 400 Invalid TLS\r\n\r\n")},
		{"handshake_failure", []byte{21, 3, 3, 0, 2, 2, 40}},
		{"protocol_version", []byte{21, 3, 3, 0, 2, 2, 70}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ln, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			done := make(chan error, 1)
			go func() { done <- replyToClientHello(ln, tc.reply) }()
			e := Engine{Transport: loopbackTransport(ln.Addr().String())}
			o := publicOptions()
			o.Timeout = 5 * time.Second
			p, code := e.public(t.Context(), o)
			ln.Close()
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if p != nil || code != TLSFailed {
				t.Fatalf("got %q, want %q", code, TLSFailed)
			}
		})
	}
}

func replyToClientHello(ln net.Listener, reply []byte) error {
	conn, err := ln.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	var record [5]byte
	if _, err := io.ReadFull(conn, record[:]); err != nil {
		return err
	}
	if record[0] != 22 {
		return errors.New("expected TLS handshake")
	}
	if _, err := io.CopyN(io.Discard, conn, int64(binary.BigEndian.Uint16(record[3:]))); err != nil {
		return err
	}
	_, err = conn.Write(reply)
	return err
}

func TestTLSVerification(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.TLS = &tls.Config{MaxVersion: tls.VersionTLS12}
	srv.StartTLS()
	defer srv.Close()
	for _, tc := range []struct {
		name  string
		trust bool
		host  string
		min   uint16
		want  Code
	}{
		{"untrusted_certificate", false, "example.com", tls.VersionTLS12, TLSFailed},
		{"hostname_mismatch", true, "wrong.invalid", tls.VersionTLS12, TLSFailed},
		{"incompatible_versions", true, "example.com", tls.VersionTLS13, TLSFailed},
		{"http_after_valid_handshake", true, "example.com", tls.VersionTLS12, HTTPFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			roots := x509.NewCertPool()
			if tc.trust {
				roots.AddCert(srv.Certificate())
			}
			tr := loopbackTransport(srv.Listener.Addr().String())
			tr.TLSClientConfig = &tls.Config{RootCAs: roots, ServerName: tc.host, MinVersion: tc.min}
			o := publicOptions()
			o.Timeout = 5 * time.Second
			p, code := (Engine{Transport: tr}).public(t.Context(), o)
			if p != nil || code != tc.want {
				t.Fatalf("got %q, want %q", code, tc.want)
			}
		})
	}
}

func TestTransportWaits(t *testing.T) {
	// A transport can report a failed handshake and a deadline together.
	// Exercise this ordering even if real cancellation returns before the hook.
	e := Engine{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		trace := httptrace.ContextClientTrace(req.Context())
		if trace == nil || trace.TLSHandshakeDone == nil {
			t.Fatal("missing handshake observer")
		}
		trace.TLSHandshakeDone(tls.ConnectionState{}, context.DeadlineExceeded)
		return nil, context.DeadlineExceeded
	})}
	if p, code := e.public(t.Context(), publicOptions()); p != nil || code != Timeout {
		t.Fatal("handshake evidence overrode deadline")
	}
	for _, stage := range []string{"handshake", "headers", "body"} {
		for _, action := range []string{"cancel", "timeout"} {
			t.Run(stage+"/"+action, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					checkTransportWait(t, stage, action)
				})
			})
		}
	}
}

// The in-memory HTTPS server and virtual clock let the real HTTP transport
// block at a known stage without relying on scheduler timing or DNS.
func checkTransportWait(t *testing.T, stage, action string) {
	release := make(chan struct{})
	defer close(release)
	reached := make(chan struct{})
	srv := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if stage == "body" {
			w.Header().Set("Content-Length", "7")
			io.WriteString(w, "8")
			w.(http.Flusher).Flush()
		}
		close(reached)
		<-release
	}))
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	if stage == "handshake" {
		srv.TLS = &tls.Config{GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
			close(reached)
			<-release
			return nil, syntheticError
		}}
	}
	tr := srv.Client().Transport.(*http.Transport)
	tr.TLSClientConfig = &tls.Config{RootCAs: tr.TLSClientConfig.RootCAs, ServerName: "example.com"}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	start := time.Now()
	o := publicOptions()
	var result Result
	var err error
	done := make(chan struct{})
	go func() {
		defer close(done)
		result, err = (Engine{Transport: tr}).Inspect(ctx, o)
	}()
	synctest.Wait()
	select {
	case <-reached:
	default:
		t.Fatal("transport did not reach expected wait")
	}
	if action == "cancel" {
		cancel()
	}
	<-done
	if result.Public != nil || result.Local != nil {
		t.Fatal("unexpected data")
	}
	if action == "cancel" {
		if !errors.Is(err, context.Canceled) || len(result.Errors) != 0 || time.Since(start) != 0 {
			t.Fatal("parent cancellation lost precedence")
		}
	} else if err != nil || len(result.Errors) != 1 || result.Errors[0].Code != Timeout || time.Since(start) != o.Timeout {
		t.Fatal("deadline lost precedence")
	}
}

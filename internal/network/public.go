package network

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"strings"
	"sync/atomic"
)

const maxBody = 128

func publicTransport() *http.Transport {
	return &http.Transport{
		Proxy:                  environmentProxy,
		DisableKeepAlives:      true,
		DisableCompression:     true,
		MaxResponseHeaderBytes: 32 << 10,
	}
}

func (e Engine) public(parent context.Context, o Options) (*Public, Code) {
	if !ValidProvider(o.Provider) || o.Timeout <= 0 {
		return nil, RequestFailed
	}
	ctx, cancel := context.WithTimeout(parent, o.Timeout)
	defer cancel()
	// TCP alerts can have unexported error types. Keep only per-request
	// handshake evidence. Trace callbacks may outlive RoundTrip on cancellation.
	var handshakeFailed atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err != nil {
				handshakeFailed.Store(true)
			}
		},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.Provider, nil)
	if err != nil {
		return nil, RequestFailed
	}
	req.Header.Set("Accept", "text/plain")
	req.Header.Set("Accept-Encoding", "identity")
	transport := e.Transport
	if transport == nil {
		transport = publicTransport()
	}
	if ctx.Err() != nil {
		return nil, Timeout
	}
	// A single RoundTrip cannot follow redirects or store cookies.
	resp, err := transport.RoundTrip(req)
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}
	if err != nil || ctx.Err() != nil {
		return nil, transportCode(ctx, err, handshakeFailed.Load())
	}
	if resp == nil || resp.Body == nil {
		return nil, InvalidResponse
	}
	switch {
	case resp.StatusCode >= 300 && resp.StatusCode < 400:
		return nil, Redirect
	case resp.StatusCode != http.StatusOK:
		return nil, HTTPFailed
	case resp.Uncompressed:
		return nil, InvalidResponse
	case resp.ContentLength > maxBody:
		return nil, TooLarge
	}
	for _, enc := range resp.Header.Values("Content-Encoding") {
		if !strings.EqualFold(enc, "identity") {
			return nil, InvalidResponse
		}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || ctx.Err() != nil {
		return nil, transportCode(ctx, err, false)
	}
	return parsePublic(body, o.Provider)
}

func transportCode(ctx context.Context, err error, handshakeFailed bool) Code {
	var timeout net.Error
	var cert *tls.CertificateVerificationError
	var record tls.RecordHeaderError
	var alert tls.AlertError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, context.DeadlineExceeded), errors.As(err, &timeout) && timeout.Timeout():
		return Timeout
	case handshakeFailed, errors.As(err, &cert), errors.As(err, &record), errors.As(err, &alert):
		return TLSFailed
	default:
		return RequestFailed
	}
}

func parsePublic(body []byte, provider string) (*Public, Code) {
	if len(body) > maxBody {
		return nil, TooLarge
	}
	ip, err := netip.ParseAddr(string(bytes.Trim(body, " \t\r\n")))
	// Reject scoped and mapped forms before normalization to prevent a family
	// change or a zone being silently discarded.
	if err != nil || ip.Zone() != "" || ip.Is4In6() || scope(ip) != "global" || !ValidProvider(provider) ||
		provider == IPv4Provider && !ip.Is4() || provider == IPv6Provider && !ip.Is6() {
		return nil, InvalidResponse
	}
	return &Public{Address: ip.String(), Family: family(ip)}, ""
}

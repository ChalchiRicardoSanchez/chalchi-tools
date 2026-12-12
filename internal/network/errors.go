package network

import "errors"

var errUnsupported = errors.New("route information unsupported")

// Code is a stable, non-sensitive failure reason. OS and transport errors
// never cross the engine boundary.
type Code string

const (
	EnumerationFailed Code = "interface_enumeration_failed"
	AddressesFailed   Code = "interface_addresses_failed"
	InterfaceNotFound Code = "interface_not_found"
	Timeout           Code = "public_ip_timeout"
	TLSFailed         Code = "public_ip_tls_error"
	Redirect          Code = "public_ip_redirect"
	HTTPFailed        Code = "public_ip_http_error"
	InvalidResponse   Code = "public_ip_invalid_response"
	TooLarge          Code = "public_ip_response_too_large"
	RequestFailed     Code = "public_ip_request_failed"
	NetworkFailed     Code = "network_failed"
)

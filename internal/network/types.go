// Package network inspects OS network state and performs explicitly authorized
// public address lookups. It never prints, persists results or reads settings.
package network

import (
	"context"
	"net"
	"net/http"
	"time"
)

const (
	IPv4Provider = "https://api.ipify.org"
	IPv6Provider = "https://api6.ipify.org"
	DualProvider = "https://api64.ipify.org"
)

func ValidProvider(s string) bool {
	return s == IPv4Provider || s == IPv6Provider || s == DualProvider
}

type Options struct {
	Local, Public, Inventory bool
	Interface                string
	Provider                 string
	Timeout                  time.Duration
}

// Engine exposes just the four I/O boundaries used by the operations.
type Engine struct {
	Interfaces func() ([]net.Interface, error)
	Addresses  func(net.Interface) ([]net.Addr, error)
	Routes     func(context.Context) ([]Candidate, error)
	Transport  http.RoundTripper
}

type Result struct {
	Local  *Local
	Public *Public
	Errors []Failure
}

type Failure struct {
	Operation string `json:"operation"`
	Code      Code   `json:"code"`
}

type Local struct {
	Interfaces []Interface `json:"interfaces"`
	Routes     Routes      `json:"routes"`
}

type Interface struct {
	Name         string    `json:"name"`
	Index        int       `json:"index"`
	Up           bool      `json:"up"`
	Running      bool      `json:"running"`
	Loopback     bool      `json:"loopback"`
	PointToPoint bool      `json:"point_to_point"`
	Addresses    []Address `json:"addresses"`
	AddressError Code      `json:"address_error,omitempty"`
}

type Address struct {
	Address      string `json:"address"`
	PrefixLength int    `json:"prefix_length"`
	Family       string `json:"family"`
	Scope        string `json:"scope"`
	Zone         string `json:"zone,omitempty"`
}

type Public struct {
	Address string `json:"address"`
	Family  string `json:"family"`
}

type Routes struct {
	IPv4 Route `json:"ipv4"`
	IPv6 Route `json:"ipv6"`
}

type Route struct {
	Status     string   `json:"status"`
	Interfaces []string `json:"interfaces"`
	Scoped     []string `json:"scoped_interfaces"`
}

// Candidate is a default route in the local routing table, not a reachability test.
type Candidate struct {
	Index  int
	IPv6   bool
	Scoped bool
}

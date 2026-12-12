package network

import (
	"context"
	"errors"
	"net"
	"reflect"
	"testing"
)

var syntheticError = errors.New("private failure")

func fixtures() []net.Interface {
	return []net.Interface{
		{Index: 11, Name: "utun7", Flags: net.FlagUp | net.FlagPointToPoint},
		{Index: 1, Name: "lo0", Flags: net.FlagUp | net.FlagLoopback},
		{Index: 5, Name: "en8", Flags: net.FlagUp | net.FlagRunning},
		{Index: 6, Name: "bridge0"},
	}
}

func TestOfflineInventory(t *testing.T) {
	e := Engine{
		Interfaces: func() ([]net.Interface, error) { return fixtures(), nil },
		Addresses: func(i net.Interface) ([]net.Addr, error) {
			switch i.Index {
			case 1:
				return []net.Addr{addr("127.0.0.1", 8), addr("::1", 128)}, nil
			case 5:
				return []net.Addr{addr("fe80::1", 64), addr("10.0.0.20", 24), addr("10.0.0.3", 24), addr("::ffff:10.0.0.3", 120), addr("127.0.0.2", 8)}, nil
			case 11:
				return []net.Addr{addr("fd00::4", 64)}, nil
			}
			return nil, nil
		},
		Routes: func(context.Context) ([]Candidate, error) {
			return []Candidate{{Index: 5}, {Index: 11, IPv6: true}}, nil
		},
	}
	r, err := e.Inspect(t.Context(), Options{Local: true})
	if err != nil || len(r.Errors) != 0 || len(r.Local.Interfaces) != 2 {
		t.Fatal(r, err)
	}
	a, b := r.Local.Interfaces[0], r.Local.Interfaces[1]
	if a.Name != "en8" || !a.Running || !a.Up || len(a.Addresses) != 3 || a.Addresses[0].Address != "10.0.0.3" || a.Addresses[2].Zone != "en8" || !b.Up || b.Running || !b.PointToPoint || b.Addresses[0].Family != "ipv6" {
		t.Fatal(a, b)
	}
	if r.Local.Routes.IPv4.Interfaces[0] != "en8" || r.Local.Routes.IPv6.Interfaces[0] != "utun7" {
		t.Fatal(r.Local.Routes)
	}
	all, code := e.local(t.Context(), Options{Inventory: true})
	if code != "" || len(all.Interfaces) != 4 || !all.Interfaces[0].Loopback || all.Interfaces[2].Addresses == nil || all.Interfaces[2].Up {
		t.Fatal(all, code)
	}
	loop, code := e.local(t.Context(), Options{Interface: "lo0"})
	if code != "" || len(loop.Interfaces) != 1 || len(loop.Interfaces[0].Addresses) != 2 {
		t.Fatal(loop, code)
	}
	if _, code := e.local(t.Context(), Options{Interface: "en0"}); code != InterfaceNotFound {
		t.Fatal(code)
	}
	e.Addresses = func(i net.Interface) ([]net.Addr, error) {
		if i.Index == 5 {
			return []net.Addr{addr("10.0.0.2", 24)}, nil
		}
		return nil, syntheticError
	}
	partial, code := e.local(t.Context(), Options{})
	if code != AddressesFailed || partial.Interfaces[0].Addresses[0].Family != "ipv4" || partial.Interfaces[1].AddressError != AddressesFailed {
		t.Fatal(partial, code)
	}
	e.Interfaces = func() ([]net.Interface, error) { return nil, nil }
	empty, code := e.local(t.Context(), Options{})
	if code != "" || empty.Interfaces == nil || len(empty.Interfaces) != 0 {
		t.Fatal(empty, code)
	}
}

func TestRoutes(t *testing.T) {
	for _, tc := range []struct {
		cs     []Candidate
		err    error
		v4, v6 string
	}{
		{nil, nil, "none", "none"},
		{nil, errUnsupported, "unsupported", "unsupported"},
		{nil, syntheticError, "unavailable", "unavailable"},
		{[]Candidate{{Index: 5}, {Index: 5}, {Index: 11, Scoped: true}}, nil, "resolved", "none"},
		{[]Candidate{{Index: 5}, {Index: 11}, {Index: 11, IPv6: true}}, nil, "ambiguous", "resolved"},
		{[]Candidate{{Index: 6}, {Index: 999, IPv6: true}}, nil, "unavailable", "unavailable"},
		{[]Candidate{{Index: 5}, {Index: 999}}, nil, "unavailable", "none"},
		{[]Candidate{{Index: 5, Scoped: true}}, nil, "none", "none"},
	} {
		r := selectRoutes(fixtures(), tc.cs, tc.err)
		if r.IPv4.Status != tc.v4 || r.IPv6.Status != tc.v6 || r.IPv4.Interfaces == nil || r.IPv6.Scoped == nil {
			t.Fatal(tc, r)
		}
		if tc.v4 == "resolved" && (!reflect.DeepEqual(r.IPv4.Interfaces, []string{"en8"}) || !reflect.DeepEqual(r.IPv4.Scoped, []string{"utun7"})) {
			t.Fatal(r)
		}
	}
}

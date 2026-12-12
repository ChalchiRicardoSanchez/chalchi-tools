package network

import (
	"cmp"
	"context"
	"net"
	"net/netip"
	"slices"
)

func (e Engine) local(ctx context.Context, o Options) (*Local, Code) {
	ifs, err := e.Interfaces()
	if err != nil {
		return nil, EnumerationFailed
	}
	out := &Local{Interfaces: []Interface{}}
	includeAll := o.Inventory || o.Interface != ""
	var failure Code
	for _, i := range ifs {
		if ctx.Err() != nil {
			return nil, ""
		}
		if o.Interface != "" && i.Name != o.Interface {
			continue
		}
		if !includeAll && i.Flags&net.FlagLoopback != 0 {
			continue
		}
		item := e.describe(i, includeAll)
		if item.AddressError != "" {
			failure = AddressesFailed
		}
		if !includeAll && len(item.Addresses) == 0 && item.AddressError == "" {
			continue
		}
		out.Interfaces = append(out.Interfaces, item)
	}
	if o.Interface != "" && len(out.Interfaces) == 0 {
		return nil, InterfaceNotFound
	}
	slices.SortFunc(out.Interfaces, func(a, b Interface) int { return cmp.Or(cmp.Compare(a.Index, b.Index), cmp.Compare(a.Name, b.Name)) })
	if ctx.Err() != nil {
		return nil, ""
	}
	candidates, err := e.Routes(ctx)
	out.Routes = selectRoutes(ifs, candidates, err)
	return out, failure
}

func (e Engine) describe(i net.Interface, includeAll bool) Interface {
	item := Interface{
		Name: i.Name, Index: i.Index,
		Up: i.Flags&net.FlagUp != 0, Running: i.Flags&net.FlagRunning != 0,
		Loopback: i.Flags&net.FlagLoopback != 0, PointToPoint: i.Flags&net.FlagPointToPoint != 0,
		Addresses: []Address{},
	}
	raw, err := e.Addresses(i)
	if err != nil {
		item.AddressError = AddressesFailed
	}
	for _, r := range raw {
		a, ok := normalize(r, i.Name)
		if !ok {
			item.AddressError = AddressesFailed
			continue
		}
		if includeAll || a.Scope != "loopback" {
			item.Addresses = append(item.Addresses, a)
		}
	}
	slices.SortFunc(item.Addresses, func(a, b Address) int {
		return cmp.Or(
			netip.MustParseAddr(a.Address).Compare(netip.MustParseAddr(b.Address)),
			cmp.Compare(a.PrefixLength, b.PrefixLength), cmp.Compare(a.Zone, b.Zone),
		)
	})
	item.Addresses = slices.Compact(item.Addresses)
	return item
}

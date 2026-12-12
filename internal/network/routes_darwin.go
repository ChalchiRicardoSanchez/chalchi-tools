package network

import (
	"context"
	"syscall"

	"golang.org/x/net/route"
)

func systemRoutes(ctx context.Context) ([]Candidate, error) {
	data, err := route.FetchRIB(syscall.AF_UNSPEC, route.RIBTypeRoute, 0)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return parseRoutes(data)
}

func parseRoutes(data []byte) ([]Candidate, error) {
	messages, err := route.ParseRIB(route.RIBTypeRoute, data)
	if err != nil {
		return nil, err
	}
	var result []Candidate
	for _, msg := range messages {
		m, ok := msg.(*route.RouteMessage)
		if !ok || m.Flags&syscall.RTF_UP == 0 || m.Flags&(syscall.RTF_HOST|syscall.RTF_REJECT|syscall.RTF_BLACKHOLE) != 0 {
			continue
		}
		if m.Err != nil {
			return nil, m.Err
		}
		// A zero destination alone could be a more-specific route (e.g. a VPN /1).
		mask := m.Addrs[syscall.RTAX_NETMASK]
		c := Candidate{Index: m.Index, Scoped: m.Flags&syscall.RTF_IFSCOPE != 0}
		switch dst := m.Addrs[syscall.RTAX_DST].(type) {
		case *route.Inet4Addr:
			v, ok := mask.(*route.Inet4Addr)
			if dst.IP != [4]byte{} || !ok || v.IP != [4]byte{} {
				continue
			}
		case *route.Inet6Addr:
			v, ok := mask.(*route.Inet6Addr)
			if dst.IP != [16]byte{} || !ok || v.IP != [16]byte{} {
				continue
			}
			c.IPv6 = true
		default:
			continue
		}
		result = append(result, c)
	}
	return result, nil
}

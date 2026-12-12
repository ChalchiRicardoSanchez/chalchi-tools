package network

import (
	"errors"
	"net"
	"slices"
)

func selectRoutes(ifs []net.Interface, candidates []Candidate, err error) Routes {
	byIndex := make(map[int]net.Interface, len(ifs))
	for _, i := range ifs {
		byIndex[i.Index] = i
	}
	resolve := func(v6 bool) Route {
		r := Route{Status: "none", Interfaces: []string{}, Scoped: []string{}}
		if errors.Is(err, errUnsupported) {
			r.Status = "unsupported"
			return r
		}
		if err != nil {
			r.Status = "unavailable"
			return r
		}
		uncertain := false
		for _, c := range candidates {
			if c.IPv6 != v6 {
				continue
			}
			i, ok := byIndex[c.Index]
			if !ok || c.Index <= 0 || i.Name == "" || i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
				if !c.Scoped {
					uncertain = true
				}
				continue
			}
			if c.Scoped {
				r.Scoped = append(r.Scoped, i.Name)
			} else {
				r.Interfaces = append(r.Interfaces, i.Name)
			}
		}
		slices.Sort(r.Interfaces)
		r.Interfaces = slices.Compact(r.Interfaces)
		slices.Sort(r.Scoped)
		r.Scoped = slices.Compact(r.Scoped)
		switch {
		case uncertain:
			r.Status = "unavailable"
		case len(r.Interfaces) > 1:
			r.Status = "ambiguous"
		case len(r.Interfaces) == 1:
			r.Status = "resolved"
		}
		return r
	}
	return Routes{IPv4: resolve(false), IPv6: resolve(true)}
}

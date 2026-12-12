package network

import (
	"net"
	"net/netip"
)

// Exclude special-purpose blocks even when an individual anycast address
// inside one is globally reachable. See the IANA special registries.
var special = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.31.196.0/24"),
	netip.MustParsePrefix("192.52.193.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("192.175.48.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("2620:4f:8000::/48"),
	netip.MustParsePrefix("3fff::/20"),
}
var shared = netip.MustParsePrefix("100.64.0.0/10")
var global6 = netip.MustParsePrefix("2000::/3")

func scope(ip netip.Addr) string {
	ip = ip.WithZone("").Unmap()
	switch {
	case ip.IsUnspecified():
		return "unspecified"
	case ip.IsLoopback():
		return "loopback"
	case ip.IsLinkLocalUnicast():
		return "link_local"
	case ip.IsPrivate():
		return "private"
	case shared.Contains(ip):
		return "shared"
	case ip.IsMulticast():
		return "multicast"
	case !ip.IsGlobalUnicast() || ip.Is6() && !global6.Contains(ip):
		return "special"
	}
	for _, p := range special {
		if p.Contains(ip) {
			return "special"
		}
	}
	return "global"
}

func family(ip netip.Addr) string {
	if ip.Is4() {
		return "ipv4"
	}
	return "ipv6"
}

func normalize(raw net.Addr, name string) (Address, bool) {
	var ip netip.Addr
	var bits int
	var zone string
	switch a := raw.(type) {
	case *net.IPNet:
		if a == nil {
			return Address{}, false
		}
		ip, _ = netip.AddrFromSlice(a.IP)
		ones, width := a.Mask.Size()
		if width == 0 {
			return Address{}, false
		}
		if width == 128 && ip.Is4In6() {
			ones -= 96
			width = 32
		}
		ip = ip.Unmap()
		if ones < 0 || width != ip.BitLen() {
			return Address{}, false
		}
		bits = ones
	case *net.IPAddr:
		if a == nil {
			return Address{}, false
		}
		ip, _ = netip.AddrFromSlice(a.IP)
		ip = ip.Unmap()
		bits = ip.BitLen()
		zone = a.Zone
	default:
		return Address{}, false
	}
	if !ip.IsValid() || ip.Is4() && zone != "" {
		return Address{}, false
	}
	if zone == "" && ip.Is6() && ip.IsLinkLocalUnicast() {
		zone = name
	}
	return Address{Address: ip.String(), PrefixLength: bits, Family: family(ip), Scope: scope(ip), Zone: zone}, true
}

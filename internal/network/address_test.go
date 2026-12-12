package network

import (
	"net"
	"net/netip"
	"strings"
	"testing"
)

func TestScopeBoundaries(t *testing.T) {
	cases := map[string]string{
		"unspecified": "0.0.0.0 :: ::ffff:0.0.0.0",
		"loopback":    "127.0.0.0 127.255.255.255 ::1 ::ffff:127.0.0.1",
		"private":     "10.0.0.0 10.255.255.255 172.16.0.0 172.31.255.255 192.168.0.0 192.168.255.255 fc00:: fdff:ffff:ffff:ffff:ffff:ffff:ffff:ffff ::ffff:10.0.0.1",
		"shared":      "100.64.0.0 100.127.255.255 ::ffff:100.100.10.10",
		"link_local":  "169.254.0.0 169.254.255.255 fe80:: fe80::1%if2 febf:ffff:ffff:ffff:ffff:ffff:ffff:ffff",
		"multicast":   "224.0.0.0 239.255.255.255 ff00:: ff02::1",
		"special":     "0.255.255.255 192.0.0.9 192.0.2.1 192.31.196.1 192.52.193.1 192.88.99.2 192.175.48.1 198.18.0.0 198.19.255.255 198.51.100.1 203.0.113.255 240.0.0.0 255.255.255.255 64:ff9b::1 100::1 2001:: 2001:1ff::1 2001:db8::1 2002:: 2620:4f:8000::1 3fff:fff::1 4000:: 5f00:: fec0:: ::ffff:192.0.2.2",
		"global":      "1.0.0.0 9.255.255.255 11.0.0.0 100.63.255.255 100.128.0.0 126.255.255.255 128.0.0.0 169.253.255.255 169.255.0.0 172.15.255.255 172.32.0.0 192.167.255.255 192.169.0.0 198.17.255.255 198.20.0.0 223.255.255.255 2000:: 2001:200:: 2001:db9:: 2003:: 3fff:1000:: ::ffff:8.8.8.8",
	}
	for want, list := range cases {
		for _, s := range strings.Fields(list) {
			ip := netip.MustParseAddr(s)
			if got := scope(ip); got != want {
				t.Errorf("%s: got %s want %s", s, got, want)
			}
			p, code := parsePublic([]byte(s), DualProvider)
			eligible := want == "global" && !ip.Is4In6() && ip.Zone() == ""
			if (p != nil) != eligible || (code == "") != eligible {
				t.Errorf("public acceptance mismatch for %s", s)
			}
		}
	}
}

func addr(s string, bits int) *net.IPNet {
	ip := netip.MustParseAddr(s)
	return &net.IPNet{IP: net.ParseIP(s), Mask: net.CIDRMask(bits, ip.BitLen())}
}

func TestAddressNormalization(t *testing.T) {
	for _, tc := range []struct {
		raw  net.Addr
		want Address
	}{
		{addr("::ffff:10.0.0.1", 120), Address{"10.0.0.1", 24, "ipv4", "private", ""}},
		{addr("fe80::1", 64), Address{"fe80::1", 64, "ipv6", "link_local", "if2"}},
		{&net.IPAddr{IP: net.ParseIP("fe80::a"), Zone: "zone"}, Address{"fe80::a", 128, "ipv6", "link_local", "zone"}},
		{addr("::ffff:1.2.3.4", 95), Address{}},
		{&net.IPAddr{IP: net.ParseIP("::ffff:10.0.0.1"), Zone: "bad"}, Address{}},
		{&net.IPNet{IP: net.ParseIP("10.0.0.1"), Mask: net.IPMask{255, 0, 255, 0}}, Address{}},
		{nil, Address{}},
	} {
		got, ok := normalize(tc.raw, "if2")
		if got != tc.want || ok != (tc.want.Address != "") {
			t.Errorf("%v got %+v %t", tc.raw, got, ok)
		}
	}
}

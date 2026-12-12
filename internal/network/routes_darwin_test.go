package network

import (
	"reflect"
	"syscall"
	"testing"

	"golang.org/x/net/route"
)

func TestDarwinRIB(t *testing.T) {
	var data []byte
	add := func(index, flags int, dst, mask route.Addr) {
		t.Helper()
		m := route.RouteMessage{Type: syscall.RTM_GET, Index: index, Flags: flags, Addrs: []route.Addr{syscall.RTAX_DST: dst, syscall.RTAX_NETMASK: mask}}
		b, err := m.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, b...)
	}
	up := syscall.RTF_UP
	v4, v6 := &route.Inet4Addr{}, &route.Inet6Addr{}
	add(5, up, v4, v4)
	add(7, up|syscall.RTF_IFSCOPE, v6, v6)
	add(8, up, v4, &route.Inet4Addr{IP: [4]byte{128}})
	add(8, up, v6, &route.Inet6Addr{IP: [16]byte{128}})
	add(8, up, &route.Inet4Addr{IP: [4]byte{1}}, v4)
	for _, flags := range []int{0, up | syscall.RTF_REJECT, up | syscall.RTF_BLACKHOLE, up | syscall.RTF_HOST} {
		add(8, flags, v4, v4)
	}
	got, err := parseRoutes(data)
	if err != nil || !reflect.DeepEqual(got, []Candidate{{Index: 5}, {Index: 7, IPv6: true, Scoped: true}}) {
		t.Fatal(got, err)
	}
	if _, err := parseRoutes(data[:12]); err == nil {
		t.Fatal("truncated routing data accepted")
	}
}

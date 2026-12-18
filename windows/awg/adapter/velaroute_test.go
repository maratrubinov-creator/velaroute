// VelaRoute Windows adapter based on amneziawg-windows e90531d (MIT).
package tunnel

import (
	"math/big"
	"net"
	"testing"

	"github.com/amnezia-vpn/amneziawg-windows/v3/conf"
)

func TestVelaRouteEndpoint(t *testing.T) {
	for _, tc := range []struct{ prefix, host string }{
		{"0.0.0.0/0", "192.0.2.17"}, {"::/0", "2001:db8::17"},
		{"192.0.2.0/24", "192.0.2.255"}, {"2001:db8::17/128", "2001:db8::17"},
	} {
		_, n, _ := net.ParseCIDR(tc.prefix)
		ip := net.ParseIP(tc.host)
		ones, bits := n.Mask.Size()
		want := new(big.Int).Lsh(big.NewInt(1), uint(bits-ones))
		want.Sub(want, big.NewInt(1))
		got := new(big.Int)
		rs := withoutHost(*n, ip)
		for i, r := range rs {
			if r.Contains(ip) || !n.Contains(r.IP) {
				t.Fatal("wrong endpoint or network")
			}
			for _, prev := range rs[:i] {
				if r.Contains(prev.IP) || prev.Contains(r.IP) {
					t.Fatal("overlap")
				}
			}
			a, b := r.Mask.Size()
			got.Add(got, new(big.Int).Lsh(big.NewInt(1), uint(b-a)))
		}
		if got.Cmp(want) != 0 {
			t.Fatal("coverage gap")
		}
		if ones == 0 {
			c := &conf.Config{Peers: []conf.Peer{{Endpoint: conf.Endpoint{Host: ip.String()}, AllowedIPs: []conf.IPCidr{{IP: n.IP}}}}}
			if !directHost(c).Equal(ip) {
				t.Fatal("full tunnel")
			}
			c.Interface.DNS = []net.IP{ip}
			if directHost(c) != nil {
				t.Fatal("DNS bypass")
			}
		}
	}
}

func TestVelaRouteEndpointSplit(t *testing.T) {
	ip := net.ParseIP("192.0.2.17")
	c := &conf.Config{Peers: []conf.Peer{{Endpoint: conf.Endpoint{Host: ip.String()}, AllowedIPs: []conf.IPCidr{
		{IP: net.IPv4zero.To4(), Cidr: 1}, {IP: net.IPv6zero, Cidr: 0},
	}}}}
	if directHost(c) != nil {
		t.Fatal("split IPv4 must not inherit the IPv6 default")
	}
	for _, prefix := range []string{"198.51.100.0/24", "::/0"} {
		_, n, _ := net.ParseCIDR(prefix)
		rs := withoutHost(*n, ip)
		if len(rs) != 1 || rs[0].String() != prefix {
			t.Fatal("unrelated route changed")
		}
	}
}

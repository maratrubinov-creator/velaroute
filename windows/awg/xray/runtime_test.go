package main

import (
	"bytes"
	"encoding/base64"
	"github.com/xtls/xray-core/core"
	"net/netip"
	"testing"
)

func TestNativeTunConfig(t *testing.T) {
	link := "vless://12345678-1234-1234-1234-123456789abc@vpn.example.com:443?security=reality&sni=example.com&pbk=" + base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)) + "&flow=xtls-rprx-vision&sid=aabb"
	for _, win := range []bool{false, true} {
		for _, ip := range []string{"192.0.2.1", "2001:db8::1"} {
			b, e := configFor(link, netip.MustParseAddr(ip), resolvers[0], win)
			if e != nil || bytes.Contains(b, []byte("vpn.example.com")) || !bytes.Contains(b, []byte(ip)) || bytes.Contains(b, []byte("autoSystemRoutingTable")) != win {
				t.Fatal("route")
			}
			cfg, e := core.LoadConfig("json", bytes.NewReader(b))
			if e != nil {
				t.Fatal(e)
			}
			if len(cfg.Inbound) != 1 || len(cfg.Outbound) != 1 {
				t.Fatal("wrong handlers")
			}
			x, e := core.New(cfg)
			if e != nil {
				t.Fatal(e)
			}
			x.Close()
		}
	}
	var s session
	if s.start(link, netip.MustParseAddr("192.0.2.1"), resolvers[0], 0, nil) == nil {
		t.Fatal("stdin accepted")
	}
	s.stop()
	s.stop()
}

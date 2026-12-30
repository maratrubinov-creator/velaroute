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

func TestRealityPresetCompatibility(t *testing.T) {
	base := "vless://12345678-1234-1234-1234-123456789abc@[::ffff:192.0.2.9]:443?security=reality&sni=example.com&pbk=" + base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))
	for _, fp := range []string{"chrome", "firefox", "safari", "ios", "android", "edge", "360", "qq", "random", "randomized", "randomizednoalpn", "hellorandomized", "hellorandomizedalpn", "hellorandomizednoalpn"} {
		b, e := configFor(base+"&fp="+fp, netip.MustParseAddr("192.0.2.9"), resolvers[0], false)
		if e != nil {
			t.Fatal(fp, e)
		}
		if _, e = core.LoadConfig("json", bytes.NewReader(b)); e != nil {
			t.Fatal(fp, e)
		}
	}
}

func TestXHTTPTLS(t *testing.T) {
	const link = "vless://12345678-1234-1234-1234-123456789abc@vpn.example.com:443?security=tls&sni=example.com&type=xhttp&path=%2Ftest&mode=auto&fp=firefox&alpn=h2&encryption=none"
	ip := netip.MustParseAddr("192.0.2.1")
	b, err := configFor(link, ip, resolvers[0], false)
	if err != nil { t.Fatal(err) }
	for _, part := range []string{`"network":"xhttp"`, `"security":"tls"`, `"serverName":"example.com"`, `"alpn":["h2"]`, `"path":"/test"`, `"address":"192.0.2.1"`} {
		if !bytes.Contains(b, []byte(part)) { t.Fatal(part) }
	}
	if bytes.Contains(b, []byte("realitySettings")) || bytes.Contains(b, []byte("allowInsecure")) { t.Fatal("TLS settings") }
	cfg, err := core.LoadConfig("json", bytes.NewReader(b))
	if err != nil { t.Fatal(err) }
	x, err := core.New(cfg)
	if err != nil { t.Fatal(err) }
	x.Close()
	win, err := configFor(link, ip, resolvers[0], true)
	if err != nil || !bytes.Contains(win, []byte(`"autoOutboundsInterface":"auto"`)) || !bytes.Contains(win, []byte(`"network":"xhttp"`)) { t.Fatal("Windows XHTTP route",err) }
	if _, err := core.LoadConfig("json", bytes.NewReader(win)); err != nil { t.Fatal(err) }
	for _, suffix := range []string{"&insecure=1","&mode=auto","&pbk=bad","&flow=xtls-rprx-vision","&extra=%7B%22downloadSettings%22%3A%7B%7D%7D","&extra=%7B%22xmux%22%3A%7B%22maxConnections%22%3A999%7D%7D"} {
		if _,err := parseVLESS(link+suffix,true); err == nil { t.Fatal("rejected option accepted", suffix) }
	}
}

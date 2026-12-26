package main

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestRealityLinks(t *testing.T) {
	base := "vless://12345678-1234-1234-1234-123456789abc@[2001:db8::1]:443?security=reality&sni=example.com&pbk=" + base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	for _, host := range []string{"[2001:db8::1]", "192.0.2.1", "vpn.example.com"} {
		for _, transport := range []string{"tcp", "raw"} {
			p, e := parseRealityLink(strings.Replace(base, "[2001:db8::1]", host, 1) + "&type=" + transport + "&encryption=none&sid=aabb&fp=chrome&flow=xtls-rprx-vision&spx=%2Ftest#Test%20VPN")
			if e != nil || p.Address != strings.Trim(host, "[]") || p.Port != 443 || p.Name != "Test VPN" || p.SpiderX != "/test" || p.ShortID != "aabb" || p.Flow != "xtls-rprx-vision" {
				t.Fatal(host, transport, e)
			}
		}
	}
	if p, e := parseRealityLink(base); e != nil || p.Name != p.Address || p.Fingerprint != "chrome" {
		t.Fatal(e)
	}
	mapped := strings.Replace(base, "[2001:db8::1]", "[::ffff:192.0.2.9]", 1)
	if p, e := parseRealityLink(mapped + "&fp=Chrome"); e != nil || p.Address != "192.0.2.9" || p.Fingerprint != "chrome" {
		t.Fatal("mapped address or fingerprint")
	}
	bad := []string{base[:len(base)-1], strings.Repeat("a", 16385)}
	for _, x := range []string{"&type=ws", "&type=grpc", "&sid=a", "&sid=xx", "&sid=001122334455667788", "&security=tls", "&sni=other.example.com", "&flow=bad", "&encryption=other", "&spx=bad", "&unknown=1", "#%0A", "&fp=%FF", "&fp=unsafe", "&fp=hellogolang", "&fp=not-a-browser"} {
		bad = append(bad, base+x)
	}
	for k, v := range map[string]string{"443": "65536", "vless": "https", "@": ":secret@", "reality": "none", "example.com": "a..b", "12345678": "bad"} {
		bad = append(bad, strings.Replace(base, k, v, 1))
	}
	for i, s := range bad {
		if p, e := parseRealityLink(s); e != errRealityLink || p != (realityProfile{}) {
			t.Fatal(i)
		}
	}
}

func TestRealityOutbound(t *testing.T) {
	if b, e := realityOutbound("bad"); b != nil || e == nil {
		t.Fatal("invalid outbound accepted")
	}
	raw := "vless://12345678-1234-1234-1234-123456789abc@vpn.example.com:443?security=reality&sni=example.com&pbk=" + base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("x", 32))) + "&flow=xtls-rprx-vision&sid=aabb#private-label"
	b, e := realityOutbound(raw)
	if e != nil || strings.Contains(string(b), "private-label") {
		t.Fatal("invalid outbound")
	}
	for _, expected := range []string{`"network":"raw"`, `"protocol":"vless"`, `"security":"reality"`, `"serverName":"example.com"`, `"shortId":"aabb"`, `"flow":"xtls-rprx-vision"`, `"address":"vpn.example.com"`, `"port":443`} {
		if !strings.Contains(string(b), expected) {
			t.Fatal(expected)
		}
	}
}

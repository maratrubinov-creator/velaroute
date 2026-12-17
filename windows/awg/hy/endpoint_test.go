package main

import (
	"context"
	"encoding/json"
	"testing"
)

func TestEndpointRouting(t *testing.T) {
	for host, prefix := range map[string]string{"192.0.2.17":"192.0.2.17/32", "2001:db8::17":"2001:db8::17/128"} {
		p := hyProfile{Host:host, SNI:"vpn.example.invalid", Password:"synthetic", Port:443}
		data, err := p.config()
		if err != nil { t.Fatal(err) }
		var c struct {
			Route struct {
				Final string
				Auto bool `json:"auto_detect_interface"`
				Rules []struct {
					Action, Outbound, Network string
					Port int
					CIDR []string `json:"ip_cidr"`
				}
			}
			DNS struct { Servers []struct{ Detour string } }
		}
		if err := json.Unmarshal(data, &c); err != nil { t.Fatal(err) }
		r := c.Route.Rules
		if !c.Route.Auto || c.Route.Final != "hy" || len(r) != 3 ||
			r[0].Port != 53 || r[0].Action != "hijack-dns" ||
			r[1].Port != 853 || r[1].Outbound != "hy" ||
			r[2].Network != "tcp" || r[2].Outbound != "endpoint" ||
			len(r[2].CIDR) != 1 || r[2].CIDR[0] != prefix ||
			len(c.DNS.Servers) != 1 || c.DNS.Servers[0].Detour != "hy" {
			t.Fatal("endpoint routing or DNS policy changed")
		}
		ctx, cancel := context.WithCancel(context.Background())
		b, err := instance(ctx, data)
		if err != nil { cancel(); t.Fatal(err) }
		b.Close()
		cancel()
	}
}

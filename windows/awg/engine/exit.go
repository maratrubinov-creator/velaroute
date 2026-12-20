package main

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
	"unicode"
)

func describeExit(data []byte) string {
	var v struct {
		Success     bool
		IP, Country string
		Code        string `json:"country_code"`
		Connection  struct{ ISP, Org string }
	}
	if json.Unmarshal(data, &v) != nil || !v.Success {
		return ""
	}
	ip, e := netip.ParseAddr(v.IP)
	if e != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return ""
	}
	if len(v.Code) != 2 || strings.Trim(v.Code, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return ""
	}
	clean := func(s string) string {
		s = strings.TrimSpace(s)
		if s == "" || len([]rune(s)) > 80 || strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
			return "—"
		}
		return s
	}
	if v.Connection.ISP == "" {
		v.Connection.ISP = v.Connection.Org
	}
	flag := string(rune(0x1f1e6)+rune(v.Code[0]-'A')) + string(rune(0x1f1e6)+rune(v.Code[1]-'A'))
	return ip.String() + "  ·  " + flag + " " + clean(v.Country) + " (" + v.Code + ")  ·  " + clean(v.Connection.ISP)
}

// Never use a system resolver, environment proxy or redirect for this probe.
func exitInfo(r resolver, dial connectDNS) string {
	if dial == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	dns := r.transport(dial)
	defer dns.CloseIdleConnections()
	ip, e := r.lookupVia(ctx, "ipwho.is", dns)
	if e != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return ""
	}
	tr := &http.Transport{DisableKeepAlives: true, MaxResponseHeaderBytes: 16384, DialContext: func(c context.Context, _, _ string) (net.Conn, error) {
		return dial(c, net.JoinHostPort(ip.String(), "443"))
	}}
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://ipwho.is/?lang=ru&fields=success,ip,country,country_code,connection", nil)
	res, e := tr.RoundTrip(req)
	if e != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return ""
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, 16385))
	if e != nil || len(data) > 16384 {
		return ""
	}
	return describeExit(data)
}

package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reject unknown options rather than silently changing the connection.
type realityProfile struct {
	XHTTP *xhttpOptions
	Name, Address, ID, ServerName, PublicKey, ShortID, Fingerprint, Flow, SpiderX string
	Port                                                                          int
}

var realityUUID = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")
var realityLabel = regexp.MustCompile("(?i)^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
var errRealityLink = errors.New("invalid or unsupported VLESS REALITY link")

func realityDomain(s string) bool {
	if len(s) > 253 || s == "" {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if !realityLabel.MatchString(part) {
			return false
		}
	}
	return strings.Trim(s, "0123456789.") != ""
}
func parseRealityLink(raw string) (realityProfile, error) {
	return parseVLESS(raw, false)
}

type xhttpOptions struct {
	Security, Path, Mode, Host, ALPN, Encryption string
	MaxConnections int
}

// Allow only a bounded connection count in extra. Arbitrary Xray JSON
// could otherwise introduce additional destinations outside the VPN route.
var xhttpMux = regexp.MustCompile(`^\s*\{\s*"xmux"\s*:\s*\{\s*"maxConnections"\s*:\s*([1-9][0-9]?)\s*\}\s*\}\s*package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reject unknown options rather than silently changing the connection.
type realityProfile struct {
	XHTTP *xhttpOptions
	Name, Address, ID, ServerName, PublicKey, ShortID, Fingerprint, Flow, SpiderX string
	Port                                                                          int
}

var realityUUID = regexp.MustCompile("(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$")
var realityLabel = regexp.MustCompile("(?i)^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")
var errRealityLink = errors.New("invalid or unsupported VLESS REALITY link")

func realityDomain(s string) bool {
	if len(s) > 253 || s == "" {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if !realityLabel.MatchString(part) {
			return false
		}
	}
	return strings.Trim(s, "0123456789.") != ""
}
)

func parseXHTTP(q url.Values) *xhttpOptions {
	x := &xhttpOptions{Security:q.Get("security"), Path:q.Get("path"), Mode:q.Get("mode"), Host:q.Get("host"), ALPN:q.Get("alpn"), Encryption:q.Get("encryption")}
	if x.Path == "" { x.Path = "/" }
	if !strings.HasPrefix(x.Path, "/") || strings.ContainsAny(x.Path, " #") || x.Host != "" && !realityDomain(x.Host) || q.Has("headerType") {
		return nil
	}
	switch x.Mode {
	case "": x.Mode = "auto"
	case "auto", "stream-one", "stream-up", "packet-up":
	default: return nil
	}
	switch x.Security {
	case "tls":
		if q.Has("pbk") || q.Has("sid") || q.Has("spx") { return nil }
		switch x.ALPN {
		case "", "h2", "http/1.1", "h2,http/1.1":
		default: return nil
		}
	case "reality":
		if q.Has("alpn") { return nil }
	default: return nil
	}
	if !q.Has("encryption") { x.Encryption = "none" }
	if x.Encryption != "none" {
		parts := strings.Split(x.Encryption, ".")
		if len(parts)!=4 || parts[0]!="mlkem768x25519plus" || parts[1]!="native" || (parts[2]!="0rtt" && parts[2]!="1rtt") { return nil }
		key, err := base64.RawURLEncoding.Strict().DecodeString(parts[3])
		if err != nil || len(key)!=32 { return nil }
	} else if q.Get("flow") != "" { return nil }
	if extra := strings.TrimSpace(q.Get("extra")); extra != "" && extra != "{}" {
		m := xhttpMux.FindStringSubmatch(extra)
		if m == nil { return nil }
		x.MaxConnections, _ = strconv.Atoi(m[1])
		if x.MaxConnections > 16 { return nil }
	}
	return x
}

func parseVLESS(raw string, allowXHTTP bool) (realityProfile, error) {
	var zero realityProfile
	if len(raw) > 16384 {
		return zero, errRealityLink
	}
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "vless" || u.User == nil || !realityUUID.MatchString(u.User.Username()) || u.Path != "" && u.Path != "/" {
		return zero, errRealityLink
	}
	if _, ok := u.User.Password(); ok {
		return zero, errRealityLink
	}
	host, port, e := net.SplitHostPort(u.Host)
	n, pe := strconv.ParseUint(port, 10, 16)
	if e != nil || pe != nil || n == 0 || net.JoinHostPort(host, port) != u.Host {
		return zero, errRealityLink
	}
	if ip, err := netip.ParseAddr(host); err != nil {
		if !realityDomain(host) {
			return zero, errRealityLink
		}
	} else if ip.Zone() != "" {
		return zero, errRealityLink
	} else {
		host = ip.Unmap().String()
	}
	q, e := url.ParseQuery(u.RawQuery)
	clean := func(s string) bool { return utf8.ValidString(s) && strings.IndexFunc(s, unicode.IsControl) < 0 }
	if e != nil || !clean(u.Fragment) {
		return zero, errRealityLink
	}
	xhttp := allowXHTTP && q.Get("type") == "xhttp"
	for k, v := range q {
		switch k {
		case "path", "host", "mode", "alpn", "extra":
			if !xhttp { return zero, errRealityLink }
		case "security", "type", "encryption", "sni", "pbk", "sid", "fp", "flow", "spx", "headerType":
		default:
			return zero, errRealityLink
		}
		if len(v) != 1 || !clean(v[0]) {
			return zero, errRealityLink
		}
	}
	p := realityProfile{Name: u.Fragment, Address: host, Port: int(n), ID: u.User.Username(), ServerName: q.Get("sni"), PublicKey: q.Get("pbk"), ShortID: q.Get("sid"), Fingerprint: q.Get("fp"), Flow: q.Get("flow"), SpiderX: q.Get("spx")}
	if len(p.Name) > 240 || strings.Contains(p.Name, "://") || strings.IndexFunc(p.Name, func(r rune) bool { return unicode.In(r, unicode.Cf) }) >= 0 {
		return zero, errRealityLink
	}
	if p.Name == "" {
		p.Name = host
	}
	if !realityDomain(p.ServerName) { return zero, errRealityLink }
	if xhttp {
		p.XHTTP = parseXHTTP(q)
		if p.XHTTP == nil { return zero, errRealityLink }
	} else {
		if q.Get("security") != "reality" { return zero, errRealityLink }
		switch q.Get("type") {
		case "", "tcp", "raw":
		default: return zero, errRealityLink
		}
		for _, k := range []string{"encryption", "headerType"} {
			if q.Has(k) && q.Get(k) != "none" { return zero, errRealityLink }
		}
	}
	if p.Flow != "" && p.Flow != "xtls-rprx-vision" || p.SpiderX != "" && !strings.HasPrefix(p.SpiderX, "/") {
		return zero, errRealityLink
	}
	if p.Fingerprint == "" {
		p.Fingerprint = "chrome"
	}
	// Match the supported presets before saving or replacing a profile.
	p.Fingerprint = strings.ToLower(p.Fingerprint)
	switch p.Fingerprint {
	case "chrome", "firefox", "safari", "ios", "android", "edge", "360", "qq",
		"random", "randomized", "randomizednoalpn", "hellorandomized",
		"hellorandomizedalpn", "hellorandomizednoalpn":
	default:
		return zero, errRealityLink
	}
	if p.XHTTP != nil && p.XHTTP.Security == "tls" { return p, nil }
	key, e := base64.RawURLEncoding.Strict().DecodeString(p.PublicKey)
	if e != nil || len(key) != 32 || len(p.ShortID) > 16 {
		return zero, errRealityLink
	}
	if _, e = hex.DecodeString(p.ShortID); e != nil {
		return zero, errRealityLink
	}
	return p, nil
}

// realityOutbound builds only the outbound. TUN ownership remains with the platform.
func realityOutbound(link string) ([]byte, error) {
	p, err := parseRealityLink(link)
	if err != nil {
		return nil, err
	}
	return encodeReality(p)
}
func encodeReality(p realityProfile) ([]byte, error) {
	user := map[string]any{"id": p.ID, "encryption": "none", "flow": p.Flow}
	server := map[string]any{"address": p.Address, "port": p.Port, "users": []any{user}}
	settings := map[string]any{"fingerprint": p.Fingerprint, "serverName": p.ServerName, "password": p.PublicKey, "shortId": p.ShortID, "spiderX": p.SpiderX}
	stream := map[string]any{"network":"raw", "security":"reality", "realitySettings":settings}
	if x := p.XHTTP; x != nil {
		user["encryption"] = x.Encryption
		opts := map[string]any{"path":x.Path, "mode":x.Mode, "host":x.Host}
		if x.MaxConnections > 0 { opts["xmux"] = map[string]int{"maxConnections":x.MaxConnections} }
		stream["network"], stream["xhttpSettings"] = "xhttp", opts
		if x.Security == "tls" {
			delete(stream, "realitySettings")
			tls := map[string]any{"serverName":p.ServerName, "fingerprint":p.Fingerprint}
			if x.ALPN != "" { tls["alpn"] = strings.Split(x.ALPN, ",") }
			stream["security"], stream["tlsSettings"] = "tls", tls
		}
	}
	return json.Marshal(map[string]any{
		"protocol":       "vless",
		"settings":       map[string]any{"vnext": []any{server}},
		"streamSettings": stream,
	})
}

const xrMarker = "# VelaRoute-XR\n"

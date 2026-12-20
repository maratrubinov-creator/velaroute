package main

import (
	"context"
	"crypto/tls"
	"io"
	"math/bits"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// Opt-in only. Run from an elevated shell with the selected tunnel active.
// No direct fallback, environment proxy, HTTP redirects or system name lookup.
func TestLiveTunnelInternet(t *testing.T) {
	adapter := os.Getenv("VELA_TEST_ADAPTER")
	if adapter == "" {
		t.Skip("requires a live VelaRoute VPN")
	}
	if adapter != name && adapter != "VelaRouteHY2" {
		t.Fatal("unexpected interface")
	}
	nic, err := net.InterfaceByName(adapter)
	if err != nil || nic.Flags&net.FlagUp == 0 {
		t.Fatal("VPN interface down")
	}
	pf, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		t.Fatal(err)
	}
	id := activeProvider(filepath.Join(pf, name))
	if id == 0 {
		t.Fatal("no active resolver")
	}
	r := resolvers[id-1]
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	dial := func(c context.Context, addr string) (net.Conn, error) {
		target, err := netip.ParseAddrPort(addr)
		if err != nil || !target.Addr().IsGlobalUnicast() || target.Addr().IsPrivate() {
			return nil, dnsError
		}
		family, level, index := "tcp4", windows.IPPROTO_IP, int(bits.ReverseBytes32(uint32(nic.Index)))
		if target.Addr().Is6() {
			family, level, index = "tcp6", windows.IPPROTO_IPV6, nic.Index
		}
		d := net.Dialer{Control: func(_, _ string, rc syscall.RawConn) error {
			var setErr error
			// IP_UNICAST_IF and IPV6_UNICAST_IF share option 31 on Windows.
			if e := rc.Control(func(fd uintptr) { setErr = windows.SetsockoptInt(windows.Handle(fd), level, 31, index) }); e != nil {
				return e
			}
			return setErr
		}}
		return d.DialContext(c, family, addr)
	}
	client := r.transport(dial)
	defer client.CloseIdleConnections()
	ip, err := r.lookupVia(ctx, "example.com", client)
	if err != nil {
		t.Fatal("tunnel DoH failed")
	}
	tr := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, DialContext: func(c context.Context, _, _ string) (net.Conn, error) {
		return dial(c, net.JoinHostPort(ip.String(), "443"))
	}}
	defer tr.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, "GET", "https://example.com/", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal("tunnel HTTPS failed")
	}
	defer resp.Body.Close()
	var first [1]byte
	if _, err = io.ReadFull(resp.Body, first[:]); err != nil || resp.StatusCode != 200 || resp.TLS == nil {
		t.Fatal("invalid HTTPS response")
	}
	now, err := net.InterfaceByName(adapter)
	if err != nil || now.Index != nic.Index || now.Flags&net.FlagUp == 0 {
		t.Fatal("network changed")
	}
}

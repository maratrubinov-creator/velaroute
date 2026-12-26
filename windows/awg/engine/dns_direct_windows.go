package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"math/bits"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var tcpOwners = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

func appPaths(dir string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "direct.json"))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || len(data) > 131072 {
		return nil, os.ErrInvalid
	}
	var paths []string
	if json.Unmarshal(data, &paths) != nil || len(paths) > 32 {
		return nil, os.ErrInvalid
	}
	for _, p := range paths {
		if !localExe(p) {
			return nil, os.ErrInvalid
		}
	}
	return paths, nil
}
func localExe(path string) bool {
	return len(path) > 6 && len(path) <= 1024 && filepath.IsAbs(path) && len(filepath.VolumeName(path)) == 2 &&
		path[1] == ':' && filepath.Clean(path) == path && !strings.ContainsAny(path[2:], ":\r\n\x00") && strings.EqualFold(filepath.Ext(path), ".exe")
}

// TCP_TABLE_OWNER_PID_ALL: exact client-side tuple, ESTABLISHED only.
func clientPID(table []byte, remote, local int) uint32 {
	if len(table) < 4 {
		return 0
	}
	n := int(binary.LittleEndian.Uint32(table))
	if n > (len(table)-4)/24 {
		return 0
	}
	for i := 0; i < n; i++ {
		row := table[4+i*24:]
		if binary.LittleEndian.Uint32(row) == 5 && binary.BigEndian.Uint32(row[4:]) == 0x7f000001 &&
			binary.BigEndian.Uint32(row[12:]) == 0x7f000001 && int(binary.BigEndian.Uint16(row[8:])) == remote &&
			int(binary.BigEndian.Uint16(row[16:])) == local {
			return binary.LittleEndian.Uint32(row[20:])
		}
	}
	return 0
}
func ownerPID(c *net.TCPConn) uint32 {
	var size uint32
	tcpOwners.Call(0, uintptr(unsafe.Pointer(&size)), 0, windows.AF_INET, 5, 0)
	if size < 4 || size > 16<<20 {
		return 0
	}
	buf := make([]byte, size)
	code, _, _ := tcpOwners.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, windows.AF_INET, 5, 0)
	if code != 0 {
		return 0
	}
	return clientPID(buf, int(c.RemoteAddr().(*net.TCPAddr).Port), int(c.LocalAddr().(*net.TCPAddr).Port))
}
func authorized(c *net.TCPConn, paths []string) bool {
	pid := ownerPID(c)
	if pid == 0 {
		return false
	}
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if e != nil {
		return false
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1025)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return false
	}
	path := windows.UTF16ToString(buf[:n])
	for _, p := range paths {
		if strings.EqualFold(path, p) {
			return ownerPID(c) == pid
		}
	}
	return false
}

// Capture the original IPv4 interface before the VPN installs routes.
// UDP connect selects a source address without transmitting a datagram.
func originalNIC() (net.Interface, error) {
	conn, e := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 443})
	if e != nil {
		return net.Interface{}, e
	}
	ip := conn.LocalAddr().(*net.UDPAddr).IP
	conn.Close()
	list, e := net.Interfaces()
	if e != nil {
		return net.Interface{}, e
	}
	for _, nic := range list {
		if nic.Flags&net.FlagUp == 0 || nic.Flags&net.FlagLoopback != 0 || nic.Name == "VelaRouteAWG" || nic.Name == "VelaRouteHY2" || nic.Name == "VelaRouteXR" {
			continue
		}
		addrs, _ := nic.Addrs()
		for _, a := range addrs {
			if v, _, _ := net.ParseCIDR(a.String()); ip.Equal(v) {
				return nic, nil
			}
		}
	}
	return net.Interface{}, os.ErrNotExist
}
func directDial(nic net.Interface) connectDNS {
	return func(ctx context.Context, addr string) (net.Conn, error) {
		dst, e := netip.ParseAddrPort(addr)
		if e != nil || dst.Port() != 443 || !publicV4(dst.Addr()) {
			return nil, os.ErrPermission
		}
		live, e := net.InterfaceByIndex(nic.Index)
		if e != nil || live.Name != nic.Name || live.Flags&net.FlagUp == 0 {
			return nil, os.ErrNotExist
		}
		d := net.Dialer{Control: func(_, _ string, rc syscall.RawConn) error {
			var err error
			if e := rc.Control(func(fd uintptr) {
				err = windows.SetsockoptInt(windows.Handle(fd), windows.IPPROTO_IP, 31, int(bits.ReverseBytes32(uint32(nic.Index))))
			}); e != nil {
				return e
			}
			return err
		}}
		return d.DialContext(ctx, "tcp4", addr)
	}
}
func publicV4(ip netip.Addr) bool {
	if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	a := ip.As4()
	return a[0] > 0 && a[0] < 224 && !(a[0] == 100 && a[1]&192 == 64) && !(a[0] == 198 && (a[1] == 18 || a[1] == 19))
}
func directTarget(req *http.Request) (string, error) {
	if req.Method != "CONNECT" || req.URL == nil || req.URL.User != nil || req.ContentLength != 0 || len(req.TransferEncoding) > 0 {
		return "", os.ErrInvalid
	}
	host, port, e := net.SplitHostPort(req.RequestURI)
	if e != nil || port != "443" || host == "" || len(host) > 253 || strings.ContainsAny(host, "/\\@?#% \t") {
		return "", os.ErrInvalid
	}
	return host, nil
}
func relayDirect(c *net.TCPConn, paths []string, r resolver, dial connectDNS) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(12 * time.Second))
	if !authorized(c, paths) {
		io.WriteString(c, "HTTP/1.1 403 Forbidden\r\n\r\n")
		return
	}
	limited := &io.LimitedReader{R: c, N: 16384}
	reader := bufio.NewReader(limited)
	req, e := http.ReadRequest(reader)
	if e != nil {
		return
	}
	host, e := directTarget(req)
	if e != nil {
		io.WriteString(c, "HTTP/1.1 405 CONNECT required\r\n\r\n")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	ip, e := netip.ParseAddr(host)
	if e != nil {
		client := r.transport(dial)
		defer client.CloseIdleConnections()
		ip, e = r.lookupVia(ctx, host, client)
	}
	if e != nil || !publicV4(ip) {
		io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
		return
	}
	upstream, e := dial(ctx, net.JoinHostPort(ip.String(), "443"))
	if e != nil {
		io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
		return
	}
	defer upstream.Close()
	if _, e = io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n"); e != nil {
		return
	}
	c.SetDeadline(time.Time{})
	limited.N = 1 << 62
	done := make(chan struct{})
	go func() {
		io.Copy(upstream, reader)
		if tcp, ok := upstream.(*net.TCPConn); ok {
			tcp.CloseWrite()
		}
		close(done)
	}()
	io.Copy(c, upstream)
	c.Close()
	upstream.Close()
	<-done
}
func startDirect(dir string) (func(), error) {
	paths, e := appPaths(dir)
	if e != nil || len(paths) == 0 {
		return func() {}, e
	}
	nic, e := originalNIC()
	if e != nil {
		return nil, e
	}
	ln, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 18081})
	if e != nil {
		return nil, e
	}
	limit := make(chan struct{}, 64)
	go func() {
		for {
			c, err := ln.AcceptTCP()
			if err != nil {
				return
			}
			id := activeProvider(dir)
			if id == 0 {
				c.Close()
				continue
			}
			select {
			case limit <- struct{}{}:
				go func() { defer func() { <-limit }(); relayDirect(c, paths, resolvers[id-1], directDial(nic)) }()
			default:
				c.Close()
			}
		}
	}()
	return func() { ln.Close() }, nil
}

package main

import (
	"bufio"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"testing"
)

func TestDirectOwner(t *testing.T) {
	ln, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	c, e := net.Dial("tcp4", ln.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	conn, e := ln.AcceptTCP()
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	p, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	if !authorized(conn, []string{p}) || authorized(conn, []string{p + ".other.exe"}) {
		t.Fatal("owner check")
	}
	if clientPID([]byte{1, 0, 0, 0}, 1, 2) != 0 {
		t.Fatal("short table")
	}
}
func TestDirectRules(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "::1", "10.1.1.1", "100.64.1.1", "169.254.169.254", "192.168.0.1", "0.0.0.0", "224.0.0.1"} {
		if publicV4(netip.MustParseAddr(ip)) {
			t.Fatal(ip)
		}
	}
	for _, p := range []string{"a.exe", "C:\\bad.txt", `\\host\share\app.exe`, `C:\folder\..\x.exe`} {
		if localExe(p) {
			t.Fatal(p)
		}
	}
	for _, line := range []string{"CONNECT example.org:443", "CONNECT example.org:80", "GET /", "CONNECT user@example.org:443"} {
		r, e := http.ReadRequest(bufio.NewReader(strings.NewReader(line + " HTTP/1.1\r\nHost: example.org\r\n\r\n")))
		if e == nil {
			_, e = directTarget(r)
		}
		if (e == nil) != (line == "CONNECT example.org:443") {
			t.Fatal(line, e)
		}
	}
}

func TestDirectTuple(t *testing.T) {
	table := []byte{1, 0, 0, 0, 5, 0, 0, 0, 127, 0, 0, 1, 0x12, 0x34, 0, 0, 127, 0, 0, 1, 0x46, 0xa1, 0, 0, 42, 0, 0, 0}
	if clientPID(table, 4660, 18081) != 42 || clientPID(table, 4661, 18081) != 0 || clientPID(table, 4660, 18082) != 0 {
		t.Fatal("port mapping")
	}
	table[8] = 10
	if clientPID(table, 4660, 18081) != 0 {
		t.Fatal("non-local peer")
	}
}

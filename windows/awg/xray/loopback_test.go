package main

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/core"
)

// Entirely local. The client has no direct outbound, and all test keys are ephemeral.
func TestRealityLoopback(t *testing.T) { testLocalVLESS(t, false) }
func TestXHTTPLoopback(t *testing.T) { testLocalVLESS(t, true) }

func testLocalVLESS(t *testing.T, xhttp bool) {
	tlsSite := httptest.NewUnstartedServer(http.NotFoundHandler())
	tlsSite.EnableHTTP2 = true
	tlsSite.StartTLS()
	defer tlsSite.Close()
	echo, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer echo.Close()
	go func() {
		c, e := echo.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(12 * time.Second))
		io.Copy(c, c)
	}()
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	key, e := ecdh.X25519().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	enc := base64.RawURLEncoding.EncodeToString
	const id = "12345678-1234-1234-1234-123456789abc"
	serverJSON := fmt.Sprintf(`{"log":{"loglevel":"none"},"inbounds":[{"listen":"127.0.0.1","port":%d,"protocol":"vless","settings":{"clients":[{"id":"%s","flow":"xtls-rprx-vision"}],"decryption":"none"},"streamSettings":{"network":"raw","security":"reality","realitySettings":{"target":"%s","serverNames":["example.com"],"privateKey":"%s","shortIds":["aabb"]}}}],"outbounds":[{"protocol":"freedom","settings":{"finalRules":[{"action":"allow","ip":["127.0.0.1"],"port":%d},{"action":"block"}]}}]}`, port, id, tlsSite.Listener.Addr(), enc(key.Bytes()), echo.Addr().(*net.TCPAddr).Port)
	link := fmt.Sprintf("vless://%s@127.0.0.1:%d?security=reality&sni=example.com&pbk=%s&sid=aabb&flow=xtls-rprx-vision", id, port, enc(key.PublicKey().Bytes()))
	if xhttp {
		sessionKey, err := ecdh.X25519().GenerateKey(rand.Reader)
		if err != nil { t.Fatal(err) }
		serverJSON = strings.Replace(serverJSON, `"network":"raw"`, `"network":"xhttp","xhttpSettings":{"path":"/test","mode":"stream-one"}`, 1)
		serverJSON = strings.Replace(serverJSON, `"decryption":"none"`, `"decryption":"mlkem768x25519plus.native.600s.`+enc(sessionKey.Bytes())+`"`, 1)
		link += "&type=xhttp&mode=stream-one&path=%2Ftest&fp=firefox&extra=%7B%22xmux%22%3A%7B%22maxConnections%22%3A2%7D%7D&encryption=mlkem768x25519plus.native.0rtt."+enc(sessionKey.PublicKey().Bytes())
	}
	server, e := core.StartInstance("json", []byte(serverJSON))
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	profile, e := parseVLESS(link, xhttp)
	if e != nil { t.Fatal(e) }
	out, e := encodeReality(profile)
	if e != nil {
		t.Fatal(e)
	}
	client, e := core.StartInstance("json", []byte(fmt.Sprintf(`{"log":{"loglevel":"none"},"outbounds":[%s]}`, out)))
	if e != nil {
		t.Fatal(e)
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	dest, e := xnet.ParseDestination("tcp:" + echo.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	c, e := core.Dial(ctx, client, dest)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	timer := time.AfterFunc(25*time.Second, func() { c.Close() })
	defer timer.Stop()
	const message = "VelaRoute loopback"
	if _, e = io.WriteString(c, message); e != nil {
		t.Fatal(e)
	}
	b := make([]byte, len(message))
	if _, e = io.ReadFull(c, b); e != nil || string(b) != message {
		t.Fatal("echo failed", e)
	}
}

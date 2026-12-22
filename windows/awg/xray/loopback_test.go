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
	"testing"
	"time"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/core"
)

// Entirely local. The client has no direct outbound, and all test keys are ephemeral.
func TestRealityLoopback(t *testing.T) {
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
	server, e := core.StartInstance("json", []byte(serverJSON))
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	out, e := realityOutbound(fmt.Sprintf("vless://%s@127.0.0.1:%d?security=reality&sni=example.com&pbk=%s&sid=aabb&flow=xtls-rprx-vision", id, port, enc(key.PublicKey().Bytes())))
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

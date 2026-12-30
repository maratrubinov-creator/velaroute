package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"os"
	"strconv"
	"sync"
	"time"

	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/core"
	_ "github.com/xtls/xray-core/main/distro/all"
)

type session struct {
	mu        sync.Mutex
	engine    *core.Instance
	transport *tunnelDNS
	cancel    context.CancelFunc
	done      chan struct{}
}

var active session

// Use the very same IP excluded by the platform. Preserve REALITY serverName.
func configFor(link string, ip netip.Addr, r resolver, windows bool) ([]byte, error) {
	if !ip.IsGlobalUnicast() || ip.Zone() != "" || ip.Is4In6() {
		return nil, errRealityLink
	}
	p, e := parseVLESS(link, !windows)
	if e != nil {
		return nil, e
	}
	if literal, err := netip.ParseAddr(p.Address); err == nil && literal != ip {
		return nil, errRealityLink
	}
	p.Address = ip.String()
	out, e := encodeReality(p)
	if e != nil {
		return nil, e
	}
	tun := map[string]any{"name": "VelaRouteXR", "mtu": 1400}
	if windows {
		tun["gateway"] = []string{"172.29.231.1/30", "fd8a:67b3:1::1/126"}
		tun["dns"] = []string{r.V4, r.V6}
		tun["autoSystemRoutingTable"] = []string{"0.0.0.0/1", "128.0.0.0/1", "::/1", "8000::/1"}
		tun["autoOutboundsInterface"] = "auto"
	}
	return json.Marshal(map[string]any{"log": map[string]string{"loglevel": "none"}, "inbounds": []any{map[string]any{"protocol": "tun", "settings": tun}}, "outbounds": []json.RawMessage{out}})
}
func (s *session) start(link string, ip netip.Addr, r resolver, fd int, report func(bool)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine != nil || fd != -1 && fd < 3 {
		return errRealityLink
	}
	b, e := configFor(link, ip, r, fd == -1)
	if e != nil {
		return e
	}
	defer clear(b)
	cfg, e := core.LoadConfig("json", bytes.NewReader(b))
	if e != nil {
		return errRealityLink
	}
	if fd >= 3 {
		if os.Setenv("xray.tun.fd", strconv.Itoa(fd)) != nil {
			return errRealityLink
		}
		defer os.Unsetenv("xray.tun.fd")
	}
	x, e := core.New(cfg)
	if e != nil {
		return errRealityLink
	}
	if e = x.Start(); e != nil {
		_ = x.Close()
		return errRealityLink
	}
	s.engine = x
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	s.done = make(chan struct{})
	s.transport = newTunnelDNS(r, false, func(ctx context.Context, addr string) (net.Conn, error) {
		d, e := xnet.ParseDestination("tcp:" + addr)
		if e != nil {
			return nil, e
		}
		return core.Dial(ctx, x, d)
	})
	go func() {
		defer close(s.done)
		for {
			ok := s.transport.probe(ctx)
			if ctx.Err() != nil {
				return
			}
			report(ok)
			delay := 30 * time.Second
			if !ok {
				delay = 8 * time.Second
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
		}
	}()
	return nil
}
func (s *session) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.engine == nil {
		return
	}
	s.cancel()
	s.transport.close()
	_ = s.engine.Close()
	<-s.done
	s.engine = nil
	s.transport = nil
	s.cancel = nil
	s.done = nil
}

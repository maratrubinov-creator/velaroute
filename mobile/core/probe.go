package main

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"
	"time"

	awg "github.com/amnezia-vpn/amneziawg-go/v3/tun"
	"github.com/sagernet/gvisor/pkg/buffer"
	"github.com/sagernet/gvisor/pkg/tcpip"
	"github.com/sagernet/gvisor/pkg/tcpip/adapters/gonet"
	"github.com/sagernet/gvisor/pkg/tcpip/header"
	"github.com/sagernet/gvisor/pkg/tcpip/link/channel"
	"github.com/sagernet/gvisor/pkg/tcpip/network/ipv4"
	"github.com/sagernet/gvisor/pkg/tcpip/stack"
	"github.com/sagernet/gvisor/pkg/tcpip/transport/tcp"
)

// Only the two TCP flows opened by the explicit exit check enter the
// temporary stack. Normal Android packets stay on the original TUN.
type probeTUN struct {
	awg.Device
	live atomic.Pointer[probeLink]
}
type probeLink struct {
	*channel.Endpoint
	source [4]byte
	flows  sync.Map
}
type flow struct {
	remote [4]byte
	port   uint16
}

func (p *probeLink) reply(b []byte) bool {
	if len(b) < 40 || b[0]>>4 != 4 || b[9] != 6 || [4]byte(b[16:20]) != p.source {
		return false
	}
	i := int(b[0]&15) * 4
	if i < 20 || i+20 > len(b) || binary.BigEndian.Uint16(b[i:]) != 443 {
		return false
	}
	_, ok := p.flows.Load(flow{[4]byte(b[12:16]), binary.BigEndian.Uint16(b[i+2:])})
	return ok
}
func (t *probeTUN) Write(bufs [][]byte, off int) (int, error) {
	p := t.live.Load()
	if p == nil {
		return t.Device.Write(bufs, off)
	}
	for i, b := range bufs {
		data := b[off:]
		if !p.reply(data) {
			if _, err := t.Device.Write(bufs[i:i+1], off); err != nil {
				return i, err
			}
			continue
		}
		pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{Payload: buffer.MakeWithData(append([]byte(nil), data...))})
		p.InjectInbound(ipv4.ProtocolNumber, pkt)
		pkt.DecRef()
	}
	return len(bufs), nil
}
func (t *probeTUN) Read(bufs [][]byte, sizes []int, off int) (int, error) {
	for {
		if p := t.live.Load(); p != nil {
			if pkt := p.Endpoint.Read(); pkt != nil {
				n := 0
				for _, part := range pkt.AsSlices() {
					n += copy(bufs[0][off+n:], part)
				}
				pkt.DecRef()
				if n < 40 {
					continue
				}
				data := bufs[0][off : off+n]
				i := int(data[0]&15) * 4
				if i < 20 || i+20 > n || data[9] != 6 || binary.BigEndian.Uint16(data[i+2:]) != 443 {
					continue
				}
				p.flows.Store(flow{[4]byte(data[16:20]), binary.BigEndian.Uint16(data[i:])}, true)
				sizes[0] = n
				return 1, nil
			}
		}
		n, e := t.Device.Read(bufs, sizes, off)
		if !errors.Is(e, os.ErrDeadlineExceeded) {
			return n, e
		}
		if err := t.File().SetReadDeadline(time.Time{}); err != nil {
			return 0, err
		}
	}
}

type wakeReader struct{ f *os.File }

func (w wakeReader) WriteNotify() { _ = w.f.SetReadDeadline(time.Now()) }

func (t *probeTUN) check(src netip.Addr, r resolver) string {
	if !src.Is4() || t.File() == nil {
		return ""
	}
	s := stack.New(stack.Options{NetworkProtocols: []stack.NetworkProtocolFactory{ipv4.NewProtocol}, TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol}})
	defer s.Close()
	p := &probeLink{Endpoint: channel.New(64, 1280, ""), source: src.As4()}
	if s.CreateNIC(1, p.Endpoint) != nil {
		return ""
	}
	addr := tcpip.ProtocolAddress{Protocol: ipv4.ProtocolNumber, AddressWithPrefix: tcpip.AddrFrom4(src.As4()).WithPrefix()}
	if s.AddProtocolAddress(1, addr, stack.AddressProperties{}) != nil {
		return ""
	}
	s.SetRouteTable([]tcpip.Route{{Destination: header.IPv4EmptySubnet, NIC: 1}})
	h := p.AddNotify(wakeReader{t.File()})
	defer p.RemoveNotify(h)
	if !t.live.CompareAndSwap(nil, p) {
		return ""
	}
	defer t.live.Store(nil)
	return exitInfo(r, func(ctx context.Context, dst string) (net.Conn, error) {
		a, e := netip.ParseAddrPort(dst)
		if e != nil || !a.Addr().Is4() || a.Port() != 443 {
			return nil, dnsError
		}
		return gonet.DialContextTCP(ctx, s, tcpip.FullAddress{NIC: 1, Addr: tcpip.AddrFrom4(a.Addr().As4()), Port: 443}, ipv4.ProtocolNumber)
	})
}

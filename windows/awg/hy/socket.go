package main
import ("net"; "net/netip"; "sync"
"github.com/apernet/hysteria/core/v2/client"
"github.com/apernet/hysteria/extras/v2/obfs")

type salamander string
func(s salamander) New(a net.Addr)(net.PacketConn,error){
 pc,e:=net.ListenUDP("udp",nil);if e!=nil{return nil,e}
 wrapped,e:=obfs.WrapPacketConnSalamander(pc,[]byte(s))
 if e!=nil{pc.Close();return nil,e}
 return wrapped,nil
}
// A reconnect attempt holds the upstream client's lock. Cancel its actual
// UDP socket before closing the TUN and waiting on the upstream client.
type serviceSocket struct{
 mu sync.Mutex
 stopped bool
 pc net.PacketConn
 password string
}
func (s *serviceSocket) New(a net.Addr)(net.PacketConn,error){
 s.mu.Lock();defer s.mu.Unlock()
 if s.stopped{return nil,net.ErrClosed}
 var pc net.PacketConn
 var err error
 if s.password!=""{pc,err=salamander(s.password).New(a)}else{pc,err=net.ListenUDP("udp",nil)}
 if err!=nil{return nil,err}
 s.pc=pc
 return pc,nil
}
func (s *serviceSocket) stop(){
 s.mu.Lock();s.stopped=true;pc:=s.pc;s.pc=nil;s.mu.Unlock()
 if pc!=nil{_ = pc.Close()}
}
func(p hyProfile) config(ip netip.Addr)*client.Config{
 c:=&client.Config{Auth:p.Password,ServerAddr:net.UDPAddrFromAddrPort(netip.AddrPortFrom(ip,uint16(p.Port))),
  TLSConfig:client.TLSConfig{ServerName:p.SNI}}
 if p.Obfs!=""{c.ConnFactory=salamander(p.Obfs)}
 return c
}

// Abort only the stale socket. The reconnectable client remains usable.
func (s *serviceSocket) resume(){
 s.mu.Lock();pc:=s.pc;s.pc=nil;s.mu.Unlock()
 if pc!=nil{_ = pc.Close()}
}

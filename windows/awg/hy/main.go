package main
import (
 "context"
 "strconv"
 "net"
 "net/netip"
 "time"
 "sync"
 "github.com/apernet/hysteria/app/v2/internal/tun"
 "github.com/apernet/hysteria/core/v2/client"
 "github.com/apernet/hysteria/extras/v2/obfs"
 "os"
 "path/filepath"
 "strings"
 "unsafe"
 "golang.org/x/sys/windows"
 "golang.org/x/sys/windows/svc"
)
type service struct{}
func main(){if len(os.Args)!=2||os.Args[1]!="service"{os.Exit(1)};if svc.Run("AmneziaWGTunnel$VelaRouteAWG",service{})!=nil{os.Exit(1)}}
func loadProfile()(hyProfile,error){
 var p hyProfile
 pf,e:=windows.KnownFolderPath(windows.FOLDERID_ProgramFiles,0);if e!=nil{return p,e}
 data,e:=os.ReadFile(filepath.Join(pf,"VelaRouteAWG","VelaRouteAWG.conf.dpapi"));if e!=nil||len(data)==0{return p,os.ErrInvalid}
 in:=windows.DataBlob{Size:uint32(len(data)),Data:&data[0]};var out windows.DataBlob
 if e=windows.CryptUnprotectData(&in,nil,nil,0,nil,windows.CRYPTPROTECT_UI_FORBIDDEN,&out);e!=nil{return p,e}
 defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
 raw:=unsafe.Slice(out.Data,out.Size);defer clear(raw)
 s,ok:=strings.CutPrefix(string(raw),hyMarker);if !ok{return p,os.ErrInvalid}
 return parseHy(s)
}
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
func makeTun(c client.Client,ip netip.Addr,r resolver)*tun.Server{
 b:=&tun.Server{HyClient:c,IfName:"VelaRouteHY2",MTU:1400,Timeout:5*time.Minute,AutoRoute:true,
  Ready:make(chan struct{}),DNSAddress:[]netip.Addr{netip.MustParseAddr(r.V4),netip.MustParseAddr(r.V6)},
  Inet4Address:[]netip.Prefix{netip.MustParsePrefix("172.29.231.1/30")},
  Inet6Address:[]netip.Prefix{netip.MustParsePrefix("fd8a:67b3:1::1/126")},
  Inet4RouteAddress:[]netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")},
  Inet6RouteAddress:[]netip.Prefix{netip.MustParsePrefix("::/0")}}
 host:=[]netip.Prefix{netip.PrefixFrom(ip,ip.BitLen())}
 if ip.Is4(){b.Inet4RouteExcludeAddress=host}else{b.Inet6RouteExcludeAddress=host}
 return b
}
func(service) Execute(_ []string,requests <-chan svc.ChangeRequest,s chan<- svc.Status)(bool,uint32){
 s<-svc.Status{State:svc.StartPending,WaitHint:20000}
 p,e:=loadProfile();if e!=nil{return true,51}
 pf,e:=windows.KnownFolderPath(windows.FOLDERID_ProgramFiles,0);if e!=nil{return true,51}
 ctx,cancel:=context.WithTimeout(context.Background(),9*time.Second);defer cancel()
 r,ip,e:=endpoint(ctx,filepath.Join(pf,"VelaRouteAWG"),p.Host);if e!=nil{return true,52}
 socket:=&serviceSocket{password:p.Obfs}
 c,e:=client.NewReconnectableClient(func()(*client.Config,error){
  cfg:=p.config(ip);cfg.ConnFactory=socket;return cfg,nil
 },nil,true)
 if e!=nil{return true,53}
 defer c.Close()
 transport:=r.transport(func(ctx context.Context,addr string)(net.Conn,error){return c.TCP(addr)})
 defer transport.CloseIdleConnections()
 b:=makeTun(c,ip,r)
 b.Query=func(ctx context.Context,q []byte)([]byte,error){return r.exchange(ctx,transport,q)}
 defer b.Close()
 defer socket.stop()
 done:=make(chan error,1)
 go func(){done<-b.Serve()}()
 select{case <-b.Ready:case <-done:return true,54;case <-time.After(6*time.Second):return true,54}
 markProvider(filepath.Join(pf,"VelaRouteAWG"),r)
 // Only the HY2 transport can satisfy this probe. Never fall back to a direct connection.
 health:=filepath.Join(pf,"VelaRouteAWG","hy.health")
 probeCtx,stopProbe:=context.WithCancel(context.Background())
 defer stopProbe()
 go func(){
  for {
   _,err:=r.lookupVia(probeCtx,"example.com",transport)
   if probeCtx.Err()!=nil{return}
   result:="failed";if err==nil{result="ok"}
   _=os.WriteFile(health,[]byte(strconv.Itoa(os.Getpid())+" "+result),0600)
   select{case <-probeCtx.Done():return;case <-time.After(45*time.Second):}
  }
 }()
 running:=svc.Status{State:svc.Running,Accepts:svc.AcceptStop|svc.AcceptShutdown};s<-running
 for {
  var req svc.ChangeRequest
  select{case <-done:return true,54;case req=<-requests:}
  if req.Cmd==svc.Interrogate{s<-running}
  if req.Cmd==svc.Stop||req.Cmd==svc.Shutdown{break}
 }
 s<-svc.Status{State:svc.StopPending,WaitHint:10000}
 stopProbe()
 socket.stop()
 if b.Close()!=nil{return true,54}
 return false,0
}

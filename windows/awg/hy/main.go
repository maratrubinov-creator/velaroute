package main
import (
 "context"
 firewall "github.com/apernet/hysteria/app/v2/internal/velafw"
 "strconv"
 "net"
 "net/netip"
 "time"
 "github.com/apernet/hysteria/app/v2/internal/tun"
 "github.com/apernet/hysteria/core/v2/client"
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
 mode,err:=dnsMode(filepath.Join(pf,"VelaRouteAWG"));if err!=nil{return true,52}
 transport:=newTunnelDNS(r,mode==0,func(ctx context.Context,addr string)(net.Conn,error){return c.TCP(addr)})
 defer transport.close()
 stopDirect,err:=startDirect(filepath.Join(pf,"VelaRouteAWG"));if err!=nil{return true,56};defer stopDirect()
 b:=makeTun(c,ip,r)
 b.Query=transport.query
 defer b.Close()
 defer socket.stop()
 done:=make(chan error,1)
 go func(){done<-b.Serve()}()
 select{case <-b.Ready:case <-done:return true,54;case <-time.After(6*time.Second):return true,54}
 if _,err:=os.Stat(filepath.Join(pf,"VelaRouteAWG","guard.enabled"));err==nil{
  nic,err:=net.InterfaceByName("VelaRouteHY2");if err!=nil{return true,55}
  var luid uint64
  convert:=windows.NewLazySystemDLL("iphlpapi.dll").NewProc("ConvertInterfaceIndexToLuid")
  if ret,_,_:=convert.Call(uintptr(nic.Index),uintptr(unsafe.Pointer(&luid)));ret!=0||luid==0{return true,55}
  if firewall.EnableFirewall(luid,false,[]net.IP{net.ParseIP(r.V4),net.ParseIP(r.V6)})!=nil{return true,55}
  defer firewall.DisableFirewall()
 }else if !os.IsNotExist(err){return true,55}
 markProvider(filepath.Join(pf,"VelaRouteAWG"),r)
 // Only the HY2 transport can satisfy this probe. Never fall back to a direct connection.
 health:=filepath.Join(pf,"VelaRouteAWG","hy.health")
 wake:=make(chan struct{},1)
 probeCtx,stopProbe:=context.WithCancel(context.Background())
 defer stopProbe()
 go func(){
  failures:=0
  for {
   ok:=transport.probe(probeCtx)
   if probeCtx.Err()!=nil{return}
   result:="failed";if ok{result="ok";markProvider(filepath.Join(pf,"VelaRouteAWG"),transport.providers[transport.active.Load()])}
   _=os.WriteFile(health,[]byte(strconv.Itoa(os.Getpid())+" "+result),0600)
   delay:=45*time.Second
   if ok{failures=0}else{
    failures++;delay=10*time.Second
    if failures>=3{socket.resume();transport.close();failures=0;delay=20*time.Second}
   }
   select{case <-probeCtx.Done():return;case <-wake:case <-time.After(delay):}
  }
 }()
 running:=svc.Status{State:svc.Running,Accepts:svc.AcceptStop|svc.AcceptShutdown|svc.AcceptPowerEvent};s<-running
 for {
  var req svc.ChangeRequest
  select{case <-done:return true,54;case req=<-requests:}
  if req.Cmd==svc.PowerEvent&&req.EventType==18{
   socket.resume();transport.close()
   _=os.Remove(health)
   select{case wake<-struct{}{}:default:}
  }
  if req.Cmd==svc.Interrogate{s<-running}
  if req.Cmd==svc.Stop||req.Cmd==svc.Shutdown{break}
 }
 s<-svc.Status{State:svc.StopPending,WaitHint:10000}
 stopProbe()
 socket.stop()
 if b.Close()!=nil{return true,54}
 return false,0
}

package main
import "C"
import (
 "context"
 "net"
 "net/netip"
 "time"
 "strings"
 "strconv"
 "sync/atomic"
 "github.com/apernet/hysteria/app/v2/internal/tun"
 "github.com/apernet/hysteria/core/v2/client"
 "github.com/amnezia-vpn/amneziawg-go/v3/conn"
 "github.com/amnezia-vpn/amneziawg-go/v3/device"
 awg "github.com/amnezia-vpn/amneziawg-go/v3/tun"
)
func main(){}
// The service serializes prepare/connect/disconnect. Readers only see the current generation.
var shutdown func()
var health atomic.Pointer[atomic.Int32]
func monitor(check func(context.Context)bool)func(){
 ctx,cancel:=context.WithCancel(context.Background())
 value:=new(atomic.Int32);health.Store(value)
 go func(){
  for {
   if check(ctx){value.Store(1)}else{value.Store(2)}
   select{case <-ctx.Done():return;case <-time.After(30*time.Second):}
  }
 }()
 return cancel
}
func start(fd int,p *plan)error{
 if p.HY.Host==""{
  t,_,e:=awg.CreateUnmonitoredTUNFromFD(fd);if e!=nil{return e}
  d:=device.NewDevice(t,conn.NewStdNetBind(),device.NewLogger(device.LogLevelSilent,""))
  shutdown=d.Close
  if e=d.IpcSet(p.UAPI);e!=nil{return e}
  if e=d.Up();e!=nil{return e}
  cancel:=monitor(func(ctx context.Context)bool{
   state,err:=d.IpcGet();if err!=nil{return false}
   for line:=range strings.SplitSeq(state,"\n"){
    if v,ok:=strings.CutPrefix(line,"last_handshake_time_sec=");ok{
     ts,err:=strconv.ParseInt(v,10,64);age:=time.Now().Unix()-ts
     return err==nil&&ts>0&&age>=0&&age<180
    }
   }
   return false
  })
  shutdown=func(){cancel();d.Close()}
  return nil
 }
 sock:=&serviceSocket{password:p.HY.Obfs}
 c,e:=client.NewReconnectableClient(func()(*client.Config,error){
  cfg:=p.HY.config(p.IP);cfg.ConnFactory=sock;return cfg,nil
 },nil,true)
 if e!=nil{return e}
 r:=p.DNS
 transport:=newTunnelDNS(r,p.AutoDNS,func(ctx context.Context,addr string)(net.Conn,error){return c.TCP(addr)})
 b:=&tun.Server{FD:fd,HyClient:c,MTU:1400,Timeout:5*time.Minute,Ready:make(chan struct{}),
 DNSAddress:[]netip.Addr{netip.MustParseAddr(r.V4),netip.MustParseAddr(r.V6)},
 Inet4Address:[]netip.Prefix{netip.MustParsePrefix("172.29.231.1/30")},
 Inet6Address:[]netip.Prefix{netip.MustParsePrefix("fd8a:67b3:1::1/126")}}
 b.Query=transport.query
 cancel:=monitor(transport.probe)
 shutdown=func(){cancel();sock.stop();b.Close();transport.close();c.Close()}
 done:=make(chan error,1);go func(){done<-b.Serve()}()
 select{case <-b.Ready:return nil;case e:=<-done:return e;case <-time.After(8*time.Second):return invalid}
}

var current *plan

//export Prepare
func Prepare(data *C.char,size,mode C.int)*C.char{
 p,value,e:=prepare(C.GoStringN(data,size),byte(mode),mode<0)
 if e!=nil{return nil}
 if mode<=-2&&mode>=-5{
  ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
  if ip,e:=netip.ParseAddr(p.Host);e==nil{if ip.Zone()!=""||!ip.IsGlobalUnicast(){return nil};return C.CString(ip.String())}
  r,e:=chooseProvider(ctx,byte(-mode-2));if e!=nil{return nil}
  ip,e:=r.lookup(ctx,p.Host);if e!=nil||!ip.IsGlobalUnicast(){return nil}
  return C.CString(ip.String())
 }
 if mode>=0{current=p}
 return C.CString(value)
}

//export Connect
func Connect(fd C.int)C.int{
 if current==nil{return 0}
 // The OS has already switched to a fresh TUN. Release the old engine
 // only after the new descriptor and network plan are both available.
 if shutdown!=nil{shutdown();shutdown=nil;health.Store(nil)}
 if start(int(fd),current)!=nil{return 0}
 return 1
}

//export Disconnect
func Disconnect(){
 if shutdown!=nil{shutdown();shutdown=nil}
 health.Store(nil);current=nil
}

//export Health
func Health()C.int{
 if h:=health.Load();h!=nil{return C.int(h.Load())}
 return 0
}

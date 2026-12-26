package main
import "C"
import (
 "context"
 "encoding/json"
 "net"
 "net/netip"
 "time"
 "strings"
 "strconv"
 "sync/atomic"
 "runtime"
 "runtime/debug"
 "github.com/apernet/hysteria/app/v2/internal/tun"
 "github.com/apernet/hysteria/core/v2/client"
 "github.com/amnezia-vpn/amneziawg-go/v3/conn"
 "github.com/amnezia-vpn/amneziawg-go/v3/device"
 awg "github.com/amnezia-vpn/amneziawg-go/v3/tun"
)
func main(){}
// The service serializes prepare/connect/disconnect. Readers only see the current generation.
var shutdown func()
type exitProbe struct{run func()string}
var liveProbe atomic.Pointer[exitProbe]

//export ExitInfo
func ExitInfo()*C.char{
 p:=liveProbe.Load()
 if p==nil{return nil}
 result:=p.run()
 if result==""||p!=liveProbe.Load(){return nil}
 return C.CString(result)
}

var health atomic.Pointer[atomic.Int32]
type attempt struct{ctx context.Context;cancel context.CancelFunc}
var preparing atomic.Pointer[attempt]

// A stopped VPN process can remain cached by Android after heavy QUIC traffic.
// Invalidate deferred work on every new attempt, including rapid restarts.
type idleHeap struct{generation atomic.Uint64}
var heapTrim idleHeap
func(h *idleHeap) pending()func(uint64,func()){
 generation:=h.generation.Load()
 return func(resident uint64,release func()){
  if resident>=32<<20&&h.generation.Load()==generation{release()}
 }
}
func(h *idleHeap) schedule(){
 trim:=h.pending()
 time.AfterFunc(500*time.Millisecond,func(){
  var m runtime.MemStats
  runtime.ReadMemStats(&m)
  trim(m.HeapSys-m.HeapReleased,func(){
   // First age out pooled packet buffers, then collect the previous
   // generation and return idle spans if no new session has started.
   runtime.GC()
   trim(m.HeapSys-m.HeapReleased,debug.FreeOSMemory)
  })
 })
}

//export BeginAttempt
func BeginAttempt(){
 heapTrim.generation.Add(1)
 ctx,cancel:=context.WithCancel(context.Background())
 if old:=preparing.Swap(&attempt{ctx,cancel});old!=nil{old.cancel()}
}

//export CancelAttempt
func CancelAttempt(){if a:=preparing.Load();a!=nil{a.cancel()}}

func monitor(check func(context.Context)bool,fast bool)func(){
 ctx,cancel:=context.WithCancel(context.Background())
 value:=new(atomic.Int32);health.Store(value)
 go func(){
  for i:=0;ctx.Err()==nil;i++ {
   delay:=30*time.Second
   if check(ctx){value.Store(1);fast=false}else if fast&&i<12{delay=250*time.Millisecond}else{value.Store(2);delay=10*time.Second}
   select{case <-ctx.Done():return;case <-time.After(delay):}
  }
 }()
 return cancel
}
func start(fd int,p *plan)error{
 if p.HY.Host==""{
  t,_,e:=awg.CreateUnmonitoredTUNFromFD(fd);if e!=nil{return e}
  probe:=&probeTUN{Device:t}
  d:=device.NewDevice(probe,conn.NewStdNetBind(),device.NewLogger(device.LogLevelSilent,""))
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
  },true)
  liveProbe.Store(&exitProbe{func()string{return probe.check(p.Source,p.DNS)}})
  shutdown=func(){liveProbe.Store(nil);cancel();d.Close()}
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
 cancel:=monitor(transport.probe,false)
 liveProbe.Store(&exitProbe{func()string{return exitInfo(r,func(ctx context.Context,addr string)(net.Conn,error){return c.TCP(addr)})}})
 shutdown=func(){liveProbe.Store(nil);cancel();sock.stop();b.Close();transport.close();c.Close()}
 done:=make(chan error,1);go func(){done<-b.Serve()}()
 var abort <-chan struct{}
 if a:=preparing.Load();a!=nil{abort=a.ctx.Done()}
 select{case <-abort:return context.Canceled;case <-b.Ready:return nil;case e:=<-done:return e;case <-time.After(8*time.Second):return invalid}
}

var current *plan

//export Prepare
func Prepare(data *C.char,size,mode C.int)*C.char{
 ctx:=context.Background()
 if a:=preparing.Load();mode>=0&&a!=nil{ctx=a.ctx}
 p,value,e:=prepareWith(ctx,C.GoStringN(data,size),byte(mode),mode<0)
 if e!=nil{return nil}
 // Metadata only. Validation already parsed the endpoint without network I/O.
 if mode == -6 {return C.CString(profileHost(p.Host))}
 if mode<=-2&&mode>=-5{
  ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
  if ip,e:=netip.ParseAddr(p.Host);e==nil{if ip.Zone()!=""||!ip.IsGlobalUnicast(){return nil};return C.CString(ip.String())}
  _,ip,e:=resolveEndpoint(ctx,p.Host,byte(-mode-2),false,resolverLookup);if e!=nil||!ip.IsGlobalUnicast(){return nil}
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
 if start(int(fd),current)!=nil{
  if shutdown!=nil{shutdown();shutdown=nil}
  health.Store(nil)
  return 0
 }
 return 1
}

//export Disconnect
func Disconnect(){
 trim:=shutdown!=nil&&current!=nil&&current.HY.Host!=""
 if a:=preparing.Swap(nil);a!=nil{a.cancel()}
 if shutdown!=nil{shutdown();shutdown=nil}
 health.Store(nil);current=nil
 if trim{heapTrim.schedule()}
}

//export Health
func Health()C.int{
 if h:=health.Load();h!=nil{return C.int(h.Load())}
 return 0
}

//export Subscription
func Subscription(data *C.char,size,mode C.int)*C.char{
 if mode<0||int(mode)>len(resolvers){return nil}
 if size<1||size>16384{return nil}
 items,e:=downloadFeed(C.GoStringN(data,size),byte(mode));if e!=nil{return nil}
 b,e:=json.Marshal(items);if e!=nil{return nil}
 return C.CString(string(b))
}

//export DNSReport
func DNSReport()*C.char{return C.CString(dnsReport())}

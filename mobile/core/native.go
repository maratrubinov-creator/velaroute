package main
import "C"
import (
 "context"
 "net"
 "net/netip"
 "time"
 "github.com/apernet/hysteria/app/v2/internal/tun"
 "github.com/apernet/hysteria/core/v2/client"
 "github.com/amnezia-vpn/amneziawg-go/v3/conn"
 "github.com/amnezia-vpn/amneziawg-go/v3/device"
 awg "github.com/amnezia-vpn/amneziawg-go/v3/tun"
)
func main(){}
var shutdown func()
func start(fd int,p *plan)error{
 if p.HY.Host==""{
  t,_,e:=awg.CreateUnmonitoredTUNFromFD(fd);if e!=nil{return e}
  d:=device.NewDevice(t,conn.NewStdNetBind(),device.NewLogger(device.LogLevelSilent,""))
  shutdown=d.Close
  if e=d.IpcSet(p.UAPI);e!=nil{return e}
  return d.Up()
 }
 sock:=&serviceSocket{password:p.HY.Obfs}
 c,e:=client.NewReconnectableClient(func()(*client.Config,error){
  cfg:=p.HY.config(p.IP);cfg.ConnFactory=sock;return cfg,nil
 },nil,false)
 if e!=nil{return e}
 r:=p.DNS
 transport:=r.transport(func(ctx context.Context,addr string)(net.Conn,error){return c.TCP(addr)})
 b:=&tun.Server{FD:fd,HyClient:c,MTU:1400,Timeout:5*time.Minute,Ready:make(chan struct{}),
 DNSAddress:[]netip.Addr{netip.MustParseAddr(r.V4),netip.MustParseAddr(r.V6)},
 Inet4Address:[]netip.Prefix{netip.MustParsePrefix("172.29.231.1/30")},
 Inet6Address:[]netip.Prefix{netip.MustParsePrefix("fd8a:67b3:1::1/126")}}
 b.Query=func(ctx context.Context,q []byte)([]byte,error){return r.exchange(ctx,transport,q)}
 shutdown=func(){sock.stop();b.Close();transport.CloseIdleConnections();c.Close()}
 done:=make(chan error,1);go func(){done<-b.Serve()}()
 select{case <-b.Ready:return nil;case e:=<-done:return e;case <-time.After(8*time.Second):return invalid}
}

var current *plan

//export Prepare
func Prepare(data *C.char,size,mode C.int)*C.char{
 p,value,e:=prepare(C.GoStringN(data,size),byte(mode),mode<0)
 if e!=nil{return nil}
 if mode>=0{current=p}
 return C.CString(value)
}

//export Connect
func Connect(fd C.int)C.int{
 if current==nil||start(int(fd),current)!=nil{return 0}
 return 1
}

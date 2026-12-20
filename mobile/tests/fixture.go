package main
import (
 "crypto/tls"
 "crypto/x509"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "sync"
 "github.com/apernet/hysteria/core/v2/client"
 "github.com/apernet/hysteria/core/v2/server"
)

type testAuth struct{}
func(testAuth) Authenticate(_ net.Addr,p string,_ uint64)(bool,string){return p=="test","ci"}
type localOnly struct{dns string}
func(o localOnly) TCP(_ *server.RequestInfo,addr string)(net.Conn,error){
 switch addr{
 case "192.0.2.11:38081","[2001:db8::11]:38081":
  c,s:=net.Pipe()
  go func(){defer s.Close();io.Copy(s,s)}()
  return c,nil
 case "9.9.9.9:443":return net.Dial("tcp",o.dns)
 }
 return nil,net.ErrClosed
}
func(o localOnly) CheckUDP(_ *server.RequestInfo,addr string)error{
 if addr!="192.0.2.11:38082"{return net.ErrClosed};return nil
}
func(o localOnly) UDP(info *server.RequestInfo,addr string)(server.UDPConn,error){
 if e:=o.CheckUDP(info,addr);e!=nil{return nil,e}
 return &echoUDP{make(chan []byte,4),make(chan struct{}),sync.Once{}},nil
}
type echoUDP struct{ packets chan []byte;done chan struct{};once sync.Once }
func(e *echoUDP)ReadFrom(b []byte)(int,string,error){
 select{case data:=<-e.packets:return copy(b,data),"192.0.2.11:38082",nil;case <-e.done:return 0,"",net.ErrClosed}
}
func(e *echoUDP)WriteTo(b []byte,_ string)(int,error){
 select{case e.packets<-append([]byte(nil),b...):return len(b),nil;case <-e.done:return 0,net.ErrClosed}
}
func(e *echoUDP)Close()error{e.once.Do(func(){close(e.done)});return nil}

var once sync.Once
var fixtureAddr net.Addr
var roots *x509.CertPool
func localServer(cfg *client.Config){
 once.Do(func(){
  fixture:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
   q,err:=io.ReadAll(r.Body)
   if err!=nil||len(q)<17||r.URL.Path!="/dns-query"{w.WriteHeader(400);return}
   q[2]|=128;q[7]=1
   q=append(q,192,12,0,1,0,1,0,0,0,60,0,4,192,0,2,123)
   w.Header().Set("Content-Type","application/dns-message");w.Write(q)
  }))
  roots=x509.NewCertPool();roots.AddCert(fixture.Certificate())
  udp,e:=net.ListenPacket("udp4","127.0.0.1:0");if e!=nil{panic(e)}
  srv,e:=server.NewServer(&server.Config{Conn:udp,Outbound:localOnly{fixture.Listener.Addr().String()},Authenticator:testAuth{},TLSConfig:server.TLSConfig{Certificates:[]tls.Certificate{fixture.TLS.Certificates[0]}}})
  if e!=nil{panic(e)}
  go srv.Serve()
  fixtureAddr=udp.LocalAddr()
 })
 cfg.ServerAddr=fixtureAddr
 cfg.TLSConfig.ServerName="example.com"
 cfg.TLSConfig.RootCAs=roots
}
func localDNS(d *tunnelDNS){
 localServer(new(client.Config))
 for _,c:=range d.clients{
  tls:=c.Transport.(*http.Transport).TLSClientConfig
  tls.RootCAs=roots
  tls.ServerName="example.com"
 }
}

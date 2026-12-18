package main
import(
 "context"
 "net/http"
 "crypto/tls"
 "crypto/x509"
 "io"
 "net"
 "net/http/httptest"
 "net/netip"
 "testing"
 "time"
 "github.com/apernet/hysteria/core/v2/client"
 "github.com/apernet/hysteria/core/v2/server"
)
type testAuth struct{}
func(testAuth) Authenticate(_ net.Addr,p string,_ uint64)(bool,string){return p=="local-test","ci"}
func TestLocalExchange(t *testing.T){
 fixture:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q,e:=io.ReadAll(r.Body)
  if e!=nil||len(q)<12||r.URL.Path!="/dns-query"||r.Method!="POST"{w.WriteHeader(400);return}
  q[2]|=128
  if len(q)>17{q[7]=1;q=append(q,192,12,0,1,0,1,0,0,0,60,0,4,192,0,2,123)}
  w.Header().Set("Content-Type","application/dns-message");w.Write(q)
 }));defer fixture.Close()
 udp,e:=net.ListenPacket("udp4","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 defer udp.Close()
 srv,e:=server.NewServer(&server.Config{Conn:udp,Authenticator:testAuth{},TLSConfig:server.TLSConfig{Certificates:[]tls.Certificate{fixture.TLS.Certificates[0]}}})
 if e!=nil{t.Fatal(e)}
 defer srv.Close();go srv.Serve()
 p:=hyProfile{Password:"local-test",SNI:"example.com",Port:udp.LocalAddr().(*net.UDPAddr).Port}
 cfg:=p.config(netip.MustParseAddr("127.0.0.1"))
 cfg.TLSConfig.RootCAs=x509.NewCertPool();cfg.TLSConfig.RootCAs.AddCert(fixture.Certificate())
 c,_,e:=client.NewClient(cfg);if e!=nil{t.Fatal(e)}
 defer c.Close()
 r:=resolver{Host:"example.com",V4:"192.0.2.1"}
 doh:=r.transport(func(ctx context.Context,addr string)(net.Conn,error){
  if addr!="192.0.2.1:443"{return nil,dnsError}
  return c.TCP(fixture.Listener.Addr().String())
 })
 defer doh.CloseIdleConnections()
 doh.Transport.(*http.Transport).TLSClientConfig.RootCAs=cfg.TLSConfig.RootCAs
 wire:=[]byte{1,2,1,0,0,1,0,0,0,0,0,0,0,0,1,0,1}
 answer,e:=r.exchange(context.Background(),doh,wire)
 if e!=nil||len(answer)!=len(wire)||answer[2]!=129{t.Fatal("DoH through original QUIC",e)}
 if ip,e:=r.lookupVia(context.Background(),"example.com",doh);e!=nil||ip.String()!="192.0.2.123"{t.Fatal("tunneled DNS check",e)}
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 go func(){s,e:=ln.Accept();if e==nil{defer s.Close();io.Copy(s,s)}}()
 conn,e:=c.TCP(ln.Addr().String());if e!=nil{t.Fatal(e)}
 defer conn.Close();conn.SetDeadline(time.Now().Add(5*time.Second))
 if _,e=conn.Write([]byte("vela"));e!=nil{t.Fatal(e)}
 reply:=make([]byte,4)
 if _,e=io.ReadFull(conn,reply);e!=nil||string(reply)!="vela"{t.Fatal("echo failed",e)}
}

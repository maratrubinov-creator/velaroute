package main
import(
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
 fixture:=httptest.NewTLSServer(nil);defer fixture.Close()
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
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 go func(){s,e:=ln.Accept();if e==nil{defer s.Close();io.Copy(s,s)}}()
 conn,e:=c.TCP(ln.Addr().String());if e!=nil{t.Fatal(e)}
 defer conn.Close();conn.SetDeadline(time.Now().Add(5*time.Second))
 if _,e=conn.Write([]byte("vela"));e!=nil{t.Fatal(e)}
 reply:=make([]byte,4)
 if _,e=io.ReadFull(conn,reply);e!=nil||string(reply)!="vela"{t.Fatal("echo failed",e)}
}

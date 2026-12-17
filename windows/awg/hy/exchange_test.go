package main
import (
 "context"
 "crypto/x509"
 "encoding/json"
 "encoding/pem"
 "fmt"
 "io"
 "net"
 "net/http/httptest"
 "testing"
 "time"
 M "github.com/sagernet/sing/common/metadata"
)
func TestLocalExchange(t *testing.T){
 tls:=httptest.NewTLSServer(nil);defer tls.Close()
 pair:=tls.TLS.Certificates[0]
 key,e:=x509.MarshalPKCS8PrivateKey(pair.PrivateKey);if e!=nil{t.Fatal(e)}
 cert:=string(pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:pair.Certificate[0]}))
 pk:=string(pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:key}))
 udp,e:=net.ListenPacket("udp4","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 port:=udp.LocalAddr().(*net.UDPAddr).Port;udp.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 server,_:=json.Marshal(obj{"inbounds":[]obj{{"type":"hysteria2","listen":"127.0.0.1","listen_port":port,"users":[]obj{{"password":"local-test"}},"tls":obj{"enabled":true,"certificate":cert,"key":pk}}},"outbounds":[]obj{{"type":"direct"}}})
 srv,e:=instance(ctx,server);if e!=nil{t.Fatal(e)}
 if e=srv.Start();e!=nil{t.Fatal(e)};defer srv.Close()
 p,e:=parseHy(fmt.Sprintf("hy2://local-test@127.0.0.1:%d?alpn=h3&security=tls&sni=example.com",port));if e!=nil{t.Fatal(e)}
 data,e:=p.config();if e!=nil{t.Fatal(e)}
 var config struct{Outbounds []obj `json:"outbounds"`}
 if e=json.Unmarshal(data,&config);e!=nil{t.Fatal(e)}
 config.Outbounds[0]["tls"].(map[string]any)["certificate"]=cert
 data,_=json.Marshal(config)
 client,e:=instance(ctx,data);if e!=nil{t.Fatal(e)}
 if e=client.Start();e!=nil{t.Fatal(e)};defer client.Close()
 ln,e:=net.Listen("tcp4","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer ln.Close()
 go func(){c,e:=ln.Accept();if e==nil{defer c.Close();io.Copy(c,c)}}()
 conn,e:=client.Outbound().Default().DialContext(ctx,"tcp",M.ParseSocksaddr(ln.Addr().String()));if e!=nil{t.Fatal(e)}
 defer conn.Close();conn.SetDeadline(time.Now().Add(5*time.Second))
 if _,e=conn.Write([]byte("vela"));e!=nil{t.Fatal(e)}
 reply:=make([]byte,4)
 if _,e=io.ReadFull(conn,reply);e!=nil||string(reply)!="vela"{t.Fatal("echo failed",e)}
}

package main
import("net";"time";"github.com/apernet/hysteria/core/v2/client";"net/netip";"testing")
func TestHy(t *testing.T){
 for _,s:=range []string{"hy2://p%40ss@127.0.0.1:443/?sni=example.org#Test","hysteria2://test@127.0.0.1?obfs=salamander&obfs-password=abc"}{
  p,e:=parseHy(s);if e!=nil{t.Fatal(e)}
  c:=p.config(netip.MustParseAddr("127.0.0.1"))
  if c.Auth!=p.Password||c.TLSConfig.ServerName!=p.SNI||c.TLSConfig.InsecureSkipVerify||(p.Obfs!="")!=(c.ConnFactory!=nil){t.Fatal("original client settings")}
 }
 for _,s:=range []string{"hy2://example.org","hy2://p@example.org?insecure=1","hy2://p@example.org#bad%0Aname","hy2://p@example.org?obfs=salamander"}{if _,e:=parseHy(s);e==nil{t.Fatal("invalid link accepted")}}
}

func TestStopDuringHandshake(t *testing.T){
 blackhole,e:=net.ListenUDP("udp4",&net.UDPAddr{IP:net.IPv4(127,0,0,1)})
 if e!=nil{t.Fatal(e)}
 defer blackhole.Close()
 factory:=&serviceSocket{}
 cfg:=&client.Config{Auth:"fixture",ServerAddr:blackhole.LocalAddr(),ConnFactory:factory,TLSConfig:client.TLSConfig{ServerName:"example.com"}}
 c,e:=client.NewReconnectableClient(func()(*client.Config,error){return cfg,nil},nil,true)
 if e!=nil{t.Fatal(e)}
 done:=make(chan struct{})
 go func(){_,_=c.TCP("192.0.2.1:443");close(done)}()
 blackhole.SetReadDeadline(time.Now().Add(4*time.Second))
 if _,_,e=blackhole.ReadFrom(make([]byte,4096));e!=nil{t.Fatal(e)}
 factory.stop()
 select{case <-done:case <-time.After(2*time.Second):t.Fatal("handshake did not stop")}
 if _,e=factory.New(nil);e==nil{t.Fatal("shutdown allowed a new socket")}
 c.Close()
}

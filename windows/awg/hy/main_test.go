package main
import("net/netip";"testing")
func TestHy(t *testing.T){
 for _,s:=range []string{"hy2://p%40ss@127.0.0.1:443/?sni=example.org#Test","hysteria2://test@127.0.0.1?obfs=salamander&obfs-password=abc"}{
  p,e:=parseHy(s);if e!=nil{t.Fatal(e)}
  c:=p.config(netip.MustParseAddr("127.0.0.1"))
  if c.Auth!=p.Password||c.TLSConfig.ServerName!=p.SNI||c.TLSConfig.InsecureSkipVerify||(p.Obfs!="")!=(c.ConnFactory!=nil){t.Fatal("original client settings")}
 }
 for _,s:=range []string{"hy2://example.org","hy2://p@example.org?insecure=1","hy2://p@example.org#bad%0Aname","hy2://p@example.org?obfs=salamander"}{if _,e:=parseHy(s);e==nil{t.Fatal("invalid link accepted")}}
}

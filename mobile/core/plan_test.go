package main
import("testing";"net/netip";"strings";"encoding/base64")
func TestExclusion(t *testing.T){
 for _,s:=range []string{"192.0.2.9","2001:db8::9"}{
  a:=netip.MustParseAddr(s)
  var routes []string
  exclude(netip.PrefixFrom(a,0),a,&routes)
  if len(routes)!=a.BitLen(){t.Fatal("route count")}
  for _,route:=range routes{if netip.MustParsePrefix(route).Contains(a){t.Fatal("recursive route")}}
 }
}
func TestMobile(t *testing.T){
 k:=base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x",32)))
 raw:="[Interface]\nPrivateKey="+k+"\nAddress=10.4.0.2/32\nJc=3\n[Peer]\nPublicKey="+k+"\nEndpoint=192.0.2.9:443\nAllowedIPs=0.0.0.0/0"
 for _,value:=range []string{raw,"vpn://"+base64.RawURLEncoding.EncodeToString([]byte(raw)),"hy2://test@192.0.2.9:443?sni=example.org"}{
  _,j,e:=prepare(value,2,false)
  if e!=nil||!strings.Contains(j,"9.9.9.9")||strings.Contains(j,k)||strings.Contains(j,"test"){t.Fatal("mobile plan")}
 }
 for _,bad:=range []string{raw+"\nPostUp=unsafe",raw+"\n[Peer]","hy2://test@example.org?insecure=1"}{
  if _,_,e:=prepare(bad,1,true);e==nil{t.Fatal("unsafe config")}
 }
}

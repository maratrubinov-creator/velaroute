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
 for _,v:=range []string{"on","ON","true","1","off","OFF","false","0","maybe"}{
  input:=strings.Replace(raw,"[Peer]","RandomTrailers="+v+"\nDisableCookies="+v+"\n[Peer]",1)
  p,_,e:=prepare(input,2,true)
  if v=="maybe"{if e==nil{t.Fatal("invalid flag")};continue}
  want:="false";if v=="on"||v=="ON"||v=="true"||v=="1"{want="true"}
  if e!=nil||!strings.Contains(p.UAPI,"random_trailers="+want+"\n")||!strings.Contains(p.UAPI,"disable_cookies="+want+"\n"){t.Fatal(v)}
 }
 split:=strings.Replace(raw,"0.0.0.0/0","10.0.0.0/8",1)
 if _,_,e:=prepare(split,2,false);e==nil{t.Fatal("DNS outside allowed routes")}
 dual:=strings.Replace(strings.Replace(raw,"10.4.0.2/32","10.4.0.2/32, fd00::2/128",1),"0.0.0.0/0","0.0.0.0/0, ::/0",1)
 if _,j,e:=prepare(dual,2,false);e!=nil||!strings.Contains(j,"2620:fe::fe")||!strings.Contains(j,"9.9.9.9"){t.Fatal("dual-stack DNS")}
 for _,value:=range []string{raw,"vpn://"+base64.RawURLEncoding.EncodeToString([]byte(raw)),"hy2://test@192.0.2.9:443?sni=example.org"}{
  _,j,e:=prepare(value,2,false)
  if e!=nil||!strings.Contains(j,"9.9.9.9")||strings.Contains(j,k)||strings.Contains(j,"test"){t.Fatal("mobile plan")}
 }
 for _,bad:=range []string{raw+"\nPostUp=unsafe",raw+"\n[Peer]","hy2://test@example.org?insecure=1"}{
  if _,_,e:=prepare(bad,1,true);e==nil{t.Fatal("unsafe config")}
 }
}

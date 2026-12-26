package main
import("time";"testing";"context";"net/netip";"strings";"encoding/base64")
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

func TestMobileFastPath(t *testing.T){
 ctx:=context.Background()
 ip:=netip.MustParseAddr("192.0.2.9")
 for _,m:=range []byte{0,1,2,3}{
  _,got,e:=resolveEndpoint(ctx,ip.String(),m,true,nil)
  if e!=nil||got!=ip{t.Fatal("literal must not need DNS")}
 }
 canceled,cancel:=context.WithCancel(ctx);cancel()
 if _,_,e:=resolveEndpoint(canceled,"example.org",0,true,nil);e!=context.Canceled{t.Fatal("cancel")}
 calls:=0
 _,_,err:=resolveEndpoint(ctx,"example.org",2,true,func(_ context.Context,r resolver,h string)(netip.Addr,error){
  calls++;if r!=resolvers[1]||h!="example.org"{t.Fatal("manual provider")};return netip.Addr{},dnsError
 })
 if err==nil||calls!=1{t.Fatal("unexpected fallback")}
 r,got,e:=resolveEndpoint(ctx,"vpn.example",0,false,func(_ context.Context,r resolver,h string)(netip.Addr,error){
  if r!=resolvers[1]||h!="vpn.example"{return netip.Addr{},dnsError};return ip,nil
 })
 if e!=nil||got!=ip||r!=resolvers[1]{t.Fatal("auto fallback")}
}

func TestCancelActiveResolution(t *testing.T) {
 ctx, cancel := context.WithCancel(context.Background())
 defer cancel()
 entered := make(chan struct{},3)
 done := make(chan error,1)
 go func(){
  _,_,err:=resolveEndpoint(ctx,"vpn.example",0,true,func(ctx context.Context,r resolver,h string)(netip.Addr,error){
   entered<-struct{}{}
   <-ctx.Done()
   return netip.Addr{},ctx.Err()
  })
  done<-err
 }()
 select{case <-entered:case <-time.After(time.Second):t.Fatal("lookup did not start")}
 cancel()
 select{case err:=<-done:if err!=context.Canceled{t.Fatal(err)}
 case <-time.After(time.Second):t.Fatal("cancel waited for DNS timeout")}
}

func TestPlanGuardFamilies(t *testing.T) {
 k:=base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x",32)))
 raw:="[Interface]\nPrivateKey="+k+"\nAddress=10.4.0.2/32,fd00::2/128\n[Peer]\nPublicKey="+k+"\nEndpoint=192.0.2.9:443\nAllowedIPs="
 for _,routes:=range []string{"::/0","9.9.9.9/32","0.0.0.0/0, ::/0"} {
  _,plan,err:=prepare(raw+routes,2,false)
  if err!=nil||strings.Contains(plan,"\"Full\":true")!=strings.HasPrefix(routes,"0.0.0.0/0"){t.Fatal(routes,err)}
 }
}

func TestAutoDNSRespectsRoutes(t *testing.T){
 addr:=[]string{"10.4.0.2/32"}
 routes:=[]netip.Prefix{netip.MustParsePrefix("9.9.9.9/32")}
 usable:=func(r resolver,ip netip.Addr)bool{return len(tunnelServers(addr,routes,r,ip))>0}
 lookup:=func(context.Context,resolver,string)(netip.Addr,error){return netip.MustParseAddr("192.0.2.1"),nil}
 for _,host:=range []string{"vpn.example.com","192.0.2.9"}{
  r,_,err:=resolveRoutedEndpoint(context.Background(),host,0,false,lookup,usable)
  if err!=nil||r!=resolvers[1]{t.Fatal("unrouted DNS selected",host)}
 }
 if _,_,err:=resolveRoutedEndpoint(context.Background(),"9.9.9.9",0,false,lookup,usable);err==nil{t.Fatal("endpoint used as DNS")}
}

func TestIdleHeap(t *testing.T){
 var h idleHeap
 releases:=0
 release:=func(){releases++}
 pending:=h.pending()
 pending(8<<20,release)
 if releases!=0{t.Fatal("small heap")}
 h.generation.Add(1)
 pending(96<<20,release)
 if releases!=0{t.Fatal("stale trim after reconnect")}
 h.pending()(96<<20,release)
 if releases!=1{t.Fatal("idle heap not released")}
}

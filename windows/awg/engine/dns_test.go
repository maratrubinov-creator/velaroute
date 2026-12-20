package main
import("context";"testing";"net";"net/http";"net/netip")
func TestDNSPolicy(t *testing.T){
 ctx:=context.Background()
 for i,want:=range []string{"1.1.1.1","9.9.9.9","8.8.8.8"}{
  r,e:=selectDNS(ctx,byte(i+1),nil)
  if e!=nil||r.V4!=want||!netip.MustParseAddr(r.V6).Is6(){t.Fatal("fixed resolver")}
 }
 auto,e:=selectDNS(ctx,0,func(_ context.Context,r resolver)bool{return r.Host=="dns.quad9.net"})
 if e!=nil||auto.V4!="9.9.9.9"{t.Fatal("automatic resolver")}
 for _,v:=range []byte{0,4,255}{if _,e:=selectDNS(ctx,v,func(context.Context,resolver)bool{return false});e==nil{t.Fatal("unsafe fallback")}}
}

func TestTunnelDNSPolicy(t *testing.T){
 for _,auto:=range []bool{false,true}{
  d:=newTunnelDNS(resolvers[0],auto,nil)
  calls:=0
  fn:=func(_ context.Context,r resolver,_ *http.Client)error{
   calls++
   if r==resolvers[1]{return nil}
   return dnsError
  }
  e:=d.attempt(context.Background(),fn)
  if auto{
   if e!=nil||calls!=2{t.Fatal("failover")}
   if d.attempt(context.Background(),fn)!=nil||calls!=3{t.Fatal("sticky backup")}
  }else if e==nil||calls!=1{t.Fatal("fixed provider changed")}
  d.close()
 }
 var targets []string
 c:=resolvers[0].transport(func(ctx context.Context,addr string)(net.Conn,error){
   targets=append(targets,addr);return nil,dnsError
 })
 _,_=c.Transport.(*http.Transport).DialContext(context.Background(),"tcp","")
 if len(targets)!=2||targets[1]!="[2606:4700:4700::1111]:443"{t.Fatal(targets)}
}

func TestProfileHost(t *testing.T){
 for input,want:=range map[string]string{
  "vpn.example.org":"vpn.example.org","vpn.example.org.":"vpn.example.org",
  "192.0.2.7":"192.0.2.7","2001:db8::1":"2001:db8::1",
  "hy2://secret@example.org:443":"","user@example.org":"","a\tb":"","a\nb":"",
  "1.1.1.1:443":"","host/path":"","host?token=abc":"","fe80::1%12":"","":"","a..b":"",
 }{
  if got:=profileHost(input);got!=want{t.Errorf("%q: got %q, want %q",input,got,want)}
 }
}

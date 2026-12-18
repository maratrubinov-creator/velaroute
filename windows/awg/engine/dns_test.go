package main
import("context";"testing";"net/netip")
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

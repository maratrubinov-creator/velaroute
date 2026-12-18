package main
import("net/netip";"testing")
func TestEndpointRouting(t *testing.T){
 for _,addr:=range []string{"192.0.2.17","2001:db8::17"}{
  ip:=netip.MustParseAddr(addr)
  b:=makeTun(nil,ip,resolvers[1])
  excluded:=append(b.Inet4RouteExcludeAddress,b.Inet6RouteExcludeAddress...)
  if len(excluded)!=1||excluded[0]!=netip.PrefixFrom(ip,ip.BitLen())||!b.AutoRoute||
    b.Inet4RouteAddress[0].Bits()!=0||b.Inet6RouteAddress[0].Bits()!=0||
    b.DNSAddress[0].String()!="9.9.9.9"{t.Fatal("routing or resolver")}
 }
}

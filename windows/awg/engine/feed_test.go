package main
import("context";"encoding/base64";"net/netip";"testing")
func TestSubscription(t *testing.T){
 a:="hy2://test@192.0.2.9:443?sni=example.org#North"
 b:=a+"\r\n"+a+"\n"+a+"2"
 for _,s:=range []string{b,base64.StdEncoding.EncodeToString([]byte(b)),base64.RawURLEncoding.EncodeToString([]byte(b))}{
  items,e:=splitFeed(s);if e!=nil||len(items)!=2||items[1].Title!="North2"{t.Fatal("feed")}
 }
 for _,s:=range []string{"",a+"\ninvalid","https://example.com/nested","hy2://",a+"\nhttp://localhost"}{if _,e:=splitFeed(s);e==nil{t.Fatal("invalid feed accepted")}}
 for _,s:=range []string{"http://example.org","https://user@example.com","https://example.org/#test"}{if feedURL(s){t.Fatal("url")}}
 for _,s:=range []string{"127.0.0.1","169.254.169.254","::1","::ffff:10.1.1.2","100.64.0.1"}{if feedPublic(netip.MustParseAddr(s)){t.Fatal("local address")}}
}

func TestFeedDNSPolicy(t *testing.T){
 ctx:=context.Background()
 var calls []resolver
 lookup:=func(_ context.Context,r resolver,h string)[]netip.Addr{
  if h!="example.com"{t.Fatal("unexpected hostname")}
  calls=append(calls,r)
  ips:=[]netip.Addr{netip.MustParseAddr("::ffff:127.0.0.1")}
  if r==resolvers[1]{ips=append(ips,netip.MustParseAddr("192.0.2.1"),netip.MustParseAddr("2001:db8::1"))}
  return ips
 }
 if _,e:=feedAddresses(ctx,"example.com",1,lookup);e==nil||len(calls)!=1||calls[0]!=resolvers[0]{t.Fatal("manual fallback")}
 for _,mode:=range []byte{0,2}{
  calls=nil
  ips,e:=feedAddresses(ctx,"example.com",mode,lookup)
  if e!=nil||len(ips)!=2||!ips[0].Is4()||!ips[1].Is6()||calls[len(calls)-1]!=resolvers[1]{t.Fatal("invalid feed addresses")}
 }
 if _,e:=feedAddresses(ctx,"127.0.0.1",0,nil);e==nil{t.Fatal("loopback")}
 if _,e:=feedAddresses(ctx,"192.0.2.1",0,nil);e!=nil{t.Fatal("literal")}
 if _,e:=feedAddresses(ctx,"example.com",4,nil);e==nil{t.Fatal("invalid mode")}
}

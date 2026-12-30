package main
import("context";"encoding/base64";"net/netip";"strings";"testing")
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

func TestSubscriptionMixedXHTTP(t *testing.T){
 const v="vless://12345678-1234-1234-1234-123456789abc@example.com:443?"
 const x=v+"type=xhttp&security=reality&extra=%7B%7D#A"
 const y=v+"type=xhttp&security=tls&path=%2Ftest#B"
 const tcp=v+"type=tcp&security=reality&encryption=none&flow=xtls-rprx-vision&fp=firefox&sni=example.com&sid=0123456789abcdef&pbk=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA#C"
 const hy="hysteria2://demo:password@example.com:443/?sni=example.com#D"
 const tls=v+"type=xhttp&security=tls&path=%2Ftest&sni=example.com&mode=auto&fp=firefox&alpn=h2#E"
 const reality=v+"type=xhttp&security=reality&mode=stream-one&path=%2Ftest&sni=example.com&pbk=eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHg#F"
 const full=reality+"\n"+tls+"\n"+tcp+"\n"+hy
 for _,body:=range []string{full,base64.StdEncoding.EncodeToString([]byte(full))}{
  var skipped int
  rows,e:=splitFeedForClient(body,&skipped)
  if e!=nil||skipped!=0||len(rows)!=4||rows[0].Raw!=reality||rows[1].Raw!=tls{t.Fatal("XHTTP subscription")}
  if all,e:=splitFeed(body);e!=nil||len(all)!=4{t.Fatal("compatible XHTTP must import")}
 }
 const mixed=x+"\n"+y+"\n"+tcp+"\n"+hy
 for _,body:=range []string{mixed,base64.StdEncoding.EncodeToString([]byte(mixed))}{
  var skipped int
  rows,e:=splitFeedForClient(body,&skipped)
  if e!=nil||skipped!=2||len(rows)!=2||rows[0].Raw!=tcp||rows[1].Raw!=hy{t.Fatal("mixed subscription")}
  if _,e:=splitFeed(body);e==nil{t.Fatal("strict client must reject XHTTP")}
 }
 for _,body:=range []string{x+"\n"+y,mixed+"\n"+v+"type=tcp",mixed+"\nhttps://example.com",hy+"\n"+v+"type=xhttp&type=tcp"}{
  if _,e:=splitFeedForClient(body,new(int));e==nil{t.Fatal("unsafe or empty update")}
 }
 var oversized strings.Builder
 oversized.WriteString(hy)
 for i:=0;i<64;i++{oversized.WriteString("\n"+x+strings.Repeat("x",i))}
 if _,e:=splitFeedForClient(oversized.String(),new(int));e==nil{t.Fatal("limit excludes skipped profiles")}
}

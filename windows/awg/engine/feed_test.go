package main
import("encoding/base64";"net/netip";"testing")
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

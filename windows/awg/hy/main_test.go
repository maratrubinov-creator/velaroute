package main
import("context";"testing")
func TestHy(t *testing.T){
 for _,s:=range []string{"hy2://p%40ss@127.0.0.1:443/?sni=example.org#Test","hysteria2://test@127.0.0.1?obfs=salamander&obfs-password=abc"}{
  p,e:=parseHy(s);if e!=nil{t.Fatal(e)}
  data,e:=p.config();if e!=nil{t.Fatal(e)}
  ctx,cancel:=context.WithCancel(context.Background())
  b,e:=instance(ctx,data);if e!=nil{t.Fatal(e)}
  cancel();b.Close()
 }
 for _,s:=range []string{"hy2://example.org","hy2://p@example.org?insecure=1","hy2://p@example.org#bad%0Aname","hy2://p@example.org?obfs=salamander"}{if _,e:=parseHy(s);e==nil{t.Fatal("invalid link accepted")}}
}

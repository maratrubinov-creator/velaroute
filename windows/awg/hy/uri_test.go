package main
import "testing"

func TestURIParameters(t *testing.T) {
 for _,scheme:=range []string{"hy2","hysteria2"}{
  base:=scheme+"://test@vpn.example.org:443?"
  p,e:=parseHy(base+"alpn=h3&security=tls&sni=vpn.example.org#Sample_hy2-PC")
  if e!=nil||!p.H3||p.SNI!="vpn.example.org"||p.Label!="Sample_hy2-PC"||p.Port!=443{t.Fatal("H3 TLS URI")}
  for _,q:=range []string{"security=none","alpn=h2","alpn=h3&alpn=h2","security=tls&insecure=1","alpn=h3&unknown=1"}{
   if _,e=parseHy(base+q);e==nil{t.Fatal(q)}
  }
 }
}

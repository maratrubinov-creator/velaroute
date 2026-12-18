package main

import (
 "encoding/base64"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func TestLinks(t *testing.T){
 key:=base64.StdEncoding.EncodeToString([]byte(strings.Repeat("Z",32)))
 cfg:="[Interface]\nPrivateKey = "+key+"\nAddress = 192.0.2.1/32\n[Peer]\nPublicKey = "+key+"\nEndpoint = example.com:443\nAllowedIPs = 192.0.2.2/32\n"
 srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/big":w.Write([]byte(strings.Repeat("a",limit+1)))
  case "/redirect":http.Redirect(w,r,"/profile",302)
  case "/profile":w.Write([]byte(cfg))
  default:w.WriteHeader(404)
  }
 }))
 defer srv.Close()
 for link,want:=range map[string]int{srv.URL+"/profile":0,"amneziawg://"+base64.RawURLEncoding.EncodeToString([]byte(cfg)):0,srv.URL+"/big":29,srv.URL+"/redirect":28,srv.URL+"/missing":27,"http://example.com":26,"https://a:b@example.com/":26}{
  raw,code:=fromLink(link,srv.Client().Transport)
  if code!=want{t.Fatalf("expected %d, got %d",want,code)}
  if code==0{if _,err:=parse(raw);err!=nil||raw!=cfg{t.Fatal("bad profile")}}
 }
}

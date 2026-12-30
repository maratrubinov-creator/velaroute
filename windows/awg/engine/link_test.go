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

func TestSingleHTTPSProfile(t *testing.T){
 const x="vless://12345678-1234-1234-1234-123456789abc@example.com:443?security=tls&type=xhttp&sni=example.com&path=%2Ftest#Sample"
 const h="hy2://demo@example.com:443?sni=example.com#Sample"
 srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/x":w.Write([]byte("\ufeff"+x+"\r\n"))
  case "/h":w.Write([]byte(h))
  case "/nested":w.Write([]byte("https://"+r.Host+"/forbidden"))
  case "/multi":w.Write([]byte(x+"\n"+h))
  default:t.Error("unexpected request");http.Error(w,"unexpected",400)
  }
 }))
 defer srv.Close()
 tr:=srv.Client().Transport
 for path,want:=range map[string]string{"/x":xrMarker+x,"/h":hyMarker+h}{
  got,code:=singleProfile(srv.URL+path,"",true,tr)
  if code!=0||got!=want{t.Fatal("wrong protocol",path,code)}
 }
 if _,code:=singleProfile(srv.URL+"/nested","",true,tr);code!=26{t.Fatal("nested link")}
 if _,code:=singleProfile(srv.URL+"/forbidden","",false,tr);code!=26{t.Fatal("unconfirmed link")}
 if _,code:=singleProfile(srv.URL+"/multi","",true,tr);code==0{t.Fatal("multiple profiles accepted as one")}
}

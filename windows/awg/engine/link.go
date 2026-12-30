package main

import (
 "encoding/base64"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
)

// A file containing HTTPS requires an explicit UI choice before allowHTTPS is set.
// The downloaded body goes through the same local parser. Never fetch a second URL.
func singleProfile(raw,title string,allowHTTPS bool,transport http.RoundTripper)(string,int){
 clean:=func(s string)string{return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s),"\ufeff"))}
 raw=clean(raw)
 if allowHTTPS&&strings.HasPrefix(strings.ToLower(raw),"https://"){
  body,code:=fromLink(raw,transport)
  if code!=0{return "",code}
  raw=clean(body)
  allowHTTPS=false
 }
 if strings.HasPrefix(strings.ToLower(raw),"https://"){return "",26}
 if strings.HasPrefix(raw,"vless://"){
  if _,e:=parseRealityLink(raw);e!=nil{return "",211}
  return xrMarker+raw,0
 }
 if isHy(raw){
  if _,e:=parseHy(raw);e!=nil{return "",71}
  return hyMarker+raw,0
 }
 if title==""{title=keyTitle(raw)}
 if strings.HasPrefix(raw,"amneziawg://"){
  var code int
  raw,code=fromLink(raw,transport)
  if code!=0{return "",code}
 }else if allowHTTPS&&!strings.HasPrefix(raw,"vpn://")&&!native([]byte(raw))&&!strings.HasPrefix(raw,"{"){return "",26}
 text,err:=parseNamed(raw,&title)
 if err==subscription{return "",30};if err==unsupported{return "",21};if err!=nil{return "",20}
 if title!=""{text="# VelaRoute: "+title+"\n"+text}
 return text,0
}

func fromLink(input string, transport http.RoundTripper) (string,int) {
 s:=strings.TrimSpace(input)
 if native([]byte(s))||strings.HasPrefix(s,"{"){return s,0}
 switch {
 case strings.HasPrefix(s,"vpn://"):
  return s,0
 case strings.HasPrefix(s,"amneziawg://"):
  payload,_,_:=strings.Cut(strings.TrimPrefix(s,"amneziawg://"),"#")
  payload=strings.NewReplacer("+","-","/","_").Replace(strings.TrimRight(payload,"="))
  b,err:=base64.RawURLEncoding.DecodeString(payload)
  if err!=nil||len(b)>limit{return "",20}
  return string(b),0
 }
 u,err:=url.Parse(s)
 if err!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||len(s)>16384{return "",26}
 client:=http.Client{
  Timeout:12*time.Second, Transport:transport,
  CheckRedirect:func(_ *http.Request,_ []*http.Request)error{return http.ErrUseLastResponse},
 }
 resp,err:=client.Get(u.String())
 if err!=nil{return "",27}
 defer resp.Body.Close()
 if resp.StatusCode>=300&&resp.StatusCode<400{return "",28}
 if resp.StatusCode!=http.StatusOK{return "",27}
 body,err:=io.ReadAll(io.LimitReader(resp.Body,limit+1))
 if err!=nil{return "",27}
 if len(body)>limit{return "",29}
 return string(body),0
}

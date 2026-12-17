package main

import (
 "encoding/base64"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
)

// Only explicit link input can trigger a download. Never follow links in a file.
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

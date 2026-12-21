package main

import (
 "context"
 "encoding/base64"
 "io"
 "net"
 "net/http"
 "net/netip"
 "net/url"
 "strings"
 "time"
 "unicode/utf8"
)

type feedItem struct{ Title, Raw string }

func splitFeed(body string)([]feedItem,error){
 body=strings.TrimSpace(strings.TrimPrefix(body,"\ufeff"))
 if len(body)==0||len(body)>limit{return nil,invalid}
 if !strings.Contains(body,"://")&&!native([]byte(body))&&!strings.HasPrefix(body,"{"){
  s:=strings.NewReplacer("+","-","/","_").Replace(strings.TrimRight(body,"="))
  b,e:=base64.RawURLEncoding.DecodeString(s);if e!=nil{return nil,invalid}
  body=strings.TrimSpace(string(b))
 }
 if !utf8.ValidString(body)||strings.ContainsRune(body,0){return nil,invalid}
 lines:=strings.Split(body,"\n")
 if native([]byte(body))||strings.HasPrefix(body,"{"){lines=[]string{body}}
 seen:=map[string]bool{}
 var out []feedItem
 for _,line:=range lines{
  raw:=strings.TrimSpace(line)
  if raw==""{continue}
  if len(raw)>262144||len(out)>=64{return nil,invalid}
  if seen[raw]{continue};seen[raw]=true
  title:=keyTitle(raw)
  if strings.HasPrefix(raw,"vless://"){
   p,e:=parseRealityLink(raw);if e!=nil{return nil,invalid};title=p.Name
  }else if isHy(raw){
   h,e:=parseHy(raw);if e!=nil{return nil,e};title=h.Label
  }else{
   if strings.HasPrefix(raw,"amneziawg://"){raw="vpn://"+strings.TrimPrefix(raw,"amneziawg://")}
   if !strings.HasPrefix(raw,"vpn://")&&!native([]byte(raw))&&!strings.HasPrefix(raw,"{"){return nil,invalid}
   text,e:=parseNamed(raw,&title);if e!=nil{return nil,e}
   if len(text)>262144{return nil,invalid}
   raw=text
   if title==""{title="AmneziaWG"}
  }
  out=append(out,feedItem{title,raw})
 }
 if len(out)==0{return nil,invalid}
 return out,nil
}
func feedURL(s string)bool{
 u,e:=url.Parse(s)
 return e==nil&&len(s)<=16384&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.Fragment==""
}
func feedPublic(ip netip.Addr)bool{
 ip=ip.Unmap()
 if !ip.IsGlobalUnicast()||ip.IsPrivate()||ip.Zone()!=""{return false}
 for _,prefix:=range []string{"100.64.0.0/10","198.18.0.0/15","192.0.0.0/24","240.0.0.0/4","64:ff9b::/96","2002::/16"}{
  if netip.MustParsePrefix(prefix).Contains(ip){return false}
 }
 return true
}
func downloadFeed(s string)([]feedItem,error){
 if !feedURL(s){return nil,invalid}
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
 tr:=&http.Transport{DisableKeepAlives:true,MaxResponseHeaderBytes:32768,DialContext:func(ctx context.Context,network,addr string)(net.Conn,error){
  host,port,e:=net.SplitHostPort(addr);if e!=nil{return nil,invalid}
  ips,e:=net.DefaultResolver.LookupNetIP(ctx,"ip",host);if e!=nil{return nil,invalid}
  for _,ip:=range ips{
   if !feedPublic(ip){continue}
   d:=net.Dialer{Timeout:4*time.Second}
   if c,e:=d.DialContext(ctx,"tcp",net.JoinHostPort(ip.String(),port));e==nil{return c,nil}
  }
  return nil,invalid
 }}
 req,e:=http.NewRequestWithContext(ctx,"GET",s,nil);if e!=nil{return nil,invalid}
 req.Header.Set("User-Agent","VelaRoute/0.18")
 res,e:=tr.RoundTrip(req);if e!=nil{return nil,invalid};defer res.Body.Close()
 if res.StatusCode!=200{return nil,invalid}
 b,e:=io.ReadAll(io.LimitReader(res.Body,limit+1));if e!=nil||len(b)>limit{return nil,invalid}
 return splitFeed(string(b))
}

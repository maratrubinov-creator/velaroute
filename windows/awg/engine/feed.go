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
 "golang.org/x/net/dns/dnsmessage"
)

type feedItem struct{ Title, Raw string }

func splitFeed(body string)([]feedItem,error){
 return splitFeedForClient(body,nil)
}

// Only clients that report exclusions may skip XHTTP. Never reinterpret
// an unsupported transport as TCP or drop malformed supported profiles.
func splitFeedForClient(body string,skippedXHTTP *int)([]feedItem,error){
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
  if len(raw)>262144||len(seen)>=64{return nil,invalid}
  if seen[raw]{continue};seen[raw]=true
  if strings.HasPrefix(raw,"vless://"){
   u,e:=url.Parse(raw)
   if e!=nil||len(raw)>16384||u.User==nil||!realityUUID.MatchString(u.User.Username())||u.Hostname()==""||u.Port()==""{return nil,invalid}
   q,e:=url.ParseQuery(u.RawQuery)
   if e!=nil{return nil,invalid}
   if len(q["type"])==1&&q.Get("type")=="xhttp"{
    if p,err:=parseVLESS(raw,true);err==nil{out=append(out,feedItem{p.Name,raw});continue}
    if skippedXHTTP==nil{return nil,invalid}
    (*skippedXHTTP)++
    continue
   }
  }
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
func feedLookup(ctx context.Context,r resolver,host string)[]netip.Addr{
 client:=r.transport(nil);defer client.CloseIdleConnections()
 var ips []netip.Addr
 for _,typ:=range []dnsmessage.Type{dnsmessage.TypeA,dnsmessage.TypeAAAA}{
  rows,_:=r.lookupRecords(ctx,host,client,typ)
  ips=append(ips,rows...)
 }
 return ips
}

// Only the hostname is sent to DoH. Dial a checked literal, keeping the
// original URL for certificate verification. Never retry via system DNS.
func feedAddresses(ctx context.Context,host string,mode byte,lookup func(context.Context,resolver,string)[]netip.Addr)([]netip.Addr,error){
 if int(mode)>len(resolvers)||ctx.Err()!=nil{return nil,invalid}
 if ip,e:=netip.ParseAddr(host);e==nil{
  if !feedPublic(ip){return nil,invalid}
  return []netip.Addr{ip.Unmap()},nil
 }
 if profileHost(host)==""{return nil,invalid}
 providers:=resolvers[:]
 if mode!=0{providers=providers[mode-1:mode]}
 for _,r:=range providers{
  timeout:=2500*time.Millisecond
  if mode!=0{timeout=6*time.Second}
  sub,cancel:=context.WithTimeout(ctx,timeout)
  ips:=lookup(sub,r,host)
  cancel()
  if ctx.Err()!=nil{return nil,ctx.Err()}
  var safe []netip.Addr
  for _,ip:=range ips{if feedPublic(ip){safe=append(safe,ip.Unmap())}}
  if len(safe)>0{return safe,nil}
 }
 return nil,invalid
}
func downloadFeed(s string,mode byte)([]feedItem,error){
 return downloadFeedForClient(s,mode,nil)
}
func downloadFeedForClient(s string,mode byte,skippedXHTTP *int)([]feedItem,error){
 if !feedURL(s){return nil,invalid}
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
 tr:=&http.Transport{DisableKeepAlives:true,MaxResponseHeaderBytes:32768,DialContext:func(ctx context.Context,network,addr string)(net.Conn,error){
  host,port,e:=net.SplitHostPort(addr);if e!=nil{return nil,invalid}
  ips,e:=feedAddresses(ctx,host,mode,feedLookup);if e!=nil{return nil,invalid}
  for _,ip:=range ips{
   d:=net.Dialer{Timeout:4*time.Second}
   if c,e:=d.DialContext(ctx,"tcp",net.JoinHostPort(ip.String(),port));e==nil{return c,nil}
  }
  return nil,invalid
 }}
 req,e:=http.NewRequestWithContext(ctx,"GET",s,nil);if e!=nil{return nil,invalid}
 req.Header.Set("User-Agent","VelaRoute/0.19")
 res,e:=tr.RoundTrip(req);if e!=nil{return nil,invalid};defer res.Body.Close()
 if res.StatusCode!=200{return nil,invalid}
 b,e:=io.ReadAll(io.LimitReader(res.Body,limit+1));if e!=nil||len(b)>limit{return nil,invalid}
 return splitFeedForClient(string(b),skippedXHTTP)
}

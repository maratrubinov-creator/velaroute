package main

import (
 "bytes"
 "context"
 "crypto/tls"
 "errors"
 "io"
 "net"
 "net/http"
 "net/netip"
 "os"
 "path/filepath"
 "strings"
 "time"
 syncatomic "sync/atomic"

 "golang.org/x/net/dns/dnsmessage"
)

type resolver struct { Host, V4, V6 string }
var resolvers = [...]resolver{
 {"cloudflare-dns.com","1.1.1.1","2606:4700:4700::1111"},
 {"dns.quad9.net","9.9.9.9","2620:fe::fe"},
 {"dns.google","8.8.8.8","2001:4860:4860::8888"},
}
var dnsError=errors.New("DNS unavailable")
type connectDNS func(context.Context,string)(net.Conn,error)

// Fixed IP bootstrap, verified TLS hostname, no system DNS, proxy or redirects.
func (r resolver) transport(dial connectDNS)*http.Client{
 t:=&http.Transport{TLSClientConfig:&tls.Config{ServerName:r.Host,MinVersion:tls.VersionTLS12},
  DialContext:func(ctx context.Context,network,addr string)(net.Conn,error){
   if dial!=nil{
    c,e:=dial(ctx,net.JoinHostPort(r.V4,"443"))
    if e==nil||ctx.Err()!=nil{return c,e}
    return dial(ctx,net.JoinHostPort(r.V6,"443"))
   }
   d:=net.Dialer{Timeout:1800*time.Millisecond}
   c,e:=d.DialContext(ctx,"tcp",net.JoinHostPort(r.V4,"443"))
   if e!=nil{return d.DialContext(ctx,"tcp",net.JoinHostPort(r.V6,"443"))}
   return c,nil
  }}
 return &http.Client{Timeout:5*time.Second,Transport:t,CheckRedirect:func(*http.Request,[]*http.Request)error{return dnsError}}
}
func (r resolver) exchange(ctx context.Context,c *http.Client,wire []byte)([]byte,error){
 if len(wire)<12||len(wire)>65535{return nil,dnsError}
 req,e:=http.NewRequestWithContext(ctx,"POST","https://"+r.Host+"/dns-query",bytes.NewReader(wire));if e!=nil{return nil,e}
 req.Header.Set("Content-Type","application/dns-message");req.Header.Set("Accept","application/dns-message")
 resp,e:=c.Do(req);if e!=nil{return nil,e};defer resp.Body.Close()
 if resp.StatusCode!=200||!strings.HasPrefix(resp.Header.Get("Content-Type"),"application/dns-message"){return nil,dnsError}
 data,e:=io.ReadAll(io.LimitReader(resp.Body,65536))
 if e!=nil||len(data)<12||len(data)>65535||!bytes.Equal(data[:2],wire[:2])||data[2]&128==0{return nil,dnsError}
 return data,nil
}
func (r resolver) lookup(ctx context.Context,host string)(netip.Addr,error){
 if a,e:=netip.ParseAddr(host);e==nil{return a.Unmap(),nil}
 c:=r.transport(nil);defer c.CloseIdleConnections()
 return r.lookupVia(ctx,host,c)
}
func (r resolver) lookupVia(ctx context.Context,host string,c *http.Client)(netip.Addr,error){
 for _,typ:=range []dnsmessage.Type{dnsmessage.TypeA,dnsmessage.TypeAAAA}{
  ips,e:=r.lookupRecords(ctx,host,c,typ)
  if e!=nil{return netip.Addr{},e}
  if len(ips)>0{return ips[0],nil}
 }
 return netip.Addr{},dnsError
}

func (r resolver) lookupRecords(ctx context.Context,host string,c *http.Client,typ dnsmessage.Type)([]netip.Addr,error){
 name,e:=dnsmessage.NewName(strings.TrimSuffix(host,".")+".");if e!=nil{return nil,e}
 msg:=dnsmessage.Message{Header:dnsmessage.Header{RecursionDesired:true},Questions:[]dnsmessage.Question{{Name:name,Type:typ,Class:dnsmessage.ClassINET}}}
 q,e:=msg.Pack();if e!=nil{return nil,e}
 raw,e:=r.exchange(ctx,c,q);if e!=nil{return nil,e}
 var reply dnsmessage.Message
 if reply.Unpack(raw)!=nil||reply.RCode!=dnsmessage.RCodeSuccess||len(reply.Questions)!=1||reply.Questions[0]!=msg.Questions[0]{return nil,dnsError}
 var ips []netip.Addr
 for _,answer:=range reply.Answers{
  switch ip:=answer.Body.(type){
  case *dnsmessage.AResource:if typ==dnsmessage.TypeA{ips=append(ips,netip.AddrFrom4(ip.A))}
  case *dnsmessage.AAAAResource:if typ==dnsmessage.TypeAAAA{ips=append(ips,netip.AddrFrom16(ip.AAAA).Unmap())}
  }
 }
 return ips,nil
}
func selectDNS(ctx context.Context,mode byte,probe func(context.Context,resolver)bool)(resolver,error){
 if mode>=1&&int(mode)<=len(resolvers){return resolvers[mode-1],nil}
 if mode!=0{return resolver{},dnsError}
 ctx,cancel:=context.WithCancel(ctx);defer cancel()
 ch:=make(chan resolver,len(resolvers))
 for _,r:=range resolvers{go func(){if probe(ctx,r){ch<-r}else{ch<-resolver{}}}()}
 for range resolvers{select{case r:=<-ch:if r.Host!=""{return r,nil};case <-ctx.Done():return resolver{},ctx.Err()}}
 return resolver{},dnsError
}
func dnsMode(dir string)(byte,error){
 b,e:=os.ReadFile(filepath.Join(dir,"dns.mode"))
 if os.IsNotExist(e){return 0,nil}
 if e!=nil||len(b)!=1||int(b[0])>len(resolvers){return 0,dnsError}
 return b[0],nil
}
func chooseProvider(ctx context.Context,mode byte)(resolver,error){
 return selectDNS(ctx,mode,func(ctx context.Context,r resolver)bool{
  _,err:=r.lookup(ctx,"example.com")
  return err==nil
 })
}
func endpoint(ctx context.Context,dir,host string)(resolver,netip.Addr,error){
 mode,e:=dnsMode(dir);if e!=nil{return resolver{},netip.Addr{},e}
 if a,e:=netip.ParseAddr(host);e==nil&&a.IsLoopback()&&mode==0{mode=1}
 return resolveEndpoint(ctx,host,mode,false,resolverLookup)
}

// Only the provider ID crosses the service/UI boundary.
func markProvider(dir string,r resolver){
 for i,known:=range resolvers{
  if known==r{_ = os.WriteFile(filepath.Join(dir,"dns.active"),[]byte{byte(i+1)},0600);return}
 }
}
func activeProvider(dir string)byte{
 b,e:=os.ReadFile(filepath.Join(dir,"dns.active"))
 if e!=nil||len(b)!=1||int(b[0])>len(resolvers){return 0}
 return b[0]
}

// A fixed selection never crosses over to another provider. Every retry
// uses the same tunnel dialer; no system resolver or direct fallback.
type tunnelDNS struct{
 providers []resolver
 clients []*http.Client
 active syncatomic.Uint32
}
func newTunnelDNS(r resolver,auto bool,dial connectDNS)*tunnelDNS{
 d:=&tunnelDNS{providers:[]resolver{r}}
 if auto{for _,other:=range resolvers{if other!=r{d.providers=append(d.providers,other)}}}
 for _,p:=range d.providers{d.clients=append(d.clients,p.transport(dial))}
 return d
}
func(d *tunnelDNS)close(){for _,c:=range d.clients{c.CloseIdleConnections()}}
func(d *tunnelDNS)attempt(ctx context.Context,fn func(context.Context,resolver,*http.Client)error)error{
 start:=int(d.active.Load())
 for i:=range d.providers{
  if ctx.Err()!=nil{return ctx.Err()}
  n:=(start+i)%len(d.providers)
  timeout:=5*time.Second
  if len(d.providers)>1{timeout=1600*time.Millisecond}
  sub,cancel:=context.WithTimeout(ctx,timeout)
  e:=fn(sub,d.providers[n],d.clients[n])
  cancel()
  if e==nil{d.active.Store(uint32(n));return nil}
 }
 return dnsError
}
func(d *tunnelDNS)query(ctx context.Context,q []byte)([]byte,error){
 var answer []byte
 err:=d.attempt(ctx,func(c context.Context,r resolver,h *http.Client)error{
  result,e:=r.exchange(c,h,q)
  if e!=nil{return e}
  if len(d.providers)>1&&result[3]&15==2{return dnsError}
  answer=result
  return nil
 })
 return answer,err
}
func(d *tunnelDNS)probe(ctx context.Context)bool{
 return d.attempt(ctx,func(c context.Context,r resolver,h *http.Client)error{
  _,e:=r.lookupVia(c,"example.com",h);return e
 })==nil
}

// Only the configured endpoint host is safe for the profile list.
// Never resolve it or send a URI, credential, port or control byte to the UI.
func profileHost(host string) string {
 if ip,err:=netip.ParseAddr(host);err==nil {
  if ip.Zone()!=""{return ""}
  return ip.String()
 }
 host=strings.TrimSuffix(host,".")
 if len(host)>253{return ""}
 for _,label:=range strings.Split(host,"."){
  if len(label)==0||len(label)>63||label[0]=='-'||label[len(label)-1]=='-'{return ""}
  for _,c:=range label{
   if !(c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c=='-'||c=='_'){return ""}
  }
 }
 return host
}

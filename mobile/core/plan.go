package main

import (
 "context"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "net"
 "net/netip"
 "strconv"
 "strings"
 "time"
)

// The remaining Android parser validates individual UAPI keys, endpoint and routes.
func validateNative(s string)(string,error){return s,nil}

type plan struct {
 Source netip.Addr
 Host string
 AutoDNS bool
 HY hyProfile
 IP netip.Addr
 DNS resolver
 UAPI string
}
type network struct {
 Addresses, Routes, Servers []string
 MTU int
 Full bool
 Protocol string
}

func exclude(p netip.Prefix, host netip.Addr, routes *[]string) {
 p=p.Masked()
 if !p.Contains(host){*routes=append(*routes,p.String());return}
 n:=p.Bits()
 if n==host.BitLen(){return}
 raw:=p.Addr().AsSlice()
 raw[n/8]|=128>>uint(n%8)
 high,_:=netip.AddrFromSlice(raw)
 exclude(netip.PrefixFrom(p.Addr(),n+1),host,routes)
 exclude(netip.PrefixFrom(high,n+1),host,routes)
}

var fields=map[string]string{
 "privatekey":"private_key","publickey":"public_key","presharedkey":"preshared_key",
 "headerprotectionkey":"header_protection_key","persistentkeepalive":"persistent_keepalive_interval",
 "contentpaddingaddition":"content_padding_addition","rekeyaftertime":"rekey_after_time",
 "rekeytimeout":"rekey_timeout","rejectaftertime":"reject_after_time","keepalivetimeout":"keepalive_timeout",
 "maxhandshakeattempts":"max_handshake_attempts","randomtrailers":"random_trailers","disablecookies":"disable_cookies",
 "listenport":"listen_port",
}

func prepare(raw string,mode byte,validate bool)(*plan,string,error){
 return prepareWith(context.Background(),raw,mode,validate)
}
func prepareWith(parent context.Context,raw string,mode byte,validate bool)(*plan,string,error){
 raw=strings.TrimSpace(raw)
 if len(raw)>limit||strings.ContainsRune(raw,0){return nil,"",invalid}
 p:=new(plan)
 n:=network{MTU:1400,Protocol:"Hysteria 2"}
 var host,port string
 var allowed []netip.Prefix
 if isHy(raw){
  h,e:=parseHy(raw);if e!=nil{return nil,"",e}
  p.HY=h;host=h.Host
  n.Addresses=[]string{"172.29.231.1/30","fd8a:67b3:1::1/126"}
  allowed=[]netip.Prefix{netip.MustParsePrefix("0.0.0.0/0"),netip.MustParsePrefix("::/0")}
 }else{
  n.Protocol="AmneziaWG"
  if strings.HasPrefix(raw,"amneziawg://"){raw="vpn://"+strings.TrimPrefix(raw,"amneziawg://")}
  s,e:=parse(raw);if e!=nil{return nil,"",e}
  seen:=map[string]bool{}
  var local,peer strings.Builder
  section:=""
  for line:=range strings.SplitSeq(s,"\n"){
   if line==""{continue}
   k,v,ok:=strings.Cut(line,"=")
   k=strings.ToLower(strings.TrimSpace(k));v=strings.TrimSpace(v)
   if !ok{
    if k=="[interface]"&&section==""||k=="[peer]"&&section=="[interface]"{section=k;continue}
    return nil,"",invalid
   }
   if section==""||v==""||strings.ContainsRune(v,'\r'){return nil,"",invalid}
   isPeer:=k=="publickey"||k=="endpoint"||k=="allowedips"||k=="persistentkeepalive"||k=="presharedkey"
   if isPeer!=(section=="[peer]"){return nil,"",invalid}
   if seen[k]&&k!="address"&&k!="allowedips"&&k!="dns"{return nil,"",invalid}
   seen[k]=true
   switch k{
   case "dns":continue
   case "randomtrailers","disablecookies":
    switch strings.ToLower(v){
    case "on","true","1","t":v="true"
    case "off","false","0","f":v="false"
    default:return nil,"",invalid
    }
   case "endpoint":
    host,port,e=net.SplitHostPort(v)
    num,err:=strconv.ParseUint(port,10,16)
    if e!=nil||err!=nil||num==0||host==""{return nil,"",invalid}
    continue
   case "mtu":
    n.MTU,e=strconv.Atoi(v);if e!=nil||n.MTU<1280||n.MTU>9000{return nil,"",invalid}
    continue
   case "address","allowedips":
    for item:=range strings.SplitSeq(v,","){
     item=strings.TrimSpace(item)
     if a,err:=netip.ParseAddr(item);err==nil{item=netip.PrefixFrom(a,a.BitLen()).String()}
     prefix,err:=netip.ParsePrefix(item);if err!=nil||prefix.Addr().Is4In6(){return nil,"",invalid}
     if k=="address"{n.Addresses=append(n.Addresses,item)}else{allowed=append(allowed,prefix.Masked())}
    }
    continue
   case "privatekey","publickey","presharedkey","headerprotectionkey":
    key,err:=base64.StdEncoding.DecodeString(v)
    if err!=nil||len(key)!=32||((k=="privatekey"||k=="publickey")&&string(key)==string(make([]byte,32))){return nil,"",invalid}
    v=hex.EncodeToString(key)
   }
   field:=fields[k]
   if field==""{
    if !strings.Contains(" jc jmin jmax s1 s2 s3 s4 h1 h2 h3 h4 i1 i2 i3 i4 i5 "," "+k+" ")||strings.Contains(k," "){return nil,"",invalid}
    field=k
   }
   if k=="publickey"{p.UAPI="public_key="+v+"\n"}else if isPeer{peer.WriteString(field+"="+v+"\n")}else{local.WriteString(field+"="+v+"\n")}
  }
  if !seen["privatekey"]||!seen["publickey"]||host==""||len(allowed)==0||len(n.Addresses)==0{return nil,"",invalid}
  p.UAPI=local.String()+p.UAPI+peer.String()
  for _,prefix:=range allowed{p.UAPI+="allowed_ip="+prefix.String()+"\n"}
 }
 p.Host=host
 if validate{return p,n.Protocol,nil}
 ctx,cancel:=context.WithTimeout(parent,9*time.Second);defer cancel()
 r,ip,e:=resolveMobile(ctx,host,mode,p.HY.Host!="",func(ctx context.Context,r resolver,host string)(netip.Addr,error){return r.lookup(ctx,host)})
 if e!=nil||ip.Zone()!=""||!ip.IsGlobalUnicast(){return nil,"",invalid}
 p.IP=ip;p.DNS=r;p.AutoDNS=mode==0
 if port!=""{p.UAPI+="endpoint="+net.JoinHostPort(ip.String(),port)+"\n"}
 for _,prefix:=range allowed{
  if prefix.Bits()==0&&prefix.Addr().Is4(){n.Full=true}
  exclude(prefix,ip,&n.Routes)
  if len(n.Routes)>512{return nil,"",invalid}
 }
 for _,s:=range []string{r.V4,r.V6}{
  a:=netip.MustParseAddr(s)
  reachable:=false
  for _,addr:=range n.Addresses{if netip.MustParsePrefix(addr).Addr().BitLen()==a.BitLen(){reachable=true}}
  for _,prefix:=range allowed{if reachable&&prefix.Contains(a)&&ip!=a{n.Servers=append(n.Servers,s);break}}
 }
 if len(n.Servers)==0||len(n.Routes)==0{return nil,"",invalid}
 if n.Full{for _,a:=range n.Addresses{ip:=netip.MustParsePrefix(a).Addr();if ip.Is4(){p.Source=ip;break}}}
 data,e:=json.Marshal(n);return p,string(data),e
}

type lookupFunc func(context.Context,resolver,string)(netip.Addr,error)

// Race only when the preferred provider is slow. For a HY2 literal the
// tunnel itself can select a working DNS without a preflight network trip.
func resolveMobile(ctx context.Context,host string,mode byte,hy bool,lookup lookupFunc)(resolver,netip.Addr,error){
 if int(mode)>len(resolvers){return resolver{},netip.Addr{},dnsError}
 if ctx.Err()!=nil{return resolver{},netip.Addr{},ctx.Err()}
 ip,parseErr:=netip.ParseAddr(host)
 if mode!=0{
  r:=resolvers[mode-1]
  if parseErr==nil{return r,ip.Unmap(),nil}
  addr,err:=lookup(ctx,r,host);return r,addr,err
 }
 if parseErr==nil&&hy{return resolvers[0],ip.Unmap(),nil}
 target:=host
 if parseErr==nil{target="example.com"}
 type answer struct{r resolver;ip netip.Addr;err error}
 ctx,cancel:=context.WithCancel(ctx);defer cancel()
 ch:=make(chan answer,len(resolvers))
 start:=func(r resolver){go func(){addr,e:=lookup(ctx,r,target);ch<-answer{r,addr,e}}()}
 start(resolvers[0]);next:=1
 timer:=time.NewTimer(250*time.Millisecond);defer timer.Stop()
 for finished:=0;finished<len(resolvers);{
  select{
  case <-ctx.Done():return resolver{},netip.Addr{},ctx.Err()
  case a:=<-ch:
   if ctx.Err()!=nil{return resolver{},netip.Addr{},ctx.Err()}
   finished++
   if a.err==nil&&a.ip.IsGlobalUnicast(){
    if parseErr==nil{return a.r,ip.Unmap(),nil}
    return a.r,a.ip,nil
   }
  case <-timer.C:
  }
  if next<len(resolvers){start(resolvers[next]);next++;timer.Reset(250*time.Millisecond)}
 }
 return resolver{},netip.Addr{},dnsError
}

package main

import (
 "context"
 "fmt"
 "net/netip"
 "strings"
 "time"
)

func resolverLookup(ctx context.Context,r resolver,host string)(netip.Addr,error){
 return r.lookup(ctx,host)
}

type lookupFunc func(context.Context,resolver,string)(netip.Addr,error)

// Race only when the preferred provider is slow. For a HY2 literal the
// tunnel itself can select a working DNS without a preflight network trip.
func resolveEndpoint(ctx context.Context,host string,mode byte,hy bool,lookup lookupFunc)(resolver,netip.Addr,error){
 return resolveRoutedEndpoint(ctx,host,mode,hy,lookup,nil)
}

// Only auto selection may retry another provider. For literal endpoints
// the lookup result is a probe, not the address excluded from the TUN.
func resolveRoutedEndpoint(ctx context.Context,host string,mode byte,hy bool,lookup lookupFunc,usable func(resolver,netip.Addr)bool)(resolver,netip.Addr,error){
 if int(mode)>len(resolvers){return resolver{},netip.Addr{},dnsError}
 if ctx.Err()!=nil{return resolver{},netip.Addr{},ctx.Err()}
 ip,parseErr:=netip.ParseAddr(host)
 if mode!=0{
  r:=resolvers[mode-1]
  if parseErr==nil{return r,ip.Unmap(),nil}
  addr,err:=lookup(ctx,r,host);return r,addr,err
 }
 if parseErr==nil&&hy{
  for _,r:=range resolvers{if usable==nil||usable(r,ip.Unmap()){return r,ip.Unmap(),nil}}
  return resolver{},netip.Addr{},dnsError
 }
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
    addr:=a.ip.Unmap()
    if parseErr==nil{addr=ip.Unmap()}
    if usable==nil||usable(a.r,addr){return a.r,addr,nil}
   }
  case <-timer.C:
  }
  if next<len(resolvers){start(resolvers[next]);next++;timer.Reset(250*time.Millisecond)}
 }
 return resolver{},netip.Addr{},dnsError
}


func checkResolvers(ctx context.Context,lookup lookupFunc) string {
 type result struct { index int; text string }
 ch:=make(chan result,len(resolvers))
 names:=[len(resolvers)]string{"Cloudflare","Quad9","Google"}
 var rows [len(resolvers)]string
 for i,r:=range resolvers{
  rows[i]=names[i]+" — тайм-аут"
  go func(){
   start:=time.Now()
   addr,err:=lookup(ctx,r,"example.com")
   label:="нет ответа"
   if err==nil&&addr.IsGlobalUnicast()&&!addr.IsPrivate(){
    label=fmt.Sprintf("%d мс",max(int64(1),time.Since(start).Milliseconds()))
   }
   ch<-result{i,names[i]+" — "+label}
  }()
 }
 for range resolvers{
  select{
  case v:=<-ch:rows[v.index]=v.text
  case <-ctx.Done():return strings.Join(rows[:],"\n")
  }
 }
 return strings.Join(rows[:],"\n")
}
func dnsReport()string{
 ctx,cancel:=context.WithTimeout(context.Background(),6*time.Second)
 defer cancel()
 return checkResolvers(ctx,resolverLookup)
}

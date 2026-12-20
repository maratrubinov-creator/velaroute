package main

import (
 "context"
 "net/netip"
 "strings"
 syncatomic "sync/atomic"
 "testing"
 "time"
)

func TestResolverReport(t *testing.T){
 var calls syncatomic.Int32
 report:=checkResolvers(context.Background(),func(ctx context.Context,r resolver,host string)(netip.Addr,error){
  calls.Add(1)
  if host!="example.com"{t.Error("wrong test domain")}
  if r==resolvers[1]{return netip.Addr{},dnsError}
  if r==resolvers[2]{return netip.MustParseAddr("10.0.0.1"),nil}
  return netip.MustParseAddr("203.0.113.1"),nil
 })
 lines:=strings.Split(report,"\n")
 if calls.Load()!=3||len(lines)!=3||!strings.HasPrefix(lines[0],"Cloudflare — ")||!strings.HasSuffix(lines[0]," мс")||lines[1]!="Quad9 — нет ответа"||lines[2]!="Google — нет ответа"{t.Fatal(report)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Millisecond);defer cancel()
 report=checkResolvers(ctx,func(c context.Context,_ resolver,_ string)(netip.Addr,error){<-c.Done();return netip.Addr{},c.Err()})
 if strings.Count(report,"\n")!=2||strings.Contains(report," мс"){t.Fatal(report)}
}
func TestEndpointSingleLookup(t *testing.T){
 var n syncatomic.Int32
 want:=netip.MustParseAddr("192.0.2.1")
 r,ip,e:=resolveEndpoint(context.Background(),"vpn.example",0,false,func(c context.Context,r resolver,h string)(netip.Addr,error){
  n.Add(1)
  if h!="vpn.example"{t.Error("redundant DNS request")}
  return want,nil
 })
 if e!=nil||r!=resolvers[0]||ip!=want||n.Load()!=1{t.Fatal("unnecessary query")}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,_,e:=resolveEndpoint(ctx,"vpn.example",0,false,nil);e!=context.Canceled{t.Fatal("cancel")}
}

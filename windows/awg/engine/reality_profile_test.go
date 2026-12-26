package main

import (
 "testing"
 "encoding/base64"
 "strings"
)
func TestRealityFeed(t *testing.T) {
 link:="vless://12345678-1234-1234-1234-123456789abc@vpn.example.com:443?security=reality&sni=example.com&pbk="+base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("x",32)))+"#Test%20VPN"
 for _,input:=range []string{link,base64.StdEncoding.EncodeToString([]byte(link))}{
  rows,e:=splitFeed(input)
  if e!=nil||len(rows)!=1||rows[0].Raw!=link||rows[0].Title!="Test VPN"{t.Fatal("feed")}
 }
 if _,e:=splitFeed(link+"\nvless://invalid");e==nil{t.Fatal("partial feed")}
}

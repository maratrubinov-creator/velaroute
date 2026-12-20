package main

import (
 "encoding/base64"
 "strings"
 "testing"
)

func TestProfileEndpointDisplay(t *testing.T) {
 key:=base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x",32)))
 conf:="[Interface]\nPrivateKey="+key+"\nAddress=10.4.0.2/32\nJc=3\n[Peer]\nPublicKey="+key+"\nEndpoint=wg.example.org:443\nAllowedIPs=0.0.0.0/0"
 for raw,want:=range map[string]string{
  conf:"wg.example.org",
  "vpn://"+base64.RawURLEncoding.EncodeToString([]byte(conf)):"wg.example.org",
  "hy2://test@vpn.example.org:443?sni=other.example.org#Label":"vpn.example.org",
  "hy2://test@192.0.2.9:443?sni=other.example.org":"192.0.2.9",
 }{
  p,_,e:=prepare(raw,250,true)
  if e!=nil||profileHost(p.Host)!=want{t.Errorf("wrong endpoint for %s",want)}
 }
}

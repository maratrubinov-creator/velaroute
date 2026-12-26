package main

import(
 "net"
 "os"
 "path/filepath"
 "testing"
 "github.com/amnezia-vpn/amneziawg-windows/v3/conf"
)
func TestAWGAdapterDNS(t *testing.T){
 old:=root;defer func(){root=old}();root=t.TempDir()
 if e:=os.WriteFile(filepath.Join(root,"dns.mode"),[]byte{2},0600);e!=nil{t.Fatal(e)}
 c:=&conf.Config{Peers:[]conf.Peer{{Endpoint:conf.Endpoint{Host:"192.0.2.1",Port:443},AllowedIPs:[]conf.IPCidr{{IP:net.IPv4zero.To4(),Cidr:0}}}}}
 c.Interface.Addresses=[]conf.IPCidr{{IP:net.ParseIP("192.0.2.17").To4(),Cidr:32},{IP:net.ParseIP("2001:db8::2"),Cidr:128}}
 c.Interface.DNS=[]net.IP{net.ParseIP("192.0.2.99")}
 if e:=configureDNS(c);e!=nil{t.Fatal(e)}
 if len(c.Interface.DNS)!=2||c.Interface.DNS[0].String()!="9.9.9.9"||c.Interface.DNS[1].String()!="2620:fe::fe"{t.Fatal("unexpected DNS override")}
 ips:=c.Peers[0].AllowedIPs
 if len(ips)!=2||ips[0].Cidr!=0||ips[1].Cidr!=128||!ips[1].IP.Equal(c.Interface.DNS[1]){t.Fatal("routes")}
}

func TestGuardRequiresFullIPv4(t *testing.T) {
 c := &conf.Config{Peers: []conf.Peer{{}}}
 for _, test := range []struct{ ip string; bits uint8; want bool }{
  {"::",0,false},{"0.0.0.0",1,false},{"10.0.0.0",8,false},{"0.0.0.0",0,true},
 } {
  c.Peers[0].AllowedIPs = []conf.IPCidr{{IP:net.ParseIP(test.ip), Cidr:test.bits}}
  if guardAllowed(c)!=test.want { t.Fatal(test.ip,test.bits) }
 }
 c.Interface.TableOff = true
 if guardAllowed(c) { t.Fatal("routing disabled") }
 c.Interface.TableOff = false
 c.Peers = append(c.Peers,conf.Peer{})
 if guardAllowed(c) { t.Fatal("multiple peers") }
}

func TestAWGEndpointExcludedFromDNS(t *testing.T){
 old:=root;defer func(){root=old}();root=t.TempDir()
 if err:=os.WriteFile(filepath.Join(root,"dns.mode"),[]byte{2},0600);err!=nil{t.Fatal(err)}
 c:=&conf.Config{Peers:[]conf.Peer{{Endpoint:conf.Endpoint{Host:"9.9.9.9",Port:443}}}}
 c.Interface.Addresses=[]conf.IPCidr{{IP:net.ParseIP("192.0.2.17").To4(),Cidr:32}}
 if configureDNS(c)==nil{t.Fatal("endpoint used for direct DNS")}
 c.Interface.Addresses=append(c.Interface.Addresses,conf.IPCidr{IP:net.ParseIP("2001:db8::2"),Cidr:128})
 if err:=configureDNS(c);err!=nil||len(c.Interface.DNS)!=1||c.Interface.DNS[0].String()!="2620:fe::fe"{t.Fatal("safe IPv6 DNS lost",err)}
}

package main
import(
 "context"
 "net"
 "time"
 "github.com/amnezia-vpn/amneziawg-windows/v3/conf"
)
func configureDNS(c *conf.Config)error{
 if len(c.Peers)!=1{return dnsError}
 ctx,cancel:=context.WithTimeout(context.Background(),9*time.Second);defer cancel()
 peer:=&c.Peers[0]
 r,ip,e:=endpoint(ctx,root,peer.Endpoint.Host);if e!=nil{return e}
 markProvider(root,r)
 peer.Endpoint.Host=ip.String()
 c.Interface.DNS=nil;c.Interface.DNSSearch=nil
 for _,a:=range c.Interface.Addresses{
  dns:=net.ParseIP(r.V4).To4()
  if a.Bits()==128{dns=net.ParseIP(r.V6).To16()}
  if dns.Equal(net.IP(ip.AsSlice())){continue}
  c.Interface.DNS=append(c.Interface.DNS,dns)
  covered:=false
  for _,p:=range peer.AllowedIPs{n:=p.IPNet();if n.Contains(dns){covered=true;break}}
  if !covered{peer.AllowedIPs=append(peer.AllowedIPs,conf.IPCidr{IP:dns,Cidr:a.Bits()})}
 }
 if len(c.Interface.DNS)==0{return dnsError}
 return nil
}

func guardAllowed(c *conf.Config) bool {
 if c == nil || len(c.Peers) != 1 || c.Interface.TableOff { return false }
 for _, p := range c.Peers[0].AllowedIPs {
  if p.Cidr == 0 && p.IP.To4() != nil && p.IP.IsUnspecified() { return true }
 }
 return false
}

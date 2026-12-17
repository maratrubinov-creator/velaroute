package main
import (
 "encoding/json"
 "errors"
 "net"
 "net/url"
 "net/netip"
 "strconv"
 "strings"
 "unicode"
)
const hyMarker="# VelaRoute-HY2\n"
type hyProfile struct { Host,Password,SNI,Obfs,Label string; Port int; H3 bool }
func isHy(s string)bool{return strings.HasPrefix(s,"hy2://")||strings.HasPrefix(s,"hysteria2://")}
func parseHy(s string)(hyProfile,error){
 var p hyProfile
 bad:=errors.New("invalid Hysteria 2 link")
 u,e:=url.Parse(s)
 if e!=nil||len(s)>16384||!isHy(s)||u.User==nil||u.Hostname()==""||(u.Path!=""&&u.Path!="/")||strings.HasSuffix(u.Host,":"){return p,bad}
 q,e:=url.ParseQuery(u.RawQuery);if e!=nil{return p,bad}
 for k,values:=range q{
  if len(values)!=1{return p,bad}
  switch k {
  case "sni","obfs","obfs-password":
  case "security":
   if values[0]!="tls"{return p,bad}
  case "alpn":
   if values[0]!="h3"{return p,bad}
   p.H3=true
  case "insecure":
   if values[0]!="0"&&values[0]!="false"{return p,bad}
  default:return p,bad
  }
 }
 p.Host=u.Hostname();p.Port=443
 if u.Port()!=""{p.Port,e=strconv.Atoi(u.Port());if e!=nil||p.Port<1||p.Port>65535{return p,bad}}
 p.Password=u.User.Username()
 if pass,ok:=u.User.Password();ok{p.Password+=":"+pass}
 p.SNI=q.Get("sni");if p.SNI==""{p.SNI=p.Host}
 p.Obfs=q.Get("obfs-password")
 if p.Password==""||q.Get("obfs")!=""&&q.Get("obfs")!="salamander"||(p.Obfs!="")!=(q.Get("obfs")=="salamander"){return p,bad}
 for _,v:=range []string{p.Host,p.SNI,p.Password,p.Obfs,u.Fragment}{
  if strings.IndexFunc(v,func(r rune)bool{return unicode.IsControl(r)||unicode.In(r,unicode.Cf)})>=0{return p,bad}
 }
 p.Label=strings.TrimSpace(u.Fragment)
 if len(p.Label)>240||strings.Contains(p.Label,"://"){return p,bad}
 if p.Label==""{p.Label=p.Host}
 return p,nil
}
type obj=map[string]any
func (p hyProfile) config()([]byte,error){
 ips,e:=net.LookupIP(p.Host);if e!=nil||len(ips)==0{return nil,errors.New("DNS")}
 ip:=ips[0];for _,v:=range ips{if v.To4()!=nil{ip=v;break}}
 addr,ok:=netip.AddrFromSlice(ip);if !ok{return nil,errors.New("invalid endpoint")}
 addr=addr.Unmap()
 rules:=[]obj{{"port":53,"action":"hijack-dns"}}
 out:=obj{"type":"hysteria2","tag":"hy","server":ip.String(),"server_port":p.Port,"password":p.Password,"tls":obj{"enabled":true,"server_name":p.SNI}}
 if p.H3{out["tls"].(obj)["alpn"]=[]string{"h3"}}
 if p.Obfs!=""{out["obfs"]=obj{"type":"salamander","password":p.Obfs}}
 outputs:=[]obj{out}
 if addr.IsGlobalUnicast() && !addr.IsPrivate(){
  outputs=append(outputs,obj{"type":"direct","tag":"endpoint"})
  rules=append(rules,obj{"port":853,"action":"route","outbound":"hy"},
   obj{"network":"tcp","ip_cidr":[]string{netip.PrefixFrom(addr,addr.BitLen()).String()},"action":"route","outbound":"endpoint"})
 }
 return json.Marshal(obj{
  "log":obj{"disabled":true},
  "dns":obj{"servers":[]obj{{"type":"https","tag":"secure","server":"1.1.1.1","detour":"hy"}}},
  "inbounds":[]obj{{"type":"tun","interface_name":"VelaRouteHY2","address":[]string{"172.29.231.1/30","fd8a:67b3:1::1/126"},"mtu":1400,"stack":"system","auto_route":true,"strict_route":true}},
  "outbounds":outputs,
  "route":obj{"auto_detect_interface":true,"final":"hy","rules":rules},
 })
}

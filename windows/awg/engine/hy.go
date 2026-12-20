package main
import (
 "errors"
 "net/url"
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

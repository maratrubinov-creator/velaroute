package main

import (
 "bytes"
 "compress/zlib"
 "encoding/base64"
 "encoding/binary"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/url"
 "unicode"
 "strings"
 "github.com/amnezia-vpn/amneziawg-windows/v3/conf"
)
const name = "VelaRouteAWG"
const limit = 1<<20
var invalid=errors.New("invalid")
var subscription=errors.New("subscription requires an exported profile")
var unsupported=errors.New("unsupported")

type userFields struct {
 Username,ClientName,User,Name,Description string
 Snake string `json:"user_name"`
 ClientSnake string `json:"client_name"`
}
func safeTitle(values ...string)string{
 for _,v:=range values{
  v=strings.TrimSpace(v)
  if v==""||len(v)>240||strings.Contains(v,"://")||strings.IndexFunc(v,func(r rune)bool{return unicode.IsControl(r)||unicode.In(r,unicode.Cf)})>=0{continue}
  return v
 }
 return ""
}
func keyTitle(link string)string{
 if !strings.HasPrefix(link,"vpn://")&&!strings.HasPrefix(link,"amneziawg://"){return ""}
 _,s,_:=strings.Cut(link,"#")
 name,_:=url.PathUnescape(s)
 return safeTitle(name)
}
func unpack(s string)(string,error){return unpackNamed(s,nil)}
func unpackNamed(s string,title *string)(string,error){
 s,_,_=strings.Cut(s,"#")
 raw,err:=base64.RawURLEncoding.DecodeString(strings.TrimRight(strings.NewReplacer("+","-","/","_").Replace(s),"="))
 if err!=nil || len(raw)<5{return "",invalid}
 if len(raw)>limit{return "",invalid}
 if !native(raw)&&!json.Valid(raw){
  var size uint32
  if raw[0]!=0x78 {size=binary.BigEndian.Uint32(raw); raw=raw[4:]; if size>limit{return "",invalid}}
  z,e:=zlib.NewReader(bytes.NewReader(raw));if e!=nil{return "",invalid};defer z.Close()
  raw,e=io.ReadAll(io.LimitReader(z,limit+1))
  if e!=nil||len(raw)>limit||(size!=0&&int(size)!=len(raw)){return "",invalid}
 }
 if native(raw){return strings.TrimPrefix(string(raw),"\ufeff"),nil}
 var root struct{API json.RawMessage `json:"api_endpoint"`;Token json.RawMessage `json:"api_key"`;Config string;DNS1,DNS2 string; Containers []struct{Container string; Awg struct{Last json.RawMessage `json:"last_config"`}}}
 if json.Unmarshal(raw,&root)!=nil{return "",invalid}
 if len(root.Containers)==0&&native([]byte(root.Config)){return root.Config,nil}
 var profile string
 for _,c:=range root.Containers{
  if c.Container!="amnezia-awg"&&c.Container!="amnezia-awg2"&&c.Container!="amnezia-awg3"{continue}
  data:=c.Awg.Last
  var str string
  if json.Unmarshal(data,&str)==nil{data=[]byte(str)}
  var obj struct{Config string}
  if json.Unmarshal(data,&obj)!=nil||obj.Config==""{continue}
  if profile!=""{return "",unsupported}
  profile=obj.Config
  if title!=nil&&*title==""{
   var user,client userFields
   _=json.Unmarshal(raw,&user);_=json.Unmarshal(data,&client)
   *title=safeTitle(client.Username,client.Snake,client.ClientName,client.ClientSnake,client.User,user.Username,user.Snake,user.ClientName,user.ClientSnake,user.User,client.Name,user.Name,user.Description)
  }
 }
 if profile==""&&(len(root.API)>0||len(root.Token)>0){return "",subscription}
 if profile==""{return "",unsupported}
 for k,v:=range map[string]string{"$PRIMARY_DNS":root.DNS1,"$SECONDARY_DNS":root.DNS2}{
  if strings.Contains(profile,k){if net.ParseIP(v)==nil{return "",invalid};profile=strings.ReplaceAll(profile,k,v)}
 }
 return profile,nil
}
func native(data []byte)bool{
 b:=bytes.TrimSpace(bytes.TrimPrefix(data,[]byte("\ufeff")))
 return bytes.HasPrefix(b,[]byte("#"))||len(b)>=11&&bytes.EqualFold(b[:11],[]byte("[Interface]"))
}
func parse(s string)(string,error){return parseNamed(s,nil)}
func parseNamed(s string,title *string)(string,error){
 if len(s)>limit{return "",invalid}
 s=strings.TrimSpace(strings.TrimPrefix(s,"\ufeff"))
 if strings.HasPrefix(s,"{"){s="vpn://"+base64.RawURLEncoding.EncodeToString([]byte(s))}
 if strings.HasPrefix(s,"vpn://"){var e error;s,e=unpackNamed(s[6:],title);if e!=nil{return "",e}}
 if strings.ContainsRune(s,0){return "",invalid}
 var clean []string
 var comment string
 for _,line:=range strings.Split(s,"\n"){
  if title!=nil&&*title==""{
   trimmed:=strings.TrimSpace(line)
   if strings.EqualFold(trimmed,"[Peer]")&&comment!=""{*title=comment}
   comment=""
   if strings.HasPrefix(trimmed,"#")&&!strings.ContainsAny(trimmed,"=:"){comment=safeTitle(strings.TrimSpace(trimmed[1:]))}
  }
  line=strings.TrimSpace(strings.SplitN(line,"#",2)[0])
  if line==""{continue}
  k,_,_:=strings.Cut(line,"=")
  switch strings.ToLower(strings.TrimSpace(k)){case "preup","postup","predown","postdown","table":return "",unsupported}
  clean=append(clean,line)
 }
 s=strings.Join(clean,"\n")+"\n"
 c,e:=conf.FromWgQuick(s,name)
 if e!=nil||len(c.Peers)!=1||len(c.Interface.Addresses)==0||c.Interface.PrivateKey==(conf.Key{}){return "",invalid}
 p:=c.Peers[0]
 if p.PublicKey==(conf.Key{})||p.Endpoint.Host==""||p.Endpoint.Port==0||len(p.AllowedIPs)==0{return "",invalid}
 return s,nil
}

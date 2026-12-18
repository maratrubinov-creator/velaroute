package main

import (
 "archive/zip"
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"
)

// Only the Windows service binary is imported. Never extract paths or execute
// installer scripts from an archive. ABI 1 uses the existing DPAPI profile,
// dns.mode and SCM service entry point.
const portableName="VelaRoute-AWG-Windows-x64.zip"
type component struct{ ABI int; Tag, Version, Digest string }
type manifest struct{ Hysteria, Amnezia component }
var safeVersion=regexp.MustCompile("^[a-zA-Z0-9._+-]{1,48}$")
func componentFile(hy bool)string{if hy{return "VelaHy.exe"};return "VelaEngine.exe"}
func builtIn(hy bool)component{
 version:="3.1.20260814";if hy{version="2.13.0"}
 return component{1,current,version,""}
}
func (m component) valid()bool{
 return m.ABI==1&&tagPattern.MatchString(m.Tag)&&safeVersion.MatchString(m.Version)&&len(m.Digest)==64&&strings.Trim(m.Digest,"0123456789abcdef")==""
}
func (m component) matches(b []byte)bool{
 return len(b)>2&&len(b)<=maxSetup&&string(b[:2])=="MZ"&&fmt.Sprintf("%x",sha256.Sum256(b))==m.Digest
}
func metadataPath(hy bool)string{return filepath.Join(root,componentFile(hy)+".component")}
func cached(hy bool)component{
 b,e:=os.ReadFile(metadataPath(hy));var m component
 if e==nil&&json.Unmarshal(b,&m)==nil&&m.valid()&&newer(m.Tag){return m}
 return builtIn(hy)
}
func readComponent(data []byte,tag string,hy bool)(component,[]byte,error){
 z,e:=zip.NewReader(bytes.NewReader(data),int64(len(data)))
 if e!=nil{return component{},nil,invalid}
 read:=func(name string,max int64)([]byte,error){
  var file *zip.File
  for _,f:=range z.File{if f.Name==name{if file!=nil{return nil,invalid};file=f}}
  if file==nil||!file.Mode().IsRegular()||file.UncompressedSize64>uint64(max){return nil,invalid}
  stream,e:=file.Open();if e!=nil{return nil,e};defer stream.Close()
  b,e:=io.ReadAll(io.LimitReader(stream,max+1));if e!=nil||int64(len(b))>max{return nil,invalid}
  return b,nil
 }
 info,e:=read("components.json",4096);var all manifest
 if e!=nil||json.Unmarshal(info,&all)!=nil{return component{},nil,invalid}
 m:=all.Amnezia;if hy{m=all.Hysteria}
 if !m.valid()||m.Tag!=tag{return component{},nil,invalid}
 data,e=read(componentFile(hy),maxSetup)
 if e!=nil||!m.matches(data){return component{},nil,invalid}
 return m,data,nil
}
func binaryPath(m component)string{return filepath.Join(root,"core-"+m.Digest+".bin")}
func switchComponent(hy bool,m component,b []byte)error{
 if !m.valid()||!m.matches(b)||!later(m.Tag,cached(hy).Tag){return invalid}
 old:=cached(hy)
 if e:=atomic(binaryPath(m),b);e!=nil{return e}
 meta,_:=json.Marshal(m)
 if e:=atomic(metadataPath(hy),meta);e!=nil{os.Remove(binaryPath(m));return e}
 if old.valid()&&old.Digest!=m.Digest{os.Remove(binaryPath(old))}
 return nil
}
func componentUpdate(hy,reset bool)int{
 if prepare()!=nil{return 18}
 if reset{
  m:=cached(hy)
  if e:=os.Remove(metadataPath(hy));e!=nil&&!os.IsNotExist(e){return 18}
  if m.valid(){os.Remove(binaryPath(m))}
  return 96
 }
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 raw,e:=fetchUpdate(ctx,"latest",false,false);private:=e!=nil
 if private{raw,e=fetchUpdate(ctx,"latest",false,true)}
 var r release
 if e!=nil||json.Unmarshal(raw,&r)!=nil||r.Draft||r.Prerelease||!tagPattern.MatchString(r.Tag){return 92}
 if !later(r.Tag,cached(hy).Tag){return 90}
 for _,a:=range r.Assets{
  if a.Name!=portableName||a.ID<=0||a.Size<=0||a.Size>maxSetup{continue}
  b,e:=fetchUpdate(ctx,fmt.Sprintf("assets/%d",a.ID),true,private);if e!=nil{return 92}
  if a.Size!=int64(len(b))||a.Digest!=fmt.Sprintf("sha256:%x",sha256.Sum256(b)){return 93}
  m,data,e:=readComponent(b,r.Tag,hy);if e!=nil{return 94}
  if switchComponent(hy,m,data)!=nil{return 18}
  return 91
 }
 return 94
}

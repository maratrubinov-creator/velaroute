package main

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strconv"
 "strings"
 "syscall"
 "time"

 "golang.org/x/sys/windows"
)

const apiRoot="repos/maratrubinov-creator/velaroute/releases/"
const installer="VelaRoute-AWG-Setup-x64.exe"
const maxSetup=64<<20
var current="v0.11.0-awg.1"
var tagPattern=regexp.MustCompile("^v([0-9]{1,6})[.]([0-9]{1,6})[.]([0-9]{1,6})-awg[.]([0-9]{1,6})$")

func newer(tag string)bool{return later(tag,current)}
func later(tag,current string)bool{
 a,b:=tagPattern.FindStringSubmatch(tag),tagPattern.FindStringSubmatch(current)
 if len(a)!=5||len(b)!=5{return false}
 for i:=1;i<5;i++{
  x,_:=strconv.Atoi(a[i]);y,_:=strconv.Atoi(b[i])
  if x!=y{return x>y}
 }
 return false
}
type asset struct{
 ID int64
 Digest,Name string
 Size int64
}
type release struct{
 Tag string `json:"tag_name"`
 Draft,Prerelease bool
 Assets []asset
}
func (a asset)valid(b []byte)bool{
 return a.Name==installer&&a.Size>0&&a.Size<=maxSetup&&a.Size==int64(len(b))&&a.Digest==fmt.Sprintf("sha256:%x",sha256.Sum256(b))
}

// Only the fixed repository API can select an installer. Profiles and their
// links never enter this path. No credentials are passed to VelaRoute.
func fetchUpdate(ctx context.Context,path string,binary,private bool)([]byte,error){
 accept:="application/vnd.github+json";capBytes:=int64(2<<20)
 if binary{accept="application/octet-stream";capBytes=maxSetup}
 if private{
  base,e:=windows.KnownFolderPath(windows.FOLDERID_ProgramFiles,0);if e!=nil{return nil,e}
  gh:=filepath.Join(base,"GitHub CLI","gh.exe")
  cmd:=exec.CommandContext(ctx,gh,"api","--hostname","github.com","-H","Accept: "+accept,apiRoot+path)
  cmd.Dir=base
  cmd.Env=append(os.Environ(),"GH_PROMPT_DISABLED=1","GH_NO_UPDATE_NOTIFIER=1")
  cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
  out,e:=cmd.StdoutPipe();if e!=nil{return nil,e}
  if e=cmd.Start();e!=nil{return nil,e}
  data,e:=io.ReadAll(io.LimitReader(out,capBytes+1))
  if e!=nil||int64(len(data))>capBytes{cmd.Process.Kill();cmd.Wait();return nil,invalid}
  return data,cmd.Wait()
 }
 client:=http.Client{CheckRedirect:func(req *http.Request,via []*http.Request)error{
  if len(via)>3||req.URL.Scheme!="https"||!strings.HasSuffix(req.URL.Hostname(),".githubusercontent.com"){return invalid};return nil
 }}
 rootAPI:="repos/maratrubinov-creator/velaroute-windows/releases/"
 req,e:=http.NewRequestWithContext(ctx,"GET","https://api.github.com/"+rootAPI+path,nil);if e!=nil{return nil,e}
 req.Header.Set("Accept",accept)
 resp,e:=client.Do(req);if e!=nil{return nil,e};defer resp.Body.Close()
 if resp.StatusCode!=200{return nil,invalid}
 data,e:=io.ReadAll(io.LimitReader(resp.Body,capBytes+1))
 if int64(len(data))>capBytes{return nil,invalid}
 return data,e
}

func update(install bool)int{
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 raw,e:=fetchUpdate(ctx,"latest",false,false)
 private:=e!=nil
 if private{raw,e=fetchUpdate(ctx,"latest",false,true)}
 var r release
 if e!=nil||json.Unmarshal(raw,&r)!=nil||r.Draft||r.Prerelease||!tagPattern.MatchString(r.Tag){return 62}
 if !newer(r.Tag){return 60}
 for _,a:=range r.Assets{
  if a.Name!=installer||a.ID<=0||a.Size<=0||a.Size>maxSetup||len(a.Digest)!=71{continue}
  if !install{return 61}
  data,e:=fetchUpdate(ctx,fmt.Sprintf("assets/%d",a.ID),true,private)
  if e!=nil{return 62}
  if !a.valid(data){return 63}
  if prepare()!=nil{return 18}
  target:=filepath.Join(root,installer)
  if atomic(target,data)!=nil{return 18}
  cmd:=exec.Command(target);cmd.Dir=root
  if cmd.Start()!=nil{return 64}
  return 65
 }
 return 62
}

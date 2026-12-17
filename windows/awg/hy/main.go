package main
import (
 "context"
 "os"
 "path/filepath"
 "strings"
 "unsafe"
 box "github.com/sagernet/sing-box"
 "github.com/sagernet/sing-box/include"
 "github.com/sagernet/sing-box/option"
 "github.com/sagernet/sing/common/json"
 "golang.org/x/sys/windows"
 "golang.org/x/sys/windows/svc"
)
type service struct{}
func main(){if len(os.Args)!=2||os.Args[1]!="service"{os.Exit(1)};if svc.Run("AmneziaWGTunnel$VelaRouteAWG",service{})!=nil{os.Exit(1)}}
func loadProfile()(hyProfile,error){
 var p hyProfile
 pf,e:=windows.KnownFolderPath(windows.FOLDERID_ProgramFiles,0);if e!=nil{return p,e}
 data,e:=os.ReadFile(filepath.Join(pf,"VelaRouteAWG","VelaRouteAWG.conf.dpapi"));if e!=nil||len(data)==0{return p,os.ErrInvalid}
 in:=windows.DataBlob{Size:uint32(len(data)),Data:&data[0]};var out windows.DataBlob
 if e=windows.CryptUnprotectData(&in,nil,nil,0,nil,windows.CRYPTPROTECT_UI_FORBIDDEN,&out);e!=nil{return p,e}
 defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
 raw:=unsafe.Slice(out.Data,out.Size);defer clear(raw)
 s,ok:=strings.CutPrefix(string(raw),hyMarker);if !ok{return p,os.ErrInvalid}
 return parseHy(s)
}
func instance(ctx context.Context,data []byte)(*box.Box,error){
 ctx=include.Context(ctx)
 options,e:=json.UnmarshalExtendedContext[option.Options](ctx,data);if e!=nil{return nil,e}
 return box.New(box.Options{Context:ctx,Options:options})
}
func(service) Execute(_ []string,r <-chan svc.ChangeRequest,s chan<- svc.Status)(bool,uint32){
 s<-svc.Status{State:svc.StartPending,WaitHint:20000}
 p,e:=loadProfile();if e!=nil{return true,51}
 data,e:=p.config();if e!=nil{return true,52};defer clear(data)
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 b,e:=instance(ctx,data);if e!=nil{return true,53}
 if b.Start()!=nil{return true,54}
 running:=svc.Status{State:svc.Running,Accepts:svc.AcceptStop|svc.AcceptShutdown};s<-running
 for req:=range r{
  if req.Cmd==svc.Interrogate{s<-running}
  if req.Cmd==svc.Stop||req.Cmd==svc.Shutdown{break}
 }
 s<-svc.Status{State:svc.StopPending,WaitHint:10000}
 cancel();b.Close();return false,0
}

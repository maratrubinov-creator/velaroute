package main
import (
 "bufio"
 "crypto/sha256"
 "fmt"
 "net"
 "strconv"
 _ "embed"
 "bytes"
 "errors"
 "io"
 "encoding/json"
 "unicode/utf8"
 "os"
 "path/filepath"
 "strings"
 "time"
 "unsafe"
 "github.com/amnezia-vpn/amneziawg-windows/v3/conf"
 "github.com/amnezia-vpn/amneziawg-windows/v3/services"
 "github.com/amnezia-vpn/amneziawg-windows/v3/tunnel"
 "golang.org/x/sys/windows"
 "golang.org/x/sys/windows/svc"
 "golang.org/x/sys/windows/svc/mgr"
)
//go:embed wintun.dll
var driver []byte
var root,profile,exe,hyDigest,xrDigest string

func main(){
 if len(os.Args)!=2{os.Exit(10)}
 pf,e:=windows.KnownFolderPath(windows.FOLDERID_ProgramFiles,0);if e!=nil{os.Exit(10)}
 root=filepath.Join(pf,name)
 profile=filepath.Join(root,name+".conf.dpapi")
 exe=filepath.Join(root,"VelaService.exe")
 conf.PresetRootDirectory(root)
 if os.Args[1]=="service"{stopDirect,err:=startDirect(root);if err!=nil{os.Exit(11)};defer stopDirect();if tunnel.Run(profile,configureDNS)!=nil{os.Exit(11)};return}
 os.Exit(run(os.Args[1]))
}

// Install only into a new admin/SYSTEM-only directory, never run a service out of Downloads.
func prepare()error{
 sd,e:=windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)");if e!=nil{return e}
 sa:=windows.SecurityAttributes{SecurityDescriptor:sd};sa.Length=uint32(unsafe.Sizeof(sa))
 p,e:=windows.UTF16PtrFromString(root);if e!=nil{return e}
 if e=windows.CreateDirectory(p,&sa);e!=nil&&!errors.Is(e,windows.ERROR_ALREADY_EXISTS){return e}
 attrs,e:=windows.GetFileAttributes(p);if e!=nil||attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT!=0||attrs&windows.FILE_ATTRIBUTE_DIRECTORY==0{return invalid}
 return checkACL(root)
}
func atomic(path string,b []byte)error{
 f,e:=os.CreateTemp(root,"update-");if e!=nil{return e};defer os.Remove(f.Name())
 _,e=f.Write(b);ec:=f.Close();if e!=nil{return e};if ec!=nil{return ec}
 return os.Rename(f.Name(),path)
}
func save(s string)error{
 b,e:=protect(s);if e!=nil{return e};return atomic(profile,b)
}
func protect(s string)([]byte,error){
 b:=[]byte(s);defer clear(b)
 in:=windows.DataBlob{Size:uint32(len(b)),Data:&b[0]};var out windows.DataBlob
 label,_:=windows.UTF16PtrFromString(name)
 e:=windows.CryptProtectData(&in,label,nil,0,nil,windows.CRYPTPROTECT_LOCAL_MACHINE|windows.CRYPTPROTECT_UI_FORBIDDEN,&out)
 if e!=nil{return nil,e}
 defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
 return append([]byte(nil),unsafe.Slice(out.Data,out.Size)...),nil
}
// Compare the entire installed image without allocating a second image.
func installedMatches(path string, image []byte)bool{
 f,err:=os.Open(path);if err!=nil{return false};defer f.Close()
 info,err:=f.Stat();if err!=nil||!info.Mode().IsRegular()||info.Size()!=int64(len(image)){return false}
 var buf [64<<10]byte
 for len(image)>0{
  n:=min(len(image),len(buf))
  if _,err:=io.ReadFull(f,buf[:n]);err!=nil||!bytes.Equal(buf[:n],image[:n]){return false}
  image=image[n:]
 }
 n,err:=f.Read(buf[:1])
 return n==0&&err==io.EOF
}

func run(cmd string)int{
 trace:=cmd=="start"&&os.Getenv("VELA_CI_TIMING")=="1"
 last:=time.Now()
 phase:=func(label string){
  if trace{now:=time.Now();fmt.Fprintf(os.Stderr,"Start phase %s %d ms\n",label,now.Sub(last).Milliseconds());last=now}
 }
 if !windows.GetCurrentProcessToken().IsElevated(){return 12}
 lock,_:=windows.UTF16PtrFromString("Global\\VelaRouteAWG.Control")
 h,e:=windows.CreateMutex(nil,false,lock)
 for i:=0;errors.Is(e,windows.ERROR_ALREADY_EXISTS)&&i<40;i++{
  if h!=0{windows.CloseHandle(h)}
  time.Sleep(50*time.Millisecond)
  h,e=windows.CreateMutex(nil,false,lock)
 }
 if e!=nil{if h!=0{windows.CloseHandle(h)};return 13};defer func(){if h!=0{windows.CloseHandle(h)}}()
 if cmd!="stop" {
  if _,err:=os.Lstat(root);err==nil{if checkACL(root)!=nil{return 18}}else if !os.IsNotExist(err){return 18}
 }
 guardPath:=filepath.Join(root,"guard.enabled")
 _,guardErr:=os.Stat(guardPath)
 if guardErr!=nil&&!os.IsNotExist(guardErr)&&cmd!="stop"{return 18}
 guard:=guardErr==nil
 if cmd=="settings"{
  mode,e:=dnsMode(root);if e!=nil{return 18}
  fmt.Printf("%d %s %s %d %t",mode,cached(true).Version,cached(false).Version,activeProvider(root),guard)
  paths,err:=appPaths(root);if err!=nil{fmt.Print("\n!")}else{for _,p:=range paths{fmt.Print("\n",p)}};return 0
 }
 if cmd=="list"||cmd=="ping"{
  rows,e:=entries();if e!=nil{return 18}
  if cmd=="ping"{windows.CloseHandle(h);h=0}
  return report(rows,cmd=="ping")
 }
 m,e:=mgr.Connect();if e!=nil{return 14};defer m.Disconnect()
 n,_:=services.ServiceNameOfTunnel(name)
 s,e:=m.OpenService(n)
 if e!=nil&&!errors.Is(e,windows.ERROR_SERVICE_DOES_NOT_EXIST){return 14}
 if cmd=="recover"&&s==nil{return 1}
 if s!=nil{
  defer func(){if s!=nil{s.Close()}}()
  cfg,err:=s.Config();if err!=nil||!strings.EqualFold(cfg.BinaryPathName,windows.ComposeCommandLine([]string{exe,"service"})){return 15}
  q,err:=s.Query();if err!=nil{return 14}
  if cmd=="recover"{
   // Revalidate the crash and the encrypted profile under the same lock as start.
   if q.State!=svc.Stopped||q.Win32ExitCode==0{return 1}
   id,err:=io.ReadAll(io.LimitReader(os.Stdin,65))
   data,readErr:=os.ReadFile(profile)
   if err!=nil||readErr!=nil||len(id)==0||string(id)!=identity(data){return 24}
   cmd="start"
  }
  if cmd=="stop"{
   var process windows.Handle
   if q.ProcessId!=0{process,_=windows.OpenProcess(windows.SYNCHRONIZE,false,q.ProcessId);if process!=0{defer windows.CloseHandle(process)}}
   if q.State!=svc.Stopped&&q.State!=svc.StopPending{if _,e=s.Control(svc.Stop);e!=nil{return 16}}
   for i:=range 156 {q,e=s.Query();if e!=nil{return 14};if q.State==svc.Stopped{if process!=0{if result,err:=windows.WaitForSingleObject(process,5000);err!=nil||result!=0{return 16}}
    if s.Delete()!=nil{return 16}
    s.Close();s=nil
    for j:=range 56 {
     old,err:=m.OpenService(n)
     if err==nil{old.Close()}
     if errors.Is(err,windows.ERROR_SERVICE_DOES_NOT_EXIST)&&adapterGone(){return 0}
     time.Sleep(servicePoll(j))
    }
    return 16};time.Sleep(servicePoll(i))}
   return 16
  }
  if q.State!=svc.Stopped{
   if cmd!="status"&&cmd!="exit-info"{return 17}
   if q.State==svc.Running{
    hy:=currentHy()
    if cmd=="exit-info"{
     windows.CloseHandle(h);h=0
     return printExit(hy,q.ProcessId)
    }
    printStats(q.ProcessId,hy)
    if hy||currentXR(){return hyStatus(q.ProcessId)};c,e:=conf.LoadFromPath(profile);if e!=nil||!ready(c){return 3};if recent(){return 4};return 2};return 3
  }
 }
 switch cmd{
 case "update-hy","update-awg","reset-hy","reset-awg":
  return componentUpdate(strings.HasSuffix(cmd,"-hy"),strings.HasPrefix(cmd,"reset-"))
 case "direct-toggle","direct-clear":
  if prepare()!=nil{return 18}
  var paths []string
  if cmd=="direct-toggle"{
   saved,err:=appPaths(root);if err!=nil{return 202}
   data,err:=io.ReadAll(io.LimitReader(os.Stdin,1025))
   p:=string(data)
   if err!=nil||!utf8.Valid(data)||!localExe(p){return 202}
   removed:=false
   for _,old:=range saved{
    if strings.EqualFold(old,p){removed=true}else{paths=append(paths,old)}
   }
   if !removed{
    info,err:=os.Stat(p)
    if err!=nil||!info.Mode().IsRegular()||len(paths)>=32{return 202}
    paths=append(paths,p)
   }
  }
  encoded,err:=json.Marshal(paths)
  if err!=nil||atomic(filepath.Join(root,"direct.json"),encoded)!=nil{return 18}
  return 201
 case "guard-toggle":
  if prepare()!=nil{return 18}
  if guard{if os.Remove(guardPath)!=nil{return 18}}else if atomic(guardPath,[]byte{1})!=nil{return 18}
  return 99
 case "dns-0","dns-1","dns-2","dns-3":
  if prepare()!=nil||atomic(filepath.Join(root,"dns.mode"),[]byte{cmd[4]-'0'})!=nil{return 18};return 95
 }
 if cmd=="check-update"||cmd=="apply-update"{return update(cmd=="apply-update")}
 if cmd=="stop"{return 0}
 if cmd=="status"{if _,e=os.Stat(profile);e==nil{return 1};return 0}
 if cmd=="forget"||cmd=="forget-selected"{
  if cmd=="forget-selected"{
   id,err:=io.ReadAll(io.LimitReader(os.Stdin,65));data,readErr:=os.ReadFile(profile)
   if err!=nil||readErr!=nil||string(id)!=identity(data){return 24}
  }
  if s!=nil&&s.Delete()!=nil{return 16};return choose(true)}
 if cmd=="dns-check"{fmt.Print(dnsReport());return 210}
 if cmd=="feed-add"||cmd=="feed-refresh"||cmd=="feed-off"||cmd=="feed-auto"{
  var url string
  if cmd=="feed-add"{b,e:=io.ReadAll(io.LimitReader(os.Stdin,16385));if e!=nil||len(b)>16384{return 26};url=strings.TrimSpace(string(b));clear(b)}
  return syncFeed(cmd,url)
 }
 if cmd=="rename"{return renameSelected()}
 if cmd=="select"{return choose(false)}
 if cmd=="import"||cmd=="add"||cmd=="link"||cmd=="file-feed"||cmd=="file-once"{
  input,err:=io.ReadAll(io.LimitReader(os.Stdin,limit+257));if err!=nil{return 20};defer clear(input)
  raw:=string(input);title:=""
  if cmd!="import"{
   title,raw,_=strings.Cut(raw,"\n");title=strings.TrimSpace(title)
   if title!=""&&safeTitle(title)==""{return 25}
   title=strings.Join(strings.Fields(title)," ")
  }
  if cmd=="add"||cmd=="file-feed"||cmd=="file-once"{
   raw,err=fileText(raw);if err!=nil{return 213}
   if strings.HasPrefix(strings.ToLower(raw),"https://"){
    if !feedURL(raw){return 26}
    if cmd=="add"{return 212}
    if cmd=="file-feed"{return syncFeed("feed-add",raw)}
    cmd="link"
   }else if cmd!="add"{return 20}
  }
  raw=strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw),"\ufeff"))
  if strings.HasPrefix(raw,"vless://"){
   if _,e:=parseRealityLink(raw);e!=nil{return 211}
   if prepare()!=nil||preserve()!=nil||save(xrMarker+raw)!=nil{return 18}
   return 1
  }
  if isHy(raw){
   _,e:=parseHy(raw);if e!=nil{return 71}
   if prepare()!=nil||preserve()!=nil||save(hyMarker+raw)!=nil{return 18}
   return 1
  }
  if cmd=="link"||strings.HasPrefix(raw,"amneziawg://"){
   if title==""{title=keyTitle(strings.TrimSpace(raw))}
   var code int
   raw,code=fromLink(raw,nil)
   if code!=0{return code}
  }
  if title==""{title=keyTitle(strings.TrimSpace(raw))}
  text,err:=parseNamed(raw,&title);if err==subscription{return 30};if err==unsupported{return 21};if err!=nil{return 20}
  if title!=""{text="# VelaRoute: "+title+"\n"+text}
  if prepare()!=nil||preserve()!=nil||save(text)!=nil{return 18};return 1
 }
 if cmd!="start"{return 10}
 if prepare()!=nil{return 18}
 hy:=currentHy()
 var c *conf.Config
 var err error
 xr:=currentXR()
 if !hy&&!xr{c,err=conf.LoadFromPath(profile);if err!=nil||c.Interface.PreUp!=""||c.Interface.PostUp!=""||c.Interface.PreDown!=""||c.Interface.PostDown!=""{return 20}}
 if guard&&!hy&&!xr&&!guardAllowed(c){return 97}
 phase("profile")
 path,err:=os.Executable();if err!=nil{return 18}
 if xr{path=filepath.Join(filepath.Dir(path),"VelaXray.exe")}
 if hy{path=filepath.Join(filepath.Dir(path),"VelaHy.exe")}
 mCore:=cached(hy)
 if !xr&&mCore.valid(){path=binaryPath(mCore)}
 data,err:=os.ReadFile(path);if err!=nil{return 18}
 if xr{if fmt.Sprintf("%x",sha256.Sum256(data))!=xrDigest{return 72}}else if mCore.valid(){if !mCore.matches(data){return 93}}else if hy&&fmt.Sprintf("%x",sha256.Sum256(data))!=hyDigest{return 72}
 phase("read-verify")
 for dst,blob:=range map[string][]byte{exe:data,filepath.Join(root,"wintun.dll"):driver}{
  if !installedMatches(dst,blob)&&atomic(dst,blob)!=nil{return 18}
 }
 phase("stage")
 if s==nil{
  s,e=m.CreateService(n,exe,mgr.Config{DisplayName:"VelaRoute · AmneziaWG",StartType:mgr.StartManual,SidType:windows.SERVICE_SID_TYPE_UNRESTRICTED,Dependencies:[]string{"Nsi","BFE"}},"service")
  if e!=nil{return 14};defer s.Close()
 }
 for attempt:=range 2 {
  phase("service-setup")
  code:=launch(s,c,phase)
  phase("ready")
  if code!=33||attempt==1{return code}
  // Only retry a stopped service after Wintun creation failed.
  time.Sleep(800*time.Millisecond)
  if !adapterGone(){return code}
 }
 return 33
}
func adapterGone()bool{
 adapters,err:=net.Interfaces()
 if err!=nil{return false}
 for _,a:=range adapters{if a.Name==name||a.Name=="VelaRouteHY2"||a.Name=="VelaRouteXR"{return false}}
 return true
}
// Eight early checks replace two 100 ms intervals. Keep the same total wait.
func servicePoll(i int)time.Duration{
 if i<8{return 25*time.Millisecond}
 return 100*time.Millisecond
}
func launch(s *mgr.Service,c *conf.Config,phase func(string))int{
 if c==nil{_ = os.Remove(filepath.Join(root,"hy.health"))}
 if err:=s.Start();err!=nil{if errno,ok:=err.(windows.Errno);ok{return 1000+int(errno)};return 22}
 phase("start-request")
 running:=false
 for i:=range 156 {
  time.Sleep(servicePoll(i))
  q,err:=s.Query();if err!=nil{return 14}
  if q.State==svc.Running{
   if !running{phase("scm-running");running=true}
   if c==nil{return 5}
   if ready(c){return 2}
  }
  if q.State==svc.Stopped{if q.ServiceSpecificExitCode==55{return 98};if q.ServiceSpecificExitCode>0{return 30+int(q.ServiceSpecificExitCode)};return 1000+int(q.Win32ExitCode)}}
 return 3
}
// Read only the handshake timestamp; never pass UAPI data to the UI or logs.
func recent()bool{
 done:=make(chan bool,1)
 go func(){
  pipe,_:=services.PipePathOfTunnel(name)
  f,e:=os.OpenFile(pipe,os.O_RDWR,0);if e!=nil{done<-false;return};defer f.Close()
  if _,e=io.WriteString(f,"get=1\n\n");e!=nil{done<-false;return}
  lines:=bufio.NewScanner(io.LimitReader(f,65536))
  for lines.Scan(){
   line:=lines.Text();if line==""{break}
   if value,ok:=strings.CutPrefix(line,"last_handshake_time_sec=");ok{
    ts,_:=strconv.ParseInt(value,10,64);age:=time.Now().Unix()-ts
    done<-ts>0&&age>=0&&age<180;return
   }
  }
  done<-false
 }()
 select{case ok:=<-done:return ok;case <-time.After(750*time.Millisecond):return false}
}

func ready(c *conf.Config)bool{
 iface,e:=net.InterfaceByName(name);if e!=nil{return false}
 addrs,e:=iface.Addrs();if e!=nil{return false}
 for _,want:=range c.Interface.Addresses{
  found:=false
  for _,actual:=range addrs{ip,_,_:=net.ParseCIDR(actual.String());if want.IP.Equal(ip){found=true;break}}
  if !found{return false}
 }
 return true
}

func hyStatus(pid uint32)int{
 path:=filepath.Join(root,"hy.health")
 st,e:=os.Stat(path)
 if e!=nil{return 5}
 age:=time.Since(st.ModTime())
 if age<0||age>75*time.Second{return 7}
 data,e:=os.ReadFile(path);if e!=nil{return 5}
 prefix:=strconv.FormatUint(uint64(pid),10)+" "
 switch string(data){case prefix+"ok":return 6;case prefix+"failed":return 7}
 return 5
}

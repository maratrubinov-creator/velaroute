package main

import (
 "context"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "net"
 "net/netip"
 "net/url"
 "unicode"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "time"
 "unsafe"

 "github.com/amnezia-vpn/amneziawg-windows/v3/conf"
 "github.com/amnezia-vpn/amneziawg-windows/v3/conf/dpapi"
 "golang.org/x/sys/windows"
)

// Keep the original encrypted service file as the current selection.
// A crash between archiving and switching can only leave an identical copy.
type entry struct { id, title, host, delay string;hy,xr bool }
func identity(data []byte) string { return fmt.Sprintf("%x",sha256.Sum256(data)) }
func archive(id string) string { return filepath.Join(root,"saved-"+id+".bin") }
func preserve() error {
 data,e:=os.ReadFile(profile)
 if os.IsNotExist(e){return nil}
 if e!=nil{return e}
 f,e:=loadFeed();if e!=nil{return e};if f.find(identity(data))!=nil{return nil}
 return atomic(archive(identity(data)),data)
}
func readEntry(data []byte)entry{
 id:=identity(data)
 item:=entry{id:id,title:"Профиль "+strings.ToUpper(id[:6])}
 raw,e:=dpapi.Decrypt(data,name)
 if e!=nil{item.title="Ошибка чтения · "+id[:6];return item}
 defer clear(raw)
 if v,ok:=strings.CutPrefix(string(raw),xrMarker);ok{if p,e:=parseRealityLink(v);e==nil{item.xr=true;item.title=p.Name;item.host=p.Address};return item}
 if strings.HasPrefix(string(raw),hyMarker){if p,e:=parseHy(string(raw[len(hyMarker):]));e==nil{item.hy=true;item.title=p.Label;item.host=p.Host};return item}
 first,_,_:=strings.Cut(string(raw),"\n")
 if title,ok:=strings.CutPrefix(first,"# VelaRoute: ");ok&&title!=""{item.title=title}
 if c,e:=conf.FromWgQuick(string(raw),name);e==nil&&len(c.Peers)==1{item.host=c.Peers[0].Endpoint.Host}
 return item
}
func entries()([]entry,error){
 var rows []entry
 data,e:=os.ReadFile(profile)
 current:=""
 if e==nil{current=identity(data);rows=append(rows,readEntry(data))}else if !os.IsNotExist(e){return nil,e}
 feed,e:=loadFeed();if e!=nil{return nil,e}
 for _,r:=range feed.Profiles{if identity(r.Blob)!=current{rows=append(rows,readEntry(r.Blob))}}
 files,e:=os.ReadDir(root)
 if os.IsNotExist(e){return rows,nil}
 if e!=nil{return nil,e}
 for _,f:=range files{
  if !strings.HasPrefix(f.Name(),"saved-")||!strings.HasSuffix(f.Name(),".bin"){continue}
  path:=filepath.Join(root,f.Name())
  b,e:=os.ReadFile(path)
  if e!=nil||archive(identity(b))!=path{return nil,invalid}
  if identity(b)!=current&&feed.find(identity(b))==nil{rows=append(rows,readEntry(b))}
 }
 return rows,nil
}
func choose(remove bool)int{
 items,e:=entries()
 if e!=nil{return 18}
 if len(items)==0{return 0}
 f,e:=loadFeed();if e!=nil{return 18}
 if remove{
  if f.drop(items[0].id)!=nil{return 18}
  if e=os.Remove(archive(items[0].id));e!=nil&&!os.IsNotExist(e){return 18}
  if len(items)==1{if os.Remove(profile)!=nil{return 18};return 0}
  items=items[1:]
 }else{
  b,e:=io.ReadAll(io.LimitReader(os.Stdin,65));if e!=nil||len(b)!=64{return 24}
  if items[0].id==string(b){return 1}
  for len(items)>0&&items[0].id!=string(b){items=items[1:]}
  if len(items)==0{return 24}
 }
 b:=f.find(items[0].id);if b==nil{b,e=os.ReadFile(archive(items[0].id))}
 if e!=nil||identity(b)!=items[0].id{return 18}
 if !remove&&preserve()!=nil{return 18}
 if atomic(profile,b)!=nil{return 18}
 return 1
}
func report(rows []entry,ping bool)int{
 if ping{
  var wg sync.WaitGroup
  jobs:=make(chan int)
  // One DNS race per batch, even when many profiles use host names.
  resolve := sync.OnceValues(func() (resolver, error) {
   mode, err := dnsMode(root)
   if err != nil {return resolver{},err}
   ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
   defer cancel()
   return chooseProvider(ctx,mode)
  })
  for range min(len(rows),8) {
   wg.Go(func() {
    for i:=range jobs {rows[i].delay=probe(rows[i].host,resolve)}
   })
  }
  for i:=range rows{jobs<-i};close(jobs);wg.Wait()
 }
 for _,r:=range rows{kind:="false";if r.hy{kind="true"}else if r.xr{kind="xr"};fmt.Printf("%s\t%s\t%s\t%s\t%s\n",r.id,r.title,r.delay,kind,profileHost(r.host))}
 return 0
}

var iphlp=windows.NewLazySystemDLL("iphlpapi.dll")
func probe(host string, resolve func()(resolver,error)) string {
 if host=="" {return "Ошибка"}
 addr,err:=netip.ParseAddr(host)
 if err!=nil {
  r,e:=resolve()
  if e!=nil{return "Ошибка DNS"}
  ctx,cancel:=context.WithTimeout(context.Background(),2*time.Second)
  defer cancel()
  addr,err=r.lookup(ctx,host)
  if err!=nil{return "Ошибка DNS"}
 }
 ip:=net.IP(addr.Unmap().AsSlice())
 if ip.IsUnspecified()||ip.IsMulticast()||ip.Equal(net.IPv4bcast){return "Нет ответа"}
 if ms,ok:=echo(ip);ok{
  if ms==0{return "<1 мс"}
  return fmt.Sprintf("%d мс",ms)
 }
 return "Нет ответа"
}
func echo(ip net.IP)(uint32,bool){
 create:="IcmpCreateFile";if ip.To4()==nil{create="Icmp6CreateFile"}
 h,_,_:=iphlp.NewProc(create).Call()
 if h==0||h==^uintptr(0){return 0,false}
 defer iphlp.NewProc("IcmpCloseHandle").Call(h)
 var reply [512]byte
 payload:=[4]byte{'V','e','l','a'}
 var count uintptr
 offset:=4
 if v4:=ip.To4();v4!=nil{
  count,_,_=iphlp.NewProc("IcmpSendEcho").Call(h,uintptr(binary.LittleEndian.Uint32(v4)),uintptr(unsafe.Pointer(&payload[0])),4,0,uintptr(unsafe.Pointer(&reply[0])),512,1200)
 }else{
  src:=windows.RawSockaddrInet6{Family:windows.AF_INET6}
  dst:=src;copy(dst.Addr[:],ip.To16())
  count,_,_=iphlp.NewProc("Icmp6SendEcho2").Call(h,0,0,0,uintptr(unsafe.Pointer(&src)),uintptr(unsafe.Pointer(&dst)),uintptr(unsafe.Pointer(&payload[0])),4,0,uintptr(unsafe.Pointer(&reply[0])),512,1200)
  offset=28
 }
 return binary.LittleEndian.Uint32(reply[offset+4:]),count>0&&binary.LittleEndian.Uint32(reply[offset:])==0
}

func currentHy()bool{return currentKind(hyMarker)}
func currentXR()bool{return currentKind(xrMarker)}
func currentKind(marker string)bool{
 b,e:=os.ReadFile(profile);if e!=nil{return false}
 raw,e:=dpapi.Decrypt(b,name);if e!=nil{return false};defer clear(raw)
 return strings.HasPrefix(string(raw),marker)
}

func renameSelected()int{
 b,e:=io.ReadAll(io.LimitReader(os.Stdin,307))
 if e!=nil{return 25}
 return renameProfile(string(b))
}
func renameProfile(request string)int{
 id,title,ok:=strings.Cut(request,"\n")
 title=strings.TrimSpace(title)
 if !ok||len(id)!=64||len(title)==0||len(title)>240||strings.Contains(title,"://")||strings.IndexFunc(title,func(r rune)bool{return unicode.IsControl(r)||unicode.In(r,unicode.Cf)})>=0{return 25}
 data,e:=os.ReadFile(profile);if e!=nil||identity(data)!=id{return 24}
 raw,e:=dpapi.Decrypt(data,name);if e!=nil{return 18};defer clear(raw)
 text,err:=withTitle(string(raw),title);if err!=nil{return 25}
 f,e:=loadFeed();if e!=nil{return 18}
 blob,e:=protect(text);if e!=nil{return 18}
 // The active copy is authoritative, so remove only a redundant archive.
 if e:=os.Remove(archive(id));e!=nil&&!os.IsNotExist(e){return 18}
 for i,old:=range f.Profiles{
  if identity(old.Blob)!=id{continue}
  // Keep the provider key stable even when the displayed name changes.
  f.Profiles[i].Blob=blob
  f.Profiles[i].Alias=title
  if f.write()!=nil{return 18}
  if atomic(profile,blob)!=nil{
   f.Profiles[i]=old
   _=f.write()
   return 18
  }
  return 1
 }
 if atomic(profile,blob)!=nil{return 18}
 return 1
}

func withTitle(text,title string)(string,error){
 if strings.HasPrefix(text,xrMarker){
  base,_,_:=strings.Cut(strings.TrimPrefix(text,xrMarker),"#")
  text=xrMarker+base+"#"+url.PathEscape(title)
  if _,e:=parseRealityLink(strings.TrimPrefix(text,xrMarker));e!=nil{return "",invalid}
 }else if strings.HasPrefix(text,hyMarker){
  base,_,_:=strings.Cut(strings.TrimPrefix(text,hyMarker),"#")
  text=hyMarker+base+"#"+url.PathEscape(title)
  if _,e:=parseHy(strings.TrimPrefix(text,hyMarker));e!=nil{return "",invalid}
 }else{
  if strings.HasPrefix(text,"# VelaRoute: "){_,text,_=strings.Cut(text,"\n")}
  text="# VelaRoute: "+title+"\n"+text
 }
 return text,nil
}

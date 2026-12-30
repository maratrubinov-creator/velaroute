package main
import(
 "encoding/json"
 "strings"
 "fmt"
 "os"
 "path/filepath"
 "time"
 "github.com/amnezia-vpn/amneziawg-windows/v3/conf/dpapi"
)

type feedState struct{
 URL string
 Updated int64
 Profiles []feedProfile
}
type feedProfile struct{ Key string; Blob []byte; Alias string `json:",omitempty"` }
func feedPath()string{return filepath.Join(root,"subscription.dat")}
func loadFeed()(feedState,error){
 var f feedState
 b,e:=os.ReadFile(feedPath())
 if os.IsNotExist(e){return f,nil}
 if e!=nil{return f,e}
 plain,e:=dpapi.Decrypt(b,name);if e!=nil{return f,e};defer clear(plain)
 if json.Unmarshal(plain,&f)!=nil||!feedURL(f.URL)||len(f.Profiles)>64{return feedState{},invalid}
 return f,nil
}
func (f feedState) write()error{
 b,e:=json.Marshal(f);if e!=nil{return e};defer clear(b)
 sealed,e:=protect(string(b));if e!=nil{return e}
 return atomic(feedPath(),sealed)
}
func (f feedState) find(id string)[]byte{
 for _,r:=range f.Profiles{if identity(r.Blob)==id{return r.Blob}}
 return nil
}
func (f feedState) drop(id string)error{
 for i,r:=range f.Profiles{
  if identity(r.Blob)==id{
   f.Profiles=append(f.Profiles[:i],f.Profiles[i+1:]...)
   if len(f.Profiles)==0{return os.Remove(feedPath())}
   return f.write()
  }
 }
 return nil
}
func syncFeed(cmd,link string)int{
 f,e:=loadFeed();if e!=nil{return 18}
 if cmd=="feed-add"{
  if f.URL!=""{return 206}
  if !feedURL(link){return 26}
  f.URL=link
 }else if f.URL==""{if cmd=="feed-auto"{return 209};return 207}
 if cmd=="feed-auto"&&time.Now().Unix()-f.Updated<86400{return 209}
 if prepare()!=nil{return 18}
 current,e:=os.ReadFile(profile);if e!=nil&&!os.IsNotExist(e){return 18}
 if cmd=="feed-off"{
  for _,r:=range f.Profiles{
   id:=identity(r.Blob)
   if id!=identity(current)&&atomic(archive(id),r.Blob)!=nil{return 18}
  }
  if os.Remove(feedPath())!=nil{return 18}
  return 205
 }
 mode,e:=dnsMode(root);if e!=nil{return 204}
 var skipped int
 items,e:=downloadFeedForClient(f.URL,mode,&skipped);if e!=nil{return 204}
 result:=applyFeed(cmd,f,current,items)
 if result==203&&skipped>0&&cmd!="feed-auto"{fmt.Print(skipped);return 208}
 return result
}
func applyFeed(cmd string,f feedState,current []byte,items []feedItem)int{
 if len(items)==0||len(items)>64{return 204}
 next:=feedState{URL:f.URL,Updated:time.Now().Unix()}
 counts:=map[string]int{}
 var selected []byte
 for _,item:=range items{
  raw:=item.Raw
  hy:=isHy(raw)
  xr:=strings.HasPrefix(raw,"vless://")
  if xr{raw=xrMarker+raw}else if hy{raw=hyMarker+raw}else{raw="# VelaRoute: "+item.Title+"\n"+raw}
  key:=fmt.Sprintf("%t:%s",hy,item.Title)
  if xr{
   v,err:=parseRealityLink(item.Raw);if err!=nil{return 204}
   key="xr:"+item.Title
   if v.XHTTP!=nil{key="xhttp:"+v.XHTTP.Security+":"+item.Title}
  }
  counts[key]++
  key=fmt.Sprintf("%d:%s",counts[key],key)
  alias:=""
  wasSelected:=false
  for _,old:=range f.Profiles{
   if old.Key==key{
    alias=old.Alias
    wasSelected=identity(old.Blob)==identity(current)
    break
   }
  }
  if alias!=""{
   var err error
   raw,err=withTitle(raw,alias);if err!=nil{return 18}
  }
  blob,e:=protect(raw);if e!=nil{return 18}
  if wasSelected{selected=blob}
  next.Profiles=append(next.Profiles,feedProfile{Key:key,Blob:blob,Alias:alias})
 }
 if len(current)==0{selected=next.Profiles[0].Blob}
 if next.write()!=nil{return 18}
 if selected!=nil&&atomic(profile,selected)!=nil{
  if cmd=="feed-add"{_ = os.Remove(feedPath())}else{_ = f.write()}
  return 18
 }
 return 203
}

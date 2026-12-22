package main

import(
 "bytes"
 "os"
 "path/filepath"
 "testing"
)

func TestSubscriptionStorage(t *testing.T){
 oldRoot,oldProfile:=root,profile
 defer func(){root,profile=oldRoot,oldProfile}()
 root=t.TempDir();profile=filepath.Join(root,"test.bin")
 link:="https://example.org/private-test-token"
 items,e:=splitFeed("hy2://test@192.0.2.9:443?sni=example.org#North\nhy2://test@192.0.2.8:443?sni=example.org#South")
 if e!=nil{t.Fatal(e)}
 f:=feedState{URL:link}
 if applyFeed("feed-add",f,nil,items)!=203{t.Fatal("add")}
 data,e:=os.ReadFile(feedPath())
 if e!=nil||bytes.Contains(data,[]byte("private-test-token"))||bytes.Contains(data,[]byte("hy2://")){t.Fatal("unprotected feed")}
 rows,e:=entries()
 if e!=nil||len(rows)!=2||rows[0].title!="North"{t.Fatal("initial selection")}
 if preserve()!=nil{t.Fatal("preserve")}
 f,e=loadFeed();if e!=nil{t.Fatal(e)}
 items[0].Raw="hy2://changed@192.0.2.7:443?sni=example.org#North"
 if applyFeed("feed-refresh",f,f.Profiles[0].Blob,items)!=203{t.Fatal("refresh")}
 rows,e=entries()
 if e!=nil||len(rows)!=2||rows[0].host!="192.0.2.7"{t.Fatal("replace selected")}
 f,e=loadFeed();if e!=nil{t.Fatal(e)}
 if applyFeed("feed-refresh",f,f.Profiles[0].Blob,items[1:])!=203{t.Fatal("remove")}
 rows,e=entries()
 if e!=nil||len(rows)!=2||rows[0].title!="North"{t.Fatal("keep local")}
 if syncFeed("feed-auto","")!=209{t.Fatal("too early")}
}

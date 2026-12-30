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

func TestRenameKeepsSubscription(t *testing.T){
 oldRoot,oldProfile:=root,profile
 defer func(){root,profile=oldRoot,oldProfile}()
 root=filepath.Join(t.TempDir(),"protected");profile=filepath.Join(root,"test.bin")
 if e:=prepare();e!=nil{t.Fatal("protected storage",e)}
 link:="https://example.org/feed"
 items,e:=splitFeed("hy2://test@192.0.2.9:443?sni=example.org#North")
 if e!=nil||applyFeed("feed-add",feedState{URL:link},nil,items)!=203{t.Fatal("add")}
 rows,e:=entries()
 if e!=nil||len(rows)!=1{t.Fatal("initial")}
 if renameProfile(rows[0].id+"\nМой сервер #1")!=1{t.Fatal("rename")}
 f,e:=loadFeed()
 if e!=nil||f.URL!=link||len(f.Profiles)!=1{t.Fatal("subscription detached")}
 before,e:=os.ReadFile(profile)
 if e!=nil||!bytes.Equal(before,f.Profiles[0].Blob){t.Fatal("wrong selection")}
 if applyFeed("feed-refresh",f,before,nil)!=204{t.Fatal("empty feed accepted")}
 items[0].Raw="hy2://new@192.0.2.8:443?sni=example.org#North"
 if applyFeed("feed-refresh",f,before,items)!=203{t.Fatal("refresh")}
 rows,e=entries()
 if e!=nil||len(rows)!=1||rows[0].title!="Мой сервер #1"||rows[0].host!="192.0.2.8"{t.Fatal("lost alias or stale endpoint")}
 if syncFeed("feed-off","")!=205{t.Fatal("detach")}
 rows,e=entries()
 if e!=nil||len(rows)!=1||rows[0].title!="Мой сервер #1"{t.Fatal("detach lost local name")}
}

func TestMixedXHTTPSelection(t *testing.T){
 oldRoot,oldProfile:=root,profile
 defer func(){root,profile=oldRoot,oldProfile}()
 root=t.TempDir();profile=filepath.Join(root,"test.bin")
 const v="vless://12345678-1234-1234-1234-123456789abc@example.com:443?sni=example.com"
 const tcp=v+"&security=reality&pbk=eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHg#Same"
 const tls=v+"&security=tls&type=xhttp&path=%2Ftest#Same"
 var skipped int
 items,e:=splitFeedForClient(tcp+"\n"+tls+"\n"+tls+"-bad%0A",&skipped)
 if e!=nil||len(items)!=2||skipped!=1{t.Fatal("mixed")}
 if applyFeed("feed-add",feedState{URL:"https://example.com/feed"},nil,items)!=203{t.Fatal("add")}
 f,e:=loadFeed();if e!=nil{t.Fatal(e)}
 current,e:=os.ReadFile(profile);if e!=nil{t.Fatal(e)}
 items[0],items[1]=items[1],items[0]
 if applyFeed("feed-refresh",f,current,items)!=203{t.Fatal("refresh")}
 data,e:=os.ReadFile(profile);if e!=nil||readEntry(data).xhttp||!readEntry(data).xr{t.Fatal("selection changed")}
 rows,e:=entries();if e!=nil||len(rows)!=2||!rows[1].xhttp{t.Fatal("XHTTP entry")}
}

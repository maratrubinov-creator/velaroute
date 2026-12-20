package main
import("archive/zip";"bytes";"crypto/sha256";"encoding/json";"fmt";"os";"testing")
func TestComponentUpgrade(t *testing.T){
 old:=root;defer func(){root=old}();root=t.TempDir()
 for _,hy:=range []bool{true,false}{
  tag:="v99.1.0-awg.1";body:=[]byte("MZ"+componentFile(hy))
  m:=component{1,tag,"2.15.0",fmt.Sprintf("%x",sha256.Sum256(body))}
  all:=manifest{};if hy{all.Hysteria=m}else{all.Amnezia=m}
  var data bytes.Buffer;z:=zip.NewWriter(&data)
  w,_:=z.Create("components.json");json.NewEncoder(w).Encode(all)
  w,_=z.Create(componentFile(hy));w.Write(body);z.Close()
  if _,_,e:=readComponent(data.Bytes(),tag,!hy);e==nil{t.Fatal("cross component")}
  if _,_,e:=readComponent(data.Bytes(),current,hy);e==nil{t.Fatal("tag mismatch")}
  got,b,e:=readComponent(data.Bytes(),tag,hy);if e!=nil{t.Fatal(e)}
  if switchComponent(hy,got,[]byte("MZtampered"))==nil{t.Fatal("tamper")}
  if switchComponent(hy,got,b)!=nil||cached(hy)!=m{t.Fatal("activation")}
  if switchComponent(hy,got,b)==nil{t.Fatal("replay")}
  if e=os.Remove(metadataPath(hy));e!=nil||cached(hy)!=builtIn(hy){t.Fatal("rollback")}
 }
}

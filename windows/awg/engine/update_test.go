package main
import("testing";"fmt";"crypto/sha256")
func TestUpdate(t *testing.T){
 old:=current;defer func(){current=old}();current="v0.4.0-awg.1"
 for tag,ok:=range map[string]bool{"v0.4.0-awg.1":false,"v0.4.0-awg.2":true,"v0.10.0-awg.1":true,"v0.3.0-awg.9":false,"v1.0.0-prototype.1":false,"bad":false}{
  if newer(tag)!=ok{t.Fatal(tag)}
 }
 data:=[]byte("fixture")
 a:=asset{Name:installer,Size:7,Digest:fmt.Sprintf("sha256:%x",sha256.Sum256(data))}
 if !a.valid(data)||a.valid([]byte("changed"))||a.valid(nil){t.Fatal("installer integrity")}
}
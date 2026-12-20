package main
import("os";"testing";"path/filepath";"time")
func TestHealthBoundToProcess(t *testing.T){
 old:=root;defer func(){root=old}();root=t.TempDir()
 file:=filepath.Join(root,"hy.health")
 if hyStatus(1)!=5{t.Fatal("missing")}
 for value,want:=range map[string]int{"1 ok":6,"1 failed":7,"2 ok":5,"1 partial":5}{
  if os.WriteFile(file,[]byte(value),0600)!=nil||hyStatus(1)!=want{t.Fatal(value)}
 }
 past:=time.Now().Add(-2*time.Minute)
 if os.Chtimes(file,past,past)!=nil||hyStatus(1)!=7{t.Fatal("stale")}
}

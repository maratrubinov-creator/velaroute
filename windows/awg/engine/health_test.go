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

func TestServicePoll(t *testing.T){
 for count,want:=range map[int]time.Duration{56:5*time.Second,156:15*time.Second}{
  var total time.Duration
  for i:=range count{total+=servicePoll(i)}
  if total!=want||servicePoll(0)!=25*time.Millisecond||servicePoll(8)!=100*time.Millisecond{t.Fatal("poll schedule",total)}
 }
}

func TestInstalledMatches(t *testing.T){
 path:=filepath.Join(t.TempDir(),"image")
 data:=make([]byte,2*(64<<10)+7)
 if installedMatches(path,data){t.Fatal("missing image")}
 if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
 if !installedMatches(path,data)||installedMatches(path,data[:len(data)-1])||installedMatches(path,append(data,0)){t.Fatal("size or equality")}
 for _,i:=range []int{0,65535,65536,len(data)-1}{
  data[i]=1
  if installedMatches(path,data){t.Fatal("difference missed",i)}
  data[i]=0
 }
}

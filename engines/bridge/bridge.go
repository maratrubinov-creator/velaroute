package bridge

import (
 "sync"
 "os"
 "strconv"
 "errors"
 "github.com/xtls/xray-core/core"
 _ "github.com/xtls/xray-core/main/distro/all"
)

var mu sync.Mutex
var current *core.Instance

func Start(config string) error {
 mu.Lock()
 defer mu.Unlock()
 if current != nil {return errors.New("already running")}
 instance,err:=core.StartInstance("json",[]byte(config))
 if err!=nil {return errors.New("start failed")}
 current=instance
 return nil
}

func Stop(){
 mu.Lock()
 defer mu.Unlock()
 if current!=nil {current.Close(); current=nil}
}

func StartTun(config string, fd int64) error {
 if fd < 0 {return errors.New("invalid descriptor")}
 if err:=os.Setenv("XRAY_TUN_FD",strconv.FormatInt(fd,10));err!=nil{return err}
 defer os.Unsetenv("XRAY_TUN_FD")
 return Start(config)
}

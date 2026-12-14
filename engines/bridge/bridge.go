package bridge

import (
 "sync"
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

package main

import "C"
import (
	"net/netip"
 "context"
 "net"
 "github.com/xtls/xray-core/core"
 xnet "github.com/xtls/xray-core/common/net"
	"strings"
	"sync/atomic"
)

func main() {}

var state atomic.Int32

//export StartReality
func StartReality(raw *C.char, n C.int, fd C.int, addr *C.char, dns *C.char) C.int {
	if n < 1 || n > 16384 || fd < 3 {
		return 0
	}
	ip, e := netip.ParseAddr(C.GoString(addr))
	if e != nil {
		return 0
	}
	for _, r := range resolvers {
		if r.V4 != C.GoString(dns) && r.V6 != C.GoString(dns) {
			continue
		}
		selected.Store(&r)
		state.Store(0)
		e = active.start(strings.TrimSpace(C.GoStringN(raw, n)), ip, r, int(fd), func(ok bool) {
			if ok {
				state.Store(1)
			} else {
				state.Store(2)
			}
		})
		if e == nil {
			return 1
		}
	}
	return 0
}

//export StopReality
func StopReality() { active.stop(); state.Store(0) }

//export RealityHealth
func RealityHealth() C.int { return C.int(state.Load()) }

var selected atomic.Pointer[resolver]

//export RealityExit
func RealityExit()*C.char{
 active.mu.Lock()
 x,r:=active.engine,selected.Load()
 active.mu.Unlock()
 if x==nil||r==nil{return nil}
 result:=exitInfo(*r,func(ctx context.Context,addr string)(net.Conn,error){
 d,e:=xnet.ParseDestination("tcp:"+addr);if e!=nil{return nil,e}
 return core.Dial(ctx,x,d)
 })
 if result==""{return nil}
 return C.CString(result)
}

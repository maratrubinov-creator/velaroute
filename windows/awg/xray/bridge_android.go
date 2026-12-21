package main

import "C"
import (
	"net/netip"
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

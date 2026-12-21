package main

import (
	"fmt"
	"net"
)

func printExit(hy bool, pid uint32) int {
	adapter := name
	if currentXR(){adapter="VelaRouteXR"}else if hy {
		adapter = "VelaRouteHY2"
	}
	nic, e := net.InterfaceByName(adapter)
	id := activeProvider(root)
	if e != nil || id == 0 || int(id) > len(resolvers) {
		return 10
	}
	info := exitInfo(resolvers[id-1], directDial(*nic))
	if info == "" {
		return 10
	}
	fmt.Printf("%d %s", pid, info)
	return 0
}

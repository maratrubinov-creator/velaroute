package main

import (
	"github.com/xtls/xray-core/vela/velafw"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
	"net"
	"os"
	"path/filepath"
)

func guardRequested(dir string) (bool, error) {
	info, err := os.Lstat(filepath.Join(dir, "guard.enabled"))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, os.ErrInvalid
	}
	return true, nil
}
func enableGuard(r resolver) (func(), error) {
	nic, e := net.InterfaceByName("VelaRouteXR")
	if e != nil {
		return nil, e
	}
	luid, e := winipcfg.LUIDFromIndex(uint32(nic.Index))
	if e != nil {
		return nil, e
	}
	v4, v6 := net.ParseIP(r.V4), net.ParseIP(r.V6)
	if luid == 0 || v4.To4() == nil || v6 == nil || v6.To4() != nil {
		return nil, os.ErrInvalid
	}
	if e = firewall.EnableFirewall(uint64(luid), false, []net.IP{v4, v6}); e != nil {
		return nil, e
	}
	return firewall.DisableFirewall, nil
}

// The service must not enter Running if the requested filters failed.
// On shutdown keep the filters until Xray removes its routes.
func protectSession(guard bool, r resolver, enable func(resolver) (func(), error), stop func()) (func(), error) {
	if !guard {
		return stop, nil
	}
	disable, e := enable(r)
	if e != nil {
		stop()
		return nil, e
	}
	return func() { defer disable(); stop() }, nil
}

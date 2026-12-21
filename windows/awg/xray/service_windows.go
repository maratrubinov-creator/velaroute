package main

import (
	"context"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

type service struct{}

func main() {
	if len(os.Args) != 2 || os.Args[1] != "service" {
		os.Exit(1)
	}
	if svc.Run("AmneziaWGTunnel$VelaRouteAWG", service{}) != nil {
		os.Exit(1)
	}
}
func loadProfile() (string, error) {
	var p string
	pf, e := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if e != nil {
		return p, e
	}
	data, e := os.ReadFile(filepath.Join(pf, "VelaRouteAWG", "VelaRouteAWG.conf.dpapi"))
	if e != nil || len(data) == 0 {
		return p, os.ErrInvalid
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	if e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); e != nil {
		return p, e
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	raw := unsafe.Slice(out.Data, out.Size)
	defer clear(raw)
	s, ok := strings.CutPrefix(string(raw), xrMarker)
	if !ok {
		return p, os.ErrInvalid
	}
	return s, nil
}

func (service) Execute(_ []string, requests <-chan svc.ChangeRequest, s chan<- svc.Status) (bool, uint32) {
	s <- svc.Status{State: svc.StartPending, WaitHint: 20000}
	link, e := loadProfile()
	if e != nil {
		return true, 51
	}
	p, e := parseRealityLink(link)
	if e != nil {
		return true, 51
	}
	pf, e := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if e != nil {
		return true, 51
	}
	dir := filepath.Join(pf, "VelaRouteAWG")
	guard, e := guardRequested(dir)
	if e != nil {
		return true, 55
	}
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	r, ip, e := endpoint(ctx, dir, p.Address)
	if e != nil {
		return true, 52
	}
	// Select the physical interface before Xray installs the full routes.
	stopDirect, e := startDirect(dir)
	if e != nil {
		return true, 56
	}
	defer stopDirect()
	health := filepath.Join(dir, "hy.health")
	defer os.Remove(health)
	e = active.start(link, ip, r, -1, func(ok bool) {
		result := "failed"
		if ok {
			result = "ok"
		}
		_ = os.WriteFile(health, []byte(strconv.Itoa(os.Getpid())+" "+result), 0600)
	})
	if e != nil {
		return true, 54
	}
	cleanup, e := protectSession(guard, r, enableGuard, active.stop)
	if e != nil {
		return true, 55
	}
	defer cleanup()
	markProvider(dir, r)
	running := svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	s <- running
	for req := range requests {
		if req.Cmd == svc.Interrogate {
			s <- running
		}
		if req.Cmd == svc.Stop || req.Cmd == svc.Shutdown {
			break
		}
	}
	s <- svc.Status{State: svc.StopPending, WaitHint: 10000}
	return false, 0
}

package main
import (
 "fmt"
 "net"
 "time"

 "github.com/amnezia-vpn/amneziawg-windows/v3/tunnel/winipcfg"
 "golang.org/x/sys/windows"
)

// Only elapsed time and interface counters go to the GUI, no peer details.
func printStats(pid uint32,hy bool){
 ifaceName:=name
 if currentXR(){ifaceName="VelaRouteXR"}else if hy{ifaceName="VelaRouteHY2"}
 nic,e:=net.InterfaceByName(ifaceName);if e!=nil{return}
 luid,e:=winipcfg.LUIDFromIndex(uint32(nic.Index));if e!=nil{return}
 row,e:=luid.Interface();if e!=nil{return}
 handle,e:=windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION,false,pid);if e!=nil{return}
 defer windows.CloseHandle(handle)
 var created,exit,kernel,user windows.Filetime
 if windows.GetProcessTimes(handle,&created,&exit,&kernel,&user)!=nil{return}
 sec:=max(int64(0),int64(time.Since(time.Unix(0,created.Nanoseconds())).Seconds()))
 fmt.Printf("%d %d %d %02d:%02d:%02d  ·  ↓ %.1f МиБ  ↑ %.1f МиБ",pid,row.InOctets,row.OutOctets,sec/3600,sec/60%60,sec%60,float64(row.InOctets)/(1<<20),float64(row.OutOctets)/(1<<20))
}

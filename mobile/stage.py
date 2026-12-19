"""Stage shared VelaRoute sources in Hysteria's module for internal/tun access."""
from pathlib import Path
import shutil

w = Path("windows/awg")
app = Path("hy/app")
m = app / "mobile"
shutil.copytree("mobile/core", m)
for name in ("hy.go", "dns.go", "dns_test.go"):
    shutil.copy(w / "engine" / name, m)
def segment(file, start, end):
    return (w / file).read_text().split(start, 1)[1].split(end, 1)[0]
(m / "profile.go").write_text((w / "engine/import.go").read_text().split(" c,e:=conf.FromWgQuick")[0].replace(' "github.com/amnezia-vpn/amneziawg-windows/v3/conf"', '') + ' return s,nil\n}\n')
(m / "socket.go").write_text('''package main
import ("net"; "net/netip"; "sync"
"github.com/apernet/hysteria/core/v2/client"
"github.com/apernet/hysteria/extras/v2/obfs")
type salamander''' + segment("hy/main.go","type salamander","func makeTun"))
t = app / "internal/tun"
shutil.copy(w / "tun/vela_dns.go", t)
src = (w / "tun/server.go").read_text()
src = src[:src.index("if !isIPv6Supported()")] + src[src.index("ctx, cancel :="):]
src = src[:src.index("// sing-tun needs")] + "interfaceFinder := control.NewDefaultInterfaceFinder()\n" + src[src.index("tunOpts :="):]
src = src.replace("IfName string", "FD int\n IfName string").replace("InterfaceMonitor:         interfaceMonitor,", "FileDescriptor: s.FD,").replace("GSO:          true", "GSO: false").replace("ForwarderBindInterface: true","ForwarderBindInterface: false")
# Android excludes the VPN UID. Keep TCP return traffic inside the userspace
# stack instead of depending on kernel routing back to a local TCP listener.
assert src.count("tun.NewSystem(") == 1
src = src.replace("tun.NewSystem(", "tun.NewGVisor(")
(t / "server.go").write_text(src)

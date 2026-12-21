"""Share complete Go sources with Windows, keeping OS-specific adapters separate."""
from pathlib import Path
import shutil

w = Path("windows/awg")
app = Path("hy/app")
m = app / "mobile"
shutil.copytree("mobile/core", m)
for name in ("reality.go", "reality_test.go", "reality_profile_test.go", "hy.go", "import.go", "dns.go", "dns_test.go", "dns_check.go", "dns_check_test.go", "exit.go", "exit_test.go", "feed.go", "feed_test.go"):
    shutil.copy(w / "engine" / name, m)
shutil.copy(w / "hy/socket.go", m)
t = app / "internal/tun"
for name in ("vela_dns.go", "server.go"):
    shutil.copy(w / "tun" / name, t)
shutil.copy("mobile/tun/platform.go", t / "vela_platform.go")

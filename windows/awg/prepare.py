"""Stage Windows integration separately from immutable upstream checkouts."""
from pathlib import Path
import shutil
import subprocess

APP = Path(__file__).parent
GO = (APP / ".go-version").read_text().strip()
AWG = "v3.1.20261116"


def run(directory: Path, *args: str) -> None:
    subprocess.run(args, cwd=directory, check=True)


def support(source: Path, target: Path, adapter: Path) -> None:
    """Supply upstream platform helpers alongside VelaRoute's own entry points."""
    shutil.copytree(adapter, target, ignore=shutil.ignore_patterns("firewall"))
    for item in source.glob("*.go"):
        if not item.name.endswith("_test.go") and not (target / item.name).exists():
            shutil.copy2(item, target)


def stage() -> None:
    awg = Path("upstream")
    hy = Path("hysteria/app")
    # Keep upstream repository trees read-only. Only the private staging
    # directories contain the Windows-specific service and DNS adapters.
    shutil.copytree("official-awg", awg, ignore=shutil.ignore_patterns(".git", "tunnel"))
    support(Path("official-awg/tunnel"), awg / "tunnel", APP / "adapter")
    support(Path("official-awg/tunnel/firewall"), awg / "tunnel/firewall", APP / "adapter/firewall")
    for item in Path("official-awg/tunnel").iterdir():
        if item.is_dir() and item.name != "firewall":
            shutil.copytree(item, awg / "tunnel" / item.name)
    shutil.copytree("official-hy", "hysteria", ignore=shutil.ignore_patterns(".git", "app"))
    hy.mkdir()
    for file in ("go.mod","go.sum"):
        shutil.copy2(Path("official-hy/app") / file, hy)
    support(Path("official-hy/app/internal/tun"),hy / "internal/tun",APP / "tun")
    shutil.copytree(awg / "tunnel/firewall",hy / "internal/velafw",ignore=shutil.ignore_patterns("*_test.go"))
    for root in (awg, hy.parent, hy):
        if (root / "go.work").exists():
            run(root, "go", "work", "edit", f"-go={GO}")
    run(awg, "go","mod","edit",f"-go={GO}",f"-require=github.com/amnezia-vpn/amneziawg-go/v3@{AWG}")
    run(awg,"go","mod","download","github.com/amnezia-vpn/amneziawg-go/v3")
    run(awg,"go","mod","edit","-require=github.com/makiuchi-d/gozxing@v0.1.1",
        "-require=golang.org/x/xerrors@v0.0.0-20240903120638-7835f813f4da")
    run(awg,"go","mod","download","github.com/makiuchi-d/gozxing","golang.org/x/xerrors")
    run(hy,"go","mod","edit",f"-go={GO}")
    for directory in ("official-awg","official-hy"):
        run(Path(directory),"git","diff","--exit-code","HEAD")


if __name__ == "__main__":
    stage()

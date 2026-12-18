"""Publish the Windows job's artifacts without rebuilding any binary."""
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time
import zipfile


def gh(*args):
    return subprocess.check_output(["gh", *args], text=True).strip()


def check(ok, message):
    if not ok:
        raise RuntimeError(message)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def version(tag):
    match = re.fullmatch(r"v([0-9]{1,6})\.([0-9]{1,6})\.([0-9]{1,6})-awg\.([0-9]{1,6})", tag)
    check(match, "Unknown Windows version format")
    return tuple(map(int, match.groups()))


def download(name, directory):
    gh("run", "download", os.environ["GITHUB_RUN_ID"], "-n", name, "-D", directory)
    root = Path(directory)
    if directory != "ui":
        names = set()
        for line in (root / "SHA256SUMS").read_text().splitlines():
            sha, name = line.split("  ", 1)
            check(Path(name).name == name and name not in names, "Invalid manifest")
            names.add(name)
            check(digest(root / name) == sha.lower(), f"Checksum failed for {name}")
        check(names == {p.name for p in root.iterdir()} - {"SHA256SUMS"}, "Incomplete manifest")
    return root


def publish():
    tag = os.environ["VELA_TAG"]
    sha = os.environ["GITHUB_SHA"]
    repo = os.environ["GITHUB_REPOSITORY"]
    api = f"repos/{repo}"
    latest = json.loads(gh("api", api + "/releases/latest"))
    old = latest["tag_name"]
    if version(tag) <= version(old):
        print(f"Skipping {tag}, latest is {old}")
        return
    setup = download("VelaRoute-AWG-Setup-x64", "setup") / "VelaRoute-AWG-Setup-x64.exe"
    dist = download("VelaRoute-AWG-Windows-x64", "dist")
    ui = download("AWG-UI", "ui")
    manifest = json.loads((dist / "components.json").read_text())
    for name, file in (("Hysteria", "VelaHy.exe"), ("Amnezia", "VelaEngine.exe")):
        entry = manifest[name]
        check(entry["Tag"] == tag and entry["Digest"] == digest(dist / file), name)
    archive = Path("VelaRoute-AWG-Windows-x64.zip")
    with zipfile.ZipFile(archive, "w", compression=zipfile.ZIP_DEFLATED) as z:
        for path in sorted(dist.iterdir()):
            z.write(path, path.name)
    files = [setup, archive, ui / "preview.png", ui / "dark.png", ui / "settings.png"]
    sums = Path("SHA256SUMS")
    sums.write_text("".join(f"{digest(p)}  {p.name}\n" for p in files))
    files.append(sums)
    url = f"https://github.com/{repo}"
    notes = Path(__file__).with_name("RELEASE.md").read_text()
    notes += "\n## Интерфейс\n"
    for path, label in zip(files[2:5], ["Главное окно", "Тёмная тема", "Настройки"]):
        notes += f"\n![{label}]({url}/releases/download/{tag}/{path.name})\n"
    notes += f"\n[Изменения]({url}/compare/{old}...{tag}) · [Проверки Windows]({url}/actions/runs/{os.environ['GITHUB_RUN_ID']})\n"
    Path("notes.md").write_text(notes)
    check(gh("api", api + "/git/ref/heads/release/windows", "--jq", ".object.sha") == sha,
          "The release branch has advanced")
    print(gh("release", "create", tag, "--target", sha, "--latest", "--title",
             f"VelaRoute {tag} · Windows x64", "--notes-file", "notes.md", *map(str, files)))
    for _ in range(10):
        latest = json.loads(gh("api", api + "/releases/latest"))
        if latest["tag_name"] == tag:
            break
        time.sleep(3)
    check(latest["tag_name"] == tag and not latest["prerelease"], "Latest mismatch")
    assets = {a["name"]: a["digest"] for a in latest["assets"]}
    gh("release", "download", tag, "-D", "verified")
    for path in files:
        expected = digest(path)
        check(assets[path.name] == "sha256:" + expected == "sha256:" + digest(Path("verified") / path.name),
              f"Published file mismatch for {path.name}")
        print(path.name, expected)
    print("Verified Latest", tag)


if __name__ == "__main__":
    publish()

<div align="center">

# VelaRoute

**Native VPN client for Windows x64 and Android ARM64 supporting AmneziaWG, Hysteria 2, and VLESS REALITY**

<p>
  <a href="README.md">Русский</a> · <strong>English</strong>
</p>

<p>
  <a href="https://github.com/maratrubinov-creator/velaroute/releases/latest"><img src="https://img.shields.io/github/v/release/maratrubinov-creator/velaroute?style=flat-square&label=release&color=0078d4" alt="Release"></a>
  <a href="https://github.com/maratrubinov-creator/velaroute/actions/workflows/windows-awg.yml"><img src="https://img.shields.io/github/actions/workflow/status/maratrubinov-creator/velaroute/windows-awg.yml?branch=main&style=flat-square&label=Windows%20CI" alt="Windows CI"></a>
  <a href="https://github.com/maratrubinov-creator/velaroute/actions/workflows/android-vpn.yml"><img src="https://img.shields.io/github/actions/workflow/status/maratrubinov-creator/velaroute/android-vpn.yml?branch=main&style=flat-square&label=Android%20CI" alt="Android CI"></a>
  <img src="https://img.shields.io/badge/platforms-Windows%20x64%20%7C%20Android%20ARM64-555?style=flat-square" alt="Windows x64 | Android ARM64">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue?style=flat-square" alt="License: MIT"></a>
</p>

<p>
  <a href="#downloads--guides">Downloads</a> ·
  <a href="#features">Features</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="#development--layout">Development</a> ·
  <a href="#archive">Archive</a>
</p>

<br>

<img src="docs/screens/awg-windows.png" alt="VelaRoute for Windows (sample profiles)" width="90%">

<sub>Screenshot shows sample test profiles.</sub>

</div>

---

## Downloads & Guides

Windows x64 **0.20.0** and Android ARM64 **0.20.0** sources live in a single monorepo. The source version on `main` does not guarantee a matching release asset is already published.

| Platform | Download | Detailed Guide | Update Channel |
| --- | --- | --- | --- |
| **Windows 10 / 11 (x64)** | [VelaRoute-AWG-Setup-x64.exe](https://github.com/maratrubinov-creator/velaroute/releases/latest/download/VelaRoute-AWG-Setup-x64.exe) | [Windows Guide (RU)](windows/awg/PLATFORM-README.md) | `Latest` on [Releases](https://github.com/maratrubinov-creator/velaroute/releases) |
| **Android 8.0+ (ARM64)** | [VelaRoute v0.20.0-android.27 (APK)](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.20.0-android.27) | [Android Guide (RU)](mobile/PLATFORM-README.md) | Highest stable release with APK & `update.json` |

> [!WARNING]
> The Windows installer is not Authenticode-signed and requires administrator privileges — Windows may display an unknown publisher warning. To upgrade from 0.19.0, install the new setup executable or APK over the existing installation without clearing data.

---

## Features

| Feature | Windows & Android Support |
| --- | --- |
| **AmneziaWG** | Native core (3.1 / 2.0); import `.conf`, `vpn://`, `amneziawg://`, or JSON profiles |
| **Hysteria 2** | Native core; `hy2://` and `hysteria2://` links, verified TLS, SNI, `alpn=h3`, Salamander obfs |
| **VLESS REALITY** | `vless://` over TCP (RAW) including `xtls-rprx-vision` (requires UUID, host, port, `sni`, `pbk`; no gRPC) |
| **VLESS XHTTP** | Both clients support TLS and REALITY from 0.20.0. Unsupported XHTTP entries in subscriptions are skipped |
| **Subscriptions** | Direct HTTPS URL (up to 64 profiles / 1 MiB), plain or Base64 link lists, or single `.conf`; redirects rejected; daily auto-refresh while disconnected |
| **DNS & Diagnostics** | Auto, Cloudflare, Quad9, or Google Public DNS; DoH probe to `example.com`; ping all servers; optional `ipwho.is` exit-IP check (after confirmation) |
| **Kill Switch & Routing** | Full-tunnel Kill Switch while the VPN service is running; per-app split tunneling on Android; per-EXE bypass via local HTTP CONNECT proxy `127.0.0.1:18081` on Windows |
| **Stats, Themes & Updates** | Session duration, bytes transferred & live speed; system / light / dark themes; Quick Settings tile & auto-connect on Android; in-app updates with SHA-256 and Android signature checks |

---

## Architecture

```mermaid
flowchart LR
  subgraph WIN["Windows x64"]
    WU["UI (Rust / windows-sys)"] --> WE["Engine & TUN (Go)"]
    WE --> WD["Wintun · AmneziaWG · Hysteria 2 · Xray"]
  end
  subgraph AND["Android ARM64"]
    AU["UI (Kotlin / Java)"] --> AC["Shared Go core (mobile/stage.py)"]
    AC --> AD["VpnService · AmneziaWG · Hysteria 2 · Xray"]
  end
```

The Android build reuses shared Go source files from `windows/awg` via `mobile/stage.py`. Test both platforms whenever modifying shared code.

---

## Quick Start

**Windows:**
1. Run `VelaRoute-AWG-Setup-x64.exe` and approve the UAC prompt.
2. Under **Add profile**, select a configuration, text or QR image (PNG/JPEG) using **File or QR**, or use **Paste** for `vpn://`, `amneziawg://`, `hy2://`, `hysteria2://`, `vless://`, or an HTTPS subscription URL.
3. Select the profile and click **Connect**. See the [Windows guide (RU)](windows/awg/PLATFORM-README.md) for full details.

**Android:**
1. Install the ARM64 APK (Android 8.0+).
2. Tap **Add profile** to scan a QR code, paste from the clipboard or import a file (up to 256 KiB). Import starts immediately. You can also add HTTPS subscriptions in **Settings**. Disconnect the VPN and refresh existing subscriptions to import newly supported profiles.
3. Select the profile, tap **Connect**, and grant the VPN permission. See the [Android guide (RU)](mobile/PLATFORM-README.md) for full details.

---

## Development & Layout

| Path | Purpose |
| --- | --- |
| `windows/awg/` | Windows client: Rust UI, Go engine, TUN adapter, Xray runtime & Inno Setup script |
| `mobile/` | Android client: Kotlin/Java UI, JNI/Go bridge, `stage.py` & tests |
| `core/` | Early shared Rust/UniFFI components and prototype binary |
| `.github/workflows/` | `windows-awg.yml`, `android-vpn.yml` (PR build & test), `check.yml` |
| `START_HERE.md`, `HANDOFF.md`, `AGENTS.md` | Project map, handoff notes & contributor guidelines |

Also see: [split tunneling docs](docs/split-tunneling.md) · [third-party notices and upstream licenses](THIRD_PARTY.md).

---

<details>
<summary><strong>Archive & earlier prototypes (v0.15.0 and VLESS RAW/TCP)</strong></summary>

<br>

- Earlier Windows and Android builds (v0.15.0 and older) remain on the [Releases page](https://github.com/maratrubinov-creator/velaroute/releases).
- Early VLESS RAW/TCP + REALITY prototypes (bundled Xray-core v26.11.9, no AmneziaWG / Hysteria 2 / Kill Switch):
  - Windows x64: [`VelaRoute-Windows-x64.zip` (v0.1.0-prototype.2)](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/VelaRoute-Windows-x64.zip) — Proxy (SOCKS5 `127.0.0.1:10808`, HTTP `127.0.0.1:10809`) and experimental TUN.
  - Android 8+: [`VelaRoute-Android-debug.apk` (v0.1.0-prototype.1)](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/VelaRoute-Android-debug.apk) — Proxy only, debug build (prototype 2 APK was unsigned).
- Known prototype issues: on Android, the Disconnect button may leave the TUN interface open (stop VPN in Android settings); on Windows, links are not persisted and startup failure reasons are not shown.

</details>

---

<div align="center">
  <sub><a href="CHANGELOG.md">Changelog</a> · <a href="THIRD_PARTY.md">Third-Party Notices</a> · <a href="AGENTS.md">Contributor Guide</a> · <a href="LICENSE">MIT License</a></sub>
</div>

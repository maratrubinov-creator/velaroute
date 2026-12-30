<div align="center">

# VelaRoute

**Нативный VPN-клиент для Windows x64 и Android ARM64 с поддержкой AmneziaWG, Hysteria 2 и VLESS REALITY**

<p>
  <strong>Русский</strong> · <a href="README.en.md">English</a>
</p>

<p>
  <a href="https://github.com/maratrubinov-creator/velaroute/releases/latest"><img src="https://img.shields.io/github/v/release/maratrubinov-creator/velaroute?style=flat-square&label=release&color=0078d4" alt="Release"></a>
  <a href="https://github.com/maratrubinov-creator/velaroute/actions/workflows/windows-awg.yml"><img src="https://img.shields.io/github/actions/workflow/status/maratrubinov-creator/velaroute/windows-awg.yml?branch=main&style=flat-square&label=Windows%20CI" alt="Windows CI"></a>
  <a href="https://github.com/maratrubinov-creator/velaroute/actions/workflows/android-vpn.yml"><img src="https://img.shields.io/github/actions/workflow/status/maratrubinov-creator/velaroute/android-vpn.yml?branch=main&style=flat-square&label=Android%20CI" alt="Android CI"></a>
  <img src="https://img.shields.io/badge/platforms-Windows%20x64%20%7C%20Android%20ARM64-555?style=flat-square" alt="Windows x64 | Android ARM64">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue?style=flat-square" alt="License: MIT"></a>
</p>

<p>
  <a href="#загрузки-и-руководства">Загрузки</a> ·
  <a href="#возможности">Возможности</a> ·
  <a href="#архитектура">Архитектура</a> ·
  <a href="#быстрый-старт">Быстрый старт</a> ·
  <a href="#разработка-и-структура">Разработка</a> ·
  <a href="#архив-прототипов">Архив</a>
</p>

<br>

<img src="docs/screens/awg-windows.png" alt="VelaRoute для Windows (тестовые профили)" width="90%">

<sub>На снимке показаны тестовые данные.</sub>

</div>

---

## Загрузки и руководства

Исходники Windows x64 **0.20.0** и Android ARM64 **0.20.0** объединены в одном репозитории. Версия исходников в `main` не гарантирует, что соответствующая сборка уже опубликована.

| Платформа | Скачать | Подробная инструкция | Канал обновлений |
| --- | --- | --- | --- |
| **Windows 10 / 11 (x64)** | [VelaRoute-AWG-Setup-x64.exe](https://github.com/maratrubinov-creator/velaroute/releases/latest/download/VelaRoute-AWG-Setup-x64.exe) | [Руководство Windows](windows/awg/PLATFORM-README.md) | `Latest` среди [выпусков](https://github.com/maratrubinov-creator/velaroute/releases) |
| **Android 8.0+ (ARM64)** | [VelaRoute v0.20.0-android.27 (APK)](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.20.0-android.27) | [Руководство Android](mobile/PLATFORM-README.md) | Максимальная стабильная версия с APK и `update.json` |

> [!WARNING]
> Установщик Windows не имеет цифровой подписи Authenticode и требует прав администратора — система может показать предупреждение о неизвестном издателе. Для перехода с версии 0.19.0 установите новый установщик или APK поверх предыдущей версии без удаления данных.

---

## Возможности

| Возможность | Поддержка (Windows и Android) |
| --- | --- |
| **AmneziaWG** | Оригинальное ядро (3.1 / 2.0), импорт `.conf`, `vpn://`, `amneziawg://` и готового JSON |
| **Hysteria 2** | Оригинальное ядро, ссылки `hy2://` и `hysteria2://`, TLS с проверкой сертификата, SNI, `alpn=h3`, Salamander |
| **VLESS REALITY** | Ссылки `vless://` поверх TCP (RAW), включая `xtls-rprx-vision` (нужны UUID, хост, порт, `sni` и `pbk`; gRPC не поддерживается) |
| **VLESS XHTTP** | С версии 0.20.0 на обеих платформах с TLS или REALITY. Несовместимые записи XHTTP в подписке пропускаются |
| **Подписки** | Прямой HTTPS-адрес (до 64 профилей / 1 МиБ), списки ссылок, Base64 или одиночный `.conf`; без перенаправлений; ежедневное автообновление при отключённом VPN |
| **DNS и диагностика** | Автовыбор, Cloudflare, Quad9 или Google Public DNS; проверка DoH на `example.com`; пинг всех серверов; проверка внешнего IP через `ipwho.is` (по подтверждению) |
| **Kill Switch и маршруты** | Kill Switch блокирует обход полного туннеля, пока работает служба VPN; на Android — раздельное туннелирование по приложениям; на Windows — исключения для EXE через локальный HTTP CONNECT `127.0.0.1:18081` |
| **Статистика и обновления** | Длительность сеанса, объём данных и скорость; системная / светлая / тёмная темы; плитка быстрых настроек и автоподключение на Android; проверка SHA-256 и подписи при обновлении из приложения |

---

## Архитектура

```mermaid
flowchart LR
  subgraph WIN["Windows x64"]
    WU["UI (Rust / windows-sys)"] --> WE["Engine & TUN (Go)"]
    WE --> WD["Wintun · AmneziaWG · Hysteria 2 · Xray"]
  end
  subgraph AND["Android ARM64"]
    AU["UI (Kotlin / Java)"] --> AC["Общие Go-модули (mobile/stage.py)"]
    AC --> AD["VpnService · AmneziaWG · Hysteria 2 · Xray"]
  end
```

Сборка Android использует общие Go-файлы из `windows/awg` через `mobile/stage.py`. При изменении общего кода проверяйте обе платформы.

---

## Быстрый старт

**Windows:**
1. Запустите `VelaRoute-AWG-Setup-x64.exe` и подтвердите запрос UAC.
2. В разделе **Добавить профиль** выберите **Файл или QR** (конфигурация, текст, QR в PNG/JPEG) или кнопкой **Вставить** добавьте `vpn://`, `amneziawg://`, `hy2://`, `hysteria2://`, `vless://` либо HTTPS-подписку.
3. Выберите профиль и нажмите **Подключить** — подробности в [руководстве Windows](windows/awg/PLATFORM-README.md).

**Android:**
1. Установите APK ARM64 (Android 8.0+).
2. Нажмите **Добавить профиль**. Сканируйте QR-код, вставьте текст из буфера обмена или выберите файл до 256 КиБ. Импорт начинается сразу. HTTPS-подписку также можно добавить в **Настройках**. Для получения новых профилей отключите VPN и обновите подписку.
3. Выберите профиль, нажмите **Подключить** и подтвердите системное разрешение VPN — подробности в [руководстве Android](mobile/PLATFORM-README.md).

---

## Разработка и структура

| Путь | Назначение |
| --- | --- |
| `windows/awg/` | Клиент Windows: интерфейс на Rust, Go-движок, TUN, интеграция Xray и сценарий Inno Setup |
| `mobile/` | Клиент Android: Kotlin/Java, JNI/Go-связка, `stage.py` и тесты |
| `core/` | Общие ранние Rust/UniFFI-компоненты и бинарник прототипа |
| `.github/workflows/` | `windows-awg.yml`, `android-vpn.yml` (сборка и тесты на PR), `check.yml` |
| `START_HERE.md`, `HANDOFF.md`, `AGENTS.md` | Маршрут по проекту, передача разработки и правила работы |

Дополнительно: [раздельное туннелирование](docs/split-tunneling.md) · [сторонние компоненты и их лицензии](THIRD_PARTY.md).

---

<details>
<summary><strong>Архив прототипов (v0.15.0 и VLESS RAW/TCP)</strong></summary>

<br>

- Прежние выпуски Windows и Android (v0.15.0 и ранее) доступны на [странице релизов](https://github.com/maratrubinov-creator/velaroute/releases).
- Ранние прототипы VLESS RAW/TCP + REALITY (на встроенном Xray-core v26.11.9, без поддержки AmneziaWG / Hysteria 2 / Kill Switch):
  - Windows x64: [`VelaRoute-Windows-x64.zip` (v0.1.0-prototype.2)](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/VelaRoute-Windows-x64.zip) — Proxy (SOCKS5 `127.0.0.1:10808`, HTTP `127.0.0.1:10809`) и экспериментальный TUN.
  - Android 8+: [`VelaRoute-Android-debug.apk` (v0.1.0-prototype.1)](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/VelaRoute-Android-debug.apk) — только Proxy, отладочная сборка (APK прототипа 2 не подписан).
- Известные проблемы архивных прототипов: на Android TUN-интерфейс может не закрываться кнопкой «Отключить» (отключайте в настройках Android); на Windows ссылка не сохраняется и причина ошибки запуска не показывается.

</details>

---

<div align="center">
  <sub><a href="CHANGELOG.md">История изменений</a> · <a href="THIRD_PARTY.md">Сторонние компоненты</a> · <a href="AGENTS.md">Правила разработки</a> · Лицензия <a href="LICENSE">MIT</a></sub>
</div>

# VelaRoute

Нативный клиент для Windows x64 и Android 8+. Общее ядро написано на Rust. Текущий прототип поддерживает одну ссылку VLESS RAW/TCP + REALITY, включая Vision.

## [Прототип 2 · v0.1.0-prototype.2](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-prototype.2)

**[Windows x64 · ZIP](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/VelaRoute-Windows-x64.zip)** · [Android ARM64 / ARMv7 · APK без подписи](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/VelaRoute-Android-unsigned.apk) · [SHA256SUMS](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/SHA256SUMS)

> [!IMPORTANT]
> **APK без подписи не устанавливается.** Для Windows больше не нужен .NET. Полное подключение к серверу и защиту от утечек ещё предстоит проверить.

[Все выпуски](https://github.com/maratrubinov-creator/velaroute/releases) · [Что изменилось](CHANGELOG.md) · [Техническое задание](docs/TZ.md) · [Отчёт по аудиту](https://github.com/maratrubinov-creator/velaroute/pull/3) · [Проверки сборки](https://github.com/maratrubinov-creator/velaroute/actions/runs/49387791451)

## Windows

Распакуйте ZIP в новую папку. Сохраните рядом `VelaRoute.exe`, `xray.exe`, `wintun.dll` и файлы лицензий. Вставьте в окно клиента одну ссылку `vless://`.

| Режим | Как использовать | Какой трафик проходит через клиент |
| --- | --- | --- |
| Proxy | Запустите без повышения прав, нажмите «Запустить Proxy». В нужной программе укажите адрес и учётные данные из окна VelaRoute. | Только приложения с ручной настройкой прокси. |
| TUN · экспериментальный | Отключите ручной прокси. Запустите VelaRoute от имени администратора, выберите «TUN (тест)» и подтвердите изменение маршрутов и DNS. | Xray настраивает системные маршруты через Wintun. Работа на реальном сервере и отсутствие утечек пока не подтверждены. |

Локальный адрес — `127.0.0.1`. SOCKS5 использует порт `10808`, HTTP — `10809`. Пароль меняется при перезапуске приложения. Перед отключением Proxy верните прежние настройки в своих программах.

## Android

Второй прототип собран в режиме Release для ARM64 и ARMv7. Это неподписанный файл для проверки сборки. Не удаляйте установленный клиент ради этого APK. [Первый прототип](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-prototype.1) содержит APK с отладочной подписью и поддерживает только локальный прокси.

## Проверки и ограничения

На Windows в CI проверены авторизация SOCKS5 и HTTP, завершение Xray при аварии и передача HTTP через встроенный TUN по двум тестовым маршрутам. На Android проверены сборка, архитектуры, отключение отладки и включение лицензий в пакет. Системная служба Windows, Kill Switch, подписки, XHTTP, Hysteria 2 и AmneziaWG пока не готовы.

Чтобы сверить файлы с SHA256SUMS, выполните в папке загрузки команду для нужной платформы.

```powershell
Get-FileHash -Algorithm SHA256 .\VelaRoute-Windows-x64.zip
Get-FileHash -Algorithm SHA256 .\VelaRoute-Android-unsigned.apk
```

<details>
<summary>Архивные скриншоты · прототип 1</summary>

Окна предыдущего выпуска. Во втором прототипе интерфейс Windows переписан на Win32.

<table><tr><th>Windows</th><th>Android · эмулятор</th></tr>
<tr><td valign="top"><img src="docs/screens/windows.png" width="510" alt="Первый прототип Windows"></td>
<td valign="top"><img src="docs/screens/android.png" width="185" alt="Первый прототип Android"></td></tr></table>
</details>

## English

[Prototype 2](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-prototype.2) supports VLESS RAW/TCP + REALITY with Vision. Extract the Windows ZIP into a new folder. Use Proxy with the credentials displayed in the window or run as administrator for experimental TUN. The Android APK is unsigned and cannot be installed as provided. End-to-end testing and leak checks are pending.

[GPL-3.0](LICENSE) · [Third-party notices](THIRD_PARTY.md)

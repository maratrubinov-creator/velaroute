# VelaRoute

Нативный VPN-клиент для Windows и Android с общим ядром на Rust.

> [!WARNING]
> Ранний прототип. Подключение к настоящему серверу и отсутствие утечек не проверены.

## Скачать

| Платформа | Файл | Что умеет |
| --- | --- | --- |
| Windows x64 | **[VelaRoute-Windows-x64.zip](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/VelaRoute-Windows-x64.zip)** · прототип 2 | Proxy и экспериментальный TUN |
| Android 8+ | **[VelaRoute-Android-debug.apk](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/VelaRoute-Android-debug.apk)** · прототип 1 | Только Proxy, отладочная сборка |

APK прототипа 2 не подписан и **не устанавливается**, поэтому для телефона указана прежняя сборка. [Все выпуски](https://github.com/maratrubinov-creator/velaroute/releases)

## Что готово

| | Состояние |
| --- | --- |
| VLESS RAW/TCP + REALITY, Vision | есть |
| Proxy (SOCKS5 и HTTP) | есть |
| TUN на встроенном Xray-core v26.11.9 | экспериментально |
| XHTTP, подписки, Hysteria 2, AmneziaWG | нет |
| Kill Switch, служба Windows | нет |

## Запуск на Windows

1. Распакуйте ZIP в новую папку и не разделяйте файлы.
2. Запустите `VelaRoute.exe` и вставьте ссылку `vless://`.
3. **Proxy:** нажмите «Запустить Proxy». В нужной программе укажите `127.0.0.1`, порт `10808` (SOCKS5) или `10809` (HTTP), логин и пароль из окна.
4. **TUN:** запустите от имени администратора и нажмите «TUN (тест)». Меняются маршруты и DNS системы.

## Известные проблемы

- **Android, TUN.** Кнопки «Отключить» и переход из TUN в Proxy, судя по коду, не закрывают VPN-интерфейс: интернет может пропасть. Отключайте VPN в настройках Android. На телефоне не проверено.
- **Windows.** Ссылка не сохраняется, причина ошибки запуска не показывается.

## Документы

[История изменений](CHANGELOG.md) · [Техническое задание](docs/TZ.md) · [Сторонние компоненты](THIRD_PARTY.md) · [Лицензия GPL-3.0](LICENSE)

## English

Early native VPN client prototype for Windows and Android. Windows: use prototype 2. Android: only the prototype 1 debug APK can be installed (proxy only). Real-server and leak testing are pending.

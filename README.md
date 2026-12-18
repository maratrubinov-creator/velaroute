# VelaRoute

Нативный VPN-клиент. Сейчас основное направление разработки — **AmneziaWG и Hysteria 2 для Windows x64**. Прототипы VLESS для Windows и Android доступны отдельно.

## VelaRoute AWG · Windows x64

**[Скачать установщик Windows x64](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.6.1-awg.1/VelaRoute-AWG-Setup-x64.exe)** · [Портативная версия](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.6.1-awg.1/VelaRoute-AWG-Windows-x64.zip) · [SHA256SUMS](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.6.1-awg.1/SHA256SUMS) · [Описание v0.6.1-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.6.1-awg.1) · [Проверки](https://github.com/maratrubinov-creator/velaroute/actions/runs/50136695340)

> [!WARNING]
> Тестовая сборка. Установщик без цифровой подписи. Требуются права администратора. Шифрованный обмен проверен между тестовыми узлами. Внешний сервер, полный маршрут и отсутствие утечек DNS и IPv6 требуют проверки.

![Окно VelaRoute с тестовыми профилями](docs/screens/awg-windows.png)

Окно по умолчанию развёрнуто. Дважды щёлкните по заголовку, чтобы изменить размер. На снимке тестовые данные.

### Быстрый запуск

1. Отключите другой VPN. Закройте предыдущий клиент и запустите установщик. Для портативной версии распакуйте ZIP в отдельную папку и запустите `VelaRoute.exe`. Устанавливать AmneziaVPN не требуется.
2. Выберите файл `.conf` или готовый профиль JSON. Можно вставить многострочный текст конфигурации, `vpn://`, `amneziawg://` или прямую HTTPS-ссылку на профиль и нажать **Добавить**. Для текста используйте Ctrl+V или **Вставить**. Имя берётся из файла, данных ключа или комментария перед `[Peer]`. Загрузка однократная, до 1 МБ, без перенаправлений.
3. Выберите профиль и нажмите **Подключить**. Для остановки нажмите ту же кнопку. Перед сменой профиля отключите туннель.

**Обновление и удаление.** Отключите туннель и нажмите «Обновления». Для приватного репозитория нужен авторизованный GitHub CLI либо скачивание установщика через браузер. Удаление через «Установленные приложения» сохраняет профили.

**Hysteria 2 (экспериментально).** Вставьте ссылку `hy2://` или `hysteria2://` и нажмите «Добавить». Поддерживаются TLS с проверкой сертификата, SNI, `alpn=h3`, `security=tls`, Salamander и один порт. Статус TUN означает запуск адаптера. Проверьте сайты отдельно. DNS на порту 53 отправляется через туннель к Cloudflare DoH. [Движок sing-box](https://github.com/SagerNet/sing-box/tree/73bfb99ebce7923c485435e4faf8571b412065a9).

**Amnezia Premium.** Нажмите **Кабинет Amnezia Premium**, скачайте файл AmneziaWG для нужной локации и откройте его кнопкой **Файл**. [Инструкция Amnezia](https://docs.amnezia.org/ru/documentation/instructions/use-amneziawg-app/). Активация подписки и синхронизация стран в самом клиенте не поддерживаются.

**Пинг всех** проверяет ICMP по текущим маршрутам Windows. Сервер может не отвечать на ICMP и при этом принимать VPN-соединения. Статус «Подключено» означает успешный обмен ключами за последние три минуты.

Профили зашифрованы средствами Windows и доступны администраторам компьютера. После аварийного закрытия окна служба может продолжить работу. Откройте приложение снова и отключите туннель.

[Исходники этой сборки](https://github.com/maratrubinov-creator/velaroute/tree/v0.6.1-awg.1/windows/awg) · [Разработка в PR №4](https://github.com/maratrubinov-creator/velaroute/pull/4) · [История версий](CHANGELOG.md) · [Все выпуски](https://github.com/maratrubinov-creator/velaroute/releases)

## Архив · VLESS RAW/TCP + REALITY

Эти сборки используют Xray и не поддерживают профили AmneziaWG.

| Платформа | Файл | Что умеет |
| --- | --- | --- |
| Windows x64 | **[VelaRoute-Windows-x64.zip](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/VelaRoute-Windows-x64.zip)** · прототип 2 | Proxy и экспериментальный TUN |
| Android 8+ | **[VelaRoute-Android-debug.apk](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/VelaRoute-Android-debug.apk)** · прототип 1 | Только Proxy, отладочная сборка |

APK прототипа 2 не подписан и **не устанавливается**, поэтому для телефона указана прежняя сборка. [Все выпуски](https://github.com/maratrubinov-creator/velaroute/releases)

**Android в разработке (ветка `feature/android-material-you`, не выпущено):** интерфейс на Material 3 с динамическими цветами Material You (Android 12+) и кнопка ручной проверки и установки обновлений. Обновление заработает только при подписанном APK `VelaRoute-Android.apk` в выпуске и доступном источнике. Подробности и ограничения: [docs/ANDROID.md](docs/ANDROID.md).

### Возможности прототипа 2

| | Состояние |
| --- | --- |
| VLESS RAW/TCP + REALITY, Vision | есть |
| Proxy (SOCKS5 и HTTP) | есть |
| TUN на встроенном Xray-core v26.11.9 | экспериментально |
| XHTTP, подписки, Hysteria 2, AmneziaWG | нет |
| Kill Switch, служба Windows | нет |

### Запуск VLESS на Windows

1. Распакуйте ZIP в новую папку и не разделяйте файлы.
2. Запустите `VelaRoute.exe` и вставьте ссылку `vless://`.
3. **Proxy:** нажмите «Запустить Proxy». В нужной программе укажите `127.0.0.1`, порт `10808` (SOCKS5) или `10809` (HTTP), логин и пароль из окна.
4. **TUN:** запустите от имени администратора и нажмите «TUN (тест)». Меняются маршруты и DNS системы.

### Известные проблемы прототипов

- **Android, TUN.** Кнопки «Отключить» и переход из TUN в Proxy, судя по коду, не закрывают VPN-интерфейс: интернет может пропасть. Отключайте VPN в настройках Android. На телефоне не проверено.
- **Windows.** Ссылка не сохраняется, причина ошибки запуска не показывается.

## Документы

[История изменений](CHANGELOG.md) · [Техническое задание](docs/TZ.md) · [Android: тема и обновление](docs/ANDROID.md) · [Сторонние компоненты](THIRD_PARTY.md) · [Лицензия GPL-3.0](LICENSE)

## English

Windows x64 development focuses on the standalone AmneziaWG client. VLESS prototypes for Windows and Android remain available separately. All builds are experimental.

# VelaRoute

Исходники Windows x64 и Android ARM64 версии 0.19.0 объединены в одном дереве. Клиенты поддерживают AmneziaWG, Hysteria 2 и VLESS REALITY. Версия исходников не гарантирует, что соответствующая сборка уже опубликована.

| Платформа | Установка и настройка | Действующий канал обновлений |
|---|---|---|
| Windows | [Руководство](windows/awg/PLATFORM-README.md) | [Установщик и контрольные суммы](https://github.com/maratrubinov-creator/velaroute/releases/latest) |
| Android | [Руководство](mobile/PLATFORM-README.md) | [APK и сведения о выпуске](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.19.0-android.20) |

## Разработка

Код Android находится в `mobile`, код Windows в `windows/awg`. Сборка Android также использует Go-файлы из `windows/awg` через `mobile/stage.py`. При их изменении проверяйте обе платформы.

При проверке pull request сценарии `android-vpn.yml` и `windows-awg.yml` собирают и тестируют клиенты без публикации. Новые клиенты читают выпуски из `velaroute`. Windows использует Latest. Android выбирает максимальную стабильную версию с APK и update.json среди 30 последних выпусков. Для установленных версий 0.19.0 сохраняются прежние каналы `velaroute-windows` и `velaroute-android`. Для перехода с Windows 0.19.0 вручную установите первый более новый выпуск из `velaroute`. В старый канал Windows новые файлы автоматически не копируются. Для Android нужны `ANDROID_PUBLISH_TOKEN` и прежний `ANDROID_SIGNING`. Не используйте инструкции по выпуску 0.15.0 для публикации версии 0.19.0.

## Архив инструкций до объединения

<details>
<summary>Версия 0.15.0 и ранние прототипы</summary>

Клиент AmneziaWG 3.1 и Hysteria 2 для Windows x64 и Android ARM64. Обе платформы используют оригинальные ядра протоколов. Прототипы VLESS находятся в архивном разделе.

[Старт для нового чата](START_HERE.md) · [Состояние и передача проекта](HANDOFF.md) · [История версий](CHANGELOG.md)

## Android ARM64 · 0.15.0 (15015)

[Скачать APK](https://github.com/maratrubinov-creator/velaroute-android/releases/download/v0.15.0-android.15/VelaRoute-Android-arm64-v8a.apk) · [Контрольная сумма](https://github.com/maratrubinov-creator/velaroute-android/releases/download/v0.15.0-android.15/SHA256SUMS) · [Проверки выпуска](HANDOFF.md) · [Инструкция](mobile/README.md)

Android 8 и новее. Для обновления поверх 0.11.0 используйте ту же подпись. Перед установкой сохраните исходные конфигурации. Постоянная версия устанавливается рядом со старой (6). Отключите прежний VPN и один раз импортируйте исходные конфигурации в новый клиент. Дальше используйте «Настройки → Проверить обновления».

Выберите «Добавить профиль», импортируйте конфигурацию, нажмите «Подключить» и подтвердите разрешение VPN. Для удаления отключите VPN и выберите «⋮ → Удалить» рядом с профилем. Скриншоты доступны за исключением окна ввода ключа.

## VelaRoute AWG · Windows x64

**[Скачать установщик Windows x64](https://github.com/maratrubinov-creator/velaroute-windows/releases/download/v0.15.0-awg.1/VelaRoute-AWG-Setup-x64.exe)** · [Портативная версия](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.15.0-awg.1/VelaRoute-AWG-Windows-x64.zip) · [SHA256SUMS](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.15.0-awg.1/SHA256SUMS) · [Описание v0.15.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.15.0-awg.1) · [Проверки выпуска](HANDOFF.md)

> [!WARNING]
> Тестовая сборка. Установщик без цифровой подписи. Требуются права администратора. Шифрованный обмен проверен между тестовыми узлами. Внешний сервер, полный маршрут и отсутствие утечек DNS и IPv6 требуют проверки.

![Окно VelaRoute с тестовыми профилями](docs/screens/awg-windows.png)

Окно по умолчанию развёрнуто. Дважды щёлкните по заголовку, чтобы изменить размер. На снимке тестовые данные.

### Быстрый запуск

1. Отключите другой VPN. Закройте предыдущий клиент и запустите установщик. Для портативной версии распакуйте ZIP в отдельную папку и запустите `VelaRoute.exe`. Устанавливать AmneziaVPN не требуется.
2. Выберите файл `.conf` или готовый профиль JSON. Можно вставить многострочный текст конфигурации, `vpn://`, `amneziawg://` или прямую HTTPS-ссылку на профиль и нажать **Добавить**. Для текста используйте Ctrl+V или **Вставить**. Имя берётся из файла, данных ключа или комментария перед `[Peer]`. Загрузка однократная, до 1 МБ, без перенаправлений.
3. Выберите профиль и нажмите **Подключить**. Для остановки нажмите ту же кнопку. Перед сменой профиля отключите туннель.

**Обновление и удаление.** Отключите туннель и нажмите «Обновления». С версии 0.11.0 установщик доступен без входа. Для обновления отдельных компонентов из закрытого репозитория нужен GitHub CLI. Удаление через «Установленные приложения» сохраняет профили.

**Hysteria 2 (экспериментально).** Вставьте ссылку `hy2://` или `hysteria2://` и нажмите «Добавить». Поддерживаются TLS с проверкой сертификата, SNI, `alpn=h3`, `security=tls`, Salamander и один порт. Для проверки Hysteria 2 клиент запрашивает example.com через DoH внутри туннеля. Положительный ответ подтверждает этот маршрут. Доступность остальных сайтов проверяется отдельно. [Оригинальное ядро Hysteria 2](https://github.com/HyNetworks/hysteria/tree/9e099131c474a699d2c310bab676d0d717c497f0).

**Amnezia Premium.** Нажмите **Кабинет Amnezia Premium**, скачайте файл AmneziaWG для нужной локации и откройте его кнопкой **Файл**. [Инструкция Amnezia](https://docs.amnezia.org/ru/documentation/instructions/use-amneziawg-app/). Активация подписки и синхронизация стран в самом клиенте не поддерживаются.

**Пинг всех** проверяет ICMP по текущим маршрутам Windows. Сервер может не отвечать на ICMP и при этом принимать VPN-соединения. У AmneziaWG статус «Подключено» означает успешный обмен ключами за последние три минуты.

Профили зашифрованы средствами Windows и доступны администраторам компьютера. После аварийного закрытия окна служба может продолжить работу. Откройте приложение снова и отключите туннель.

[Исходники этой сборки](https://github.com/maratrubinov-creator/velaroute/tree/v0.15.0-awg.1/windows/awg) · [История версий](CHANGELOG.md) · [Все выпуски](https://github.com/maratrubinov-creator/velaroute/releases)

### DNS и маршруты

Для обеих платформ доступны Cloudflare, Quad9, Google Public DNS и автоматический выбор по первому успешному ответу. География anycast-узлов зависит от сети. Без Kill Switch трафик к IP сервера может идти напрямую для доступа к панели. Сервисы на этом IP могут видеть внешний адрес устройства. На Android из VPN исключён сам клиент. Для полного туннеля доступен Kill Switch на время работы службы. После отключения восстанавливается обычный доступ в сеть. При восстановлении связи используется тот же профиль.

## Архив · VLESS RAW/TCP + REALITY

Эти сборки используют Xray и не поддерживают профили AmneziaWG.

| Платформа | Файл | Что умеет |
| --- | --- | --- |
| Windows x64 | **[VelaRoute-Windows-x64.zip](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.2/VelaRoute-Windows-x64.zip)** · прототип 2 | Proxy и экспериментальный TUN |
| Android 8+ | **[VelaRoute-Android-debug.apk](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/VelaRoute-Android-debug.apk)** · прототип 1 | Только Proxy, отладочная сборка |

APK прототипа 2 не подписан и **не устанавливается**, поэтому для телефона указана прежняя сборка. [Все выпуски](https://github.com/maratrubinov-creator/velaroute/releases)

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

[История изменений](CHANGELOG.md) · [Техническое задание](docs/TZ.md) · [Сторонние компоненты](THIRD_PARTY.md) · [Лицензия GPL-3.0](LICENSE)

## English

Windows x64 and Android ARM64 clients support AmneziaWG and Hysteria 2. All builds are experimental. Back up profiles before replacing the Android test APK.

</details>

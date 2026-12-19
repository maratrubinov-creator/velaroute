# VelaRoute · передача проекта · 19 декабря 2026

Рабочая база — main в [репозитории](https://github.com/maratrubinov-creator/velaroute). Приложения для Windows x64 и Android ARM64 используют AmneziaWG-Go 3.1.20261116 и оригинальное ядро Hysteria 2.14.1. Код ранних VLESS-прототипов сохранён отдельно. Не переносите в mobile обновлятор из старого android без проверки пакета и подписи.

## Кандидат 0.10.0

Ветки main и обе ветки выпуска получили код [a2726ceb](https://github.com/maratrubinov-creator/velaroute/commit/a2726ceb264e2759117488c3ff359066310fc090). Проверки PR № 9 прошли. После слияния GitHub заблокировал запуск заданий по причине биллинга. После восстановления доступа повторите [Windows](https://github.com/maratrubinov-creator/velaroute/actions/runs/50520501833) и [Android](https://github.com/maratrubinov-creator/velaroute/actions/runs/50520510016). После проверки Latest и SHA-256 обновите ссылки и таблицу ниже. APK из PR не подписан для распространения.

## Контрольные сборки

| Платформа | Тег | Исходники | CI |
| --- | --- | --- | --- |
| Windows | v0.7.1-awg.1 | [3a89bb90](https://github.com/maratrubinov-creator/velaroute/tree/3a89bb90b54c5d19f7094c4ac283f71cb45ff054/windows/awg) | [Windows AWG](https://github.com/maratrubinov-creator/velaroute/actions/runs/50364979593) |
| Android | v0.9.0-android.8 | [b2510061](https://github.com/maratrubinov-creator/velaroute/tree/b2510061787c71c16579ed05e0a204f076dba1d5/mobile) | [Android VPN](https://github.com/maratrubinov-creator/velaroute/actions/runs/50405226108) |

## Устройство

- Windows — Rust/Win32 в windows/awg/src, Go-контроллер в engine, служба AmneziaWG и адаптер в adapter, Hysteria в hy и tun, Inno Setup в setup.iss. Профили DPAPI. Встроенный механизм обновлений ориентирован на Latest Windows, отдельные компоненты проверяются по ABI и SHA-256.
- Android — Kotlin, Jetpack Compose и Material 3 в mobile/java/VelaUi.kt, Gradle 8.13 и JDK 17. Контроллер на Java, изолированный процесс :vpn, VpnService и JNI в mobile/core. Для Hysteria 2 используется sing-tun с gVisor. Java последовательно вызывает подготовку, запуск и остановку Go. Секреты в Android Keystore и AES-GCM. Имена профилей открыты. Пакет app.velaroute.android использует постоянный сертификат из ANDROID_SIGNING. При утрате секрета восстановите исходный ключ. Ключ не пересоздавать. ANDROID_PUBLISH_TOKEN даёт право Contents Read and write только для velaroute-android. При истечении обновите секрет и повторите задание publish. В открытом репозитории размещаются APK, SHA256SUMS и update.json.
- Общие параметры DNS и разбор профилей поступают из windows/awg/engine через mobile/stage.py. Изменения общего кода требуют обеих проверок. Не публикуйте настоящие ссылки, приватные ключи и журналы с учётными данными.
- Hysteria 2 проверяет DoH через клиент QUIC. AmneziaWG сообщает о недавнем обмене ключами. Успешная проверка не гарантирует доступность каждого сайта. IP сервера исключён из маршрутизации для доступа к панели. При отказе проверки TUN остаётся включённым.

## Сборка и выпуск

Точные версии, команды и проверка установщиков находятся в [.github/workflows/windows-awg.yml](.github/workflows/windows-awg.yml) и [.github/workflows/android-vpn.yml](.github/workflows/android-vpn.yml). Запускайте workflow_dispatch без публикации или PR в main. Ветки release/windows и release/android используются для публикации после тестов. Перед новым выпуском берите изменения из main. Для каждой платформы увеличивайте только её версию. Не перезаписывайте теги. Сохраняйте ZIP, установщик и суммы Windows. Android остаётся отдельным выпуском без Latest.

## Восстановление и проверки

До стабилизации сохранены main, windows, android, pr-4 и pr-5 под общим префиксом archive/2026-12-18/. Для возврата исходников создайте ветку от нужной точки и переносите изменения через PR. Теги до обновления — v0.7.0-awg.1 и v0.7.0-android.4. Для Windows остановите VPN и установите предыдущую сборку. Для Android сначала сохраните исходные профили отдельно. Переустановка со сменой сертификата удаляет данные.

Проверки включают обмен по локальным протоколам в Windows, обработку недоступности HY2, настройку IPv4/IPv6 DNS, установку и удаление, сборку ARM64 и VPN на эмуляторе x86_64. Остались испытания на физическом телефоне и внешних серверах. Проверьте адрес выхода IPv4/IPv6, DNS, режим Private DNS, смену Wi-Fi и мобильной сети, доступ к IP сервера, остановку и восстановление маршрутов. Не считайте эмулятор доказательством отсутствия утечек.

## Стартовый запрос

Прочитай HANDOFF.md и CHANGELOG.md из main. Проверь новые коммиты, ветки выпусков и результаты CI. Продолжай с текущего состояния без повторной разработки.

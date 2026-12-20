# История выпусков

## 0.14.0 · кандидат · 20 декабря 2026

Android отменяет подготовку устаревшего маршрута при смене сети, быстрее обновляет состояние плитки и показывает журнал диагностики. На Windows уточнены сообщения Hysteria 2. Сравнить с 0.13.0 на том же устройстве, профиле и сети. Проверить отмену во время DNS, переход Wi-Fi → мобильная сеть → Wi-Fi с Kill Switch и без него, остановку без сети и повторный запуск. Время на телефоне пока не измерено. Для отката исходников используйте 31ef0e1. Не понижайте versionCode установленного APK.

## 0.13.0 · опубликовано · 20 декабря 2026

Автоподключение при входе и трей Windows, плитка и запуск после перезагрузки Android. Автозапуск выключен по умолчанию. После сна используется текущий профиль. На устройствах остаётся проверить обновление 0.12.0, согласие и отказ UAC, ручное отключение перед сном, выход из сна при смене сети, работу плитки на заблокированном телефоне и запуск после перезагрузки с обоими протоколами.

Выпуск 43e931e опубликован и проверен сборщиком. [Windows](https://github.com/maratrubinov-creator/velaroute-windows/releases/tag/v0.13.0-awg.1) · [Android](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.13.0-android.13).

## 0.12.0 · опубликовано 20 декабря 2026

[Windows](https://github.com/maratrubinov-creator/velaroute-windows/releases/tag/v0.12.0-awg.1) · [Android](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.12.0-android.12). Исходники aa01609aef408560966773c2d9c276e722090c49. Локальный сборщик подтвердил публикацию. [Проверки разделения трафика](docs/split-tunneling.md) на устройствах ещё не подтверждены.

## 0.11.1 · 20 декабря 2026

[Windows x64](https://github.com/maratrubinov-creator/velaroute-windows/releases/tag/v0.11.1-awg.1) · [Android ARM64](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.11.1-android.11) · [PR №11](https://github.com/maratrubinov-creator/velaroute/pull/11)

- Android. Исправлены устаревшие статусы при смене сети, замеры старта, очистка ресурсов при сбоях и удержание TUN при ошибке дублирования дескриптора. Уменьшена задержка обработки смены сети с 1200 до 350 мс. Проверка обновлений избегает старого ответа кэша.
- Windows. Для Kill Switch AmneziaWG проверяется полный IPv4-маршрут в контроллере и службе.
- Диагностика. Добавлены [явные проверки доступа через VPN](docs/check-0111.md) для тестового окружения. Фоновый сборщик показывает время последнего опроса и пропускает ранее сверенные релизы.

## 0.11.0 · 20 декабря 2026

[Windows x64](https://github.com/maratrubinov-creator/velaroute-windows/releases/tag/v0.11.0-awg.1) · [Android ARM64](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.11.0-android.10) · [Проверки и ограничения](HANDOFF.md)

- Обе платформы восстанавливают соединение с текущим профилем. Для полного туннеля доступен Kill Switch на время работы службы.
- Android получил отмену подготовки DNS, раннюю проверку обмена ключами AmneziaWG, изменение логики блокировки кнопки и журнал времени переключения.
- Windows получает установщик через публичный канал. Отдельные компоненты остаются в приватном репозитории.
- Локальная парная сборка и выпуск через VelaLocal. После публикации исправлена проверка кэшированной ссылки Android в скриптах сборщика.

## 0.10.0 · опубликовано локальным сборщиком

[Windows](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.10.0-awg.1) · [Android](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.10.0-android.9) · [Проверки PR № 9](https://github.com/maratrubinov-creator/velaroute/pull/9/checks)

- Обе платформы. Переименование профилей, время сеанса, счётчики трафика и резервные DoH-серверы Hysteria 2 при автоматическом выборе DNS.
- Windows x64. Проверка прав каталога, обработка выхода из сна, подсказки для обновления из закрытого репозитория и тест переименования через окно приложения.
- Android ARM64. Пинг профилей, реакция на смену сети, восстановление состояния VPN и загрузки обновлений при возврате в приложение. На эмуляторе отдельное приложение проверяет TCP по IPv4 и IPv6 и UDP по IPv4.
- Восстановление и ограничения описаны в [HANDOFF.md](HANDOFF.md).

## 0.9.0 · 19 декабря 2026

- [Android ARM64](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.9.0-android.8). Material 3, отдельные настройки, меню профиля и панель импорта. Проверены обновление тестового клиента с 0.8.0, чтение профиля, сохранение DNS и защита окна ввода. На компактном экране потяните панель импорта вверх, чтобы увидеть всю подсказку. Сведения о восстановлении в [инструкции](mobile/README.md).

## 0.8.0 · 18 декабря 2026

- [Android ARM64](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.8.0-android.7). Постоянный сертификат и обновление из настроек с проверкой SHA-256, пакета, версии и подписи. Версия (7) устанавливается отдельно от (6). Для возврата отключите новый VPN и откройте прежний клиент.

## 0.7.2 · 18 декабря 2026

- [Android ARM64](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.7.2-android.6). Для Hysteria 2 включён gVisor. На эмуляторе проверены шесть параллельных TCP-соединений через локальный сервер по IPv4 и IPv6. Telegram и Speedtest на телефоне требуют проверки. Для возврата к 0.7.1 (5) сохраните исходники профилей, удалите приложение и установите предыдущий APK.

## 0.7.1 · 18 декабря 2026

- [Windows x64](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.7.1-awg.1). Добавлена проверка ответа DoH внутри Hysteria 2 с привязкой к процессу и сроком актуальности. Проверяется отказ недоступного сервера и настройка DNS обеих версий IP.
- [Android ARM64](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.7.1-android.5). Поддержаны on/off для RandomTrailers и DisableCookies, штатная остановка через JNI, отображение результата проверки связи и выбор оставшегося профиля после удаления. Тестовый ключ подписи меняется при сборке.

## [Windows 0.7.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.7.0-awg.1)

Оригинальное ядро Hysteria 2.14.1, AmneziaWG-Go 3.1.20261116, выбор DNS и обновления движков из совместимых выпусков. Go 1.27.5.

## v0.7.0-android.4 · 18 декабря 2026

Интерфейс Android использует цвета Material You: на Android 12 и новее палитра берётся из обоев, на старых версиях остаются прежние цвета. Скругления карточек и кнопок увеличены. Изменён только вид, проверено сборкой и тестом на эмуляторе. Версия на экране: 0.7.0 (4).

## v0.7.0-android.3 · 18 декабря 2026

Исправлено отключение VPN: остановка теперь завершает процесс туннеля, и значок VPN исчезает. Версия показана на экране как 0.7.0 (3). Проверено только сборкой и тестом на эмуляторе, на телефоне не проверено.

## Windows 0.6.2–0.6.3

Изменена маршрутизация к IP сервера. Добавлены системная, тёмная и светлая темы.

## [v0.6.1-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.6.1-awg.1) · 17 декабря 2026

Исправлена ошибка 71 при добавлении ссылок Hysteria 2 с явными параметрами alpn=h3 и security=tls.

## [v0.6.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.6.0-awg.1) · 17 декабря 2026

Окно запускается развёрнутым и адаптируется к размеру экрана. Добавлены профили Hysteria 2 по ссылке, защищённое хранение, служба TUN и общий список с AmneziaWG.

## [v0.5.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.5.0-awg.1) · 17 декабря 2026

Добавлены импорт текста .conf из буфера обмена, ссылки vpn:// с нативной конфигурацией в Base64 и переход в кабинет Premium для получения файлов. Проверен зашифрованный обмен с расширенными параметрами AmneziaWG 3.1 на тестовых узлах.

## [v0.4.2-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.4.2-awg.1) · 17 декабря 2026

Добавлена кнопка «Вставить» и обработка Ctrl+V и Shift+Insert. Имена профилей берутся из ключа или имени файла. Ручной ввод названия убран.

## [v0.4.1-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.4.1-awg.1) · 17 декабря 2026

Обновлены значки приложения и установщика. Диалог удаления показывает имя профиля. По умолчанию выбрана «Отмена». Перед удалением клиент сверяет идентификатор профиля.

## [v0.4.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.4.0-awg.1) · 17 декабря 2026

Добавлены установщик Windows x64, деинсталлятор и проверка обновлений с контролем SHA-256. Профили сохраняются при переустановке. Исправлена обработка команд во время опроса службы.

## [v0.3.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.3.0-awg.1) · 17 декабря 2026

Единая кнопка подключения и отключения. Клиент ждёт завершения службы и освобождения адаптера, повторяет попытку при ошибке создания Wintun. Добавлены прямые HTTPS-ссылки и `amneziawg://` с конфигурацией в Base64.

## [v0.2.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.2.0-awg.1) · 17 декабря 2026

Список профилей, выбор при отключённом TUN, добавление без перезаписи, удаление выбранного профиля и фоновый ICMP-пинг. Обновлено окно в стиле Fluent Design.

## [v0.1.0-awg.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-awg.1) · 17 декабря 2026

Отдельный клиент Windows x64 на Rust и Win32. Импорт одного профиля из `.conf` или `vpn://`, защищённое хранение и запуск TUN через службу Windows.

## [v0.1.0-prototype.2](docs/releases/v0.1.0-prototype.2.md) · 14 декабря 2026

- Windows перешёл с WinForms на Rust и Win32. Добавлены пароль локального прокси и завершение Xray через Job Object.
- Встроенный TUN Xray добавлен на обеих платформах в экспериментальном режиме.
- Android хранит учётные данные через Keystore. APK собран без отладки и без подписи.
- В сборки добавлены лицензии. Версии Rust и Xray закреплены.

## [v0.1.0-prototype.1](docs/releases/v0.1.0-prototype.1.md) · 14 декабря 2026

- Первый локальный SOCKS5/HTTP-прокси с VLESS RAW + REALITY для Windows и Android.
- Windows требует .NET 10 Desktop Runtime. Android APK имеет отладочную подпись.

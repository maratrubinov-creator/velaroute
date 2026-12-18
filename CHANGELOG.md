# История выпусков

## Не выпущено · Android

Интерфейс на Material 3 с Material You. Добавлена ручная проверка обновлений и установка через системный установщик. Выпуска нет: подписанного APK пока не существует. См. [docs/ANDROID.md](docs/ANDROID.md).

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

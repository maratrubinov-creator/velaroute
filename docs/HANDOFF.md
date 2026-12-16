# Состояние VelaRoute · 17 декабря 2026 года

[Старт нового чата](../START_HERE.md) · [План приёмки](ACCEPTANCE-STAGE-1.md) · [ТЗ](TZ.md)

## С чего продолжить

Сначала сверить статус двух выпусков через GitHub Releases. Отдельная задача разработки — завершение этапа 1. Приоритетный риск на Android — отключение TUN и переключение в Proxy. Вопрос подписи отложен. Текущий неподписанный APK исключает обычную установку на телефон. Проверки Windows можно вести независимо.

## Факты и границы проверок

| Версия | Исходники и сборка | Что доступно |
| --- | --- | --- |
| [Prototype 1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-prototype.1) | [c43bdfa](https://github.com/maratrubinov-creator/velaroute/commit/c43bdfa639510316c05b590733d126d67ae1e7fc) · [CI](https://github.com/maratrubinov-creator/velaroute/actions/runs/49379395854) | Только Proxy. Windows x64 с .NET 10 Desktop Runtime и локальным прокси без пароля. Android 8+ с отладочной подписью. |
| [Prototype 2](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-prototype.2) | [939dd33](https://github.com/maratrubinov-creator/velaroute/commit/939dd33ed23fe6cbc434304f050c50c960adc5db) · [CI исходной ветки](https://github.com/maratrubinov-creator/velaroute/actions/runs/49387791451) | Windows Rust/Win32, пароль прокси, Job Object и встроенный TUN. Android release APK без подписи. |
| [main на дату передачи](https://github.com/maratrubinov-creator/velaroute/tree/558ef7a9b3d43090e9a6c240eec9918c8442307b) | [558ef7a](https://github.com/maratrubinov-creator/velaroute/commit/558ef7a9b3d43090e9a6c240eec9918c8442307b) · [CI](https://github.com/maratrubinov-creator/velaroute/actions/runs/49393178314) | Все три задания core, windows, android прошли. README и описания после выпуска отредактированы. |

[PR №1](https://github.com/maratrubinov-creator/velaroute/pull/1) добавил прототип, [№2](https://github.com/maratrubinov-creator/velaroute/pull/2) — ТЗ, [№3](https://github.com/maratrubinov-creator/velaroute/pull/3) — исправления аудита. Все три слиты. Слияние не означало приёмку этапа. [Публикация Prototype 2](https://github.com/maratrubinov-creator/velaroute/actions/runs/49390740822) проверила совпадение деревьев кода и скачанные пакеты. Передачу данных через настоящий сервер эти проверки не подтверждают.

## Навигация по коду

- [Ядро Rust](../core/src/lib.rs) разбирает одну ссылку VLESS RAW/TCP + REALITY, включая Vision, и готовит конфигурацию Xray. Прокси слушает 127.0.0.1, SOCKS5 на 10808 и HTTP на 10809.
- [Windows](../windows/main.rs) запускает Xray отдельным процессом. Для TUN сейчас нужны повышенные права. Служба Windows и защищённый IPC остаются в плане. В README отмечены потеря введённой ссылки при перезапуске и недостаточно подробные ошибки.
- [Android](../android/src/main/java/app/velaroute/Main.kt) управляет локальной службой Proxy и VpnService. [Secrets.kt](../android/src/main/java/app/velaroute/Secrets.kt) хранит зашифрованные учётные данные. [Go-мост](../engines/bridge/bridge.go) запускает Xray в одном процессе с сервисом, что упрощает передачу дескриптора TUN. Изоляция при падении нативного движка ограничена.
- [CI](../.github/workflows/check.yml) запускается на PR и при push в main. [Публикация](../.github/workflows/release.yml) использует манифест docs/releases/publish.json. Его изменение в main запускает публикацию. Для оформления существующих выпусков этот механизм не использовать.

## Незакрытые задачи GitHub

На момент исходной публикации оба выпуска имели Pre-release. Текущее значение Latest и статусы карточек при передаче напрямую не подтверждены. Содержимое [файла 1](releases/v0.1.0-prototype.1.md) и [файла 2](releases/v0.1.0-prototype.2.md) может отличаться от карточек GitHub.

1. Проверить оба выпуска. Цель владельца — обычные релизы, Prototype 2 с меткой Latest. Сохранить экспериментальные предупреждения, исходные инструкции, статус проверок, вложения, контрольные суммы и историю изменений.
2. У первого прототипа есть [снимок Windows](screens/windows.png) и [снимок Android](screens/android.png). Для второго использовать только подтверждённые изображения второй версии. Старые изображения ему не подходят.
3. Проверить главную страницу, число релизов, переход по Latest и загрузку каждого ZIP, APK и SHA256SUMS в авторизованной сессии. Сверить хеши с файлом своего выпуска. Не запускать повторную сборку.
4. На дату передачи ветки release/prototype-1 и docs/prototype-screens ещё существуют. Их удаление владелец согласовал только через интерфейс GitHub после повторной сверки. Это отдельная операция. Не использовать для неё workflow с правами записи.

## Дальше по ТЗ

После приёмки первого этапа и подтверждения владельца — полный VLESS, импорт и подписки, затем Hysteria 2, AmneziaWG и доводка альфы. Не выдавать прототипы за готовую альфу. Для исходного объёма и порядка работы см. [ТЗ](TZ.md) с поправками из [аудита](AUDIT-2026-12-14.md).

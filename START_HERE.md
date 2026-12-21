# Продолжение разработки VelaRoute

## Рабочее состояние на 21 декабря 2026 года

Приватный velaroute хранит ТЗ, решения, инструкции и внутренние отчёты. Код клиентов здесь сохранён для истории. Для разработки используйте main соответствующего публичного репозитория.

| Клиент | Стабильный выпуск | Исходники |
|---|---|---|
| Windows x64 | [0.18.0-awg.1](https://github.com/maratrubinov-creator/velaroute-windows/releases/tag/v0.18.0-awg.1) | [windows/awg](https://github.com/maratrubinov-creator/velaroute-windows/tree/main/windows/awg) |
| Android ARM64 | [0.18.0-android.19](https://github.com/maratrubinov-creator/velaroute-android/releases/tag/v0.18.0-android.19) · 18019 | [mobile](https://github.com/maratrubinov-creator/velaroute-android/tree/main/mobile) |

Штатные сборки, тесты и выпуск выполняют GitHub Actions публичных проектов. Локальная автосборка выведена из эксплуатации. Не запускайте Auto.cmd и не двигайте release/approved.

План 0.19.0 — интеграция Xray и VLESS REALITY на обеих платформах. План 1.0.0 — комплексный аудит, стабилизация и выпуск.

Прочитайте [правила](AGENTS.md), [передачу проекта](HANDOFF.md) и [историю](CHANGELOG.md). Сверьте main, PR, теги, файлы и результаты Actions в обоих публичных проектах. Для задачи изучите актуальные README, сценарии сборки и код. При передаче контекста без поручения ограничьтесь отчётом. Не запрашивайте секреты.

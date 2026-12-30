# VelaRoute · начало работы

[Публичный репозиторий](https://github.com/maratrubinov-creator/velaroute) объединяет Windows и Android. Рабочая ветка — `main`.

1. Прочитайте [правила](AGENTS.md) и [состояние проекта](HANDOFF.md). Сверьте текущий коммит, [открытые PR](https://github.com/maratrubinov-creator/velaroute/pulls), [проверки](https://github.com/maratrubinov-creator/velaroute/actions) и [выпуски](https://github.com/maratrubinov-creator/velaroute/releases). Для каждой платформы сверьте тег, коммит сборки и фактически опубликованные файлы. Номер Windows указан в [Cargo.toml](windows/awg/Cargo.toml), Android — в [build.gradle](mobile/build.gradle). Latest относится к Windows.
2. Для Windows откройте [руководство](windows/awg/PLATFORM-README.md), для Android — [руководство](mobile/PLATFORM-README.md). Сверьте [различия клиентов](HANDOFF.md#различия-клиентов), [подготовку Android](mobile/stage.py) и сценарии [Windows](.github/workflows/windows-awg.yml) и [Android](.github/workflows/android-vpn.yml).
3. Сверьте [README](README.md) и [историю](CHANGELOG.md) с исходниками. В архивных разделах остались старые ссылки и инструкции локальной публикации. При восстановлении контекста не запускайте выпуск и не перемещайте ветки.

## Запрос для вставки в новый чат

> ПРОДОЛЖИТЬ VelaRoute. Открой https://github.com/maratrubinov-creator/velaroute на main. Прочитай AGENTS.md, START_HERE.md и HANDOFF.md. Сверь изменения после контрольной точки, открытые PR, проверки и оба выпуска. Кратко сообщи по-русски текущее состояние, ограничения и ближайший шаг. Если отдельного поручения нет, ограничься проверкой. Не запрашивай секреты.

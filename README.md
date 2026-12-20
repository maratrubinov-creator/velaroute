# VelaRoute для Windows

VPN-клиент для Windows 10 и 11 (x64) с поддержкой **AmneziaWG** и **Hysteria 2**. Для подключения понадобится профиль вашего сервера или провайдера VPN.

[**Скачать установщик для Windows x64**](https://github.com/maratrubinov-creator/velaroute-windows/releases/latest/download/VelaRoute-AWG-Setup-x64.exe) · [Все версии](https://github.com/maratrubinov-creator/velaroute-windows/releases) · [Версия для Android](https://github.com/maratrubinov-creator/velaroute-android)

[![Сборка и тесты](https://github.com/maratrubinov-creator/velaroute-windows/actions/workflows/windows-awg.yml/badge.svg?branch=main)](https://github.com/maratrubinov-creator/velaroute-windows/actions/workflows/windows-awg.yml)

## Первое подключение

1. Запустите установщик и подтвердите запрос прав администратора. Установщик не подписан Authenticode, поэтому Windows может показать предупреждение о неизвестном издателе.
2. В разделе **Добавить профиль** выберите **Файл** или вставьте ключ, ссылку либо текст конфигурации и нажмите **Добавить**.
3. Выберите профиль в таблице и нажмите **Подключить**. Дождитесь подтверждения связи.

Поддерживаются ссылки `vpn://`, `amneziawg://`, `hy2://` и `hysteria2://`. Сохранённые профили можно переименовывать и удалять. Кнопка **Пинг всех** помогает сравнить задержку до серверов.

## Настройки

| Возможность | Как работает |
| --- | --- |
| DNS | Автоматический выбор, Cloudflare, Quad9 или Google Public DNS. |
| Сетевые движки | Для AmneziaWG и Hysteria 2 можно установить совместимое обновление или вернуть встроенную версию. |
| Исключения | Выберите EXE и укажите в самой программе HTTP-прокси `127.0.0.1:18081` для HTTPS. Поддерживается только HTTP CONNECT к IPv4 на порту 443. После отключения VPN выключите прокси в программе. |
| Тема | Системная, светлая или тёмная. |

**Kill Switch** блокирует выход в обход полного туннеля при сбое, пока работает служба VPN. Программы с разрешённым прямым выходом через локальный прокси сохраняют доступ. При остановке службы защита снимается.

## Обновление

Нажмите **Обновления** в главном окне или запустите новый установщик поверх текущей версии. Удалять приложение перед обновлением не требуется.

## Сборка и тестирование

Интерфейс написан на Rust, сетевые компоненты — на Go. В [windows/awg](https://github.com/maratrubinov-creator/velaroute-windows/tree/main/windows/awg) находятся исходники, тесты и сценарий Inno Setup.

Точные версии инструментов и команды приведены в [сценарии GitHub Actions](https://github.com/maratrubinov-creator/velaroute-windows/blob/main/.github/workflows/windows-awg.yml). Проверки охватывают работу туннеля, импорт профилей, интерфейс и установку поверх предыдущей версии.

При сообщении об ошибке укажите версию приложения, версию ОС, протокол и шаги воспроизведения. Не публикуйте ключи, ссылки подключения и полные конфигурации.

[Лицензия GNU GPL v3](https://github.com/maratrubinov-creator/velaroute-windows/blob/main/LICENSE)

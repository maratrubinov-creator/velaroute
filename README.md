# VelaRoute

Нативный клиент для Windows и Android с общим ядром на Rust. **Первый прототип работает в режиме локального прокси.** Трафик остальных приложений идёт напрямую.

## Скачать прототип

**[Windows x64 · ZIP](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/VelaRoute-Windows-x64.zip)**　·　**[Android · APK](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/VelaRoute-Android-debug.apk)**　·　[SHA256SUMS](https://github.com/maratrubinov-creator/velaroute/releases/download/v0.1.0-prototype.1/SHA256SUMS)

[Описание v0.1.0-prototype.1](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-prototype.1) · [Исходный код сборки](https://github.com/maratrubinov-creator/velaroute/tree/c43bdfa639510316c05b590733d126d67ae1e7fc) · [Изменения в PR №1](https://github.com/maratrubinov-creator/velaroute/pull/1) · [Проверки CI](https://github.com/maratrubinov-creator/velaroute/actions/runs/49379395854)

## Интерфейс

<table>
<tr><th>Windows x64</th><th>Android · эмулятор</th></tr>
<tr>
<td valign="top"><img src="docs/screens/windows.png" width="520" alt="Окно VelaRoute с полем ссылки и портами SOCKS5 и HTTP"></td>
<td valign="top"><img src="docs/screens/android.png" width="184" alt="Стартовый экран VelaRoute на Android с кнопками запуска и отключения прокси"></td>
</tr>
</table>

## Быстрый старт

| Платформа | Файл | Как запустить |
| --- | --- | --- |
| Windows x64 | VelaRoute-Windows-x64.zip | Установите [.NET 10 Desktop Runtime x64](https://dotnet.microsoft.com/download/dotnet/10.0), распакуйте весь архив в отдельную папку и откройте VelaRoute.exe. |
| Android 8+ · ARM64 / ARMv7 | VelaRoute-Android-debug.apk | Установите тестовый APK. Сборка подписана отладочным ключом. |

1. Вставьте одну ссылку `vless://` для RAW/TCP + REALITY. Поддерживается Vision. Ссылки XHTTP и подписки пока не принимаются.
2. Запустите прокси. В нужном приложении вручную задайте адрес `127.0.0.1` и порт `10808` для SOCKS5 либо `10809` для HTTP.
3. На Android введите показанные на экране логин и временный пароль. На Windows локальный прокси доступен без пароля другим процессам на компьютере.
4. Проверьте соединение из настроенного приложения. Запуск локального порта сам по себе не подтверждает связь с сервером.
5. Перед отключением верните прежние настройки приложения. На Android прокси можно остановить из уведомления.

## Что проверено

В сборке используется Xray-core v26.11.9. CI проверяет преобразование ссылки в конфигурацию Rust, собирает обе платформы, запускает Xray на Windows, проверяет ответ SOCKS5 и открытие HTTP-порта. Сквозное подключение к REALITY и испытания на физическом Android-устройстве ещё предстоят.

**Ограничения** — пока нет TUN, Kill Switch, автоматической настройки системного прокси, подписок, Hysteria 2 и AmneziaWG. Установщика Windows и отдельной подписи выпуска пока нет. Для сверки файлов скачайте SHA256SUMS из релиза и сравните значения с выводом PowerShell.

```powershell
Get-FileHash -Algorithm SHA256 .\VelaRoute-Windows-x64.zip
Get-FileHash -Algorithm SHA256 .\VelaRoute-Android-debug.apk
```

## English

VelaRoute is a native Windows and Android client with a shared Rust core. [Download the proxy prototype](https://github.com/maratrubinov-creator/velaroute/releases/tag/v0.1.0-prototype.1). On Windows x64 install .NET 10 Desktop Runtime, extract the full archive and run VelaRoute.exe. Android 8+ ARM devices use the debug-signed APK.

Paste one VLESS RAW/TCP + REALITY URI and start the proxy. Configure your app to use SOCKS5 at `127.0.0.1:10808` or HTTP at `127.0.0.1:10809`. Android shows temporary credentials. Windows accepts local connections without authentication. Other apps connect directly. No TUN or kill switch yet. Remote connectivity and physical Android testing are pending.

License · GPL-3.0

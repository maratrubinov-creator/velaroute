@echo off
setlocal
cd /d "%~dp0"
set "mode=%~1"
if defined mode goto execute
echo 1. Install and start automatic release
echo 2. Status
echo 3. Check access
echo 4. Retry failed release
echo 5. Remove autostart
echo 6. Exit
choice /c 123456 /n
if errorlevel 6 exit /b
if errorlevel 5 (set "mode=Remove") else if errorlevel 4 (set "mode=Retry") else if errorlevel 3 (set "mode=Check") else if errorlevel 2 (set "mode=Status") else (set "mode=Install")
:execute
"tools\pwsh\pwsh.exe" -NoLogo -NoProfile -File ".\Auto.ps1" "%mode%"
set "result=%errorlevel%"
if "%~1"=="" pause
exit /b %result%

@echo off
setlocal DisableDelayedExpansion
set "base=%~dp0"
if not exist "%base%Auto.ps1" goto locate
if exist "%base%tools\pwsh\pwsh.exe" goto ready
:locate
rem Resolve the original Russian project name independently of the CMD code page.
set "base=%USERPROFILE%\Documents\ChatGPT"
set "project="
for /f "delims=" %%D in ('powershell.exe -NoProfile -Command "$n=-join [char[]](1056,1072,1079,1088,1072,1073,1086,1090,1082,1072,50); if(Test-Path -LiteralPath (Join-Path $env:base $n)){Write-Output $n}"') do set "project=%%D"
if not defined project goto missing
set "base=%base%\%project%\VelaLocal\"
if not exist "%base%Auto.ps1" goto missing
if not exist "%base%tools\pwsh\pwsh.exe" goto missing
:ready
cd /d "%base%" || goto missing
set "mode=%~1"
if defined mode goto execute
echo 1. Install or update automatic release schedule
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
:missing
echo Cannot locate VelaLocal. Open Auto.cmd inside the installed VelaLocal folder.
echo Required files: Auto.ps1 and tools\pwsh\pwsh.exe
if "%~1"=="" pause
exit /b 2

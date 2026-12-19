@echo off
setlocal
cd /d "%~dp0"
if not exist "tools\pwsh\pwsh.exe" (
  echo Run Bootstrap.ps1 with PowerShell 7.4 or newer first.
  exit /b 1
)
if not "%~1"=="" goto run
echo 1. Check tools
echo 2. Install Windows build tools and WSL
echo 3. Set up Ubuntu build tools
echo 4. Build Windows
echo 5. Build Android
echo 6. Build both
echo 7. Verify release 0.10.0
echo 8. Verify most recent paired local build
echo 9. Exit
echo R. Build, test and publish NEW versions from main
choice /c 123456789R /n
if errorlevel 11 exit /b 1
if errorlevel 10 (
 set "task=Release"
 goto execute
)
if errorlevel 9 exit /b 0
if errorlevel 8 (set "task=VerifyLast") else if errorlevel 7 (set "task=Verify") else if errorlevel 6 (set "task=All") else if errorlevel 5 (set "task=Android") else if errorlevel 4 (set "task=Windows") else if errorlevel 3 (set "task=LinuxSetup") else if errorlevel 2 (set "task=Install") else (set "task=Check")
:execute
"tools\pwsh\pwsh.exe" -NoLogo -NoProfile -ExecutionPolicy RemoteSigned -File ".\Vela.ps1" %task%
set "result=%errorlevel%"
pause
exit /b %result%
:run
"tools\pwsh\pwsh.exe" -NoLogo -NoProfile -ExecutionPolicy RemoteSigned -File ".\Vela.ps1" %*
exit /b %errorlevel%

$ErrorActionPreference = 'Stop'
$flags = '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP-'
$app = Join-Path $env:ProgramFiles 'VelaRoute'
$data = Join-Path $env:ProgramFiles 'VelaRouteAWG'
$exe = Join-Path $app 'VelaEngine.exe'
$reg = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\VelaRoute.AWG.x64_is1'
function Invoke-SetupTest($path) {
  $p = Start-Process -FilePath $path -WindowStyle Hidden -ArgumentList $flags -Wait -PassThru
  if ($p.ExitCode -ne 0) {throw "Setup failed $($p.ExitCode)"}
}
function Test-InstallState($version) {
  if ($version -eq '0.20.0') {
    $installed = Join-Path $app 'VelaXray.exe'
    if ((Get-FileHash $installed).Hash -ne (Get-FileHash '.\dist\VelaXray.exe').Hash) {throw 'Xray payload mismatch'}
    if (!(Test-Path "$app\XRAY-LICENSE.txt")) {throw 'Missing Xray license'}
  }
  if ((Get-ItemProperty $reg).DisplayVersion -ne $version) {throw 'Unexpected registration'}
  if (!(Test-Path "$app\VelaRoute.exe") -or !(Test-Path $exe)) {throw 'Missing client'}
  if (!(Test-Path "$env:ProgramData\Microsoft\Windows\Start Menu\Programs\VelaRoute AWG.lnk")) {throw 'Missing shortcut'}
}
if ((Test-Path $app) -or (Test-Path $reg)) {throw 'Runner is not clean'}
$setup = (Resolve-Path .\setup\VelaRoute-AWG-Setup-x64.exe).Path
Invoke-SetupTest (Resolve-Path .\fixture\VelaRoute-AWG-Setup-x64.exe).Path
Test-InstallState '0.3.0'
$before = @(& $exe list)
if ($before.Count -ne 3) {throw 'Missing synthetic profiles'}
Invoke-SetupTest (Resolve-Path .\fixture\previous.exe).Path
Test-InstallState '0.19.5'
if (Compare-Object $before @(& $exe list)) {throw 'Previous release lost profiles'}
Invoke-SetupTest $setup
Test-InstallState '0.20.0'
if (Compare-Object $before @(& $exe list)) {throw 'Upgrade lost profiles'}
Write-Host 'Upgrade 0.19.5 to 0.20.0 preserved all profiles'
& $exe start
if ($LASTEXITCODE -ne 2) {throw 'Installed engine failed'}
Invoke-SetupTest "$app\unins000.exe"
if ((Test-Path $reg) -or (Test-Path $exe) -or (Test-Path "$data\VelaService.exe") -or (Get-Service 'AmneziaWGTunnel$VelaRouteAWG' -ErrorAction SilentlyContinue)) {throw 'Uninstall incomplete'}
Invoke-SetupTest $setup
Test-InstallState '0.20.0'
if (Compare-Object $before @(& $exe list)) {throw 'Reinstall lost profiles'}
Invoke-SetupTest "$app\unins000.exe"
Write-Host 'Install, upgrade, active service removal and reinstall OK'

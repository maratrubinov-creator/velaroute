#requires -Version 7.4
param([switch]$Install)
$ErrorActionPreference='Stop'
$vs="$PSScriptRoot\cache\vs_BuildTools.exe"
$inno="$PSScriptRoot\cache\inno.exe"
$vswhere="${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe"
$ready=(Test-Path $vswhere) -and (& $vswhere -products '*' -requires Microsoft.VisualStudio.Component.VC.Tools.x86.x64 -property installationPath)
if((Get-FileHash $vs).Hash -ne '83FD908A87523ED6430A7AB69473FF075EE55F04B69D7C6EE0CEE1B9A30AA2F0' -or (Get-AuthenticodeSignature $vs).Status -ne 'Valid'){throw 'VS signature'}
if((Get-FileHash $inno).Hash -ne '8A5A6711C3766A6E5FB74F280BA0E3551E719CE94538D901FDBD1F8F9920B3F0'){throw 'Inno digest'}
$rc=Test-Path "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\rc.exe"
$wsl=Test-Path 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Lxss\*'
$compiler=Test-Path "$PSScriptRoot\tools\inno\ISCC.exe"
"MSVC=$([bool]$ready) SDK=$rc Inno=$compiler WSL=$wsl"
if(!$Install){return}
if(!$compiler){
 $p=Start-Process $inno -ArgumentList ('/CURRENTUSER /NORESTART /DIR="'+$PSScriptRoot+'\tools\inno"') -PassThru -Wait
 if($p.ExitCode -or !(Test-Path "$PSScriptRoot\tools\inno\ISCC.exe")){throw 'Inno Setup not installed'}
}
if(!$ready -or !$rc){
 $p=Start-Process $vs -Verb RunAs -ArgumentList '--wait --passive --norestart --add Microsoft.VisualStudio.Workload.VCTools --includeRecommended' -Wait -PassThru
 if($p.ExitCode -notin 0,3010){throw "VS installer $($p.ExitCode)"}
}
if(!$wsl){
 $p=Start-Process "$env:WINDIR\System32\wsl.exe" -Verb RunAs -ArgumentList '--install -d Ubuntu-24.04 --no-launch' -Wait -PassThru
 "WSL exit $($p.ExitCode)"
}
Write-Host 'Перезагрузите компьютер при необходимости. Откройте Ubuntu-24.04 и создайте пользователя Linux.'

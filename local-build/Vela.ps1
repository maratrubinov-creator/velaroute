#requires -Version 7.4
param([ValidateSet('Check','Install','LinuxSetup','Windows','Android','All','Publish','Verify')][string]$Task='Check',[string]$Commit,[string]$Root)
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
$repo='maratrubinov-creator/velaroute'
$tools="$PSScriptRoot\tools"
$env:RUSTUP_HOME="$tools\rustup"
$env:CARGO_HOME="$tools\cargo"
$env:PATH="$tools\pwsh;$tools\git\cmd;$tools\golang\go\bin;$tools\python;$tools\cargo\bin;$env:PATH"
$env:GOTOOLCHAIN='local'
$env:GIT_TERMINAL_PROMPT='0'
$env:PYTHONUTF8='1'
Set-Location $PSScriptRoot
switch($Task){
 'Install'{./Setup.ps1 -Install;return}
 'LinuxSetup'{wsl.exe -d Ubuntu-24.04 -- bash ./Android.sh setup;return}
 'Check'{
  git --version;python --version;go version;rustc -V;cargo -V
  & "$tools\java\jdk-17.0.21.1+2\bin\java.exe" -version
  ./Setup.ps1
  return
 }
 {$_ -in 'Verify','Publish'}{
  $params=@{}
  if($Root){$params.Root=$Root;if(!$Commit){$Commit=(Get-Content "$Root\commit.txt" -Raw).Trim()}}
  if($Commit){$params.Commit=$Commit}
  ./Publish.ps1 @params -Publish:($Task -eq 'Publish')
  return
 }
}
if(!$Commit){$Commit=gh api "repos/$repo/commits/main" --jq .sha}
if($Commit -notmatch '^[a-f0-9]{40}$'){throw 'Invalid commit'}
$work="$PSScriptRoot\work\$([guid]::NewGuid().ToString('N').Substring(0,10))"
$Out="$work\out"
New-Item $Out -ItemType Directory -Force | Out-Null
Write-Host "Output: $Out"
$Commit | Set-Content "$Out\commit.txt" -Encoding ascii
gh api "repos/$repo/zipball/$Commit" > "$work\source.zip"
[IO.Compression.ZipFile]::ExtractToDirectory("$work\source.zip","$work\src")
$src=@(Get-ChildItem "$work\src" -Directory)
if($src.Count -ne 1){throw 'Source archive layout'}
Set-Location $src[0].FullName
if($Task -in 'Windows','All'){& "$PSScriptRoot\Windows.ps1" -Out $Out}
if($Task -in 'Android','All'){
 wsl.exe -d Ubuntu-24.04 -- bash ../../../../Android.sh build ../../out
 & "$PSScriptRoot\Sign.ps1" -Apk "$Out\aligned.apk" -Out "$Out\Android"
 Copy-Item mobile/README.md "$Out\Android.md"
}
if($Task -eq 'All'){& "$PSScriptRoot\Publish.ps1" -Root $Out -Commit $Commit}
Write-Host "Output: $Out"

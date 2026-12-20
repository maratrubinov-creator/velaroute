#requires -Version 7.4
param([ValidateSet('Check','Install','LinuxSetup','Windows','Android','All','Publish','Verify','VerifyLast','Release')][string]$Task='Check',[string]$Commit,[string]$Root)
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
$repo='maratrubinov-creator/velaroute'
$release=$Task -eq 'Release'
if($release -and $Root){throw 'Release builds current main only'}
if($release -and $Commit -and ($Commit -cnotmatch '^[a-f0-9]{40}$' -or (gh api "repos/$repo/commits/main" --jq .sha) -cne $Commit)){throw 'Approval no longer matches main'}
if($release){$Task='All'}
if($Root){$Root=(Resolve-Path -LiteralPath $Root).Path}
$tools="$PSScriptRoot\tools"
$env:RUSTUP_HOME="$tools\rustup"
$env:CARGO_HOME="$tools\cargo"
$env:PATH="$tools\pwsh;$tools\git\cmd;$tools\golang\go\bin;$tools\python;$tools\cargo\bin;$env:PATH"
$env:GOTOOLCHAIN='local'
$env:GIT_TERMINAL_PROMPT='0'
$env:PYTHONUTF8='1'
Set-Location $PSScriptRoot
if($Task -eq 'VerifyLast'){
 $Root=Get-ChildItem work/*/out -Directory | Where-Object {
  (Test-Path "$($_.FullName)/Windows/SHA256SUMS") -and (Test-Path "$($_.FullName)/Android/update.json")
 } | Sort-Object LastWriteTime -Descending | Select-Object -First 1 -ExpandProperty FullName
 if(!$Root){throw 'No paired local build found'}
 Write-Host "Checking $Root"
 $Task='Verify'
}
if($Task -eq 'Publish' -and !$Root){throw 'Specify -Root for a previously tested build or use Release'}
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
if($release){
 if((gh api user --jq .login) -ne 'maratrubinov-creator'){throw 'Check GitHub CLI account'}
 $win=(Select-String '^version = "([^"]+)"$' windows/awg/Cargo.toml).Matches[0].Groups[1].Value
 $android=(Select-String "^\s*versionName '([^']+)'" mobile/build.gradle).Matches[0].Groups[1].Value
 $code=[int](Select-String '^\s*versionCode (\d+)' mobile/build.gradle).Matches[0].Groups[1].Value
 $last=gh api "repos/$repo/releases/latest" --jq .tag_name
 $public=gh api "repos/$repo-android/releases/latest" --jq .tag_name
 if($public -notmatch '^v\d+\.\d+\.\d+-android\.\d+$'){throw 'Invalid Android Latest tag'}
 $old=Invoke-RestMethod "https://github.com/$repo-android/releases/download/$public/update.json" -TimeoutSec 30
 if("v$($old.version)" -ne $public -or !$old.code){throw 'Android Latest and update.json disagree'}
 if("v$win" -eq $last -and "v$android" -eq $public -and $code -eq $old.code){
  Write-Host 'Both versions already published. No changes.';return
 }
 foreach($pair in @(@($win,$last),@($android,$public))){
  if([version]($pair[0] -split '-')[0] -le [version]($pair[1].TrimStart('v') -split '-')[0]){throw 'Both platform versions must increase for a paired release'}
 }
 if($code -le [int]$old.code){throw 'Android versionCode must increase'}
 Write-Host "Testing $Commit for Windows $win and Android $android"
}
function Invoke-PairedBuild([string]$WorkDir,[scriptblock]$WindowsBuild,[scriptblock]$AndroidBuild){
 # Keep the WSL tar input stable while Cargo creates windows/awg/target.
 # Match the source tree depth used by Android.sh and its output directory.
 $snapshot=Join-Path $WorkDir 'android/src'
 $null=New-Item -ItemType Directory -Path "$snapshot/windows"
 Copy-Item -LiteralPath 'mobile' -Destination $snapshot -Recurse
 Copy-Item -LiteralPath 'windows/awg' -Destination "$snapshot/windows" -Recurse
 $job=Start-Job -WorkingDirectory $snapshot -ScriptBlock $AndroidBuild
 try{
  & $WindowsBuild
  Receive-Job -Job $job -Wait -ErrorAction Stop
  if($job.State -ne 'Completed'){throw "Android build ended in state $($job.State)"}
 }finally{
  if($job.State -notin 'Completed','Failed','Stopped'){Stop-Job -Job $job}
  Remove-Job -Job $job
 }
}
$buildWindows={& "$PSScriptRoot\Windows.ps1" -Out $Out}
$buildAndroid={
 $ErrorActionPreference='Stop'
 $PSNativeCommandUseErrorActionPreference=$false
 wsl.exe -d Ubuntu-24.04 -- bash ../../../../Android.sh build ../../out 2>&1 | ForEach-Object { "$_" }
 if($LASTEXITCODE -ne 0){throw "Android build failed (exit $LASTEXITCODE)"}
}
if($Task -eq 'All' -and $env:VELA_SERIAL_BUILD -ne '1'){
 Invoke-PairedBuild $work $buildWindows $buildAndroid
}else{
 if($Task -in 'Windows','All'){& $buildWindows}
 if($Task -in 'Android','All'){& $buildAndroid}
}
if($Task -in 'Android','All'){
 & "$PSScriptRoot\Sign.ps1" -Apk "$Out\aligned.apk" -Out "$Out\Android"
 Copy-Item mobile/README.md "$Out\Android.md"
}
if($Task -eq 'All'){
 & "$PSScriptRoot\Publish.ps1" -Root $Out -Commit $Commit
 if($release){
  Write-Host "Retry interrupted publication with Vela.cmd Publish -Root `"$Out`""
  & "$PSScriptRoot\Publish.ps1" -Root $Out -Commit $Commit -Publish
 }
}
Write-Host "Output: $Out"

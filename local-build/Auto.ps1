#requires -Version 7.4
param([ValidateSet('Install','Run','Remove','Status','Retry','Check')][string]$Mode='Status')
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
$repo='maratrubinov-creator/velaroute'
$owner='maratrubinov-creator'
$name='VelaRoute Local Release'
$workRoot="$PSScriptRoot\work"
$dir="$workRoot\auto"
$pwsh="$PSScriptRoot\tools\pwsh\pwsh.exe"
$env:GH_PROMPT_DISABLED='1'
function Write-AutoLog($message){
 $file="$dir\release.log"
 if((Test-Path $file) -and (Get-Item $file).Length -gt 1MB){Move-Item -LiteralPath $file -Destination "$file.old" -Force}
 "$(Get-Date -Format s) $message" | Add-Content -LiteralPath $file
}
function Test-AutoAccess {
 if((gh api user --jq .login) -cne $owner){throw 'Check gh auth login'}
 if((gh api "repos/$repo" --jq .private) -ne 'true'){throw 'Private repository required'}
 if(!(Test-Path "$PSScriptRoot\..\VelaRoute-Android-signing.dpapi")){throw 'Missing signing file'}
 wsl.exe -d Ubuntu-24.04 -- true
}
function Get-Approved {
 $sha=gh api "repos/$repo/git/ref/heads/release/approved" --jq .object.sha
 if($sha -cnotmatch '^[0-9a-f]{40}$'){throw 'Invalid release ref'}
 if((gh api "repos/$repo/commits/main" --jq .sha) -ceq $sha){return $sha}
}
function Test-Writers {
 $writers=@(gh api "repos/$repo/collaborators" --paginate --jq '.[] | select(.permissions.push == true) | .login')
 if($writers.Count -ne 1 -or $writers[0] -cne $owner){throw 'Unexpected repository writers'}
}
function Invoke-Pair($sha,$resume){
 $env:VELA_APPROVED_SHA=$sha
 if($resume){
  & $pwsh -NonInteractive -NoProfile -File "$PSScriptRoot\Vela.ps1" Publish -Root $resume -Commit $sha
 }else{
  & $pwsh -NonInteractive -NoProfile -File "$PSScriptRoot\Vela.ps1" Release -Commit $sha
 }
 if($LASTEXITCODE -ne 0){throw 'Release failed'}
}
function Invoke-AutoCheck([switch]$Retry){
 $sha=Get-Approved
 if(!$sha){if($Retry){throw 'Approved branch does not match main'};return}
 $marker="$dir\$sha.state"
 $resume=$null
 if(Test-Path $marker){
  $status=Get-Content $marker -Raw
  if($status.Trim() -in 'done','verified-public' -or !$Retry){
   if($Retry){Write-Host "Release already verified: $sha"}
   return
  }
  $pairs=@(Get-ChildItem "$workRoot\*\out\commit.txt" -File | Where-Object {
   (Get-Content $_.FullName -Raw).Trim() -ceq $sha -and
   (Test-Path "$($_.DirectoryName)\Android\update.json") -and (Test-Path "$($_.DirectoryName)\Windows\SHA256SUMS")
  })
  if($pairs.Count -gt 1){throw 'Multiple matching builds. Verify manually.'}
  if($pairs.Count){$resume=$pairs[0].DirectoryName}
 }
 Test-AutoAccess
 Test-Writers
 if((Get-Approved) -cne $sha){return}
 'running' | Set-Content $marker
 Write-AutoLog "Starting $sha"
 try{
  if($Retry){
   Write-Host "Foreground retry $sha. Keep this window open."
   Invoke-Pair $sha $resume *>&1 | Tee-Object -FilePath "$dir\$sha.log" -Append
  }else{
   Invoke-Pair $sha $resume *> "$dir\$sha.log"
  }
  'done' | Set-Content $marker
  Write-AutoLog "Completed $sha"
 }catch{
  'failed' | Set-Content $marker
  Write-AutoLog "Failed $sha. See $sha.log and use Retry."
  throw
 }
}
if($MyInvocation.InvocationName -eq '.'){return}
Set-Location $PSScriptRoot
New-Item $dir -ItemType Directory -Force | Out-Null
switch($Mode){
 'Check'{Test-AutoAccess; Test-Writers; Get-Approved; return}
 'Status'{
  $task=Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue
  if($task){
   $info=Get-ScheduledTaskInfo -TaskName $name
   Write-Host ("Worker {0}, last start {1}, result 0x{2:X8}" -f $task.State,$info.LastRunTime,$info.LastTaskResult)
  }
  $last=Get-ChildItem -LiteralPath $dir -Filter '*.state' | Sort-Object LastWriteTime -Descending | Select-Object -First 1
  if($last){
   $phase=(Get-Content $last.FullName -Raw).Trim()
   if($phase -eq 'running'){
    try{
     $probe=[IO.File]::Open("$dir\run.lock",'Open','Read','None')
     $probe.Dispose()
     $phase='interrupted - use Retry'
    }catch [IO.IOException]{}
   }
   Write-Host "Build $($last.BaseName) $phase"
   if($phase -notin 'done','verified-public' -and (Test-Path "$dir\$($last.BaseName).log")){Get-Content "$dir\$($last.BaseName).log" -Tail 6}
  }
  if(Test-Path "$dir\release.log"){Get-Content "$dir\release.log" -Tail 12}
  if(Test-Path "$dir/last-check.txt"){Write-Host "Last worker poll: $(Get-Content "$dir/last-check.txt")"}
  if(!$task){Write-Host 'Scheduler unavailable or task not installed.'}
  Write-Host "Logs: $dir"
  return
 }
 'Remove'{
  $task=Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue
  if($task){
   if($task.Actions.Execute -ne $pwsh){throw 'Unexpected task path'}
   Unregister-ScheduledTask -TaskName $name -Confirm:$false
  }
  New-Item "$dir\stop" -ItemType File -Force | Out-Null
  Write-Host 'Autostart removed. Active build will finish.'
  return
 }
 'Install'{
  Test-AutoAccess
  Test-Writers
  $approved=Get-Approved
  Write-Host "Approved main: $approved"
  $user=[Security.Principal.WindowsIdentity]::GetCurrent().Name
  $action=New-ScheduledTaskAction -Execute $pwsh -WorkingDirectory $PSScriptRoot -Argument ('-NoProfile -NonInteractive -WindowStyle Hidden -File "' + $PSCommandPath + '" Run')
  $principal=New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited
  $trigger=New-ScheduledTaskTrigger -AtLogOn -User $user
  $settings=New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
  if(Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue){throw 'Already installed. Use Status.'}
  if(Test-Path "$dir\stop"){Remove-Item -LiteralPath "$dir\stop"}
  Register-ScheduledTask -TaskName $name -Action $action -Principal $principal -Trigger $trigger -Settings $settings | Out-Null
  Start-ScheduledTask -TaskName $name
  Write-Host "Installed. Logs: $dir"
  return
 }
}
do{
 $lock=$null
 try{
  $lock=[IO.File]::Open("$dir\run.lock",'OpenOrCreate','ReadWrite','None')
  if($Mode -eq 'Run' -and (Test-Path "$dir\stop")){break}
  if($Mode -eq 'Run'){(Get-Date -Format o) | Set-Content "$dir/last-check.txt"}
  Invoke-AutoCheck -Retry:($Mode -eq 'Retry')
 }catch{
  if($Mode -eq 'Retry'){throw}
  Write-AutoLog "Check failed at line $($_.InvocationInfo.ScriptLineNumber). Run Auto.cmd Check."
 }finally{if($lock){$lock.Dispose()}}
 if($Mode -eq 'Retry'){break}
 for($i=0;$i -lt 60;$i++){
  if(Test-Path "$dir\stop"){return}
  Start-Sleep -Seconds 5
 }
}while($true)
if($Mode -eq 'Retry' -and !(Test-Path "$dir\stop")){
 $task=Get-ScheduledTask -TaskName $name -ErrorAction SilentlyContinue
 if($task -and $task.State -eq 'Ready' -and $task.Actions.Execute -eq $pwsh){
  Start-ScheduledTask -TaskName $name
  Write-Host 'Background worker restart requested.'
 }
}

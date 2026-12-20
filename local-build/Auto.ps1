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
function Invoke-ReleasePoll([switch]$Retry){
 if(!$Retry -and (Test-Path -LiteralPath "$dir\stop")){return}
 $lock=$null
 try{
  try{
   $lock=[IO.File]::Open("$dir\run.lock",'OpenOrCreate','ReadWrite','None')
  }catch [IO.IOException]{
   if(!$Retry -and ($_.Exception.HResult -band 65535) -in 32,33){return}
   throw
  }
  if(!$Retry){
   if(Test-Path -LiteralPath "$dir\stop"){return}
   Get-Date -Format o | Set-Content -LiteralPath "$dir\last-check.txt"
  }
  Invoke-AutoCheck -Retry:$Retry
  if(!$Retry){Get-Date -Format o | Set-Content -LiteralPath "$dir\last-success.txt"}
 }catch{
  if(!$Retry){
   Write-AutoLog "Poll failed at line $($_.InvocationInfo.ScriptLineNumber) ($($_.Exception.GetType().Name)). Run Auto.cmd Check."
  }
  throw
 }finally{if($lock){$lock.Dispose()}}
}
function Assert-ReleaseTask($task,$scriptFile){
 if(@($task.Actions).Count -ne 1 -or $task.Actions[0].Execute -ne $pwsh -or
    $task.Actions[0].Arguments -ne ('-NoProfile -NonInteractive -WindowStyle Hidden -File "' + $scriptFile + '" Run')){
  throw 'Unexpected task action. No changes made.'
 }
}
function Install-ReleaseSchedule($scriptFile,$user){
 $existing=Get-ScheduledTask -TaskPath '\' -ErrorAction Stop | Where-Object TaskName -eq $name
 if($existing){
  Assert-ReleaseTask $existing $scriptFile
  if($existing.State -eq 'Running'){throw 'Worker running. Wait for the active check to finish before reinstalling.'}
 }
 $action=New-ScheduledTaskAction -Execute $pwsh -WorkingDirectory $PSScriptRoot -Argument ('-NoProfile -NonInteractive -WindowStyle Hidden -File "' + $scriptFile + '" Run')
 $principal=New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited
 $triggers=@(
  New-ScheduledTaskTrigger -AtLogOn -User $user
  New-ScheduledTaskTrigger -Once -At (Get-Date).AddMinutes(5) -RepetitionInterval ([TimeSpan]::FromMinutes(5))
 )
 $settings=New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable
 $params=@{TaskName=$name;TaskPath='\';Action=$action;Principal=$principal;Trigger=$triggers;Settings=$settings}
 if($existing){$params.Force=$true}
 Register-ScheduledTask @params | Out-Null
 $saved=Get-ScheduledTask -TaskName $name -TaskPath '\' -ErrorAction Stop
 Assert-ReleaseTask $saved $scriptFile
 if(!($saved.Triggers | Where-Object {$_.Repetition.Interval -eq 'PT5M' -and !$_.Repetition.Duration})){
  throw 'Missing five-minute trigger. Check Task Scheduler.'
 }
 if(Test-Path "$dir\stop"){Remove-Item -LiteralPath "$dir\stop"}
 Start-ScheduledTask -TaskName $name -TaskPath '\'
 Write-Host "Installed. Poll at logon and every 5 minutes. Logs: $dir"
}
if($MyInvocation.InvocationName -eq '.'){return}
Set-Location $PSScriptRoot
New-Item $dir -ItemType Directory -Force | Out-Null
switch($Mode){
 'Check'{Test-AutoAccess; Test-Writers; Get-Approved; return}
 'Status'{
  $task=Get-ScheduledTask -TaskName $name -TaskPath '\' -ErrorAction SilentlyContinue
  if($task){
   $info=Get-ScheduledTaskInfo -TaskName $name -TaskPath '\'
   Write-Host "Next scheduled check: $($info.NextRunTime)"
   if(!($task.Triggers | Where-Object {$_.Repetition.Interval -eq 'PT5M'})){Write-Warning 'Run Auto.cmd Install to upgrade the schedule.'}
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
  if(Test-Path "$dir/last-success.txt"){Write-Host "Last successful poll: $(Get-Content "$dir/last-success.txt")"}
  if(!$task){Write-Host 'Scheduler unavailable or task not installed.'}
  Write-Host "Logs: $dir"
  return
 }
 'Remove'{
  $task=Get-ScheduledTask -TaskName $name -TaskPath '\' -ErrorAction SilentlyContinue
  if($task){
   Assert-ReleaseTask $task $PSCommandPath
   Unregister-ScheduledTask -TaskName $name -TaskPath '\' -Confirm:$false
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
  Install-ReleaseSchedule $PSCommandPath $user
  return
 }
}
Invoke-ReleasePoll -Retry:($Mode -eq 'Retry')

#requires -Version 7.4
. "$PSScriptRoot/Auto.ps1"
$dir=Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString('N'))
New-Item $dir -ItemType Directory | Out-Null
$workRoot=$dir
$state=@{main='a'*40;approved='b'*40;writers=@($owner);calls=0;fail=$false}
function gh {
 switch -Wildcard ($args[1]){
  '*/git/ref/*'{return $state.approved}
  '*/commits/main'{return $state.main}
  '*/collaborators'{return $state.writers}
  default{throw 'Unexpected request'}
 }
}
function Test-AutoAccess {}
function Invoke-Pair($sha,$resume){
 if($sha -cne $state.main){throw 'Wrong commit'}
 $state.calls++
 if($state.fail){throw 'Build failed'}
}
function Expect-Error($msg){
 try{Invoke-AutoCheck;throw 'Expected failure'}catch{if($_.Exception.Message -ne $msg){throw}}
}
try{
 Invoke-AutoCheck
 if($state.calls){throw 'Mismatch allowed'}
 $state.approved='bad'
 Expect-Error 'Invalid release ref'
 $state.approved=$state.main
 $state.writers+=@('another')
 Expect-Error 'Unexpected repository writers'
 $state.writers=@($owner)
 Invoke-AutoCheck
 Invoke-AutoCheck -Retry
 if($state.calls -ne 1){throw 'Duplicate release'}
 'verified-public' | Set-Content "$dir/$($state.main).state"
 Invoke-AutoCheck -Retry
 if($state.calls -ne 1){throw 'Repeated a reconciled release'}
 $state.main=$state.approved='c'*40
 $state.fail=$true
 Expect-Error 'Build failed'
 Invoke-AutoCheck
 if($state.calls -ne 2){throw 'Unrequested retry'}
 $state.fail=$false
 Invoke-AutoCheck -Retry
 if($state.calls -ne 3){throw 'Retry failed'}
 # Simulate independent scheduler starts, including an API error between polls.
 $state.main=$state.approved='d'*40
 $lockTest=[IO.File]::Open("$dir/run.lock",'OpenOrCreate','ReadWrite','None')
 try{Invoke-ReleasePoll}finally{$lockTest.Dispose()}
 if($state.calls -ne 3){throw 'Parallel release'}
 New-Item "$dir/stop" -ItemType File | Out-Null
 Invoke-ReleasePoll
 if(Test-Path "$dir/last-check.txt"){throw 'Stop ignored'}
 Remove-Item -LiteralPath "$dir/stop"
 $state.approved='invalid'
 try{Invoke-ReleasePoll;throw 'Invalid poll passed'}catch{if($_.Exception.Message -ne 'Invalid release ref'){throw}}
 if(!(Test-Path "$dir/last-check.txt") -or (Test-Path "$dir/last-success.txt")){throw 'Wrong failure status'}
 $state.approved=$state.main
 Invoke-ReleasePoll
 Invoke-ReleasePoll
 if($state.calls -ne 4 -or !(Test-Path "$dir/last-success.txt")){throw 'Repeated poll failed'}
 # Task Scheduler doubles. Never register or start a real task in this test.
 $state.task=$null
 $state.starts=0
 function Get-ScheduledTask {param($TaskPath,$TaskName,$ErrorAction) $state.task}
 function New-ScheduledTaskAction {param($Execute,$Argument,$WorkingDirectory) @{Execute=$Execute;Arguments=$Argument}}
 function New-ScheduledTaskPrincipal {param($UserId,$LogonType,$RunLevel) if($RunLevel -ne 'Limited' -or $LogonType -ne 'Interactive'){throw 'Invalid principal'}; $UserId}
 function New-ScheduledTaskTrigger {
  param([switch]$AtLogOn,[switch]$Once,$At,$User,$RepetitionInterval)
  if($AtLogOn){return @{User=$User}}
  if(!$Once -or !$At -or $RepetitionInterval.TotalMinutes -ne 5){throw 'Invalid interval'}
  @{Repetition=@{Interval='PT5M'}}
 }
 function New-ScheduledTaskSettingsSet {
  param($ExecutionTimeLimit,$MultipleInstances,[switch]$AllowStartIfOnBatteries,[switch]$DontStopIfGoingOnBatteries,[switch]$StartWhenAvailable)
  if($MultipleInstances -ne 'IgnoreNew' -or !$StartWhenAvailable){throw 'Unsafe settings'}
  'ok'
 }
 function Register-ScheduledTask {
  param($TaskName,$TaskPath,$Action,$Principal,$Trigger,$Settings,[switch]$Force)
  if($Force.IsPresent -ne [bool]$state.task -or $Trigger.Count -ne 2){throw "Unexpected registration $Force $($Trigger.Count) $([bool]$state.task) $($Force.IsPresent)"}
  $state.task=@{TaskName=$TaskName;Actions=@($Action);Triggers=$Trigger;State='Ready'}
 }
 function Start-ScheduledTask {param($TaskName,$TaskPath) $state.starts++}
 Install-ReleaseSchedule 'C:\Пример папки\Auto.ps1' 'tester'
 Install-ReleaseSchedule 'C:\Пример папки\Auto.ps1' 'tester'
 try{Install-ReleaseSchedule 'C:\other.ps1' 'tester';throw 'Foreign task overwritten'}catch{if($_.Exception.Message -notlike 'Unexpected task action*'){throw}}
 if($state.starts -ne 2){throw 'Incorrect start count'}
 'PASS: lock contention, stop, recovery, repeat checks, install, upgrade, foreign task rejection'
 'PASS: mismatched ref, invalid SHA, writer policy, deduplication, reconciled release, failure hold, explicit retry'
}finally{
 Get-ChildItem -LiteralPath $dir -File | Remove-Item
 Remove-Item -LiteralPath $dir
}

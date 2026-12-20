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
 'PASS: mismatched ref, invalid SHA, writer policy, deduplication, reconciled release, failure hold, explicit retry'
}finally{
 Get-ChildItem -LiteralPath $dir -File | Remove-Item
 Remove-Item -LiteralPath $dir
}

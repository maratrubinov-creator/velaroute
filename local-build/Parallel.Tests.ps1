#requires -Version 7.4
$ErrorActionPreference='Stop'
$text=Get-Content "$PSScriptRoot/Vela.ps1" -Raw
$null=[scriptblock]::Create($text)
$from=$text.IndexOf('function Invoke-PairedBuild')
. ([scriptblock]::Create($text.Substring($from,$text.IndexOf('$buildWindows=')-$from)))
$test=Join-Path ([IO.Path]::GetTempPath()) ('Vela параллельно '+[guid]::NewGuid().ToString('N'))
$null=New-Item -ItemType Directory "$test/src/repo/windows/awg","$test/src/repo/mobile","$test/out"
Push-Location "$test/src/repo"
try{
 'snapshot'|Set-Content windows/awg/test
 Invoke-PairedBuild $test {
  'changed'|Set-Content windows/awg/test
  $until=(Get-Date).AddSeconds(25)
  while(!(Test-Path ../../out/ready)){
   if((Get-Date) -gt $until){throw 'No parallel job'}
   Start-Sleep -Milliseconds 100
  }
  'ok'|Set-Content ../../out/windows
 } {
  if((Get-Content windows/awg/test) -ne 'snapshot'){throw 'Shared inputs'}
  'ok'|Set-Content ../../out/ready
  $until=(Get-Date).AddSeconds(25)
  while(!(Test-Path ../../out/windows)){
   if((Get-Date) -gt $until){throw 'Windows did not run concurrently'}
   Start-Sleep -Milliseconds 100
  }
 }
 foreach($side in 'android','windows'){
  $failed=$false
  try{
   Invoke-PairedBuild "$test/$side" {if($side -eq 'windows'){throw 'windows error'}} {throw 'android error'}
  }catch{if($_.Exception.Message -notlike "*$side error*"){throw};$failed=$true}
  if(!$failed){throw "Ignored $side failure"}
 }
 'PASS concurrent execution, isolated sources and both error paths'
}finally{
 Pop-Location
 $resolved=(Resolve-Path -LiteralPath $test).Path
 if($resolved -eq $test -and (Split-Path $resolved -Leaf) -match '^Vela параллельно [0-9a-f]{32}$'){
  Remove-Item -LiteralPath $resolved -Recurse -Force
 }
}

#requires -Version 7.4
$ErrorActionPreference='Stop'
$source=Get-Content "$PSScriptRoot/Publish.ps1" -Raw
$null=[scriptblock]::Create($source)
. ([scriptblock]::Create($source.Substring($source.IndexOf('function Assert-ReleaseSource'),$source.IndexOf('function Send-VelaRelease')-$source.IndexOf('function Assert-ReleaseSource'))))
$repo='test/private'
$Commit='a'*40
$env:VELA_APPROVED_SHA=$Commit
$tag='v0.14.0-android.14'
$paths=@("$PSScriptRoot/Publish.ps1","$PSScriptRoot/Publish.Tests.ps1")
function Asset($path){@{name=[IO.Path]::GetFileName($path);digest="sha256:$((Get-FileHash $path).Hash)";state='uploaded'}}
function Draft { @{databaseId=7;isDraft=$true;isPrerelease=$false;targetCommitish=$Commit;tagName=$tag;name="VelaRoute $tag";assets=@((Asset $paths[0]))} }
$state=@{uploads=0;edits=0;record=(Draft);source=$Commit}
function gh {
 switch("$($args[0]) $($args[1])"){
  'release view'{return $state.record|ConvertTo-Json -Depth 5}
  'release upload'{
   if($args.Count -ne 6 -or $args[5] -ne $paths[1]){throw 'Wrong upload'}
   $state.uploads++
   $state.record.assets+=@(Asset $paths[1])
  }
  'api --method'{
   if($args[3] -eq "repos/$pub/releases/7" -and 'make_latest=true' -in $args){
    $state.edits++
    $state.record.isDraft=$false
    return
   }
   if($args[2] -ne 'PATCH' -or $args[3] -ne 'repos/test/private/releases/7' -or 'make_latest=false' -notin $args){throw 'Wrong edit'}
   $state.edits++
   $state.record.isDraft=$false
  }
  default{
   if($args[1] -eq "repos/$pub"){return 'main'}
   if($args[1] -eq "repos/$pub/commits/main"){return ('b'*40)}
   if($args[1] -eq "repos/$pub/releases/7"){
    $json=$state.detail|ConvertTo-Json -Compress
    $json | & "$PSHOME/pwsh.exe" -NoProfile -Command '[Console]::InputEncoding=[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);[Console]::Write([Console]::In.ReadToEnd())'
    return
   }
   if($args[1] -like '*/git/ref/heads/*'){return $state.source}
   if($args[1] -like '*/git/matching-refs/*'){return}
   throw 'Unexpected call'
  }
 }
}
function Resume-Test {Resume-VelaDraft $state.record $repo $tag $paths 'false'}
foreach($case in 'hash','commit','prerelease','unexpected','approval'){
 $state.record=Draft
 $state.source=$Commit
 switch($case){
  hash {$state.record.assets[0].digest='bad'}
  commit {$state.record.targetCommitish='bad'}
  prerelease {$state.record.isPrerelease=$true}
  unexpected {$state.record.assets[0].name='other'}
  approval {$state.source='bad'}
 }
 $rejected=$false
 try{Resume-Test}catch{$rejected=$true}
 if(!$rejected -or $state.uploads -or $state.edits){throw "Unsafe recovery: $case"}
}
$state.source=$Commit
$state.record=Draft
if((Resume-Test).isDraft -or $state.uploads -ne 1 -or $state.edits -ne 1){throw 'Partial draft'}
$state.record=Draft
$state.record.assets+=@(Asset $paths[1])
if((Resume-Test).isDraft -or $state.uploads -ne 1 -or $state.edits -ne 2){throw 'Complete draft'}
$pub='test/android'
$android=$tag
$state.record=Draft
$state.record.targetCommitish='main'
$state.detail=@{author=@{login='other'};body='Android ARM64. Обновление через настройки VelaRoute.';draft=$true;id=7;tag_name=$tag}
function Resume-PublicTest {Resume-VelaDraft $state.record $pub $tag $paths 'true'}
try{Resume-PublicTest;throw 'Accepted wrong author'}catch{if($_.Exception.Message -ne 'Public draft identity mismatch: author'){throw}}
$state.detail.author.login='test'
if((Resume-PublicTest).isDraft -or $state.uploads -ne 2 -or $state.edits -ne 3){throw 'Public draft'}
'PASS draft recovery and refusal checks'

#requires -Version 7.4
param([switch]$Publish,[string]$Root="$PSScriptRoot\out",[string]$Commit='a2726ceb264e2759117488c3ff359066310fc090')
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
$repo='maratrubinov-creator/velaroute'
$pub="$repo-android"
$meta=Get-Content "$Root/Android/update.json" -Raw | ConvertFrom-Json
$apk='VelaRoute-Android-arm64-v8a.apk'
if($meta.version -notmatch '^\d+\.\d+\.\d+-android\.\d+$' -or $meta.sha256 -ne (Get-FileHash "$Root/Android/$apk").Hash){throw 'Android metadata mismatch'}
$java="$PSScriptRoot\tools\java\jdk-17.0.21.1+2\bin\java.exe"
$tools="$PSScriptRoot\tools\android\android-16"
$cert=& $java -jar "$tools\lib\apksigner.jar" verify --print-certs "$Root/Android/$apk"
if($cert -notcontains 'Signer #1 certificate SHA-256 digest: 35b91b01cacdce6b03985841217da372f57cd4e70e05a418af12e279481c86ba'){throw 'Invalid signer'}
$line=(& "$tools\aapt2.exe" dump badging "$Root/Android/$apk")[0]
if(!$line.StartsWith("package: name='app.velaroute.android' versionCode='$($meta.code)' versionName='$($meta.version)' ")){throw 'Invalid package'}
$android="v$($meta.version)"
$zip=[IO.Compression.ZipFile]::OpenRead("$Root/Windows/VelaRoute-AWG-Windows-x64.zip")
try{$reader=[IO.StreamReader]::new($zip.GetEntry('components.json').Open());$win=($reader.ReadToEnd()|ConvertFrom-Json).Hysteria.Tag;$reader.Dispose()}finally{$zip.Dispose()}
if($win -notmatch '^v\d+\.\d+\.\d+-awg\.\d+$'){throw 'Invalid Windows version'}
function Send-VelaRelease($repository,$tag,$platform,$latest){
 $dir="$Root/$platform"
 $names=if($platform -eq 'Windows'){@('VelaRoute-AWG-Setup-x64.exe','VelaRoute-AWG-Windows-x64.zip')+@('preview.png','dark.png','settings.png' | Where-Object {Test-Path "$dir/$_"})}else{@($apk,'update.json')}
 $names+=@('SHA256SUMS')
 $sums=Get-Content "$dir/SHA256SUMS"
 $paths=foreach($name in $names){
   $path="$dir/$name";$digest=(Get-FileHash $path).Hash
   if($name -notin 'SHA256SUMS','update.json' -and $sums -notcontains "$digest  $name"){throw "Digest mismatch $name"}
   $path
 }
 Write-Host "$repository $tag verified locally"
 if(!$Publish){return}
 $existing=gh release list -R $repository --limit 100 --json tagName --jq '.[].tagName'
 if($tag -notin $existing){
  $argsList=@('release','create',$tag,'-R',$repository,'--title',"VelaRoute $tag",'--notes-file',"$Root/$platform.md","--latest=$latest")
  if($repository -eq $repo){$argsList+=@('--target',$Commit)}
  gh @argsList @paths
 }
 $release=gh release view $tag -R $repository --json assets,isDraft,isPrerelease | ConvertFrom-Json
 if($release.isDraft -or $release.isPrerelease){throw 'Not published'}
 foreach($name in $names){
  $asset=$release.assets | Where-Object name -eq $name
  if($asset.digest -ne "sha256:$((Get-FileHash "$dir/$name").Hash)"){throw "Remote mismatch $name"}
 }
 if($latest -eq 'true' -and (gh api "repos/$repository/releases/latest" --jq .tag_name) -ne $tag){throw 'Wrong Latest'}
}
if($Publish){
 if((gh api user --jq .login) -ne 'maratrubinov-creator'){throw 'Check GitHub CLI account'}
 foreach($branch in 'windows','android'){
 if((gh api "repos/$repo/git/ref/heads/release/$branch" --jq .object.sha) -ne $Commit){throw 'Release branch changed'}
 }
 foreach($pair in @(@($repo,$win),@($pub,$android))){
 $old=gh api "repos/$($pair[0])/releases/latest" --jq .tag_name
 if($old -ne $pair[1] -and [version]($old.TrimStart('v') -split '-')[0] -ge [version]($pair[1].TrimStart('v') -split '-')[0]){throw 'Refusing rollback or conflicting release'}
 }
}
Send-VelaRelease $repo $win Windows "true"
Send-VelaRelease $pub $android Android "true"
Send-VelaRelease $repo $android Android "false"
if($Publish){
 $remote=Invoke-RestMethod "https://github.com/$pub/releases/latest/download/update.json"
 if($remote.sha256 -ne $meta.sha256 -or $remote.code -ne $meta.code){throw 'Update metadata not available yet'}
}

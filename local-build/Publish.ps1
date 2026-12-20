#requires -Version 7.4
param([switch]$Publish,[string]$Root="$PSScriptRoot\out",[string]$Commit='a2726ceb264e2759117488c3ff359066310fc090')
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
$repo='maratrubinov-creator/velaroute'
$pub="$repo-android"
$winPub="$repo-windows"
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
& "$tools\zipalign.exe" -c -P 16 4 "$Root/Android/$apk"
$package=[IO.Compression.ZipFile]::OpenRead("$Root/Android/$apk")
try{if(!$package.GetEntry('lib/arm64-v8a/libvela.so').Length){throw 'Missing ARM64 VPN library'}}finally{$package.Dispose()}
$zip=[IO.Compression.ZipFile]::OpenRead("$Root/Windows/VelaRoute-AWG-Windows-x64.zip")
try{
 $reader=[IO.StreamReader]::new($zip.GetEntry('components.json').Open())
 $manifest=$reader.ReadToEnd()|ConvertFrom-Json
 $reader.Dispose()
 $win=$manifest.Hysteria.Tag
 $reader=[IO.StreamReader]::new($zip.GetEntry('SHA256SUMS').Open())
 $hashes=@{}
 while($null -ne ($line=$reader.ReadLine())){
  if(!$line.Trim()){continue}
  if($line -notmatch '^([a-f0-9]{64})  ([a-z0-9_.-]+)$' -or $hashes.ContainsKey($Matches[2])){throw 'Invalid ZIP manifest'}
  $hashes[$Matches[2]]=$Matches[1]
 }
 $reader.Dispose()
 if($zip.Entries.Count -ne $hashes.Count+1){throw 'Incomplete ZIP manifest'}
 foreach($key in $hashes.Keys){
  $stream=$zip.GetEntry($key).Open()
  try{if((Get-FileHash -InputStream $stream).Hash -ne $hashes[$key]){throw "ZIP mismatch $key"}}finally{$stream.Dispose()}
 }
 if(!$hashes['VelaRoute.exe'] -or !$hashes['GO-LICENSE.txt'] -or !$hashes['VelaEngine.exe'] -or !$hashes['VelaHy.exe'] -or
    $manifest.Amnezia.Tag -ne $win -or $manifest.Hysteria.Digest -ne $hashes['VelaHy.exe'] -or $manifest.Amnezia.Digest -ne $hashes['VelaEngine.exe']){throw 'Windows components mismatch'}
}finally{$zip.Dispose()}
$setup=(Get-Item "$Root/Windows/VelaRoute-AWG-Setup-x64.exe").VersionInfo
if("v$($setup.FileMajorPart).$($setup.FileMinorPart).$($setup.FileBuildPart)" -ne ($win -split '-')[0]){throw 'Installer mismatch'}
if($win -notmatch '^v\d+\.\d+\.\d+-awg\.\d+$'){throw 'Invalid Windows version'}
function Assert-ReleaseSource {
 if($env:VELA_APPROVED_SHA -and $env:VELA_APPROVED_SHA -cne $Commit){throw 'Release approval changed'}
 foreach($ref in 'git/ref/heads/release/approved','git/ref/heads/main'){
  if((gh api "repos/$repo/$ref" --jq .object.sha) -cne $Commit){throw "Changed source ref: $ref"}
 }
}
function Get-ReleaseRecord($repository,$tag){
 $record=gh release view $tag -R $repository --json databaseId,assets,isDraft,isPrerelease,name,tagName,targetCommitish | ConvertFrom-Json
 if(!$record.databaseId -or $record.tagName -cne $tag){throw "Unexpected release: $repository $tag"}
 if($record.isPrerelease){throw "Prerelease left unchanged: $repository $tag"}
 return $record
}
function Get-MissingAssets($record,$paths){
 $expected=@{}
 foreach($path in $paths){$expected[[IO.Path]::GetFileName($path)]="sha256:$((Get-FileHash -LiteralPath $path).Hash)"}
 foreach($asset in $record.assets){
  if(!$expected.ContainsKey($asset.name) -or $asset.state -ne 'uploaded' -or $asset.digest -ne $expected[$asset.name]){
   throw "Unexpected or incomplete asset: $($asset.name). No files overwritten."
  }
  $expected.Remove($asset.name)
 }
 foreach($path in $paths){if($expected.ContainsKey([IO.Path]::GetFileName($path))){$path}}
}
function Assert-VelaDraft($record,$repository,$tag){
 if(!$record.isDraft -or $record.isPrerelease -or $record.name -cne "VelaRoute $tag" -or $record.tagName -cne $tag){
  throw "Unrecognized draft left unchanged: $repository $tag"
 }
 Assert-ReleaseSource
 $target=$Commit
 if($repository -cne $repo){
  if($repository -ceq $pub -and $tag -ceq $android){$notes='Android ARM64. Обновление через настройки VelaRoute.'}
  elseif($repository -ceq $winPub -and $tag -ceq $win){$notes='Windows x64. Установщик без подписи Authenticode.'}
  else{throw 'Wrong public channel'}
  $branch=gh api "repos/$repository" --jq .default_branch
  $target=gh api "repos/$repository/commits/$branch" --jq .sha
  # GitHub CLI emits UTF-8 even when Windows PowerShell inherited OEM 866.
  $previousEncoding=[Console]::OutputEncoding
  try{
   [Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
   $detail=gh api "repos/$repository/releases/$($record.databaseId)" | ConvertFrom-Json
  }finally{[Console]::OutputEncoding=$previousEncoding}
  $checks=[ordered]@{
   branch=($branch -and $target -cmatch '^[a-f0-9]{40}$')
   target=($record.targetCommitish -cin @($branch,$target))
   author=($detail.author.login -ceq ($repo -split '/')[0])
   notes=(([string]$detail.body).TrimEnd() -ceq $notes)
   draft=($detail.draft -eq $true)
   id=($detail.id -eq $record.databaseId)
   tag=($detail.tag_name -ceq $tag)
  }
  $invalid=@($checks.Keys | Where-Object {!$checks[$_]})
  if($invalid.Count){throw "Public draft identity mismatch: $($invalid -join ', ')"}
 }elseif($record.targetCommitish -cne $Commit){throw 'Wrong source commit'}
 $refs=@(gh api "repos/$repository/git/matching-refs/tags/$tag" --jq '.[] | [.ref,.object.sha] | @tsv')
 foreach($line in $refs){
  $pair=$line -split "\s+"
  if($pair[0] -ceq "refs/tags/$tag" -and $pair[1] -cne $target){throw "Tag conflict: $tag"}
 }
}
function Resume-VelaDraft($record,$repository,$tag,$paths,$latest){
 Assert-VelaDraft $record $repository $tag
 $missing=@(Get-MissingAssets $record $paths)
 if($missing.Count){
  Write-Host "Restoring $($missing.Count) missing asset(s) for $repository $tag"
  gh release upload $tag -R $repository @missing | Out-Host
 }
 $fresh=Get-ReleaseRecord $repository $tag
 if($fresh.databaseId -ne $record.databaseId){throw 'Draft changed during recovery'}
 Assert-VelaDraft $fresh $repository $tag
 if(@(Get-MissingAssets $fresh $paths).Count){throw "Incomplete draft: $tag"}
 Write-Host "Publishing verified draft $repository $tag"
 gh api --method PATCH "repos/$repository/releases/$($fresh.databaseId)" -F draft=false -f "make_latest=$latest" --silent | Out-Host
 return Get-ReleaseRecord $repository $tag
}
function Send-VelaRelease($repository,$tag,$platform,$latest){
 $dir="$Root/$platform"
 $names=if($platform -eq 'Windows'){@('VelaRoute-AWG-Setup-x64.exe','VelaRoute-AWG-Windows-x64.zip')+@('preview.png','dark.png','settings.png' | Where-Object {Test-Path "$dir/$_"})}else{@($apk,'update.json')}
 $names+=@('SHA256SUMS')
 if($repository -eq $winPub){$names=@('VelaRoute-AWG-Setup-x64.exe')}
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
  if($env:VELA_APPROVED_SHA){
   if($env:VELA_APPROVED_SHA -cne $Commit -or (gh api "repos/$repo/git/ref/heads/release/approved" --jq .object.sha) -cne $Commit){throw 'Release approval changed'}
  }
  if((gh api "repos/$repo/commits/main" --jq .sha) -ne $Commit){throw 'Source is no longer main'}
  $argsList=@('release','create',$tag,'-R',$repository,'--title',"VelaRoute $tag",'--notes-file',"$Root/$platform.md","--latest=$latest")
  if($repository -eq $repo){$argsList+=@('--target',$Commit)}
  elseif($repository -eq $winPub){$argsList=@('release','create',$tag,'-R',$repository,'--title',"VelaRoute $tag",'--notes','Windows x64. Установщик без подписи Authenticode.','--latest=true')}
  else{$argsList=@('release','create',$tag,'-R',$repository,'--title',"VelaRoute $tag",'--notes','Android ARM64. Обновление через настройки VelaRoute.','--latest=true')}
  $paths=@($paths)
  gh @argsList @paths
 }
 $release=Get-ReleaseRecord $repository $tag
 if($release.isDraft){$release=Resume-VelaDraft $release $repository $tag @($paths) $latest}
 if($release.isDraft -or $release.isPrerelease){throw "Not published: $repository $tag"}
 if($repository -ceq $repo -and (gh api "repos/$repo/commits/$tag" --jq .sha) -cne $Commit){throw "Wrong source tag: $tag"}
 foreach($name in $names){
  $asset=$release.assets | Where-Object name -eq $name
  if($asset.digest -ne "sha256:$((Get-FileHash "$dir/$name").Hash)"){throw "Remote mismatch $name"}
 }
 if($latest -eq 'true'){
  for($i=0;$i -lt 6;$i++){
   if((gh api "repos/$repository/releases/latest" --jq .tag_name) -eq $tag){break}
   Start-Sleep -Seconds 3
  }
  if($i -eq 6){throw 'Wrong Latest'}
 }
}
if($Publish){
 if((gh api user --jq .login) -ne 'maratrubinov-creator'){throw 'Check GitHub CLI account'}
 if($Commit -notmatch '^[a-f0-9]{40}$' -or (gh api "repos/$repo/commits/main" --jq .sha) -ne $Commit){throw 'Source is no longer main'}
 & "$PSScriptRoot/Publish.ps1" -Root $Root -Commit $Commit
 $previousTag=gh api "repos/$pub/releases/latest" --jq .tag_name
 if($previousTag -notmatch '^v\d+\.\d+\.\d+-android\.\d+$'){throw 'Invalid Android Latest tag'}
 $previous=Invoke-RestMethod "https://github.com/$pub/releases/download/$previousTag/update.json" -TimeoutSec 30
 if("v$($previous.version)" -ne $previousTag){throw 'Android Latest metadata mismatch'}
 if(!$previous.code -or $meta.code -lt $previous.code -or ($meta.code -eq $previous.code -and $meta.sha256 -ne $previous.sha256)){throw 'Android versionCode conflict'}
 $publicTag=gh release list -R $winPub --limit 100 --json tagName,isLatest --jq '.[] | select(.isLatest) | .tagName'
 if($publicTag -and $publicTag -ne $win -and [version]($publicTag.TrimStart('v') -split '-')[0] -ge [version]($win.TrimStart('v') -split '-')[0]){throw 'Windows public release conflict'}
 foreach($pair in @(@($repo,$win),@($pub,$android))){
 $old=gh api "repos/$($pair[0])/releases/latest" --jq .tag_name
 if($old -ne $pair[1] -and [version]($old.TrimStart('v') -split '-')[0] -ge [version]($pair[1].TrimStart('v') -split '-')[0]){throw 'Refusing rollback or conflicting release'}
 }
}
Send-VelaRelease $repo $win Windows "true"
Send-VelaRelease $winPub $win Windows "true"
Send-VelaRelease $pub $android Android "true"
Send-VelaRelease $repo $android Android "false"
if($Publish){
 for($i=0;$i -lt 6;$i++){
  $nonce=[guid]::NewGuid().ToString('N')
  $remote=Invoke-RestMethod "https://github.com/$pub/releases/latest/download/update.json?check=$nonce" -Headers @{'Cache-Control'='no-cache'} -TimeoutSec 30 -MaximumRetryCount 2
  if($remote.sha256 -eq $meta.sha256 -and $remote.code -eq $meta.code -and $remote.version -eq $meta.version){break}
  Start-Sleep -Seconds 3
 }
 if($i -eq 6){throw "Android Latest mismatch: expected $android ($($meta.code)), received $($remote.version) ($($remote.code))"}
 if((gh api "repos/$pub/releases/latest" --jq .tag_name) -ne $android){throw 'Android Latest changed'}
 if((gh api "repos/$repo/releases/latest" --jq .tag_name) -ne $win){throw 'Windows Latest changed'}
 Write-Host "Published and verified $win and $android"
}

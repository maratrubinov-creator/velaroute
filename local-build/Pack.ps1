#requires -Version 7.4
param([string]$Setup,[string]$Dist,[string]$Out,[string]$Ui)
$ErrorActionPreference='Stop'
foreach($dir in $Setup,$Dist){
 $expected=@{}
 foreach($line in Get-Content "$dir/SHA256SUMS"){
  if(!$line.Trim()){continue}
  if($line -notmatch '^([a-fA-F0-9]{64})  ([a-zA-Z0-9_.-]+)$'){throw "Invalid manifest"}
  $name=$Matches[2];$expected[$name]=$Matches[1]
  if((Get-FileHash -LiteralPath "$dir/$name").Hash -ne $expected[$name]){throw "Digest mismatch $name"}
 }
 if((Get-ChildItem $dir -Force | Measure-Object).Count -ne $expected.Count+1){throw "Incomplete checksum list"}
}
$m=Get-Content "$Dist/components.json" -Raw | ConvertFrom-Json
if($m.Hysteria.Tag -ne $m.Amnezia.Tag -or $m.Hysteria.Digest -ne (Get-FileHash "$Dist/VelaHy.exe").Hash -or $m.Amnezia.Digest -ne (Get-FileHash "$Dist/VelaEngine.exe").Hash){throw 'Wrong components'}
$null=New-Item $Out -ItemType Directory -Force
$installer='VelaRoute-AWG-Setup-x64.exe'
$ver=(Get-Item "$Setup/$installer").VersionInfo
if("v$($ver.FileMajorPart).$($ver.FileMinorPart).$($ver.FileBuildPart)" -ne ($m.Hysteria.Tag -split '-')[0]){throw 'Wrong installer version'}
Copy-Item "$Setup/$installer" $Out
[IO.Compression.ZipFile]::CreateFromDirectory((Resolve-Path $Dist).Path,"$((Resolve-Path $Out).Path)\VelaRoute-AWG-Windows-x64.zip")
if($Ui){foreach($img in 'preview.png','dark.png','settings.png'){Copy-Item "$Ui/$img" $Out}}
Get-ChildItem $Out -File | Where-Object Name -ne SHA256SUMS | ForEach-Object {"$((Get-FileHash $_.FullName).Hash.ToLowerInvariant())  $($_.Name)"} | Set-Content "$Out/SHA256SUMS" -Encoding ascii
Get-Content "$Out/SHA256SUMS"

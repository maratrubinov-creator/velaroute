#requires -Version 7.4
param([string]$Out)
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
$goRoot = Split-Path -Parent (Split-Path -Parent (Get-Command go.exe -CommandType Application | Select-Object -First 1).Source)
$iscc="$PSScriptRoot\tools\inno\ISCC.exe"
if(!(Test-Path $iscc) -or !(Test-Path "${env:ProgramFiles(x86)}\Windows Kits\10\bin\*\x64\rc.exe")){throw 'Run Setup.ps1 -Install'}
$env:VELA_GO='go'+(Get-Content windows/awg/.go-version -Raw).Trim()
if((go env GOVERSION) -ne $env:VELA_GO){throw 'Go mismatch'}
$v=(Select-String '^version = "([^"]+)"$' windows/awg/Cargo.toml).Matches[0].Groups[1].Value
$env:VELA_TAG="v$v"
function Get-VelaSource([string]$Repo,[string]$Sha,[string]$Dir){
 git init -q $Dir
 git -C $Dir fetch -q --depth=1 "https://github.com/$Repo.git" $Sha
 git -C $Dir checkout -q --detach FETCH_HEAD
 if((git -C $Dir rev-parse HEAD) -ne $Sha){throw 'Source mismatch'}
}
Get-VelaSource amnezia-vpn/amneziawg-windows e90531d15802cb976773f3b63443bc281f738ca3 official-awg
Get-VelaSource HyNetworks/hysteria 9e099131c474a699d2c310bab676d0d717c497f0 official-hy
python windows/awg/prepare.py
if ($LASTEXITCODE) {throw 'Windows build failed'}
Copy-Item windows/awg/engine upstream/velaroute -Recurse
New-Item dist -ItemType Directory
$driverHash='07c256185d6ee3652e09fa55c0b673e2624b565e02c4b9091c79ca7d2f24ef51'
$cacheDir=Join-Path $PSScriptRoot 'cache'
$archive=Join-Path $cacheDir 'wintun-0.14.1.zip'
if((Test-Path -LiteralPath $archive -PathType Leaf) -and (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -eq $driverHash){
 Copy-Item -LiteralPath $archive -Destination driver.zip
 Write-Host 'Using verified Wintun 0.14.1 cache'
}else{
 Invoke-WebRequest https://www.wintun.net/builds/wintun-0.14.1.zip -OutFile driver.zip -ConnectionTimeoutSeconds 20 -OperationTimeoutSeconds 30 -MaximumRetryCount 2 -RetryIntervalSec 3
 if((Get-FileHash driver.zip -Algorithm SHA256).Hash -ne $driverHash){throw 'Wintun checksum mismatch'}
 New-Item -ItemType Directory -Force -Path $cacheDir | Out-Null
 Copy-Item -LiteralPath driver.zip -Destination $archive -Force
}
if((Get-FileHash driver.zip -Algorithm SHA256).Hash -ne $driverHash){throw 'Wintun checksum mismatch'}
Expand-Archive driver.zip driver
Copy-Item driver/wintun/bin/amd64/wintun.dll upstream/velaroute/
Copy-Item driver/wintun/LICENSE.txt dist/WINTUN-LICENSE.txt
Copy-Item LICENSE dist/
Copy-Item upstream/README.md dist/AMNEZIAWG-WINDOWS.md
Copy-Item windows/awg/hy hysteria/app/velahy -Recurse
Copy-Item windows/awg/engine/hy.go hysteria/app/velahy/
Copy-Item windows/awg/engine/dns*.go hysteria/app/velahy/
Copy-Item hysteria/LICENSE.md dist/HYSTERIA-LICENSE.md
Push-Location hysteria/app
go test -trimpath -mod=readonly -v ./velahy
if ($LASTEXITCODE) {throw 'Windows build failed'}
go build -mod=readonly -trimpath -ldflags="-s -w" -o ../../dist/VelaHy.exe ./velahy
if ($LASTEXITCODE) {throw 'Windows build failed'}
Pop-Location
go version
$hyDigest=(Get-FileHash dist/VelaHy.exe).Hash.ToLowerInvariant()
Push-Location upstream
go mod download
if ($LASTEXITCODE) {throw 'Windows build failed'}
# The pinned upstream wintun_test.go uses the obsolete single-packet API.
# Select production files for this OS and only our own tunnel tests.
Push-Location tunnel
$sources = go list -mod=readonly -f '{{range .GoFiles}}{{println .}}{{end}}' .
if ($LASTEXITCODE) {throw 'Windows build failed'}
go test -trimpath -mod=readonly -v @sources velaroute_test.go
if ($LASTEXITCODE) {throw 'Windows build failed'}
Pop-Location
go test -trimpath -mod=readonly -v ./velaroute
if ($LASTEXITCODE) {throw 'Windows build failed'}
go build -mod=readonly -trimpath -ldflags="-s -w -X main.hyDigest=$hyDigest" -o ../dist/VelaEngine.exe ./velaroute
if ($LASTEXITCODE) {throw 'Windows build failed'}
$modules = go list -mod=readonly -m -f '{{.Dir}}' github.com/amnezia-vpn/amneziawg-go/v3 golang.org/x/crypto golang.org/x/sys golang.org/x/text golang.org/x/net golang.zx2c4.com/wintun
$i = 0
foreach ($dir in $modules) {
  if ($dir -and (Test-Path "$dir/LICENSE")) {
    $i++
    Copy-Item "$dir/LICENSE" "../dist/NOTICE-$i.txt"
  }
}
Copy-Item -LiteralPath (Join-Path $goRoot 'LICENSE') -Destination ../dist/GO-LICENSE.txt
if ($LASTEXITCODE) {throw 'Windows build failed'}
Pop-Location
cargo build --locked --release --manifest-path windows/awg/Cargo.toml
if ($LASTEXITCODE) {throw 'Windows build failed'}
Copy-Item windows/awg/target/release/velaroute-awg.exe dist/VelaRoute.exe
Copy-Item windows/awg/README.md dist/
$tag = $env:VELA_TAG
foreach ($binary in 'dist/VelaEngine.exe','dist/VelaHy.exe') {
  $info = go version -m $binary
  if ($LASTEXITCODE -or !$info[0].EndsWith($env:VELA_GO)) {throw "Wrong Go version for $binary"}
  Write-Host $info[0]
}
$manifest = @{
  Hysteria = @{ ABI=1; Tag=$tag; Version='2.14.1'; Digest=(Get-FileHash dist/VelaHy.exe).Hash.ToLowerInvariant() }
  Amnezia = @{ ABI=1; Tag=$tag; Version='3.1.20261116'; Digest=(Get-FileHash dist/VelaEngine.exe).Hash.ToLowerInvariant() }
}
$manifest | ConvertTo-Json | Set-Content dist/components.json -Encoding utf8NoBOM
Get-ChildItem dist -File | ForEach-Object { (Get-FileHash $_.FullName).Hash + '  ' + $_.Name } | Set-Content SHA256SUMS -Encoding ascii
Move-Item SHA256SUMS dist/

New-Item setup -ItemType Directory | Out-Null
& $iscc /Q windows/awg/setup.iss
$file='VelaRoute-AWG-Setup-x64.exe'
"$((Get-FileHash "setup/$file").Hash)  $file" | Set-Content setup/SHA256SUMS -Encoding ascii
& "$PSScriptRoot\Pack.ps1" -Setup setup -Dist dist -Out "$Out\Windows"
Copy-Item windows/awg/RELEASE.md "$Out\Windows.md"

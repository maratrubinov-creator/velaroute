#requires -Version 7.4
param([Parameter(Mandatory)][string]$Apk,[Parameter(Mandatory)][string]$Out)
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
$tools="$PSScriptRoot\tools\android\android-16"
$java="$PSScriptRoot\tools\java\jdk-17.0.21.1+2\bin\java.exe"
$sign="$tools\lib\apksigner.jar"
$pin='35b91b01cacdce6b03985841217da372f57cd4e70e05a418af12e279481c86ba'
$meta=(& "$tools\aapt2.exe" dump badging $Apk)[0]
if($meta -notmatch "^package: name='app\.velaroute\.android' versionCode='(\d+)' versionName='(\d+\.\d+\.\d+-android\.\d+)'"){throw 'Unexpected application'}
$code=[int]$Matches[1];$version=$Matches[2]
& "$tools\zipalign.exe" -c -P 16 4 $Apk
$null=New-Item $Out -ItemType Directory -Force
$file='VelaRoute-Android-arm64-v8a.apk'
$dest=Join-Path $Out $file
if(Test-Path $dest){throw 'Use a fresh output directory'}
$dir=Join-Path $env:TEMP ([guid]::NewGuid().ToString())
$acl=[Security.AccessControl.DirectorySecurity]::new()
$acl.SetSecurityDescriptorSddlForm("D:P(A;OICI;FA;;;$([Security.Principal.WindowsIdentity]::GetCurrent().User.Value))")
$null=[IO.FileSystemAclExtensions]::CreateDirectory($acl,$dir)
$key=Join-Path $dir 'sign.p12'
try{
 $raw=[Security.Cryptography.ProtectedData]::Unprotect([IO.File]::ReadAllBytes("$PSScriptRoot\..\VelaRoute-Android-signing.dpapi"),$null,[Security.Cryptography.DataProtectionScope]::CurrentUser)
 $parts=[Text.Encoding]::UTF8.GetString($raw).Split('.',2)
 $bytes=[Convert]::FromBase64String($parts[1])
 [IO.File]::WriteAllBytes($key,$bytes)
 $env:VELA_LOCAL_SIGN_PASS=$parts[0]
 & $java -jar $sign sign --ks $key --ks-type PKCS12 --ks-pass env:VELA_LOCAL_SIGN_PASS --key-pass env:VELA_LOCAL_SIGN_PASS --v4-signing-enabled false --out "$dir\signed.apk" $Apk
}finally{
 Remove-Item Env:\VELA_LOCAL_SIGN_PASS -ErrorAction SilentlyContinue
 if($raw){[array]::Clear($raw)};if($bytes){[array]::Clear($bytes)};$parts=$null
 if(Test-Path $key){Remove-Item -LiteralPath $key -Force}
}
$cert=& $java -jar $sign verify --verbose --print-certs "$dir\signed.apk"
if($cert -notcontains "Signer #1 certificate SHA-256 digest: $pin"){throw 'Certificate mismatch'}
& "$tools\zipalign.exe" -c -P 16 4 "$dir\signed.apk"
Move-Item -LiteralPath "$dir\signed.apk" -Destination $dest
[IO.Directory]::Delete($dir)
$hash=(Get-FileHash $dest).Hash.ToLowerInvariant()
"$hash  $file" | Set-Content "$Out\SHA256SUMS" -Encoding ascii
@{code=$code;version=$version;sha256=$hash} | ConvertTo-Json -Compress | Tee-Object -FilePath "$Out\update.json"

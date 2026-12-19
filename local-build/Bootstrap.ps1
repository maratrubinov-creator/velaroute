#requires -Version 7.4
$ErrorActionPreference='Stop'
$PSNativeCommandUseErrorActionPreference=$true
Set-Location $PSScriptRoot
$null=New-Item cache,tools -ItemType Directory -Force
function Get-VelaTool($file,$url,$sha){
 $p="cache/$file"
 if(!(Test-Path $p)){Invoke-WebRequest $url -OutFile $p}
 if((Get-FileHash $p).Hash -ne $sha){throw "Review updated upstream package $file"}
 if($file.EndsWith('.zip')){
  $dir="tools/"+[IO.Path]::GetFileNameWithoutExtension($file)
  if(!(Test-Path $dir)){[IO.Compression.ZipFile]::ExtractToDirectory("$PSScriptRoot/$p","$PSScriptRoot/$dir")}
 }
}
Get-VelaTool pwsh.zip https://github.com/PowerShell/PowerShell/releases/download/v7.7.1/PowerShell-7.7.1-win-x64.zip 8f4c3878c8da9a5a599c23294fd585ab3c4269a4ec140cf18b7904cdca132a48
Get-VelaTool git.zip https://github.com/git-for-windows/git/releases/download/v2.56.1.windows.2/MinGit-2.56.1.2-64-bit.zip E9A9CAD9BE796C049D2BF709AADB728D85615011675B8E0C67548BDA66F30D28
Get-VelaTool python.zip https://www.python.org/ftp/python/3.15.3/python-3.15.3-embed-amd64.zip 7A81E95E5D28752C0A22B3EB6511738CE22749C78D58785BCD41678477B1BE50
Get-VelaTool golang.zip https://go.dev/dl/go1.27.5.windows-amd64.zip d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847
Get-VelaTool java.zip https://github.com/adoptium/temurin17-binaries/releases/download/jdk-17.0.21.1%2B2/OpenJDK17U-jdk_x64_windows_hotspot_17.0.21.1_2.zip eafba0944f777abdc74d5aad16049c9b5a1275b6ce99e2939ba9f7f3e6f08c87
Get-VelaTool android.zip https://dl.google.com/android/repository/build-tools_r36.1_windows.zip 23189D2D52B40A070A05E9CF7E497C9563F67FEE76902E8FD3135EF29EF4DBEB
Get-VelaTool inno.exe https://github.com/jrsoftware/issrc/releases/download/is-7_1_1/innosetup-7.1.1-x64.exe 8A5A6711C3766A6E5FB74F280BA0E3551E719CE94538D901FDBD1F8F9920B3F0
Get-VelaTool vs_BuildTools.exe https://aka.ms/vs/17/release/vs_BuildTools.exe 83FD908A87523ED6430A7AB69473FF075EE55F04B69D7C6EE0CEE1B9A30AA2F0
Get-VelaTool rustup-init.exe https://static.rust-lang.org/rustup/dist/x86_64-pc-windows-msvc/rustup-init.exe 0DC87B5146CAE6CC2F7DD73BA0C44D5937CDBB50B3937D6A5BB3B9A8F303876B
$env:RUSTUP_HOME="$pwd\tools\rustup"
$env:CARGO_HOME="$pwd\tools\cargo"
if(!(Test-Path tools/cargo/bin/rustc.exe)){& ./cache/rustup-init.exe -y --no-modify-path --default-toolchain 1.100.1 --profile minimal}
& ./Vela.ps1 Check

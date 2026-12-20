#define Product "VelaRoute AWG"
#ifndef AppVer
#define AppVer "0.15.1"
#endif
[Setup]
SetupIconFile=velaroute.ico
AppId=VelaRoute.AWG.x64
AppName={#Product}
AppVersion={#AppVer}
VersionInfoVersion={#AppVer}.0
AppPublisher=VelaRoute
AppPublisherURL=https://github.com/maratrubinov-creator/velaroute-windows
AppUpdatesURL=https://github.com/maratrubinov-creator/velaroute-windows/releases/latest
DefaultDirName={autopf}\VelaRoute
DisableDirPage=yes
DisableProgramGroupPage=yes
UsePreviousAppDir=no
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=admin
MinVersion=10.0
WizardStyle=modern
UninstallDisplayIcon={app}\VelaRoute.exe
OutputDir=..\..\setup
OutputBaseFilename=VelaRoute-AWG-Setup-x64
Compression=lzma2
SolidCompression=yes
CloseApplications=no
RestartApplications=no
ChangesAssociations=no
SetupLogging=no
[Languages]
Name: "ru"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"
[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; Flags: unchecked
Name: "loginvpn"; Description: "Запускать VelaRoute и подключать выбранный профиль при входе в Windows (с подтверждением UAC)"; Flags: unchecked
[Files]
Source: "..\..\dist\*"; DestDir: "{app}"; Flags: ignoreversion
[Icons]
Name: "{autoprograms}\{#Product}"; Filename: "{app}\VelaRoute.exe"
Name: "{autodesktop}\{#Product}"; Filename: "{app}\VelaRoute.exe"; Tasks: desktopicon
Name: "{userstartup}\VelaRoute-AWG-Login"; Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -NonInteractive -WindowStyle Hidden -Command ""Start-Process -FilePath (Join-Path ([Environment]::GetFolderPath('ProgramFiles')) 'VelaRoute\VelaRoute.exe') -ArgumentList '--login' -Verb RunAs"""; WorkingDir: "{app}"; IconFilename: "{app}\VelaRoute.exe"; Tasks: loginvpn
[InstallDelete]
Type: files; Name: "{userstartup}\VelaRoute-AWG-Login.lnk"; Tasks: not loginvpn
[Run]
Filename: "{app}\VelaRoute.exe"; Description: "{cm:LaunchProgram,{#Product}}"; Flags: nowait postinstall skipifsilent runascurrentuser
[UninstallDelete]
Type: files; Name: "{autopf}\VelaRouteAWG\hy.health"
Type: files; Name: "{autopf}\VelaRouteAWG\VelaService.exe"
Type: files; Name: "{autopf}\VelaRouteAWG\wintun.dll"
Type: files; Name: "{autopf}\VelaRouteAWG\log.bin"
Type: files; Name: "{autopf}\VelaRouteAWG\VelaRoute-AWG-Setup-x64.exe"
Type: dirifempty; Name: "{autopf}\VelaRouteAWG"
[Code]
function Busy(): Boolean;
begin
  Result := FindWindowByClassName('VelaRouteAWGWindow') <> 0;
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Code: Integer;
  Engine: String;
begin
  Result := '';
  if Busy() then begin
    Result := 'Отключите туннель и закройте VelaRoute. Close VelaRoute first.';
    exit;
  end;
  Engine := ExpandConstant('{app}\VelaEngine.exe');
  if FileExists(Engine) then begin
    if not Exec(Engine, 'status', '', SW_HIDE, ewWaitUntilTerminated, Code) or (Code > 1) then
      Result := 'Остановите туннель перед обновлением. Stop the tunnel before updating.';
  end;
end;

function InitializeUninstall(): Boolean;
var
  Code: Integer;
  Engine: String;
begin
  Result := False;
  if Busy() then begin
    SuppressibleMsgBox('Закройте VelaRoute. Close VelaRoute first.', mbError, MB_OK, IDOK);
    exit;
  end;
  Engine := ExpandConstant('{app}\VelaEngine.exe');
  if FileExists(Engine) then begin
    if not Exec(Engine, 'stop', '', SW_HIDE, ewWaitUntilTerminated, Code) or (Code <> 0) then begin
      SuppressibleMsgBox('Служба не остановлена. Stop the tunnel and retry.', mbError, MB_OK, IDOK);
      exit;
    end;
  end;
  Result := True;
end;

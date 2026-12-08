; OzeVPN-Setup.exe — classic Windows installer around the single-file OzeVPN.exe.
;
; Built in CI (release.yml) with:
;   ISCC.exe /DAppVersion=6.2.4 /DSourceExe=..\..\dist\OzeVPN.exe packaging\inno\OzeVPN.iss
;
; The installer only places the exe and shortcuts. Everything else stays in the app:
;   OzeVPN.exe -quit                closes a running instance cleanly (proxy, kill switch, Tor)
;   OzeVPN.exe -register-startup    prepares the install (below) and starts OzeVPN at sign-in
;   OzeVPN.exe -unregister-startup  prepares the install (below) without starting at sign-in
;   OzeVPN.exe -uninstall           full cleanup, run by the uninstaller
; "Prepares the install" runs while Setup is still elevated: it extracts the embedded sing-box/Tor
; runtime to {app}\runtime (an unelevated process cannot write there) and registers the
; "OzeVPN Launch" task. OzeVPN runs only as administrator; an unelevated OzeVPN.exe (shortcut,
; "Open OzeVPN now") starts that task, so the user never sees a UAC prompt after Setup.
; One-click updates replace {app}\OzeVPN.exe in place; the app then refreshes DisplayVersion.

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef SourceExe
  #define SourceExe "..\..\dist\OzeVPN.exe"
#endif

[Setup]
; AppId must never change: it ties upgrades and the uninstall entry together (internal/installer.SetupAppID).
AppId={{8E42958D-9F68-4C07-A958-CB20C1194C12}
AppName=OzeVPN
AppVersion={#AppVersion}
AppVerName=OzeVPN {#AppVersion}
AppPublisher=Kerem Kalyoncu
AppPublisherURL=https://github.com/KeremKalyoncu/ozevpn
AppSupportURL=https://github.com/KeremKalyoncu/ozevpn/issues
AppUpdatesURL=https://github.com/KeremKalyoncu/ozevpn/releases
AppCopyright=Copyright (C) Kerem Kalyoncu
VersionInfoVersion={#AppVersion}
VersionInfoProductName=OzeVPN
VersionInfoDescription=OzeVPN Kurulum
; A VPN with a system tunnel and kill switch needs admin rights anyway; Program Files also keeps
; the elevated logon task pointing at a binary that unprivileged processes cannot replace.
PrivilegesRequired=admin
DefaultDirName={autopf}\OzeVPN
DisableDirPage=no
DisableProgramGroupPage=yes
DisableWelcomePage=no
UsePreviousAppDir=yes
UsePreviousTasks=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
WizardStyle=modern
SetupIconFile=..\..\assets\ozevpn.ico
UninstallDisplayIcon={app}\OzeVPN.exe
UninstallDisplayName=OzeVPN
; The app shuts itself down through -quit (see [Code]); a Restart Manager kill would skip the
; cleanup of the system proxy and kill switch.
CloseApplications=no
RestartApplications=no
UsedUserAreasWarning=no
OutputDir=..\..\dist
OutputBaseFilename=OzeVPN-Setup
Compression=lzma2/max
SolidCompression=yes

[Languages]
Name: "turkish"; MessagesFile: "compiler:Languages\Turkish.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[CustomMessages]
turkish.TaskDesktop=Masaüstüne kısayol oluştur
turkish.TaskStartup=Windows açılınca OzeVPN'i başlat ve bağlan (önerilen)
turkish.GroupExtra=Ek seçenekler:
turkish.LaunchNow=OzeVPN'i şimdi aç
turkish.CloseFailed=Çalışan OzeVPN kapatılamadı. Lütfen sistem tepsisindeki OzeVPN simgesine sağ tıklayıp "Çıkış"ı seçin, sonra kurulumu yeniden deneyin.
english.TaskDesktop=Create a desktop shortcut
english.TaskStartup=Start OzeVPN with Windows and connect (recommended)
english.GroupExtra=Additional options:
english.LaunchNow=Open OzeVPN now
english.CloseFailed=The running OzeVPN could not be closed. Right-click the OzeVPN tray icon, choose "Exit", then run the installer again.

[Tasks]
Name: "desktopicon"; Description: "{cm:TaskDesktop}"; GroupDescription: "{cm:GroupExtra}"
Name: "startup"; Description: "{cm:TaskStartup}"; GroupDescription: "{cm:GroupExtra}"

[Files]
Source: "{#SourceExe}"; DestDir: "{app}"; DestName: "OzeVPN.exe"; Flags: ignoreversion
Source: "..\..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\..\THIRD_PARTY_LICENSES.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
; Same AppUserModelID as the panel window (internal/appwin.AppID), so a pinned shortcut and the
; open panel share one taskbar button.
Name: "{autoprograms}\OzeVPN"; Filename: "{app}\OzeVPN.exe"; WorkingDir: "{app}"; AppUserModelID: "KeremKalyoncu.OzeVPN"
Name: "{autodesktop}\OzeVPN"; Filename: "{app}\OzeVPN.exe"; WorkingDir: "{app}"; AppUserModelID: "KeremKalyoncu.OzeVPN"; Tasks: desktopicon

[Run]
Filename: "{app}\OzeVPN.exe"; Parameters: "-register-startup"; Flags: runhidden waituntilterminated; Tasks: startup
Filename: "{app}\OzeVPN.exe"; Parameters: "-unregister-startup"; Flags: runhidden waituntilterminated; Tasks: not startup
Filename: "{app}\OzeVPN.exe"; Description: "{cm:LaunchNow}"; Flags: postinstall nowait skipifsilent

[UninstallRun]
; Closes a running instance, removes the startup task, system proxy, kill switch and local data.
Filename: "{app}\OzeVPN.exe"; Parameters: "-uninstall"; Flags: runhidden waituntilterminated; RunOnceId: "OzeVPNCleanup"

[InstallDelete]
; The app extracts its embedded sing-box/Tor runtime to {app}\runtime\<hash> when it runs from
; Program Files (internal/embedded). Drop older versions' copies; the app re-extracts on start.
; PrepareToInstall has already closed the running instance at this point.
Type: filesandordirs; Name: "{app}\runtime"
; Versions before the installer (portable OzeVPN.exe, "Yerleşik Mod") made per-user shortcuts and
; a per-user copy of the exe. The installer's own shortcuts replace them; settings stay.
Type: files; Name: "{userdesktop}\OzeVPN.lnk"
Type: files; Name: "{userprograms}\OzeVPN.lnk"
Type: files; Name: "{localappdata}\OzeVPN\ozevpn.exe"

[UninstallDelete]
Type: filesandordirs; Name: "{app}\runtime"
Type: files; Name: "{app}\OzeVPN.exe.old"
Type: files; Name: "{app}\OzeVPN.exe.new"
Type: files; Name: "{app}\OzeVPN.exe.failed"
Type: dirifempty; Name: "{app}"

[Code]
// Close a running OzeVPN through the new exe's -quit (it talks to the running instance over its
// loopback API, so it works whatever version is running) before the exe is replaced.
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Code: Integer;
begin
  Result := '';
  ExtractTemporaryFile('OzeVPN.exe');
  if not Exec(ExpandConstant('{tmp}\OzeVPN.exe'), '-quit', '', SW_HIDE, ewWaitUntilTerminated, Code) or (Code <> 0) then
    Result := CustomMessage('CloseFailed');
end;

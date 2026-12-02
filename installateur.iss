; Installateur de Turbo-Downloader 2 (Inno Setup 6)
; Compilation : ISCC.exe installateur.iss  →  Downloads\Turbo-Downloader-Setup.exe

#define AppNom "Turbo-Downloader"
#define AppVersion "2.3.3"
#define AppExe "Turbo-Downloader.exe"

[Setup]
AppId={{6F3C2A1E-8B4D-4E2A-9C1F-7A5D3B2E1F40}
AppName={#AppNom}
AppVersion={#AppVersion}
AppPublisher=Herman
DefaultDirName={autopf}\Turbo-Downloader
DefaultGroupName={#AppNom}
DisableProgramGroupPage=yes
; Toujours « pour tous les utilisateurs », comme la v1 : une nouvelle version retrouve
; l'ancienne (même AppId, même dossier) et la met à jour au lieu de s'installer à côté
PrivilegesRequired=admin
UsePreviousAppDir=yes
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0
OutputDir={#SourcePath}\..
OutputBaseFilename=Turbo-Downloader-Setup
SetupIconFile={#SourcePath}\logo.ico
UninstallDisplayIcon={app}\{#AppExe}
UninstallDisplayName={#AppNom}
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
ChangesAssociations=yes
; Ferme l'application si elle tourne pendant une mise à jour, même réduite près de l'horloge
CloseApplications=force

[Languages]
Name: "french"; MessagesFile: "compiler:Languages\French.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "bureau"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"
; Types ouverts par défaut avec l'application (cochés d'office, décochables)
Name: "torrent"; Description: "Fichiers .torrent"; GroupDescription: "Ouvrir avec {#AppNom} par défaut :"
Name: "magnet"; Description: "Liens magnet (magnet:?…) cliqués dans le navigateur"; GroupDescription: "Ouvrir avec {#AppNom} par défaut :"
; Extension de capture : ouvre la page des extensions du navigateur, chemin du dossier copié
Name: "chrome"; Description: "Google Chrome"; GroupDescription: "Préparer l'extension de capture des téléchargements :"; Flags: unchecked; Check: NavigateurPresent('chrome.exe')
Name: "edge"; Description: "Microsoft Edge"; GroupDescription: "Préparer l'extension de capture des téléchargements :"; Flags: unchecked; Check: NavigateurPresent('msedge.exe')

[InstallDelete]
; Ancien nom du programme, lors d'une mise à jour depuis « Téléchargeur »
Type: files; Name: "{app}\Telechargeur.exe"
Type: files; Name: "{autoprograms}\Téléchargeur\Téléchargeur.lnk"
Type: files; Name: "{autoprograms}\Téléchargeur\Désinstaller Téléchargeur.lnk"
Type: dirifempty; Name: "{autoprograms}\Téléchargeur"
Type: files; Name: "{autodesktop}\Téléchargeur.lnk"

[Files]
Source: "{#SourcePath}\build\{#AppExe}"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SourcePath}\extensions\*"; DestDir: "{app}\extensions"; Flags: ignoreversion recursesubdirs

[Icons]
Name: "{group}\{#AppNom}"; Filename: "{app}\{#AppExe}"
Name: "{group}\Extensions pour navigateurs"; Filename: "{app}\extensions"
Name: "{group}\Désinstaller {#AppNom}"; Filename: "{uninstallexe}"
Name: "{autodesktop}\{#AppNom}"; Filename: "{app}\{#AppExe}"; Tasks: bureau

[Registry]
; Liens magnet:
Root: HKA; Subkey: "Software\Classes\magnet"; ValueType: string; ValueData: "URL:Magnet"; Flags: uninsdeletekey; Tasks: magnet
Root: HKA; Subkey: "Software\Classes\magnet"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""; Tasks: magnet
Root: HKA; Subkey: "Software\Classes\magnet\DefaultIcon"; ValueType: string; ValueData: "{app}\{#AppExe},0"; Tasks: magnet
Root: HKA; Subkey: "Software\Classes\magnet\shell\open\command"; ValueType: string; ValueData: """{app}\{#AppExe}"" ""%1"""; Tasks: magnet
; Identité propre à l'application pour les liens magnet (sans elle, Windows ne la propose pas)
Root: HKA; Subkey: "Software\Classes\TurboDownloader.magnet"; ValueType: string; ValueData: "Lien magnet"; Flags: uninsdeletekey; Tasks: magnet
Root: HKA; Subkey: "Software\Classes\TurboDownloader.magnet"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""; Tasks: magnet
Root: HKA; Subkey: "Software\Classes\TurboDownloader.magnet\DefaultIcon"; ValueType: string; ValueData: "{app}\{#AppExe},0"; Tasks: magnet
Root: HKA; Subkey: "Software\Classes\TurboDownloader.magnet\shell\open\command"; ValueType: string; ValueData: """{app}\{#AppExe}"" ""%1"""; Tasks: magnet
; Fichiers .torrent
Root: HKA; Subkey: "Software\Classes\.torrent"; ValueType: string; ValueData: "TurboDownloader.torrent"; Flags: uninsdeletevalue; Tasks: torrent
Root: HKA; Subkey: "Software\Classes\TurboDownloader.torrent"; ValueType: string; ValueData: "Fichier torrent"; Flags: uninsdeletekey; Tasks: torrent
Root: HKA; Subkey: "Software\Classes\TurboDownloader.torrent\DefaultIcon"; ValueType: string; ValueData: "{app}\{#AppExe},0"; Tasks: torrent
Root: HKA; Subkey: "Software\Classes\TurboDownloader.torrent\shell\open\command"; ValueType: string; ValueData: """{app}\{#AppExe}"" ""%1"""; Tasks: torrent
; Déclaration à Windows (liste « Applications par défaut »)
Root: HKA; Subkey: "Software\Turbo-Downloader\Capabilities"; ValueType: string; ValueName: "ApplicationName"; ValueData: "{#AppNom}"; Flags: uninsdeletekey
Root: HKA; Subkey: "Software\Turbo-Downloader\Capabilities"; ValueType: string; ValueName: "ApplicationDescription"; ValueData: "Gestionnaire de téléchargements, torrents et vidéos"
Root: HKA; Subkey: "Software\Turbo-Downloader\Capabilities\FileAssociations"; ValueType: string; ValueName: ".torrent"; ValueData: "TurboDownloader.torrent"; Tasks: torrent
Root: HKA; Subkey: "Software\Turbo-Downloader\Capabilities\URLAssociations"; ValueType: string; ValueName: "magnet"; ValueData: "TurboDownloader.magnet"; Tasks: magnet
Root: HKA; Subkey: "Software\RegisteredApplications"; ValueType: string; ValueName: "Turbo-Downloader"; ValueData: "Software\Turbo-Downloader\Capabilities"; Flags: uninsdeletevalue

[Run]
Filename: "{app}\{#AppExe}"; Parameters: "--extension=chrome"; Flags: nowait runasoriginaluser; Tasks: chrome; Check: not WizardSilent
Filename: "{app}\{#AppExe}"; Parameters: "--extension=edge"; Flags: nowait runasoriginaluser; Tasks: edge; Check: not WizardSilent
; Windows protège un choix déjà fait (ex. FDM) : sa page s'ouvre pour confirmer d'un clic
Filename: "ms-settings:defaultapps?registeredAppMachine=Turbo-Downloader"; Description: "Ouvrir les réglages Windows pour confirmer {#AppNom} comme application par défaut"; Flags: shellexec postinstall skipifsilent runasoriginaluser; Tasks: torrent magnet
Filename: "{app}\{#AppExe}"; Description: "{cm:LaunchProgram,{#AppNom}}"; Flags: nowait postinstall skipifsilent runasoriginaluser
; Mise à jour lancée depuis l'application (mode silencieux) : on la rouvre à la fin
Filename: "{app}\{#AppExe}"; Flags: nowait runasoriginaluser; Check: WizardSilent

[Code]
// Vrai si le navigateur est installé (déclaré à Windows dans « App Paths »)
function NavigateurPresent(Exe: String): Boolean;
var Chemin: String;
begin
  Result := RegQueryStringValue(HKLM, 'SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\' + Exe, '', Chemin)
         or RegQueryStringValue(HKCU, 'SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\' + Exe, '', Chemin);
end;

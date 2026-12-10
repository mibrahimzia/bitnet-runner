#ifndef MyAppVersion
  #define MyAppVersion "0.1.1"
#endif

#define MyAppName "BitNet Runner"
#define MyAppPublisher "mibrahimzia"
#define MyAppURL "https://github.com/mibrahimzia/bitnet-runner"
#define MyAppExeName "bitnet-runner.exe"

[Setup]
AppId={{8E9B7D4C-4B3A-4C5E-9F1A-6D8E2F4A1C90}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}/issues
AppUpdatesURL={#MyAppURL}/releases
DefaultDirName={autopf}\{#MyAppName}
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
LicenseFile=..\..\..\LICENSE
OutputDir=..\..\..\build\dist
OutputBaseFilename=bitnet-runner-windows-amd64-setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "..\..\..\build\bin\{#MyAppExeName}"; DestDir: "{app}"; Flags: ignoreversion
#ifexist "..\..\..\build\bin\bitnet-cli.exe"
Source: "..\..\..\build\bin\bitnet-cli.exe"; DestDir: "{app}"; Flags: ignoreversion
#endif

[Icons]
Name: "{autoprograms}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "{cm:LaunchProgram,{#StringChange(MyAppName, '&', '&&')}}"; Flags: nowait postinstall skipifsilent

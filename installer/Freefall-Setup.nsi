; Freefall Windows Setup — contribution to make Freefall easy on Windows.
; Upstream: walidboulanouar/freefall (MIT). Name/theme/branding upstream ka hi hai.
Unicode True
Name "Freefall"
OutFile "Freefall-Setup.exe"
InstallDir "$LOCALAPPDATA\Freefall"
RequestExecutionLevel user
SetCompressor /SOLID lzma
Page directory
Page instfiles
Section "Install"
  SetOutPath "$INSTDIR"
  File "Freefall.exe"
  File "README-START-HERE.txt"
  File "LICENSE"
  CreateShortcut "$DESKTOP\Freefall.lnk" "$INSTDIR\Freefall.exe"
  CreateDirectory "$SMPROGRAMS\Freefall"
  CreateShortcut "$SMPROGRAMS\Freefall\Freefall.lnk" "$INSTDIR\Freefall.exe"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  DetailPrint "Install ho gaya. Desktop se 'Freefall' chalao, bolo ya likho."
SectionEnd
Section "Uninstall"
  Delete "$DESKTOP\Freefall.lnk"
  RMDir /r "$SMPROGRAMS\Freefall"
  Delete "$INSTDIR\Freefall.exe"
  Delete "$INSTDIR\README-START-HERE.txt"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
SectionEnd

@echo off
title Disinstallazione e ripristino rete - Unisci Connessioni
echo Arresto di unisci.exe e ripristino delle impostazioni di rete di Windows...
taskkill /F /IM unisci.exe >nul 2>&1
schtasks /Delete /TN "UnisciConnessioni" /F >nul 2>&1
reg delete "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v AutoConfigURL /f >nul 2>&1
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings" /v ProxyEnable /t REG_DWORD /d 0 /f >nul
del /F /Q "%TEMP%\unisci_ripristino_armato.flag" >nul 2>&1
echo Ripristino completato: il computer naviga direttamente senza proxy.
pause

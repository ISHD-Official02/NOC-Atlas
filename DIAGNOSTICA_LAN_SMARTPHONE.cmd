@echo off
title NOC Atlas v1.0.0 - Diagnostica LAN smartphone HTTPS
setlocal EnableExtensions EnableDelayedExpansion
cd /d "%~dp0"
set NOC_HTTPS_PORT=55281
for /f "usebackq delims=" %%P in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$f='.\data\settings.json'; if(Test-Path $f){try{$j=Get-Content $f -Raw|ConvertFrom-Json; if([int]$j.dashboardHttpsPort -gt 0){[int]$j.dashboardHttpsPort}}catch{}}"`) do set NOC_HTTPS_PORT=%%P
echo.
echo NOC Atlas v1.0.0 - Diagnostica LAN smartphone/tablet HTTPS-only
echo ==================================================================
echo Porta HTTPS configurata: !NOC_HTTPS_PORT!
echo.
echo 1^) IP IPv4 privati rilevati:
powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object {$_.AddressState -eq 'Preferred' -and $_.IPAddress -ne '127.0.0.1'} | Sort-Object InterfaceMetric | Format-Table InterfaceAlias,IPAddress,PrefixLength,InterfaceMetric -AutoSize"
echo.
echo 2^) Profilo rete Windows:
powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-NetConnectionProfile | Format-Table InterfaceAlias,NetworkCategory,IPv4Connectivity,IPv6Connectivity -AutoSize"
echo.
echo 3^) Listener TCP HTTPS NOC sulla porta configurata:
powershell -NoProfile -ExecutionPolicy Bypass -Command "$p=[int]'!NOC_HTTPS_PORT!'; Get-NetTCPConnection -State Listen -LocalPort $p -ErrorAction SilentlyContinue | Format-Table LocalAddress,LocalPort,State,OwningProcess -AutoSize"
echo.
echo 4^) Ultimo log LAN:
if exist ".\data\logs\lan_access.log" (
  type ".\data\logs\lan_access.log"
) else (
  echo File data\logs\lan_access.log non trovato.
)
echo.
echo 5^) Regole firewall NOC:
powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-NetFirewallRule -DisplayName 'NOC Atlas*' -ErrorAction SilentlyContinue | Format-Table DisplayName,Enabled,Profile,Direction,Action -AutoSize"
echo.
echo Se da smartphone non va, prova /connect sul link HTTPS LAN effettivo del log.
echo Esempio: https://IP_DEL_PC:PORTA/connect
pause
exit /b 0

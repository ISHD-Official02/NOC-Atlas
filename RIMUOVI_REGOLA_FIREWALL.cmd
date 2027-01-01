@echo off
title NOC Atlas v1.0.0 - Rimuovi firewall
setlocal EnableExtensions
cd /d "%~dp0"
net session >nul 2>&1
if %errorlevel% neq 0 (
  echo Richiesta autorizzazione amministratore per Windows Firewall...
  powershell -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%~f0' -ArgumentList '%*' -Verb RunAs -Wait"
  exit /b %errorlevel%
)
powershell -NoProfile -ExecutionPolicy Bypass -Command "$currentNames=@('NOC Atlas v1.0.0 LAN LocalSubnet','NOC Atlas v1.0.0 LAN Port'); $rules=Get-NetFirewallRule -ErrorAction SilentlyContinue | Where-Object {$_.Group -eq 'NOC Atlas' -or $currentNames -contains $_.DisplayName}; $rules | Remove-NetFirewallRule -ErrorAction SilentlyContinue; Write-Host 'Regole firewall gestite da NOC Atlas rimosse, se presenti.'"
if /I not "%~1"=="--quiet" pause
exit /b 0

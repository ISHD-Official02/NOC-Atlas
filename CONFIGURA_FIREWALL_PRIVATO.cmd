@echo off
title NOC Atlas v1.0.0 - Firewall LAN HTTPS LocalSubnet
setlocal EnableExtensions
cd /d "%~dp0"
net session >nul 2>&1
if %errorlevel% neq 0 (
  echo Richiesta autorizzazione amministratore per Windows Firewall...
  powershell -NoProfile -ExecutionPolicy Bypass -Command "Start-Process -FilePath '%~f0' -ArgumentList '%*' -Verb RunAs -Wait"
  exit /b %errorlevel%
)
set NOC_HTTPS_PORT=55281
for /f "usebackq delims=" %%P in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$f='.\data\settings.json'; if(Test-Path $f){try{$j=Get-Content $f -Raw|ConvertFrom-Json; if([int]$j.dashboardHttpsPort -gt 0){[int]$j.dashboardHttpsPort}}catch{}}"`) do set NOC_HTTPS_PORT=%%P
if not exist "%~dp0NOCAtlas.exe" (
  echo ERRORE: NOCAtlas.exe non trovato.
  if /I not "%~1"=="--quiet" pause
  exit /b 2
)
echo.
echo Configuro la regola in ingresso NOC Atlas HTTPS per Windows Firewall.
echo Profilo: Any - RemoteAddress: LocalSubnet - Programma: NOCAtlas.exe
echo Porta HTTPS: %NOC_HTTPS_PORT%
echo HTTP non e supportato e non viene aperta alcuna porta plaintext.
echo.
powershell -NoProfile -ExecutionPolicy Bypass -Command ^
  "$ErrorActionPreference='Stop';" ^
  "$currentNames=@('NOC Atlas v1.0.0 LAN LocalSubnet','NOC Atlas v1.0.0 LAN HTTP Port','NOC Atlas v1.0.0 LAN HTTPS Port','NOC Atlas v1.0.0 LAN Port'); Get-NetFirewallRule -ErrorAction SilentlyContinue | Where-Object {$_.Group -eq 'NOC Atlas' -or $currentNames -contains $_.DisplayName} | Remove-NetFirewallRule -ErrorAction SilentlyContinue;" ^
  "$exe=(Resolve-Path '.\NOCAtlas.exe').Path; $https=[int]('%NOC_HTTPS_PORT%');" ^
  "if($https -gt 0 -and $https -le 65535){New-NetFirewallRule -DisplayName 'NOC Atlas v1.0.0 LAN HTTPS Port' -Group 'NOC Atlas' -Direction Inbound -Program $exe -Protocol TCP -LocalPort $https -Action Allow -Profile Any -RemoteAddress LocalSubnet -EdgeTraversalPolicy Block | Out-Null};" ^
  "Write-Host ('Programma: '+$exe); Write-Host ('HTTPS: '+$https); Write-Host 'RemoteAddress: LocalSubnet';"
if errorlevel 1 (
  echo ERRORE: impossibile configurare la regola firewall.
  if /I not "%~1"=="--quiet" pause
  exit /b 1
)
echo Firewall NOC Atlas HTTPS configurato correttamente per LocalSubnet.
if /I not "%~1"=="--quiet" pause
exit /b 0

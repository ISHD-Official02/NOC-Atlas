@echo off
title NOC Atlas v1.0.0 - Verifica LAN HTTPS
setlocal EnableExtensions EnableDelayedExpansion
cd /d "%~dp0"
cls
set NOC_LAN_IP=
set PRIMARY_URL=
set HTTPS_PORT=55281
for /f "usebackq delims=" %%I in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$ips=Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object {$_.AddressState -eq 'Preferred' -and $_.IPAddress -ne '127.0.0.1' -and $_.InterfaceAlias -notmatch 'vEthernet|WSL|Docker|Hyper-V|VMware|VirtualBox|Loopback'} | Sort-Object InterfaceMetric; $ip=$ips | Where-Object {$_.IPAddress -match '^(192\.168\.|10\.|172\.(1[6-9]|2[0-9]|3[0-1])\.)'} | Select-Object -ExpandProperty IPAddress -First 1; if($ip){$ip}"`) do set NOC_LAN_IP=%%I
if exist "%~dp0data\logs\lan_access.log" (
  for /f "usebackq tokens=1,* delims==" %%K in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$f='.\data\logs\lan_access.log'; if(Test-Path $f){$m=@{}; Get-Content $f | ForEach-Object {if($_ -match '^(primaryLANURL|httpsLocalURL)=(.*)$'){$m[$matches[1]]=$matches[2]}}; foreach($k in 'primaryLANURL','httpsLocalURL'){if($m[$k]){$k+'='+$m[$k]}}}"`) do (
    if /I "%%K"=="primaryLANURL" set PRIMARY_URL=%%L
    if /I "%%K"=="httpsLocalURL" for /f "tokens=3 delims=:" %%P in ("%%L") do for /f "tokens=1 delims=/" %%Q in ("%%P") do set HTTPS_PORT=%%Q
  )
)
if "%NOC_LAN_IP%"=="" set NOC_LAN_IP=127.0.0.1
if "%PRIMARY_URL%"=="" set PRIMARY_URL=https://%NOC_LAN_IP%:%HTTPS_PORT%/
echo.
echo Verifica NOC Atlas LAN HTTPS-only
echo ==================================
echo IP rilevato: %NOC_LAN_IP%
echo HTTPS: %HTTPS_PORT%
echo URL principale: %PRIMARY_URL%
echo.
powershell -NoProfile -ExecutionPolicy Bypass -Command "$u=[uri]'%PRIMARY_URL%'; $listener=Get-NetTCPConnection -State Listen -LocalPort $u.Port -ErrorAction SilentlyContinue; if($listener){Write-Host ('OK: porta '+$u.Port+' in ascolto su '+(($listener.LocalAddress|Sort-Object -Unique)-join ', ')) -ForegroundColor Green}else{Write-Host ('ATTENZIONE: nessun listener sulla porta '+$u.Port) -ForegroundColor Yellow}; $ok=Test-NetConnection -ComputerName $u.Host -Port $u.Port -InformationLevel Quiet -WarningAction SilentlyContinue; if($ok){Write-Host 'OK: connessione TCP HTTPS LAN riuscita.' -ForegroundColor Green}else{Write-Host 'KO: connessione TCP LAN non riuscita. Verifica programma e firewall.' -ForegroundColor Red}"
echo.
pause
exit /b 0

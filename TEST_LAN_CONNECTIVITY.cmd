@echo off
title NOC Atlas v1.0.0 - Test LAN HTTPS Connectivity
setlocal EnableExtensions EnableDelayedExpansion
cd /d "%~dp0"
echo NOC Atlas - Test LAN Connectivity HTTPS-only
echo =================================================
echo.
set LAN_IP=
set HTTPS_PORT=55281
set PRIMARY_URL=
for /f "usebackq delims=" %%I in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$ips=Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object {$_.AddressState -eq 'Preferred' -and $_.IPAddress -ne '127.0.0.1' -and $_.InterfaceAlias -notmatch 'vEthernet|WSL|Docker|Hyper-V|VMware|VirtualBox|Loopback'} | Sort-Object InterfaceMetric; $ip=$ips | Where-Object {$_.IPAddress -match '^(192\.168\.|10\.|172\.(1[6-9]|2[0-9]|3[0-1])\.)'} | Select-Object -ExpandProperty IPAddress -First 1; if($ip){$ip}"`) do set LAN_IP=%%I
if exist "%~dp0data\logs\lan_access.log" (
  for /f "usebackq tokens=1,* delims==" %%K in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$f='.\data\logs\lan_access.log'; if(Test-Path $f){$m=@{}; Get-Content $f | ForEach-Object {if($_ -match '^(primaryLANURL|httpsLocalURL)=(.*)$'){$m[$matches[1]]=$matches[2]}}; foreach($k in 'primaryLANURL','httpsLocalURL'){if($m[$k]){$k+'='+$m[$k]}}}"`) do (
    if /I "%%K"=="primaryLANURL" set PRIMARY_URL=%%L
    if /I "%%K"=="httpsLocalURL" for /f "tokens=3 delims=:" %%P in ("%%L") do for /f "tokens=1 delims=/" %%Q in ("%%P") do set HTTPS_PORT=%%Q
  )
)
if "%LAN_IP%"=="" set LAN_IP=IP_NON_RILEVATO
echo IP fisico LAN: %LAN_IP%
echo Transport: HTTPS-only
echo Porta HTTPS: %HTTPS_PORT%
if not "%PRIMARY_URL%"=="" echo URL LAN principale: %PRIMARY_URL%
echo.
echo Listener HTTPS rilevato:
netstat -ano | findstr /R /C:":%HTTPS_PORT% .*LISTENING"
echo.
echo Test locale HTTPS:
powershell -NoProfile -ExecutionPolicy Bypass -Command "try{[System.Net.ServicePointManager]::ServerCertificateValidationCallback={$true}; $r=Invoke-WebRequest -UseBasicParsing -TimeoutSec 5 'https://127.0.0.1:%HTTPS_PORT%/connect'; Write-Host ('HTTPS locale '+$r.StatusCode)}catch{Write-Host ('ERRORE HTTPS locale: '+$_.Exception.Message)}"
echo.
if not "%PRIMARY_URL%"=="" (
  echo Da smartphone/tablet prova ESATTAMENTE:
  echo %PRIMARY_URL%
  echo %PRIMARY_URL%connect
) else (
  echo Da smartphone/tablet prova: https://%LAN_IP%:%HTTPS_PORT%/
)
echo.
pause

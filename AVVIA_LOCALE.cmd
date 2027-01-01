@echo off
title NOC Atlas v1.0.0
setlocal EnableExtensions
cd /d "%~dp0"
set NOC_ALREADY_RUNNING=
title NOC Atlas v1.0.0 - Modalita locale
cls
echo.
echo NOC Atlas v1.0.0 - Modalita locale
echo ===========================================
echo Accesso consentito solo da questo PC tramite 127.0.0.1.
echo.
if not exist "%~dp0NOCAtlas.exe" (
  echo ERRORE: NOCAtlas.exe non trovato.
  pause
  exit /b 1
)
for /f "usebackq delims=" %%P in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$p=Get-CimInstance Win32_Process -Filter \"Name='NOCAtlas.exe'\" -ErrorAction SilentlyContinue ^| Where-Object {$_.ExecutablePath -eq (Join-Path (Get-Location) 'NOCAtlas.exe')}; if($p){'RUNNING'}"`) do set NOC_ALREADY_RUNNING=%%P
if /I "%NOC_ALREADY_RUNNING%"=="RUNNING" (
  echo NOCAtlas.exe risulta gia avviato da questa cartella.
  echo Chiudi l'istanza esistente prima di cambiare modalita di ascolto.
  pause
  exit /b 2
)
start "" "%~dp0NOCAtlas.exe" --access-mode=local --bind=127.0.0.1
if errorlevel 1 (
  echo ERRORE: avvio non riuscito.
  pause
  exit /b 1
)
echo Avvio locale richiesto. Il browser verra aperto automaticamente.
timeout /t 3 /nobreak >nul
exit /b 0

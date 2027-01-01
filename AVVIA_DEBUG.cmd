@echo off
title NOC Atlas v1.0.0
setlocal EnableExtensions
cd /d "%~dp0"
title NOC Atlas v1.0.0 - DEBUG locale
cls
echo.
echo NOC Atlas v1.0.0 - DEBUG diagnostico
echo ==============================================
echo Questa build e destinata solo a diagnosi e profiling.
echo Per smartphone e tablet usa AVVIA_LAN_PRODUZIONE.cmd.
echo.
if not exist "%~dp0NOCAtlas_DEBUG.exe" (
  echo ERRORE: NOCAtlas_DEBUG.exe non trovato.
  pause
  exit /b 1
)
"%~dp0NOCAtlas_DEBUG.exe" --access-mode=local --bind=127.0.0.1 --no-browser
set NOC_EXIT=%errorlevel%
echo.
echo Processo DEBUG terminato con codice %NOC_EXIT%.
pause
exit /b %NOC_EXIT%

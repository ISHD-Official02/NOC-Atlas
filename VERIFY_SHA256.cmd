@echo off
setlocal EnableExtensions
title NOC Atlas v1.0.0 Stable - Verifica SHA256
cd /d "%~dp0"
set "SUMFILE=SHA256SUMS.txt"
if not exist "%SUMFILE%" (
  echo ERRORE: SHA256SUMS.txt non trovato.
  pause
  exit /b 2
)
powershell -NoProfile -ExecutionPolicy Bypass -Command "$ok=$true; $checked=0; Get-Content -LiteralPath 'SHA256SUMS.txt' | ForEach-Object { if($_ -match '^([0-9a-fA-F]{64})  (.+)$'){ $expected=$matches[1].ToLower(); $file=$matches[2]; if(Test-Path -LiteralPath $file){$actual=(Get-FileHash -Algorithm SHA256 -LiteralPath $file).Hash.ToLower(); if($actual -eq $expected){Write-Host ('OK       '+$file) -ForegroundColor Green}else{Write-Host ('FAILED   '+$file) -ForegroundColor Red; $ok=$false}; $checked++}else{Write-Host ('MISSING  '+$file) -ForegroundColor Red; $ok=$false}}}; if($checked -eq 0 -or -not $ok){exit 1}"
if errorlevel 1 (
  echo Verifica checksum FALLITA.
  pause
  exit /b 1
)
echo Tutti i checksum sono corretti.
pause
exit /b 0

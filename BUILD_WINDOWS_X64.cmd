@echo off
setlocal EnableExtensions
cd /d "%~dp0"
title NOC Atlas v1.0.0 Stable - Build Windows x64

echo NOC Atlas v1.0.0 Stable - deterministic Windows x64 build
echo ============================================================
echo.
where go >nul 2>nul || (
  echo ERRORE: Go non trovato nel PATH.
  exit /b 1
)
for /f "tokens=3" %%V in ('go version') do set "GO_VERSION=%%V"
echo Toolchain rilevata: %GO_VERSION%
if /I not "%GO_VERSION%"=="go1.27.5" (
  echo ERRORE: per questa procedura e richiesta Go 1.27.5.
  echo Installa/verifica Go 1.27.5 e ripeti il build.
  exit /b 2
)

echo [1/6] gofmt check...
for /f "usebackq delims=" %%F in (`powershell -NoProfile -Command "$bad=Get-ChildItem -Path . -Recurse -Filter *.go -File ^| ForEach-Object { gofmt -l $_.FullName }; $bad"`) do (
  echo ERRORE gofmt: %%F
  set "FMT_FAIL=1"
)
if defined FMT_FAIL exit /b 3

echo [2/6] go vet...
go vet ./... || exit /b 4

echo [3/6] go test...
go test ./... || exit /b 5

echo [4/6] JavaScript syntax/regression...
where node >nul 2>nul || (
  echo ERRORE: Node.js non trovato nel PATH.
  exit /b 6
)
for /r web %%F in (*.js) do (
  node --check "%%F" || exit /b 7
)
node web\phase2_history_race_test.js || exit /b 9
node web\stable_v100_adaptive_rtt_test.js || exit /b 9
node web\stable_v100_android_xscroll_test.js || exit /b 9
node web\stable_v100_auth_transport_test.js || exit /b 9
node web\stable_v100_batch_delete_test.js || exit /b 9
node web\stable_v100_bulk_android_layout_test.js || exit /b 9
node web\stable_v100_bulk_config_test.js || exit /b 9
node web\stable_v100_bulk_screenshot_test.js || exit /b 9
node web\stable_v100_graph_test.js || exit /b 9
node web\stable_v100_phone_compact_qa_test.js || exit /b 9
node web\stable_v100_premium_dock_fix_test.js || exit /b 9
node web\stable_v100_scale1000_profile_test.js || exit /b 9
node web\stable_v100_scale2000_profile_test.js || exit /b 9
node web\stable_v100_screenshot_program_folder_test.js || exit /b 9
node web\stable_v100_unified_tablet_qa_test.js || exit /b 9
node web\statistics_deepblue_test.js || exit /b 9
node web\adaptive_gui_test.js || exit /b 9
node web\rtt_native_test.js || exit /b 9
node tests\audit_20261226_web_test.js || exit /b 9
node tests\audit_20261231_web_test.js || exit /b 9

echo [5/6] Build GUI...
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
go build -buildvcs=false -trimpath -ldflags="-H=windowsgui" -o NOCAtlas.exe . || exit /b 12

echo [6/6] Build DEBUG console...
rem IMPORTANTE: il DEBUG Stable non usa -s -w. Manteniamo simboli/debug info e la procedura storica verificata.
go build -buildvcs=false -trimpath -o NOCAtlas_DEBUG.exe . || exit /b 13

echo.
echo Build completato. Versione applicazione invariata: 1.0.0-stable
echo Nota: il race detector completo viene eseguito obbligatoriamente dalla CI GitHub su host supportato.
exit /b 0

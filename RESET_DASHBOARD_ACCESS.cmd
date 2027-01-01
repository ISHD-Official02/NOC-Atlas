@echo off
setlocal EnableExtensions
cd /d "%~dp0"
echo Reset configurazione Dashboard Access.
echo Verranno rinominati eventuali settings.json locali per ripartire in modalita sicura.
if exist "data\settings.json" (
  ren "data\settings.json" "settings.backup_dashboard_reset_%RANDOM%.json"
  echo settings.json rinominato in backup.
) else (
  echo Nessun data\settings.json trovato in questa cartella.
)
echo Al prossimo avvio il programma ripartira con impostazioni predefinite.
pause

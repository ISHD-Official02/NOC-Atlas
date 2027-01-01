@echo off
rem Compatibilita con i collegamenti delle versioni precedenti.
rem Dalla v10.0.43 l'accesso LAN usa sempre l'EXE normale di produzione.
call "%~dp0AVVIA_LAN_PRODUZIONE.cmd"
exit /b %errorlevel%

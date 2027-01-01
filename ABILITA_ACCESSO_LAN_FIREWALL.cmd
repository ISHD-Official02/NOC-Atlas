@echo off
rem Compatibilita: la regola LAN Production riguarda solo NOCAtlas.exe
call "%~dp0CONFIGURA_FIREWALL_PRIVATO.cmd" %*
exit /b %errorlevel%

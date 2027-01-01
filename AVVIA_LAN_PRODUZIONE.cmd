@echo off
title NOC Atlas v1.0.0
setlocal EnableExtensions EnableDelayedExpansion
cd /d "%~dp0"
set NOC_ALREADY_RUNNING=
set NOC_LAN_IP=
title NOC Atlas v1.0.0 - NOC Command Center LAN Production
cls
echo.
echo NOC Atlas v1.0.0 - NOC Command Center LAN Production
echo =================================================
echo Avvio dell'EXE normale per PC, smartphone e tablet.
echo La build DEBUG non viene utilizzata.
echo.
if not exist "%~dp0NOCAtlas.exe" (
  echo ERRORE: NOCAtlas.exe non trovato.
  pause
  exit /b 1
)
for /f "usebackq delims=" %%P in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$p=Get-CimInstance Win32_Process -Filter \"Name='NOCAtlas.exe'\" -ErrorAction SilentlyContinue ^| Where-Object {$_.ExecutablePath -eq (Join-Path (Get-Location) 'NOCAtlas.exe')}; if($p){'RUNNING'}"`) do set NOC_ALREADY_RUNNING=%%P
if /I "!NOC_ALREADY_RUNNING!"=="RUNNING" (
  echo NOCAtlas.exe risulta gia avviato da questa cartella.
  echo Non avvio una seconda istanza per evitare duplicazioni e conflitti di porta.
  pause
  exit /b 2
)
echo Rilevo l'indirizzo IPv4 privato della scheda fisica...
for /f "usebackq delims=" %%I in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$ips=Get-NetIPAddress -AddressFamily IPv4 -ErrorAction SilentlyContinue ^| Where-Object {$_.AddressState -eq 'Preferred' -and $_.IPAddress -ne '127.0.0.1' -and $_.InterfaceAlias -notmatch 'vEthernet^|WSL^|Docker^|Hyper-V^|VMware^|VirtualBox^|Loopback'} ^| Sort-Object InterfaceMetric; $ip=$ips ^| Where-Object {$_.IPAddress -match '^(192\.168\.|10\.|172\.(1[6-9]^|2[0-9]^|3[0-1])\.)'} ^| Select-Object -ExpandProperty IPAddress -First 1; if($ip){$ip}"`) do set NOC_LAN_IP=%%I
if "!NOC_LAN_IP!"=="" (
  echo IP privato non rilevato automaticamente.
  set /p NOC_LAN_IP=Inserisci l'IPv4 LAN del PC, esempio 192.168.1.50: 
)
if "!NOC_LAN_IP!"=="" (
  echo Operazione annullata: indirizzo LAN mancante.
  pause
  exit /b 1
)
set NOC_HTTPS_PORT=55281
for /f "usebackq delims=" %%P in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$f='.\data\settings.json'; if(Test-Path $f){try{$j=Get-Content $f -Raw|ConvertFrom-Json; if([int]$j.dashboardHttpsPort -gt 0){[int]$j.dashboardHttpsPort}}catch{}}"`) do set NOC_HTTPS_PORT=%%P
set NOC_PASSWORD_SET=NO
for /f "usebackq delims=" %%P in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$f='.\data\settings.json'; if(Test-Path $f){try{$j=Get-Content $f -Raw|ConvertFrom-Json; if(-not [string]::IsNullOrWhiteSpace([string]$j.dashboardAdminPasswordHash)){'YES'}}catch{}}"`) do set NOC_PASSWORD_SET=%%P
echo IP LAN: !NOC_LAN_IP!
echo Porta HTTPS preferita: !NOC_HTTPS_PORT!
echo Nota: il servizio ascoltera sulle interfacce locali. Il firewall verra configurato su LocalSubnet per qualunque profilo Windows.
echo.
if /I not "!NOC_PASSWORD_SET!"=="YES" (
  echo Prima configurazione LAN: la password Admin verra richiesta in modo protetto al momento dell'avvio.
  echo La password non verra trasferita attraverso l'espansione variabili di cmd.exe.
)
echo Configuro/aggiorno automaticamente la regola Windows Firewall LAN LocalSubnet.
echo Potrebbe comparire una richiesta UAC di Windows: confermala per usare smartphone/tablet in LAN.
call "%~dp0CONFIGURA_FIREWALL_PRIVATO.cmd" --quiet
if errorlevel 1 (
  echo AVVISO: firewall non configurato automaticamente.
  echo Se lo smartphone/tablet non raggiunge la dashboard, esegui CONFIGURA_FIREWALL_PRIVATO.cmd come amministratore.
) else (
  echo Firewall LAN LocalSubnet configurato per questo EXE e la porta HTTPS preferita.
)
echo.
echo Avvio NOCAtlas.exe in modalita LAN Production...
if /I "!NOC_PASSWORD_SET!"=="YES" (
  start "" "%~dp0NOCAtlas.exe" --lan-plug-play --https-port=!NOC_HTTPS_PORT! --lan-ip="!NOC_LAN_IP!"
  if errorlevel 1 (
    echo ERRORE: avvio non riuscito.
    pause
    exit /b 1
  )
) else (
  rem Durante il bootstrap il plaintext esiste temporaneamente nella memoria del processo PowerShell
  rem e nell'ambiente ereditato dal figlio NOCAtlas.exe; viene rimosso dal processo PowerShell subito dopo lo start.
  rem In questo modo caratteri speciali come !, ^, &, |, <, >, %% e parentesi non vengono reinterpretati da cmd.exe.
  powershell -NoProfile -ExecutionPolicy Bypass -Command "$s=Read-Host 'Password Admin' -AsSecureString; $b=[Runtime.InteropServices.Marshal]::SecureStringToBSTR($s); try{$p=[Runtime.InteropServices.Marshal]::PtrToStringBSTR($b); if([string]::IsNullOrWhiteSpace($p)){exit 3}; $env:NOC_ADMIN_PASSWORD=$p; try{$exe=(Resolve-Path '.\NOCAtlas.exe').Path; $args=@('--lan-setup','--lan-plug-play','--https-port=!NOC_HTTPS_PORT!','--lan-ip=!NOC_LAN_IP!'); Start-Process -FilePath $exe -ArgumentList $args | Out-Null} finally{Remove-Item Env:NOC_ADMIN_PASSWORD -ErrorAction SilentlyContinue; $p=$null}} finally{[Runtime.InteropServices.Marshal]::ZeroFreeBSTR($b)}"
  if errorlevel 3 (
    echo Password vuota. Operazione annullata.
    pause
    exit /b 1
  )
  if errorlevel 1 (
    echo ERRORE: avvio non riuscito.
    pause
    exit /b 1
  )
)
echo.
echo Avvio richiesto correttamente. Attendo conferma del listener LAN reale...
set NOC_EFFECTIVE_LAN_URL=
set NOC_EFFECTIVE_PRIMARY_URL=
set NOC_EFFECTIVE_BIND=
set NOC_EFFECTIVE_MODE=
for /l %%A in (1,1,25) do (
  if exist "%~dp0data\logs\lan_access.log" (
    for /f "usebackq tokens=1,* delims==" %%K in (`powershell -NoProfile -ExecutionPolicy Bypass -Command "$f='.\data\logs\lan_access.log'; if(Test-Path $f){$m=@{}; Get-Content $f | ForEach-Object { if($_ -match '^(primaryLANURL|lanURL|bindFinal|accessMode|transportMode)=(.*)$'){$m[$matches[1]]=$matches[2]} }; if($m['primaryLANURL']){'primaryLANURL='+$m['primaryLANURL']}; if($m['lanURL']){'lanURL='+$m['lanURL']}; if($m['bindFinal']){'bindFinal='+$m['bindFinal']}; if($m['accessMode']){'accessMode='+$m['accessMode']}; if($m['transportMode']){'transportMode='+$m['transportMode']} }"`) do (
      if /I "%%K"=="primaryLANURL" set NOC_EFFECTIVE_PRIMARY_URL=%%L
      if /I "%%K"=="lanURL" set NOC_EFFECTIVE_LAN_URL=%%L
      if /I "%%K"=="bindFinal" set NOC_EFFECTIVE_BIND=%%L
      if /I "%%K"=="accessMode" set NOC_EFFECTIVE_MODE=%%L
      if /I "%%K"=="transportMode" set NOC_EFFECTIVE_TRANSPORT=%%L
    )
  )
  if not "!NOC_EFFECTIVE_PRIMARY_URL!"=="" goto LAN_LOG_READY
  timeout /t 1 /nobreak >nul
)
:LAN_LOG_READY
echo.
if not "!NOC_EFFECTIVE_PRIMARY_URL!"=="" (
  echo Dashboard LAN principale: !NOC_EFFECTIVE_PRIMARY_URL!
  echo Transport mode: !NOC_EFFECTIVE_TRANSPORT!
  echo Bind effettivo: !NOC_EFFECTIVE_BIND!
  echo Access mode: !NOC_EFFECTIVE_MODE!
  echo Test rapido dal PC: !NOC_EFFECTIVE_PRIMARY_URL!connect
  powershell -NoProfile -ExecutionPolicy Bypass -Command "$u='!NOC_EFFECTIVE_PRIMARY_URL!'; try{$uri=[uri]$u; $ok=Test-NetConnection -ComputerName $uri.Host -Port $uri.Port -InformationLevel Quiet; if($ok){Write-Host 'Test porta dal PC: OK'}else{Write-Host 'Test porta dal PC: FALLITO'}}catch{Write-Host ('Test porta dal PC non eseguito: '+$_.Exception.Message)}"
  echo.
  echo Da smartphone/tablet apri ESATTAMENTE: !NOC_EFFECTIVE_PRIMARY_URL!
  echo Per diagnostica semplice apri: !NOC_EFFECTIVE_PRIMARY_URL!connect
) else (
  echo AVVISO: non ho letto il log LAN entro il timeout.
  echo Con i default HTTPS-only prova: https://!NOC_LAN_IP!:55281/connect
  echo Oppure controlla data\logs\lan_access.log
)
echo.
timeout /t 8 /nobreak >nul
exit /b 0

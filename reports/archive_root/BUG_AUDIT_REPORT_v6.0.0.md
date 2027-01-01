# BUG_AUDIT_REPORT_v6.0.0

## Build
NOC Material Pro Network Suite v6.0.0 Windows Definitive Clean Core + Full Bug Audit Edition

## Base usata
- Base funzionale stabile: `NOCMaterialPro_NetworkSuite_v5.0.12_Windows_Static_Sections_HTML_Structure_Restore_Fix_Source.zip`
- Base EXE di riferimento: `NOCMaterialPro_NetworkSuite_v5.0.12_Windows_Static_Sections_HTML_Structure_Restore_Fix_WIN_x64_EXE_ONLY.zip`
- Non usate come base stabile: v5.0.8, v5.0.10, v5.0.11.

## Bug cercati
- Struttura HTML e chiusure `div` errate.
- View fuori da `<main class="main">`.
- View mancanti o sidebar con `data-view` non valido.
- ID HTML duplicati critici.
- Sezioni statiche vuote: Diagnostica app, Strumenti & Export, Impostazioni, Eventi, NOC Wall, WinMTR.
- Routing interno fragile o pagina vuota.
- Cache frontend troppo aggressiva.
- Errori sintassi `web/app.js`.
- Errori JSON lingua IT/EN.
- Endpoint fondamentali mancanti, inclusi `/connect` e Dashboard Access.
- Script `.cmd` mancanti o non coerenti con gli EXE.

## Bug trovati
- Version string ancora ereditata dalla linea v5.0.9/v5.0.12 in backend/frontend.
- Cache-buster HTML ancora ereditato dalla v5.0.0.
- Router frontend troppo compatto e fragile: non mostrava fallback tecnico se una view mancava o fosse vuota.
- Script di avvio puntavano solo al nome EXE versionato, senza alias stabile `NOCMaterialPro.exe`.

## Bug corretti
- Aggiornata versione backend a `6.0.0-windows-definitive-clean-core-full-bug-audit-edition`.
- Aggiornata versione frontend e cache-buster di `app.js` e `style.css`.
- Rinforzato `switchView()` con validazione view, fallback dashboard, reset scroll e guardia anti-sezione-vuota.
- Aggiunto audit frontend runtime `auditNavigationIntegrity()`.
- Aggiunto fallback `ensureViewFallback()` per impedire schermate completamente vuote.
- Header cache frontend impostati a `no-store / no-cache` per gli asset embedded.
- Aggiunti alias Windows `NOCMaterialPro.exe` e `NOCMaterialPro_DEBUG.exe`.
- Aggiornati script `START_NORMAL.cmd`, `START_DEBUG_CONSOLE.cmd`, `RESET_SAFE_MODE.cmd`, `VERIFY_SHA256.cmd`.
- Mantenuta la struttura `.cmd` originale e gli helper LAN/firewall/reset/test.

## Bug non riproducibili / limiti
- I test runtime reali ICMP, LAN e smartphone richiedono esecuzione su Windows e una rete LAN reale.
- La build è stata verificata staticamente e compilata come Windows x64 PE32+; non è stata eseguita direttamente nel container Linux.

## Test automatici eseguiti
- `python3 scripts/bug_audit_v6.py`: PASS.
- `node --check web/app.js`: PASS.
- `python3 -m json.tool web/i18n/it.json`: PASS.
- `python3 -m json.tool web/i18n/en.json`: PASS.
- `go test ./... -count=1 -v`: PASS.
- Build Windows x64 GUI: PASS.
- Build Windows x64 DEBUG console: PASS.
- Verifica PE32+ x86-64 EXE: PASS.
- SHA256 generati: PASS.

## Sezioni verificate
- Monitor / Latenze Live: view presente dentro main.
- Destinazioni: view presente dentro main.
- Stato servizi: view presente dentro main.
- NOC Wall: view presente dentro main e contenuto visibile.
- Eventi: view presente dentro main e contenuto visibile.
- WinMTR: view presente dentro main, CSS scoped `#view-mtr`, contenuto visibile.
- Strumenti & Export: view presente dentro main e contenuto visibile.
- Impostazioni: view presente dentro main e contenuto visibile.
- Diagnostica app: view presente dentro main e contenuto visibile.
- Dashboard Access: elementi settings e endpoint presenti.
- `/connect`: endpoint presente.

## Conferme anti-regressione
- Tutte le view sono dentro `<main class="main">`.
- La sidebar punta a view esistenti.
- Diagnostica app è visibile.
- Strumenti & Export è visibile.
- Impostazioni è visibile.
- Monitor è visibile.
- WinMTR è visibile.
- Dashboard Access è presente.
- `/connect` è presente.
- NOC Wall è presente.
- Events è presente.
- Backend ICMP reale mantenuto.
- Nessuna modalità demo introdotta.
- Nessun parsing di `ping.exe` o `tracert.exe` introdotto.

## Esito finale
PASS. La v6.0.0 è stata preparata come nuova base Clean Core + Full Bug Audit mantenendo la base funzionale v5.0.12 e aggiungendo guardie anti-regressione.

# CHANGELOG v7.0.4

## NOCMaterialPro_NetworkSuite_v7.0.4_Windows_Reliability_Hardening_Script_Cleanup_Monitor_List_Typography_Polish

### Reliability hardening
- Migliorata la scrittura JSON atomica per file critici: temp file nella stessa cartella, fsync, backup `.bak` e sostituzione piu sicura per Windows portable.
- Salvataggio screenshot PNG reso atomico lato server per ridurre il rischio di file parziali in caso di errore o chiusura improvvisa.
- Reso non bloccante il drain del timer nel loop monitor in caso di cancel, evitando potenziali edge-case di attesa.
- Aggiunto test backend dedicato alla sostituzione atomica JSON e backup.

### Script cleanup
- Aggiornati titoli e testi LAN Plug & Play a v7.0.4.
- Rimossi fallback obsoleti verso EXE v6.0.3.
- Aggiornato script firewall per usare solo `NOCMaterialPro.exe` e `NOCMaterialPro_DEBUG.exe`.
- Aggiornato `VERIFY_SHA256.cmd` ai nomi EXE v7.0.4.

### Monitor list typography polish
- Leggero aumento dimensione testi nella lista monitor laterale.
- Nome monitor, IP/host, latenza e loss risultano piu leggibili.
- Line-height e spaziatura ritoccate in modo conservativo.
- Layout, virtualizzazione e logica lista 200+ invariati.

### Invariato
- ICMP, WinMTR, CSV, LAN/smartphone, sicurezza, screenshot WYSIWYG, temi, grafici e logica monitor restano invariati funzionalmente.

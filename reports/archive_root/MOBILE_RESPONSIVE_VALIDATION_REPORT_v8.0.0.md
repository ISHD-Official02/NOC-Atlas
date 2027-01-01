# Mobile Responsive Validation Report v8.0.0

## Implementazione
- Bottom navigation: Dashboard, Monitor, WinMTR, Eventi, Altro.
- Navigazione touch e safe-area.
- Dashboard a una/due colonne secondo larghezza.
- Lista monitor virtualizzata per grandi elenchi.
- WinMTR mobile a card con Hop, IP/hostname, Avg, Loss RAW, Sent e Recv.
- Dettagli espandibili Best/Avg/Worst/Last/Jitter.
- Grafici responsive e tooltip/touch ereditati dal frontend.
- Page Visibility per ridurre refresh e rendering in background.
- Stesso backend, stessi dati e stessi permessi del desktop.

## Verifica statica automatizzata
Render CSS/DOM eseguito con Chromium headless in ambiente isolato:

| Viewport | Overflow orizzontale | Bottom nav | WinMTR mobile |
|---|---:|---|---|
| 360×800 | No | Visibile | Card visibili |
| 390×844 | No | Visibile | Card visibili |
| 768×1024 | No | Nascosta nel render tablet/desktop attuale | Tabella desktop |
| 1920×1080 | No | Nascosta | Tabella desktop |

## Desktop reference lock
Confronto statico Dashboard 1920×1080 v7.0.6/v8.0.0:
- differenza media assoluta: 0,00197;
- pixel oltre soglia: 0,00463%;
- differenze riconducibili quasi esclusivamente al testo versione.

## Limiti di validazione
- Il browser Chromium dell’ambiente impediva per policy amministrativa la navigazione HTTP diretta verso localhost; il test visuale è stato quindi eseguito con asset inline/statici.
- API e backend sono stati verificati separatamente con smoke test locale.
- Safari iPhone/iPad, Chrome/Edge Android e browser Samsung devono essere provati sui dispositivi reali.
- La PWA può non installarsi su HTTP LAN privo di secure context; la normale dashboard browser resta disponibile.

# NOC Atlas v1.0.0 Stable Portable — Fase 10

Data: 30/11/2026. Candidata cumulativa Fasi 4–9, non ancora distribuzione finale.

## Compilazione effettuata
- Toolchain locale: Go 1.27.4 linux/amd64, archivio fornito dall'utente. SHA-256 `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840` (integrità rispetto al checkpoint, non verifica indipendente della provenienza).
- GOOS=windows, GOARCH=amd64, CGO_ENABLED=0, GOTOOLCHAIN=local.
- `go vet ./...` con target Windows: exit 0.
- `go build -buildvcs=false -trimpath -ldflags="-H=windowsgui" -o NOCAtlas.exe .`: exit 0.
- `go build -buildvcs=false -trimpath -o NOCAtlas_DEBUG.exe .`: exit 0. Debug destinato al SOURCE, non all'EXE_ONLY.
- Seconda compilazione GUI con gli stessi parametri: confronto byte-per-byte identico (cmp exit 0). Nessuna seconda release.

## Verifiche
- SHA-256 del checkpoint Fase 9 e report: entrambi OK.
- 17/17 file modificati conformi al manifest Fase 9. Confronto inventario: originale 1066 file, copia 1068 file; 19 differenze esattamente attese (17 file del checkpoint + 2 binari ricompilati), nessuna differenza inattesa. Originale non modificato. SHA256SUMS interno della copia ancora quello storico: rigenerare in Fase 12.
- Eseguibili PE32+, x86-64, GUI subsystem 2 per il principale e console per il debug; CGO disabilitato. VERSIONINFO presente (.rsrc ID 16, fixed file e product version 1.0.0.0); VERSION.txt invariato 1.0.0-stable.
- I contenuti integrali di app.js, index.html, style.css e sw.js aggiornati sono presenti byte-per-byte nel binario GUI.
- Binario originale SHA-256 `3f5a8f67778eceb011acdbc8b6220f56afd771ea0f7f33492501b050912114ca`; nuovo binario differente.

| File | Dimensione (byte) | SHA-256 |
|---|---:|---|
| NOCAtlas.exe | 15299072 | `f2b98d1e377204690df88a4162854cd105674bd0c6b2dab9a3228b547bc1bdc9` |
| NOCAtlas_DEBUG.exe | 15299072 | `bb6a1c6ec540e7d57d75797faf48930b3c413cb34e744666890e53ddc50b86e4` |

## Limiti e prossimi passi
Cross-compilazione e verifiche statiche eseguite su Linux. Non è stato eseguito il PE su Windows (Wine assente); nessuna certificazione operativa, test di avvio Windows, collaudo Android reale o burn-in Windows. Il test Go e race della Fase 9 sono evidenze pregresse, non rieseguiti in questa fase. Nessuna modifica ulteriore ai sorgenti di produzione. Il pacchetto di checkpoint contiene solo i due binari e il report: non sostituisce il futuro EXE_ONLY. In Fase 11 eseguire verifiche runtime disponibili e definire quelle ancora necessarie su Windows e Android; in Fase 12 aggiornare documenti, script di build/test se necessario, manifest e checksum, confezionare EXE_ONLY e SOURCE, mantenendo la disposizione r8.

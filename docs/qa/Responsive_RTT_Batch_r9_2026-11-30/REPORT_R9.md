# NOC Atlas v1.0.0 Stable Portable — Report tecnico r9

30/11/2026 • Candidata cumulativa delle Fasi 1–12. Compilazione Windows x64 realmente effettuata in Fase 10 e conservata senza ulteriori cambi al binario. Build applicativa 1.0.0-stable.

## Riferimenti e integrità
- SOURCE r8 originale: `a7d5201c25f457c0cbceaa5b9c906ce81f7006d6729de3b1724464e74488b71d`; EXE_ONLY r8 originale: `429ff63e07ee12cc93d596a7909ba83f1c7721c190a719d559a1beb277e4c9db`. Entrambi preservati.
- Originale SOURCE: CRC OK e 1065/1065 hash interni. 1066 file originali. 17 modifiche/aggiunte di codice/test del checkpoint Fase 9 verificate, 2 binari ricompilati corrispondenti al checkpoint Fase 10. Nessuna modifica produttiva Go. Fase 12 aggiunge soltanto documentazione, manifest e strumenti di build/packaging.
- GUI: `f2b98d1e377204690df88a4162854cd105674bd0c6b2dab9a3228b547bc1bdc9` (15299072 byte); debug: `bb6a1c6ec540e7d57d75797faf48930b3c413cb34e744666890e53ddc50b86e4` (solo SOURCE). Go 1.27.4; PE x64 GUI, VERSIONINFO 1.0.0.0, CGO=0. Compilazione ripetuta identica in Fase 10.

## Evidenze e copertura effettiva
| Ambito | Risultato | Ambiente / limite |
|---|---|---|
| Materiale visivo | 80 fotogrammi distribuiti in 3 video; 96 PNG RAR decodificabili, 48 univoci | Campionamento, non analisi frame per frame |
| Go | 180/180; vet Linux e Windows target; race 4/4 package | Linux; niente ICMP Windows nativo |
| Test intermittente | 50/50 dopo fix del solo fixture | Test dell'orologio, non motore |
| JavaScript | 18 file verificati sintatticamente; 15/15 script; 20 casi RTT e 12 batch | VM e codice reale isolato |
| GUI responsive | 15/15 scenari; 12/12 destinazioni/ICMP | Chromium offline con fixture, non Android reale |
| Renderer RTT | 12/12 scenari Canvas, conservazione picchi | Dati sintetici |
| Screenshot | 5 viewport dialog; 20 PNG batch + 1 manuale | Renderer reale, API simulate; possibili differenze resa mobile |
| Backend runtime | 26/26 asserzioni eseguibili; 8/8 test Go mirati | Linux HTTPS; 1 prova browser bloccata dall'ambiente |
| RAM | 590 monitor sintetici, 15h simulate, plateau 531000 punti e 231,3 MiB heap | Non working set Windows né burn-in reale |
| Sicurezza | Test HTTPS, sessioni, CSRF, path traversal/PNG; vet e race | Non audit indipendente o nuova scansione vulnerabilità |
| Cross-build | GUI+DEBUG; hash, risorse e assets verificati | Nessun avvio PE su Windows |

Non sommare conteggi di sottocasi e suite padre: si sovrappongono. I dettagli, i log e gli script sono nei rapporti delle singole fasi; gli script browser e runtime conservano i percorsi dell'ambiente originale e possono richiedere adeguamento per essere rieseguiti altrove. La CI storica non è stata eseguita in questa sessione. Il comando di build Windows aggiornato include tutti i 15 test JS, ma il CMD non è stato eseguito nativamente.

## Confronti misurati (fixture offline)
- Telefono 384×832: documento 2166→1268 px nella fase 5; grafico 366→391 px; tooltip 280×205→247×176 px. Sezione CSV fase 6: 464,5→195,8 px.
- Telefono 832×384: schede destinazione 558→748 px, grafico 257→276 px. Tablet: dimensioni grafico preservate, in verticale posizione circa 71 px più in basso; riepilogo CSV più alto per leggibilità. Desktop: geometrie misurate preservate.
- RTT: casi sintetici Anchorage 239 ms, Melbourne 306 ms stabili non classificati come anomalie; Denver 227→324 ms resta Critical. La baseline è per browser, non sincronizzata; alert server invariati. Non è un confronto operativo sui dati RAW originali.
- Batch: 12 configurazioni, riuso storico, stop e ripristino. Test backend Linux separato: salvataggio e download PNG byte per byte, rifiuto PNG non valido.

## Valutazione tecnica comparativa (voti indicativi su 10)
Voti qualitativi, non certificazione statistica. Basati sui difetti osservati nella r8, modifiche e prove disponibili; la r9 non è ancora collaudata sul campo.

| Ambito | r8 | r9 candidata | Motivazione |
|---|---:|---:|---|
| GUI smartphone/tablet | 6,5 | 8,5 | Overflow e spazi ridotti; Android reale aperto |
| Destinazioni e CSV | 6,5 | 9,0 | Contenimento e controlli nei fixture |
| Schede ICMP | 7,0 | 9,0 | Valori e unità leggibili |
| Grafico/RTT | 7,5 | 8,8 | Baseline e picchi testati; validazione reale aperta |
| Screenshot automatici | 8,0 | 9,0 | 12 varianti; coda e PNG testati |
| ICMP e WinMTR | 9,0 | 9,0* | Codice invariato, feedback r8 positivo; test Windows r9 aperto |
| RAM e risorse | 9,0 | 9,0* | Ottimizzazioni preservate, plateau sintetico; nuovo burn-in aperto |
| Sicurezza | 8,5 | 8,5* | Codice server invariato, test disponibili superati |
| Packaging e riproducibilità | 9,0 | 9,5 | Hash, build riproducibile, stessa struttura |
| Giudizio complessivo | 8,0 | 8,8 | Qualità candidata, non risultato di produzione |

* Valutazione di conservazione del codice/evidenza preesistente, non miglioramento o certificazione del comportamento runtime r9. Non assegnato un 10/10 perché restano prove indispensabili.

## Decisioni e limiti
Baseline congelata e locale al browser; scelta conservativa per non modificare gli alert e il server. Comandi batch sequenziali e Focus non dimensione batch. Resta aperto il blocco Chrome Android in verticale (possibile intermittenza), overlay di ritorno in alto eventualmente nativo del browser, resa PNG mobile, avvio Windows, ICMP/WinMTR reali, Tailscale e burn-in. I 367,8 MB dopo oltre 20 h sono osservazione utente sulla r8, non misura della r9. Non confondere le prove Chromium offline con Chrome/Samsung Internet nativi. Nessuna verifica indipendente della provenienza del tar Go; hash locale registrato nelle Fasi 9/10. Nessuna modifica motori, niente servizio Windows. Non sostituire la r8 operativa prima del collaudo. Nessun nuovo build necessario per il solo packaging.

## Riproduzione e file
- SOURCE contiene albero completo, entrambi gli EXE, changelog e documenti storici; non richiede applicazione manuale di patch. `BUILD_WINDOWS_X64.cmd` usa Go 1.27.4 e Node per test; oppure comandi in BUILD_INFO.txt per cross-build. `python scripts/package_portable_r9.py <nuova_cartella_fuori_SOURCE>` ricrea EXE_ONLY dal SOURCE; Python non serve per l'esecuzione portable. I file precedenti sono conservati, incluso il packager storico r7; usare quello r9.
- I manifest interni coprono tutti i file distribuiti esclusi il manifest stesso e la cartella dati runtime. SHA256SUMS esterno copre i due ZIP e i documenti consegnati. Vedi FILE_MODIFICATI_R9.csv per inventario delle differenze SOURCE, CHECKLIST_COLLAUDO.md per il gate operativo. Non includere dati utente nei pacchetti.

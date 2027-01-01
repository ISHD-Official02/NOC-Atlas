# Fase 2 — Invarianti e soglie (fissati il 31/12/2026 prima di modificare il SOURCE)

Baseline: build `engineering-audit-20261226`, EXE `c9eb5bacc767cf79f354a4489db76f6595947292eceaaff1f2077abe0eb83272`.

| ID | Invariante | Metodo | Tolleranza |
|---|---|---|---|
| INV-01 | Blocco renderer Atlas Signal Master e `style.css` | SHA-256 | Zero byte |
| INV-02 | Sent/Received/Loss cumulativi nella sessione, azzerati solo da reset, cambio host o riavvio previsti | Oracoli deterministici | Zero |
| INV-03 | Errori locali, sonde pendenti, annullate o mai inviate non sono Packet Loss | Oracoli | Zero |
| INV-04 | RTT nativo in millisecondi interi, nessun decimale inventato | Lettura codice e oracoli | Zero |
| INV-05 | Perdita di un hop intermedio non attribuita alla destinazione | Oracoli WinMTR | Zero |
| INV-06 | Frequenza delle sonde | Sonde inviate a pari durata e carico | Non inferiore del 2% |
| INV-07 | CPU backend a pari carico (380 e 533 destinazioni) | Mediana di 5 ripetizioni | Non oltre +10% o +1 punto, il maggiore |
| INV-08 | RAM massima a pari carico | Mediana di 5 ripetizioni | Non oltre +5% |
| INV-09 | Tempo di avvio a pari storico | Mediana di 5 ripetizioni | Non oltre +10% o +0,2 s, il maggiore |
| INV-10 | Tempi API mediani | Mediana di 5 ripetizioni | Non oltre +10% o +5 ms, il maggiore |
| INV-11 | Formati di configurazione e storico leggibili in entrambi i versi | Nuova → baseline → nuova | Zero perdite |
| INV-12 | Contratti API: nessun campo rimosso o cambiato di tipo | Confronto chiavi e tipi JSON | Solo aggiunte |
| INV-13 | HTTPS-only, autenticazione, limiti, loopback/LAN | Stesse prove della baseline | Zero |
| INV-14 | Struttura EXE_ONLY, nome EXE, versione 1.0.0-stable, portable, singola istanza | Confronto | Zero |
| INV-15 | Limiti approvati: WinMTR max 16, monitor e concorrenza configurabili | Lettura codice | Zero |
| INV-16 | Funzioni GUI, export e screenshot | 38 controlli in Chrome | Stesso esito |

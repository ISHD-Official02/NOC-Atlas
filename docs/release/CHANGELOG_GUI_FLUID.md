# Changelog — GUI Fluid (30 novembre 2026)
Versione ufficiale NOC Atlas v1.0.0 Stable Portable Windows x64. Base esclusiva r10.

- Eliminata la ricostruzione nascosta della pagina Destinazioni durante Live.
- Aggiornamento del dock responsive chiuso solo nel modello; costruzione della lista corrente al momento dell'apertura.
- Eliminato rendering del pannello legacy Android già invisibile in precise condizioni CSS r10 (esclusa modalità screenshot).
- Riconciliazione DOM per chiave nelle liste non virtualizzate e in Destinazioni: riuso nodi invariati, aggiornamento righe variate, ordine e selezioni preservati.
- Verifica degli ID selezionati tramite Set; chip stato motore senza cicli inutili di rimozione/aggiunta classi.
- Revisione cache aggiornata. 11 file di test modificati esclusivamente per stringa revisione.
- Renderer Atlas Signal Master, CSS, font, screenshot, cadenza Live e tutti i 71 sorgenti Go invariati. Nessun restyling o nuovo motore.
- Ricompilato Windows GUI + debug con Go 1.27.4, seconda compilazione GUI identica. Report, benchmark e prove allegate. Candidata da collaudare su dispositivi reali; r10 resta riferimento fino ad approvazione.

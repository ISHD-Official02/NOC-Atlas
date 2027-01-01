# TARGET INVENTORY VISIBILITY REPORT v8.1.3

## Concetti separati

- **Totali**: target presenti nel database/config.
- **Abilitati**: target attivi per il monitoraggio.
- **Schedulati**: target abilitati e inseriti nel ciclo scheduler.
- **Visibili**: target mostrati dopo filtri UI.
- **Nascosti da filtri**: totali meno visibili.
- **Renderizzati**: card attualmente montate dalla UI/virtualizzazione.

## Fix UI

La pagina Destinazioni non mostra più solo `241 destinazioni visibili`, ma un riepilogo tipo:

`241 visibili su 321 totali · 321 abilitate · 321 schedulate · 80 nascoste da filtri`

Se nessun filtro è attivo, il risultato atteso per un import completo è:

`321 visibili su 321 totali`.

## Filtri

Sono evidenziati ricerca, stato e gruppo. Il pulsante `Mostra tutto` azzera i filtri senza modificare monitor, dati RAW o storico.

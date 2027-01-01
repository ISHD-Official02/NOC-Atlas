# LONG NAME LAYOUT REPORT v8.1.3

## Obiettivo

Evitare overlap e tagli brutali con destinazioni lunghe nella vista Monitor/Latenze Live e negli screenshot.

## Fix Hero Monitor

- Nome completo preservato come titolo principale.
- Breadcrumb dedicato `.latency-hero-breadcrumb` sopra al titolo.
- Metadata/host/provider separati dal titolo.
- Badge stato/latenza isolato in colonna separata.
- Wrapping controllato con `overflow-wrap:anywhere`.
- Line clamp a 2 righe in vista normale, 3 righe in screenshot-mode.

## Fix pannello destro

- Nomi lunghi nella lista monitor mantengono massimo 2 righe.
- Host/IP rimane visibile come sottotitolo.
- Tooltip `title` conserva il nome completo.

## Fix mobile/screenshot

- Layout a singola colonna sotto 1080px.
- Badge latenza spostato sotto il titolo quando lo spazio è ridotto.
- In screenshot-mode viene privilegiata la leggibilità sul clamp aggressivo.

# NOC Atlas v1.0.0 Stable Portable — Fase 4
## Correzione del percorso di scrolling Android — checkpoint sorgente, NON release

### Base e perimetro
- SOURCE r8 originale: `a7d5201c25f457c0cbceaa5b9c906ce81f7006d6729de3b1724464e74488b71d`.
- SHA-256 interni originali: 1.065/1.065 verificati (exit 0), dopo il lavoro.
- Modifiche su copia separata. Nessun Go, motore ICMP, WinMTR, RAM, API, algoritmo di rendering, screenshot o EXE modificato. La resa grafica sui dispositivi può cambiare per via del contenimento della pagina.
- Versione visibile invariata: 1.0.0 Stable. Il suffisso r9-scrollfix è solo una revisione interna delle risorse web. Nessuna compilazione o nuova build operativa.

### Intervento reale
1. `web/app.js`: su Android, `mobileViewportMetrics` privilegia `document.documentElement.clientWidth` rispetto a `innerWidth` per evitare che un documento in overflow alteri la classificazione responsive. Restano orientamento da schermo e gestione separata del visual viewport.
2. `web/app.js`: disattiva esplicitamente le classi v1097/v1098 e introduce `android-document-scroll-r9` per gli Android classificati come smartphone/tablet. Mantiene `android-native-horizontal-scroll-v1096` per le tabelle.
3. `web/style.css`: rimossi i due blocchi conflittuali v1097/v1098 e le larghezze sintetiche 760/1180 px. Un solo owner verticale, il documento. Root X non scorre visibilmente; shell/main/view con altezza naturale e overflow visibile per consegnare lo scroll al documento. Main phone a 100%, main tablet a larghezza naturale del grid track, senza alterare la sidebar. I contenitori delle tabelle mantengono overflow-x auto e policy touch pan-x/pan-y/pinch-zoom. La larghezza reale della tabella WinMTR (1360 px) resta invariata. Regole nuove escluse dal clone screenshot; nessun nuovo gestore JS touch/pointer o drag.
4. `web/index.html`, `web/app.js`, `web/sw.js`: nuova chiave cache coerente per CSS, JS e service worker, senza modificare la versione applicativa o la logica di autenticazione.
5. Test: aggiornato il test di scrolling, che prima imponeva le larghezze artificiali; gli altri test modificati solo per la chiave cache.

### Verifiche eseguite
- `node --check` per tutti i 17 JS in web/: PASS.
- 13/13 script di regressione JavaScript: PASS (log allegato nel checkpoint).
- Test VM del codice reale di classificazione: 6 scenari PASS: Chrome phone verticale con innerWidth gonfiato; Chrome phone landscape con innerWidth gonfiato; Samsung UA verticale; tablet verticale; tablet landscape; desktop. È una simulazione dei dati viewport e UA, non un test di navigazione Android.
- Parsing delle 6 nuove regole CSS e delle relative dichiarazioni con tinycss2: PASS. Non prova la correttezza della cascata su un browser reale.
- Confronto byte-per-byte tramite SHA-256: modifiche circoscritte ai 14 file elencati sotto; nessun file originale modificato e nessun nuovo file nel progetto di lavoro.
- Tentativo di collaudo con Chromium 144.0.7559.96 e Playwright, apertura di localhost e 127.0.0.1: entrambi bloccati da `net::ERR_BLOCKED_BY_ADMINISTRATOR`. Non aggirato il blocco. Nessun test di touch, scrolling o click in browser completato; nessun dato runtime dopo la correzione.

### Limiti e accettazione
Il conflitto statico delle larghezze e dei proprietari dello scroll è stato corretto. La causa esatta del blocco completo/intermittente su Chrome Android non è stata riprodotta, pertanto non può essere dichiarata risolta. La soppressione del pan globale può rendere visibili tagli di contenuti ancora troppo larghi: la fase 5/6 deve correggerli nel layout, non mascherarli. I test su Chrome e Samsung Internet reali in verticale/orizzontale, rotazione, tastiera, navigazione, WinMTR X scroll, Focus, screenshot e desktop sono obbligatori prima della promozione della build. Non eseguiti nuovi test Go, Windows, memoria o di esportazione effettiva. Nessun punteggio tecnico definitivo assegnato.

### File modificati
- `web/app.js`
- `web/index.html`
- `web/stable_v100_android_xscroll_test.js`
- `web/stable_v100_auth_transport_test.js`
- `web/stable_v100_batch_delete_test.js`
- `web/stable_v100_bulk_android_layout_test.js`
- `web/stable_v100_bulk_screenshot_test.js`
- `web/stable_v100_phone_compact_qa_test.js`
- `web/stable_v100_premium_dock_fix_test.js`
- `web/stable_v100_scale1000_profile_test.js`
- `web/stable_v100_scale2000_profile_test.js`
- `web/stable_v100_unified_tablet_qa_test.js`
- `web/style.css`
- `web/sw.js`

### Prossimo passo
Fase 5: perfezionamento mirato del layout responsive con particolare attenzione a spazi, navigazione e proporzioni; fase 6: destinazioni, CSV e schede ICMP. Una sola build completa dopo tutte le verifiche.

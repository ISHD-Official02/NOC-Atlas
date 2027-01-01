# NOC Atlas v1.0.0 Stable Portable Windows x64 — r7 HoverFix

## Scope
Two interventions only: (1) tooltip binding on operational dashboard, (2) clean portable folder. Public version unchanged. No change to ICMP/WinMTR, measurements, configuration formats, chart drawing algorithm, palette, CSS, scale or other functionality. Go 1.27.4 unchanged.

## Root cause and fix
R6 registered the Canvas pointer events only at the end of the legacy drawing function (`attachChartTooltip`), which Atlas Signal no longer invoked. Earlier tests manually registered them. R7 registers listeners in `wire()` at normal initialization and `drawHistoryCharts()` after the Signal renderer; registration is idempotent. Mouse events, pen hover and mouse fallback are supported; switching out of Monitor closes the overlay. Existing tooltip formatting and no-animation CSS are unchanged. Cache revision bumped in index, app registration and service worker; static test expected cache token updated only.

## Evidence
- R6 actual packaged source: missing registration; normal mouse movement did NOT show tooltip. R7: present. Both cases used the frontend resources served by separate Go Linux test instances over HTTPS, identical seeded history (2,880 synthetic points). Chromium direct local URL navigation was blocked by the environment; HTML/CSS/JS loaded from actual HTTPS server and API calls bridged to it with a local authenticated session. Browser UI initialization/renderer code unchanged in this test, no manual tooltip attachment.
- Canvas pixel data hash (same for both): `a11ce672d196e97263337eec4f6bdd37e65c5ab45456605693994a333cdc119c` (SHA-256 of canvas data URL). All six KPI texts identical.
- R7 tooltip content: Bucket: 28/11/2026, 07:14:00 → 28/11/2026, 07:18:00; Campioni: 8 (8 validi); Media bucket: 35,62 ms; Min/Max bucket: 28,99 ms / 39,86 ms; Ultimo valido bucket: 35,8 ms; Packet Loss RAW: 0,0%; Timestamp max: 28/11/2026, 07:16:30; Ora ultimo valido: 28/11/2026, 07:17:30; SentICMP/RecvICMP: 8 / 8; Jitter medio: N/D.
- R7: pointer moves, no CSS transitions or animations, no redraw between identical samples. Actual loopback monitoring on Linux advanced the graph with tooltip visible and complete; 8 standard intervals and Focus passed. This is not a Windows native engine validation.
- Go test ./...: PASS (four packages). Existing JS scripts: 13 PASS.
- Additional simulated-browser matrix: 80/80 PASS (actual mouse events, all eight ranges, two themes, five viewports); Live interaction 5/5 PASS (no manual attachment). See matrix.log and definitive_live.log.
- Windows x64 PE32+ GUI compiled twice, binary identical; no Windows native execution or CMD execution available.
- EXE SHA256: `80570f5d568af96dbe17366322a6f2de60461433452de9392d56b5dec9ed5504`; r6 EXE SHA256: `db5bbc9ac08f22ff51a446cf18b5d756dc90c3115ecaa38a9bd42a4b0e656618`. All five embedded frontend files verified; CSS unchanged.

## Portable layout
All 65 prior file entries accounted for (64 retained/mapped and manifest regenerated). The documents remain byte-identical except current metadata/changelog. Two launchers and executable remain in root. Seven utility CMDs in tools resolve the EXE/data/checksum root one directory above; LAN launcher calls relocated firewall utility. No personal data in release; data directory is empty. Source contains deterministic package mapping and Python packaging helper (not a runtime dependency). Windows CMD/UAC/firewall behavior checked statically, not executed.

## Limits
Not a claim of full regression-free Windows release. Native Windows tooltip, firewall/launcher, service-worker upgrade in a normal browser origin, and devices other than emulated Chromium require local validation. All other limitations from r6 remain, because out of scope. Use a copy of the previous data for initial testing.

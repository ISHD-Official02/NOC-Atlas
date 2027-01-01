# NOC Material Pro v6.0.4 Bug/Screenshot Audit

## OK
- main.main exists
- all critical views exist: about, alerts, dashboard, destinations, events, latency, mtr, nocwall, reports, settings, status
- view-dashboard is inside main.main
- view-latency is inside main.main
- view-status is inside main.main
- view-nocwall is inside main.main
- view-events is inside main.main
- view-destinations is inside main.main
- view-mtr is inside main.main
- view-alerts is inside main.main
- view-reports is inside main.main
- view-settings is inside main.main
- view-about is inside main.main
- no duplicate HTML ids
- all critical element IDs exist
- all data-view links point to existing views
- static view about has visible text/content
- static view events has visible text/content
- static view mtr has visible text/content
- static view nocwall has visible text/content
- static view reports has visible text/content
- static view settings has visible text/content
- frontend navigation audit guard present
- frontend empty-view fallback guard present
- router titles/subtitles centralized
- frontend version is v6.0.4
- style.css cache buster updated
- app.js cache buster updated
- WinMTR CSS remains scoped under #view-mtr
- WinMTR scoped CSS has enough dedicated rules
- i18n it.json is valid JSON
- i18n en.json is valid JSON
- endpoint present: /connect
- endpoint present: /api/dashboard/access
- endpoint present: /api/latency/summary
- endpoint present: /api/mtr/status
- endpoint present: /api/settings
- endpoint present: /api/nocwall
- endpoint present: /api/app/info
- endpoint present: /api/incidents
- frontend assets served with no-store/no-cache headers
- backend core Version is v6.0.4
- script present: START_NORMAL.cmd
- script present: START_DEBUG_CONSOLE.cmd
- script present: AVVIA_LAN_PLUG_PLAY.cmd
- script present: ABILITA_ACCESSO_LAN_FIREWALL.cmd
- script present: TEST_LAN_CONNECTIVITY.cmd
- script present: RESET_DASHBOARD_ACCESS.cmd
- script present: RESET_SAFE_MODE.cmd
- script present: VERIFY_SHA256.cmd

## Warnings
- None

## Failures
- None

Final result: PASS

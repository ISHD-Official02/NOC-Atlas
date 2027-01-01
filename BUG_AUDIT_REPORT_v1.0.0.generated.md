# NOC Atlas v1.0.0 Stable Release/Source Audit

Historical script filename retained for compatibility; checks target 1.0.0-stable.

## OK
- required file present: VERSION.txt
- required file present: internal/core/app.go
- required file present: internal/server/router.go
- required file present: web/index.html
- required file present: web/app.js
- required file present: web/style.css
- required file present: web/sw.js
- required file present: web/stable_v100_graph_test.js
- required file present: web/stable_v100_auth_transport_test.js
- VERSION.txt is 1.0.0-stable
- backend core version is 1.0.0-stable
- frontend version is 1.0.0-stable
- service-worker cache is versioned 1.0.0-stable
- style.css cache buster matches stable version
- app.js cache buster matches stable version
- no duplicate HTML ids
- all stable critical views remain present
- all data-view navigation targets resolve
- WinMTR scoped CSS remains present
- Android responsive rules remain present
- i18n/it.json is valid JSON
- i18n/en.json is valid JSON
- critical API families remain present
- API surface remains broad (122 literal /api paths, expected >=120)
- exact-origin canonicalization
- Fetch Metadata boundary
- Origin null rejection
- CSRF security event
- HttpOnly session cookie
- SameSite Lax session cookie
- one-time bootstrap state
- bootstrap endpoint
- dashboard PBKDF2 iteration count remains 210000
- dashboard password PBKDF2-SHA256 storage remains present
- LAN/remote administration scripts are preserved
- private-LAN firewall helper remains subnet-scoped
- LAN production launcher still starts NOCAtlas.exe
- Windows deterministic build remains pinned to Go 1.27.1
- graph regression test remains wired into Windows build
- auth transport regression test remains wired into Windows build
- release build does not request stripped -s -w linker flags
- CSP script-src no longer needs unsafe-inline
- CSP style-src no longer needs unsafe-inline

## Warnings
- None

## Failures
- None

Final result: PASS

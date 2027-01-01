# NOC Atlas v1.0.0 Stable - Repository Guide

This file distinguishes the **active Stable source** from the large historical audit archive
without deleting or rewriting the development history.

## Active source and runtime files

- `main.go` - application bootstrap and HTTP listener startup.
- `internal/core/` - monitoring state, scheduler, history, persistence and application logic.
  The current Stable includes `stop_generation_v100_test.go` for the post-stop in-flight result boundary and `id_ownership_v100_test.go` for server-owned Monitor/WinMTR identifiers.
- `internal/network/` - ICMP / ICMPv6 and platform-specific network operations.
- `internal/server/` - HTTP API, authentication and dashboard server.
- `web/` - embedded frontend, translations, service worker, local QR dependency and stable frontend regression scripts including `stable_v100_auth_transport_test.js`.
- `versioninfo_windows_amd64.syso` - Windows PE metadata/resources.
- `NOCAtlas.exe` / `NOCAtlas_DEBUG.exe` - bundled Windows x64 binaries.

## Stable operational files

- `README.txt`
- `README_STABLE.txt`
- `VERSION.txt`
- `BUILD_INFO.txt`
- `docs\release\STABLE_RELEASE_VERIFICATION.txt`
- `SHA256SUMS.txt`
- `AVVIA_LOCALE.cmd`
- `AVVIA_LAN_PRODUZIONE.cmd`
- `CONFIGURA_FIREWALL_PRIVATO.cmd`
- `docs\security\NOTE_SICUREZZA_LAN_VPN.txt`

## Public repository / maintenance files

- `LICENSE`
- `SECURITY.md`
- `CONTRIBUTING.md`
- `.gitignore`
- `.github/workflows/ci.yml`
- `BUILD_WINDOWS_X64.cmd`
- `TOOLCHAIN_POLICY.md`
- `THIRD_PARTY_LICENSES.txt`
- `docs\maintenance\MAINTENANCE_AUDIT_2026-09-07.txt`
- `docs\maintenance\MAINTENANCE_AUDIT_2026-09-08.txt`
- `docs\release\FINAL_CLOSURE_AUDIT_2026-09-08.txt` - consolidated Final Closure / Go 1.27.1 acceptance record.
- `docs\security\CSRF_SESSION_CLOSURE_AUDIT_2026-09-10.txt` - current same-origin/session/method/build-policy closure record.

## Historical material

The many `BUILD_AUDIT_*`, `BUILD_INFO_*`, `CHANGELOG_*`, Android/browser test notes,
`docs/` material and `reports/archive_root/` files are retained for traceability. They may
refer to the former product name **NOC Material Pro Network Suite**, old build numbers, or
older Go toolchains. Those references are historical and do not override the current
runtime identity `NOC Atlas v1.0.0 Stable`.

The root `.gitignore` intentionally excludes generated `*.exe` files from normal Git tracking;
Windows binaries should be attached to a verified release/package rather than accidentally committed
as build artifacts. The copies present in this maintenance Source ZIP are the current v1.0.0-stable maintenance
binaries rebuilt from the included corrected source. Their hashes are recorded in SHA256SUMS.txt
and docs\release\STABLE_RELEASE_VERIFICATION.txt.

No historical document was removed as part of the 2026-09-07 / 2026-09-08 maintenance hardening.


Current public GUI build policy: NON-STRIPPED Go binary (`-H=windowsgui` only; no `-s/-w`).

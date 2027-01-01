# Toolchain Policy - NOC Atlas v1.0.0 Stable

## Build corrente: Go 1.27.5 - Fase 2, candidata 31/12/2026

- Compilatore: Go 1.27.5 linux/amd64, destinazione windows/amd64, `CGO_ENABLED=0`, invariato rispetto al 26/12/2026.
- Archivio Go SHA-256: `174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91`
- `NOCAtlas.exe`: `5b45aad647372e48cc39209239051e543ddcc2306fdc82590ce0f06df69847af`
- `NOCAtlas_DEBUG.exe`: `c19bb0fa32f166b9efc4ab07ad686c5118eb63d141a22a7beeb4f2e37e3e61c6`
- `go.mod` resta `go 1.27.1` come requisito minimo. Versione applicativa invariata.

## Storico: Go 1.27.5 - build del 26/12/2026

- Compilatore: Go 1.27.5 linux/amd64, destinazione windows/amd64, `CGO_ENABLED=0`. Script di build e CI richiedono 1.27.5.
- Archivio Go SHA-256: `174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91` (uguale a quello pubblicato su go.dev).
- `NOCAtlas.exe`: `c9eb5bacc767cf79f354a4489db76f6595947292eceaaff1f2077abe0eb83272`
- `NOCAtlas_DEBUG.exe`: `cb0ca5e259ac3dd993814cc549c98b56170c92ae50a27ccf126d270a63b8f99f`
- `go.mod` resta `go 1.27.1` come requisito minimo. Versione applicativa invariata.

Le sezioni seguenti sono storiche.

## Storico: sicurezza Go 1.27.4 - candidata 23/10/2026

NOC ATLAS v1.0.0 STABLE - SECURITY TOOLCHAIN REFRESH 2026-10-23
---
STATO DEL PACCHETTO: CANDIDATA DI TEST (non convalidata su Windows nativo).
Versione applicativa invariata: 1.0.0-stable / v1.0.0 Stable.
Compiler reale: Go 1.27.4 linux/amd64, target Windows/amd64, CGO_ENABLED=0.
Go ufficiale SHA-256 (linux/amd64): 65efbc80fdc1fa2cd2631cad5b481777a68e8725f34e89f50fc6ac714e379b40
GUI NOCAtlas.exe SHA-256: 40e3b7c671c7ad4e99a537f3b2314a2cd9717e67d1c74993dcda3c2b31b3756c
DEBUG NOCAtlas_DEBUG.exe SHA-256: 02651adda300e1d2a3bb0d4cea7fc8ec4c90560e55f185c6991a924347d4ecc4 (solo Source)
Build: go build -buildvcs=false -trimpath -ldflags="-H=windowsgui" -o NOCAtlas.exe .
DEBUG: go build -buildvcs=false -trimpath -o NOCAtlas_DEBUG.exe .
Entrambe le build sono risultate identiche in due compilazioni indipendenti.
Nessuna modifica ai file Go applicativi, alla UI HTML/CSS/JS, ai launcher operativi,
ai motori ICMP/WinMTR o ai dati e percorsi di produzione.
Adattati SOLTANTO i riferimenti operativi del compilatore in build script, CI e check script,
oltre alla documentazione tecnica di questo refresh. go.mod rimane go 1.27.1 come requisito minimo
del codice; la build di sicurezza richiede esplicitamente Go 1.27.4 tramite script/CI.
Il codice non include Windows Native Service. Modalita Portable soltanto.
Non sono stati aggiunti CSV, target preconfigurati, servizi o strumenti di telemetria.
Sicurezza libreria standard: correttivi Go 1.27.2/1.27.4 integrati nella compilazione;
vulnerabilita applicative indipendenti non possono essere dichiarate tutte risolte.
Validazioni: Go vet/test/race (Linux), Go vet cross-Windows, regressioni JS;
Windows 10, ICMP nativo, LAN, Tailscale, Android e burn-in 72 ore da testare realmente.
AVVERTENZA: NON sovrascrivere i dati esistenti. Testare in cartella isolata;
conservare sempre EXE + Source originali del 25/09/2026 per il rollback.
LICENZA: NOC Atlas adotta la GNU GPL versione 3 (GPL-3.0-only);
i componenti di terze parti conservano le rispettive licenze (THIRD_PARTY_LICENSES.txt).
Le sezioni riportate dopo questo avviso descrivono il percorso storico fino al 25/09/2026
e possono contenere hash/versioni riferiti a release precedenti, non al binario corrente.
---


## Documentazione storica conservata

# Toolchain Policy - NOC Atlas v1.0.0 Stable

The NOC Atlas application version remains **`1.0.0-stable`**. The compiler/toolchain
version is independent from the application version.

## Storico: Final Closure Go 1.27.1 (25/09/2026)

The Windows x64 binaries bundled with this package were rebuilt from the included source
using **Go 1.27.1 linux/amd64** with **CGO disabled** for the Windows target.

The supplied official toolchain archive was verified before extraction:

- archive: `go1.27.1.linux-amd64.tar.gz`
- SHA-256: `63d339f0da5ab53635a56f2490a7984dfe12dfcff22ad749f63edaf590168445`
- effective toolchain: `go version go1.27.1 linux/amd64`

The module baseline is now explicitly:

`go 1.27.1`

in `go.mod`. Older historical audit files may legitimately mention Go 1.23.2 because
they describe earlier maintenance builds; they do not describe the current bundled binaries.

## Hash storici della Final Closure Go 1.27.1

- `NOCAtlas.exe`: `13c7722c4febf912aa15b23eb227406a01001dea82891ecfd7b49203d8d7819d`
- `NOCAtlas_DEBUG.exe`: `2c6a0daa5f1877b59b962637e8f55916a777386cfa83ee4c85823e1cf2fe729b`

`go version -m` on both current binaries reports `go1.27.1`, `GOOS=windows`,
`GOARCH=amd64`, `CGO_ENABLED=0` and `-trimpath=true`.

Two independent rebuilds using the same source/toolchain/flags produced byte-for-byte
identical GUI and DEBUG executables.

## Required Stable validation discipline

Before replacing the bundled binaries while keeping `1.0.0-stable`, run at least:

- exact toolchain version/hash verification;
- `gofmt` verification;
- `go vet ./...`;
- `go test -count=1 ./...`;
- shuffled tests;
- `go test -race` on supported packages/host;
- dedicated Stop Generation Safety, CSV, ID lifecycle/import, rate-limit and auth/session stress tests;
- JavaScript syntax checks plus stable graph/auth regressions;
- Windows amd64 GUI and DEBUG builds;
- `go version -m` verification on the produced executables;
- independent second rebuild and byte-for-byte comparison;
- checksum/manifest regeneration and package-integrity verification;
- native Windows 10/11 runtime/network validation before a public production claim.

Nella baseline del 25/09/2026 lo script Windows e la CI richiedevano Go 1.27.1.
La candidata del 23/10/2026 li aggiorna entrambi a Go 1.27.4, mantenendo
la versione applicativa 1.0.0-stable. I test Windows reali restano da eseguire.

## Stable build command discipline

GUI:

`go build -trimpath -ldflags="-H=windowsgui" -o NOCAtlas.exe .`

DEBUG console:

`go build -trimpath -o NOCAtlas_DEBUG.exe .`

The public GUI and DEBUG builds intentionally retain Go symbols/debug metadata. The GUI keeps only
`-H=windowsgui` to select the Windows GUI subsystem and deliberately does **not** use `-s/-w`, packers,
UPX or obfuscation. This matches the AV-friendly public packaging policy. Toolchain maintenance does
**not** change the NOC Atlas application version.


## Security & Determinism Closure rebuild

The same application version `1.0.0-stable` was rebuilt after the final bootstrap/import hardening.
The compiler remains the verified official Go 1.27.1 toolchain; no version bump was made.

- `NOCAtlas.exe`: `13c7722c4febf912aa15b23eb227406a01001dea82891ecfd7b49203d8d7819d`
- `NOCAtlas_DEBUG.exe`: `2c6a0daa5f1877b59b962637e8f55916a777386cfa83ee4c85823e1cf2fe729b`
- `AVVIA_LAN_PRODUZIONE.cmd` known-good: `f62a0289921c7f260c7a94336899326fc03c9f1ea7e64258cd3c832118edd7f3`

Two independent Windows amd64 builds produced byte-for-byte identical binaries.


## CSRF & Session Closure - 2026-09-10

Application version remains **`1.0.0-stable`**.

- Unsafe browser API requests are accepted only from the exact NOC Atlas origin. Requests marked
  `same-site` but not `same-origin`, cross-site requests, `Origin: null`, malformed origins and
  cross-origin Referer fallbacks are rejected with HTTP 403.
- Native/local clients that legitimately omit browser Origin/Fetch Metadata remain supported.
- API method policy is centralized: write routes are POST-only, explicitly hybrid state routes are
  GET/POST, and informational routes are GET-only. Method violations return HTTP 405 + `Allow`.
- Changing dashboard credentials or access/session security settings invalidates every pre-existing
  session and rotates the authenticated admin caller to a new random HttpOnly session.
- Public GUI build policy is now explicitly non-stripped: no `-s/-w`.
- CI adds pinned `golang.org/x/vuln/cmd/govulncheck@v1.8.0` scans.

Current hashes:
- `NOCAtlas.exe`: `13c7722c4febf912aa15b23eb227406a01001dea82891ecfd7b49203d8d7819d`
- `NOCAtlas_DEBUG.exe`: `2c6a0daa5f1877b59b962637e8f55916a777386cfa83ee4c85823e1cf2fe729b`
- known-good `AVVIA_LAN_PRODUZIONE.cmd`: `f62a0289921c7f260c7a94336899326fc03c9f1ea7e64258cd3c832118edd7f3`

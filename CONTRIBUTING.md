# Contributing to NOC Atlas

NOC Atlas v1.0.0 Stable is a stability-first baseline. Bug reports, reproducible
test cases and technical reviews are welcome. GPL-compatible contributions may
be submitted, but merging requires maintainer review and approval.
Contributors must have the rights to license their contributions under
GPL-3.0-only. Submitting a patch does not guarantee its acceptance.

## Before an approved source-code change

1. Keep the runtime version `1.0.0-stable` unless a version change is explicitly approved.
2. Run `gofmt` on changed Go files.
3. Run `go vet ./...`.
4. Run `go test ./...`.
5. Run `go test -shuffle=on -count=1 ./...`.
6. Run the JavaScript syntax checks for `web/app.js` and `web/sw.js`.
7. Run `node web/stable_v100_graph_test.js`.
8. For concurrency-sensitive changes, run `go test -race ./...` on a supported host.
9. For Windows networking changes, perform a real Windows 10/11 test in addition to
   cross-compilation because ICMP uses Windows APIs.
10. For frontend/mobile changes, test desktop plus Android portrait, landscape and rotation
    on the supported browser set.

## Change discipline

- Preserve backward compatibility with the legacy data directory `NOCMaterialProSuite`.
- Preserve the internal Go module identifier unless a migration plan is explicitly approved.
- Do not convert DNS errors, local ICMP errors, scheduler skips, cancellation, or unsupported
  operations into remote packet loss.
- Do not commit real runtime data, secrets, tokens, password material or private logs.
- Update third-party notices whenever a bundled dependency is added, replaced or modified.
- Explain why a change is necessary and which regression tests prove it is safe.
- Avoid broad refactors of working ICMP, Packet Loss RAW, scheduler, WinMTR, history,
  LAN security, or Android/browser behavior without a demonstrated requirement.

## Licensing

NOC Atlas is licensed under GNU GPL version 3 only (GPL-3.0-only).
See LICENSE and COPYING. Third-party components retain their own licenses.
See THIRD_PARTY_LICENSES.txt.
The maintainer decides which changes are merged into the official project.
Independent forks and redistribution remain permitted under GNU GPL v3.

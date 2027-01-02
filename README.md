<p align="center">
  <img src="web/icons/noc-512.svg" width="104" alt="NOC Atlas logo">
</p>

<h1 align="center">NOC Atlas</h1>

<p align="center">
  <strong>Network Monitoring · ICMP Diagnostics · WinMTR · Real-Time Observability</strong>
</p>

<p align="center">
  A portable, open-source network monitoring and diagnostics platform for Windows.<br>
  Measure connectivity, understand packet loss, inspect network paths, and explore historical performance in one HTTPS dashboard.
</p>

<p align="center">
  <a href="https://github.com/ISHD-Official02/NOC-Atlas/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/ISHD-Official02/NOC-Atlas"></a>
  <img alt="Windows x64" src="https://img.shields.io/badge/platform-Windows%20x64-2563eb">
  <img alt="Go 1.27.5" src="https://img.shields.io/badge/built%20with-Go%201.27.5-00ADD8">
  <a href="LICENSE"><img alt="License GPL-3.0-only" src="https://img.shields.io/badge/license-GPL--3.0--only-16a34a"></a>
</p>

<p align="center">
  <a href="https://github.com/ISHD-Official02/NOC-Atlas/releases/latest"><strong>Download NOC Atlas</strong></a>
  &nbsp;·&nbsp;
  <a href="#quick-start">Quick start</a>
  &nbsp;·&nbsp;
  <a href="#features">Features</a>
  &nbsp;·&nbsp;
  <a href="#architecture">Architecture</a>
  &nbsp;·&nbsp;
  <a href="#documentation">Documentation</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/ISHD-Official02/NOC-Atlas/issues/new">Report a bug</a>
</p>

---

## Overview

**NOC Atlas** is an independent network observability application, developed and maintained by **ISHD Official**. It combines native Go-based monitoring engines with a responsive HTML, CSS and JavaScript interface served over HTTPS.

Designed for connectivity analysis and ongoing diagnostics, it provides continuous **ICMP IPv4/IPv6 monitoring**, **multi-target WinMTR-style route analysis**, the interactive **Atlas Signal Master** chart, persistent monitoring history, incident reporting, and local screenshot/export tools.

NOC Atlas is **portable**: no traditional installer, mandatory cloud account, or Windows service is required. The Windows application hosts its dashboard locally; authenticated access over a LAN or private VPN can be configured when needed.

### Interface preview

**NOC Command Center — Deep Blue (January 2027)**

![NOC Atlas v1.0.0 dashboard with live network health, monitored targets and incidents](docs/noc-atlas-2027-dashboard.png)

*Main dashboard — current NOC Atlas interface, captured during a live monitoring session.*

<details>
<summary><strong>View three more screenshots — Atlas Signal Master, WinMTR and Destinations</strong></summary>

#### Atlas Signal Master · Live Monitor

![NOC Atlas Atlas Signal Master showing live RTT, jitter, packet loss and historical latency chart](docs/noc-atlas-2027-live-monitor.png)

*Live Monitor — interactive latency graph with per-target measurements and monitoring controls.*

#### WinMTR multi-target diagnostics

![NOC Atlas WinMTR multi-target route analysis with hop-by-hop RTT and packet loss](docs/noc-atlas-2027-winmtr.png)

*WinMTR — multiple diagnostic targets, hop statistics and end-to-end route health.*

#### Destination management

![NOC Atlas destination management with searchable monitor list, filters and bulk operations](docs/noc-atlas-2027-destinations.png)

*Destinations — monitoring inventory, selection tools, import/export and target management.*

</details>

## Features

NOC Atlas combines continuous network monitoring, route diagnostics, historical analysis and a browser-based command center. Select a category below to see the full feature set.

| Capability | At a glance |
| --- | --- |
| **ICMP IPv4 / IPv6** | Multi-destination monitoring, native Windows RTT, jitter, loss and availability |
| **WinMTR** | Multi-target hop-by-hop diagnostics, route health and end-to-end measurements |
| **Atlas Signal Master** | Live and historical Canvas charts, hover, adaptive scale, peaks and event markers |
| **Operations dashboard** | Network health, destinations, scheduler, incidents and actionable summaries |
| **History and reporting** | Local storage, incident timeline, configurable retention and data exports |
| **Screenshot tools** | Full-view PNG captures and multi-target automated screenshot combinations |
| **Performance** | Tunable concurrency, Reliability Mode and Large Scale performance profiles |
| **Security and access** | HTTPS, local/LAN/private VPN access, user roles and portable operation |

<details>
<summary><strong>Architecture and technologies</strong></summary>

- **Go 1.27.5** build toolchain for the Windows x64 backend, monitoring engines and portable executable.
- **HTML5, CSS3 and JavaScript** for the embedded browser-based interface.
- **HTML Canvas** for latency graphs, WinMTR charts and operational visualizations.
- **Local application API over HTTPS** for communication between the frontend and backend.
- **Windows IP Helper API** (`IcmpSendEcho` / `Icmp6SendEcho2`) for native ICMP measurements and RTT values.
- **CMD and PowerShell** for optional launch, diagnostics, firewall and maintenance helpers.
- **JSON and JSONL** for settings and incremental historical-data storage; **CSV** and other supported formats for import/export.
- **Portable EXE_ONLY** and separate complete **SOURCE** distribution, under **GPL-3.0-only**.

</details>

<details>
<summary><strong>ICMP monitoring — IPv4 and IPv6</strong></summary>

- Continuous monitoring of multiple destinations, including large collections of IPv4/IPv6 hosts.
- Automatic, IPv4-only or IPv6-only address-family selection.
- Windows-native RTT readings without adding artificial scheduling-time compensation.
- Current, minimum, maximum and average latency; jitter, packet loss, uptime and availability.
- Sent, received, lost and timed-out probe counters, with historical statistics where samples exist.
- **RAW packet-loss accounting:** distinguish transmitted probes from DNS errors, local failures, cancellations and unsent scheduler samples.
- Preserve real small nonzero loss percentages; distinguish missing data from measured zero.
- Configurable probe intervals, timeouts, packet sizes, latency and loss thresholds.
- Per-target naming, groups, tags and notes; search, filtering, sorting and duplicate management.
- Individual, group and global monitoring actions, including start, stop and suspension controls.
- Incident and recovery tracking, without treating deliberate monitoring pauses as network outages.

</details>

<details>
<summary><strong>WinMTR — multi-target route diagnostics</strong></summary>

- IPv4/IPv6 path diagnostics for multiple independent destinations.
- **1–16 requested simultaneous sessions**, subject to effective runtime and profile limits.
- Per-hop IP/hostname identification where available; optional DNS resolution.
- Sent/received counters, loss percentages, last/minimum/average/maximum RTT and jitter.
- End-to-end destination reachability, loss accounting and **Route Health Score**.
- Detection of observed path changes, problematic hops and intermediate no-reply conditions.
- Distinction between intermediate-router ICMP filtering/rate limiting and confirmed destination loss.
- Configurable intervals, timeouts, hop limits and individual/global session controls.
- Compact and expanded table views; filtering for loss, timeouts, missing responses and other conditions.
- Hop latency/loss charts, session timeline, saved session details and diagnostic exports.
- Optional automated trace diagnostics when critical conditions are detected.

</details>

<details>
<summary><strong>Dashboard, Atlas Signal Master and interface</strong></summary>

- **NOC Command Center** with network health, online/warning/offline counters, operational incidents and recovery status.
- Group health summaries, worst-performing destinations, scheduler status, delays and monitoring coverage.
- **Atlas Signal Master** live graphs, interactive hover details and historical navigation.
- Adaptive and full-range RTT scales, per-target/adaptive or fixed threshold references.
- Current/average/min/max information, Min–Max ranges, event markers and preserved latency peaks.
- **Focus** and optional chart-area fill, plus X/Y-axis presentation and graph reset/refresh controls.
- RTT baseline recalibration and configurable display density or graph-point limits.
- Adjustable sidebar and panels, quick actions and responsive layouts for desktop, phone and tablet.
- **NOC Command Center, Dark Ops, Light Mode and Deep Blue**, with automatic appearance selection where supported.
- Italian and English interface languages; portrait/landscape layouts and responsive WinMTR tables.

</details>

<details>
<summary><strong>History, events, alerts and exports</strong></summary>

- Historical chart ranges from **15 minutes** through **1, 3, 6, 12 and 24 hours**, **7 or 30 days**, plus custom windows.
- Incremental history persisted locally, with configurable retention up to **90 days**.
- Historical availability analysis, downsampling, compaction and configurable in-memory limits.
- Event and incident timeline with informational, warning, critical and recovery states.
- Configurable high-latency and packet-loss thresholds, consecutive-failure triggers and cooldowns.
- Optional audible alerts and optional trace diagnostics on critical events.
- Configurable log retention and local reports on monitoring, reliability and operational state.
- Import target lists from **TXT, CSV and DOCX**; destination inventory and bulk export.
- Export **CSV, JSON, TXT, Markdown, HTML and PNG** according to the selected feature.
- Historical displays reflect available recorded samples: NOC Atlas does not fabricate missing measurements.

</details>

<details>
<summary><strong>Manual and automatic screenshots</strong></summary>

- Manual and full-interface **PNG** screenshots using the application's visual presentation.
- WYSIWYG-oriented capture of the chart or application view, with local storage.
- Multiple automatic screenshots for one or several selected monitored destinations.
- Interval presets: **1h, 3h, 6h, 12h, 24h, 7 days, 30 days**, and custom ranges.
- Screenshot combinations using available themes, adaptive/full RTT scaling and area fill ON/OFF.
- Destination search/filtering, acquisition progress and stop controls.
- Organized local export directories and generated file naming; no external upload is required.
- Capture content depends on the historical monitoring data actually available.

</details>

<details>
<summary><strong>Performance and reliability</strong></summary>

- **Balanced, Performance, Realtime, Low CPU, Large Scale and Custom** profiles.
- Large Scale configuration categories for **100+, 200+, 300+, 500+, 1000+ and 2000+ targets**.
- **Reliability Mode** to moderate bursts and distribute scheduler work more predictably.
- Central paced scheduler with configurable ping and WinMTR concurrency.
- Monitoring queues, scheduling-delay indicators and backpressure-related diagnostics.
- Configurable dashboard refresh intervals, chart point limits and memory-resident sample limits.
- Persistent history on disk with retention/compaction controls.
- Application and monitoring-engine diagnostics, including runtime, memory and storage information.
- Profile labels indicate configuration options, **not guaranteed target capacity or throughput**.

</details>

<details>
<summary><strong>Security, access and portable operation</strong></summary>

- **HTTPS-based dashboard**, with locally generated or custom TLS certificates.
- Localhost operation by default; optional authenticated LAN and private-VPN access.
- Compatibility with **Tailscale** and its **MagicDNS** naming when configured by the operator.
- Administrator and read-only access roles, sessions and configurable timeout controls.
- Configurable HTTPS port and LAN client limits, with local QR-code access helpers.
- Windows x64 portable executable; no conventional installer or mandatory Windows service.
- Single-instance management and separate local data, settings, log and export directories.
- Monitoring probes go to user-configured destinations; stored history and settings remain local.
- See the [security policy](SECURITY.md) and [code signing policy](#code-signing-policy) for security boundaries and the current signing status.

</details>

## Download

**Current public release:** [NOC Atlas v1.0.0 Stable — Engineering Audit F2 (Go 1.27.5)](https://github.com/ISHD-Official02/NOC-Atlas/releases/tag/v1.0.0)

The release contains:

1. **Windows x64 EXE_ONLY ZIP** — portable executable, launchers, documentation and an internal SHA-256 manifest.
2. **SOURCE GPLv3 ZIP** — complete source distribution and supporting project materials.
3. **SHA256_ARCHIVI_GPLv3.txt** — SHA-256 checksums for both distribution archives.

The repository itself exposes the tracked source files. The attached SOURCE ZIP additionally retains historical QA material and locally bundled artifacts excluded from regular Git tracking by `.gitignore`.

### Quick start

1. Download the **EXE_ONLY Windows x64** archive from [Releases](https://github.com/ISHD-Official02/NOC-Atlas/releases/latest).
2. Verify its SHA-256 using the accompanying checksum file.
3. Extract the archive into a **new folder**; do not overwrite a working installation or its data.
4. Start **`AVVIA_LOCALE.cmd`** for local access.
5. Open the HTTPS dashboard and add your monitoring destinations.

For authenticated LAN use, consult the bundled guide and **`AVVIA_LAN_PRODUZIONE.cmd`**. For remote use, prefer a properly configured **private VPN**, such as Tailscale, rather than directly exposing the dashboard on the public Internet.

> **HTTPS and Windows signing are different.** A locally generated TLS certificate encrypts dashboard traffic but does not make the Windows executable a publicly trusted signed application.

## Architecture

| Layer | Implementation |
| --- | --- |
| Application backend | **Go**, native Windows x64 executable |
| Monitoring | ICMP/ICMPv6 and WinMTR-style network diagnostics |
| Scheduling | Central paced monitoring scheduler and configurable concurrency |
| API | Local application API served through **HTTPS** |
| Web interface | Embedded HTML5, CSS3 and JavaScript |
| Persistence | Local configuration, events, reports and monitoring history |
| Packaging | Portable EXE_ONLY and separate SOURCE distribution |
| Build baseline | **Engineering Audit F2**, Go **1.27.5**, `CGO_ENABLED=0` |

No Windows Native Service is required. Configuration, histories and exports remain on the host running NOC Atlas.

## Security and verification

**The v1.0.0 executable includes a locally self-signed Authenticode test signature.** The signing certificate is **not publicly trusted by Windows**, has no trusted timestamp, and Microsoft SignTool's public trust verification does not pass. Security or SmartScreen warnings may appear.

This test signature must **not** be presented as a publicly trusted code-signing certificate. A trusted signing option may be pursued for a future release, subject to eligibility and approval.

Release archives have accompanying SHA-256 checksums. These verify integrity, **not** publisher identity or a security certification.

The Engineering Audit F2 report documents **21 software corrections** and **2 security remediations**, together with testing evidence, known limitations and remaining validation work. In particular, its laboratory results should not be mistaken for complete certification of every Windows version, IPv6 environment, network interface or long-running deployment.

Read the [security policy](SECURITY.md) for access boundaries and confidential vulnerability disclosure.

## Code signing policy

**Status: SignPath Foundation application pending.**

NOC Atlas v1.0.0 currently contains a locally self-signed Authenticode test signature. This signature is not publicly trusted, and no SignPath Foundation certificate has yet been issued for this project.

**Planned signing provider, subject to approval:**

Free code signing provided by SignPath.io, certificate by SignPath Foundation.

### Team roles

- **Authors and committers:** ISHD Official ([ISHD-Official02](https://github.com/ISHD-Official02)).
- **Reviewers:** ISHD Official, responsible for reviewing external contributions before merging.
- **Signing approver:** ISHD Official, responsible for reviewing and manually approving official signing requests.

### Build provenance and approvals

Only binaries verifiably built from the official NOC Atlas source repository and maintained build scripts will be eligible for future signing.

The intended signing workflow uses GitHub Actions and requires successful build verification and manual release approval.

SignPath integration has not yet been activated. The current v1.0.0 release must not be represented as signed by SignPath Foundation.

### Privacy and security

NOC Atlas is designed for local monitoring. Diagnostic probes are sent to operator-configured destinations, while monitoring history, settings, and reports are stored locally.

LAN and private-VPN access are optional and must be explicitly configured. Users should remove sensitive information before sharing logs or screenshots.

See [Security Policy](SECURITY.md) for security boundaries and vulnerability reporting.

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

### Official resources

- [GitHub repository](https://github.com/ISHD-Official02/NOC-Atlas)
- [Downloads and releases](https://github.com/ISHD-Official02/NOC-Atlas/releases)
- [SignPath Foundation](https://signpath.org/)

## Documentation

- [Latest release and downloads](https://github.com/ISHD-Official02/NOC-Atlas/releases/latest)
- [Engineering Audit F2 — technical report](docs/qa/Engineering_Audit_F2_2026-12-31/REPORT.md)
- [Engineering Audit F2 — portable release instructions](docs/release/LEGGIMI_PORTABLE_AUDIT_F2_2026-12-31.txt)
- [Repository structure and historical material](REPOSITORY_GUIDE.md)
- [Historical build audits, changelogs and test notes](reports/archive_root/)
- [Historical release changelogs](docs/release/history/)
- [Portable documentation and guides](docs/guide/)
- [Historical HTTPS / VPN validation](docs/security/)
- [Full historical technical notes](README.txt)
- [Security policy](SECURITY.md)
- [Contribution guidelines](CONTRIBUTING.md)
- [Third-party licenses](THIRD_PARTY_LICENSES.txt)

## Issues, bug reports and contributions

**Found a bug or unexpected measurement?** [Open a GitHub Issue](https://github.com/ISHD-Official02/NOC-Atlas/issues/new).

A useful report should include:

- NOC Atlas version and whether you used EXE_ONLY or a local source build.
- Windows version, browser and relevant IPv4/IPv6 environment.
- Affected component (**ICMP**, **WinMTR**, graphs, screenshots, history, authentication or UI).
- Steps to reproduce, expected result and actual result.
- Relevant logs or screenshots **with IP addresses, tokens, credentials and other sensitive information redacted**.

Please **do not disclose vulnerabilities or secrets in public issues**. Follow [SECURITY.md](SECURITY.md) for confidential security reports. For code contributions, see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

NOC Atlas is released under the **GNU General Public License version 3 only (GPL-3.0-only)**.

See [LICENSE](LICENSE), [COPYING](COPYING) and [COPYRIGHT.txt](docs/licenses/COPYRIGHT.txt). Bundled third-party components retain their own licenses, including the MIT-licensed QR code component documented in [THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt).

**Copyright © 2026–2027 ISHD Official.**

## Acknowledgments

**Developed and maintained by ISHD Official.**

AI-assisted development:
- **OpenAI — ChatGPT**
- **Anthropic — Claude**

These acknowledgments do not imply organizational sponsorship or endorsement.

---

<p align="center">
  <strong>NOC Atlas</strong> · Independent open-source network monitoring & diagnostics.<br>
  <a href="https://github.com/ISHD-Official02/NOC-Atlas/releases/latest">Get the latest release</a>
  &nbsp;·&nbsp;
  <a href="https://github.com/ISHD-Official02/NOC-Atlas/issues">Issues & support</a>
  &nbsp;·&nbsp;
  <a href="LICENSE">GNU GPL v3</a>
</p>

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

| Area | Capabilities |
| --- | --- |
| **Live ICMP monitoring** | Multiple IPv4/IPv6 destinations, configurable intervals and timeouts, RTT, jitter, packet loss and uptime |
| **WinMTR diagnostics** | Multi-target sessions, hop-by-hop latency/loss, route health, route changes, timelines and saved reports |
| **Atlas Signal Master** | Interactive latency charts, adaptive scaling, Min/Max/average, peaks, hover details and historical time ranges |
| **Measurement reliability** | RAW sent/received/lost accounting; distinction between genuine loss, local errors, cancelled probes and missing samples |
| **History & analysis** | Persistent local history, historical availability, configurable retention, aggregation and downsampling |
| **Destinations** | Groups, search, filters, multi-selection, bulk operations and TXT/CSV/DOCX import |
| **Events & alerts** | Operational events, incidents, recovery tracking, thresholds, alert cooldowns and optional audible notifications |
| **Screenshot tools** | Manual captures and multi-target automatic PNG capture with configurable ranges and chart presets |
| **Reporting & export** | CSV, JSON, TXT, Markdown, HTML and PNG exports where supported |
| **Performance controls** | Scheduler diagnostics, concurrent-probe settings and performance profiles including Large Scale modes |
| **Secure access** | HTTPS-only dashboard, administrator/read-only roles, session controls and local/LAN/private-VPN access modes |
| **Responsive interface** | Desktop, phone and tablet layouts; Dark Ops, Light Mode, Deep Blue and system theme options |

### ICMP monitoring: accurate measurements

- Continuous monitoring of individual hosts and groups, using automatic, IPv4-only or IPv6-only selection.
- Configurable target names, probe intervals, timeouts, packet size, high-latency thresholds and loss thresholds.
- Live and historical RTT, jitter, availability, incident and packet-loss statistics.
- **Packet Loss RAW** counts actual ICMP probe attempts. DNS failures, cancellations, unsupported operations, and scheduler samples never sent are not automatically represented as remote packet loss.
- Genuine timeouts remain visible; small nonzero loss values are preserved rather than rounded away.
- Missing data is distinguished from a valid zero measurement, and monitoring pauses are not treated as network downtime.

### WinMTR: investigate the entire route

- Run diagnostics for multiple destinations, with separate target controls and configurable hop limits.
- Inspect intermediate hops, available IP addresses/hostnames, sent/received counters, RTT statistics, jitter and packet loss.
- Use detailed hop views, route-health indicators, session timelines and saved diagnostic sessions.
- Filter by loss, timeout, no-reply hops, destination and route changes.
- Interpret intermediate-hop loss carefully: ICMP filtering or rate limiting at a router does **not** necessarily imply end-to-end loss.

### Atlas Signal Master: visualize what happened

- Interactive live graphs with hover details, event markers and minimum/maximum/average information.
- Adaptive or full RTT scales, configurable axes, threshold references and optional area fill.
- Historical ranges: **15 minutes; 1, 3, 6, 12 and 24 hours; 7 and 30 days; custom ranges**.
- CSV and JSON graph data export.
- Historical displays depend on the samples actually recorded; missing measurements are not invented.

### Screenshots, history and reporting

- Manual screenshots and full-interface captures.
- Automatic multi-destination PNG acquisition with **1h, 3h, 6h, 12h, 24h, 7d, 30d and custom** periods.
- Select different chart appearances, RTT scaling and area-fill modes; track or stop an acquisition.
- Incremental history stored locally with configurable **24h, 7d, 30d and 90d** retention settings.
- Incident/event timelines, operational reports, destination inventory and supported export formats.

### Performance and user interface

- Configurable probe concurrency, GUI refresh and resident-history limits.
- **Balanced, Realtime, Low CPU, Large Scale and Custom** performance profiles.
- Large Scale profiles include configuration options labelled for 100+, 200+, 300+, 500+, 1000+ and 2000+ targets; actual capacity depends on the system, networks and probe settings and is **not guaranteed** by the profile name.
- Italian and English UI, adjustable panels, responsive navigation and layouts for desktop, phone and tablet browsers.
- Native local application backend; a browser is used to view the dashboard.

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

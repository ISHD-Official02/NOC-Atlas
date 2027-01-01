#!/usr/bin/env python3
"""NOC Atlas v1.0.0 Stable release/source audit.

Compatibility note:
The historical filename ``bug_audit_v6.py`` is intentionally retained so old
local workflows do not break.  The checks themselves target the current
NOC Atlas v1.0.0-stable tree and use only the Python standard library.
"""
from __future__ import annotations

from collections import Counter
from html.parser import HTMLParser
from pathlib import Path
import json
import re
import sys

ROOT = Path(__file__).resolve().parents[1]
WEB = ROOT / "web"
EXPECTED_VERSION = "1.0.0-stable"

CRITICAL_VIEWS = {
    "dashboard", "latency", "destinations", "events", "mtr",
    "alerts", "reports", "settings", "about",
}

CRITICAL_ENDPOINTS = {
    # Authentication / access
    "/api/auth/bootstrap", "/api/auth/login", "/api/auth/logout", "/api/auth/me",
    "/api/dashboard/access", "/api/settings", "/api/app/info", "/api/health",
    # ICMP monitor / history / exports
    "/api/latency/summary", "/api/latency/graph-data", "/api/latency/history",
    "/api/latency/monitors", "/api/latency/monitors/add", "/api/latency/monitors/update",
    "/api/latency/monitors/delete", "/api/latency/monitors/import",
    "/api/latency/groups/pause", "/api/latency/groups/resume",
    "/api/latency/monitor/start", "/api/latency/monitor/stop",
    "/api/latency/export/csv", "/api/latency/export/json",
    # WinMTR
    "/api/mtr/start", "/api/mtr/stop", "/api/mtr/status", "/api/mtr/hops",
    "/api/mtr/targets", "/api/mtr/targets/add", "/api/mtr/targets/update",
    "/api/mtr/targets/delete", "/api/mtr/targets/import", "/api/mtr/export/csv",
    # Events / reliability / operations / screenshots / suspension
    "/api/incidents", "/api/reliability/summary", "/api/operations/summary",
    "/api/screenshots/save", "/api/targets/inventory",
    "/api/targets/suspension/state", "/api/targets/suspension/suspend-all",
    "/api/targets/suspension/resume",
}

LAN_REMOTE_SCRIPTS = {
    "AVVIA_LAN_PRODUZIONE.cmd",
    "AVVIA_LAN_PLUG_PLAY.cmd",
    "ABILITA_ACCESSO_LAN_FIREWALL.cmd",
    "CONFIGURA_FIREWALL_PRIVATO.cmd",
    "TEST_LAN_CONNECTIVITY.cmd",
    "VERIFICA_PORTA_LAN.cmd",
    "RIMUOVI_REGOLA_FIREWALL.cmd",
    "RESET_DASHBOARD_ACCESS.cmd",
}


class HTMLAuditParser(HTMLParser):
    def __init__(self) -> None:
        super().__init__(convert_charrefs=True)
        self.ids: list[str] = []
        self.data_views: list[str] = []

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        data = dict(attrs)
        if data.get("id"):
            self.ids.append(str(data["id"]))
        if data.get("data-view"):
            self.data_views.append(str(data["data-view"]))


class Audit:
    def __init__(self) -> None:
        self.ok: list[str] = []
        self.warn: list[str] = []
        self.fail: list[str] = []

    def require(self, cond: bool, msg: str) -> None:
        (self.ok if cond else self.fail).append(msg)

    def warning(self, cond: bool, msg: str) -> None:
        (self.ok if cond else self.warn).append(msg)

    def report(self) -> str:
        lines = [
            "# NOC Atlas v1.0.0 Stable Release/Source Audit",
            "",
            "Historical script filename retained for compatibility; checks target 1.0.0-stable.",
            "",
            "## OK",
            *[f"- {x}" for x in self.ok],
            "",
            "## Warnings",
            *([f"- {x}" for x in self.warn] or ["- None"]),
            "",
            "## Failures",
            *([f"- {x}" for x in self.fail] or ["- None"]),
            "",
            f"Final result: {'PASS' if not self.fail else 'FAIL'}",
        ]
        return "\n".join(lines)


def read(path: Path) -> str:
    return path.read_text(encoding="utf-8", errors="strict")


def main() -> int:
    a = Audit()

    required_files = [
        ROOT / "VERSION.txt",
        ROOT / "internal" / "core" / "app.go",
        ROOT / "internal" / "server" / "router.go",
        WEB / "index.html",
        WEB / "app.js",
        WEB / "style.css",
        WEB / "sw.js",
        WEB / "stable_v100_graph_test.js",
        WEB / "stable_v100_auth_transport_test.js",
    ]
    for path in required_files:
        a.require(path.is_file(), f"required file present: {path.relative_to(ROOT)}")
    if a.fail:
        report = a.report()
        print(report)
        (ROOT / "BUG_AUDIT_REPORT_v1.0.0.generated.md").write_text(report + "\n", encoding="utf-8")
        return 1

    version_txt = read(ROOT / "VERSION.txt").strip()
    core_go = read(ROOT / "internal" / "core" / "app.go")
    router_go = read(ROOT / "internal" / "server" / "router.go")
    html = read(WEB / "index.html")
    app_js = read(WEB / "app.js")
    css = read(WEB / "style.css")
    sw_js = read(WEB / "sw.js")

    # Version coherence.
    a.require(version_txt == EXPECTED_VERSION, f"VERSION.txt is {EXPECTED_VERSION}")
    a.require(f'const Version = "{EXPECTED_VERSION}"' in core_go, "backend core version is 1.0.0-stable")
    a.require(f"const FRONTEND_VERSION = '{EXPECTED_VERSION}'" in app_js, "frontend version is 1.0.0-stable")
    a.require("noc-atlas-1.0.0-stable" in sw_js, "service-worker cache is versioned 1.0.0-stable")
    a.require(f"/style.css?v={EXPECTED_VERSION}" in html, "style.css cache buster matches stable version")
    a.require(f"/app.js?v={EXPECTED_VERSION}" in html, "app.js cache buster matches stable version")

    # Frontend structural integrity without third-party dependencies.
    parser = HTMLAuditParser()
    parser.feed(html)
    id_counts = Counter(parser.ids)
    dupes = sorted(name for name, count in id_counts.items() if count > 1)
    view_ids = {name.removeprefix("view-") for name in parser.ids if name.startswith("view-")}
    missing_views = sorted(CRITICAL_VIEWS - view_ids)
    broken_links = sorted(set(parser.data_views) - view_ids)
    a.require(not dupes, "no duplicate HTML ids" + (f": {dupes}" if dupes else ""))
    a.require(not missing_views, "all stable critical views remain present" + (f": missing {missing_views}" if missing_views else ""))
    a.require(not broken_links, "all data-view navigation targets resolve" + (f": {broken_links}" if broken_links else ""))
    a.require("#view-mtr" in css, "WinMTR scoped CSS remains present")
    a.require("android" in css.lower(), "Android responsive rules remain present")

    # Localisation files.
    for lang in ("it", "en"):
        path = WEB / "i18n" / f"{lang}.json"
        try:
            json.loads(read(path))
            a.ok.append(f"i18n/{lang}.json is valid JSON")
        except Exception as exc:  # pragma: no cover - diagnostic path
            a.fail.append(f"i18n/{lang}.json invalid: {exc}")

    # API / feature-preservation surface.
    endpoints = set(re.findall(r'"(/api/[A-Za-z0-9_./:-]+)"', router_go))
    missing_eps = sorted(CRITICAL_ENDPOINTS - endpoints)
    a.require(not missing_eps, "critical API families remain present" + (f": missing {missing_eps}" if missing_eps else ""))
    a.require(len(endpoints) >= 120, f"API surface remains broad ({len(endpoints)} literal /api paths, expected >=120)")

    # CSRF/session hardening introduced in the current closure.
    security_markers = {
        "exact-origin canonicalization": "func canonicalOrigin(" in router_go and "func sameRequestOrigin(" in router_go,
        "Fetch Metadata boundary": 'Header.Get("Sec-Fetch-Site")' in router_go,
        "Origin null rejection": 'EqualFold(strings.TrimSpace(raw), "null")' in router_go,
        "CSRF security event": 'SecurityEvent("WARN", "CSRF"' in router_go,
        "HttpOnly session cookie": "HttpOnly: true" in router_go,
        "SameSite Lax session cookie": "SameSite: http.SameSiteLaxMode" in router_go,
        "one-time bootstrap state": "bootstrapUsed" in router_go,
        "bootstrap endpoint": '"/api/auth/bootstrap"' in router_go,
    }
    for label, cond in security_markers.items():
        a.require(cond, label)

    # Password hashing closure.
    a.require("dashboardPBKDF2Iterations = 210000" in core_go, "dashboard PBKDF2 iteration count remains 210000")
    a.require("pbkdf2-sha256" in core_go, "dashboard password PBKDF2-SHA256 storage remains present")

    # LAN/remote access functionality must remain available.
    missing_scripts = sorted(name for name in LAN_REMOTE_SCRIPTS if not (ROOT / name).is_file())
    a.require(not missing_scripts, "LAN/remote administration scripts are preserved" + (f": missing {missing_scripts}" if missing_scripts else ""))
    a.require("LocalSubnet" in read(ROOT / "CONFIGURA_FIREWALL_PRIVATO.cmd"), "private-LAN firewall helper remains subnet-scoped")
    a.require("NOCAtlas.exe" in read(ROOT / "AVVIA_LAN_PRODUZIONE.cmd"), "LAN production launcher still starts NOCAtlas.exe")

    # Build/test controls.
    build_cmd = read(ROOT / "BUILD_WINDOWS_X64.cmd")
    a.require('go1.27.4' in build_cmd, "Windows deterministic build remains pinned to Go 1.27.4")
    a.require("stable_v100_graph_test.js" in build_cmd, "graph regression test remains wired into Windows build")
    a.require("stable_v100_auth_transport_test.js" in build_cmd, "auth transport regression test remains wired into Windows build")
    a.require('-s -w' not in re.sub(r'(?im)^.*(?:non usa|does not use).*$', '', build_cmd), "release build does not request stripped -s -w linker flags")

    # Known non-blocking hardening debt: keep visible, do not turn into a false FAIL.
    a.warning("script-src 'unsafe-inline'" not in router_go, "CSP script-src no longer needs unsafe-inline")
    a.warning("style-src 'unsafe-inline'" not in router_go, "CSP style-src no longer needs unsafe-inline")

    report = a.report()
    print(report)
    (ROOT / "BUG_AUDIT_REPORT_v1.0.0.generated.md").write_text(report + "\n", encoding="utf-8")
    return 0 if not a.fail else 1


if __name__ == "__main__":
    raise SystemExit(main())

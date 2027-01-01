#!/usr/bin/env python3
"""Build the EXE_ONLY folder from the previous EXE_ONLY tree plus this SOURCE tree.

Usage: package_audit_20261231.py PREVIOUS_EXE_ONLY_DIR OUTPUT_DIR
Only files changed by the 2026-12-31 audit (phase 2) are replaced or added; the portable
structure and every other document stay as they were.
"""
import hashlib, shutil, sys
from pathlib import Path

root = Path(__file__).resolve().parents[1]
previous, out = Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve()
if out.exists() or root in out.parents:
    raise SystemExit("Choose a new output directory outside SOURCE")
shutil.copytree(previous, out)
(out / "data").mkdir(exist_ok=True)
(out / "docs/release/history").mkdir(parents=True, exist_ok=True)
qa = "docs/qa/Engineering_Audit_F2_2026-12-31"
for src, dst in {
    "NOCAtlas.exe": "NOCAtlas.exe",
    "docs/release/LEGGIMI_PORTABLE_AUDIT_F2_2026-12-31.txt": "LEGGIMI.txt",
    "BUILD_INFO.txt": "docs/release/BUILD_INFO.txt",
    "docs/release/history/BUILD_INFO_ENGINEERING_AUDIT_2026-12-26.txt": "docs/release/history/BUILD_INFO_ENGINEERING_AUDIT_2026-12-26.txt",
    "CHANGELOG_v1.0.0_STABLE.txt": "docs/release/CHANGELOG_v1.0.0_STABLE.txt",
}.items():
    shutil.copy2(root / src, out / dst)
shutil.copytree(root / qa, out / qa)
files = sorted(p for p in out.rglob("*") if p.is_file() and p.name != "SHA256SUMS.txt")
(out / "SHA256SUMS.txt").write_text("".join(f"{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.relative_to(out).as_posix()}\n" for p in files), encoding="utf-8", newline="\n")
print(len(files) + 1, "file")

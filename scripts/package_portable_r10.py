#!/usr/bin/env python3
"""Create the r10 portable distribution from the SOURCE tree; Python is a build-only tool."""
from pathlib import Path
import argparse, json, hashlib, shutil
parser=argparse.ArgumentParser();parser.add_argument('output',type=Path);args=parser.parse_args()
root=Path(__file__).resolve().parents[1];out=args.output.resolve()
if out==root or root in out.parents or out.exists():raise SystemExit('Choose a new output directory outside SOURCE')
entries=json.loads((root/'scripts/portable_r10_mapping.json').read_text());out.mkdir(parents=True)
for entry in entries:
 src=root/entry['src'];dest=out/entry['dst'];dest.parent.mkdir(parents=True,exist_ok=True)
 if entry['transform']=='copy':shutil.copy2(src,dest);continue
 # Only relocate path roots; retain original line endings and script logic.
 raw=src.read_bytes();data=raw
 if entry['transform']=='tool':
  assert data.count(b'cd /d "%~dp0"')==1, src
  data=data.replace(b'cd /d "%~dp0"',b'cd /d "%~dp0.."')
  data=data.replace(b'%~dp0NOCAtlas.exe',b'%~dp0..\\NOCAtlas.exe').replace(b'%~dp0data\\',b'%~dp0..\\data\\')
 elif entry['transform']=='lan':
  assert data.count(b'%~dp0CONFIGURA_FIREWALL_PRIVATO.cmd')==1
  data=data.replace(b'%~dp0CONFIGURA_FIREWALL_PRIVATO.cmd',b'%~dp0tools\\CONFIGURA_FIREWALL_PRIVATO.cmd')
  data=data.replace(b'esegui CONFIGURA_FIREWALL_PRIVATO.cmd',b'esegui tools\\CONFIGURA_FIREWALL_PRIVATO.cmd')
 dest.write_bytes(data)
(out/'data').mkdir(exist_ok=True)
manifest=out/'SHA256SUMS.txt';manifest.write_text(''.join(f'{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.relative_to(out).as_posix()}\n' for p in sorted(out.rglob('*')) if p.is_file()),encoding='utf-8')

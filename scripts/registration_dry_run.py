#!/usr/bin/env python3
"""Emit a registry proposal locally; does not interact with the registry."""
import argparse, json, pathlib, re, subprocess, tomllib
ROOT=pathlib.Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser()
parser.add_argument("--commit",default=None,help="Exact published default-branch source commit (default: HEAD)")
args=parser.parse_args()
commit=args.commit or subprocess.check_output(["git","rev-parse","HEAD"],cwd=ROOT,text=True).strip()
assert re.fullmatch("[0-9a-f]{40}",commit)
m=json.loads((ROOT/"plugins/native-diagrams/plugin.json").read_text())
assert m["id"]=="dot.drawio-native" and len(m["main"]["binaries"])==4
proposal=f'''repository = "EthanDot666/winc-native-diagrams"
owner_id = 374635107
repository_id = 1514934943
path = "plugins/native-diagrams"
version = "{m['version']}"
commit = "{commit}"

[[authors]]
name = "Ethan Dot"
github = "EthanDot666"
'''
assert tomllib.loads(proposal)["version"]==m["version"]
print("# DRY-RUN: plugins/"+m["id"]+".toml (not submitted)")
print(proposal,end="")

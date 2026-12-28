#!/usr/bin/env python3
"""Validate against immutable official Winc Registry schemas; no submission."""
import argparse, hashlib, json, pathlib, subprocess, sys, tomllib, urllib.request
import jsonschema
ROOT=pathlib.Path(__file__).resolve().parents[1]
SCHEMA_COMMIT="fd3fe2b435b58e2e415e23171deda5d56cf9fec2"
SCHEMAS={
    "plugin.schema.json":"0fffc61ef141f42bdcc3af13b02ad152eadcf829bf15a520923bda2f956d6407",
    "registration.schema.json":"d2ff611c418fb929c98693ce55ddadb0df1ecc0090ad226f8a239970c486f3d7",
}
def get_schema(name,local_dir):
    if local_dir:
        raw=(local_dir/name).read_bytes()
    else:
        url=f"https://raw.githubusercontent.com/DEEIX-AI/winc-registry/{SCHEMA_COMMIT}/schemas/{name}"
        with urllib.request.urlopen(url,timeout=45) as r: raw=r.read(1000000)
    assert hashlib.sha256(raw).hexdigest()==SCHEMAS[name],f"Official schema hash mismatch: {name}"
    schema=json.loads(raw)
    jsonschema.Draft202012Validator.check_schema(schema)
    return schema
ap=argparse.ArgumentParser()
ap.add_argument("--schema-dir",type=pathlib.Path)
ap.add_argument("--output",type=pathlib.Path)
a=ap.parse_args()
m=json.loads((ROOT/"plugins/native-diagrams/plugin.json").read_text())
jsonschema.Draft202012Validator(get_schema("plugin.schema.json",a.schema_dir)).validate(m)
proposal=subprocess.check_output([sys.executable,str(ROOT/"scripts/registration_dry_run.py")],cwd=ROOT)
r=tomllib.loads(proposal.decode())
jsonschema.Draft202012Validator(get_schema("registration.schema.json",a.schema_dir)).validate(r)
assert r["version"]==m["version"] and r["path"]=="plugins/native-diagrams" and r["repository"]=="EthanDot666/winc-native-diagrams"
if a.output:
    a.output.parent.mkdir(parents=True,exist_ok=True)
    a.output.write_bytes(proposal)
print("Validated manifest and registration dry-run against exact registry schema commit",SCHEMA_COMMIT)
print(proposal.decode(),end="")

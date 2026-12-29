#!/usr/bin/env python3
"""Build pinned native binaries and deterministic runtime/legacy archives.
No upload; CI must reproduce the checked-in manifest for release."""
import argparse, copy, hashlib, json, os, pathlib, subprocess, tempfile, zipfile

ROOT = pathlib.Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugins/native-diagrams"
GO_VERSION = "go1.27.5"
TARGETS = (("linux", "amd64", "x64"), ("windows", "amd64", "x64"),
           ("linux", "arm64", "arm64"), ("windows", "arm64", "arm64"))

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def manifest_bytes(m):
    return (json.dumps(m, ensure_ascii=False, indent=2) + "\n").encode("utf-8")

def portable_manifest(m):
    m = copy.deepcopy(m)
    del m["main"]["binaries"]
    m["main"]["command"] = {k: v.replace("/.winc-bin/", "/bin/") for k,v in m["main"]["command"].items()}
    for p in m["permissions"]:
        if isinstance(p,dict) and "command" in p:
            p["command"] = p["command"].replace("/.winc-bin/", "/bin/")
    return m

def package(path, items):
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for name,data,mode in sorted(items):
            info=zipfile.ZipInfo(name,(1980,1,1,0,0,0))
            info.create_system=3
            info.external_attr=(0o100000|mode)<<16
            info.compress_type=zipfile.ZIP_DEFLATED
            z.writestr(info,data,compresslevel=9)

def main():
    ap=argparse.ArgumentParser()
    ap.add_argument("--output",type=pathlib.Path, default=ROOT/"dist/registry")
    ap.add_argument("--write-pins",action="store_true")
    args=ap.parse_args()
    out=args.output.resolve();out.mkdir(parents=True,exist_ok=True)
    m=json.loads((PLUGIN/"plugin.json").read_text(encoding="utf-8"))
    version=m["version"]
    env=dict(os.environ, GOTOOLCHAIN="local", GOPROXY="off", CGO_ENABLED="0", GO111MODULE="on")
    got=subprocess.check_output(["go","env","GOVERSION"],cwd=ROOT/"src",env=env,text=True).strip()
    if got!=GO_VERSION: raise SystemExit(f"Expected {GO_VERSION}; found {got}")
    license_names=["LICENSE",*m["main"]["files"]]
    license_items=[(name,(PLUGIN/name).read_bytes(),0o644) for name in license_names]
    for name,data,_ in license_items:
        assert (ROOT/name).read_bytes()==data, f"Legacy and registry notice differ: {name}"
    pins={};portable=[]
    with tempfile.TemporaryDirectory() as td:
        for system,arch,keyarch in TARGETS:
            name="drawio-native"+(".exe" if system=="windows" else "")
            binary=pathlib.Path(td)/(system+"-"+arch)/name
            binary.parent.mkdir()
            build_env=dict(env,GOOS=system,GOARCH=arch)
            subprocess.run(["go","build","-mod=readonly","-trimpath","-buildvcs=false","-ldflags=-s -w -buildid=","-o",str(binary),"."],cwd=ROOT/"src",env=build_env,check=True)
            data=binary.read_bytes();target=system+"-"+keyarch
            archive=out/f"winc-native-diagrams-{version}-{target}.zip"
            package(archive,[(name,data,0o755)]+license_items)
            pins[target]={"url":f"https://github.com/EthanDot666/winc-native-diagrams/releases/download/v{version}/{archive.name}","size":archive.stat().st_size,"sha256":digest(archive)}
            if arch=="amd64": portable.append(("bin/"+name,data,0o755))
    if args.write_pins:
        m["main"]["binaries"]=pins
        (PLUGIN/"plugin.json").write_bytes(manifest_bytes(m))
        (ROOT/"plugin.json").write_bytes(manifest_bytes(portable_manifest(m)))
    elif m["main"].get("binaries")!=pins or (ROOT/"plugin.json").read_bytes()!=manifest_bytes(portable_manifest(m)):
        raise SystemExit("Reproducibility/legacy-manifest mismatch. Do not release.")
    archive=out/f"winc-native-diagrams-{version}.zip"
    docs=[(name,(ROOT/name).read_bytes(),0o644) for name in ("README.md","README.zh-CN.md","WINDOWS-FEEDBACK.md")]
    package(archive,docs+license_items+portable+[("plugin.json",manifest_bytes(portable_manifest(m)),0o644)])
    files=sorted([archive.name]+[pathlib.PurePosixPath(v["url"]).name for v in pins.values()])
    (out/f"SHA256SUMS-{version}.txt").write_bytes("".join(f"{digest(out/name)}  {name}\n" for name in files).encode("ascii"))
    for name in files: print(name,(out/name).stat().st_size,digest(out/name))
if __name__=="__main__":
    main()

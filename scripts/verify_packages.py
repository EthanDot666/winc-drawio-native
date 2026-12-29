#!/usr/bin/env python3
"""Verify exact runtime pins, architecture headers, safe entries, notices, legacy ZIP."""
import hashlib, json, pathlib, stat, struct, sys, zipfile
from package import portable_manifest, manifest_bytes
ROOT=pathlib.Path(__file__).resolve().parents[1]
PLUGIN=ROOT/"plugins/native-diagrams"
m=json.loads((PLUGIN/"plugin.json").read_text(encoding="utf-8"))
version=m["version"]
out=pathlib.Path(sys.argv[1])
def arch(data,system,machine):
    if system=="linux":
        assert data[:4]==b"\x7fELF" and data[4:6]==b"\x02\x01"
        assert struct.unpack_from("<H",data,18)[0]=={"x64":62,"arm64":183}[machine]
    else:
        assert data[:2]==b"MZ"
        pe=struct.unpack_from("<I",data,60)[0]
        assert data[pe:pe+4]==b"PE\0\0" and struct.unpack_from("<H",data,pe+4)[0]=={"x64":0x8664,"arm64":0xaa64}[machine]
def contents(p):
    with zipfile.ZipFile(p) as z:
        assert z.testzip() is None
        assert len(z.namelist())==len(set(z.namelist()))
        for info in z.infolist():
            path=pathlib.PurePosixPath(info.filename)
            assert not path.is_absolute() and ".." not in path.parts and "\\" not in info.filename
            mode=info.external_attr>>16
            assert stat.S_ISREG(mode) and info.date_time==(1980,1,1,0,0,0)
            if path.name.startswith("drawio-native"): assert mode&0o111
        return {n:z.read(n) for n in z.namelist()}
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
pins=m["main"]["binaries"]
assert set(pins)=={"linux-x64","linux-arm64","windows-x64","windows-arm64"}
notices={"LICENSE",*m["main"]["files"]}
for n in notices: assert (PLUGIN/n).read_bytes()==(ROOT/n).read_bytes()
for target,pin in sorted(pins.items()):
    system,machine=target.split("-")
    filename=f"winc-native-diagrams-{version}-{target}.zip"
    assert pin["url"]==f"https://github.com/EthanDot666/winc-native-diagrams/releases/download/v{version}/{filename}"
    p=out/filename
    assert p.stat().st_size==pin["size"] and sha(p)==pin["sha256"]
    data=contents(p);name="drawio-native"+(".exe" if system=="windows" else "")
    assert set(data)==notices|{name}
    arch(data[name],system,machine)
    for n in notices: assert data[n]==(PLUGIN/n).read_bytes()
    print("Verified",target,p.stat().st_size)
p=out/f"winc-native-diagrams-{version}.zip"
data=contents(p)
assert set(data)==notices|{"README.md","README.zh-CN.md","WINDOWS-FEEDBACK.md","plugin.json","bin/drawio-native","bin/drawio-native.exe"}
assert data["plugin.json"]==manifest_bytes(portable_manifest(m))==(ROOT/"plugin.json").read_bytes()
for n in notices:assert data[n]==(PLUGIN/n).read_bytes()
for system in ("windows","linux"):
    name="drawio-native"+(".exe" if system=="windows" else "")
    arch(data["bin/"+name],system,"x64")
    p=out/f"winc-native-diagrams-{version}-{system}-x64.zip"
    assert data["bin/"+name]==contents(p)[name]
expected={f"winc-native-diagrams-{version}.zip",*[pathlib.PurePosixPath(p["url"]).name for p in pins.values()]}
lines=(out/f"SHA256SUMS-{version}.txt").read_text().splitlines()
assert len(lines)==len(expected)
for line in lines:
    digest,name=line.split("  ",1)
    assert name in expected and sha(out/name)==digest
    expected.remove(name)
assert not expected
print("Verified all five ZIPs, all notices and SHA256SUMS; stable manifest and x64 contents match.")

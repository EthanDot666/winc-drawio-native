#!/usr/bin/env python3
"""Verify actual official 0.4.0 stable CLI and installed archive layout."""
import hashlib,json,os,pathlib,shutil,subprocess,sys,tempfile,urllib.request,zipfile
ROOT=pathlib.Path(__file__).resolve().parents[1]
m=json.loads((ROOT/"plugins/native-diagrams/plugin.json").read_text())
out=pathlib.Path(sys.argv[1]);target=sys.argv[2]
data={
"linux-x64":("Winc-0.4.0-linux-x64.deb",11899014,"b41f2f9d15b7cf090285f8a7755f0ee30917716e0a0eb7cd38a6a937068a4834"),
"linux-arm64":("Winc-0.4.0-linux-arm64.deb",11618642,"a47736f88c5cccdde5e934e643a658629de4a58f3d2072622b2f2c04d23d7f64"),
"windows-x64":("Winc-0.4.0-windows-x64-portable.zip",15005172,"04b994681547079e4b1af0cb527ea6e828e75900c58a777a395e724e471e2ada"),
"windows-arm64":("Winc-0.4.0-windows-arm64-portable.zip",14131597,"5c623de0228f4b5124c88c9393d2855d6cfe8dac93ab29c7383184696113d484"),
}
version=os.environ.get("WINC_CHECK_RELEASE","0.4.0")
if version=="0.4.408":
    data={
    "linux-x64":("Winc-0.4.408-linux-x64.deb",12586608,"b4aa5590165885097311adf53c75961690cb09781125c2f5cb88107150c6c599"),
    "linux-arm64":("Winc-0.4.408-linux-arm64.deb",12307588,"aec40f2e2bd91dd9200c0cae3c2b9c56efd40bf9c97a98b4bcc0fef70f7f12cc"),
    "windows-x64":("Winc-0.4.408-windows-x64-portable.zip",15898175,"ac34e942930c2dbc7ea2ca7d755a431ea27e7677eb7809f02c1e02a23acbb45f"),
    "windows-arm64":("Winc-0.4.408-windows-arm64-portable.zip",15002614,"71f6deb8b1b798c9a18eb60735adcd6d0d371053b908c6ab2b5e094f928a40eb")}
elif version!="0.4.0":
    raise SystemExit("Unsupported unpinned Winc check release")
filename,size,digest=data[target]
def verify(path):
    assert path.stat().st_size==size and hashlib.sha256(path.read_bytes()).hexdigest()==digest
def check(exe,folder):
    result=subprocess.run([str(exe),"plugin","check",str(folder)],stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=120)
    msg=result.stdout.decode("utf-8",errors="replace")
    print(f"Official Winc {version} CLI:",folder.name,msg)
    assert result.returncode==0 and "0 errors, 0 warnings" in msg,(result.returncode,msg)
with tempfile.TemporaryDirectory(prefix="winc official check ") as td:
    tmp=pathlib.Path(td);archive=tmp/filename
    if len(sys.argv)>3: shutil.copyfile(sys.argv[3],archive)
    else:
        url=f"https://github.com/DEEIX-AI/Winc/releases/download/v{version}/{filename}"
        with urllib.request.urlopen(url,timeout=120) as r,archive.open("wb") as f: shutil.copyfileobj(r,f)
    verify(archive)
    install=tmp/"winc"
    if target.startswith("linux"):
        subprocess.run(["dpkg-deb","-x",str(archive),str(install)],check=True)
        exe=install/"usr/bin/winc"
    else:
        with zipfile.ZipFile(archive) as z: z.extractall(install)
        matches=list(install.rglob("winc.exe"))
        assert len(matches)==1,matches;exe=matches[0]
    folder=tmp/"registry-source"
    shutil.copytree(ROOT/"plugins/native-diagrams",folder)
    runtime=out/f"winc-native-diagrams-{m['version']}-{target}.zip"
    with zipfile.ZipFile(runtime) as z: z.extractall(folder/".winc-bin")
    check(exe,folder)
    if target.endswith("x64"):
        legacy=tmp/"stable-portable"
        with zipfile.ZipFile(out/f"winc-native-diagrams-{m['version']}.zip") as z: z.extractall(legacy)
        check(exe,legacy)

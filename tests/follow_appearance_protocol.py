#!/usr/bin/env python3
"""Real packaged binary in isolated synthetic Winc data/plugins install."""
import json,pathlib,subprocess,tempfile,os,shutil
from native_common import native_path,Image
root=pathlib.Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp)/"data";plug=d/"plugins"/"dot.drawio-native";(plug/"bin").mkdir(parents=True);(d/"themes").mkdir()
    binary=plug/"bin"/("drawio-native.exe" if os.name=="nt" else "drawio-native")
    shutil.copyfile(native_path(root),binary);binary.chmod(0o755)
    shutil.copyfile(root/"plugin.json",plug/"plugin.json")
    (d/"themes"/"solarized.json").write_text('{"base":"winc-day","colors":{"card":"#fdf6e3","frame":"#eee8d5","popup":"#fdf6e3","text":"#586e75","textMuted":"#657b83","accent":"#268bd2",},}',encoding="utf8")
    cfg=d/"config.json"
    family="Segoe UI" if os.name=="nt" else "DejaVu Sans"
    def config(mode,size):
        cfg.write_text("// Synthetic only\n"+json.dumps(dict(theme=mode,lightTheme="solarized",darkTheme="winc-night",ui=dict(font=family,size=size,fontWeight=620),unrelated="not consumed")),encoding="utf8")
    config("light",13)
    f=d/"demo.drawio";f.write_bytes(b'<mxGraphModel page="0" grid="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="a" parent="1" vertex="1" value="Synthetic"><mxGeometry x="100" y="100" width="120" height="60" as="geometry"/></mxCell></root></mxGraphModel>')
    original=f.read_bytes();frame=d/"frame";frame.touch()
    p=subprocess.Popen([str(binary)],cwd=plug,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    def send(m):
        b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
    def rec():
        while True:
            l=p.stdout.readline()
            if not l:raise AssertionError(p.stderr.read().decode())
            if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
            if l==b"\r\n":break
        m=json.loads(p.stdout.read(n))
        if m.get("method")=="winc/setDirty":assert not m["params"]["dirty"] and m["params"]["version"]==0
        assert "not consumed" not in str(m);return m
    def get(method=None,id=None):
        while True:
            m=rec()
            if method and m.get("method")==method or id is not None and m.get("id")==id:return m
            assert "error" not in m,m
    def note(method,params):send(dict(method=method,params=params))
    note("winc/initialize",dict(protocol=1,version="0.4.0",settings={}))
    for tab in (41,42):
        note("winc/pageOpened",dict(page="diagram",tab=tab,path=str(f),width=1698,height=1050))
        r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(f),bytes=len(original),token=tab))))
        get("winc/setDirty");get("winc/render")
    def render(tab=41,scale=1):
        W,H=round(1698*scale),round(1050*scale)
        send(dict(id=99,method="winc/canvasFrame",params=dict(page="diagram",tab=tab,id="canvas",width=W,height=H,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=99),events=[])))
        r=get(id=99)["result"];assert (r["width"],r["height"])==(W,H)
        raw=frame.read_bytes()
        def at(x,y):i=(round(y*scale)*W+round(x*scale))*4;return tuple(raw[i:i+4])
        return at,raw,W,H
    solarized=(253,246,227,255);night=(27,30,36,255)
    a,raw,W,H=render(scale=1.25);assert a(2,100)==solarized and a(1695,100)==solarized and a(500,200)==(255,255,255,255)
    if os.getenv("NATIVE_SOLARIZED_SCREENSHOT"):Image.frombytes("RGBA",(W,H),raw).save(os.environ["NATIVE_SOLARIZED_SCREENSHOT"])
    a,old,W,H=render();assert a(2,100)==solarized
    config("light",17)
    note("winc/settingsChanged",dict(settings=dict(workspaceTheme="follow",followWincFont=True)));get("winc/redrawCanvas");get("winc/redrawCanvas")
    a,new,W,H=render();assert a(2,100)==solarized and new!=old
    for y in range(70,1000):
        i=(y*W+230)*4;j=(y*W+1440)*4;assert new[i:j]==old[i:j],y
    config("dark",13)
    note("winc/settingsChanged",dict(settings=dict(workspaceTheme="follow")));get("winc/redrawCanvas");get("winc/redrawCanvas")
    assert render(41)[0](2,100)==night and render(42)[0](2,100)==night
    # A user's explicitly selected manual color remains in force.
    note("winc/settingsChanged",dict(settings=dict(workspaceTheme="winc-paper",followWincFont=False)));get("winc/redrawCanvas");get("winc/redrawCanvas")
    assert render()[0](2,100)==(247,244,238,255)
    assert f.read_bytes()==original
    note("winc/pageClosed",dict(page="diagram",tab=42));note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: real helper resolves only verified synthetic Winc root, follows custom Solarized, logical UI font-size changes, both tabs, manual override and unchanged document")

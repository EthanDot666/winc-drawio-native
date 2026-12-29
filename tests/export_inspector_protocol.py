#!/usr/bin/env python3
"""Actual packaged Classic helper: followed 13/17/24px fonts, narrow export
inspector at 1.25 DPI, scrolling and untouched document/central canvas."""
import json, os, pathlib, shutil, subprocess, tempfile
from native_common import native_path, Image

root = pathlib.Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as tmp:
    data = pathlib.Path(tmp)/"data"
    plug = data/"plugins"/"dot.drawio-native"
    (plug/"bin").mkdir(parents=True)
    (data/"themes").mkdir()
    binary = plug/"bin"/("drawio-native.exe" if os.name=="nt" else "drawio-native")
    shutil.copyfile(native_path(root), binary); binary.chmod(0o755)
    shutil.copyfile(root/"plugin.json", plug/"plugin.json")
    (data/"themes"/"synthetic.json").write_text(json.dumps(dict(base="winc-day",colors=dict(card="#fdf6e3",frame="#eee8d5",popup="#fdf6e3",text="#586e75",textMuted="#657b83",accent="#268bd2"))),encoding="utf8")
    family = "Segoe UI" if os.name=="nt" else "DejaVu Sans"
    cfg = data/"config.json"
    def config(size):
        cfg.write_text(json.dumps(dict(theme="light",lightTheme="synthetic",ui=dict(font=family,size=size,fontWeight=400))),encoding="utf8")
    config(13)
    f = data/"export.drawio"
    f.write_bytes(b'<mxGraphModel page="0" grid="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="shape" parent="1" vertex="1" value="Synthetic"><mxGeometry x="100" y="100" width="1700" height="756" as="geometry"/></mxCell></root></mxGraphModel>')
    original=f.read_bytes(); frame=data/"frame"; frame.touch()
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
        if m.get("method")=="winc/setDirty":assert not m["params"]["dirty"] and m["params"]["version"]==0,m
        assert m.get("method")!="winc/showInput",m
        return m
    def get(method=None,id=None):
        while True:
            m=rec()
            if (method and m.get("method")==method) or (id is not None and m.get("id")==id):return m
            assert "error" not in m,m
    def note(method,params):send(dict(method=method,params=params))
    note("winc/initialize",dict(protocol=1,version="0.4.0",settings=dict(interfaceLayout="classic",workspaceTheme="follow",followWincFont=True)))
    note("winc/pageOpened",dict(page="diagram",tab=41,path=str(f),width=800,height=420))
    r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(f),bytes=len(original),token=41))))
    get("winc/setDirty");get("winc/render")
    W,H=1000,525
    scale=1.25
    serial=100
    def render(events=None):
        global serial
        serial+=1
        send(dict(id=serial,method="winc/canvasFrame",params=dict(page="diagram",tab=41,id="canvas",width=W,height=H,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=serial),events=events or [])))
        r=get(id=serial)["result"];assert (r["width"],r["height"])==(W,H)
        raw=frame.read_bytes();assert len(raw)==W*H*4
        im=Image.frombytes("RGBA",(W,H),raw)
        assert im.getpixel((W-3,round(125*scale)))==(253,246,227,255)
        return im
    def click(x,y):return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
    def wheel(d):return dict(type="wheel",x=760,y=200,dx=0,dy=d,modifiers=[],buttons=[])
    # The title/tab and footer stay fixed; the entire right body fits inside
    # its 188 logical-pixel minimum width, scrollable independently.
    def inspector(im):return im.crop((round(620*scale),round(103*scale),round(795*scale),round(382*scale)))
    def canvas(im):return im.crop((round(160*scale),round(110*scale),round(600*scale),round(350*scale))).tobytes()
    def dark_ink(im):
        raw=inspector(im).tobytes()
        return sum(1 for i in range(0,len(raw),4) if raw[i]+raw[i+1]+raw[i+2]<520 and raw[i+3]==255)
    before=render(); top=render(click(520,15));assert inspector(before).tobytes()!=inspector(top).tobytes()
    canvas0=canvas(top)
    prior=None
    for size in (13,17,24):
        if size!=13:
            config(size);note("winc/settingsChanged",dict(settings=dict(workspaceTheme="follow",followWincFont=True)));get("winc/redrawCanvas")
        top=render([wheel(-65)]*24);assert canvas(top)==canvas0 and dark_ink(top)>100
        sig=inspector(top).tobytes()
        if prior is not None:assert prior!=sig,"followed font not visible"
        prior=sig
        mid=render([wheel(50)]*3);assert inspector(mid).tobytes()!=sig and canvas(mid)==canvas0
        if size==13 and os.getenv("ND_EXPORT_INSPECTOR_CONTROLS"):
            mid.save(os.environ["ND_EXPORT_INSPECTOR_CONTROLS"])
        bottom=render([wheel(65)]*24);assert inspector(bottom).tobytes()!=sig and canvas(bottom)==canvas0 and dark_ink(bottom)>100
        assert inspector(render()).tobytes()==inspector(bottom).tobytes(),"scroll did not settle"
        if size==24 and os.getenv("ND_EXPORT_INSPECTOR_SCREENSHOT"):
            bottom.save(os.environ["ND_EXPORT_INSPECTOR_SCREENSHOT"])
        assert inspector(render([wheel(-65)]*24)).tobytes()==sig,"scroll not reversible"
        assert f.read_bytes()==original
    note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: actual followed 13/17/24px Classic export inspector at 1.25 DPI, independent reversible scroll and unchanged central canvas/source/dirty version")

#!/usr/bin/env python3
"""Actual packaged helper: themed full-root frames and DPI splitter events."""
import json, pathlib, subprocess, tempfile, os
from native_common import native_path, Image
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
allow_dirty=True
def send(m):
    b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def rec():
    while True:
        l=p.stdout.readline()
        if not l:raise AssertionError(p.stderr.read().decode())
        if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
        if l==b"\r\n":break
    m=json.loads(p.stdout.read(n))
    if m.get("method")=="winc/setDirty":
        assert allow_dirty and m["params"]["dirty"]==False and m["params"]["version"]==0,m
    assert m.get("method")!="winc/openFile",m
    return m
def get(method=None,id=None):
    while True:
        m=rec()
        if method and m.get("method")==method or id is not None and m.get("id")==id:return m
        assert "error" not in m,m
def note(m,params):send(dict(method=m,params=params))
def drag(x,to,y=300):
    return [dict(type="down",button="left",x=x,y=y,clicks=1,buttons=["left"]),dict(type="move",x=to,y=y,buttons=["left"]),dict(type="up",button="left",x=to,y=y,buttons=[])]
def click(x,y):return drag(x,x,y)
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp);f=d/"synthetic.drawio";f.write_bytes(b'<mxGraphModel page="1" grid="0" pageWidth="600" pageHeight="400"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="A" vertex="1" parent="1" value="Start"><mxGeometry x="160" y="150" width="100" height="60" as="geometry"/></mxCell><mxCell id="B" vertex="1" parent="1" value="Finish"><mxGeometry x="320" y="150" width="100" height="60" as="geometry"/></mxCell><mxCell id="C" edge="1" parent="1" source="A" target="B"><mxGeometry relative="1" as="geometry"/></mxCell></root></mxGraphModel>')
    original=f.read_bytes();frame=d/"frame";frame.touch()
    note("winc/initialize",dict(protocol=1,version="0.4.0",settings=dict(workspaceTheme="winc-paper")))
    def open_tab(tab):
        note("winc/pageOpened",dict(page="diagram",tab=tab,path=str(f),width=1698,height=1050))
        r=get("winc/readFile");assert r["params"]["tab"]==tab
        send(dict(id=r["id"],result=dict(content=dict(path=str(f),bytes=len(original),token=tab))))
        get("winc/setDirty");nodes=get("winc/render")["params"]["nodes"];assert len(nodes)==1 and "height" not in nodes[0]
    open_tab(41);open_tab(42);allow_dirty=False
    def render(tab=41,w=1698,h=1050,dpi=1,events=None):
        W,H=round(w*dpi),round(h*dpi)
        send(dict(id=99,method="winc/canvasFrame",params=dict(page="diagram",tab=tab,id="canvas",width=W,height=H,scale=dpi,format="rgbaFile",target=dict(path=str(frame),token=99),events=events or [])))
        r=get(id=99)["result"];assert (r["width"],r["height"])==(W,H)
        data=frame.read_bytes()
        def at(x,y):
            i=(round(y*dpi)*W+round(x*dpi))*4;return tuple(data[i:i+4])
        return at,data,W,H
    warm=(247,244,238,255)
    dark=(27,30,36,255)
    def check_sides(at,w,l,r,bg):
        # Sample a blank part of the sidebars, away from button labels.
        if l:
            assert at(2,700)==bg and at(l-7,700)==bg,(w,l,r,at(2,700),at(l-7,700))
            assert at(l+7,700)!=bg,(w,l,r,"left")
        else:assert at(2,700)!=bg,(w,l,r,"left folded")
        if r:
            assert at(w-3,700)==bg and at(w-r+7,700)==bg,(w,l,r,"right")
            assert at(w-r-7,700)!=bg,(w,l,r,"right")
        else:assert at(w-3,700)!=bg,(w,l,r,"right folded")
    a,_,_,_=render();check_sides(a,1698,220,250,warm)
    # At DPR 1.25 host events are logical coordinates; both edges move exactly.
    a,_,_,_=render(dpi=1.25,events=drag(220,340));check_sides(a,1698,340,250,warm)
    a,raw,W,H=render(dpi=1.25,events=drag(1448,1280));check_sides(a,1698,340,418,warm)
    assert a(800,10)==(252,250,246,255) and a(800,500)==(255,255,255,255)
    assert set(raw[3::4])=={255}
    if os.getenv("NATIVE_THEME_SCREENSHOT"):Image.frombytes("RGBA",(W,H),raw).save(os.environ["NATIVE_THEME_SCREENSHOT"])
    a,_,_,_=render(events=click(20,48));check_sides(a,1698,0,418,warm)
    a,_,_,_=render(events=click(20,48));check_sides(a,1698,340,418,warm)
    a,_,_,_=render(events=click(1675,48));check_sides(a,1698,340,0,warm)
    a,_,_,_=render(events=click(1675,48));check_sides(a,1698,340,418,warm)
    render(w=430,h=360)
    a,_,_,_=render();check_sides(a,1698,340,418,warm)
    a,_,_,_=render(tab=42);check_sides(a,1698,220,250,warm)
    note("winc/settingsChanged",dict(settings=dict(workspaceTheme="winc-night")))
    get("winc/redrawCanvas");get("winc/redrawCanvas")
    a,raw,W,H=render();check_sides(a,1698,340,418,dark)
    assert a(800,10)==(35,39,46,255) and a(800,500)==(255,255,255,255)
    if os.getenv("NATIVE_DARK_SCREENSHOT"):Image.frombytes("RGBA",(W,H),raw).save(os.environ["NATIVE_DARK_SCREENSHOT"])
    # No dirty/model version notification occurred from either theme or layout.
    assert f.read_bytes()==original
    note("winc/pageClosed",dict(page="diagram",tab=42));note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: live preset theme changes, white paper, DPR 1.25 splitter drag, both folds, narrow restore, isolated tab widths, opaque pixels, no model edits")

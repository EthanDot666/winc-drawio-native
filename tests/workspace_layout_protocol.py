#!/usr/bin/env python3
"""Real helper workspace default/migration, full root, DPI and SVG preview."""
import json,pathlib,subprocess,tempfile,os
from native_common import native_path,Image
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
def send(m):
    b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def rec():
    while True:
        l=p.stdout.readline()
        if not l:raise AssertionError(p.stderr.read().decode())
        if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
        if l==b"\r\n":break
    m=json.loads(p.stdout.read(n));assert m.get("method")!="winc/openFile",m
    return m
def get(method=None,id=None):
    while True:
        m=rec()
        if method and m.get("method")==method or id is not None and m.get("id")==id:return m
        assert "error" not in m,m
def note(method,params):send(dict(method=method,params=params))
def rootcanvas(m):
    nodes=m["params"]["nodes"];assert len(nodes)==1 and nodes[0]["type"]=="canvas" and "height" not in nodes[0],nodes
def click(x,y):return [dict(type="down",button="left",x=x,y=y,clicks=1,buttons=["left"]),dict(type="up",button="left",x=x,y=y,buttons=[])]
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp);f=d/"test.drawio.svg";f.write_bytes((root/"tests/fixtures/official-container-selection.drawio.svg").read_bytes());orig=f.read_bytes()
    frame=d/"frame";frame.touch()
    note("winc/initialize",dict(protocol=1,version="0.4.0",settings={}))
    def read(tab):
        r=get("winc/readFile");assert r["params"]["tab"]==tab
        send(dict(id=r["id"],result=dict(content=dict(path=str(f),bytes=len(orig),token=tab))))
    def open_tab(tab):
        note("winc/pageOpened",dict(page="diagram",tab=tab,path=str(f),width=1698,height=1050))
        read(tab);get("winc/setDirty");rootcanvas(get("winc/render"))
    def render(w=1698,h=1050,dpi=1,events=None):
        W,H=round(w*dpi),round(h*dpi)
        send(dict(id=99,method="winc/canvasFrame",params=dict(page="diagram",tab=41,id="canvas",width=W,height=H,scale=dpi,format="rgbaFile",target=dict(path=str(frame),token=99),events=events or [])))
        r=get(id=99)["result"];assert (r["width"],r["height"])==(W,H)
        return frame.read_bytes(),W,H
    def validate(data,W,H,dpi,dark=False):
        def at(x,y):
            i=(round(y*dpi)*W+round(x*dpi))*4;return tuple(data[i:i+4])
        w=W/dpi;h=H/dpi
        bg=(38,40,44,255) if dark else (240,242,244,255)
        assert at(2,100)==at(w-2,100)==bg
        assert at(w/2,40)!=at(w/2,100) or at(w/2,h/2)!=bg
        assert len(data)==W*H*4
    open_tab(41)
    data,W,H=render();validate(data,W,H,1)
    if os.getenv("NATIVE_WORKSPACE_SCREENSHOT"):Image.frombytes("RGBA",(W,H),data).save(os.environ["NATIVE_WORKSPACE_SCREENSHOT"])
    data,W,H=render(1200,800,1.25);validate(data,W,H,1.25)
    render(430,360)
    # A persisted legacy native choice must stay workspace, not top-only shelf.
    note("winc/settingsChanged",dict(settings=dict(interfaceLayout="native",workspaceTheme="dark")));get("winc/redrawCanvas")
    data,W,H=render();validate(data,W,H,1,True)
    open_tab(42)
    # Removed menu must send no host openFile, even for stale events.
    note("winc/action",dict(action="open-svg-text",context=dict(source="menu",target="file",path=str(f))))
    send(dict(id=991,method="harness/barrier",params={}));assert "error" in get(id=991)
    # Classic fallback preview now exists in default workspace too.
    render(events=click(1698-480,15));read(41)
    nodes=get("winc/render")["params"]["nodes"]
    assert any(n.get("id")=="return-diagram" for n in nodes) and any(n.get("type")=="image" for n in nodes)
    note("winc/click",dict(tab=41,page="diagram",id="return-diagram"));rootcanvas(get("winc/render"));get("winc/redrawCanvas")
    assert f.read_bytes()==orig
    note("winc/pageClosed",dict(page="diagram",tab=42));note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: full root canvas, legacy migration, full three-column pixels, DPI, manual dark chrome, SVG preview and no obsolete openFile action")

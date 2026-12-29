#!/usr/bin/env python3
"""Optional compact node tree, two independent tabs, inline SVG preview and retired source menu."""
import json,pathlib,subprocess,tempfile,xml.etree.ElementTree as ET
from native_common import native_path
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
trees={}
def send(m):
    b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def rec():
    while True:
        line=p.stdout.readline()
        if not line:raise AssertionError(p.stderr.read().decode())
        if line.lower().startswith(b"content-length:"):n=int(line.split(b":")[1])
        if line==b"\r\n":break
    m=json.loads(p.stdout.read(n))
    assert m.get("method")!="winc/openFile",m
    if m.get("method")=="winc/render":
        f=m["params"];trees[f["tab"]]=f["nodes"]
    elif m.get("method")=="winc/update":
        f=m["params"]
        def replace(x):
            if x.get("id")==f["id"]:return f["node"]
            if "children" in x:x["children"]=[replace(c) for c in x["children"]]
            return x
        trees[f["tab"]]=[replace(x) for x in trees[f["tab"]]]
    return m
def note(m,params):send(dict(method=m,params=params))
def get(method=None,id=None):
    while True:
        m=rec()
        if method and m.get("method")==method or id is not None and m.get("id")==id:return m
        assert "error" not in m,m
def barrier():send(dict(id=991,method="harness/barrier",params={}));assert "error" in get(id=991)
def node(tab,id):
    def walk(x):
        if x.get("id")==id:return x
        for c in x.get("children",[]):
            n=walk(c)
            if n:return n
    for x in trees[tab]:
        n=walk(x)
        if n:return n
    raise AssertionError((tab,id))
def click(tab,id):note("winc/click",dict(tab=tab,page="diagram",id=id));get("winc/redrawCanvas")
with tempfile.TemporaryDirectory() as td:
    d=pathlib.Path(td);f=d/"fixture.drawio.svg";f.write_bytes((root/"tests/fixtures/official-container-selection.drawio.svg").read_bytes());original=f.read_bytes()
    plain=d/"other.drawio";plain.write_text("")
    note("winc/initialize",dict(protocol=1,version="0.4.0",settings=dict(interfaceLayout="compact")))
    def load(tab,src,w=1698,h=1050):
        note("winc/pageOpened",dict(tab=tab,page="diagram",path=str(src),width=w,height=h))
        r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(src),bytes=src.stat().st_size,token=tab))))
        get("winc/setDirty");get("winc/render")
    load(41,f);load(42,plain)
    for tab in (41,42):
        assert len(node(tab,"nd-main")["children"])==1
        assert node(tab,"nd-main")["children"][0]["id"]=="canvas"
        assert node(tab,"canvas")["height"]==938
    click(42,"nd:toolbar:toggleShapes");assert node(42,"nd-main")["children"][1]["id"]=="canvas"
    assert len(node(41,"nd-main")["children"])==1
    note("winc/pageResized",dict(page="diagram",tab=42,width=430,height=360));barrier()
    assert node(42,"nd-main")["children"][1]["id"]=="canvas"
    # Preview uses the actual saved SVG; clean diagram session retained.
    note("winc/click",dict(tab=41,page="diagram",id="nd:toolbar:previewSavedSVG"))
    r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(f),bytes=len(original),token=41))))
    get("winc/render");assert node(41,"return-diagram")["type"]=="button"
    note("winc/click",dict(tab=41,page="diagram",id="return-diagram"));get("winc/render");get("winc/redrawCanvas")
    assert node(41,"canvas")["type"]=="canvas" and f.read_bytes()==original
    note("winc/action",dict(action="open-svg-text",context=dict(source="menu",target="file",path=str(f))))
    barrier() # legacy action is intentionally ignored
    # Raw text action must never mutate either open diagram.
    note("winc/action",dict(action="delete",version=99,context=dict(source="key",target="editor",path=str(plain))))
    barrier()
    assert f.read_bytes()==original and plain.read_bytes()==b""
    note("winc/pageClosed",dict(page="diagram",tab=42));note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: full effective canvas default, compact vertical shelf, independent tabs, saved SVG fallback/return and removed unsafe menu action")

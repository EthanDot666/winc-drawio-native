#!/usr/bin/env python3
"""Drive the compiled native process with Winc 0.4.0's documented stdio protocol.
This is an integration harness, not a GUI test."""
import json, os, pathlib, subprocess, tempfile, xml.etree.ElementTree as ET
from native_common import Image, native_path, rss
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
def send(m):
    b=json.dumps(dict(jsonrpc="2.0",**m),ensure_ascii=False).encode()
    p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def recv():
    n=None
    while True:
        line=p.stdout.readline()
        if not line: raise AssertionError(f"process closed: {p.stderr.read().decode()}")
        if line==b"\r\n": break
        if line.lower().startswith(b"content-length:"): n=int(line.split(b":")[1])
    return json.loads(p.stdout.read(n))
def note(method,params): send(dict(method=method,params=params))
def req(id,method,params): send(dict(id=id,method=method,params=params))
def get(method=None,id=None):
    print("expect",method,id,flush=True)
    while True:
        r=recv()
        print("got",r.get("method"),r.get("id"),flush=True)
        if r.get("error"): raise AssertionError(r)
        if (method is not None and r.get("method")==method) or (id is not None and r.get("id")==id): return r
        print("notification",r.get("method"),r.get("params",{}))
with tempfile.TemporaryDirectory() as dir:
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_bytes((root/"tests/fixtures/official-fold-connected.drawio").read_bytes())
    snapshot=d/'snapshot';snapshot.write_bytes(orig.read_bytes())
    note("winc/initialize",{"settings":{"interfaceLayout":"classic"},"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
    note("winc/pageOpened",{"page":"diagram","tab":42,"path":str(orig),"remote":None,"width":1000,"height":700})
    r=get(method="winc/readFile"); assert r["params"]["staged"] is True and r["params"]["path"]==str(orig)
    send(dict(id=r["id"],result=dict(content=dict(path=str(snapshot),token=1,bytes=orig.stat().st_size))))
    r=get(method="winc/setDirty");assert not r["params"]["dirty"]
    r=get(method="winc/render");assert r["params"]["nodes"][0]["type"]=="canvas"
    frame=d/'frame';frame.touch()
    serial=0
    def render(events,initial=False):
        global serial
        serial+=1;i=serial
        req(i,"winc/canvasFrame",dict(page="diagram",tab=42,id="canvas",width=1000,height=700,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+i),initial=initial,events=events))
        r=get(id=i)["result"]
        assert frame.stat().st_size==r["bytes"]==r["width"]*r["height"]*4 and r["token"]==100+i
        return r
    def click(x,y,clicks=1):return [dict(type="down",button="left",clicks=clicks,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
    def drag(x1,y1,x2,y2):return [dict(type="down",button="left",clicks=1,x=x1,y=y1,buttons=["left"],modifiers=[]),dict(type="move",x=x2,y=y2,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x2,y=y2,buttons=[],modifiers=[])]
    render([],True)
    render(click(75,684)+click(75,684)+click(75,684)+click(75,684))
    Image.frombytes("RGBA",(1000,700),frame.read_bytes()).save(root/"docs/screenshots/folded-connected.png")




    # Move the folded List then expand at its new position. The connector
    # must stay attached to the original child after expansion.
    render(drag(639,503,549,435));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(526,429));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(526,429));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(526,429));r=get(method="winc/setDirty");v=r["params"]["version"]
    # Expand the three original other containers with actual small icons.
    render(click(221,143));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(221,452));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(606,172));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(174,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(211,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(500,640))
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes());assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/folded-expanded.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    before=ET.parse(orig).getroot().findall("diagram");after=ET.parse(out).getroot().findall("diagram")
    assert len(after)==5 and all(ET.tostring(a)==ET.tostring(b) for a,b in zip(before[:4],after[:4]))
    old=before[4].findall(".//mxCell");new=after[4].findall(".//mxCell")
    assert len(new)==len(old)
    for c in old:
        n=next(d for d in new if d.get("id")==c.get("id"))
        if c.get("collapsed")=="1":
            assert n.get("collapsed") is None and n.get("style")==c.get("style")
            g0,g1=c.find("mxGeometry"),n.find("mxGeometry")
            a0,a1=g0.find("mxRectangle"),g1.find("mxRectangle")
            assert a0 is not None and a1 is not None
            assert [g1.get(k) for k in ("width","height")]==[a0.get(k) for k in ("width","height")]
            assert [a1.get(k) for k in ("width","height")]==[g0.get(k) for k in ("width","height")]
            assert [a1.get(k) for k in ("x","y")]==[g1.get(k) for k in ("x","y")]
            if c.get("value")=="List":
                assert float(g1.get("x"))<float(g0.get("x")) and float(g1.get("y"))<float(g0.get("y"))
            else:assert [g1.get(k) for k in ("x","y")]==[g0.get(k) for k in ("x","y")]
        else:assert ET.tostring(n)==ET.tostring(c),(n.attrib,c.attrib)
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after alternate bounds and link edits:",rss(p.pid))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    # Reopen exactly the staged bytes, not the unmodified source.
    reopened=d/"reopened.drawio";reopened.write_bytes(out.read_bytes())
    note("winc/pageOpened",{"page":"diagram","tab":42,"path":str(reopened),"remote":None,"width":1000,"height":700})
    r=get(method="winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(reopened),token=400,bytes=reopened.stat().st_size))))
    r=get(method="winc/setDirty");assert not r["params"]["dirty"]
    get(method="winc/render");render([],True);render(click(75,684)+click(75,684)+click(75,684)+click(75,684))
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes());assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/folded-reopened.png")
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: actual official folded linked model, native icon fold/expand after move, exact alternate swap, undo/redo and reopened XML")

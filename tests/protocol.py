#!/usr/bin/env python3
"""Drive the compiled native process with Winc 0.4.0's documented stdio protocol.
This is an integration harness, not a GUI test."""
import json, os, pathlib, subprocess, tempfile, xml.etree.ElementTree as ET
from PIL import Image
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([str(root/'bin/drawio-native')],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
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
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_text("")
    snapshot=d/'snapshot';snapshot.write_bytes(orig.read_bytes())
    note("winc/initialize",{"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
    note("winc/pageOpened",{"page":"diagram","tab":42,"path":str(orig),"remote":None,"width":1000,"height":700})
    r=get(method="winc/readFile"); assert r["params"]["staged"] is True and r["params"]["path"]==str(orig)
    send(dict(id=r["id"],result=dict(content=dict(path=str(snapshot),token=1,bytes=0))))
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
    render(drag(34,140,315,215))
    r=get(method="winc/setDirty");v=r["params"]["version"];assert r["params"]["dirty"]
    render(click(315,215,2))
    r=get(method="winc/showInput");send(dict(id=r["id"],result={"value":"Input / 输入"}))
    r=get(method="winc/setDirty");v=r["params"]["version"]
    get(method="winc/redrawCanvas")
    render(drag(34,204,585,215))
    r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(585,215,2))
    r=get(method="winc/showInput");send(dict(id=r["id"],result={"value":"Output / 输出"}))
    r=get(method="winc/setDirty");v=r["params"]["version"];get(method="winc/redrawCanvas")
    # Right property panel: directly change fill and font size.
    render(click(920,149))
    r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(883,80)+click(960,204))
    r=get(method="winc/setDirty");v=r["params"]["version"]
    # Arrange tab: exact numeric geometry through native host input.
    render(click(960,80)+click(924,216))
    r=get(method="winc/showInput");send(dict(id=r["id"],result={"value":"100"}))
    # Setting width to its existing value may be a no-op; use the redraw confirmation.
    get(method="winc/setDirty");get(method="winc/redrawCanvas")
    render(click(315,215)+drag(383,215,585,215))
    r=get(method="winc/setDirty");v=r["params"]["version"]
    # Save into Winc-owned temporary output, never write original file directly.
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==b""
    graph=ET.parse(out).getroot();cells=graph.findall(".//mxCell");assert len([x for x in cells if x.get("vertex")=="1"])==2 and len([x for x in cells if x.get("edge")=="1"])==1
    assert sorted(x.get("value","") for x in cells if x.get("vertex")=="1")==["Input / 输入","Output / 输出"]
    edge=next(x for x in cells if x.get("edge")=="1")
    assert "exitX=1" in edge.get("style") and "entryX=" in edge.get("style")
    c=next(x for x in cells if x.get("value")=="Output / 输出")
    assert "fillColor=#d5e8d4" in c.get("style") and "fontSize=13" in c.get("style")
    assert c.find("mxGeometry").get("width")=="100"
    orig.write_bytes(out.read_bytes())
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    # Deselect export/preview.
    r=render(click(810,80)+click(585,215));im=Image.frombytes("RGBA",(r["width"],r["height"]),frame.read_bytes());im.save(root.parent/"native-canvas-test.png")
    (root.parent/"fixture.drawio").write_bytes(orig.read_bytes())
    print("RSS after active canvas:",next((x.strip() for x in pathlib.Path(f"/proc/{p.pid}/status").read_text().splitlines() if x.startswith("VmRSS:")),"unavailable"))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5)
    assert p.returncode==0
print("PASS: live native binary: staged read, canvas drawing, editable labels, connected shapes, staged save, confirmation, shutdown")

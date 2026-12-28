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
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_bytes((root/"tests/fixtures/official-endpoint-segment.drawio").read_bytes())
    snapshot=d/'snapshot';snapshot.write_bytes(orig.read_bytes())
    note("winc/initialize",{"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
    note("winc/pageOpened",{"page":"diagram","tab":42,"path":str(orig),"remote":None,"width":1400,"height":900})
    r=get(method="winc/readFile"); assert r["params"]["staged"] is True and r["params"]["path"]==str(orig)
    send(dict(id=r["id"],result=dict(content=dict(path=str(snapshot),token=1,bytes=orig.stat().st_size))))
    r=get(method="winc/setDirty");assert not r["params"]["dirty"]
    r=get(method="winc/render");assert r["params"]["nodes"][0]["type"]=="canvas"
    frame=d/'frame';frame.touch()
    serial=0
    def render(events,initial=False):
        global serial
        serial+=1;i=serial
        req(i,"winc/canvasFrame",dict(page="diagram",tab=42,id="canvas",width=1400,height=900,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+i),initial=initial,events=events))
        r=get(id=i)["result"]
        assert frame.stat().st_size==r["bytes"]==r["width"]*r["height"]*4 and r["token"]==100+i
        return r
    def click(x,y,clicks=1):return [dict(type="down",button="left",clicks=clicks,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
    def drag(x1,y1,x2,y2):return [dict(type="down",button="left",clicks=1,x=x1,y=y1,buttons=["left"],modifiers=[]),dict(type="move",x=x2,y=y2,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x2,y=y2,buttons=[],modifiers=[])]
    render([],True)
    # fit view is 125%, Pan=(228.75,123.25) on a 1400×900 canvas.
    # Select the final horizontal edge segment and drag its midpoint up.
    render(click(795,848))
    render(drag(794,848,794,813))
    r=get(method="winc/setDirty");v=r["params"]["version"]
    # Source and free target remain fixed; reconnect to grouped control child.
    render(drag(954,773,910,300))
    r=get(method="winc/setDirty");v=r["params"]["version"]
    # Choose open start and diamond end directly from contextual style controls.
    render(click(1288,452));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(1326,508));r=get(method="winc/setDirty");v=r["params"]["version"]
    render([])
    Image.frombytes("RGBA",(1400,900),frame.read_bytes()).save(root/"docs/screenshots/connector-controls.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    g=ET.parse(out).getroot();c=g.find(".//mxCell[@id='cross']")
    print("edge",c.attrib)
    print(ET.tostring(c.find("mxGeometry")).decode())
    assert c.get("source")=="fifo" and c.get("target")=="control" and c.get("parent")=="signals"
    assert "startArrow=open" in c.get("style") and "endArrow=diamond" in c.get("style")
    assert c.find(".//mxPoint[@as='targetPoint']") is None
    assert g.find(".//mxCell[@id='control']").get("parent")=="group"
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after connector edits:",next((x.strip() for x in pathlib.Path(f"/proc/{p.pid}/status").read_text().splitlines() if x.startswith("VmRSS:")),"unavailable"))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: native connector protocol, segment edit, reconnect, markers and staged save")

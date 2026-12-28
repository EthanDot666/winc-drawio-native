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
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_bytes((root/"tests/fixtures/official-page-settings.drawio").read_bytes())
    # First page is the real original-editor download; second is synthetic,
    # deliberately different, to verify cross-page preservation.
    tree=ET.parse(orig);second=ET.fromstring('<diagram id="second" name="Second"><mxGraphModel grid="1" gridSize="15" page="0" pageWidth="400" pageHeight="300" background="#fff2cc" unknownPage="preserved"><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel></diagram>')
    tree.getroot().append(second);tree.write(orig,encoding="utf-8")
    snapshot=d/'snapshot';snapshot.write_bytes(orig.read_bytes())
    note("winc/initialize",{"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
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
    render(click(835,146));r=get(method="winc/setDirty");v=r["params"]["version"]
    def prompt(x,y,value,old):
        render(click(x,y));r=get(method="winc/showInput")
        assert r["params"]["value"]==old,r
        send(dict(id=r["id"],result={"value":value}))
        r=get(method="winc/setDirty");version=r["params"]["version"];get(method="winc/redrawCanvas")
        return version
    v=prompt(940,146,"35","20")
    render(click(887,185));r=get(method="winc/setDirty");v=r["params"]["version"]
    v=prompt(887,226,"#ffeeaa","light-dark(#E8F1FF,#121212)")
    render(click(887,333));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(835,404));r=get(method="winc/setDirty");v=r["params"]["version"]
    v=prompt(940,290,"900","1654")
    # Undo/redo a real model property; after redo it must be restored.
    render(click(177,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(210,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    # Return to the paper view, and perform view-only operations.
    render(click(887,185));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(887,465))
    render(click(141,48))
    render([dict(type="down",button="middle",clicks=1,x=480,y=600,buttons=["middle"],modifiers=[]),dict(type="move",x=510,y=580,buttons=["middle"],modifiers=[]),dict(type="up",button="middle",x=510,y=580,buttons=[],modifiers=[])])
    # Switch to a second page, verify the document remains clean from mere
    # selection and inspect native panel default values; switch back.
    render(click(75,684))
    render(click(940,146));r=get(method="winc/showInput");assert r["params"]["value"]=="15",r;send(dict(id=r["id"],result={}))
    render(click(48,684))
    render(click(887,465));render([])
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes())
    assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/page-view.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    a,b=ET.parse(orig).getroot(),ET.parse(out).getroot()
    first=b.find("diagram/mxGraphModel");origFirst=a.find("diagram/mxGraphModel")
    assert all(first.get(k)==val for k,val in {"grid":"1","gridSize":"35","page":"1","pageWidth":"1169","pageHeight":"900","background":"light-dark(#ffeeaa,#121212)"}.items()),first.attrib
    assert ET.tostring(first.find("root"))==ET.tostring(origFirst.find("root"))
    assert all(first.get(k)==origFirst.get(k) for k in origFirst.attrib if k not in {"grid","gridSize","page","pageWidth","pageHeight","background"})
    assert ET.tostring(a.find("diagram[@id='second']"))==ET.tostring(b.find("diagram[@id='second']"))
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after page changes:",next((x.strip() for x in pathlib.Path(f"/proc/{p.pid}/status").read_text().splitlines() if x.startswith("VmRSS:")),"unavailable"))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: actual official page, grid, paper size/orientation, background, undo/redo, page independence, opaque frame and staged save")

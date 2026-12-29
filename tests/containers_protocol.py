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
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_bytes((root/"tests/fixtures/official-containers-list.drawio").read_bytes())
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
    Image.frombytes("RGBA",(1000,700),frame.read_bytes()).save(root/"docs/screenshots/containers-list.png")


    # Move Vertical Container through its title. All original children must
    # retain their exact parent-relative geometry.
    render(drag(645,171,622,145));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(174,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(211,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    # Edit a List row label and try to drag it (stack geometry is protected).
    render(click(520,452,2));r=get(method="winc/showInput")
    send(dict(id=r["id"],result={"value":"Updated Item 1"}));r=get(method="winc/setDirty");v=r["params"]["version"];get(method="winc/redrawCanvas")
    render(drag(520,452,670,510))
    # Append a verified compatible stack-layout row by dragging the palette.
    render(click(70,86));r=get(method="winc/showInput");send(dict(id=r["id"],result={"value":"列表项"}));get(method="winc/redrawCanvas")
    render(drag(34,140,560,525));r=get(method="winc/setDirty");v=r["params"]["version"]
    # Drop a rectangle inside the bottom region of the ordinary container.
    render(click(70,86));r=get(method="winc/showInput");send(dict(id=r["id"],result={"value":"正方形"}));get(method="winc/redrawCanvas")
    render(drag(34,140,310,285));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(650,570))
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes());assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/containers-list-edited.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    before=ET.parse(orig).getroot().findall("diagram");after=ET.parse(out).getroot().findall("diagram")
    assert len(after)==5 and all(ET.tostring(a)==ET.tostring(b) for a,b in zip(before[:4],after[:4]))
    old=before[4].findall(".//mxCell");new=after[4].findall(".//mxCell")
    assert len(new)==len(old)+2,(len(old),len(new))
    old_parent=next(c for c in old if c.get("value")=="Vertical Container");old_list=next(c for c in old if c.get("value")=="List")
    old_row=next(c for c in old if c.get("value")=="Item 1");empty=next(c for c in old if "swimlane;swimlaneCorners=1;startSize=0;"==c.get("style"))
    for c in old:
        n=next(d for d in new if d.get("id")==c.get("id"))
        if c is old_parent:
            assert n.get("style")==c.get("style") and n.find("mxGeometry").get("x")!=c.find("mxGeometry").get("x")
        elif c is old_list:
            assert n.get("style")==c.get("style") and n.find("mxGeometry").get("height")=="180"
        elif c is old_row:
            assert n.get("value")=="Updated Item 1" and ET.tostring(n.find("mxGeometry"))==ET.tostring(c.find("mxGeometry"))
        else:assert ET.tostring(c)==ET.tostring(n),(c.attrib,n.attrib)
    added=[c for c in new if c.get("id","").startswith("dot-")]
    assert len(added)==2
    row=next(c for c in added if c.get("parent")==old_list.get("id"));assert row.get("value")=="List Item" and row.find("mxGeometry").get("y")=="150" and row.find("mxGeometry").get("width")=="140"
    rect=next(c for c in added if c.get("parent")==empty.get("id"));assert rect.get("vertex")=="1"
    assert 0<=float(rect.find("mxGeometry").get("x"))<=80 and 0<=float(rect.find("mxGeometry").get("y"))<=140
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after container/list edits:",rss(p.pid))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: official container and list fixture; parent move undo/redo, locked list geometry, label edit, append & child insert, untouched original nodes")

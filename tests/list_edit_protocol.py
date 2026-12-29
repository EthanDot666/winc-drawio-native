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
    Image.frombytes("RGBA",(1000,700),frame.read_bytes()).save(root/"docs/screenshots/list-edit-before.png")



    # Reorder Item 1 after Item 3, enlarge its height, then delete Item 2.
    render(drag(520,452,520,515));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(drag(563,523,563,547));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(520,452)+click(249,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    # Row width handle drives all rows and the parent width.
    render(click(520,490)+drag(629,492,676,492));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(174,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(211,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(685,600))
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes());assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/list-edit-after.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    before=ET.parse(orig).getroot().findall("diagram");after=ET.parse(out).getroot().findall("diagram")
    assert len(after)==5 and all(ET.tostring(a)==ET.tostring(b) for a,b in zip(before[:4],after[:4]))
    old=before[4].findall(".//mxCell");new=after[4].findall(".//mxCell")
    assert len(new)==len(old)-1
    parent=next(c for c in old if c.get("value")=="List");new_parent=next(c for c in new if c.get("id")==parent.get("id"))
    rows=[c for c in new if c.get("parent")==parent.get("id")]
    assert [c.get("value") for c in rows]==["Item 3","Item 1","List Item"],[c.attrib for c in rows]
    assert all(c.get("id")==next(d for d in old if d.get("value")==c.get("value")).get("id") for c in rows)
    dims=[{k:float(c.find("mxGeometry").get(k)) for k in ("y","width","height")} for c in rows]
    # At 94% zoom, drag increments are within one diagram point of official.
    w=float(new_parent.find("mxGeometry").get("width"));h=float(new_parent.find("mxGeometry").get("height"))
    assert 187<w<192 and 143<h<147 and 53<dims[1]["height"]<57,(w,h,dims)
    assert abs(dims[0]["y"]-30)<.01 and abs(dims[1]["y"]-60)<.01 and abs(dims[2]["y"]-(60+dims[1]["height"]))<.02,dims
    assert all(abs(d["width"]-w)<.01 for d in dims) and abs(sum(d["height"] for d in dims)+30-h)<.03,dims
    for c in old:
        if c.get("id")==parent.get("id") or c.get("parent")==parent.get("id"):continue
        assert ET.tostring(c)==ET.tostring(next(d for d in new if d.get("id")==c.get("id")))
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after list reorder/resize/delete:",rss(p.pid))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: native stack List row drag reorder, linked width and height, deletion, undo/redo, stable IDs and untouched XML")

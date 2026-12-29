#!/usr/bin/env python3
"""Open the file produced by the real official web editor, edit its existing
connector via the compiled native protocol, save via Winc staging, and emit a
synthetic file for manual reopen in the upstream editor."""
import json,pathlib,subprocess,tempfile,xml.etree.ElementTree as ET,sys
from native_common import Image, native_path, rss
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
def send(msg):
    b=json.dumps(dict(jsonrpc="2.0",**msg)).encode()
    p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def read():
    n=None
    while True:
        l=p.stdout.readline()
        if not l:raise RuntimeError(p.stderr.read().decode())
        if l==b"\r\n":break
        if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
    r=json.loads(p.stdout.read(n))
    if r.get("error"):raise AssertionError(r)
    return r
def get(method=None,id=None):
    while True:
        r=read()
        if (method and r.get("method")==method) or (id is not None and r.get("id")==id):return r
def note(method,params):send(dict(method=method,params=params))
def click(x,y,n=1):
    return [dict(type="down",button="left",clicks=n,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
def drag(a,b):
    return [dict(type="down",button="left",x=a[0],y=a[1],buttons=["left"],modifiers=[]),
    dict(type="move",x=b[0],y=b[1],buttons=["left"],modifiers=[]),dict(type="up",button="left",x=b[0],y=b[1],buttons=[],modifiers=[])]
with tempfile.TemporaryDirectory() as t:
    d=pathlib.Path(t);original=d/'original.drawio';data=(root/'tests/fixtures/official-editor-connector.drawio').read_bytes();original.write_bytes(data)
    snapshot=d/'snapshot';snapshot.write_bytes(data);frame=d/'frame';frame.touch();staged=d/'staged';staged.touch()
    note("winc/initialize",dict(settings={"interfaceLayout":"classic"},protocol=1,version="0.4.0",locale="en-US",capabilities={"canvas":{"version":1}}))
    note("winc/pageOpened",dict(page="diagram",tab=42,path=str(original),remote=None,width=1280,height=800))
    r=get(method="winc/readFile");assert r["params"]["staged"]
    send(dict(id=r["id"],result={"content":{"path":str(snapshot),"token":1,"bytes":len(data)}}))
    get(method="winc/setDirty");get(method="winc/render")
    seq=0
    def render(events):
        global seq
        seq+=1
        send(dict(id=seq,method="winc/canvasFrame",params=dict(page="diagram",tab=42,id="canvas",width=1280,height=800,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+seq),initial=seq==1,events=events)))
        return get(id=seq)["result"]
    render([])
    # At fit zoom=125%, the original explicit first waypoint is at (706,386).
    render(click(620,386))
    r=render(drag((706,386),(731,361)));v=get(method="winc/setDirty")["params"]["version"]
    Image.frombytes("RGBA",(r["width"],r["height"]),frame.read_bytes()).save(root/'docs/screenshots/connectors.png')
    render(click(844,436,2))
    r=get(method="winc/showInput");send(dict(id=r["id"],result={"value":"Valid (edited)"}))
    v=get(method="winc/setDirty")["params"]["version"];get(method="winc/redrawCanvas")
    send(dict(id=900,method="winc/save",params=dict(page="diagram",tab=42,path=str(original),version=v,saveToken="opaque",output=dict(path=str(staged),token=3,maxBytes=16777216))))
    get(id=900);assert original.read_bytes()==data
    out=staged.read_bytes();cells=ET.fromstring(out).findall(".//mxCell");edge=next(c for c in cells if c.get("edge")=="1")
    points=edge.findall("./mxGeometry/Array/mxPoint")
    assert points[0].get("x")=="460" and points[0].get("y")=="240"
    assert points[1].get("x")=="440" and points[1].get("y")=="300"
    assert any(c.get("value")=="Valid (edited)" for c in cells)
    assert edge.get("source") and edge.get("target") and "entryX=0;entryY=0.5" in edge.get("style")
    if len(sys.argv)>1: pathlib.Path(sys.argv[1]).write_bytes(out)
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    note("winc/pageClosed",dict(page="diagram",tab=42));note("winc/exit",{});p.wait(timeout=5)
    assert p.returncode==0
print("PASS: real official-generated file, waypoint edit, label edit, staged save, original unchanged.")

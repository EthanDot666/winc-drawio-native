#!/usr/bin/env python3
"""Actual helper protocol, stable Open With file pages and versioned key actions."""
import base64,json,pathlib,subprocess,tempfile,xml.etree.ElementTree as ET
from native_common import native_path,rss
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
def send(m):
    b=json.dumps(dict(jsonrpc="2.0",**m)).encode()
    p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def recv():
    n=None
    while True:
        line=p.stdout.readline()
        if not line: raise AssertionError(p.stderr.read().decode())
        if line==b"\r\n":break
        if line.lower().startswith(b"content-length:"):n=int(line.split(b":")[1])
    return json.loads(p.stdout.read(n))
def note(m,params):send(dict(method=m,params=params))
def req(i,m,params):send(dict(id=i,method=m,params=params))
def get(method=None,id=None):
    while True:
        r=recv()
        if method is not None and r.get("method")==method or id is not None and r.get("id")==id:return r
        assert "error" not in r,r
def click(x,y):return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"]),dict(type="up",button="left",x=x,y=y,buttons=[])]
def drag(x,y,X,Y):return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"]),dict(type="move",x=X,y=Y,buttons=["left"]),dict(type="up",button="left",x=X,y=Y,buttons=[])]
with tempfile.TemporaryDirectory() as td:
    d=pathlib.Path(td);origin=d/"test.drawio.svg";origin.write_bytes((root/"tests/fixtures/official-general-editable.drawio.svg").read_bytes())
    frame=d/"frame";frame.touch();stage=d/"stage";stage.touch()
    note("winc/initialize",dict(protocol=1,version="0.4.0",locale="en",settings=dict(interfaceLayout="classic",canvasViewScale="100",rasterQuality="native",diagramShortcuts=True)))
    def openpage(tab,page,filename):
        note("winc/pageOpened",dict(tab=tab,page=page,path=str(filename),remote=None,width=1000,height=700))
        r=get("winc/readFile");assert r["params"]["tab"]==tab
        send(dict(id=r["id"],result=dict(content=dict(path=str(filename),token=tab,bytes=filename.stat().st_size))))
        if page=="diagram":assert get("winc/setDirty")["params"]["edits"]==["undo","redo","delete"]
        return get("winc/render")["params"]
    def preview(nodes):
        return base64.b64decode(next(n["data"] for n in nodes["nodes"] if n["type"]=="image"))
    old=preview(openpage(1,"svg-preview",origin))
    assert b"foreignObject" not in old and b"<image" in old
    note("winc/pageClosed",dict(page="svg-preview",tab=1))
    assert openpage(2,"diagram",origin)["nodes"][0]["hover"]==True
    def render(events=[],w=1000,h=700,scale=1):
        req(99,"winc/canvasFrame",dict(page="diagram",tab=2,id="canvas",width=w,height=h,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=99),events=events))
        return get(id=99)["result"]
    assert render([],2560,1440,1.5)["width"]==2560
    render()
    render(drag(34,224,350,400));v=get("winc/setDirty")["params"]["version"]
    def action(a,v):
        note("winc/action",dict(action=a,version=v,context=dict(page="diagram",plugin="dot.drawio-native",tab=2,source="key",target="editor")))
        r=get("winc/setDirty");assert r["params"]["version"]==v
        get("winc/redrawCanvas");return r["params"]["dirty"]
    action("undo",v+1);v+=1
    action("redo",v+1);v+=1
    # Delete selected via host action (after undo selection might be reset, select a new inserted shape).
    render(drag(34,224,365,405));v=get("winc/setDirty")["params"]["version"]
    action("delete",v+1);v+=1
    action("undo",v+1);v+=1
    # Original SVG disk unchanged before successful publication.
    assert preview(openpage(3,"svg-preview",origin))==old
    note("winc/pageClosed",dict(page="svg-preview",tab=3))
    # Use a new, simple diagram for export compatibility (official fixture may
    # include unsupported visual styles; do not weaken conservative gate).
    note("winc/pageClosed",dict(page="diagram",tab=2))
    req(77,"winc/initialize",dict(protocol=1,version="0.4.0",settings=dict(interfaceLayout="classic",canvasViewScale="100",rasterQuality="native")));assert "result" in get(id=77)
    print("idle after last diagram close:",rss(p.pid))
    simple=d/"simple.drawio";simple.write_text("")
    openpage(2,"diagram",simple);render()
    render(drag(34,224,340,250));v=get("winc/setDirty")["params"]["version"]
    # Four independent export buttons: native prompt, original file unchanged,
    # plain SVG/PNG have no embedded model; refusing overwrite preserves bytes.
    render(click(718,15))
    def independent(x,y,name):
        render(click(x,y));r=get("winc/showInput")
        send(dict(id=r["id"],result={"value":name}));get("winc/redrawCanvas")
    original_simple=simple.read_bytes()
    independent(830,365,"plain.svg");independent(940,365,"plain.png")
    independent(888,399,"editable.drawio.svg");independent(888,435,"editable.drawio.png")
    plain=(d/"plain.svg").read_bytes();assert b"content=" not in plain
    assert b"mxfile" not in (d/"plain.png").read_bytes()
    assert len(ET.fromstring(ET.parse(d/"editable.drawio.svg").getroot().get("content")).findall("diagram"))==1
    assert b"mxfile" in (d/"editable.drawio.png").read_bytes()
    independent(830,365,"plain.svg");assert (d/"plain.svg").read_bytes()==plain and simple.read_bytes()==original_simple
    # Direct footer delete requires explicit confirmation and supports undo.
    render(click(19,684));v=get("winc/setDirty")["params"]["version"]
    render(click(880,684));r=get("winc/showInput");assert "DELETE" in r["params"]["title"]
    send(dict(id=r["id"],result={"value":"DELETE"}));v=get("winc/setDirty")["params"]["version"];get("winc/redrawCanvas")
    action("undo",v+1);v+=1
    action("redo",v+1);v+=1 # return to single page before SVG save
    saved=d/"saved.drawio.svg"
    req(100,"winc/save",dict(page="diagram",tab=2,path=str(saved),version=v,output=dict(path=str(stage),token=4,maxBytes=16777216)))
    result=get(id=100);assert "result" in result,result
    saved.write_bytes(stage.read_bytes());before=saved.read_bytes()
    note("winc/saveFinished",dict(page="diagram",tab=2,version=v,token=4,saved=True));get("winc/redrawCanvas")
    old=preview(openpage(4,"svg-preview",saved));assert old==before
    render(drag(34,224,530,420));v=get("winc/setDirty")["params"]["version"]
    assert saved.read_bytes()==before
    note("winc/click",dict(page="svg-preview",tab=4,id="refresh"))
    r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(saved),bytes=len(before),token=4))))
    assert preview(get("winc/render")["params"])==old
    req(101,"winc/save",dict(page="diagram",tab=2,path=str(saved),version=v,output=dict(path=str(stage),token=5,maxBytes=16777216)))
    assert "result" in get(id=101);saved.write_bytes(stage.read_bytes())
    note("winc/saveFinished",dict(page="diagram",tab=2,version=v,token=5,saved=True));get("winc/redrawCanvas")
    note("winc/click",dict(page="svg-preview",tab=4,id="refresh"));r=get("winc/readFile")
    send(dict(id=r["id"],result=dict(content=dict(path=str(saved),bytes=saved.stat().st_size,token=5))))
    new=preview(get("winc/render")["params"]);assert new!=old and new==saved.read_bytes()
    note("winc/pageClosed",dict(page="diagram",tab=2));assert p.poll() is None
    note("winc/pageClosed",dict(page="svg-preview",tab=4));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: original saved SVG, DPR, actual versioned key actions, footer page delete/undo, saved vs unsaved preview, host-managed exit")

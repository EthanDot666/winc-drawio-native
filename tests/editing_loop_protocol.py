#!/usr/bin/env python3
"""Drive the compiled native process with Winc 0.4.0's documented stdio protocol.
This is an integration harness, not a GUI test."""
import json, os, pathlib, subprocess, tempfile, xml.etree.ElementTree as ET, struct, urllib.parse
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

def embedded(path):
    b=path.read_bytes()
    if b.startswith(b"\x89PNG"):
        i=8
        while i+12<=len(b):
            n,t=struct.unpack(">I4s",b[i:i+8]);v=b[i+8:i+8+n];i+=n+12
            if t==b"tEXt" and v.startswith(b"mxfile\0"):
                return ET.fromstring(urllib.parse.unquote_to_bytes(v[7:].decode()))
        raise AssertionError("missing chunk")
    return ET.fromstring(ET.fromstring(b).get("content"))
def semantic(n):
    return (n.tag,n.attrib,(n.text or "").strip(),[semantic(c) for c in n])

with tempfile.TemporaryDirectory() as dir:
    d=pathlib.Path(dir);orig=d/"document.drawio";orig.write_bytes((root/"tests/fixtures/editing-loop-12.drawio").read_bytes());initial=orig.read_bytes()
    note("winc/initialize",{"settings":{"interfaceLayout":"classic"},"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
    def load(path,tab):
        note("winc/pageOpened",{"page":"diagram","tab":tab,"path":str(path),"remote":None,"width":1200,"height":800})
        r=get(method="winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(path),token=1,bytes=path.stat().st_size))))
        dirty=get(method="winc/setDirty")["params"];assert not dirty["dirty"];get(method="winc/render");return dirty["version"]
    tab=42;v=load(orig,tab);frame=d/"frame";frame.touch();serial=20
    def render(events,initial=False,tab=42):
        global serial
        serial+=1;i=serial
        req(i,"winc/canvasFrame",dict(page="diagram",tab=tab,id="canvas",width=1200,height=800,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+i),initial=initial,events=events))
        r=get(id=i)["result"];assert frame.stat().st_size==r["bytes"]==r["width"]*r["height"]*4
    def click(x,y,shift=False):
        ms=["shift"] if shift else []
        return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"],modifiers=ms),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=ms)]
    def drag(x1,y1,x2,y2):
        return [dict(type="down",button="left",clicks=1,x=x1,y=y1,buttons=["left"],modifiers=[]),dict(type="move",x=x2,y=y2,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x2,y=y2,buttons=[],modifiers=[])]
    def key(k,mods): return [dict(type="key",key=k,x=0,y=0,modifiers=mods)]
    def bump():
        return get(method="winc/setDirty")["params"]["version"]
    def stage(token,version):
        global serial
        out=d/f"stage-{token}.drawio";out.touch();serial+=1
        req(serial,"winc/save",dict(page="diagram",tab=tab,path=str(orig),version=version,saveToken="opaque",output=dict(path=str(out),token=token,maxBytes=16777216)))
        r=get(id=serial)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==initial
        return out
    def mapCells(path):
        return {c.get("id"):c for c in ET.parse(path).findall("./diagram[1]/mxGraphModel/root/mxCell")}
    def cloneCells(path):
        return {i:n for i,n in mapCells(path).items() if i.startswith("dot-copy-")}
    def validateClones(path,count,offset):
        copied=cloneCells(path);assert len(copied)==count,(len(copied),copied.keys())
        for n in copied.values():
            if n.get("edge")=="1":
                assert n.get("source") in copied and n.get("target") in copied
                assert n.get("custom")=="preserve-route"
                g=n.find("mxGeometry");assert g.get("x")=="0.2" and g.get("y")=="8"
                p=g.find("Array/mxPoint")
                if p is not None:assert (float(p.get("x")),float(p.get("y")))==(186+offset[0],71+offset[1]),p.attrib
    render([],True)
    Image.frombytes("RGBA",(1200,800),frame.read_bytes()).save(root/"docs/screenshots/editing-loop-before.png")
    # Fit: original graph bounds 50,50..671,342. Actual node centers
    # at x~300,489,678,866, y~281. Select only three vertices using Shift.
    render(click(300,281)+click(489,281,True)+click(678,281,True))
    render(click(303,48)) # Copy internal subgraph
    render(click(356,48));v=bump()
    validateClones(stage(200,v),5,(20,20))
    # Move all pasted vertices and preserve the selected internal route.
    render(key("ArrowRight",["shift"])*2+key("ArrowDown",["shift"])*4);v=bump()
    moved=stage(201,v);validateClones(moved,5,(40,60))
    render([])
    Image.frombytes("RGBA",(1200,800),frame.read_bytes()).save(root/"docs/screenshots/editing-loop-copy.png")
    # Cut the isolated copied graph, redo/undo, then paste at exactly
    # its last position. Original graph and locked links stay untouched.
    render(click(1042,15));v=bump()
    assert len(cloneCells(stage(202,v)))==0
    render(click(178,48));v=bump();validateClones(stage(203,v),5,(40,60))
    render(click(209,48));v=bump();assert len(cloneCells(stage(204,v)))==0
    render(click(356,48));v=bump();validateClones(stage(205,v),5,(40,60))
    # Try deleting the last original vertex with an attachment in locked layer.
    render(click(867,551));render(click(253,48))
    attempted=stage(206,v);assert "node-12" in mapCells(attempted) and "protected-edge" in mapCells(attempted)
    # Reconnect original edge-03 from node-04→node-08 to node-07.
    # Select the vertical connector, drag its target to the other vertex.
    render(click(866,356));render(drag(866,393,678,416));v=bump()
    reconnected=stage(207,v);edge=mapCells(reconnected)["edge-03"]
    assert edge.get("source")=="node-04" and edge.get("target")=="node-07",edge.attrib
    render(click(178,48));v=bump();assert mapCells(stage(208,v))["edge-03"].get("target")=="node-08"
    render(click(209,48));v=bump();assert mapCells(stage(209,v))["edge-03"].get("target")=="node-07"
    render([]); Image.frombytes("RGBA",(1200,800),frame.read_bytes()).save(root/"docs/screenshots/editing-loop-reconnect.png")
    # History clears selection. Select the reconnected edge on its first
    # vertical segment before deleting, then undo and redo.
    render(click(866,325));render(click(253,48));v=bump();assert "edge-03" not in mapCells(stage(210,v))
    render(click(178,48));v=bump();assert "edge-03" in mapCells(stage(211,v))
    render(click(209,48));v=bump();final=stage(212,v);assert "edge-03" not in mapCells(final)
    old=ET.parse(orig).findall("diagram")[1];new=ET.parse(final).findall("diagram")[1]
    assert ET.tostring(old)==ET.tostring(new)
    assert mapCells(final)["protected-edge"].attrib==mapCells(orig)["protected-edge"].attrib
    note("winc/saveFinished",dict(page="diagram",tab=tab,version=v,token=212,saved=True));get(method="winc/redrawCanvas")
    note("winc/pageClosed",{"page":"diagram","tab":tab})
    load(final,43);render([],True,43)
    note("winc/pageClosed",{"page":"diagram","tab":43})
    print("RSS after native editing cycle:",rss(p.pid))
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: 12-node fixed flow, multi-selection graph copy/cut/paste; route move, reconnect/delete, lock guard, undo/redo, staged save+reopen")

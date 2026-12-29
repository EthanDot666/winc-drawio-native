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
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_bytes((root/"tests/fixtures/official-shape-handles.drawio").read_bytes())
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
    render(click(75,684)+click(75,684))

    def yellow():
        a=frame.read_bytes(); hits=[]
        for y in range(67,667):
            for x in range(181,774):
                i=(1000*y+x)*4
                if a[i:i+3]==bytes((245,176,35)):hits.append((x,y))
        assert hits,"no native yellow handle"
        # Group pixels by x-separated handles; both Callout controls share y.
        groups=[]
        for x,y in sorted(hits):
            if not groups or x-groups[-1][-1][0]>2:groups.append([])
            groups[-1].append((x,y))
        return [(round(sum(x for x,y in g)/len(g)),round(sum(y for x,y in g)/len(g))) for g in groups]
    def edit(x,y,dx,dy,index=0):
        render(click(x,y));hs=yellow();p=hs[index]
        render(drag(*p,p[0]+dx,p[1]+dy));r=get(method="winc/setDirty");assert r["params"]["dirty"]
        return r["params"]["version"]
    v=edit(275,165,17,0)
    v=edit(700,170,-10,-10)
    v=edit(302,325,-8,10,0)
    v=edit(302,320,12,0,1)
    v=edit(500,345,8,50)
    render(click(174,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(211,48));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(500,345))
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes());assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/shape-handles.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    before=ET.parse(orig).getroot().findall("diagram");after=ET.parse(out).getroot().findall("diagram")
    assert len(after)==3 and all(ET.tostring(a)==ET.tostring(b) for a,b in zip(before[:2],after[:2]))
    old=before[2].findall(".//mxCell");new=after[2].findall(".//mxCell")
    assert len(old)==len(new)
    def props(c):return dict(v.split("=",1) for v in c.get("style","").split(";") if "=" in v)
    modified={}
    for c in old:
        n=next(d for d in new if d.get("id")==c.get("id"))
        a,b=props(c),props(n)
        assert c.find("mxGeometry") is None or ET.tostring(c.find("mxGeometry"))==ET.tostring(n.find("mxGeometry")),n.attrib
        if a==b:continue
        sh=a["shape"];modified[sh]=b
        for k,vv in a.items():
            if k not in {"size","base","position","tipX","tipY"}:assert b[k]==vv,(k,vv,b)
    assert set(modified)=={"step","card","callout","wedgeCallout"},modified
    assert float(modified["step"]["size"])>36 and float(modified["card"]["size"])<42,modified
    assert float(modified["callout"]["base"])>46 and float(modified["callout"]["size"])<59,modified
    assert float(modified["wedgeCallout"]["tipY"])>-.112,modified
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after shape-handle edits:",rss(p.pid))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: official adjusted-shape fixture, native four shape controls, undo/redo and exact geometry/unknown style preservation")

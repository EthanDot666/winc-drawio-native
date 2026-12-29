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
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_bytes((root/"tests/fixtures/official-logic-arrows.drawio").read_bytes())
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
    render(click(75,684)+click(75,684)+click(75,684))
    Image.frombytes("RGBA",(1000,700),frame.read_bytes()).save(root/"docs/screenshots/logic-arrows.png")

    # Edit the original OR label and font color, retaining its historical xor key.
    render(click(351,235)+click(887,80)+click(887,145));r=get(method="winc/showInput")
    send(dict(id=r["id"],result={"value":"OR"}));r=get(method="winc/setDirty");v=r["params"]["version"];get(method="winc/redrawCanvas")
    render(click(887,342));r=get(method="winc/showInput");assert "颜色" in r["params"]["title"]
    send(dict(id=r["id"],result={"value":"#2166aa"}));r=get(method="winc/setDirty");v=r["params"]["version"];get(method="winc/redrawCanvas")
    # Select original broad two-head arrow, fill and reconnect its target to AND.
    render(click(365,485)+click(815,80)+click(878,148));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(drag(427,423,570,235));r=get(method="winc/setDirty");v=r["params"]["version"]
    # Search for and insert a new genuine edge (not a vertex).
    render(click(70,86));r=get(method="winc/showInput")
    send(dict(id=r["id"],result={"value":"单向粗箭头"}));get(method="winc/redrawCanvas")
    render(drag(34,140,620,570));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(712,600))
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes());assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/logic-arrows-edited.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    before=ET.parse(orig).getroot().findall("diagram");after=ET.parse(out).getroot().findall("diagram")
    assert len(after)==4 and all(ET.tostring(a)==ET.tostring(b) for a,b in zip(before[:3],after[:3]))
    old=before[3].findall(".//mxCell");new=after[3].findall(".//mxCell")
    assert len(new)==len(old)+1
    def styles(c):return dict(v.split("=",1) for v in c.get("style","").split(";") if "=" in v)
    old_or=next(c for c in old if styles(c).get("shape")=="xor")
    old_and=next(c for c in old if styles(c).get("shape")=="or")
    old_both=next(c for c in old if styles(c).get("startArrow")=="classic")
    old_single=next(c for c in old if styles(c).get("shape")=="flexArrow" and not styles(c).get("startArrow"))
    or_cell=next(c for c in new if c.get("id")==old_or.get("id"));assert or_cell.get("value")=="OR" and styles(or_cell)["fontColor"]=="#2166aa" and styles(or_cell)["shape"]=="xor"
    both=next(c for c in new if c.get("id")==old_both.get("id"))
    assert both.get("edge")=="1" and not both.get("vertex") and both.get("target")==old_and.get("id") and styles(both)["shape"]=="flexArrow" and styles(both)["startArrow"]=="classic" and styles(both)["fillColor"]=="#dae8fc",both.attrib
    assert ET.tostring(old_and)==ET.tostring(next(c for c in new if c.get("id")==old_and.get("id")))
    assert ET.tostring(old_single)==ET.tostring(next(c for c in new if c.get("id")==old_single.get("id")))
    added=next(c for c in new if c.get("id","").startswith("dot-"))
    assert added.get("edge")=="1" and not added.get("vertex") and styles(added)["shape"]=="flexArrow" and "startArrow" not in styles(added)
    assert sorted(n.get("as") for n in added.findall(".//mxPoint"))==["sourcePoint","targetPoint"]
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after logic and arrow edits:",rss(p.pid))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: actual official gate/arrow fixture, font label and color, wide edge fill and reconnect, search insert and exact unused XML preservation")

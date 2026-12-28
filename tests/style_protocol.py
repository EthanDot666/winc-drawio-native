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
    d=pathlib.Path(dir); orig=d/'document.drawio';orig.write_bytes((root/"tests/fixtures/style-overlap.drawio").read_bytes())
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
    render(click(560,370))
    def prompt(x,y,value,title):
        render(click(x,y));r=get(method="winc/showInput");assert title in r["params"]["title"],r
        send(dict(id=r["id"],result={"value":value}))
        r=get(method="winc/setDirty");version=r["params"]["version"];get(method="winc/redrawCanvas")
        return version
    v=prompt(835,203,"#ff9b19","填充颜色")
    v=prompt(940,203,"65","填充不透明度")
    v=prompt(835,310,"#3299ff","线条颜色")
    v=prompt(940,310,"40","线条不透明度")
    v=prompt(885,432,"55","整体不透明度")
    render(click(885,470));r=get(method="winc/setDirty");v=r["params"]["version"]
    render(click(950,394));r=get(method="winc/setDirty");v=r["params"]["version"]
    render([])
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes())
    assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/style-opacity.png")
    out=d/'stage';out.touch()
    req(900,"winc/save",dict(page="diagram",tab=42,path=str(orig),version=v,saveToken="opaque",output=dict(path=str(out),token=3,maxBytes=16777216)))
    r=get(id=900)["result"];assert r["bytes"]==out.stat().st_size and orig.read_bytes()==snapshot.read_bytes()
    got=ET.parse(out).find(".//mxCell[@id='front']")
    st=dict(x.split("=",1) for x in got.get("style").split(";") if "=" in x)
    assert got.get("value")=="Foreground" and all(st.get(k)==val for k,val in {
      "html":"0","fontStyle":"3","align":"left","verticalAlign":"top","customUnknown":"kept","fillColor":"#ff9b19","strokeColor":"#3299ff","fillOpacity":"65","strokeOpacity":"40","opacity":"55","opacityGroup":"1","rounded":"1","dashed":"1","dashPattern":"1 3"
    }.items()), (got.attrib,st)
    assert ET.tostring(ET.parse(orig).find(".//mxCell[@id='back']"))==ET.tostring(ET.parse(out).find(".//mxCell[@id='back']"))
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=3,saved=True));get(method="winc/redrawCanvas")
    print("RSS after opacity:",next((x.strip() for x in pathlib.Path(f"/proc/{p.pid}/status").read_text().splitlines() if x.startswith("VmRSS:")),"unavailable"))
    note("winc/pageClosed",{"page":"diagram","tab":42})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: colors, whole/fill/stroke opacity, rounded corners, dotted line, exact source style preservation and opaque frame")

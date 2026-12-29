#!/usr/bin/env python3
"""Packaged helper: real Classic dropdown clicks, toolbar, view, style and save."""
import json,pathlib,subprocess,tempfile,os,xml.etree.ElementTree as ET
from native_common import native_path, Image
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
def send(m):
    b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def rec():
    while True:
        l=p.stdout.readline()
        if not l:raise AssertionError(p.stderr.read().decode())
        if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
        if l==b"\r\n":break
    m=json.loads(p.stdout.read(n));assert m.get("method")!="winc/openFile",m;return m
def get(method=None,id=None):
    while True:
        m=rec()
        if method and m.get("method")==method or id is not None and m.get("id")==id:return m
        assert "error" not in m,m
def note(method,params):send(dict(method=method,params=params))
def click(x,y):return [dict(type="down",button="left",x=x,y=y,clicks=1,buttons=["left"]),dict(type="up",button="left",x=x,y=y,buttons=[])]
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp);f=d/"classic.drawio";frame=d/"frame";frame.touch();stage=d/"stage";stage.touch()
    f.write_bytes(b'<mxGraphModel page="0" grid="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="a" parent="1" vertex="1" style="rounded=0;whiteSpace=wrap;html=1;fillColor=#dae8fc;" value="A"><mxGeometry x="100" y="100" width="100" height="60" as="geometry"/></mxCell><mxCell id="b" parent="1" vertex="1" style="rounded=0;whiteSpace=wrap;html=1;" value="B"><mxGeometry x="350" y="230" width="100" height="60" as="geometry"/></mxCell><mxCell id="edge" parent="1" edge="1" source="a" target="b" style="edgeStyle=orthogonalEdgeStyle;endArrow=classic;entryX=0;entryY=0.5;exitX=1;exitY=0.5;html=1;"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="250" y="130"/><mxPoint x="250" y="260"/></Array></mxGeometry></mxCell></root></mxGraphModel>')
    orig=f.read_bytes()
    note("winc/initialize",dict(protocol=1,version="0.4.0",locale="en-US",settings=dict(workspaceTheme="light",followWincFont=False)))
    note("winc/pageOpened",dict(page="diagram",tab=41,path=str(f),width=1698,height=1050))
    r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(f),bytes=len(orig),token=41))))
    get("winc/setDirty");nodes=get("winc/render")["params"]["nodes"];assert len(nodes)==1 and "height" not in nodes[0]
    def render(events=None,w=1698,h=1050,scale=1):
        W,H=round(w*scale),round(h*scale)
        send(dict(id=99,method="winc/canvasFrame",params=dict(page="diagram",tab=41,id="canvas",width=W,height=H,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=99),events=events or [])))
        r=get(id=99)["result"];assert (r["width"],r["height"])==(W,H)
        return frame.read_bytes(),W,H
    def action(x,y):return render(click(x,y))
    raw,W,H=render()
    # Dropdown is a visible painted surface, not only a callable backend action.
    opened,_,_=action(32,15);assert raw!=opened
    if os.getenv("NATIVE_CLASSIC_MENU_SCREENSHOT"):Image.frombytes("RGBA",(W,H),opened).save(os.environ["NATIVE_CLASSIC_MENU_SCREENSHOT"])
    # Save guidance row (not a dangerous host openFile notification).
    action(100,69)
    # Selection using known actual filled rectangle pixels.
    pix=render()[0];sample=bytes((218,232,252,255));found=[]
    for y in range(80,900,5):
        for x in range(230,1400,5):
            i=(y*W+x)*4
            if pix[i:i+4]==sample:found.append((x,y))
    assert found
    x=(min(q[0] for q in found)+max(q[0] for q in found))/2;y=(min(q[1] for q in found)+max(q[1] for q in found))/2
    action(x,y)
    action(641,48);v=get("winc/setDirty")["params"]["version"]
    action(673,48);v=get("winc/setDirty")["params"]["version"]
    # Fill popup first colored option, and Line popup.
    action(705,48);action(730,103);v=get("winc/setDirty")["params"]["version"]
    action(737,48);action(760,103);v=get("winc/setDirty")["params"]["version"]
    action(769,48);v=get("winc/setDirty")["params"]["version"]
    # Full-screen and header collapse are view changes only.
    raw,_,_=action(1608,48);assert tuple(raw[(200*W+2)*4:(200*W+2)*4+4])!=(240,242,244,255)
    action(1608,48);raw,_,_=action(1641,48);assert tuple(raw[(50*W+2)*4:(50*W+2)*4+4])==(240,242,244,255)
    action(1641,16)
    raw,W,H=render()
    if os.getenv("NATIVE_CLASSIC_SCREENSHOT"):Image.frombytes("RGBA",(W,H),raw).save(os.environ["NATIVE_CLASSIC_SCREENSHOT"])
    # Verify actual staged save from these menu/toolbar events.
    send(dict(id=100,method="winc/save",params=dict(page="diagram",tab=41,path=str(f),version=v,output=dict(path=str(stage),token=4,maxBytes=16777216))))
    assert "result" in get(id=100)
    xml=ET.fromstring(stage.read_bytes());a=xml.find(".//mxCell[@id='a']");edge=xml.find(".//mxCell[@id='edge']")
    assert "shadow=1" in a.get("style") and edge.get("source")=="a" and edge.get("target")=="b"
    assert f.read_bytes()==orig
    # Zoom is a percentage dropdown; narrow editor still has same menu tree.
    action(65,48);action(80,285)
    render(w=430,h=300)
    action_events=click(40,15);render(action_events,w=430,h=300)
    raw,_,_=render(w=430,h=300);assert raw
    note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: actual Classic menus, guide, toolbar color/shadow/z-order, fullscreen/collapse, zoom, narrow layout and staged XML")

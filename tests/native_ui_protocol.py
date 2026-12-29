#!/usr/bin/env python3
"""Drive the default native Winc 0.4.0 node tree and canvas separately.
No graphical Winc desktop is claimed; the real native helper is under test."""
import json,pathlib,subprocess,tempfile,xml.etree.ElementTree as ET,time,hashlib
from native_common import native_path,rss
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
tree={}
updates=0
def send(m):
    b=json.dumps(dict(jsonrpc="2.0",**m)).encode()
    p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def rec():
    global updates
    size=None
    while True:
        line=p.stdout.readline()
        if not line:raise AssertionError(p.stderr.read().decode())
        if line==b"\r\n":break
        if line.lower().startswith(b"content-length:"):size=int(line.split(b":")[1])
    m=json.loads(p.stdout.read(size));method=m.get("method")
    if method=="winc/render":
        tree.clear()
        for n in m["params"]["nodes"]:tree[n["id"]]=n
    elif method=="winc/update":
        updates+=1;f=m["params"];assert f["width"]=="wide"
        def replace(n):
            if n.get("id")==f["id"]:return f["node"]
            if "children" in n:n["children"]=[replace(c) for c in n["children"]]
            return n
        for key in list(tree):tree[key]=replace(tree[key])
    return m
def note(m,params):send(dict(method=m,params=params))
def req(i,m,params):send(dict(id=i,method=m,params=params))
def get(method=None,id=None):
    while True:
        m=rec()
        if method and m.get("method")==method or id is not None and m.get("id")==id:return m
        assert "error" not in m,m
def node(id):
    found=[]
    def walk(n):
        if n.get("id")==id:found.append(n)
        for c in n.get("children",[]):walk(c)
    for n in tree.values():walk(n)
    assert len(found)==1,(id,found,tree)
    return found[0]
def click(id,wait="winc/redrawCanvas"):
    n=node(id);assert n["type"]=="button" and n.get("disabled")!=True,n
    note("winc/click",dict(page="diagram",tab=42,id=id))
    return get(method=wait)
def click_action(section,action,wait="winc/redrawCanvas"):return click("nd:"+section+":"+action,wait)
def barrier():
    req(20000,"harness/barrier",{});r=get(id=20000);assert "error" in r
def mouse(kind,x,y,button="",**kw):
    return dict(type=kind,x=x,y=y,button=button,**kw)
with tempfile.TemporaryDirectory() as td:
    d=pathlib.Path(td);origin=d/"diagram.drawio";origin.write_text("")
    frame=d/"frame";frame.touch();stage=d/"stage";stage.touch()
    note("winc/initialize",dict(protocol=1,version="0.4.0",locale="zh-CN",settings=dict(interfaceLayout="compact",rasterQuality="native",canvasViewScale="100")))
    def load(tab=42,path=origin):
        note("winc/pageOpened",dict(tab=tab,page="diagram",path=str(path),remote=None,width=1000,height=700))
        r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(path),token=1,bytes=path.stat().st_size))))
        r=get("winc/setDirty");assert r["params"]["edits"]==["undo","redo","delete"]
        v=r["params"]["version"]
        r=get("winc/render");assert r["params"]["width"]=="wide"
        return v
    v=load();assert v==0
    assert node("nd:toolbar:undo")["disabled"]
    assert node("canvas")["height"]==588
    assert len(tree["nd-main"]["children"])==1 and tree["nd-main"]["children"][0]["id"]=="canvas"
    click_action("toolbar","toggleShapes")
    assert node("nd:shapes:shape:rect")["text"]=="矩形"
    assert tree["nd-main"]["children"][0]["id"]=="nd-panel" and tree["nd-main"]["children"][1]["id"]=="canvas"
    def render(events=[],w=500,h=544,scale=1,initial=False):
        req(99,"winc/canvasFrame",dict(page="diagram",tab=42,id="canvas",width=w,height=h,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=99),events=events,initial=initial))
        r=get(id=99)["result"];assert r["bytes"]==r["width"]*r["height"]*4
        return r
    assert render([],1000,1088,2,True)["width"]==1000
    barrier()
    count=updates
    for _ in range(4):render([mouse("move",240,220)],1000,1088,2)
    barrier();assert updates==count,"passive hover recreated Winc UI"
    # Native label click arms the shape but doesn't create model until canvas interaction.
    click_action("shapes","shape:rect");assert node("nd:shapes:shape:rect")["primary"]
    render([mouse("down",220,200,"left",clicks=1,buttons=["left"]),mouse("move",260,220,buttons=["left"]),mouse("up",260,220,"left")],1000,1088,2)
    r=get("winc/setDirty");v=r["params"]["version"];assert v==1
    barrier();assert not node("nd:toolbar:undo")["disabled"]
    assert not node("nd:shapes:shape:rect")["primary"]
    # Check separate native property callbacks with actual Winc prompt.
    click_action("toolbar","toggleFormat")
    assert node("nd:inspector:set:fillColor:#d5e8d4")["type"]=="button"
    note("winc/click",dict(page="diagram",tab=42,id="nd:inspector:set:fillColor:#d5e8d4"))
    v=get("winc/setDirty")["params"]["version"];get("winc/redrawCanvas")
    click_action("inspector","tab:text")
    note("winc/click",dict(page="diagram",tab=42,id="nd:inspector:label"));r=get("winc/showInput")
    send(dict(id=r["id"],result={"value":"Native text"}));v=get("winc/setDirty")["params"]["version"];get("winc/redrawCanvas")
    click_action("inspector","tab:arrange")
    note("winc/click",dict(page="diagram",tab=42,id="nd:inspector:geometry:width"));r=get("winc/showInput")
    send(dict(id=r["id"],result={"value":"155"}));v=get("winc/setDirty")["params"]["version"];get("winc/redrawCanvas")
    # Native Winc footer and versioned manifest action paths.
    note("winc/click",dict(page="diagram",tab=42,id="nd:pages:addPage"));v=get("winc/setDirty")["params"]["version"];get("winc/redrawCanvas")
    assert node("nd-page-select")["value"]==1 and len(node("nd-page-select")["options"])==2
    note("winc/change",dict(page="diagram",tab=42,id="nd-page-select",value=0));get("winc/redrawCanvas")
    assert node("nd-page-select")["value"]==0
    # Fit/pan/viewport resizing: no XML changes; high DPI and narrow layout supported.
    note("winc/pageResized",dict(page="diagram",tab=42,width=480,height=360));barrier()
    assert node("canvas")["height"]==120
    render([mouse("wheel",100,100,Dx=20,Dy=20)],480,204);barrier()
    note("winc/pageResized",dict(page="diagram",tab=42,width=1000,height=700));barrier()
    assert node("canvas")["height"]==444
    note("winc/change",dict(page="diagram",tab=42,id="nd-page-select",value=1));get("winc/redrawCanvas")
    r=click_action("pages","pageDelete",wait="winc/showInput");assert "DELETE" in r["params"]["title"]
    send(dict(id=r["id"],result={"value":"DELETE"}));v=get("winc/setDirty")["params"]["version"];get("winc/redrawCanvas")
    assert len(node("nd-page-select")["options"])==1
    note("winc/action",dict(action="undo",version=v+1,context=dict(plugin="dot.drawio-native",page="diagram",tab=42,source="key",target="editor")))
    v=get("winc/setDirty")["params"]["version"];get("winc/redrawCanvas")
    assert len(node("nd-page-select")["options"])==2
    note("winc/change",dict(page="diagram",tab=42,id="nd-page-select",value=0));get("winc/redrawCanvas")
    # Independent export via native property controls.
    click_action("toolbar","openExport")
    r=click_action("inspector","export:editable-svg",wait="winc/showInput")
    send(dict(id=r["id"],result={"value":"native.drawio.svg"}));get("winc/redrawCanvas")
    exp=d/"native.drawio.svg";assert exp.exists()
    pagexml=ET.fromstring(ET.parse(exp).getroot().get("content"));assert len(pagexml.findall("diagram"))==1
    c=pagexml.find(".//mxCell[@vertex='1']");assert c.get("value")=="Native text" and "fillColor=#d5e8d4" in c.get("style") and c.find("mxGeometry").get("width")=="155"
    # Correct staged save still uses same document version and all pages.
    req(300,"winc/save",dict(page="diagram",tab=42,path=str(origin),version=v,output=dict(path=str(stage),token=33,maxBytes=16777216)))
    r=get(id=300)["result"];assert r["version"]==v and r["bytes"]==stage.stat().st_size and origin.read_bytes()==b""
    model=stage.read_bytes();assert len(ET.fromstring(model).findall("diagram"))==2
    origin.write_bytes(model)
    note("winc/saveFinished",dict(page="diagram",tab=42,version=v,token=33,saved=True));get("winc/redrawCanvas")
    # Explicit compatibility setting switches layout without losing edits.
    note("winc/settingsChanged",dict(settings=dict(interfaceLayout="classic",rasterQuality="native",canvasViewScale="100")))
    r=get("winc/render");assert len(r["params"]["nodes"])==1 and r["params"]["nodes"][0]["type"]=="canvas" and "height" not in r["params"]["nodes"][0]
    note("winc/settingsChanged",dict(settings=dict(interfaceLayout="compact",rasterQuality="native",canvasViewScale="100")))
    r=get("winc/render");assert r["params"]["width"]=="wide";assert len(node("nd-page-select")["options"])==2
    assert len(tree["nd-main"]["children"])==1 and node("canvas")["height"]==588
    render([],1000,1088,2,True);barrier()
    print("Native active helper (1000x1088 canvas):",rss(p.pid))
    count=updates;active=rss(p.pid);time.sleep(.35);barrier();assert updates==count,"idle native UI rebuilt"
    print("Native helper with tab open, idle:",rss(p.pid))
    note("winc/pageClosed",dict(page="diagram",tab=42));barrier()
    print("Native idle helper after last tab close:",rss(p.pid))
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: stable Winc native nodes, canvas-only DPR/placement, property actions, host page dropdown, resizing, undo, export/save, compatibility switching and idle")

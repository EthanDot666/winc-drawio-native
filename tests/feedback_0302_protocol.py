#!/usr/bin/env python3
"""Real packed helper, closed connected shapes and geometry-sensitive reuse."""
import json,pathlib,subprocess,tempfile,os,xml.etree.ElementTree as ET
from native_common import native_path,Image
root=pathlib.Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp);src=d/"common.drawio";src.write_bytes((root/"tests/qualification/closed-shape-reuse.drawio.xml").read_bytes());original=src.read_bytes();frame=d/"frame";frame.touch();stage=d/"stage";stage.touch()
    p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    def send(m):
        b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
    def rec():
        while True:
            l=p.stdout.readline()
            if not l:raise AssertionError(p.stderr.read().decode())
            if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
            if l==b"\r\n":break
        return json.loads(p.stdout.read(n))
    def get(method=None,id=None):
        while True:
            m=rec()
            if (method and m.get("method")==method)or id is not None and m.get("id")==id:return m
            assert "error" not in m,m
    def note(method,params):send(dict(method=method,params=params))
    note("winc/initialize",dict(protocol=1,version="0.4.0",locale="en-US",settings=dict(interfaceLayout="classic",workspaceTheme="light",followWincFont=False)))
    note("winc/pageOpened",dict(page="diagram",tab=41,path=str(src),width=1698,height=1050));r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(src),bytes=len(original),token=41))));ver=get("winc/setDirty")["params"]["version"];get("winc/render")
    def click(x,y):return [dict(type="down",button="left",x=x,y=y,clicks=1,buttons=["left"]),dict(type="up",button="left",x=x,y=y,buttons=[])]
    def render(events=None,scale=1.25):
        W,H=round(1698*scale),round(1050*scale);send(dict(id=99,method="winc/canvasFrame",params=dict(page="diagram",tab=41,id="canvas",width=W,height=H,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=99),events=events or [])));assert get(id=99)["result"]["bytes"]==W*H*4;return Image.frombytes("RGBA",(W,H),frame.read_bytes())
    def crop(im,x,y,X,Y):return im.crop(tuple(round(v*1.25) for v in (x,y,X,Y))).tobytes()
    def save(version):
        send(dict(id=100,method="winc/save",params=dict(page="diagram",tab=41,path=str(src),version=version,output=dict(path=str(stage),token=100,maxBytes=16777216))));r=get(id=100);assert "result" in r,r;return ET.fromstring(stage.read_bytes())
    def cells(tree,page=0):return {c.get("id"):c for c in tree.findall("diagram")[page].iter("mxCell")}
    before=save(ver)
    # Open current-page library from actual visible header. No screenshot/user
    # data is used; source fixture is an independently authored synthetic model.
    im=render(click(80,151))
    if os.getenv("ND_0302_SCREENSHOT"):im.save(os.environ["ND_0302_SCREENSHOT"])
    def insert_at(x,y,style,width,height,source_id):
        global ver
        render(click(x,y));ver=get("winc/setDirty")["params"]["version"];out=save(ver)
        new=[c for k,c in cells(out).items() if k not in cells(before)]
        assert len(new)==1 and new[0].get("value")=="" and new[0].get("id")!=source_id and new[0].get("style")==style
        assert new[0].find("mxGeometry").get("width")==str(width) and new[0].find("mxGeometry").get("height")==str(height)
        assert new[0].get("source") is None and new[0].get("target") is None
        render([dict(type="key",key="z",modifiers=["ctrl"])]);ver=get("winc/setDirty")["params"]["version"];assert set(cells(save(ver)))==set(cells(before))
    b=cells(before)
    # First row: framed textual rectangle, identical style but narrow/tall
    # rectangle, standalone rectangle with explicit local numeric port hints.
    insert_at(40,196,b["body"].get("style"),112,65,"body")
    insert_at(106,196,b["slim"].get("style"),13,175,"slim")
    insert_at(173,196,b["default"].get("style"),115,60,"default")
    # Second row: label shape and actual strict closed-path picker; the open
    # path and pure text/edge never appear as reusable entries.
    insert_at(40,260,b["label"].get("style"),113,55,"label")
    insert_at(106,260,b["picker"].get("style"),55,110,"picker")
    # Page B shows the one new-page diamond only, not the old template list.
    render(click(76,1033));render(click(40,196));ver=get("winc/setDirty")["params"]["version"];other=save(ver)
    new=[c for k,c in cells(other,1).items() if k not in cells(before,1)]
    assert len(new)==1 and new[0].get("value")=="" and "rhombus" in new[0].get("style")
    render([dict(type="key",key="z",modifiers=["ctrl"])]);ver=get("winc/setDirty")["params"]["version"];assert set(cells(save(ver),1))==set(cells(before,1))
    assert src.read_bytes()==original
    note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: actual framed-text rectangle, same-style narrow bar, unconnected default rectangle, label and closed picker reuse, distinct page, Undo and source preservation")

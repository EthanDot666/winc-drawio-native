#!/usr/bin/env python3
"""Render real native plugin frames through the documented Winc canvas protocol.
These are canvas frames, not screenshots of a Winc window."""
import json, pathlib, subprocess, tempfile
from native_common import Image, native_path, rss
root=pathlib.Path(__file__).resolve().parents[1]
p=subprocess.Popen([native_path(root)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
def send(msg):
    b=json.dumps(dict(jsonrpc="2.0",**msg)).encode()
    p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
def recv():
    n=None
    while True:
        l=p.stdout.readline()
        if not l: raise RuntimeError(p.stderr.read().decode())
        if l==b"\r\n":break
        if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
    r=json.loads(p.stdout.read(n))
    if r.get("error"):raise RuntimeError(r)
    return r
def get(method=None,id=None):
    while True:
        r=recv()
        if (method and r.get("method")==method) or (id is not None and r.get("id")==id):return r
def note(method,params):send(dict(method=method,params=params))
def click(x,y):
    return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
with tempfile.TemporaryDirectory() as t:
    tmp=pathlib.Path(t);f=tmp/'demo.drawio';f.write_bytes((root/'tests/fixtures/demo.drawio').read_bytes())
    frame=tmp/'frame';frame.touch();out=root/'docs/screenshots';out.mkdir(exist_ok=True,parents=True)
    note("winc/initialize",dict(settings={"interfaceLayout":"classic"},protocol=1,version="0.4.0",locale="en-US",capabilities={"canvas":{"version":1}}))
    note("winc/pageOpened",dict(page="diagram",tab=42,path=str(f),remote=None,width=1280,height=800))
    r=get(method="winc/readFile")
    send(dict(id=r["id"],result={"content":{"path":str(f),"token":1,"bytes":f.stat().st_size}}))
    get(method="winc/setDirty");get(method="winc/render")
    seq=0
    def render(events, name=None):
        global seq
        seq+=1
        send(dict(id=seq,method="winc/canvasFrame",params=dict(page="diagram",tab=42,id="canvas",width=1280,height=800,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+seq),initial=seq==1,events=events)))
        r=get(id=seq)["result"]
        if name:Image.frombytes("RGBA",(r["width"],r["height"]),frame.read_bytes()).save(out/(name+".png"))
    render([])
    # fit() zoom=1.25, visible shape center at approximately 362,386.
    render(click(887,373),"style")
    render(click(1155,82),"text")
    render(click(1242,82),"arrange")
    note("winc/pageClosed",dict(page="diagram",tab=42));note("winc/exit",{});p.wait(timeout=5)
    assert p.returncode==0
print("Rendered Style, Text, Arrange panel previews from real native binary.")

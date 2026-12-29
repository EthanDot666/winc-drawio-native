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
    d=pathlib.Path(dir)
    note("winc/initialize",{"settings":{"interfaceLayout":"classic"},"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
    serial=10
    def load(source,tab):
        note("winc/pageOpened",{"page":"diagram","tab":tab,"path":str(source),"remote":None,"width":1000,"height":700})
        r=get(method="winc/readFile")
        send(dict(id=r["id"],result=dict(content=dict(path=str(source),token=1,bytes=source.stat().st_size))))
        r=get(method="winc/setDirty");assert not r["params"]["dirty"]
        v=r["params"]["version"];get(method="winc/render")
        return v
    frame=d/"frame";frame.touch()
    def render(tab,events,initial=False):
        global serial
        serial+=1;i=serial
        req(i,"winc/canvasFrame",dict(page="diagram",tab=tab,id="canvas",width=1000,height=700,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+i),initial=initial,events=events))
        r=get(id=i)["result"]
        assert frame.stat().st_size==r["bytes"]==r["width"]*r["height"]*4
    def click(x,y):
        return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]

    orig=d/"official.drawio.png";orig.write_bytes((root/"tests/fixtures/official-background-border.drawio.png").read_bytes())
    initial=orig.read_bytes();model=semantic(embedded(orig));tab=42;v=load(orig,tab)
    render(tab,[],True);render(tab,click(75,684)*5)
    # No selection: top right middle tab becomes Export. Use UI border prompt.
    render(tab,click(888,82));render(tab,click(888,274));r=get(method="winc/showInput")
    assert r["params"]["value"]=="24" and "0–512" in r["params"]["title"]
    send(dict(id=r["id"],result={"value":"13"}));get(method="winc/redrawCanvas")
    render(tab,[])
    im=Image.frombytes("RGBA",(1000,700),frame.read_bytes());assert im.getchannel("A").getextrema()==(255,255)
    im.save(root/"docs/screenshots/export-options.png")
    def save(outExt,token):
        global serial
        dest=d/(f"native-{token}.drawio."+outExt)
        if outExt=="svg":
            render(tab,click(887,399));r=get(method="winc/showInput")
            send(dict(id=r["id"],result={"value":dest.name}));get(method="winc/redrawCanvas")
            assert dest.exists() and orig.read_bytes()==initial
            assert len(embedded(dest).findall("diagram"))==1
            assert semantic(embedded(dest).findall("diagram")[0])==semantic(embedded(orig).findall("diagram")[-1])
        else:
            dest.touch();serial+=1
            req(serial,"winc/save",dict(page="diagram",tab=tab,path=str(dest),version=v,saveToken="opaque",output=dict(path=str(dest),token=token,maxBytes=16777216)))
            r=get(id=serial)["result"];assert r["bytes"]==dest.stat().st_size and orig.read_bytes()==initial and semantic(embedded(dest))==model
            note("winc/saveFinished",dict(page="diagram",tab=tab,version=v,token=token,saved=True));get(method="winc/redrawCanvas")
        return dest
    cropped=save("png",500)
    w,h=struct.unpack(">II",cropped.read_bytes()[16:24])
    assert w<500 and h<400 and w>300 and h>250
    render(tab,click(888,214)) # true transparent, not a white-colored equivalent
    transparent=save("png",501)
    assert transparent.read_bytes()[16:24]==cropped.read_bytes()[16:24]
    assert transparent.read_bytes()[25]==6, "PNG must use RGBA color type"
    render(tab,click(943,155)) # Paper
    svg=save("svg",502);e=ET.parse(svg).getroot()
    assert e.get("width")=="1195" and e.get("height")=="853" and e.find("{http://www.w3.org/2000/svg}rect") is None
    paper=save("png",503);assert struct.unpack(">II",paper.read_bytes()[16:24])==(1195,853)
    for i,path in enumerate((cropped,transparent,svg,paper)):
        reopen=50+i;load(path,reopen);render(reopen,[],True);render(reopen,click(75,684)*5)
        note("winc/pageClosed",{"page":"diagram","tab":reopen})
    print("RSS after cropped and whole-paper exports and reopens:",rss(p.pid))
    try: print("Linux helper high-water RSS:",next(x for x in pathlib.Path(f"/proc/{p.pid}/status").read_text().splitlines() if x.startswith("VmHWM:")))
    except (OSError,StopIteration): pass
    note("winc/pageClosed",{"page":"diagram","tab":tab})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: official color PNG; native export UI, border, transparent crop, whole-paper SVG/PNG, same version, single-page SVG and full six-page PNG upon reopen")

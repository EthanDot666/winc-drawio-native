#!/usr/bin/env python3
"""Actual archived helper interop: bounded source prompt, reload and text images."""
import json, os, pathlib, struct, subprocess, tempfile, urllib.parse, xml.etree.ElementTree as ET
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
def note(method,params):send(dict(method=method,params=params))
def req(id,method,params):send(dict(id=id,method=method,params=params))
def get(method=None,id=None):
    while True:
        r=recv()
        if r.get("error"): raise AssertionError(r)
        if (method is not None and r.get("method")==method) or (id is not None and r.get("id")==id): return r

def embedded(path):
    b=path.read_bytes()
    if b.startswith(b"\x89PNG"):
        i=8
        while i+12<=len(b):
            n,t=struct.unpack(">I4s",b[i:i+8]);v=b[i+8:i+8+n];i+=n+12
            if t==b"tEXt" and v.startswith(b"mxfile\0"):
                return urllib.parse.unquote_to_bytes(v[7:].decode())
        raise AssertionError("missing model")
    return ET.fromstring(b).get("content").encode()
def label(data):
    return ET.fromstring(data).find(".//mxCell[@vertex='1']")
with tempfile.TemporaryDirectory() as temp:
    d=pathlib.Path(temp)
    note("winc/initialize",{"settings":{"interfaceLayout":"classic"},"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
    orig=d/"official.drawio"
    # Real official single-page uncompressed XML is edited through the bounded
    # stable native source dialog. Staging source never changes on helper save.
    raw=(root/"tests/fixtures/official-text-lines.drawio").read_bytes()
    orig.write_bytes(raw)
    serial=100
    tab=42
    def supply(r,source):
        send(dict(id=r["id"],result=dict(content=dict(path=str(source),token=1,bytes=source.stat().st_size))))
    def load(source,tab):
        note("winc/pageOpened",{"page":"diagram","tab":tab,"path":str(source),"remote":None,"width":1000,"height":700})
        supply(get(method="winc/readFile"),source)
        r=get(method="winc/setDirty");assert not r["params"]["dirty"]
        get(method="winc/render");return r["params"]["version"]
    v=load(orig,tab)
    frame=d/"frame";frame.touch()
    def render(events,initial=False,tab=42):
        global serial
        serial+=1
        req(serial,"winc/canvasFrame",dict(page="diagram",tab=tab,id="canvas",width=1000,height=700,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+serial),initial=initial,events=events))
        r=get(id=serial)["result"]
        assert frame.stat().st_size==r["bytes"]==r["width"]*r["height"]*4
    def click(x,y):
        return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
    def source():
        render(click(791,15));r=get(method="winc/showInput")
        assert "XML" in r["params"]["title"],r
        return r
    def reply(r,val):
        send(dict(id=r["id"],result={"value":val}))
        r=get(method="winc/setDirty"); get(method="winc/redrawCanvas")
        return r["params"]
    render([],True)
    prompt=source();xml=prompt["params"]["value"]
    assert label(xml).get("value")=="Start<div>验证流程</div>"
    assert not reply(prompt,"<mxfile>")["dirty"]
    assert not reply(source(),xml.replace('id="Az2EhPLoIUIJ0vSY-lgj-1"','id="0"'))["dirty"]
    changed=xml.replace("Start","Ready").replace("fontStyle=7;","fontStyle=15;fontColor=#dd0000;")
    r=reply(source(),changed);assert r["dirty"] and r["version"]==v+1
    v=r["version"]
    # Dirty tab never requests an external read through Reload; undo may clear.
    render(click(597,48))
    render(click(180,48));r=get(method="winc/setDirty");assert not r["params"]["dirty"]
    render(click(212,48));r=get(method="winc/setDirty");assert r["params"]["dirty"];v=r["params"]["version"]
    def save(ext,token):
        global serial
        dest=d/("native-"+str(token)+ext);dest.touch()
        serial+=1
        req(serial,"winc/save",dict(page="diagram",tab=tab,path=str(dest),version=v,saveToken="opaque",output=dict(path=str(dest),token=token,maxBytes=16777216)))
        r=get(id=serial)["result"];assert r["bytes"]==dest.stat().st_size and orig.read_bytes()==raw
        note("winc/saveFinished",dict(page="diagram",tab=tab,version=v,token=token,saved=True));get(method="winc/redrawCanvas")
        return dest
    svg=save(".drawio.svg",500);png=save(".drawio.png",501)
    model=embedded(svg);assert model==embedded(png)
    val=label(model);assert val.get("value")=="Ready<div>验证流程</div>" and "fontStyle=15" in val.get("style")
    texts=ET.parse(svg).findall("{http://www.w3.org/2000/svg}text")
    assert [t.text for t in texts]==["Ready","验证流程"]
    assert all(t.get("text-decoration")=="underline line-through" and t.get("fill")=="#dd0000" for t in texts)
    for i,path in enumerate((svg,png)):
        load(path,60+i);render([],True,60+i);note("winc/pageClosed",{"page":"diagram","tab":60+i})
    render([])
    Image.frombytes("RGBA",(1000,700),frame.read_bytes()).save(root/"docs/screenshots/text-interchange.png")
    # Reject a malformed staged reload, keeping exact editable model.
    invalid=d/"bad";invalid.write_text("<mxfile>",encoding="utf-8")
    render(click(597,48));supply(get(method="winc/readFile"),invalid);get(method="winc/redrawCanvas")
    prompt=source();assert label(prompt["params"]["value"]).get("value")=="Ready<div>验证流程</div>"
    send(dict(id=prompt["id"],result={}))
    # Successful explicit clean reload reflects a new host snapshot, never
    # automatically reading or editing original files outside Winc staging.
    valid=d/"valid";valid.write_bytes(model.replace(b"Ready",b"Reloaded"))
    render(click(597,48));supply(get(method="winc/readFile"),valid)
    r=get(method="winc/setDirty");assert not r["params"]["dirty"];get(method="winc/redrawCanvas")
    prompt=source();assert label(prompt["params"]["value"]).get("value")=="Reloaded<div>验证流程</div>"
    send(dict(id=prompt["id"],result={}))
    print("RSS after source edit, SVG/PNG roundtrip and reload:",rss(p.pid))
    note("winc/pageClosed",{"page":"diagram","tab":tab})
    note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: real official multiline source; native source validation, staged save, SVG/PNG reopens, explicit reload")

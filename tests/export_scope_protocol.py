#!/usr/bin/env python3
"""Final bounded package: real native selection / layer / container image saves."""
import json, os, pathlib, shutil, struct, subprocess, tempfile, urllib.parse, xml.etree.ElementTree as ET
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
def get(method=None,id=None,error=False):
    while True:
        r=recv()
        if r.get("error") and not error: raise AssertionError(r)
        if (method is not None and r.get("method")==method) or (id is not None and r.get("id")==id): return r
def model(path):
    b=path.read_bytes()
    if b.startswith(b"\x89PNG"):
        i=8
        while i+12<=len(b):
            n,t=struct.unpack(">I4s",b[i:i+8]);v=b[i+8:i+8+n];i+=n+12
            if t==b"tEXt" and v.startswith(b"mxfile\0"): return urllib.parse.unquote_to_bytes(v[7:].decode())
        raise AssertionError("missing model")
    return ET.fromstring(b).get("content").encode()
def semantic(n):
    return (n.tag,n.attrib,(n.text or "").strip(),[semantic(c) for c in n])
def artwork(path):
    return [e.text for e in ET.parse(path).getroot().iter("{http://www.w3.org/2000/svg}text")]
with tempfile.TemporaryDirectory() as temp:
    d=pathlib.Path(temp)
    note("winc/initialize",{"settings":{"interfaceLayout":"classic"},"protocol":1,"version":"0.4.0","locale":"zh-CN","capabilities":{"canvas":{"version":1}}})
    serial=100
    def load(source,tab):
        note("winc/pageOpened",{"page":"diagram","tab":tab,"path":str(source),"remote":None,"width":1000,"height":700})
        r=get(method="winc/readFile");assert r["params"]["staged"] is True
        send(dict(id=r["id"],result=dict(content=dict(path=str(source),token=1,bytes=source.stat().st_size))))
        r=get(method="winc/setDirty");assert not r["params"]["dirty"]
        get(method="winc/render");return r["params"]["version"]
    frame=d/"frame";frame.touch()
    def render(tab,events,initial=False):
        global serial
        serial+=1
        req(serial,"winc/canvasFrame",dict(page="diagram",tab=tab,id="canvas",width=1000,height=700,scale=1,format="rgbaFile",target=dict(path=str(frame),token=100+serial),initial=initial,events=events))
        r=get(id=serial)["result"]
        assert frame.stat().st_size==r["bytes"]==r["width"]*r["height"]*4
    def click(x,y):
        return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
    def save(tab,version,source,name,token,refuse=False):
        global serial
        dest=d/name;dest.touch()
        raw=source.read_bytes()
        serial+=1
        req(serial,"winc/save",dict(page="diagram",tab=tab,path=str(dest),version=version,saveToken="opaque",output=dict(path=str(dest),token=token,maxBytes=16777216)))
        r=get(id=serial,error=refuse)
        assert source.read_bytes()==raw
        if refuse:
            assert r.get("error") and dest.stat().st_size==0,r
            return
        assert r["result"]["bytes"]==dest.stat().st_size
        note("winc/saveFinished",dict(page="diagram",tab=tab,version=version,token=token,saved=True));get(method="winc/redrawCanvas")
        return dest
    def reopen(path,tab):
        load(path,tab);render(tab,[],True)
        note("winc/pageClosed",{"page":"diagram","tab":tab})
    orig=d/"official.drawio.png";orig.write_bytes((root/"tests/fixtures/official-expanded-containers.drawio.png").read_bytes())
    original=semantic(ET.fromstring(model(orig)))
    tab=42;v=load(orig,tab);render(tab,[],True);render(tab,click(75,684)*4)
    # Select the title of actual vertical container, retain selected descendants.
    render(tab,click(645,171));render(tab,click(718,15));render(tab,click(888,313));render(tab,click(888,214));render(tab,click(888,274))
    r=get(method="winc/showInput");assert r["params"]["value"]=="24",r
    send(dict(id=r["id"],result={"value":"13"}));get(method="winc/redrawCanvas")
    render(tab,[])
    Image.frombytes("RGBA",(1000,700),frame.read_bytes()).save(root/"docs/screenshots/final-selection-export.png")
    save(tab,v,orig,"selection.drawio.svg",501,True);png=save(tab,v,orig,"selection.drawio.png",502)
    assert struct.unpack(">II",png.read_bytes()[16:24])==(228,228)
    assert original==semantic(ET.fromstring(model(png)))
    reopen(png,60)
    # With no selection, refuse rather than falling back to full-page visual.
    render(tab, click(740,620))
    save(tab,v,orig,"empty-selection.drawio.png",503,True)
    render(tab,click(825,155)) # Drawing
    save(tab,v,orig,"full-containers.drawio.svg",504,True);fullpng=save(tab,v,orig,"full-containers.drawio.png",505)
    assert original==semantic(ET.fromstring(model(fullpng)))
    reopen(fullpng,62)
    # Historical previously exported multi-page SVG loads without data loss; resaving SVG is refused.
    legacy=d/"legacy.drawio.svg";legacy.write_bytes((root/"tests/qualification/native-full-containers.drawio.svg").read_bytes())
    lv=load(legacy,65);render(65,[],True)
    save(65,lv,legacy,"legacy-rejected.drawio.svg",509,True)
    legacyxml=save(65,lv,legacy,"legacy-preserved.drawio",510)
    assert semantic(ET.parse(legacyxml).getroot())==original
    note("winc/pageClosed",{"page":"diagram","tab":65})
    # Provide only synthetic generated artifacts for actual browser reverse-open,
    # optional and outside the repository; CI does not need this directory.
    if dest:=os.environ.get("ND_QUALIFICATION_DIR"):
        dest=pathlib.Path(dest);dest.mkdir(parents=True,exist_ok=True)
        for f in (png,fullpng):shutil.copyfile(f,dest/f.name)
    note("winc/pageClosed",{"page":"diagram","tab":tab})
    layer=d/"layers.drawio";layer.write_bytes((root/"tests/fixtures/official-layer-locked-reordered.drawio").read_bytes())
    tab=43;v=load(layer,tab);render(tab,[],True)
    layerfull=save(tab,v,layer,"layers.drawio.svg",506)
    assert {"Upper","FIFO","Lower","控制","request"}.issubset(artwork(layerfull)),artwork(layerfull)
    render(tab,click(915,15));render(tab,click(802,184))
    r=get(method="winc/setDirty");assert r["params"]["dirty"];v=r["params"]["version"]
    render(tab,click(718,15));render(tab,[])
    Image.frombytes("RGBA",(1000,700),frame.read_bytes()).save(root/"docs/screenshots/final-hidden-layer-export.png")
    hidensvg=save(tab,v,layer,"hidden.drawio.svg",507);hidenpng=save(tab,v,layer,"hidden.drawio.png",508)
    assert set(artwork(hidensvg))=={"Upper","控制"},artwork(hidensvg)
    cells={c.get("id"):c for c in ET.fromstring(model(hidensvg)).iter("mxCell")}
    assert cells["blocks"].get("visible")=="0" and cells["cross"].get("source")=="fifo" and cells["cross"].get("target")=="control"
    assert model(hidensvg)==model(hidenpng)
    reopen(hidenpng,64)
    print("RSS after selected, whole container, hidden-layer exports and reopens:",rss(p.pid))
    try: print("Linux helper HWM:",next(x for x in pathlib.Path(f"/proc/{p.pid}/status").read_text().splitlines() if x.startswith("VmHWM:")))
    except (OSError,StopIteration):pass
    note("winc/pageClosed",{"page":"diagram","tab":tab});note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: official expanded containers, selection PNG + 7-page exact XML and legacy SVG preservation, visible multi-layer/group and hidden layer/edge artwork; staged save/reopen")

#!/usr/bin/env python3
"""Actual native helper edge-label raster/SVG regression; synthetic models only.
Canvas uses Compact's full drawing area with a transparent fixed fit extent.
Expected anchors are hand-calculated independently from the source routes.
"""
import json, pathlib, struct, subprocess, tempfile, urllib.parse, xml.etree.ElementTree as ET
from native_common import native_path

ROOT=pathlib.Path(__file__).resolve().parents[1]
# 800x600 logical canvas: extent 736x540 plus fit margins (32,30) on each
# side makes document zoom exactly 1.0, independent of machine/DPI.
W,H=800,600
SIZE=18
CASES=[
    ("horizontal positive normal",[(120,160),(620,160)],0,24,(0,0),"Horizontal",(370,136)),
    ("horizontal reverse",[(620,180),(120,180)],.4,18,(0,0),"Reverse",(270,198)),
    ("vertical positive normal",[(350,80),(350,460)],-.5,30,(0,0),"Vertical",(380,175)),
    ("vertical reverse negative normal",[(400,465),(400,75)],0,-24,(0,0),"Upward",(424,270)),
    # Segment lengths 60, 300, 460 = 820. Midpoint progress is 410 units,
    # i.e. 50 to the right of third segment origin. Negative normal is down.
    ("unequal elbow negative normal and offset",[(100,120),(160,120),(160,420),(620,420)],0,-20,(13,-7),"Elbow A",(223,433)),
    # 25% progress is 205; after first 60, second segment travels 145 down.
    ("unequal elbow positive normal and offset",[(100,120),(160,120),(160,420),(620,420)],-.5,30,(7,10),"Elbow B",(197,275)),
    ("long caption",[(80,280),(656,280)],0,36,(0,0),"A long caption stays on one line across a wide ordinary connector",(368,244)),
    # Nonrelative geometry means endpoints midpoint, plus explicit offset.
    ("nonrelative endpoint midpoint",[(80,80),(150,80),(150,400),(580,400)],None,None,(9,-4),"Absolute",(339,236)),
]


def model(case):
    _,points,x,y,(ox,oy),caption,_=case
    root=ET.Element("mxGraphModel",{"page":"0","grid":"0","syntheticUnknown":"preserve me"})
    cells=ET.SubElement(root,"root")
    ET.SubElement(cells,"mxCell",{"id":"0"});ET.SubElement(cells,"mxCell",{"id":"1","parent":"0"})
    # The invisible fit extent is still a regular editable text vertex; no
    # unsupported hidden object or per-frame geometry guessing is involved.
    extent=ET.SubElement(cells,"mxCell",{"id":"extent","parent":"1","vertex":"1","value":"","style":"text;html=0;fillColor=none;strokeColor=none;"})
    ET.SubElement(extent,"mxGeometry",{"x":"0","y":"0","width":"736","height":"540","as":"geometry"})
    style=f"endArrow=none;startArrow=none;rounded=0;html=0;strokeColor=#202020;fontColor=#d800ab;fontSize={SIZE};align=center;verticalAlign=middle;"
    if len(points)>2:style+="edgeStyle=orthogonalEdgeStyle;"
    edge=ET.SubElement(cells,"mxCell",{"id":"caption","parent":"1","edge":"1","value":caption,"style":style,"customInert":"retain"})
    attrs={"as":"geometry"}
    if x is not None:attrs.update(relative="1",x=str(x),y=str(y))
    geo=ET.SubElement(edge,"mxGeometry",attrs)
    for name,(px,py) in (("sourcePoint",points[0]),("targetPoint",points[-1])):
        ET.SubElement(geo,"mxPoint",{"as":name,"x":str(px),"y":str(py)})
    if len(points)>2:
        arr=ET.SubElement(geo,"Array",{"as":"points"})
        for px,py in points[1:-1]:ET.SubElement(arr,"mxPoint",{"x":str(px),"y":str(py)})
    if ox or oy:ET.SubElement(geo,"mxPoint",{"as":"offset","x":str(ox),"y":str(oy)})
    ET.SubElement(root,"unknownExtension",{"value":"opaque metadata, not touched"})
    return ET.tostring(root,encoding="utf-8")


def color_bbox(raw,w,h):
    """Find only magenta label glyph cores, never achromatic edges/chrome."""
    lo_x,lo_y,hi_x,hi_y=w,h,-1,-1
    for i in range(0,len(raw),4):
        r,g,b,a=raw[i:i+4]
        if a==255 and r>120 and b>80 and r-g>65 and b-g>45:
            x,y=(i//4)%w,(i//4)//w
            lo_x,lo_y,hi_x,hi_y=min(lo_x,x),min(lo_y,y),max(hi_x,x),max(hi_y,y)
    assert hi_x>lo_x and hi_y>lo_y,(lo_x,lo_y,hi_x,hi_y)
    return lo_x,lo_y,hi_x,hi_y


def embedded_png(blob):
    assert blob[:8]==b"\x89PNG\r\n\x1a\n"
    i=8
    while i+12<=len(blob):
        size,kind=struct.unpack(">I4s",blob[i:i+8]);value=blob[i+8:i+8+size];i+=12+size
        if kind==b"tEXt" and value.startswith(b"mxfile\0"):
            return urllib.parse.unquote_to_bytes(value[7:].decode())
    raise AssertionError("PNG missing editable model")


with tempfile.TemporaryDirectory() as td:
    d=pathlib.Path(td);frame=d/"frame";frame.touch();stage=d/"stage";stage.touch()
    p=subprocess.Popen([native_path(ROOT)],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    serial=100;tab=40
    def send(m):
        b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
    def recv():
        n=None
        while True:
            line=p.stdout.readline()
            if not line:raise AssertionError(p.stderr.read().decode(errors="replace"))
            if line==b"\r\n":break
            if line.lower().startswith(b"content-length:"):n=int(line.split(b":")[1])
        return json.loads(p.stdout.read(n))
    def check(m):
        if m.get("method")=="winc/setDirty":assert m["params"]["version"]==0 and not m["params"]["dirty"],m
        assert "error" not in m,m
    def get(method):
        while True:
            r=recv();check(r)
            if r.get("method")==method:return r
    def req(method,params,error=False):
        global serial
        serial+=1;send(dict(id=serial,method=method,params=params))
        while True:
            r=recv()
            if r.get("id")==serial:
                assert ("error" in r)==error,r
                return r
            check(r)
    def barrier():req("harness/barrier",{},error=True)
    send(dict(method="winc/initialize",params=dict(protocol=1,version="0.4.0",locale="en-US",settings=dict(interfaceLayout="compact",rasterQuality="native",canvasViewScale="100",followWincFont=False,workspaceTheme="light"))))
    barrier()
    def save(origin,suffix):
        token=serial+1
        result=req("winc/save",dict(page="diagram",tab=tab,path=str(d/("output"+suffix)),version=0,output=dict(path=str(stage),token=token,maxBytes=16777216)))["result"]
        data=stage.read_bytes();assert result["version"]==0 and result["bytes"]==len(data)
        send(dict(method="winc/saveFinished",params=dict(page="diagram",tab=tab,version=0,token=token,saved=False)));barrier()
        return data
    try:
        for case in CASES:
            name,_,_,_,_,caption,(ax,ay)=case;tab+=1;origin=d/f"case-{tab}.drawio";raw=model(case);origin.write_bytes(raw)
            send(dict(method="winc/pageOpened",params=dict(page="diagram",tab=tab,path=str(origin),width=W,height=H)))
            r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(origin),bytes=len(raw),token=tab))))
            get("winc/render");barrier()
            baseline=save(origin,".drawio")
            # Actual pixel geometry at 100% and 125% pixel scale. A real
            # native frame is always read, not a simulated label function.
            for dpi in (1,1.25):
                wp,hp=round(W*dpi),round(H*dpi)
                result=req("winc/canvasFrame",dict(page="diagram",tab=tab,id="canvas",width=wp,height=hp,scale=dpi,initial=(dpi==1),format="rgbaFile",target=dict(path=str(frame),token=serial+1),events=[]))["result"]
                assert result["width"]==wp and result["height"]==hp and result["bytes"]==wp*hp*4
                l,t,r,b=color_bbox(frame.read_bytes(),wp,hp)
                cx=(l+r+1)/2/dpi-32;cy=(t+b+1)/2/dpi-30
                assert abs(cx-ax)<8 and abs(cy-ay)<8,(name,dpi,(cx,cy),(ax,ay),(l,t,r,b))
                if name=="long caption":assert (r-l+1)/dpi>160,(name,r-l)
                barrier()
            svg=save(origin,".drawio.svg");svgroot=ET.fromstring(svg)
            assert svgroot.get("content").encode("utf-8")==baseline,name
            text=[n for n in svgroot.findall(".//{http://www.w3.org/2000/svg}text") if n.get("fill","").lower()=="#d800ab"]
            assert len(text)==1 and text[0].text==caption,(name,[n.text for n in text])
            n=text[0];sx=float(n.get("x"))+float(n.get("textLength"))/2;sy=float(n.get("y"))-SIZE*.34
            assert abs(sx-ax)<.2 and abs(sy-ay)<.2,(name,(sx,sy),(ax,ay))
            if name=="long caption":assert float(n.get("textLength"))>160
            png=save(origin,".drawio.png");assert embedded_png(png)==baseline
            assert b"preserve me" in baseline and b"opaque metadata, not touched" in baseline and b"customInert" in baseline
            assert save(origin,".drawio")==baseline and origin.read_bytes()==raw
            # Actual no-op Undo after rendering/export must leave version zero.
            req("winc/canvasFrame",dict(page="diagram",tab=tab,id="canvas",width=W,height=H,scale=1,format="rgbaFile",target=dict(path=str(frame),token=serial+1),events=[dict(type="key",key="z",modifiers=["ctrl"],x=100,y=100)]));barrier()
            assert save(origin,".drawio")==baseline
            send(dict(method="winc/pageClosed",params=dict(page="diagram",tab=tab)));barrier()
        send(dict(method="winc/exit",params={}));p.wait(timeout=10);assert p.returncode==0
    finally:
        if p.poll() is None:p.kill();p.wait(timeout=10)
print("PASS: actual canvas at 100/125%, SVG world-anchor/textLength, PNG embedded model, straight/reverse/elbow/offset/long captions, no dirty or XML loss")

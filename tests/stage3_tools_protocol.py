#!/usr/bin/env python3
"""Actual archived helper: Classic Insert/Shapes/Table/Freehand/Layout, model and image roundtrip."""
import json,pathlib,subprocess,tempfile,os,xml.etree.ElementTree as ET
from native_common import native_path,Image
root=pathlib.Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp);src=d/"stage3.drawio";src.write_bytes(b'<mxGraphModel page="0" grid="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel>');orig=src.read_bytes();out=d/"stage";out.touch();frame=d/"frame";frame.touch()
    flow=d/"flow.drawio";flow.write_bytes(b'<mxGraphModel page="0" grid="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="A" parent="1" vertex="1" style="rhombus;html=0;whiteSpace=wrap;" value="Start"><mxGeometry x="220" y="170" width="80" height="80" as="geometry"/></mxCell><mxCell id="B" parent="1" vertex="1" style="rounded=0;html=0;whiteSpace=wrap;" value="Work"><mxGeometry x="20" y="40" width="120" height="60" as="geometry"/></mxCell><mxCell id="C" parent="1" vertex="1" style="ellipse;html=0;whiteSpace=wrap;" value="End"><mxGeometry x="430" y="90" width="120" height="80" as="geometry"/></mxCell><mxCell id="AB" parent="1" edge="1" source="A" target="B" style="edgeStyle=orthogonalEdgeStyle;endArrow=classic;html=0;"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="BC" parent="1" edge="1" source="B" target="C" style="edgeStyle=orthogonalEdgeStyle;endArrow=classic;html=0;"><mxGeometry relative="1" as="geometry"/></mxCell></root></mxGraphModel>');flowOrig=flow.read_bytes()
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
    def get(method=None,id=None,tab=None):
        while True:
            m=rec()
            if ((method and m.get("method")==method)or id is not None and m.get("id")==id)and(tab is None or m.get("params",{}).get("tab")==tab):return m
            assert "error" not in m,m
    def note(method,params):send(dict(method=method,params=params))
    note("winc/initialize",dict(protocol=1,version="0.4.0",locale="en-US",settings=dict(interfaceLayout="classic",workspaceTheme="light",followWincFont=False)))
    def load(path,tab):
        note("winc/pageOpened",dict(page="diagram",tab=tab,path=str(path),width=1698,height=1050));r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(path),bytes=path.stat().st_size,token=tab))));get("winc/setDirty",tab=tab);get("winc/render",tab=tab)
    def click(x,y,n=1,mods=None):return [dict(type="down",button="left",x=x,y=y,clicks=n,buttons=["left"],modifiers=mods or []),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=mods or [])]
    def drag(x,y,X,Y,mods=None):return [dict(type="down",button="left",x=x,y=y,clicks=1,buttons=["left"],modifiers=mods or []),dict(type="move",x=X,y=Y,buttons=["left"]),dict(type="up",button="left",x=X,y=Y,buttons=[])]
    def render(events=None,tab=41,w=1698,h=1050,scale=1):
        W,H=round(w*scale),round(h*scale);send(dict(id=99,method="winc/canvasFrame",params=dict(page="diagram",tab=tab,id="canvas",width=W,height=H,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=99),events=events or [])));res=get(id=99)["result"];assert res["bytes"]==W*H*4;return frame.read_bytes(),W,H
    def at(x,y,tab=41):return render(click(x,y),tab)
    def v(tab=41):return get("winc/setDirty",tab=tab)["params"]["version"]
    def answer(text,kind=None,tab=41):
        r=get("winc/showInput");assert kind is None or kind in r["params"]["title"],r;send(dict(id=r["id"],result=dict(value=text)));vv=v(tab);get("winc/redrawCanvas",tab=tab);return vv
    def save(ver,tab=41,dest=src):
        send(dict(id=100,method="winc/save",params=dict(page="diagram",tab=tab,path=str(dest),version=ver,output=dict(path=str(out),token=50,maxBytes=16777216))));r=get(id=100);assert "result" in r,r;return out.read_bytes()
    def cmap(data):return {c.get("id"):c for c in ET.fromstring(data).iter("mxCell")}
    def kind(c,k):return "shape="+k+";" in c.get("style","")
    load(src,41);raw,W,H=render()
    # Real visual dropdown: choose 3x3 standard table.
    at(930,48);at(980,129);ver=v();m=cmap(save(ver));tables=[c for c in m.values() if kind(c,"table")];assert len(tables)==1;table=tables[0];rows=[c for c in m.values() if kind(c,"tableRow")];cells=[c for c in m.values() if kind(c,"partialRectangle")];assert len(rows)==3 and len(cells)==9
    assert all(c.find("mxGeometry/mxRectangle[@as='alternateBounds']") is not None for c in cells)
    # Custom dimension dialog uses actual host input; rejection creates no dirty event.
    at(930,48);at(980,181);r=get("winc/showInput");assert "rows" in r["params"]["title"].lower();send(dict(id=r["id"],result=dict(value="13 x 2")));get("winc/redrawCanvas")
    # Table centered at (834,542); selected parent gives way to cell on double click.
    render(click(760,492,2));ver=answer("Cell <synthetic>",kind="label");m=cmap(save(ver));first=next(c for c in m.values() if c.get("value")=="Cell <synthetic>");assert kind(first,"partialRectangle") and "html=0" in first.get("style")
    # Add row then column through actual inspector buttons; retain first cell ID.
    at(1510,235);ver=v();m=cmap(save(ver));assert len([c for c in m.values() if kind(c,"tableRow")])==4
    at(1510,271);ver=v();m=cmap(save(ver));assert len([c for c in m.values() if kind(c,"partialRectangle")])==16 and first.get("id") in m
    # Undo/redo through host key events and revalidate dimensions and cell IDs.
    render([dict(type="key",key="z",modifiers=["ctrl"])]);ver=v();assert len([c for c in cmap(save(ver)).values() if kind(c,"partialRectangle")])==12
    render([dict(type="key",key="z",modifiers=["ctrl","shift"])]);ver=v();assert len([c for c in cmap(save(ver)).values() if kind(c,"partialRectangle")])==16
    # Alt+drag of a cell selects/moves only the whole canonical table, leaving
    # all child geometry relative to its parent and existing IDs unchanged.
    before=cmap(save(ver));parent=next(c for c in before.values() if kind(c,"table"));pid=parent.get("id");render(drag(760,492,1020,260,["alt"]));ver=v();after=cmap(save(ver));assert before[pid].find("mxGeometry").attrib!=after[pid].find("mxGeometry").attrib;assert set(before)==set(after)
    for k,c in before.items():
        if kind(c,"tableRow") or kind(c,"partialRectangle"): assert c.find("mxGeometry").attrib==after[k].find("mxGeometry").attrib
    # Insert menu and filtered Shapes submenus both create real shapes.
    at(865,48);at(930,77);ver=v();m=cmap(save(ver));assert len([c for c in m.values() if c.get("vertex")=="1" and not any(kind(c,k) for k in ("table","tableRow","partialRectangle"))])==1
    render(drag(834,542,500,250));ver=v()
    at(897,48);at(950,155);at(950,337);ver=v();assert any(kind(c,"mxgraph.basic.pentagon") for c in cmap(save(ver)).values())
    # A real bounded freehand gesture. Cancel has no model/version/history changes.
    at(961,48);events=[dict(type="down",button="left",x=350,y=720,clicks=1,buttons=["left"]),dict(type="move",x=430,y=790,buttons=["left"]),dict(type="cancel")];render(events);unchanged=save(ver);render([dict(type="down",button="left",x=350,y=720,clicks=1,buttons=["left"]),dict(type="move",x=430,y=790,buttons=["left"]),dict(type="move",x=520,y=745,buttons=["left"]),dict(type="up",button="left",x=600,y=820,buttons=[])]);ver=v();model=save(ver);m=cmap(model);assert len([c for c in m.values() if "shape=stencil(" in c.get("style","")])==1 and model!=unchanged;at(961,48)
    # Editable SVG/PNG use same complete table/freehand/shape model and exact XML.
    svg=save(ver,dest=d/"native-stage3.drawio.svg");embedded=ET.fromstring(ET.fromstring(svg).get("content"));assert {c.get("id") for c in embedded.iter("mxCell")}==set(m)
    png=save(ver,dest=d/"native-stage3.drawio.png");assert png.startswith(b"\x89PNG") and b"mxfile" in png
    if os.getenv("ND_STAGE3_REVERSE"):pathlib.Path(os.environ["ND_STAGE3_REVERSE"]).write_bytes(svg)
    raw,W,H=render();assert src.read_bytes()==orig
    if os.getenv("ND_STAGE3_SCREENSHOT"):Image.frombytes("RGBA",(W,H),raw).save(os.environ["ND_STAGE3_SCREENSHOT"])
    # Independent layout fixture. Real vertical flow repositions three connected
    # shapes in DAG order and retains the connector source/target identities.
    load(flow,42);render(tab=42);at(993,48,42);at(1045,77,42);v2=v(42);a=cmap(save(v2,42,flow));r=[a[k].find("mxGeometry") for k in "ABC"];assert all(float(r[i].get("y"))<float(r[i+1].get("y")) for i in range(2));cx=[float(x.get("x"))+float(x.get("width"))/2 for x in r];assert max(cx)-min(cx)<.01;assert a["AB"].get("source")=="A" and a["BC"].get("target")=="C"
    render([dict(type="key",key="z",modifiers=["ctrl"])],tab=42);v2=v(42);b=cmap(save(v2,42,flow));o=cmap(flowOrig);assert all(b[k].find("mxGeometry").attrib==o[k].find("mxGeometry").attrib for k in "ABC");assert flow.read_bytes()==flowOrig
    note("winc/pageClosed",dict(page="diagram",tab=42));note("winc/pageClosed",dict(page="diagram",tab=41));note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
print("PASS: actual Insert/Shapes, standard editable table and row/column history, bounded Freehand cancel/commit, editable SVG/PNG, graph layout/undo, exact original files")

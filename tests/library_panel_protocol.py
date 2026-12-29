#!/usr/bin/env python3
"""Exact packaged helper in synthetic Winc install: local stash, DPI, reuse, reopen."""
import json, pathlib, subprocess, tempfile, os, shutil, xml.etree.ElementTree as ET
from native_common import native_path,Image
root=pathlib.Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp)/"data";plug=d/"plugins"/"dot.drawio-native";(plug/"bin").mkdir(parents=True)
    binary=plug/"bin"/("drawio-native.exe" if os.name=="nt" else "drawio-native");shutil.copyfile(native_path(root),binary);binary.chmod(0o755);shutil.copyfile(root/"plugin.json",plug/"plugin.json")
    src=d/"diagram.drawio";src.write_bytes(b'<mxGraphModel page="0" grid="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="a" parent="1" vertex="1" style="rounded=0;whiteSpace=wrap;html=0;fillColor=#dae8fc;" value="Synthetic A"><mxGeometry x="50" y="90" width="100" height="60" as="geometry"/></mxCell><mxCell id="b" parent="1" vertex="1" style="rounded=0;whiteSpace=wrap;html=0;fillColor=#dae8fc;" value="Synthetic B"><mxGeometry x="280" y="90" width="100" height="60" as="geometry"/></mxCell><mxCell id="e" parent="1" edge="1" source="a" target="b" style="edgeStyle=orthogonalEdgeStyle;endArrow=classic;html=0;" value="Synthetic edge"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="210" y="120"/></Array></mxGeometry></mxCell></root></mxGraphModel>');original=src.read_bytes();frame=d/"frame";frame.touch();stage=d/"stage";stage.touch();stash=d/"dot.drawio-native-data"/"scratchpad.json"
    p=None
    def send(m):
        b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
    def rec():
        while True:
            l=p.stdout.readline()
            if not l:raise AssertionError(p.stderr.read().decode())
            if l.lower().startswith(b"content-length:"):n=int(l.split(b":")[1])
            if l==b"\r\n":break
        return json.loads(p.stdout.read(n))
    def get(method=None,id=None,tab=None):
        while True:
            m=rec()
            if ((method and m.get("method")==method) or id is not None and m.get("id")==id) and (tab is None or m.get("params",{}).get("tab")==tab):return m
            assert "error" not in m,m
    def note(method,params):send(dict(method=method,params=params))
    def start():
        global p
        p=subprocess.Popen([str(binary)],cwd=plug,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
        note("winc/initialize",dict(protocol=1,version="0.4.0",settings=dict(workspaceTheme="light",followWincFont=False)))
    def open_tab(tab):
        note("winc/pageOpened",dict(page="diagram",tab=tab,path=str(src),width=1698,height=1050));r=get("winc/readFile");send(dict(id=r["id"],result=dict(content=dict(path=str(src),bytes=len(original),token=tab))));get("winc/setDirty",tab=tab);get("winc/render",tab=tab)
    def close(*tabs):
        for tab in tabs:note("winc/pageClosed",dict(page="diagram",tab=tab))
        note("winc/exit",{});p.wait(timeout=5);assert p.returncode==0
    def drag(x,y,X,Y):return [dict(type="down",button="left",x=x,y=y,clicks=1,buttons=["left"]),dict(type="move",x=X,y=Y,buttons=["left"]),dict(type="up",button="left",x=X,y=Y,buttons=[])]
    def click(x,y):return [dict(type="down",button="left",x=x,y=y,clicks=1,buttons=["left"]),dict(type="up",button="left",x=x,y=y,buttons=[])]
    def render(events=None,tab=41,scale=1,w=1698,h=1050):
        W,H=round(w*scale),round(h*scale);send(dict(id=99,method="winc/canvasFrame",params=dict(page="diagram",tab=tab,id="canvas",width=W,height=H,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=99),events=events or [])));assert get(id=99)["result"]["bytes"]==W*H*4;return frame.read_bytes(),W,H
    def action(x,y,tab=41):return render(click(x,y),tab)
    def answer(text,tab=41,kind=None):
        r=get("winc/showInput")
        if kind:assert kind in r["params"]["title"],r
        send(dict(id=r["id"],result=dict(value=text)));get("winc/redrawCanvas",tab=tab)
    def version(tab=41):return get("winc/setDirty",tab=tab)["params"]["version"]
    def save(ver,tab=41):
        send(dict(id=100,method="winc/save",params=dict(page="diagram",tab=tab,path=str(src),version=ver,output=dict(path=str(stage),token=100,maxBytes=16777216))));assert "result" in get(id=100);assert src.read_bytes()==original;return {c.get("id"):c for c in ET.parse(stage).iter("mxCell")}
    def stash_names():return [e["name"] for e in json.loads(stash.read_text(encoding="utf8"))["entries"]]
    start();open_tab(41);open_tab(42);render(tab=41);render(tab=42)
    # Real DPI-adjusted canvas gestures start on a shape, not its sidebars.
    def color_bounds(raw,W,H):
        color=bytes((218,232,252,255));hits=[]
        for y in range(100,H-80):
            row=raw[y*W*4:(y+1)*W*4];i=row.find(color,300*4,(W-320)*4);j=row.rfind(color,300*4,(W-320)*4)
            if i>=0 and i%4==0 and j%4==0:hits.append((i//4,y,j//4))
        assert hits;return min(a[0] for a in hits),min(a[1] for a in hits),max(a[2] for a in hits),max(a[1] for a in hits)
    raw,W,H=render(scale=1.25);x0,y0,x1,y1=color_bounds(raw,W,H);x,y=(x0+10)/1.25,(y0+10)/1.25
    ev=drag(x,y,x+40,y+24);ev[0]["modifiers"]=["ctrl"]
    raw,W,H=render(ev,scale=1.25);assert color_bounds(raw,W,H)==(x0+50,y0+30,x1+50,y1+30)
    wheel=dict(type="wheel",x=x+40,y=y+24,dx=0,dy=32,modifiers=["shift"])
    raw,W,H=render([wheel],scale=1.25);assert color_bounds(raw,W,H)==(x0+10,y0+30,x1+10,y1+30)
    wheel["dy"]=-32;render([wheel],scale=1.25);ev=drag(x+40,y+24,x,y);ev[0]["modifiers"]=["ctrl"];render(ev,scale=1.25)
    assert src.read_bytes()==original
    # Explicitly open Scratchpad on both tabs; drag marquee selects both vertices.
    action(80,122,42);action(80,122);render(drag(240,77,1425,1000));action(175,122);answer("Pair",kind="Scratchpad");assert stash_names()==["Pair"]
    # Entry holds only 3 actual selected cells with edge; entire file is never copied.
    cells=json.loads(stash.read_text())["entries"][0]["cells"];assert len(cells)==3 and all("mxCell" in c for c in cells) and src.read_bytes()==original
    raw,W,H=render(scale=1.25)
    if os.getenv("NATIVE_LIBRARY_SCREENSHOT"):Image.frombytes("RGBA",(W,H),raw).save(os.environ["NATIVE_LIBRARY_SCREENSHOT"])
    render(drag(85,153,800,780));v=version();out=save(v);assert len(out)==8
    new=[c for id,c in out.items() if id not in {"0","1","a","b","e"}];edge=next(c for c in new if c.get("edge")=="1");verts=[c for c in new if c.get("vertex")=="1"];assert {c.get("value") for c in verts}=={"Synthetic A","Synthetic B"} and {edge.get("source"),edge.get("target")}=={c.get("id") for c in verts}
    # Reuse selection from inserted subgraph; order, rename, delete are stash-only.
    action(175,122);answer("Second",kind="Scratchpad");assert stash_names()==["Pair","Second"]
    action(202,122);action(177,153);assert stash_names()==["Second","Pair"]
    action(129,153);answer("Renamed",kind="Rename");assert stash_names()==["Renamed","Pair"]
    action(202,153);answer("DELETE",kind="DELETE");assert stash_names()==["Pair"]
    # Other open tab shares store; save must embed no stash payload.
    render(drag(85,153,750,730),tab=42);v2=version(42);assert len(save(v2,42))==8
    close(41,42)
    # Restart helper; locally-stored scratch survives actual restart.
    start();open_tab(41);render();action(80,122);render(drag(85,153,800,780));v=version();assert len(save(v))==8
    # Undo model insertion; Scratchpad contents remain. Close scratch and reuse only style.
    render([dict(type="key",key="z",modifiers=["ctrl"])]);version();action(80,122);action(80,151);action(34,196);v=version();out=save(v);new=[c for id,c in out.items() if id not in {"0","1","a","b","e"}];assert len(new)==1 and new[0].get("value")=="" and "fillColor=#dae8fc" in new[0].get("style")
    # Category-aware search and native geometry actually inserted.
    action(70,86);answer("Flowchart Terminator",kind="Search");render(drag(34,140,800,780));v=version();out=save(v);assert any("shape=mxgraph.flowchart.terminator" in c.get("style","") for c in out.values())
    assert stash_names()==["Pair"] and src.read_bytes()==original;close(41)
print("PASS: two-tab local scratchpad capture/reinsert/remap/edit/order/delete, persistent reopen, DPI, style reuse without labels, category search and staged save")

#!/usr/bin/env python3
"""Actual packed helper, synthetic Winc 0.4.408 live appearance capability.
All source/configuration files and palette/font values are invented tests.
"""
import copy, json, math, os, pathlib, shutil, subprocess, tempfile
from native_common import native_path

ROOT=pathlib.Path(__file__).resolve().parents[1]
W,H=1698,1050
FIELDS=("background","popup","border","text","textMuted","textDim","accent","error","warning","hover","selection","selectionInactive","caret","currentLine","lineNumber","lineNumberCurrent","searchMatch","searchCurrent","modified","added","deleted","keyword","string","number","comment","function")
PALETTE_A=dict(background="#182838ff",popup="#425466e0",border="#a0c0e080",text="#e6efe8ff",textMuted="#a6b9c5ff",textDim="#7f90a1ff",accent="#e0be70ff",error="#ed6060ff",selection="#244c80bc")
PALETTE_B=dict(background="#f1dec5ff",popup="#e8c9a8f0",border="#653b1cb0",text="#382b24ff",textMuted="#79543eff",textDim="#967a63ff",accent="#9a3f13ff",error="#bc2438ff",selection="#ca9c6880")
PALETTE_C=dict(background="#234c3fff",popup="#39574fff",border="#a6d9a078",text="#e3f8ceff",textMuted="#bddeb9ff",textDim="#809f87ff",accent="#f0ce69ff",error="#f0876fff",selection="#6f9b6090")
CONFIG_CARD=(253,246,227,255)
MANUAL=(247,244,238,255) # explicit winc-paper preset


def rgba(s):return tuple(bytes.fromhex(s[1:]))
def opaque(color,bg):
    c,b=rgba(color),rgba(bg);a=c[3]/255
    return tuple(math.floor(x*a+y*(1-a)+.5) for x,y in zip(c[:3],b[:3]))+(255,)
def host_appearance(palette,size,editor_family="Synthetic editor-only face A",editor_size=23):
    # Exact stable source shape: uiFont contains only size; font is editor.
    colors={k:"#607080ff" for k in FIELDS};colors.update(palette)
    return dict(dark=palette is not PALETTE_B,colors=colors,page=dict(lineHeight=21,codeSize=14.45,codeLine=20),font=dict(family=editor_family,weight=900,size=editor_size,lineHeight=42),uiFont=dict(size=size))


with tempfile.TemporaryDirectory() as tmp:
    base=pathlib.Path(tmp);data=base/"data";plug=data/"plugins"/"dot.drawio-native";(plug/"bin").mkdir(parents=True);(data/"themes").mkdir()
    binary=plug/"bin"/("drawio-native.exe" if os.name=="nt" else "drawio-native")
    shutil.copyfile(native_path(ROOT),binary);binary.chmod(0o755);shutil.copyfile(ROOT/"plugin.json",plug/"plugin.json")
    (data/"themes"/"contradictory.json").write_text(json.dumps(dict(base="winc-day",colors=dict(card="#fdf6e3",frame="#eee8d5",popup="#fdf6e3",text="#586e75",textMuted="#657b83",accent="#268bd2"))),encoding="utf8")
    cfg=data/"config.json"
    family="Segoe UI" if os.name=="nt" else "DejaVu Sans"
    def config(size,theme="light"):
        cfg.write_text(json.dumps(dict(theme=theme,lightTheme="contradictory",darkTheme="winc-night",ui=dict(font=family,size=size,fontWeight=400),syntheticPrivateMarker="not transmitted")),encoding="utf8")
    config(13) # contradictory palette and UI size
    source=data/"drawing.drawio"
    original=b'<mxGraphModel page="0" grid="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="a" parent="1" vertex="1" value="Synthetic artwork" style="html=0;fillColor=#dae8fc;strokeColor=#6c8ebf;fontColor=#17395c;"><mxGeometry x="100" y="100" width="160" height="90" as="geometry"/></mxCell></root><unknownExtension value="keep"/></mxGraphModel>'
    source.write_bytes(original);frame=data/"frame";frame.touch();stage=data/"stage";stage.touch()
    p=subprocess.Popen([str(binary)],cwd=plug,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    serial=100
    def send(m):
        b=json.dumps(dict(jsonrpc="2.0",**m)).encode();p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode()+b);p.stdin.flush()
    def recv():
        n=None
        while True:
            line=p.stdout.readline()
            if not line:raise AssertionError(p.stderr.read().decode(errors="replace"))
            if line.lower().startswith(b"content-length:"):n=int(line.split(b":")[1])
            if line==b"\r\n":break
        m=json.loads(p.stdout.read(n))
        if m.get("method")=="winc/setDirty":assert not m["params"]["dirty"] and m["params"]["version"]==0,m
        assert "not transmitted" not in str(m)
        return m
    def req(method,params,error=False):
        global serial
        serial+=1;send(dict(id=serial,method=method,params=params));prior=[]
        while True:
            m=recv()
            if m.get("id")==serial:
                assert ("error" in m)==error,m
                return m,prior
            assert "error" not in m,m
            prior.append(m)
    def barrier():return req("harness/barrier",{},error=True)[1]
    def note(method,params):send(dict(method=method,params=params))
    def notify_appearance(appearance,redraw=True):
        # Notice payload itself is appearance, not {appearance: ...}.
        note("winc/appearanceChanged",appearance);messages=barrier()
        seen={m["params"].get("tab") for m in messages if m.get("method")=="winc/redrawCanvas"}
        if redraw:assert seen=={41,42},seen
        return messages
    def settings(**kwargs):
        note("winc/settingsChanged",dict(settings=kwargs));barrier()
    def render(tab=41,events=None,scale=1):
        wp,hp=round(W*scale),round(H*scale)
        r,_=req("winc/canvasFrame",dict(page="diagram",tab=tab,id="canvas",width=wp,height=hp,scale=scale,format="rgbaFile",target=dict(path=str(frame),token=serial+1),events=events or []));barrier()
        raw=frame.read_bytes();assert r["result"]["width"]==wp and r["result"]["height"]==hp and len(raw)==wp*hp*4
        assert raw[3::4]==b"\xff"*(wp*hp),"appearance alpha leaked into native frame"
        def at(x,y):i=(round(y*scale)*wp+round(x*scale))*4;return tuple(raw[i:i+4])
        return raw,at
    def click(x,y):return [dict(type="down",button="left",clicks=1,x=x,y=y,buttons=["left"],modifiers=[]),dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]
    def esc():return [dict(type="key",key="Escape",x=100,y=100,modifiers=[])]
    def center(raw):return b"".join(raw[(y*W+230)*4:(y*W+1440)*4] for y in range(70,1000))
    def save(tab,suffix):
        token=serial+1;r,_=req("winc/save",dict(page="diagram",tab=tab,path=str(base/("out"+suffix)),version=0,output=dict(path=str(stage),token=token,maxBytes=16777216)))
        blob=stage.read_bytes();assert r["result"]["version"]==0 and r["result"]["bytes"]==len(blob)
        assert source.read_bytes()==original
        return blob
    def colors(tab,palette,scale=1,check_glyphs=True):
        raw,at=render(tab,scale=scale)
        bg=rgba(palette["background"]);surface=opaque(palette["popup"],palette["background"]);line=opaque(palette["border"],palette["background"]);active=opaque(palette["selection"],palette["background"])
        assert at(2,100)==bg and at(W-3,100)==bg,(at(2,100),bg,tab)
        assert at(1,1)==surface,(at(1,1),surface)
        assert at(220,300)==line,(at(220,300),line)
        assert at(9,38)==active,(at(9,38),active)
        assert at(500,200)==(255,255,255,255),"drawing paper picked up UI theme"
        # Real glyph raster includes exact opaque text colors at full coverage.
        if check_glyphs:
            for k in ("text","textMuted"):
                c=bytes(opaque(palette[k],palette["background"]));assert raw.count(c)>4,(k,c)
        return raw
    def menu_height(tab,palette,size):
        # Actual File menu has six rows; its geometry uses the UI font size.
        # The far-right interior x=267 has no text or active selection, so the
        # final popup-color row measures exact realized popup height.
        raw,at=render(tab,click(15,15));surface=opaque(palette["popup"],palette["background"])
        ys=[y for y in range(32,400) if at(267,y)==surface];assert ys
        row=max(26,math.ceil(size*1.35+6)) if size is not None else 26
        expect=28+4+6*row-1
        assert abs(max(ys)-expect)<=2,(size,max(ys),expect)
        render(tab,esc())
    try:
        a=host_appearance(PALETTE_A,17)
        note("winc/initialize",dict(protocol=1,version="0.4.408",locale="en-US",settings=dict(interfaceLayout="classic",workspaceTheme="follow",followWincFont=True,canvasViewScale="100"),appearance=a));barrier()
        for tab in (41,42):
            note("winc/pageOpened",dict(page="diagram",tab=tab,path=str(source),width=W,height=H));r=recv();assert r.get("method")=="winc/readFile",r
            send(dict(id=r["id"],result=dict(content=dict(path=str(source),bytes=len(original),token=tab))));messages=barrier();assert any(m.get("method")=="winc/render" for m in messages)
        first=colors(41,PALETTE_A);assert colors(42,PALETTE_A)==first
        colors(41,PALETTE_A,1.25)
        menu_height(41,PALETTE_A,17) # not config 13 or editor 23
        # Active splitter is painted the exact host accent (contradictory
        # config accent never appears). Restore hover before further frames.
        _,at=render(41,[dict(type="move",x=220,y=300,buttons=[],modifiers=[])]);assert at(220,300)==rgba(PALETTE_A["accent"])
        render(41,[dict(type="move",x=500,y=200,buttons=[],modifiers=[])])
        first=colors(41,PALETTE_A);first2=colors(42,PALETTE_A)
        exports={suffix:save(41,suffix) for suffix in (".drawio",".drawio.svg",".drawio.png")}
        # Only editor font attributes change; chrome and document must be
        # byte-identical, including actual font glyphs, not merely same colors.
        notify_appearance(host_appearance(PALETTE_A,17,"Completely different editor-only family",8),redraw=False)
        assert render(41)[0]==first and render(42)[0]==first2
        # Both already-open tabs adopt the live colors and UI size immediately.
        notify_appearance(host_appearance(PALETTE_B,21,"Editor only C",12))
        new=colors(41,PALETTE_B);new2=colors(42,PALETTE_B)
        assert new!=first and center(new)==center(first) and center(new2)==center(first2)
        menu_height(42,PALETTE_B,21)
        # Contradictory old config updates cannot replace live palette/UI size.
        config(24,"dark");settings(workspaceTheme="follow",followWincFont=True)
        colors(41,PALETTE_B);menu_height(41,PALETTE_B,21)
        old=render(41)[0];old2=render(42)[0]
        # A malformed/partial color set plus invalid size is a no-op.
        notify_appearance(dict(colors=dict(background="#ff000080",popup="bad"),uiFont=dict(size=10000),font=dict(family="Editor only invalid",size=5)),redraw=False)
        assert render(41)[0]==old and render(42)[0]==old2
        # Validate palette and size independently. A complete palette with
        # invalid size preserves 21; partial palette + valid size changes size.
        partial=host_appearance(PALETTE_C,99);notify_appearance(partial);colors(41,PALETTE_C);menu_height(41,PALETTE_C,21)
        notify_appearance(dict(colors=dict(background="#ffffff00"),uiFont=dict(size=14)));colors(42,PALETTE_C);menu_height(42,PALETTE_C,14)
        # Explicit manual theme and manual font each take precedence; the
        # latest host state remains available when following is turned on.
        settings(workspaceTheme="winc-paper",followWincFont=True)
        _,at=render(41);assert at(2,100)==MANUAL
        settings(workspaceTheme="follow",followWincFont=False)
        colors(41,PALETTE_C,check_glyphs=False);menu_height(41,PALETTE_C,None)
        settings(workspaceTheme="winc-paper",followWincFont=False);manual=render(41)[0];manual2=render(42)[0]
        notify_appearance(host_appearance(PALETTE_A,19,"Editor only D",24))
        assert render(41)[0]==manual and render(42)[0]==manual2
        settings(workspaceTheme="follow",followWincFont=True);colors(41,PALETTE_A);menu_height(41,PALETTE_A,19)
        for tab in (41,42):
            for suffix,baseline in exports.items():assert save(tab,suffix)==baseline,(tab,suffix,"appearance changed export/model")
            note("winc/pageClosed",dict(page="diagram",tab=tab));barrier()
        assert source.read_bytes()==original
        note("winc/exit",{});p.wait(timeout=10);assert p.returncode==0
    finally:
        if p.poll() is None:p.kill();p.wait(timeout=10)
print("PASS: actual Winc 0.4.408 live appearance, RGBA-over-opaque chrome, UI≠editor/config font, two tabs, partial/malformed/manual precedence, unchanged document/SVG/PNG")

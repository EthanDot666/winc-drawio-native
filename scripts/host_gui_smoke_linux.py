#!/usr/bin/env python3
"""Actual Winc 0.4.0 GUI, isolated synthetic X11 desktop (Linux CI).
Screenshots are public synthetic fixtures only. Failure is not substituted
with simulated UI; host renderer and actual Open With menu must be observed."""
import hashlib, json, os, pathlib, subprocess, sys, tempfile, time, urllib.request, zipfile, shutil, xml.sax.saxutils
from PIL import Image
ROOT=pathlib.Path(__file__).resolve().parents[1]
archives=pathlib.Path(sys.argv[1]).resolve()
art=pathlib.Path(sys.argv[2]).resolve();art.mkdir(parents=True,exist_ok=True)
m=json.loads((ROOT/"plugin.json").read_text())
def call(*args):return subprocess.check_output(args,text=True,stderr=subprocess.STDOUT).strip()
def screenshot(name):
    f=art/(name+".png");subprocess.run(["import","-window","root",str(f)],check=True,timeout=15);return f
def ocr(name):
    f=screenshot(name);rows=call("tesseract",str(f),"stdout","--psm","11","tsv").splitlines()
    groups={}
    for row in rows[1:]:
        a=row.split("\t")
        if len(a)!=12 or not a[11].strip():continue
        groups.setdefault(tuple(a[1:5]),[]).append((a[11],*(int(v) for v in a[6:10])))
    lines=[]
    for words in groups.values():
        text=" ".join(w[0] for w in words);x=min(w[1] for w in words);y=min(w[2] for w in words)
        X=max(w[1]+w[3] for w in words);Y=max(w[2]+w[4] for w in words)
        lines.append((text,x,y,X,Y))
    (art/(name+".txt")).write_text("\n".join(str(x) for x in lines),encoding="utf8")
    return lines
def find(lines,match):
    return next((l for l in lines if match(l[0].lower(),l)),None)
def move(l,click=None):
    x=(l[1]+l[3])//2;y=(l[2]+l[4])//2
    subprocess.run(["xdotool","mousemove",str(x),str(y)],check=True)
    if click:subprocess.run(["xdotool","click",str(click)],check=True)
def wait_ocr(name,match,tries=10):
    for i in range(tries):
        lines=ocr(name)
        l=find(lines,match)
        if l:return lines,l
        time.sleep(1)
    raise AssertionError(f"Real Winc screen missing expected control {name}: {lines}")
def longest_color_span(im,color):
    rgb=im.convert("RGB");best=0
    for y in range(140,rgb.height-70,8):
        run=0
        for x in range(rgb.width):
            run=run+1 if rgb.getpixel((x,y))==color else 0
            best=max(run,best)
    return best
with tempfile.TemporaryDirectory(prefix="winc-gui-synthetic-") as tmp:
    d=pathlib.Path(tmp)
    deb=d/"winc.deb"
    url="https://github.com/DEEIX-AI/Winc/releases/download/v0.4.0/Winc-0.4.0-linux-x64.deb"
    with urllib.request.urlopen(url,timeout=90) as r,deb.open("wb") as f:shutil.copyfileobj(r,f)
    assert deb.stat().st_size==11899014 and hashlib.sha256(deb.read_bytes()).hexdigest()=="b41f2f9d15b7cf090285f8a7755f0ee30917716e0a0eb7cd38a6a937068a4834"
    install=d/"winc";subprocess.run(["dpkg-deb","-x",str(deb),str(install)],check=True)
    exe=install/"usr/bin/winc"
    config=d/"config"/"winc";state=d/"state"/"winc";home=d/"home";runtime=d/"runtime";work=d/"workspace"
    for x in (config,state,home,runtime,work):x.mkdir(parents=True,exist_ok=True)
    runtime.chmod(0o700)
    # This is an isolated test profile, not the user's config.
    plug=config/"plugins"/m["id"];plug.mkdir(parents=True)
    with zipfile.ZipFile(archives/f"winc-native-diagrams-{m['version']}.zip") as z:
        z.extractall(plug)
    (plug/"bin/drawio-native").chmod(0o755)
    (config/"config.json").write_text(json.dumps({"plugins":{"enabled":True,"active":{m["id"]:True}}}))
    # Winc 0.4.0 plugin parser adds an implicit CodeActivation grant
    # (commands, document triggers and sorted file-page opens) to declared
    # permissions. Match its exact signature in this test-only profile.
    activation={"commands":m["main"]["command"],"documents":[], "pages":{p["id"]:{"opens":sorted(set(p["opens"]))} for p in m["contributes"]["pages"] if p.get("opens")}}
    signature=json.dumps(activation,sort_keys=True,separators=(",",":"),ensure_ascii=False)
    permissions=m["permissions"]+[{"kind":"codeActivation","signature":signature}]
    (state/"state.json").write_text(json.dumps({"approvedPlugins":{m["id"]:{"version":m["version"],"permissions":permissions}}}))
    # Distinct solid color marks actual Go canvas pixels in X11 screenshot.
    model='<mxGraphModel page="0" grid="0" background="#FAC123"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="v" vertex="1" parent="1" value="Synthetic"><mxGeometry x="40" y="40" width="100" height="55" as="geometry"/></mxCell></root></mxGraphModel>'
    source=work/"diagram.drawio.svg"
    source.write_text('<svg xmlns="http://www.w3.org/2000/svg" width="200" height="120" content="'+xml.sax.saxutils.escape(model,{'"':'&quot;'})+'"><rect width="200" height="120" fill="#FAC123"/></svg>')
    plain=work/"preview.drawio.svg";plain.write_text('<svg xmlns="http://www.w3.org/2000/svg" width="180" height="100"><rect width="180" height="100" fill="#FAC123"/></svg>')
    env=dict(os.environ,HOME=str(home),XDG_CONFIG_HOME=str(d/"config"),XDG_STATE_HOME=str(d/"state"),XDG_CACHE_HOME=str(d/"cache"),XDG_RUNTIME_DIR=str(runtime),LANG="C.UTF-8",LC_ALL="C.UTF-8",WINIT_UNIX_BACKEND="x11")
    def launch(path):
        log=(art/(path.name+".log")).open("wb")
        p=subprocess.Popen([str(exe),"-n",str(work),str(path)],env=env,stdout=log,stderr=log)
        for _ in range(30):
            if p.poll() is not None:raise AssertionError(f"Winc exited: {p.returncode}")
            try:
                ids=call("xdotool","search","--onlyvisible","--pid",str(p.pid)).splitlines()
                if ids:
                    w=ids[-1];subprocess.run(["xdotool","windowmove",w,"0","0","windowsize",w,"2048","1152"],check=True);time.sleep(2)
                    return p,w
            except subprocess.CalledProcessError:pass
            time.sleep(.5)
        raise AssertionError("Actual Winc window could not be located")
    def activate_plugin(w):
        subprocess.run(["xdotool","windowfocus","--sync",w],check=True)
        # Actual previous isolated screenshot has the Settings gear in
        # bottom-right status bar. Use its GUI click rather than assumed keys.
        subprocess.run(["xdotool","mousemove","2021","1138","click","1"],check=True)
        time.sleep(1)
        lines=ocr("settings-initial")
        settings=find(lines,lambda t,l:t.strip()=="settings")
        if settings:move(settings,1);time.sleep(1);lines=ocr("settings-open")
        item=find(lines,lambda t,l:t.strip()=="plugins" and l[1]<500)
        if not item:
            _,item=wait_ocr("settings-plugins",lambda t,l:t.strip()=="plugins")
        move(item,1);time.sleep(1)
        lines=ocr("plugins-initial")
        tab=find(lines,lambda t,l:"installed" in t and "(" in t)
        if tab:move(tab,1);time.sleep(1)
        lines,plugin=wait_ocr("plugins-installed",lambda t,l:"native diagrams" in t)
        move(plugin,1);time.sleep(.7)
        lines=ocr("plugin-detail")
        # In this isolated synthetic profile the user has authorized the
        # plugin. Approve only the actual Native Diagrams permission prompt.
        off=find(lines,lambda t,l:t.strip()=="off")
        if off:move(off,1);time.sleep(.6)
        lines=ocr("plugin-approval")
        turn=find(lines,lambda t,l:t.strip()=="turn on")
        if turn and any("native diagrams" in x[0].lower() for x in lines):
            move(turn,1);time.sleep(1);ocr("plugin-approved")
        subprocess.run(["xdotool","key","--clearmodifiers","Escape","Escape"],check=True)
        time.sleep(.6)
    def menu(path,expect_drawio):
        p,w=launch(path)
        try:
            # A CLI startup file can be restored in the text editor before
            # asynchronous plugin catalogue loading. Verify the actual menu,
            # then explicitly select the provider as the user would.
            time.sleep(3)
            if expect_drawio:activate_plugin(w)
            _,tab=wait_ocr(path.stem+"-tab",lambda t,l:path.name.lower() in t.replace(" ","") and 75<l[2]<180 and l[1]<300)
            move(tab,3);time.sleep(.6)
            _,entry=wait_ocr(path.stem+"-menu",lambda t,l:"open with" in t and "default" not in t)
            move(entry);time.sleep(.7)
            lines=ocr(path.stem+"-open-with")
            words=" ".join(x[0].lower() for x in lines)
            print("Actual Open With OCR:",words)
            assert "open svg" in words and "text editor" in words,words
            if expect_drawio:
                assert "open draw" in words,words
                choose=find(lines,lambda t,l:"open draw" in t)
            else:
                assert "open draw" in words,words
                choose=find(lines,lambda t,l:"open svg" in t and "preview" in t)
            assert choose
            move(choose,1)
            time.sleep(1)
            if expect_drawio:
                wait_ocr("diagram-initial",lambda t,l:"native diagrams" in t or "paper size" in t)
                f=screenshot("diagram-wide");span=longest_color_span(Image.open(f),(250,193,35))
                print("Actual Winc canvas color span at 2048x1152:",span)
                assert span>=1050,(span,"center drawing should fill editor width minus two sidebars")
                subprocess.run(["xdotool","windowsize",w,"1280","800"],check=True);time.sleep(2)
                f=screenshot("diagram-narrow");span2=longest_color_span(Image.open(f),(250,193,35));print("Actual Winc canvas span at 1280x800:",span2)
                assert span2>=400,(span2,"narrow center drawing unexpectedly cramped")
            else:
                wait_ocr("plain-preview",lambda t,l:"read-only preview" in t or "refresh" in t)
        finally:
            p.terminate()
            try:p.wait(timeout=7)
            except subprocess.TimeoutExpired:p.kill();p.wait()
            # The test profile contains only generated fixtures and public
            # plugin permissions; preserve diagnostics for actual install.
            for src in (config/"config.json",state/"state.json"):
                if src.exists():shutil.copyfile(src,art/(path.name+"-"+src.name))
    menu(source,True);menu(plain,False)
print("PASS: actual isolated Winc 0.4.0 installed plugin GUI, workspace geometry and both real provider menus")

#!/usr/bin/env python3
"""Compile the exact v0.4.0 host geometry, filename and page-state functions.
This is source-level regression, distinct from the actual GUI smoke."""
import hashlib,json,pathlib,re,subprocess,sys,tempfile,urllib.request
ROOT=pathlib.Path(__file__).resolve().parents[1]
pin="4b1a55ec1aafa154ffecc3122385d368af5623c8"
files={
"crates/winc-app/src/plugin_page.rs":"01e5d296a627338cc9ebcf18b355aae58594b4cc97788a78569f26c2409fb3c7",
"crates/winc-config/src/plugin/discover.rs":"eb9b75ae90dcee7699c868517eb0155104d0245de011ba658b17023cfbaf6372",
"crates/winc-config/src/state/file_pages.rs":"dd6095e73ed5f15a374a9489cd079871ffd1c7f5f7fcf705af39df722c9f5049",
"crates/winc-app/src/app/plugins/file_pages/menu.rs":"b21df370e8592700619053d452067db0890836f79669dac78539a3e9118fec4e",
"crates/winc-app/src/app/plugins/contributions.rs":"a74e536d03fa994495d7709c4fc94d4ec5a5329c763dd2b3f9a469054ae534a9",
"crates/winc-app/src/view/plugin_page.rs":"4c6a0296635d00f6bba0890f78685691c43b946d1179d5bb7c1e7f4b79325c5d",
"crates/winc-app/src/view/plugin_page/canvas.rs":"b2fc35d2eaf5a4fb65a53daee2a2fe81e6d19c96c2e0c8f7761527fa04eadec5",
"crates/winc-app/src/app/plugins/code/process.rs":"d111049e45e370661610604b98acbe4d37f8f2b695c87b51a6a2e7bc9c21f6c7",
"crates/winc-app/src/app/plugins/code/lifetime.rs":"3bfac7a76131a72acbcdf5384fc5630747d4e29a3aac3f09f831058a20bf93ef",
"crates/winc-app/src/app/plugins/code/views/canvas.rs":"1f7f70b806cfe19d6d944be3fabc4344ed162b35a65980564217bd7dbc0abb8f",
"crates/winc-app/src/app/plugins/code/views/canvas/input.rs":"3a00e214bd1623d780281934ff72f616da9ca9ba50bc0395dc7c97c32d54bc2c",
"crates/winc-app/src/app/input/mouse/canvas.rs":"73d52d17dffe0204c6edd8a6bc1296d3db02489c57413988f2f8c08a00e35617",
"crates/winc-app/src/app/plugins/code/messages.rs":"cb98a90661fecd972cf96c56b0ba0f530f56be9fcddfbf8c30d758fde876787e",
"crates/winc-app/src/app/plugins/code/asks.rs":"5f10fb234a7b1d23e9e55e2df35b7d5fa3dc769a9856748da853e8b511d57f38",
"crates/winc-app/src/app/plugins/pages.rs":"6bb3b1e2de2d46d5fa60bc9a5b212791737b097fb41c325f6a28811c565537aa",
"crates/winc-app/src/app/plugins/code/editor_keys.rs":"ea43449394c29d7203c279d566882f3f41ec5acc887064b37892cda4d7790f5a",
"crates/winc-config/src/files.rs":"3b05108e73a463b97b91c574024c600e10bc7c73b7b0283c4598642a005d4bf0",
"crates/winc-config/src/config/fields.rs":"49c4d8f77bb4cb638f07f258379d9be24565bcb50863c605b0c95cb46ee4256b",
"crates/winc-app/src/app/plugins/code/spec.rs":"dfe7079eb4384866a17f80bf66bfba2013133ca999dae01d6bbd7bc04e3757b6",
"crates/winc-theme/src/custom.rs":"fdad27e32ab7d8845a377aadde657fb31638dfa17c94f3622b83c98848d6857b",
"crates/winc-syntax/src/lang/generated/part4.rs":"aeb3f5ef5ee903ca4f070ffa93431ad584896774e87e5cbc18aed06f5f3e31df"}
def read(name):
    if len(sys.argv)>1:b=(pathlib.Path(sys.argv[1])/name).read_bytes()
    else:
        with urllib.request.urlopen(f"https://raw.githubusercontent.com/DEEIX-AI/Winc/{pin}/{name}",timeout=60) as r:b=r.read()
    assert hashlib.sha256(b).hexdigest()==files[name],name
    return b.decode()
def extract(text,marker):
    a=text.index(marker);i=text.index("{",a);depth=1;j=i+1
    while depth:
        depth+= (text[j]=="{")-(text[j]=="}");j+=1
    return text[a:j]
layout,glob,states,menu,contrib,view,canvas,process,lifetime,wire,canvasinput,mousecanvas,messages,asks,pages,editorkeys,filespec,fieldspec,launchspec,customtheme,lang=[read(f) for f in files]
assert "state.file_page_on(&plugin.id, &page.id)" in contrib and "code::resolve" in contrib
assert 'MenuTarget::Tree' in menu and 'MenuTarget::Tab' in menu and 'workspace.multi_selected()' in menu and 'shown != Shown::Text' in menu
assert 'extensions: &["svg"]' in lang and 'id: "svg"' in lang and 'id: "xml"' in lang
hello=process[process.index('let hello = Json::object(['):process.index('let hello = messages::notification')]
fields=wire[wire.index('let mut fields = vec!['):wire.index('let message = job.message("winc/canvasFrame"')]
assert all(k not in hello and k not in fields for k in ['"theme"','"palette"','"appearance"'])
assert 'Json::object([("settings", new.settings.clone())])' in lifetime
print("Pinned stable initialize/settingsChanged/canvasFrame do not expose host theme colors.")
assert '.current_dir(&launch.folder)' in process and 'folder: installed.folder.clone()' in launchspec
assert 'const PORTABLE_DIR: &str = "data"' in filespec and 'portable_dir().or_else(user_config_dir)' in filespec
assert 'string_field!("lightTheme", light_theme)' in fieldspec and 'string_field!("darkTheme", dark_theme)' in fieldspec
assert 'string_field!("font", ui_font)' in fieldspec and 'key: "size"' in fieldspec and 'weight_field!(ui_font_weight)' in fieldspec
assert 'Json::parse_jsonc(text)' in customtheme and all('"'+v+'"' in customtheme for v in ['frame','card','popup','text','textMuted','accent','accentFill','error'])
print("Pinned stable Winc installed plugin cwd and appearance config structure verified.")
assert '("modifiers", modifier_names(self.modifiers))' in canvasinput and 'Event::Wheel(dx, dy)' in canvasinput and 'c.input.push(event, at, modifiers)' in canvasinput
assert '(m.control_key(), "ctrl")' in editorkeys and '(m.shift_key(), "shift")' in editorkeys
assert 'let zoom = keys.control_key() || keys.super_key();' in mousecanvas and 'self.canvas_scroll(view, (-dx, -dy))' in mousecanvas
print("Pinned stable canvas pointer and wheel event modifier names verified; Ctrl wheel is host pinch, Shift wheel remains logical scroll.")

manifest=json.loads((ROOT/"plugin.json").read_text())
assert 'let area = app.layout.editor;' in view and 'draw_ready(app, frame, doc, area)' in view
assert re.search(r'let mut paint = RowPaint \{[^}]*\barea,',view,re.S)
assert 'let full = spec.height.is_none();' in canvas and 'let area = if full { paint.area } else { row };' in canvas
assert 'app.paint_canvas(paint.doc, id, spec, (area, clip, scale)' in canvas
assert not any(m.get("command","").endswith(".open-svg-text") for m in manifest["contributes"].get("menus",[]))
print("Pinned stable host: unbounded root canvas uses editor area rather than centered page_column; embedded canvas uses row.")
patterns=[p["opens"] for p in manifest["contributes"]["pages"]]
assert len(patterns)==2
assert 'MAX_FIELD_TEXT: usize = 10_000' in pages
assert 'editable_line(text, MAX_FIELD_TEXT)' in asks
assert 'clean_text(text, max, false, false, false)' in messages
assert "c if c.is_control() => kept.push(' ')" in messages
print("Pinned Winc showInput 10000 Unicode scalar and control replacement contract verified.")
with tempfile.TemporaryDirectory() as tmp:
    d=pathlib.Path(tmp)
    consts="\n".join(re.search(r"const "+c+r": f32 = [^;]+;",layout).group() for c in ["MAX_WIDTH","SIDE_PAD","SIDE_PAD_NARROW"])
    code='struct Rect {w:f32}\n'+consts+"\n"+extract(layout,"pub(crate) fn page_column").replace("area.x + ","")+"\n"
    code+=extract(glob,"pub fn glob_matches")+"\n"+extract(states,"fn key(plugin:")+"\n"
    code+="struct State {file_pages_off:std::collections::BTreeSet<String>}\nimpl State {"+extract(states,"pub fn file_page_on") +"}\n"
    code+=f'''fn main(){{
      for (pane, expected) in [(1698.,1200.),(1200.,1136.),(430.,406.)]{{
        let (_,width)=page_column(Rect{{w:pane}},true,false);
        assert_eq!(width,expected);
        println!("Actual Winc page_column: pane {{pane}} -> {{width}}; default sole embedded child width {{width}}");
        for dpi in [1.,1.25,2.]{{println!("DPR {{dpi}} => {{}} physical pixels",width*dpi);}}
      }}
      let a={json.dumps(patterns[0])}; let b={json.dumps(patterns[1])};
      for (name,edit,preview) in [("test.drawio.svg",true,true),("TEST.DRAWIO.SVG",true,true),("plain.svg",false,false),("test.drawio",true,false),("plain.txt",false,false)]{{
        assert_eq!(a.iter().any(|p|glob_matches(p,name,true)), edit); assert_eq!(b.iter().any(|p|glob_matches(p,name,true)),preview);
      }}
      let mut s=State{{file_pages_off:Default::default()}};
      assert!(s.file_page_on("dot.drawio-native","diagram"));
      assert!(s.file_page_on("dot.drawio-native","svg-preview"));
      s.file_pages_off.insert("dot.drawio-native.diagram".into());
      assert!(!s.file_page_on("dot.drawio-native","diagram"));
      assert!(s.file_page_on("dot.drawio-native","svg-preview"));
      println!("Exact stable glob matching and legacy page-off migration passed.");
    }}'''
    # The original host uses area.x; supply its original field instead of modifying behavior.
    code=code.replace("struct Rect {w:f32}","struct Rect {x:f32,w:f32}").replace("((area.w - width)","((area.w - width)").replace("let left = ((area.w", "let left = (area.x + (area.w").replace("Rect{w:pane}","Rect{x:0.,w:pane}")
    # Preserve exact source function verbatim.
    a=code.index("pub(crate) fn page_column");b=code.index("pub fn glob_matches")
    code=code[:a]+extract(layout,"pub(crate) fn page_column")+"\n"+code[b:]
    (d/"check.rs").write_text(code)
    subprocess.run(["rustc","--edition=2021",str(d/"check.rs"),"-o",str(d/"check")],check=True)
    subprocess.run([str(d/"check")],check=True)

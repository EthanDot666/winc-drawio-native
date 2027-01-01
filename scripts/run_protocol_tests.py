#!/usr/bin/env python3
"""Execute the exact archived native runtime on the requested host."""
import json, os, pathlib, subprocess, sys, tempfile, zipfile
ROOT=pathlib.Path(__file__).resolve().parents[1]
m=json.loads((ROOT/"plugins/native-diagrams/plugin.json").read_text())
out=pathlib.Path(sys.argv[1]);target=sys.argv[2]
system,machine=target.split("-")
host=subprocess.check_output(["go","env","GOHOSTOS","GOHOSTARCH"],cwd=ROOT/"src",text=True).split()
assert host==[system,{"x64":"amd64","arm64":"arm64"}[machine]],(host,target)
path=out/f"winc-native-diagrams-{m['version']}-{target}.zip"
name="drawio-native"+(".exe" if system=="windows" else "")
tests=["protocol.py","official_roundtrip.py","layers_protocol.py","connectors_protocol.py","shapes_protocol.py","arrange_protocol.py","transform_protocol.py","text_protocol.py","style_protocol.py","page_protocol.py","page_management_protocol.py","general_seven_protocol.py","shape_handles_protocol.py","logic_arrows_protocol.py","containers_protocol.py","list_edit_protocol.py","fold_protocol.py","image_export_protocol.py","styled_export_protocol.py","export_options_protocol.py","editing_loop_protocol.py","source_text_protocol.py","export_scope_protocol.py","acceptance_fix_protocol.py","native_ui_protocol.py","compact_layout_protocol.py","workspace_layout_protocol.py","workspace_theme_protocol.py","classic_ui_protocol.py","follow_appearance_protocol.py","library_panel_protocol.py","export_inspector_protocol.py","stage3_tools_protocol.py","feedback_0301_protocol.py","feedback_0302_protocol.py","feedback_0303_protocol.py","input_safety_protocol.py","edge_label_geometry_protocol.py","host_appearance_protocol.py"]
with tempfile.TemporaryDirectory(prefix="native diagram tests ") as d:
    p=pathlib.Path(d)/name
    with zipfile.ZipFile(path) as z: p.write_bytes(z.read(name))
    p.chmod(0o755)
    env=dict(os.environ,NATIVE_DIAGRAMS_EXE=str(p),PYTHONUTF8="1")
    for test in tests:
        print("RUN",target,test,flush=True)
        subprocess.run([sys.executable,"-X","utf8",str(ROOT/"tests"/test)],cwd=ROOT,env=env,check=True,timeout=120)
print("Passed",len(tests),"actual native stdio tests on",target)

#!/usr/bin/env python3
"""Actual packed canvas protocol: deduplicated types and safe composite templates."""
import json
import os
import pathlib
import queue
import subprocess
import tempfile
import threading
import xml.etree.ElementTree as ET

from native_common import Image, native_path

ROOT = pathlib.Path(__file__).resolve().parents[1]
W, H, SCALE = 1698, 1050, 1.25


def signature(n):
    """Compare XML structure and attribute values independent of indentation."""
    return (n.tag, dict(n.attrib), (n.text or "").strip(), tuple(signature(k) for k in n))


def cells(tree, page=0):
    return {c.get("id"): c for c in tree.findall("diagram")[page].iter("mxCell")}


def click(x, y):
    return [dict(type="down", button="left", x=x, y=y, clicks=1, buttons=["left"]),
            dict(type="up", button="left", x=x, y=y, buttons=[])]


def key(k):
    return [dict(type="key", key=k, modifiers=["ctrl"])]


with tempfile.TemporaryDirectory() as tmp:
    d = pathlib.Path(tmp)
    source = d / "shape-type-reuse.drawio"
    source.write_bytes((ROOT / "tests/qualification/shape-type-reuse.drawio.xml").read_bytes())
    original = source.read_bytes()
    frame, stage = d / "frame", d / "stage"
    frame.touch()
    stage.touch()
    p = subprocess.Popen([native_path(ROOT)], stdin=subprocess.PIPE,
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    received = queue.Queue()

    def read_messages():
        try:
            while True:
                size = None
                while True:
                    line = p.stdout.readline()
                    if not line:
                        received.put(None)
                        return
                    if line.lower().startswith(b"content-length:"):
                        size = int(line.split(b":", 1)[1])
                    if line in (b"\r\n", b"\n"):
                        break
                if size is None:
                    raise AssertionError("missing JSON-RPC content length")
                received.put(json.loads(p.stdout.read(size)))
        except Exception as exc:
            received.put(exc)

    threading.Thread(target=read_messages, daemon=True).start()

    def send(m):
        b = json.dumps(dict(jsonrpc="2.0", **m)).encode()
        p.stdin.write(f"Content-Length: {len(b)}\r\n\r\n".encode() + b)
        p.stdin.flush()

    def get(method=None, id=None):
        while True:
            try:
                m = received.get(timeout=15)
            except queue.Empty as exc:
                raise AssertionError(f"missing response {method or id}") from exc
            if m is None:
                raise AssertionError("helper exited: " + p.stderr.read().decode(errors="replace"))
            if isinstance(m, Exception):
                raise m
            if (method and m.get("method") == method) or (id is not None and m.get("id") == id):
                return m
            assert "error" not in m, m

    def note(method, params):
        send(dict(method=method, params=params))

    def render(events=None):
        pw, ph = round(W * SCALE), round(H * SCALE)
        send(dict(id=99, method="winc/canvasFrame",
                  params=dict(page="diagram", tab=41, id="canvas", width=pw, height=ph,
                              scale=SCALE, format="rgbaFile", target=dict(path=str(frame), token=99),
                              events=events or [])))
        r = get(id=99)
        assert r.get("result", {}).get("bytes") == pw * ph * 4, r
        return Image.frombytes("RGBA", (pw, ph), frame.read_bytes())

    def version():
        return get("winc/setDirty")["params"]["version"]

    def save(v):
        send(dict(id=100, method="winc/save",
                  params=dict(page="diagram", tab=41, path=str(source), version=v,
                              output=dict(path=str(stage), token=100, maxBytes=16777216))))
        r = get(id=100)
        assert "result" in r, r
        assert source.read_bytes() == original, "local staged save touched original"
        return ET.fromstring(stage.read_bytes())

    try:
        note("winc/initialize", dict(protocol=1, version="0.4.0", locale="en-US",
                                     settings=dict(interfaceLayout="classic", workspaceTheme="light",
                                                   followWincFont=False)))
        note("winc/pageOpened", dict(page="diagram", tab=41, path=str(source), width=W, height=H))
        r = get("winc/readFile")
        send(dict(id=r["id"], result=dict(content=dict(path=str(source), bytes=len(original), token=41))))
        ver = version()
        get("winc/render")
        baseline = save(ver)
        source_a, source_b = cells(baseline), cells(baseline, 1)

        def assert_originals(t):
            for page, base in enumerate((source_a, source_b)):
                current = cells(t, page)
                assert all(k in current and signature(current[k]) == signature(c) for k, c in base.items()), (
                    "original model changed", page)

        def assert_restored(t):
            assert_originals(t)
            assert len(cells(t)) == len(source_a) and len(cells(t, 1)) == len(source_b)

        def check_insert(t, first_id, children=(), page=0):
            assert_originals(t)
            base = (source_a, source_b)[page]
            active = cells(t, page)
            assert len(cells(t, 1-page)) == len((source_a, source_b)[1-page]), "other page changed"
            new = {k: c for k, c in active.items() if k not in base}
            assert len(new) == 1 + len(children), (first_id, "incorrect clone count", list(new))
            roots = [c for c in new.values() if c.get("parent") == "1"]
            assert len(roots) == 1 and roots[0].get("vertex") == "1", (first_id, "invalid clone root")
            root = roots[0]
            representative = base[first_id]
            assert root.get("id") != first_id
            assert root.get("style") == representative.get("style"), (first_id, "representative style changed", root.get("style"))
            for attr in ("width", "height"):
                assert root.find("mxGeometry").get(attr) == representative.find("mxGeometry").get(attr), (first_id, attr)
            assert all(c.get("value", "") == "" and not c.get("source") and not c.get("target") for c in new.values()), (
                first_id, "label or external endpoint copied")
            # Insertion creates fresh child identities, remaps their parent to
            # the new body, and retains exact relative/local geometry+styles.
            rest = [c for c in new.values() if c is not root]
            for original_id, child in zip(children, rest):
                expect = base[original_id]
                assert child.get("parent") == root.get("id"), (first_id, "child did not follow new parent")
                assert child.get("id") != original_id
                assert child.get("style") == expect.get("style")
                assert child.get("vertex") == expect.get("vertex") and child.get("edge") == expect.get("edge")
                assert child.get("connectable") == expect.get("connectable")
                assert signature(child.find("mxGeometry")) == signature(expect.find("mxGeometry")), (
                    first_id, "relative/local child geometry was lost")
            return {k: signature(c) for k, c in new.items()}

        def insert_undo_redo(x, y, first_id, children=(), page=0):
            global ver
            render(click(x, y))
            new_ver = version()
            assert new_ver == ver + 1, (first_id, "composite insertion not one undo event", ver, new_ver)
            ver = new_ver
            inserted = check_insert(save(ver), first_id, children, page)
            render(key("z"))
            ver = version()
            assert_restored(save(ver))
            render(key("y"))
            ver = version()
            assert check_insert(save(ver), first_id, children, page) == inserted, (first_id, "redo changed IDs/geometry")
            render(key("z"))
            ver = version()
            assert_restored(save(ver))

        # Open only the current-diagram library through its actual Classic UI
        # header, with Scratchpad collapsed. Five distinct type thumbnails,
        # not one entry per label/color/dimensions/aspect ratio. The root and
        # its decoration are a coherent reusable type, not a disjoint icon.
        im = render(click(80, 151))
        if os.getenv("ND_0303_SCREENSHOT"):
            im.save(os.environ["ND_0303_SCREENSHOT"])
        insert_undo_redo(40, 196, "rect-first")
        insert_undo_redo(106, 196, "trapezoid-first")
        insert_undo_redo(173, 196, "unit-alpha", ("unit-alpha-mark", "unit-alpha-line"))
        insert_undo_redo(40, 260, "unit-other", ("unit-other-mark", "unit-other-line"))
        insert_undo_redo(106, 260, "dot")
        # No sixth item: no duplicated body, decoration, labels, unrelated
        # edge, unconnectable shape or unsafe resource in remaining slot.
        render(click(173, 260))
        assert_restored(save(ver))

        # Switch through the actual page footer. Only its own diamond type may
        # be inserted; prior-page catalog cache cannot leak into page two.
        render(click(76, 1033))
        insert_undo_redo(40, 196, "page-two-diamond", page=1)
        render(click(106, 196))
        assert_restored(save(ver))
        note("winc/pageClosed", dict(page="diagram", tab=41))
        note("winc/exit", {})
        p.wait(timeout=5)
        assert p.returncode == 0
    finally:
        if p.poll() is None:
            p.kill()
            p.wait(timeout=5)

print("PASS: five geometry types after visual/size dedup, complete fresh-ID composite clones with local geometry, 125% DPI, no labels/external edges, page-local cache, one-step Undo/Redo, source unchanged")

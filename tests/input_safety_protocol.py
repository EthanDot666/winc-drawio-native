#!/usr/bin/env python3
"""Actual installed helper regression for native Winc single-line showInput.
Synthetic documents only; never drive the user's desktop or read user files.
Every refusal is checked against a staged model, version, and undo state.
"""
import base64
import json
import pathlib
import subprocess
import tempfile
import urllib.parse
import xml.etree.ElementTree as ET
import zlib
from native_common import native_path

ROOT = pathlib.Path(__file__).resolve().parents[1]


def xml_label(value):
    # Numeric references preserve legal XML TAB/LF/CR in attribute values.
    return (value.replace("&", "&amp;").replace('"', "&quot;")
            .replace("<", "&lt;").replace(">", "&gt;")
            .replace("\r", "&#xD;").replace("\n", "&#xA;").replace("\t", "&#x9;"))


def model(label="Synthetic initial", extra=""):
    return ('<mxGraphModel page="0" grid="0" vendorExtension="preserve">'
            '<root><mxCell id="0"/><mxCell id="1" parent="0"/>'
            '<mxCell id="shape" parent="1" vertex="1" value="' + xml_label(label) +
            '" style="rounded=0;whiteSpace=wrap;html=1;fillColor=#dae8fc;strokeColor=#6c8ebf;">'
            '<mxGeometry x="100" y="100" width="120" height="60" as="geometry"/>'
            '</mxCell></root><unknownExtension value="keep exactly"/>' + extra + '</mxGraphModel>')


def compressed(source):
    encoded = urllib.parse.quote(source, safe="~!*'().-_" ).encode("ascii")
    compressor = zlib.compressobj(wbits=-15)
    payload = base64.b64encode(compressor.compress(encoded) + compressor.flush()).decode("ascii")
    return '<mxfile vendor="keep"><diagram id="one" name="Compressed">' + payload + '</diagram></mxfile>'


def measure_xml(base, target, multibyte):
    # Add an inert comment sized either by scalar count or byte count.
    marker = '<!--' + '-->'
    deficit = target - (len((base + marker).encode("utf-8")) if multibyte else len(base + marker))
    assert deficit >= 0
    payload = ("🧪" * (deficit // 4) + "x" * (deficit % 4)) if multibyte else "x" * deficit
    result = base.replace('</mxGraphModel>', '<!--' + payload + '--></mxGraphModel>', 1)
    assert (len(result.encode("utf-8")) if multibyte else len(result)) == target
    return result


class Harness:
    def __init__(self, path):
        self.d = path
        self.serial = 100
        self.tab = 40
        self.version = 0
        self.p = subprocess.Popen([native_path(ROOT)], stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        self.frame = path / "frame.rgba"; self.frame.touch()
        self.stage = path / "stage.xml"; self.stage.touch()
        self.note("winc/initialize", {"protocol":1, "version":"0.4.0", "locale":"en-US", "settings":{"interfaceLayout":"classic","canvasViewScale":"100","workspaceTheme":"light","followWincFont":False}})
        self.barrier()

    def raw(self, packet):
        self.p.stdin.write(f"Content-Length: {len(packet)}\r\n\r\n".encode("ascii") + packet)
        self.p.stdin.flush()

    def send(self, packet):
        self.raw(json.dumps(dict(jsonrpc="2.0", **packet), ensure_ascii=True).encode("ascii"))

    def note(self, method, params):
        self.send(dict(method=method, params=params))

    def recv(self):
        size = None
        while True:
            line = self.p.stdout.readline()
            if not line:
                raise AssertionError("helper stopped: " + self.p.stderr.read().decode(errors="replace"))
            if line == b"\r\n": break
            if line.lower().startswith(b"content-length:"):
                size = int(line.split(b":")[1])
        assert size is not None
        return json.loads(self.p.stdout.read(size))

    def req(self, method, params, error=False):
        self.serial += 1
        serial = self.serial
        self.send(dict(id=serial, method=method, params=params))
        prior = []
        while True:
            r = self.recv()
            if r.get("id") == serial:
                assert ("error" in r) == error, r
                return r, prior
            assert "error" not in r, r
            prior.append(r)

    def barrier(self):
        # The unknown-method reply is an ordering barrier, not a fake host API.
        _, prior = self.req("harness/barrier", {}, error=True)
        return prior

    def context(self):
        return dict(page="diagram", tab=self.tab)

    def check_dirty(self, messages, version, dirty):
        for m in messages:
            if m.get("method") == "winc/setDirty":
                q = m["params"]
                assert q["version"] == version and q["dirty"] is dirty, (version, dirty, q)

    def load(self, source):
        self.tab += 1
        self.origin = self.d / f"source-{self.tab}.drawio"
        self.original = source.encode("utf-8")
        self.origin.write_bytes(self.original)
        self.version = 0
        self.note("winc/pageOpened", dict(**self.context(), path=str(self.origin), width=1000, height=700))
        r = self.recv()
        assert r.get("method") == "winc/readFile", r
        self.send(dict(id=r["id"],result=dict(content=dict(path=str(self.origin), token=self.tab, bytes=len(self.original)))))
        updates = self.barrier()
        assert any(m.get("method") == "winc/render" for m in updates), updates
        assert any(m.get("method") == "winc/setDirty" for m in updates), updates
        self.check_dirty(updates, 0, False)
        self.render([], initial=True)
        return self.snapshot()

    def render(self, events, initial=False):
        r, prior = self.req("winc/canvasFrame", dict(**self.context(), id="canvas", width=1000, height=700, scale=1, format="rgbaFile", target=dict(path=str(self.frame),token=self.serial+1), events=events, initial=initial))
        q = r["result"]
        assert q["width"] == 1000 and q["height"] == 700 and self.frame.stat().st_size == q["bytes"] == 1000*700*4
        return prior + self.barrier()

    @staticmethod
    def click(x,y,clicks=1):
        return [dict(type="down",button="left",clicks=clicks,x=x,y=y,buttons=["left"],modifiers=[]),
                dict(type="up",button="left",x=x,y=y,buttons=[],modifiers=[])]

    def prompt(self, kind, expect=True):
        # The single synthetic rectangle is fit to the middle of this actual
        # Classic drawing pane. Double-click uses the real label-edit action.
        if kind == "label": events = self.click(477, 367, clicks=2)
        elif kind == "xml": events = self.click(791, 15)
        else: raise AssertionError(kind)
        messages = self.render(events)
        prompts = [r for r in messages if r.get("method") == "winc/showInput"]
        if not expect:
            assert not prompts, f"unsafe {kind} reached Winc showInput"
            return messages
        assert len(prompts) == 1, (kind, [r.get("method") for r in messages])
        q = prompts[0]["params"]
        assert (kind == "xml") == ("XML" in q["title"]), q["title"]
        return prompts[0]

    def reply(self, prompt, val=None, raw_value=None):
        if raw_value is None:
            self.send(dict(id=prompt["id"], result={"value":val}))
        else:
            # Send exact hostile UTF-8 / JSON string bytes, not Python's
            # replacement decoding. Valid frame boundaries remain intact.
            packet = (b'{"jsonrpc":"2.0","id":' + json.dumps(prompt["id"]).encode("ascii") +
                      b',"result":{"value":' + raw_value + b'}}')
            self.raw(packet)
        return self.barrier()

    def snapshot(self):
        r, prior = self.req("winc/save", dict(**self.context(), path=str(self.origin), version=self.version, output=dict(path=str(self.stage), token=self.serial+1, maxBytes=16777216)))
        assert r["result"]["version"] == self.version and self.stage.stat().st_size == r["result"]["bytes"]
        output = self.stage.read_bytes()
        assert self.origin.read_bytes() == self.original, "staged save modified source"
        # A failed staging lease leaves Saved/Dirty/Undo untouched.
        self.note("winc/saveFinished",dict(**self.context(),version=self.version,token=r["result"]["token"],saved=False))
        self.barrier()
        return output

    def no_change(self, original, messages, dirty=False):
        self.check_dirty(messages, self.version, dirty)
        assert self.snapshot() == original, "rejected/unchanged input changed staged XML"

    def undo(self):
        return self.render([dict(type="key", key="z", modifiers=["ctrl"], x=477, y=367)])

    def close(self):
        self.note("winc/pageClosed", self.context()); self.barrier()

    def finish(self):
        self.note("winc/exit", {}); self.p.wait(timeout=10); assert self.p.returncode == 0


def label_value(snapshot):
    return ET.fromstring(snapshot).find('.//mxCell[@id="shape"]').get("value")


with tempfile.TemporaryDirectory() as td:
    h = Harness(pathlib.Path(td))
    try:
        original = h.load(model())
        # Existing plain value on an HTML-enabled cell must not normalize its
        # style or allocate an undo step when accepted unchanged.
        p = h.prompt("label"); assert p["params"]["value"] == "Synthetic initial"
        h.no_change(original, h.reply(p, p["params"]["value"]))
        h.no_change(original, h.undo())

        # Host single-line input cannot safely contain any C0/C1 character.
        # All tests are separate replies to genuine showInput requests.
        invalid = ["A\nB", "A\rB", "A\r\nB", "A\tB", "A\x00B", "A\x01B", "A\x1fB", "A\x7fB", "A\x80B", "A\x85B", "A\x9fB", "x"*10001, "🧪"*10001]
        for bad in invalid:
            h.no_change(original, h.reply(h.prompt("label"), bad))
        for malformed in (b'"A\xffB"', b'"A\xc0\xafB"', b'"A\\ud800B"', b'"A\\udc00B"', b'"\\ud83dX"'):
            h.no_change(original, h.reply(h.prompt("label"), raw_value=malformed))
        h.no_change(original, h.undo())

        # Exactly 10,000 Unicode scalars (astral characters are one scalar,
        # not two UTF-16 code units); genuine replacement character is valid.
        exact = "🧪"*9999 + "\ufffd"
        messages = h.reply(h.prompt("label"), exact)
        h.version += 1; h.check_dirty(messages, 1, True)
        changed = h.snapshot(); assert label_value(changed) == exact
        p = h.prompt("label"); assert p["params"]["value"] == exact
        h.no_change(changed, h.reply(p, exact), dirty=True)
        # A subsequent unsafe replacement must not append to the undo stack.
        h.no_change(changed, h.reply(h.prompt("label"), exact+"x"), dirty=True)
        messages = h.undo(); h.version += 1; h.check_dirty(messages, 2, False)
        assert h.snapshot() == original
        h.no_change(original, h.undo()); h.close()

        # Refuse unsafe existing prefill instead of truncating, flattening or
        # sending a control to native Winc. The original parsed diagram is
        # untouched and otherwise available for staged save.
        for text in ("A\nB", "A\r\nB", "A\tB", "A\x7fB", "A\x85B", "A\x9fB", "x"*10001, "🧪"*10001):
            original = h.load(model(text)); assert label_value(original) == text
            h.no_change(original, h.prompt("label", expect=False))
            h.no_change(original, h.undo()); h.close()

        # A draw.io HTML div label accepted unchanged must keep its markup,
        # not flatten it to a plain-text label or create any history.
        markup = 'Line one<div>第二行 🧪</div>'
        original = h.load(model(markup))
        assert label_value(original) == markup
        p = h.prompt("label"); assert p["params"]["value"] == markup
        h.no_change(original, h.reply(p, markup)); h.no_change(original, h.undo())
        h.close()

        # Compressed pages must preserve the original payload, including
        # unknown metadata and an existing unsafe label. The label prompt is
        # refused, but safe serialized XML can be opened unchanged.
        original = h.load(compressed(model("Compressed\x85label", '<!--preserve marker-->')))
        h.no_change(original, h.prompt("label", expect=False))
        p = h.prompt("xml"); assert p["params"]["value"].encode("utf-8") == original
        h.no_change(original, h.reply(p, p["params"]["value"])); h.no_change(original, h.undo()); h.close()

        # XML has the same scalar/control guard AND a separate 16 KiB UTF-8
        # byte cap. Use well-formed inert extensions so parser errors cannot
        # explain the rejected test cases.
        original = h.load(model()); p = h.prompt("xml"); base = p["params"]["value"]
        assert base.encode("utf-8") == original
        h.no_change(original, h.reply(p, base))
        for bad in (base.replace('</root>', '<!--a\tb--></root>'), base.replace('</root>', '<!--a\r\nb--></root>'), base.replace('</root>', '<!--a\x85b--></root>'), measure_xml(base,10001,False), measure_xml(base,16385,True)):
            h.no_change(original, h.reply(h.prompt("xml"), bad))
        # Exactly 10k ASCII scalars within byte cap must apply, then one undo
        # restores the exact source. Unknown metadata is retained in both.
        scalar_boundary = measure_xml(base,10000,False)
        messages = h.reply(h.prompt("xml"), scalar_boundary); h.version += 1; h.check_dirty(messages,1,True)
        opt = h.snapshot(); assert opt.decode("utf-8") == scalar_boundary and b"unknownExtension" in opt
        p = h.prompt("xml"); assert p["params"]["value"] == scalar_boundary
        h.no_change(opt,h.reply(p,scalar_boundary),dirty=True)
        messages = h.undo(); h.version += 1; h.check_dirty(messages,2,False); assert h.snapshot()==original
        byte_boundary = measure_xml(base,16384,True)
        assert len(byte_boundary) < 10000
        messages = h.reply(h.prompt("xml"),byte_boundary); h.version += 1; h.check_dirty(messages,3,True)
        opt = h.snapshot(); assert opt.decode("utf-8") == byte_boundary
        p = h.prompt("xml"); assert p["params"]["value"] == byte_boundary
        h.no_change(opt,h.reply(p,byte_boundary),dirty=True)
        h.no_change(opt,h.reply(h.prompt("xml"),measure_xml(base,16385,True)),dirty=True)
        messages = h.undo(); h.version+=1; h.check_dirty(messages,4,False); assert h.snapshot()==original
        h.no_change(original,h.undo()); h.close()

        # Existing XML prefill must pass both caps and single-line guard.
        for source in (measure_xml(base,10001,False), measure_xml(base,16385,True), model(extra='<!--existing\ttab-->'), model(extra='<!--existing\r\nline-->'), model(extra='<!--existing\x85control-->')):
            original=h.load(source); h.no_change(original,h.prompt("xml",expect=False)); h.no_change(original,h.undo()); h.close()
        h.finish()
    finally:
        if h.p.poll() is None:
            h.p.kill(); h.p.wait(timeout=10)

print("PASS: real Classic input safety (UTF-8, surrogates, C0/C1, Unicode scalar and XML byte caps), no-op/undo, exact compressed/unknown XML")

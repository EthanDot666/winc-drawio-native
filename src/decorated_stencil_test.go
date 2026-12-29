package main

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"image/png"
	"net/url"
	"strings"
	"testing"
)

func encodeTestStencil(raw string) string {
	var b bytes.Buffer
	w, _ := flate.NewWriter(&b, flate.BestCompression)
	_, _ = w.Write([]byte(url.PathEscape(raw)))
	_ = w.Close()
	return "stencil(" + base64.StdEncoding.EncodeToString(b.Bytes()) + ")"
}

const narrowOuter = `<path><move x="0" y="0"/><line x="100" y="0"/><line x="100" y="100"/><line x="0" y="100"/><close/></path><fillstroke/>`
const narrowTriangle = `<path><move x="10" y="90"/><line x="90" y="90"/><line x="50" y="80"/><close/></path><stroke/>`
const narrowLine = `<path><move x="20" y="70"/><line x="80" y="70"/></path><stroke/>`

func narrowStencil(body string) string {
	return `<shape w="100" h="100" aspect="variable" strokewidth="inherit"><foreground>` + body + `</foreground></shape>`
}

func TestDecoratedClosedStencilExactGeometry(t *testing.T) {
	raw := narrowStencil(narrowOuter + narrowTriangle + narrowLine)
	style := "shape=" + encodeTestStencil(raw) + ";fillColor=#ffffff;strokeColor=#000000;strokeWidth=2;"
	s := newSession(1, "narrow.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	id := s.page().addVertex("rect", "", Rect{25, 40, 20, 160})
	c := s.graph().cells[id]
	c.Node.set("style", style)
	c = s.graph().cells[id]
	if sh, ok := drawShape(c); sh != "closedPolygon" || !ok {
		t.Fatal(sh, ok)
	}
	st := styleMap(style)
	outline, details := transformedShape(c.Rect, "closedPolygon", st)
	if len(outline) != 5 || len(details) != 2 || len(details[0]) != 4 || details[0][2] != (Pt{35, 168}) || details[1][0] != (Pt{29, 152}) {
		t.Fatal(outline, details)
	}
	if v := shapeRayIntersection(c, c.Rect, Pt{100, 120}); v != (Pt{45, 120}) {
		t.Fatal("anchor must use outer silhouette", v)
	}
	if !shapeHit(c, c.Rect, Pt{35, 120}) || shapeHit(c, c.Rect, Pt{46, 120}) {
		t.Fatal("hit shape")
	}
	r, e := s.exportRect()
	if e != nil {
		t.Fatal(e)
	}
	original := s.data()
	for _, ext := range []string{"svg", "png"} {
		out, model, e := s.saveBytes("narrow.drawio." + ext)
		if e != nil {
			t.Fatal(ext, e)
		}
		if ext == "svg" {
			if bytes.Count(out, []byte("<polyline fill=\"none\" points=")) != 2 || !bytes.Contains(out, []byte("<polygon points=")) {
				t.Fatal("missing detail geometry")
			}
		} else {
			im, e := png.Decode(bytes.NewReader(out))
			if e != nil {
				t.Fatal(e)
			}
			dark := func(x, y float64) bool {
				a, b, c, _ := im.At(int(x-r.X), int(y-r.Y)).RGBA()
				return a < 0x4000 && b < 0x4000 && c < 0x4000
			}
			if !dark(35, 184) || !dark(35, 152) || dark(35, 130) {
				t.Fatal("PNG detail stroke vs white interior")
			}
		}
		reopen := newSession(2, "narrow.drawio."+ext, nil)
		if e = reopen.load(out); e != nil || !bytes.Equal(reopen.data(), model) || !bytes.Equal(model, original) {
			t.Fatal("roundtrip", ext, e)
		}
	}
	st["rotation"] = "90"
	_, d := transformedShape(c.Rect, "closedPolygon", st)
	if len(d) != 2 || !near(d[0][2], rotatePoint(details[0][2], c.Rect, 90), .001) {
		t.Fatal("detail rotation", d)
	}
}

func TestDecoratedStencilFingerprint(t *testing.T) {
	sig := func(body string) string {
		k, ok := closedPolygonFingerprint(map[string]string{"shape": encodeTestStencil(narrowStencil(body)), "fillColor": "#ff00ff"})
		if !ok {
			t.Fatal("rejected known outline", body)
		}
		return k
	}
	plain := sig(narrowOuter)
	if plain != "rect" {
		t.Fatal(plain)
	}
	a := sig(narrowOuter + narrowTriangle + narrowLine)
	b := sig(narrowOuter + narrowLine + narrowTriangle)
	c := sig(narrowOuter + narrowTriangle)
	if a != b || a == c || a == plain {
		t.Fatal(a, b, c)
	}
	reverseOuter := `<path><move x="100" y="100"/><line x="100" y="0"/><line x="0" y="0"/><line x="0" y="100"/><close/></path><fillstroke/>`
	if sig(reverseOuter+narrowLine+narrowTriangle) != a {
		t.Fatal("winding")
	}
}

func TestDecoratedStencilRejectsUnverifiedGrammar(t *testing.T) {
	for _, body := range []string{
		narrowOuter + strings.ReplaceAll(narrowTriangle, "<stroke/>", "<fillstroke/>"),
		narrowOuter + strings.Replace(narrowTriangle, "<stroke/>", `<image src="https://example.invalid"/>`, 1),
		narrowOuter + strings.Replace(narrowTriangle, `x="90"`, `x="101"`, 1),
		narrowOuter + strings.Replace(narrowTriangle, "<line", "<move", 1),
		strings.Replace(narrowOuter, "<close/>", "", 1) + narrowLine,
		narrowOuter + strings.Repeat(narrowTriangle, maxStencilDetails+1),
		`<path><move x="0" y="0"/><line x="100" y="0"/><line x="50" y="50"/><line x="100" y="100"/><line x="0" y="100"/><close/></path><fillstroke/>` + narrowTriangle,
	} {
		if boundedStencilPath(encodeTestStencil(narrowStencil(body))) != nil {
			t.Fatal("accepted unsupported grammar", body)
		}
	}
	st := map[string]string{"shape": encodeTestStencil(narrowStencil(narrowOuter + narrowTriangle)), "dashed": "1"}
	if closedPolygonExportOK(st) {
		t.Fatal("unverified dashed details accepted")
	}
}

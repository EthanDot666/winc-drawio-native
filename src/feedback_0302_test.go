package main

import (
	"bytes"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestClosedConnectedReuseActualShapesAndLabels(t *testing.T) {
	raw, e := os.ReadFile("../tests/qualification/closed-shape-reuse.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "closed.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 1698, 1050
	original := s.data()
	got := s.usedStyles()
	// Filled text rectangles (normal + slim), standalone rectangle, simple label
	// shape, polygon picker, small ellipse, rounded parent with label-only child.
	if len(got) != 7 || s.UsedStylesSkipped != 1 {
		t.Fatalf("wrong visible closed templates %d skipped %d %#v", len(got), s.UsedStylesSkipped, got)
	}
	var polyIdx, slimIdx, bodyIdx int
	for i, u := range got {
		if u.Shape == "text" || u.Shape == "connect" || u.Shape == "freehand" || strings.Contains(u.Style, "https:") || strings.Contains(u.Style, "connectable=0") {
			t.Fatal("unsafe/open/label template", u)
		}
		if u.Shape == "closedPolygon" {
			polyIdx = i
		}
		if u.W == 13 && u.H == 175 {
			slimIdx = i
		}
		if u.W == 112 && u.H == 65 {
			bodyIdx = i
		}
	}
	if slimIdx == bodyIdx || got[polyIdx].Shape != "closedPolygon" || got[bodyIdx].Shape != "rect" {
		t.Fatal(got)
	}
	for _, i := range []int{bodyIdx, slimIdx, polyIdx} {
		s.insertUsedStyle(i, Pt{700, 200})
		c := s.single()
		if c == nil || c.Value != "" || c.Style != got[i].Style || c.Rect.W != got[i].W || c.Rect.H != got[i].H || c.Source != "" || c.Target != "" {
			t.Fatal("bad clone", c)
		}
		if len(cellPorts(c, c.Rect)) < 2 {
			t.Fatal("implicit ports absent")
		}
		s.history(false)
		if !bytes.Equal(s.data(), original) {
			t.Fatal("undo/source changed")
		}
	}
	g := s.graph()
	for _, id := range []string{"nonconn", "nonconn-style"} {
		if explicitlyConnectable(g.cells[id]) || s.addEdge("body", id) != "" {
			t.Fatal("connection flag ignored", id)
		}
	}
	s.uiAction("page:1")
	if a := s.usedStyles(); len(a) != 1 || a[0].Shape != "diamond" {
		t.Fatal(a)
	}
	s.uiAction("page:0")
	if len(s.usedStyles()) != 7 {
		t.Fatal("stale page")
	}
}
func TestExactClosedStencilPolygonRenderedExportAndHit(t *testing.T) {
	raw, e := os.ReadFile("../tests/qualification/closed-shape-reuse.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "closed.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	g := s.graph()
	c := g.cells["picker"]
	if sh, ok := drawShape(c); !ok || sh != "closedPolygon" {
		t.Fatal(sh)
	}
	pts, _ := transformedShape(c.Rect, "closedPolygon", styleMap(c.Style))
	if len(pts) != 5 || !closedPath(freehandPath(styleValue(c.Style, "shape"))) {
		t.Fatal(pts)
	}
	if shapeHit(c, c.Rect, Pt{c.Rect.X + c.Rect.W - 1, c.Rect.Y + 1}) || !shapeHit(c, c.Rect, Pt{c.Rect.X + c.Rect.W/2, c.Rect.Y + c.Rect.H/2}) {
		t.Fatal("polygon hit uses bounding box")
	}
	// Isolate exact polygon for image export, rather than pretending arbitrary
	// unrelated imported style attributes are export-compatible.
	blank := newSession(2, "polygon.drawio", nil)
	blank.load(nil)
	id := blank.page().addVertex("rect", "", Rect{0, 0, 55, 110})
	cc := cellMap(blank.page())[id]
	cc.Node.set("style", c.Style)
	for _, ext := range []string{"svg", "png"} {
		out, model, err := blank.saveBytes("polygon.drawio." + ext)
		if err != nil {
			t.Fatal(ext, err)
		}
		if ext == "svg" && !bytes.Contains(out, []byte("<polygon points=")) {
			t.Fatal("missing true SVG polygon")
		}
		if ext == "png" {
			im, err := png.Decode(bytes.NewReader(out))
			if err != nil || im.Bounds().Dx() < 55 {
				t.Fatal("PNG", err)
			}
		}
		again := newSession(3, "reopen.drawio."+ext, nil)
		if err = again.load(out); err != nil || !bytes.Equal(again.data(), model) {
			t.Fatal("roundtrip", err)
		}
	}
	// Arbitrary path instructions or a fake closure with no area never promoted.
	for _, invalid := range []string{
		`<shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="10" y="10"/><line x="20" y="20"/><close/></path><fillstroke/></foreground></shape>`,
		`<shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="10" y="10"/><line x="20" y="0"/><close/><image src="https://example.invalid"/></path><fillstroke/></foreground></shape>`,
	} {
		if parseFreehandXML(invalid) != nil {
			t.Fatal("accepted invalid stencil")
		}
	}
	if sh, ok := drawShape(g.cells["open"]); !ok || sh != "freehand" {
		t.Fatal("open stroke changed", sh)
	}
}

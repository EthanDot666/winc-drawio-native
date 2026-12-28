package main

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func TestOfficialAdjustedGeometry(t *testing.T) {
	b, e := os.ReadFile("../tests/fixtures/official-shape-handles.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "adjust.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.selectPage(2)
	found := map[string]bool{}
	for _, c := range s.graph().order {
		st := styleMap(c.Style)
		sh, _ := drawShape(c)
		r := c.Rect
		h := adjustableHandles(r, st, sh)
		if len(h) == 0 {
			continue
		}
		found[sh] = true
		switch sh {
		case "step":
			if h[0].At != (Pt{r.X + 36, r.Y + 40}) {
				t.Fatal(sh, h)
			}
		case "card":
			if h[0].At != (Pt{r.X + 21, r.Y + 21}) {
				t.Fatal(sh, h)
			}
		case "callout":
			if len(h) != 2 || math.Abs(h[0].At.X-r.X-26.4) > .001 || h[0].At.Y != r.Y+21 || math.Abs(h[1].At.X-h[0].At.X-46) > .001 {
				t.Fatal(sh, h)
			}
		case "wedge":
			if math.Abs(h[0].At.X-r.X-150.96) > .001 || math.Abs(h[0].At.Y-r.Y-31.04) > .001 {
				t.Fatal(sh, h)
			}
		}
		p, _ := transformedShape(r, sh, st)
		for _, q := range h {
			if !insidePoly(q.At, p) {
				t.Fatal(sh, q, "handle outside outline")
			}
		}
		r2 := Rect{r.X * 2, r.Y * 2, r.W * 2, r.H * 2}
		p2, _ := transformedShapeScaled(r2, sh, st, 2)
		for i, q := range p {
			if math.Hypot(q.X*2-p2[i].X, q.Y*2-p2[i].Y) > .001 {
				t.Fatal(sh, "zoom scales absolute params")
			}
		}
	}
	if len(found) != 4 {
		t.Fatal(found)
	}
}
func TestAdjustShapeTransformedUndoRedo(t *testing.T) {
	s := newSession(2, "adjust.drawio", nil)
	if err := s.load(nil); err != nil {
		t.Fatal(err)
	}
	s.LayoutW, s.LayoutH, s.Zoom, s.PanX, s.PanY = 1100, 800, 1.4, 180, 65
	id := s.addVertex("step", "", Rect{200, 200, 120, 80})
	c := s.graph().cells[id]
	updateStyle(c, "rotation", "35")
	updateStyle(c, "flipH", "1")
	updateStyle(c, "futureKey", "untouched")
	s.Selected = map[string]bool{id: true}
	c = s.graph().cells[id]
	st := styleMap(c.Style)
	h := adjustableHandles(c.Rect, st, "step")[0]
	target := []Pt{{c.Rect.X + 45, c.Rect.Y + 40}}
	transformShapePts(target, c.Rect, st)
	start := s.screen(h.At)
	end := s.screen(target[0])
	before := s.data()
	s.input([]Event{{Type: "down", Button: "left", X: start.X, Y: start.Y}})
	s.input([]Event{{Type: "move", X: end.X, Y: end.Y}, {Type: "up", Button: "left", X: end.X, Y: end.Y}})
	c = s.graph().cells[id]
	if styleValue(c.Style, "size") != "45" || styleValue(c.Style, "futureKey") != "untouched" || len(s.Undo) != 1 {
		t.Fatal(c.Style, len(s.Undo))
	}
	r := c.Rect
	got := fixedAnchor(c, r, 0, .5, 0, 0)
	if !shapeHit(c, r, got) {
		t.Fatal("anchor", got)
	}
	after := s.data()
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo")
	}
	s.history(true)
	if !bytes.Equal(after, s.data()) {
		t.Fatal("redo")
	}
	s.Selected = map[string]bool{id: true}
	c = s.graph().cells[id]
	h = adjustableHandles(c.Rect, styleMap(c.Style), "step")[0]
	start = s.screen(h.At)
	s.input([]Event{{Type: "down", Button: "left", X: start.X, Y: start.Y}, {Type: "up", Button: "left", X: start.X, Y: start.Y}})
	if !bytes.Equal(after, s.data()) {
		t.Fatal("no-op click")
	}
	s.input([]Event{{Type: "down", Button: "left", X: start.X, Y: start.Y}, {Type: "move", X: end.X + 15, Y: end.Y + 15}, {Type: "cancel"}})
	if !bytes.Equal(after, s.data()) {
		t.Fatal("cancel")
	}
	reopened, e := loadDiagram(after)
	if e != nil || styleValue(cellMap(reopened.Pages[0])[id].Style, "size") != "45" {
		t.Fatal("reopen", e)
	}
}

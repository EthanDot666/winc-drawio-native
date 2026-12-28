package main

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func TestOfficialTransformOracle(t *testing.T) {
	b, e := os.ReadFile("../tests/fixtures/official-arrange-spacing.drawio")
	if e != nil {
		t.Fatal(e)
	}
	exp, e := os.ReadFile("../tests/fixtures/official-transform.drawio")
	if e != nil {
		t.Fatal(e)
	}
	d, e := loadDiagram(exp)
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "transform.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.Page = 1
	var para, doc string
	for _, c := range s.graph().order {
		sh, _ := drawShape(c)
		if sh == "parallelogram" {
			para = c.ID
		}
		if sh == "document" {
			doc = c.ID
		}
	}
	s.Selected = map[string]bool{para: true}
	s.button("transform:angle")
	if s.Ask == nil || s.Ask.Kind != "rotation" {
		t.Fatal("angle prompt")
	}
	s.change(func() { setRotation(s.single(), 30) })
	s.button("transform:flipH")
	s.button("transform:aspect")
	s.change(func() { setGeometryNumber(s.single(), "width", 160) })
	c := s.single()
	want := cellMap(d.Pages[1])[para]
	if c.Rect != want.Rect || !fixedAspect(c) || styleValue(c.Style, "rotation") != "30" || styleValue(c.Style, "flipH") != "1" || styleValue(c.Style, "legacyAnchorPoints") != "0" {
		t.Fatal(c.Rect, c.Style, want.Rect, want.Style)
	}
	s.Selected = map[string]bool{doc: true}
	s.button("transform:flipV")
	s.button("transform:rotateShape")
	c = s.single()
	want = cellMap(d.Pages[1])[doc]
	if c.Rect != want.Rect || styleValue(c.Style, "direction") != "south" || styleValue(c.Style, "flipV") != "1" {
		t.Fatal(c.Rect, c.Style, want.Rect, want.Style)
	}
	pts, _ := transformedShape(c.Rect, "document", styleMap(c.Style))
	box := polyBounds(pts)
	if math.Abs(box.W-c.Rect.W) > 1 || math.Abs(box.H-c.Rect.H) > 1 {
		t.Fatal("direction bounds", box, c.Rect)
	}
	before := s.data()
	s.button("undo")
	s.button("redo")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("transform history")
	}
	// Only plain layer-owned objects can be changed.
	s.Selected = map[string]bool{para: true}
	updateStyle(s.single(), "locked", "1")
	before = s.data()
	s.button("transform:flipV")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked transform")
	}
}
func TestRotatedHitAndFixedConnectorAnchor(t *testing.T) {
	s := newSession(1, "rotated.drawio", nil)
	_ = s.load(nil)
	a := s.addVertex("rect", "", Rect{100, 100, 120, 40})
	b := s.addVertex("rect", "", Rect{350, 100, 80, 40})
	e := s.addEdge(a, b)
	c := s.graph().cells[e]
	updateStyle(c, "exitX", "1")
	updateStyle(c, "exitY", "0.5")
	c = s.graph().cells[a]
	setRotation(c, 90)
	g := s.graph()
	c = g.cells[a]
	r := c.Rect
	if shapeHit(c, r, Pt{105, 105}) || !shapeHit(c, r, Pt{160, 170}) {
		t.Fatal("rotated hit test")
	}
	end := edgePath(g.cells[e], g.cells)[0]
	if !near(end, Pt{160, 180}, .001) {
		t.Fatal("fixed rotated anchor", end)
	}
	h := transformedHandles(c, r)
	if !near(h[0].At, Pt{180, 60}, .001) {
		t.Fatal("rotated handle", h[0])
	}
	next := resizedTransformed(c, r, "e", 0, 40, false)
	if next.W != 160 || next.H != 40 || math.Abs(next.X-80) > .01 || math.Abs(next.Y-120) > .01 {
		t.Fatal("rotated resize", next)
	}
	updateStyle(c, "aspect", "fixed")
	c = s.graph().cells[a]
	next = resizedTransformed(c, r, "e", 0, 60, false)
	if math.Abs(next.W/next.H-3) > .001 {
		t.Fatal("ratio", next)
	}
	if g.cells[e].Source != a || g.cells[e].Target != b {
		t.Fatal("connector reference lost")
	}
}

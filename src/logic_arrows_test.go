package main

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func TestOfficialLogicArrowsAndInsertion(t *testing.T) {
	b, e := os.ReadFile("../tests/fixtures/official-logic-arrows.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "logic.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.selectPage(3)
	g := s.graph()
	if len(g.order) != 4 {
		t.Fatal("fixture")
	}
	original := s.data()
	count := map[string]int{}
	for _, c := range g.order {
		if c.Vertex {
			sh, ok := drawShape(c)
			if !ok || sh != "gateOr" && sh != "gateAnd" {
				t.Fatal(c.Style)
			}
			count[sh]++
			r := c.Rect
			anchor := fixedAnchor(c, r, 0, .5, 0, 0)
			if !shapeHit(c, r, anchor) {
				t.Fatal(sh, anchor)
			}
			if sh == "gateOr" && math.Abs(anchor.X-r.X-r.W*.25) > .001 {
				t.Fatal("concavity", anchor)
			}
			if sh == "gateAnd" && math.Abs(anchor.X-r.X) > .001 {
				t.Fatal("flat rear", anchor)
			}
		} else {
			if !flexCell(c) || len(edgePath(c, g.cells)) != 2 {
				t.Fatal(c.Style)
			}
			a := flexOutline(edgePath(c, g.cells), styleMap(c.Style), 1)
			if len(a) < 7 {
				t.Fatal("wide polygon", a)
			}
			count["flex"]++
		}
	}
	if count["gateOr"] != 1 || count["gateAnd"] != 1 || count["flex"] != 2 {
		t.Fatal(count)
	}
	im := renderFrame(s, 1000, 700, 1)
	if !bytes.Equal(original, s.data()) {
		t.Fatal("render modified model")
	}
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] != 255 {
			t.Fatal("non opaque frame")
		}
	}
	for _, sh := range []string{"gateOr", "gateAnd"} {
		id := s.addVertex(sh, "", shapeSize(sh))
		if got, ok := drawShape(s.graph().cells[id]); !ok || got != sh {
			t.Fatal(sh, got)
		}
	}
	for _, sh := range []string{"flexArrow", "flexArrowBoth"} {
		id := s.addFlex(sh, Rect{100, 100, 80, 80})
		c := s.graph().cells[id]
		if !flexCell(c) || c.Vertex || len(edgePath(c, s.graph().cells)) != 2 {
			t.Fatal(sh)
		}
		if both := styleValue(c.Style, "startArrow") == "classic"; both != (sh == "flexArrowBoth") {
			t.Fatal(sh, c.Style)
		}
		updateStyle(c, "futureKey", "kept")
	}
	after := s.data()
	d, e := loadDiagram(after)
	if e != nil || len(cells(d.Pages[3])) != 8 {
		t.Fatal(e)
	}
	if !bytes.Equal(s.Doc.Pages[0].Model.bytes(), d.Pages[0].Model.bytes()) || canExport(d.Pages[3]) == nil {
		t.Fatal("untouched model/export gate")
	}
	s.ShapeSearch = "双向粗箭头"
	if v := s.catalog(); len(v) != 1 || v[0] != "flexArrowBoth" {
		t.Fatal(v)
	}
}
func TestFlexOutlineGeometryAndProtection(t *testing.T) {
	path := []Pt{{10, 40}, {110, 40}}
	st := map[string]string{"startArrow": "classic", "endArrow": "classic"}
	p := flexOutline(path, st, 1)
	if !insidePoly(Pt{60, 44}, p) || insidePoly(Pt{60, 49}, p) || !insidePoly(Pt{27, 51}, p) {
		t.Fatal("outline hit", p)
	}
	if b := polyBounds(p); b.X != 10 || b.W != 100 {
		t.Fatal(b)
	}
	if flexOutline(append(path, Pt{140, 90}), st, 1) != nil {
		t.Fatal("unsupported bent geometry")
	}
	st["startArrow"] = "diamond"
	if flexOutline(path, st, 1) != nil {
		t.Fatal("unknown marker must fallback")
	}
	s := newSession(1, "logic.drawio", nil)
	_ = s.load(nil)
	id := s.addFlex("flexArrow", Rect{100, 200, 50, 50})
	if id == "" {
		t.Fatal("create")
	}
	s.Selected = map[string]bool{id: true}
	c := s.single()
	if !fillable(c) {
		t.Fatal("not fillable")
	}
	s.button("set:fillColor:#00aa00")
	if styleValue(s.single().Style, "fillColor") != "#00aa00" {
		t.Fatal("color")
	}
	s.button("marker:startArrow:diamond")
	if styleValue(s.single().Style, "startArrow") != "" {
		t.Fatal("unsupported edit")
	}
	s.button("marker:startArrow:classic")
	if styleValue(s.single().Style, "startArrow") != "classic" {
		t.Fatal("classic")
	}
	updateStyle(s.graph().cells[s.page().layer()], "locked", "1")
	if s.addFlex("flexArrow", Rect{100, 200, 50, 50}) != "" {
		t.Fatal("locked layer")
	}
}

package main

import (
	"bytes"
	"os"
	"testing"
)

func TestOfficialGeneralShapeFixture(t *testing.T) {
	src, e := os.ReadFile("../tests/fixtures/official-general-shapes.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "shapes.drawio", nil)
	if e = s.load(src); e != nil {
		t.Fatal(e)
	}
	if len(s.Doc.Pages) != 2 {
		t.Fatal("missing original shape page")
	}
	s.Page = 1
	g := s.graph()
	seen := map[string]bool{}
	for _, c := range g.order {
		sh, ok := drawShape(c)
		if !ok {
			t.Fatal("unsupported official primitive", c.Style)
		}
		seen[sh] = true
	}
	for _, id := range append(extraShapes, "text") {
		if !seen[id] {
			t.Fatal("missing", id)
		}
	}
	before := s.data()
	im := renderFrame(s, 1200, 850, 1)
	if im.Bounds().Dx() != 1200 || !bytes.Equal(before, s.data()) {
		t.Fatal("render changed document")
	}
	if canExport(s.page()) == nil {
		t.Fatal("unverified original style export must refuse")
	}
	// Edit/serialize through the same model and keep original style attributes.
	var chosen *Cell
	for _, c := range g.order {
		if draw, _ := drawShape(c); draw == "cylinder" {
			chosen = c
			break
		}
	}
	style := chosen.Style
	chosen.label("DB")
	d, e := loadDiagram(s.data())
	if e != nil {
		t.Fatal(e)
	}
	c := cellMap(d.Pages[1])[chosen.ID]
	if c.Value != "DB" || c.Style != style {
		t.Fatal("original style lost")
	}
}
func TestNativeCatalogSearchScrollInsertion(t *testing.T) {
	s := newSession(1, "catalog.drawio", nil)
	_ = s.load(nil)
	s.LayoutW, s.LayoutH = 1000, 365
	s.initView()
	button := func(id string) Button {
		for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
			if b.ID == id {
				return b
			}
		}
		t.Fatalf("no button %s", id)
		return Button{}
	}
	if len(s.catalog()) != 24 {
		t.Fatal("catalog missing shapes", len(s.catalog()))
	}
	s.button("shapeDown")
	if s.ShapeScroll != 1 {
		t.Fatal("scroll")
	}
	s.ShapeSearch = "database"
	s.ShapeScroll = 0
	if l := s.catalog(); len(l) != 1 || l[0] != "cylinder" {
		t.Fatal(l)
	}
	b := button("shape:cylinder")
	q := Pt{b.R.X + b.R.W/2, b.R.Y + b.R.H/2}
	s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y}, {Type: "up", Button: "left", X: q.X, Y: q.Y}})
	c := s.single()
	if c == nil || styleValue(c.Style, "shape") != "cylinder3" {
		t.Fatal("search insert")
	}
	s.ShapeSearch = "预定义"
	if l := s.catalog(); len(l) != 1 || l[0] != "process" {
		t.Fatal(l)
	}
	s.ShapeSearch = "not found"
	if len(s.catalog()) != 0 {
		t.Fatal("unknown search")
	}
	s.button("shapeClear")
	if len(s.catalog()) != 24 || s.ShapeScroll != 0 {
		t.Fatal("clear search")
	}
	// All palette items map inserted XML back to the same native shape.
	for _, id := range extraShapes {
		p := s.page()
		cid := s.addVertex(id, "", Rect{20, 20, 120, 80})
		got, ok := drawShape(cellMap(p)[cid])
		if !ok || got != id {
			t.Fatal(id, got, ok)
		}
	}
}
func TestExtendedShapeOutlinesAndDetails(t *testing.T) {
	r := Rect{10, 20, 120, 80}
	for _, id := range extraShapes {
		pts, ok := extendedOutline(r, id)
		if !ok || len(pts) < 3 {
			t.Fatal(id, pts)
		}
		for _, p := range pts {
			if !r.contains(p.X, p.Y) {
				t.Fatal("outside bounds", id, p)
			}
		}
	}
	for _, id := range []string{"cylinder", "storage", "cube", "process"} {
		if len(shapeDetails(r, id)) == 0 {
			t.Fatal("missing inner geometry", id)
		}
	}
}

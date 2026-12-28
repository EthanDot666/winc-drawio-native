package main

import (
	"bytes"
	"os"
	"testing"
)

func TestOfficialArrangeSpacingOracle(t *testing.T) {
	raw, e := os.ReadFile("../tests/fixtures/official-general-shapes.drawio")
	if e != nil {
		t.Fatal(e)
	}
	expectedRaw, e := os.ReadFile("../tests/fixtures/official-arrange-spacing.drawio")
	if e != nil {
		t.Fatal(e)
	}
	expected, e := loadDiagram(expectedRaw)
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "arrange.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	s.Page = 1
	s.LayoutW, s.LayoutH = 1000, 700
	s.PropertyTab = "arrange"
	g := s.graph()
	ids := map[string]string{}
	for _, c := range g.order {
		kind, _ := drawShape(c)
		if kind == "cylinder" || kind == "parallelogram" || kind == "document" {
			ids[kind] = c.ID
			s.Selected[c.ID] = true
		}
	}
	mid := g.cells[ids["parallelogram"]]
	mid.G.set("x", "330")
	mid.G.set("y", "200")
	s.button("arrange:top")
	mid = s.graph().cells[mid.ID]
	if mid.Rect.Y != 130 {
		t.Fatal("top align", mid.Rect)
	}
	s.button("arrange:horizontal")
	mid = s.graph().cells[mid.ID]
	if mid.Rect.X != 355 {
		t.Fatal("center distribution", mid.Rect)
	}
	s.button("arrange:spacing")
	s.button("arrange:horizontal")
	mid = s.graph().cells[mid.ID]
	if mid.Rect.X != 340 {
		t.Fatal("edge gap distribution", mid.Rect)
	}
	s.button("arrange:middle")
	mid = s.graph().cells[mid.ID]
	if mid.Rect.Y != 140 {
		t.Fatal("middle align", mid.Rect)
	}
	for _, id := range ids {
		actual := s.graph().cells[id]
		want := cellMap(expected.Pages[1])[id]
		if actual.Rect != want.Rect || actual.Style != want.Style || actual.Parent != want.Parent {
			t.Fatal("official arrange differs", actual.Rect, want.Rect)
		}
	}
	before := s.data()
	s.button("undo")
	s.button("redo")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("arrange history")
	}
	// Verify exact snap independent from grid display toggle.
	s.Selected = map[string]bool{mid.ID: true}
	g = s.graph()
	g.cells[mid.ID].G.set("x", "343.3")
	s.Grid = false
	s.button("arrange:snap")
	if s.graph().cells[mid.ID].Rect.X != 340 {
		t.Fatal("snap")
	}
}
func TestSafeLayerSiblingZOrder(t *testing.T) {
	s := officialLayers(t)
	s.button("layer:lock:blocks")
	g := s.graph()
	edge := g.cells["cross"].Outer.bytes()
	s.Selected = map[string]bool{"group": true}
	s.button("arrange:front")
	g = s.graph()
	if g.layers[0].ID != "signals" || g.layers[1].ID != "blocks" || g.cells["control"].Parent != "group" || g.cells["group"].Parent != "signals" || g.children["signals"][len(g.children["signals"])-1].ID != "group" {
		t.Fatal("group ordering escaped layer")
	}
	if !bytes.Equal(g.cells["cross"].Outer.bytes(), edge) {
		t.Fatal("cross metadata changed")
	}
	s.button("arrange:back")
	g = s.graph()
	if g.children["signals"][0].ID != "group" {
		t.Fatal("group not moved to back")
	}
	// Lock owner and try to reorder or align selected locked shape.
	s.button("layer:lock:signals")
	s.Selected = map[string]bool{"upper": true}
	before := s.data()
	s.button("arrange:front")
	s.button("arrange:left")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked shape changed")
	}
}
func TestVerticalDistributionAndAlignment(t *testing.T) {
	s := newSession(1, "arrange.drawio", nil)
	_ = s.load(nil)
	a := s.addVertex("rect", "", Rect{100, 100, 40, 30})
	b := s.addVertex("rect", "", Rect{200, 180, 60, 60})
	c := s.addVertex("rect", "", Rect{300, 400, 80, 90})
	s.Selected = map[string]bool{a: true, b: true, c: true}
	s.button("arrange:right")
	g := s.graph()
	if g.cells[a].Rect.X != 340 || g.cells[b].Rect.X != 320 {
		t.Fatal("align right")
	}
	s.button("arrange:vertical")
	g = s.graph()
	if g.cells[b].Rect.Y != 250 {
		t.Fatal("center vertical", g.cells[b].Rect)
	}
	s.EqualSpacing = true
	s.button("arrange:vertical")
	g = s.graph()
	if g.cells[b].Rect.Y != 235 {
		t.Fatal("spacing vertical", g.cells[b].Rect)
	}
}

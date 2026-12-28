package main

import (
	"bytes"
	"os"
	"testing"
)

func officialLayers(t *testing.T) *Session {
	t.Helper()
	data, e := os.ReadFile("../tests/fixtures/official-layer-locked-reordered.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "layers.drawio", nil)
	if e = s.load(data); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 1200, 850
	s.InitialView = true
	s.Grid = false
	s.Zoom = 1
	s.PanX = 240
	s.PanY = 120
	return s
}
func TestLayersVisibilityOrderAndPixels(t *testing.T) {
	s := officialLayers(t)
	g := indexGraph(s.page())
	if !g.visible["cross"] || !g.locked["fifo"] || g.editable("fifo") || !g.editable("control") {
		t.Fatal("initial hierarchy")
	}
	// No label at the sampled overlap: lower is blue, upper is yellow.
	pixel := func(q Pt) [4]uint8 {
		p := s.screen(q)
		im := renderFrame(s, 1200, 850, 1)
		c := im.NRGBAAt(int(p.X), int(p.Y))
		return [4]uint8{c.R, c.G, c.B, c.A}
	}
	if p := pixel(Pt{250, 370}); p != [4]uint8{218, 232, 252, 255} {
		t.Fatal("lower layer not front", p)
	}
	edgeBefore := g.cells["cross"].Outer.bytes()
	s.button("layer:down:blocks")
	if p := pixel(Pt{250, 370}); p != [4]uint8{255, 242, 204, 255} {
		t.Fatal("upper layer not front", p)
	}
	q := s.screen(Pt{250, 370})
	if s.hit(q.X, q.Y) != "upper" {
		t.Fatal("hit order")
	}
	// Group bounds should be transparent well below its child.
	if p := pixel(Pt{490, 198}); p != [4]uint8{255, 255, 255, 255} {
		t.Fatal("group drawn opaque", p)
	}
	before := s.data()
	s.button("layer:visible:blocks")
	g = indexGraph(s.page())
	if g.visible["fifo"] || g.visible["cross"] || !g.visible["control"] {
		t.Fatal("source hide did not suppress edge")
	}
	s.button("undo")
	if !bytes.Equal(s.data(), before) {
		t.Fatal("undo hide changed XML")
	}
	s.button("redo")
	if indexGraph(s.page()).visible["cross"] {
		t.Fatal("redo hide")
	}
	s.button("layer:visible:blocks")
	g = indexGraph(s.page())
	if !g.visible["cross"] || !bytes.Equal(g.cells["cross"].Outer.bytes(), edgeBefore) {
		t.Fatal("edge metadata changed")
	}
	s.button("layer:visible:signals")
	g = indexGraph(s.page())
	if g.visible["group"] || g.visible["control"] || g.visible["cross"] || !g.visible["fifo"] {
		t.Fatal("owner hide")
	}
	s.button("layer:visible:signals")
	// A hidden target alone (separate from edge owner) also suppresses edge.
	g = indexGraph(s.page())
	g.cells["control"].Node.set("visible", "0")
	if indexGraph(s.page()).visible["cross"] {
		t.Fatal("hidden target still rendered")
	}
	g.cells["control"].Node.set("visible", "1")
	if !indexGraph(s.page()).visible["cross"] {
		t.Fatal("target show")
	}
}
func TestLayerLockedInputAndButtons(t *testing.T) {
	s := officialLayers(t)
	click := func(id string) {
		t.Helper()
		for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
			if b.ID == id {
				q := Pt{b.R.X + b.R.W/2, b.R.Y + b.R.H/2}
				s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y}, {Type: "up", Button: "left", X: q.X, Y: q.Y}})
				return
			}
		}
		t.Fatal("no button", id)
	}
	click("toggleLayers")
	click("layer:select:blocks")
	if s.canInsert() {
		t.Fatal("locked layer insert allowed")
	}
	before := s.data()
	click("shape:rect")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked palette inserted")
	}
	q := s.screen(Pt{120, 140})
	s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y}, {Type: "move", X: q.X + 20, Y: q.Y + 20}, {Type: "up", Button: "left", X: q.X + 20, Y: q.Y + 20}})
	if len(s.Selected) != 0 || !bytes.Equal(before, s.data()) {
		t.Fatal("locked click/drag changed fixture")
	}
	a, b := s.screen(Pt{165, 320}), s.screen(Pt{420, 460})
	s.input([]Event{{Type: "down", Button: "left", X: a.X, Y: a.Y}, {Type: "move", X: b.X, Y: b.Y}, {Type: "up", Button: "left", X: b.X, Y: b.Y}})
	if !s.Selected["upper"] || s.Selected["lower"] {
		t.Fatal("locked marquee", s.Selected)
	}
	// A group containing a locked child cannot be moved/deleted as a whole.
	g := indexGraph(s.page())
	updateStyle(g.cells["control"], "locked", "1")
	s.Selected = map[string]bool{"group": true}
	before = s.data()
	s.button("delete")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked descendant deleted")
	}
	// Lock connector's layer; deletion of an unlocked attached shape is refused.
	g = indexGraph(s.page())
	updateStyle(g.cells["blocks"], "locked", "0")
	updateStyle(g.cells["signals"], "locked", "1")
	s.Selected = map[string]bool{"fifo": true}
	before = s.data()
	s.button("delete")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("cascading deletion affected locked connector")
	}
	click("layer:lock:signals")
	click("layer:select:signals")
	if !s.canInsert() {
		t.Fatal("unlocked layer insert refused")
	}
	click("shape:rect")
	c := s.single()
	if c == nil || c.Parent != "signals" {
		t.Fatal("active layer insert")
	}
	s.copyCells()
	click("layer:select:blocks")
	s.pasteCells()
	if c = s.single(); c == nil || c.Parent != "blocks" {
		t.Fatal("paste wrong layer")
	}
	click("layer:add")
	g = indexGraph(s.page())
	if len(g.layers) != 3 || !g.layerEditable(s.activeLayer(g)) {
		t.Fatal("add layer")
	}
	click("layer:rename:" + s.activeLayer(g))
	if s.Ask == nil || s.Ask.Kind != "layer" {
		t.Fatal("rename input missing")
	}
}
func TestSimpleGroupPreserveAbsoluteGeometryAndLinks(t *testing.T) {
	s := newSession(1, "group.drawio", nil)
	_ = s.load(nil)
	a := s.addVertex("rect", "a", Rect{100, 100, 60, 40})
	b := s.addVertex("rect", "b", Rect{200, 150, 60, 40})
	e := s.addEdge(a, b)
	old := cellMap(s.page())[e].Outer.bytes()
	s.Selected = map[string]bool{a: true, b: true}
	s.button("group")
	g := indexGraph(s.page())
	id := s.only()
	if !group(g.cells[id]) || g.cells[a].Parent != id || absRect(g.cells[a], g.cells) != (Rect{100, 100, 60, 40}) || absRect(g.cells[b], g.cells) != (Rect{200, 150, 60, 40}) {
		t.Fatal("group geometry")
	}
	if !bytes.Equal(old, g.cells[e].Outer.bytes()) {
		t.Fatal("edge changed")
	}
	s.button("ungroup")
	g = indexGraph(s.page())
	if g.cells[id] != nil || g.cells[a].Parent != "1" || g.cells[b].Rect != (Rect{200, 150, 60, 40}) || !bytes.Equal(old, g.cells[e].Outer.bytes()) {
		t.Fatal("ungroup loss")
	}
	s.button("undo")
	if !group(indexGraph(s.page()).cells[id]) {
		t.Fatal("undo ungroup")
	}
}
func TestLayerMalformedAncestryFailsClosed(t *testing.T) {
	s := officialLayers(t)
	g := indexGraph(s.page())
	g.cells["group"].Node.set("parent", "control")
	g = indexGraph(s.page())
	if g.editable("control") || g.visible["group"] {
		t.Fatal("cycle not blocked")
	}
}
func TestExistingGroupClickAndMove(t *testing.T) {
	s := officialLayers(t)
	before := s.graph().cells["control"].Rect
	q := s.screen(Pt{500, 130})
	s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y}, {Type: "move", X: q.X + 25, Y: q.Y + 20}, {Type: "up", Button: "left", X: q.X + 25, Y: q.Y + 20}})
	g := s.graph()
	if s.only() != "group" || g.cells["group"].Rect.X != 495 || g.cells["control"].Rect != before {
		t.Fatal("group move lost child geometry", s.Selected, g.cells["group"].Rect)
	}
	q = s.screen(Pt{525, 150})
	s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y, Modifiers: []string{"alt"}}, {Type: "up", Button: "left", X: q.X, Y: q.Y, Modifiers: []string{"alt"}}})
	if s.only() != "control" {
		t.Fatal("alt click child", s.Selected)
	}
}

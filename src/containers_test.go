package main

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func TestOfficialContainerTreeAndAppend(t *testing.T) {
	b, e := os.ReadFile("../tests/fixtures/official-containers-list.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "containers.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.selectPage(4)
	g := s.graph()
	if len(g.order) != 11 {
		t.Fatal("fixture")
	}
	var list, parent *Cell
	count := map[string]int{}
	for _, c := range g.order {
		if lane(c) {
			sh, ok := drawShape(c)
			if !ok || !containerID(sh) {
				t.Fatal(c.Style)
			}
			count[sh]++
			if sh == "list" {
				list = c
			} else if sh == "verticalContainer" {
				parent = c
			}
		}
	}
	if len(count) != 4 || !simpleList(g, list) || len(g.children[list.ID]) != 4 || len(g.children[parent.ID]) != 1 {
		t.Fatal(count)
	}
	r := absRect(g.children[parent.ID][0], g.cells)
	oldChild := g.children[parent.ID][0].Node.bytes()
	if r.X != parent.Rect.X+35 || r.Y != parent.Rect.Y+65 {
		t.Fatal(r)
	}
	id := parent.ID
	before := s.data()
	s.change(func() { parent.move(40, 20) })
	g = s.graph()
	after := absRect(g.children[id][0], g.cells)
	if after.X != r.X+40 || after.Y != r.Y+20 || !bytes.Equal(oldChild, g.children[id][0].Node.bytes()) {
		t.Fatal("parent translation", after)
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo")
	}
	s.history(true)
	g = s.graph()
	list = g.cells[list.ID]
	before = s.data()
	s.Selected = map[string]bool{list.ID: true}
	var row string
	s.change(func() { row = s.appendListAt(Pt{}, true) })
	g = s.graph()
	if row == "" || g.cells[row].Parent != list.ID || g.cells[row].Rect.Y != 150 || g.cells[list.ID].Rect.H != 180 {
		t.Fatal(row)
	}
	// Row geometry is managed by the stack. Keyboard and delete don't modify it.
	s.Selected = map[string]bool{row: true}
	q := s.data()
	if !s.canDelete() || allowGeometry(g, g.cells[row], "x") {
		t.Fatal("managed row protection")
	}
	s.input([]Event{{Type: "key", Key: "ArrowRight"}})
	if !bytes.Equal(q, s.data()) {
		t.Fatal("managed row moved")
	}
	ports := cellPorts(g.cells[row], absRect(g.cells[row], g.cells))
	if len(ports) != 2 || ports[0].Side != "e" || ports[1].Side != "w" {
		t.Fatal(ports)
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("append undo")
	}
	s.history(true)
	g = s.graph()
	list = g.cells[list.ID]
	updateStyle(list, "futureLayout", "keep")
	s.Selected = map[string]bool{list.ID: true}
	if s.appendListAt(Pt{}, true) != "" {
		t.Fatal("unknown list layout should refuse")
	}
	if canExport(s.page()) == nil {
		t.Fatal("unsupported image export")
	}
}

func TestContainerInsertLocalCoordinatesAndCollapse(t *testing.T) {
	s := newSession(1, "container.drawio", nil)
	_ = s.load(nil)
	id := s.addContainer("container", Rect{200, 200, 200, 200}, "")
	if id == "" {
		t.Fatal("new container")
	}
	s.placePalette("rect", Pt{300, 300}, false)
	g := s.graph()
	c := g.cells[s.only()]
	if c == nil || c.Parent != id || !containsRect(Rect{0, 0, 200, 200}, c.Rect) {
		t.Fatal("drop child", c)
	}
	r := absRect(c, g.cells)
	orig := c.Node.bytes()
	// Nested edge's free points and waypoints are parent-local. Move parent
	// without rewriting any child or route coordinates.
	eid := s.addFlex("flexArrow", Rect{10, 20, 50, 50})
	e := s.graph().cells[eid]
	e.Node.set("parent", id)
	g = s.graph()
	e = g.cells[eid]
	p := edgePath(e, g.cells)
	if p[0] != (Pt{210, 270}) || p[1] != (Pt{260, 220}) {
		t.Fatal(p)
	}
	edgeOriginal := e.Node.bytes()
	parent := g.cells[id]
	parent.move(30, 40)
	g = s.graph()
	p2 := edgePath(g.cells[eid], g.cells)
	if p2[0] != (Pt{240, 310}) || !bytes.Equal(edgeOriginal, g.cells[eid].Node.bytes()) {
		t.Fatal(p2)
	}
	q := absRect(g.cells[c.ID], g.cells)
	if math.Abs(q.X-r.X-30) > .001 || !bytes.Equal(orig, g.cells[c.ID].Node.bytes()) {
		t.Fatal(q)
	}
	parent = g.cells[id]
	parent.Node.set("collapsed", "1")
	g = s.graph()
	if g.visible[c.ID] || g.visible[eid] || g.editable(c.ID) || !g.visible[id] {
		t.Fatal("collapsed children visibility")
	}
	parent = g.cells[id]
	parent.Node.unset("collapsed")
	updateStyle(parent, "locked", "1")
	g = s.graph()
	r2 := absRect(g.cells[id], g.cells)
	if _, _, ok := s.dropLane(Rect{r2.X + 20, r2.Y + 20, 30, 30}); ok {
		t.Fatal("locked container drop")
	}
}
func TestNewListTemplate(t *testing.T) {
	s := newSession(1, "new-list.drawio", nil)
	_ = s.load(nil)
	id := s.addContainer("list", Rect{100, 100, 140, 120}, "")
	g := s.graph()
	if id == "" || !simpleList(g, g.cells[id]) || len(g.children[id]) != 3 {
		t.Fatal(id)
	}
	s.Selected = map[string]bool{id: true}
	if newID := s.appendListAt(Pt{}, true); newID == "" {
		t.Fatal("template append")
	}
	d, e := loadDiagram(s.data())
	if e != nil || len(cells(d.Pages[0])) != 5 {
		t.Fatal(e)
	}
}

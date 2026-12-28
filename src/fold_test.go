package main

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func loadFoldFixture(t *testing.T, name string) (*Session, map[string]string) {
	t.Helper()
	b, e := os.ReadFile("../tests/fixtures/" + name + ".drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, name, nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.selectPage(4)
	ids := map[string]string{}
	for _, c := range s.graph().order {
		if lane(c) {
			ids[c.Value] = c.ID
		}
	}
	if len(ids) != 4 {
		t.Fatal(ids)
	}
	return s, ids
}
func TestOfficialFoldBoundsMoveExpand(t *testing.T) {
	s, ids := loadFoldFixture(t, "official-folded-containers")
	target, _ := loadFoldFixture(t, "official-fold-moved-expanded")
	g := s.graph()
	for _, id := range ids {
		c := g.cells[id]
		a, r, ok := alternateBounds(c)
		if !ok || a == nil || !laneCollapsed(c) || !foldable(g, c) || r.W <= c.Rect.W && r.H <= c.Rect.H {
			t.Fatal(c, r, ok)
		}
		for _, ch := range g.children[id] {
			if g.visible[ch.ID] {
				t.Fatal("child visible")
			}
		}
	}
	id := ids["List"]
	list := g.cells[id]
	children := map[string][]byte{}
	for _, ch := range g.children[id] {
		children[ch.ID] = ch.Node.bytes()
	}
	before := s.data()
	s.change(func() { list.move(70, 41) })
	s.change(func() {
		if !s.toggleFold(id) {
			t.Fatal("expand")
		}
	})
	g = s.graph()
	list = g.cells[id]
	want := target.graph().cells[id]
	if list.Rect != want.Rect || laneCollapsed(list) {
		t.Fatal(list.Rect, want.Rect)
	}
	_, alt, ok := alternateBounds(list)
	_, expected, _ := alternateBounds(want)
	if !ok || alt != expected {
		t.Fatal(alt, expected)
	}
	if !simpleList(g, list) {
		t.Fatal("list edit after expand")
	}
	for _, ch := range g.children[id] {
		if !g.visible[ch.ID] || !bytes.Equal(children[ch.ID], ch.Node.bytes()) {
			t.Fatal("child changed")
		}
	}
	expanded := s.data()
	s.history(false)
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo")
	}
	s.history(true)
	s.history(true)
	if !bytes.Equal(expanded, s.data()) {
		t.Fatal("redo")
	}
	if !s.toggleFold(id) {
		t.Fatal("refold")
	}
	g = s.graph()
	list = g.cells[id]
	if list.Rect != (Rect{528, 489, 54, 30}) {
		t.Fatal(list.Rect)
	}
	// Reopen preserves all geometries and hidden child state.
	d, e := loadDiagram(s.data())
	if e != nil {
		t.Fatal(e)
	}
	if !laneCollapsed(indexGraph(d.Pages[4]).cells[id]) {
		t.Fatal("reopen fold")
	}
}
func TestFoldProjectionPreservesRealLink(t *testing.T) {
	s, ids := loadFoldFixture(t, "official-fold-connected")
	g := s.graph()
	var edge *Cell
	for _, c := range g.order {
		if c.Edge {
			edge = c
		}
	}
	if edge == nil || !g.visible[edge.ID] || g.editable(edge.ID) || g.projected[edge.ID][0] != ids["List"] {
		t.Fatal("projection", g.projected)
	}
	original := edge.Node.bytes()
	p := edgeDisplayPath(edge, g)
	if len(p) < 2 || p[0] != (Pt{528, 504}) {
		t.Fatal("projected endpoint", p)
	}
	if !s.toggleFold(ids["List"]) {
		t.Fatal("expand")
	}
	g = s.graph()
	edge = g.cells[edge.ID]
	p2 := edgeDisplayPath(edge, g)
	if !g.visible[edge.ID] || !g.editable(edge.ID) || p2[0].Y <= p[0].Y || !bytes.Equal(original, edge.Node.bytes()) {
		t.Fatal("expanded route", p2)
	}
	// Explicitly hidden endpoint never projects; nonverified custom route
	// hides while folded, with original XML intact.
	if !s.toggleFold(ids["List"]) {
		t.Fatal("collapse again")
	}
	g = s.graph()
	row := g.cells[edge.Source]
	row.Node.set("visible", "0")
	g = s.graph()
	if g.visible[edge.ID] {
		t.Fatal("explicit hidden endpoint leaked")
	}
	row = g.cells[row.ID]
	row.Node.unset("visible")
	edge = g.cells[edge.ID]
	updateStyle(edge, "curved", "1")
	g = s.graph()
	if g.visible[edge.ID] || styleValue(g.cells[edge.ID].Style, "curved") != "1" {
		t.Fatal("unsupported route")
	}
}
func TestFirstFoldAndExactAlternateNumbers(t *testing.T) {
	s, ids := loadFoldFixture(t, "official-list-edited")
	g := s.graph()
	for _, id := range ids {
		c := g.cells[id]
		r := c.Rect
		if !s.toggleFold(id) {
			t.Fatal("first fold", id)
		}
		g = s.graph()
		c = g.cells[id]
		n, alt, ok := alternateBounds(c)
		if !ok || !laneCollapsed(c) || alt != r || c.Rect.X != r.X || c.Rect.Y != r.Y || n == nil {
			t.Fatal(c.Rect, alt, r)
		}
		n.set("future", "kept")
		if !s.toggleFold(id) {
			t.Fatal("expand")
		}
		g = s.graph()
		c = g.cells[id]
		if c.Rect != r || laneCollapsed(c) {
			t.Fatal(c.Rect, r)
		}
		n, _, _ = alternateBounds(c)
		if n.get("future") != "kept" {
			t.Fatal("unknown alternate attr")
		}
	}
	id := ids["Vertical Container"]
	c := g.cells[id]
	n, _, _ := alternateBounds(c)
	n.set("width", "137.12345")
	c.G.set("width", "200.98765")
	if !s.toggleFold(id) {
		t.Fatal("precise fold")
	}
	g = s.graph()
	c = g.cells[id]
	n, _, _ = alternateBounds(c)
	if c.G.get("width") != "137.12345" || n.get("width") != "200.98765" {
		t.Fatal("numeric lexical preservation")
	}
	if !s.toggleFold(id) {
		t.Fatal("precise expand")
	}
	g = s.graph()
	c = g.cells[id]
	n, _, _ = alternateBounds(c)
	n.set("width", "bad")
	before := s.data()
	if s.toggleFold(id) || !bytes.Equal(before, s.data()) {
		t.Fatal("malformed alternate")
	}
}
func TestFoldIconProtocolInputAndHiddenInternalLink(t *testing.T) {
	s, ids := loadFoldFixture(t, "official-fold-connected")
	s.LayoutW, s.LayoutH, s.Zoom, s.PanX, s.PanY = 1000, 700, .8, 70, -120
	g := s.graph()
	list := g.cells[ids["List"]]
	r := foldIcon(s.screenRect(absRect(list, g.cells)))
	q := Pt{r.X + r.W/2, r.Y + r.H/2}
	s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y}, {Type: "up", Button: "left", X: q.X, Y: q.Y}})
	g = s.graph()
	if laneCollapsed(g.cells[list.ID]) || len(s.Undo) != 1 {
		t.Fatal("click fold icon")
	}
	// Internal edge from one list row to another vanishes, not a self-loop.
	rows := g.children[list.ID]
	e := s.addEdge(rows[0].ID, rows[1].ID)
	if e == "" {
		t.Fatal("internal test edge")
	}
	if !s.toggleFold(list.ID) {
		t.Fatal("collapse")
	}
	g = s.graph()
	if g.visible[e] {
		t.Fatal("internal edge projected to self")
	}
	// External edge with hidden layer stays hidden; no false projection.
	for _, c := range g.order {
		if c.Edge && c.ID != e {
			g.cells[c.Parent].Node.set("visible", "0")
		}
	}
	g = s.graph()
	for _, c := range g.order {
		if c.Edge && g.visible[c.ID] {
			t.Fatal("hidden layer edge")
		}
	}
	if math.IsNaN(r.X) {
		t.Fatal("icon")
	}
}

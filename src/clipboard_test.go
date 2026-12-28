package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func openClipboardFixture(t *testing.T, name string) *Session {
	t.Helper()
	b, e := os.ReadFile("../tests/fixtures/" + name)
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "flow.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	return s
}
func TestOfficialCopyGeometryAndEndpointMapping(t *testing.T) {
	s := openClipboardFixture(t, "official-clipboard-subgraph.drawio")
	g := s.graph()
	var original, copied *Cell
	for _, c := range g.order {
		if c.Edge {
			if original == nil {
				original = c
			} else {
				copied = c
			}
		}
	}
	if original == nil || copied == nil {
		t.Fatal("fixture edge count")
	}
	if original.Source == copied.Source || original.Target == copied.Target || len(explicitWaypoints(original)) != len(explicitWaypoints(copied)) {
		t.Fatal("official mapping")
	}
	a, b := g.cells[original.Source], g.cells[copied.Source]
	dx, dy := b.Rect.X-a.Rect.X, b.Rect.Y-a.Rect.Y
	for i, p := range explicitWaypoints(original) {
		q := pointFrom(explicitWaypoints(copied)[i])
		v := pointFrom(p)
		if q != (Pt{v.X + dx, v.Y + dy}) {
			t.Fatal("official shared offset")
		}
	}
	s.Selected = map[string]bool{original.Source: true, original.Target: true}
	before := s.data()
	s.copyCells()
	if len(s.Clipboard) != 3 || s.Dirty() || !bytes.Equal(before, s.data()) {
		t.Fatal("copy must be pure", s.Message)
	}
	s.pasteCells()
	g = s.graph()
	if len(s.Selected) != 3 || !s.Dirty() {
		t.Fatal(s.Message)
	}
	for id := range s.Selected {
		c := g.cells[id]
		if c.Edge {
			if !s.Selected[c.Source] || !s.Selected[c.Target] || c.Style != original.Style {
				t.Fatal(c)
			}
			for i, p := range explicitWaypoints(c) {
				q := pointFrom(explicitWaypoints(original)[i])
				if pointFrom(p) != (Pt{q.X + 20, q.Y + 20}) {
					t.Fatal("route offset")
				}
			}
		}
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
}
func TestClipboardDailyEditingLoop(t *testing.T) {
	s := openClipboardFixture(t, "editing-loop-12.drawio")
	initial := s.data()
	second := s.Doc.Pages[1].Model.bytes()
	s.Selected = map[string]bool{"node-01": true, "node-02": true, "node-03": true}
	s.copyCells()
	if len(s.Clipboard) != 5 {
		t.Fatal(s.Message, len(s.Clipboard))
	}
	s.cutCells()
	if !bytes.Equal(initial, s.data()) {
		t.Fatal("cut dropped external edge")
	}
	s.pasteCells()
	g := s.graph()
	if len(s.Selected) != 5 {
		t.Fatal(s.Message, len(s.Selected))
	}
	var edge *Cell
	var src *Cell
	for id := range s.Selected {
		c := g.cells[id]
		if c.Edge {
			if !s.Selected[c.Source] || !s.Selected[c.Target] || c.Node.get("custom") != "preserve-route" {
				t.Fatal(c)
			}
			if len(explicitWaypoints(c)) > 0 {
				edge = c
			}
		} else if c.Value == "Start" {
			src = c
		}
	}
	if edge == nil || src == nil || pointFrom(explicitWaypoints(edge)[0]) != (Pt{206, 91}) || edge.G.get("x") != "0.2" || edge.G.get("y") != "8" {
		t.Fatal("route/relative label")
	}
	oldPoint := pointFrom(explicitWaypoints(edge)[0])
	oldPos := src.Rect
	s.input([]Event{{Type: "key", Key: "ArrowRight", Modifiers: []string{"shift"}}})
	g = s.graph()
	if pointFrom(explicitWaypoints(g.cells[edge.ID])[0]) != (Pt{oldPoint.X + 10, oldPoint.Y}) || g.cells[src.ID].Rect.X != oldPos.X+10 {
		t.Fatal("move did not preserve route")
	}
	moved := s.data()
	s.cutCells()
	if len(cells(s.page())) != 24 || len(s.Clipboard) != 5 {
		t.Fatal("isolated cut", s.Message, len(cells(s.page())))
	}
	cut := s.data()
	s.history(false)
	if !bytes.Equal(moved, s.data()) {
		t.Fatal("cut undo")
	}
	s.history(true)
	if !bytes.Equal(cut, s.data()) {
		t.Fatal("cut redo")
	}
	s.pasteCells()
	g = s.graph()
	if len(s.Selected) != 5 || len(cells(s.page())) != 29 {
		t.Fatal("paste cut", s.Message)
	}
	for id := range s.Selected {
		c := g.cells[id]
		if c.Edge && len(explicitWaypoints(c)) > 0 && pointFrom(explicitWaypoints(c)[0]) != (Pt{oldPoint.X + 10, oldPoint.Y}) {
			t.Fatal("cut paste should keep exactly the moved position")
		}
	}
	s.Selected = map[string]bool{"node-12": true}
	before := s.data()
	s.button("delete")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked external attachment was deleted")
	}
	s.cutCells()
	if !bytes.Equal(before, s.data()) {
		t.Fatal("protected cut")
	}
	s.Layer = "locked-layer"
	s.pasteCells()
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked layer paste")
	}
	s.Layer = "base-layer"
	s.Selected = map[string]bool{"edge-03": true}
	s.button("delete")
	if cellMap(s.page())["edge-03"] != nil {
		t.Fatal("connector deletion")
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("delete undo")
	}
	s.history(true)
	if cellMap(s.page())["edge-03"] != nil {
		t.Fatal("delete redo")
	}
	if !bytes.Equal(second, s.Doc.Pages[1].Model.bytes()) {
		t.Fatal("other page mutated")
	}
	model, _, e := s.saveBytes("flow.drawio")
	if e != nil {
		t.Fatal(e)
	}
	r := newSession(2, "flow.drawio", nil)
	if e = r.load(model); e != nil || !bytes.Equal(model, r.data()) {
		t.Fatal(e)
	}
}
func TestClipboardRefusesOpaqueReferencesAndComplexSelections(t *testing.T) {
	s := openClipboardFixture(t, "editing-loop-12.drawio")
	s.Selected = map[string]bool{"node-01": true, "node-02": true}
	c := s.graph().cells["node-02"]
	c.Node.set("futureRef", "node-01")
	s.copyCells()
	if len(s.Clipboard) != 0 || !strings.Contains(s.Message, "references") {
		t.Fatal(s.Message)
	}
	c.Node.unset("futureRef")
	s.Selected = map[string]bool{"edge-00": true}
	s.copyCells()
	if len(s.Clipboard) != 0 {
		t.Fatal("external edge copied")
	}
	s.Selected = map[string]bool{"node-01": true, "node-02": true}
	s.button("group")
	s.copyCells()
	if len(s.Clipboard) != 0 {
		t.Fatal("unsafe group copied")
	}
}

func TestClipboardLockedInternalEdgeAndNumericIDs(t *testing.T) {
	s := newSession(1, "numeric.drawio", nil)
	b := []byte(`<mxGraphModel><root><mxCell id="root"/><mxCell id="layer" parent="root"/><mxCell id="2" parent="layer" vertex="1" style="rounded=0;strokeWidth=2;" value="2"><mxGeometry x="2" y="4.123456" width="100" height="50" as="geometry"/></mxCell><mxCell id="3" parent="layer" vertex="1" style="rounded=0;html=1;"><mxGeometry x="150" y="40" width="100" height="50" as="geometry"/></mxCell><mxCell id="4" parent="layer" edge="1" source="2" target="3" style="edgeStyle=orthogonalEdgeStyle;rounded=0;"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="125.123456" y="35.567891"/></Array></mxGeometry></mxCell></root></mxGraphModel>`)
	if e := s.load(b); e != nil {
		t.Fatal(e)
	}
	s.Selected = map[string]bool{"2": true, "3": true}
	updateStyle(s.graph().cells["4"], "locked", "1")
	before := s.data()
	s.copyCells()
	if len(s.Clipboard) != 0 {
		t.Fatal("locked internal edge copied")
	}
	s.cutCells()
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked internal edge cut")
	}
	updateStyle(s.graph().cells["4"], "locked", "0")
	s.copyCells()
	if len(s.Clipboard) != 3 {
		t.Fatal("legacy numeric IDs", s.Message)
	}
	s.pasteCells()
	if len(s.Selected) != 3 {
		t.Fatal(s.Message)
	}
	for id := range s.Selected {
		c := s.graph().cells[id]
		if c.Edge {
			if !s.Selected[c.Source] || !s.Selected[c.Target] {
				t.Fatal(c)
			}
			p := explicitWaypoints(c)[0]
			if p.get("x") != "145.123456" || p.get("y") != "55.567891" {
				t.Fatal("precision lost", p.Attr)
			}
		}
	}
}

func TestClipboardDragSubgraphMovesWaypointsAndCanUndo(t *testing.T) {
	s := openClipboardFixture(t, "editing-loop-12.drawio")
	s.LayoutW, s.LayoutH = 1400, 900
	s.Zoom = 1
	s.PanX = 250
	s.PanY = 100
	s.InitialView = true
	s.Selected = map[string]bool{"node-01": true, "node-02": true}
	s.copyCells()
	s.pasteCells()
	g := s.graph()
	var src, edge *Cell
	for id := range s.Selected {
		c := g.cells[id]
		if c.Edge {
			edge = c
		} else if c.Value == "Start" {
			src = c
		}
	}
	if src == nil || edge == nil {
		t.Fatal(s.Message)
	}
	before := s.data()
	start := Pt{src.Rect.X + 48, src.Rect.Y + 21}
	old := pointFrom(explicitWaypoints(edge)[0])
	dragWorld(s, start, Pt{start.X + 30, start.Y + 50})
	p := pointFrom(explicitWaypoints(s.graph().cells[edge.ID])[0])
	if p != (Pt{old.X + 30, old.Y + 50}) {
		t.Fatal("drag waypoint", p)
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("drag undo")
	}
}
func TestClipboardCutProtectsRetainedUnknownReference(t *testing.T) {
	s := openClipboardFixture(t, "editing-loop-12.drawio")
	// Create an isolated direct vertex, then an unrelated metadata reference
	// in a second page. The clipboard must not make that reference dangling.
	id := s.addVertex("rect", "Standalone", Rect{50, 450, 100, 50})
	s.Doc.Pages[1].Model.set("futureNodeRef", id)
	s.Selected = map[string]bool{id: true}
	before := s.data()
	s.cutCells()
	if !bytes.Equal(before, s.data()) || !strings.Contains(s.Message, "reference") {
		t.Fatal(s.Message)
	}
}

package main

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func loadOfficialList(t *testing.T, file string) (*Session, *Cell, map[string]string) {
	t.Helper()
	b, e := os.ReadFile("../tests/fixtures/" + file)
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, file, nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.selectPage(4)
	g := s.graph()
	var list *Cell
	labels := map[string]string{}
	for _, c := range g.order {
		if listLane(c) {
			list = c
		}
		if listRow(g, c) {
			labels[c.Value] = c.ID
		}
	}
	if !simpleList(g, list) {
		t.Fatal("official stack should be supported", file)
	}
	return s, list, labels
}
func TestOfficialListOperationsMatchRealXML(t *testing.T) {
	s, p, ids := loadOfficialList(t, "official-containers-list.drawio")
	ref, want, labels := loadOfficialList(t, "official-list-edited.drawio")
	rg := ref.graph()
	orig := s.data()
	// Same independent operations actually performed in the original editor.
	s.change(func() {
		if !s.reorderListRow(ids["Item 1"], 2) {
			t.Fatal("reorder")
		}
	})
	s.change(func() {
		if !s.resizeListRow(ids["Item 1"], "height", 55) {
			t.Fatal("height")
		}
	})
	s.change(func() {
		if !s.deleteListRow(ids["Item 2"]) {
			t.Fatal("delete")
		}
	})
	s.change(func() {
		if !s.resizeListRow(ids["Item 1"], "width", 190) {
			t.Fatal("width")
		}
	})
	g := s.graph()
	c := g.cells[p.ID]
	if c.Rect != want.Rect || len(g.children[p.ID]) != 3 {
		t.Fatal(c.Rect, want.Rect)
	}
	for i, row := range g.children[p.ID] {
		r := rg.children[want.ID][i]
		if row.ID != r.ID || ids[row.Value] != labels[row.Value] || row.Rect != r.Rect || row.Style != r.Style || row.Parent != r.Parent {
			t.Fatal(i, row, r)
		}
	}
	if g.cells[ids["Item 2"]] != nil || !simpleList(g, c) {
		t.Fatal("delete or resize")
	}
	after := s.data()
	for i := 0; i < 4; i++ {
		s.history(false)
	}
	if !bytes.Equal(orig, s.data()) {
		t.Fatal("whole undo")
	}
	for i := 0; i < 4; i++ {
		s.history(true)
	}
	if !bytes.Equal(after, s.data()) {
		t.Fatal("whole redo")
	}
	reopen, e := loadDiagram(after)
	if e != nil || len(cells(reopen.Pages[4])) != 10 {
		t.Fatal(e)
	}
	s.Selected = map[string]bool{p.ID: true}
	if id := s.appendListAt(Pt{}, true); id == "" || s.graph().cells[id].Rect.Y != 145 {
		t.Fatal("append after unequal heights", id)
	}
}
func TestListIdentityRouteAndProtection(t *testing.T) {
	s, p, ids := loadOfficialList(t, "official-containers-list.drawio")
	row := s.graph().cells[ids["Item 1"]]
	updateStyle(row, "futureCustom", "unchanged")
	// Attach a direct edge and snapshot its complete original XML.
	target := ""
	for _, c := range s.graph().order {
		if c.Value == "Vertical Container" {
			target = c.ID
		}
	}
	eid := s.addEdge(row.ID, target)
	if eid == "" {
		t.Fatal("attach")
	}
	g := s.graph()
	edge := g.cells[eid]
	beforeEdge := edge.Node.bytes()
	oldPath := edgePath(edge, g.cells)
	if !s.reorderListRow(row.ID, 2) || !s.resizeListRow(row.ID, "height", 60) || !s.resizeListRow(row.ID, "width", 200) {
		t.Fatal("edit linked row")
	}
	g = s.graph()
	edge = g.cells[eid]
	if !bytes.Equal(beforeEdge, edge.Node.bytes()) || edge.Source != row.ID || styleValue(g.cells[row.ID].Style, "futureCustom") != "unchanged" {
		t.Fatal("row/connector identity")
	}
	if newPath := edgePath(edge, g.cells); math.Abs(newPath[0].Y-oldPath[0].Y) < 1 {
		t.Fatal("anchor failed to follow")
	}
	if s.deleteListRow(row.ID) {
		t.Fatal("linked deletion")
	}
	other := g.cells[ids["Item 2"]]
	updateStyle(g.cells[ids["Item 3"]], "unknownReference", other.ID)
	if s.deleteListRow(other.ID) {
		t.Fatal("unknown reference deletion")
	}
	g = s.graph()
	updateStyle(g.cells[p.ID], "unknownLayout", "unverified")
	before := s.data()
	if s.reorderListRow(row.ID, 0) || s.resizeListRow(row.ID, "width", 150) || !bytes.Equal(before, s.data()) {
		t.Fatal("unsafe layout mutated")
	}
}
func TestListDragResizeAndCancel(t *testing.T) {
	s, p, ids := loadOfficialList(t, "official-containers-list.drawio")
	s.LayoutW, s.LayoutH, s.Zoom, s.PanX, s.PanY = 1200, 900, .9, 50, -100
	r := absRect(s.graph().cells[ids["Item 1"]], s.graph().cells)
	a := s.screen(Pt{r.X + r.W/2, r.Y + r.H/2})
	b := s.screen(Pt{r.X + r.W/2, r.Y + r.H/2 + 65})
	before := s.data()
	s.input([]Event{{Type: "down", Button: "left", X: a.X, Y: a.Y}, {Type: "move", X: b.X, Y: b.Y}, {Type: "up", Button: "left", X: b.X, Y: b.Y}})
	g := s.graph()
	row := g.cells[ids["Item 1"]]
	if row.Rect.Y != 90 || len(s.Undo) != 1 {
		t.Fatal("drag reorder", row.Rect)
	}
	rr := s.screenRect(absRect(row, g.cells))
	h := rowHandles(rr)[0].At
	q := Pt{h.X, h.Y + 18}
	s.input([]Event{{Type: "down", Button: "left", X: h.X, Y: h.Y}, {Type: "move", X: q.X, Y: q.Y}, {Type: "up", Button: "left", X: q.X, Y: q.Y}})
	g = s.graph()
	if g.cells[row.ID].Rect.H != 50 || g.cells[p.ID].Rect.H != 170 {
		t.Fatal("drag resize", g.cells[row.ID].Rect)
	}
	after := s.data()
	rr = s.screenRect(absRect(g.cells[row.ID], g.cells))
	h = rowHandles(rr)[1].At
	s.input([]Event{{Type: "down", Button: "left", X: h.X, Y: h.Y}, {Type: "move", X: h.X + 20, Y: h.Y}, {Type: "cancel"}})
	if !bytes.Equal(after, s.data()) {
		t.Fatal("cancel")
	}
	s.history(false)
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo")
	}
}

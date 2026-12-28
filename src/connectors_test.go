package main

import (
	"bytes"
	"os"
	"testing"
)

func officialConnectors(t *testing.T) *Session {
	t.Helper()
	b, e := os.ReadFile("../tests/fixtures/official-endpoint-segment.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "connectors.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 1500, 1000
	s.Zoom = 1
	s.PanX = 250
	s.PanY = 100
	s.InitialView = true
	s.Grid = false
	s.Selected = map[string]bool{"cross": true}
	return s
}
func dragWorld(s *Session, a, b Pt) {
	a, b = s.screen(a), s.screen(b)
	s.input([]Event{{Type: "down", Button: "left", X: a.X, Y: a.Y}, {Type: "move", X: b.X, Y: b.Y}, {Type: "up", Button: "left", X: b.X, Y: b.Y}})
}
func TestOfficialConnectorDetachedEndpointAndReconnect(t *testing.T) {
	s := officialConnectors(t)
	g := s.graph()
	c := g.cells["cross"]
	if c.Target != "" || c.Source != "fifo" || c.Parent != "signals" || pointFrom(pointAttr(c, "targetPoint")) != (Pt{580, 520}) {
		t.Fatal("official free endpoint fixture")
	}
	if len(explicitWaypoints(c)) != 5 || styleValue(c.Style, "endArrow") != "classic" {
		t.Fatal("fixture metadata")
	}
	initial := s.data()
	dragWorld(s, Pt{580, 520}, Pt{520, 140})
	g = s.graph()
	c = g.cells["cross"]
	if c.Target != "control" || c.Source != "fifo" || pointAttr(c, "targetPoint") != nil || c.Parent != "signals" || len(explicitWaypoints(c)) != 5 || c.Value != "request" {
		t.Fatal("failed reconnect", c)
	}
	s.button("undo")
	if !bytes.Equal(initial, s.data()) {
		t.Fatal("endpoint undo")
	}
	s.button("redo")
	s.Selected = map[string]bool{"cross": true}
	g = s.graph()
	c = g.cells["cross"]
	path := edgePath(c, g.cells)
	dragWorld(s, path[len(path)-1], Pt{680, 600})
	g = s.graph()
	c = g.cells["cross"]
	if c.Target != "" || c.Node.get("target") != "" || pointFrom(pointAttr(c, "targetPoint")) != (Pt{680, 600}) || styleValue(c.Style, "entryX") != "" || c.Source != "fifo" {
		t.Fatal("detach", c)
	}
}
func TestOfficialSegmentShiftFixedTerminals(t *testing.T) {
	s := officialConnectors(t)
	g := s.graph()
	c := g.cells["cross"]
	p := edgePath(c, g.cells)
	before := s.data()
	// Last long horizontal segment between explicit (325,580),(580,580).
	dragWorld(s, Pt{452.5, 580}, Pt{452.5, 640})
	g = s.graph()
	c = g.cells["cross"]
	after := edgePath(c, g.cells)
	if c.Source != "fifo" || c.Target != "" || p[0] != after[0] || p[len(p)-1] != after[len(after)-1] {
		t.Fatal("segment moved terminal", p, after)
	}
	found := false
	for i := 1; i < len(after); i++ {
		if after[i].Y == 640 && after[i-1].Y == 640 && after[i] != after[i-1] {
			found = true
		}
	}
	if !found || bytes.Equal(before, s.data()) {
		t.Fatal("segment not shifted", after)
	}
	s.button("undo")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("segment undo")
	}
	// Lock owner; no control drag or marker edits may mutate it.
	updateStyle(s.graph().cells["signals"], "locked", "1")
	before = s.data()
	s.Selected = map[string]bool{"cross": true}
	dragWorld(s, Pt{452.5, 580}, Pt{452.5, 640})
	s.button("marker:endArrow:diamond")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked connector changed")
	}
}
func TestNativeArrowStylesAndExport(t *testing.T) {
	s := newSession(1, "arrow.drawio", nil)
	_ = s.load(nil)
	a := s.addVertex("rect", "A", Rect{100, 100, 60, 40})
	b := s.addVertex("rect", "B", Rect{300, 100, 60, 40})
	e := s.addEdge(a, b)
	s.Selected = map[string]bool{e: true}
	s.button("marker:startArrow:open")
	s.button("marker:endArrow:diamond")
	c := s.single()
	if styleValue(c.Style, "startArrow") != "open" || styleValue(c.Style, "endArrow") != "diamond" {
		t.Fatal("marker settings")
	}
	if e := canExport(s.page()); e != nil {
		t.Fatal(e)
	}
	svg, _, err := s.saveBytes("arrow.drawio.svg")
	if err != nil || !bytes.Contains(svg, []byte("<polygon")) || !bytes.Contains(svg, []byte("<polyline")) {
		t.Fatal("SVG marker export", err)
	}
	g := s.graph()
	path := edgePath(c, g.cells)
	m := edgeMarker(path, styleMap(c.Style), false, 1)
	if len(m.points) != 4 || !m.closed || !m.fill {
		t.Fatal("diamond marker", m)
	}
	m = edgeMarker(path, styleMap(c.Style), true, 1)
	if len(m.points) != 3 || m.closed || m.fill {
		t.Fatal("open marker", m)
	}
}

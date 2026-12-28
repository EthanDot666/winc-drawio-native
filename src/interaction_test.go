package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"testing"
)

func eventClick(x, y float64) []Event {
	return []Event{{Type: "down", Button: "left", X: x, Y: y}, {Type: "up", Button: "left", X: x, Y: y}}
}
func eventDrag(a, b Pt) []Event {
	return []Event{{Type: "down", Button: "left", X: a.X, Y: a.Y}, {Type: "move", X: b.X, Y: b.Y}, {Type: "up", Button: "left", X: b.X, Y: b.Y}}
}
func TestOfficialEditorGeneratedFixture(t *testing.T) {
	raw, e := os.ReadFile("../tests/fixtures/official-editor-connector.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "official.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	m := cellMap(s.page())
	var edge *Cell
	for _, c := range m {
		if c.Edge {
			edge = c
		}
	}
	if len(m) != 3 || edge == nil || m[edge.Source].Value != "Start" || m[edge.Target].Value != "Valid?" {
		t.Fatal("official fixture structure")
	}
	path := edgePath(edge, m)
	expected := []Pt{{280, 260}, {440, 260}, {440, 300}, {510, 300}}
	if len(path) != len(expected) {
		t.Fatal(path)
	}
	for i, q := range path {
		if q != expected[i] {
			t.Fatalf("anchor/waypoint mismatch %v want %v", path, expected)
		}
	}
	s.LayoutW, s.LayoutH, s.Zoom, s.PanX, s.PanY = 1280, 800, 1, 0, 0
	s.InitialView = true
	s.Selected = map[string]bool{edge.ID: true}
	// Drag the first explicit waypoint in a way that leaves all other XML intact.
	s.input(eventDrag(path[1], Pt{460, 250}))
	now := cellMap(s.page())[edge.ID]
	points := explicitWaypoints(now)
	if !s.Dirty() || pointFrom(points[0]) != (Pt{460, 250}) || pointFrom(points[1]) != (Pt{440, 300}) {
		t.Fatal("waypoint edit failed")
	}
	for i, path := 1, edgePath(now, cellMap(s.page())); i < len(path); i++ {
		if path[i].X != path[i-1].X && path[i].Y != path[i-1].Y {
			t.Fatal("edited route contains diagonal", path)
		}
	}
	if now.Style != edge.Style || now.Source != edge.Source || now.Target != edge.Target {
		t.Fatal("edge metadata damaged")
	}
	out, _, e := s.saveBytes("official.drawio")
	if e != nil {
		t.Fatal(e)
	}
	reopen, e := loadDiagram(out)
	if e != nil || pointFrom(explicitWaypoints(cellMap(reopen.Pages[0])[edge.ID])[0]) != (Pt{460, 250}) {
		t.Fatal("save/reload failed", e)
	}
	s.history(false)
	if s.Dirty() {
		t.Fatal("undo failed")
	}
}
func testSession(t *testing.T) *Session {
	s := newSession(1, "blank.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH, s.Zoom, s.PanX, s.PanY = 1280, 800, 1, 0, 0
	s.InitialView = true
	return s
}
func TestEightWayResize(t *testing.T) {
	for _, h := range resizeHandles(Rect{300, 200, 120, 80}) {
		s := testSession(t)
		id := s.page().addVertex("rect", "", Rect{300, 200, 120, 80})
		s.Saved = s.data()
		s.SavedHash = sha256.Sum256(s.Saved)
		s.CurrentHash = s.SavedHash
		s.Selected = map[string]bool{id: true}
		s.input(eventDrag(h.At, Pt{h.At.X + 20, h.At.Y + 10}))
		c := cellMap(s.page())[id]
		want := resized(Rect{300, 200, 120, 80}, h.Name, 20, 10)
		if c.Rect != want {
			t.Fatalf("%s got %+v want %+v", h.Name, c.Rect, want)
		}
		s.history(false)
		if s.Dirty() {
			t.Fatal("resize undo dirty")
		}
	}
}
func TestNativeQuickLinkAnchorsAndSave(t *testing.T) {
	s := testSession(t)
	a := s.page().addVertex("rect", "A", Rect{300, 200, 120, 60})
	b := s.page().addVertex("diamond", "B", Rect{640, 310, 80, 80})
	s.Selected = map[string]bool{a: true}
	s.input(eventDrag(Pt{436, 230}, Pt{642, 350}))
	var c *Cell
	for _, k := range cells(s.page()) {
		if k.Edge {
			c = k
		}
	}
	if c == nil || c.Source != a || c.Target != b {
		t.Fatal("quick link missing")
	}
	st := styleMap(c.Style)
	if st["exitX"] != "1" || st["exitY"] != "0.5" || st["entryX"] != "0" || st["entryY"] != "0.5" {
		t.Fatal(st)
	}
	m := cellMap(s.page())
	path := edgePath(c, m)
	if path[0] != (Pt{420, 230}) || path[len(path)-1] != (Pt{640, 350}) {
		t.Fatal(path)
	}
	for i := 1; i < len(path); i++ {
		if path[i].X != path[i-1].X && path[i].Y != path[i-1].Y {
			t.Fatal("non-orthogonal route", path)
		}
	}
	for _, ext := range []string{".drawio", ".drawio.svg", ".drawio.png"} {
		data, model, e := s.saveBytes("copy" + ext)
		if e != nil {
			t.Fatal(ext, e)
		}
		got, e := extractModel(data)
		if e != nil || !bytes.Equal(got, model) {
			t.Fatal(ext, e)
		}
	}
}
func TestPaletteClickInserts(t *testing.T) {
	s := testSession(t)
	for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
		if b.ID == "shape:rect" {
			s.input(eventClick(b.R.X+b.R.W/2, b.R.Y+b.R.H/2))
			break
		}
	}
	if len(cells(s.page())) != 1 || s.single() == nil || !s.Dirty() || s.Tool != "select" {
		t.Fatal("click-insert failed")
	}
}

func TestSharedFrameBuffer(t *testing.T) {
	s := testSession(t)
	first := renderFrameInto(s, 1280, 800, 1, nil)
	id := s.page().addVertex("rect", "A", Rect{300, 200, 120, 60})
	s.Selected = map[string]bool{id: true}
	next := renderFrameInto(s, 1280, 800, 1, first)
	if first != next {
		t.Fatal("same-size raster not reused")
	}
	smaller := renderFrameInto(s, 1000, 700, 1, next)
	if smaller == next || smaller.Bounds().Dx() != 1000 {
		t.Fatal("wrong raster size")
	}
}

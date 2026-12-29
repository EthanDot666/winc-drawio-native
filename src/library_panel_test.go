package main

import (
	"bytes"
	"strings"
	"testing"
)

func librarySession(t *testing.T) *Session {
	t.Helper()
	s := newSession(1, "library.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 1000, 700
	s.Scratch = &scratchStore{}
	s.initView()
	return s
}
func libraryButton(t *testing.T, s *Session, id string) Button {
	t.Helper()
	for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
		if b.ID == id {
			return b
		}
	}
	t.Fatalf("missing control %s", id)
	return Button{}
}
func TestLibraryCategoriesAndVisibleRows(t *testing.T) {
	s := librarySession(t)
	for i, cat := range libraryCategories {
		if i < 3 {
			libraryButton(t, s, "library:"+cat)
		}
	}
	r := libraryButton(t, s, "shape:rect")
	if r.R.Y != 194 {
		t.Fatal("General row position", r.R)
	}
	for _, e := range newLibraryEntries {
		found := false
		for _, id := range categoryShapes(e.Category) {
			if id == e.ID {
				found = true
			}
		}
		if !found {
			t.Fatal(e.ID)
		}
	}
	s.toggleLibrary("General")
	s.toggleLibrary("Advanced")
	libraryButton(t, s, "shape:doubleRect")
	s.toggleLibrary("Advanced")
	s.toggleLibrary("Basic")
	libraryButton(t, s, "shape:pentagon")
	s.toggleLibrary("Basic")
	s.toggleLibrary("Arrows")
	libraryButton(t, s, "shape:arrowRight")
	s.toggleLibrary("Arrows")
	s.toggleLibrary("Flowchart")
	s.ShapeScroll = 0
	for i := 0; i < 100; i++ {
		s.scrollShapes(1)
	}
	for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
		if strings.HasPrefix(b.ID, "shape:") && (b.R.Y < 110 || b.R.Y+b.R.H > s.LayoutH-footerH-36) {
			t.Fatal("offscreen library item", b)
		}
	}
	s.ShapeSearch = "高级 双"
	s.ShapeScroll = 0
	found := false
	for _, id := range s.catalog() {
		if id == "doubleRect" {
			found = true
		}
	}
	if !found {
		t.Fatal("category bilingual search")
	}
	s.ShapeSearch = "Flowchart Terminator"
	if a := s.catalog(); len(a) != 1 || a[0] != "flowTerminator" {
		t.Fatal(a)
	}
	s.LayoutW, s.LayoutH = 490, 340
	s.HideFormat = true
	for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
		if b.R.X < 0 || b.R.Y < 0 || b.R.X+b.R.W > s.LayoutW+.01 || b.R.Y+b.R.H > s.LayoutH+.01 {
			t.Fatal("narrow control exceeds frame", b)
		}
	}
}
func TestInDiagramStylesAreDeduplicatedLocalAndNoLabels(t *testing.T) {
	s := librarySession(t)
	p := s.page()
	a := p.addVertex("rect", "SYNTHETIC SECRET A", Rect{20, 20, 100, 60})
	b := p.addVertex("rect", "SYNTHETIC SECRET B", Rect{200, 20, 100, 60})
	c := p.addVertex("ellipse", "hidden secret", Rect{200, 200, 100, 60})
	m := cellMap(p)
	m[c].Node.set("visible", "0")
	d := p.addVertex("diamond", "private unsupported", Rect{400, 20, 100, 60})
	updateStyle(cellMap(p)[d], "image", "https://example.invalid/private")
	p.addEdge(a, b)
	g := s.usedStyles()
	if len(g) != 2 {
		t.Fatalf("want unique rectangle and connector only: %#v", g)
	}
	for _, u := range g {
		if strings.Contains(u.Style, "secret") || strings.Contains(u.Style, "private") || strings.Contains(u.Style, "https:") {
			t.Fatal("private value reused")
		}
	}
	s.Saved = s.data()
	s.CurrentHash = s.SavedHash // actual history will compare data snapshots
	before := s.data()
	s.insertUsedStyle(0, Pt{440, 220})
	newCell := s.single()
	if newCell == nil || newCell.Value != "" || newCell.Style != g[0].Style || newCell.ID == a || newCell.ID == b {
		t.Fatal("style instance mismatch")
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo changed original")
	}
	s.insertUsedStyle(1, Pt{420, 80})
	ed := s.single()
	if ed == nil || !ed.Edge || ed.Value != "" || ed.Source != "" || ed.Target != "" || len(edgePath(ed, cellMap(p))) < 2 {
		t.Fatalf("connector template invalid %v", ed)
	}
}
func TestScratchpadDragCaptureIsNotDocumentEdit(t *testing.T) {
	s := librarySession(t)
	s.toggleLibrary("Scratchpad")
	id := s.page().addVertex("rect", "synthetic", Rect{50, 80, 100, 60})
	s.fit()
	s.Selected = map[string]bool{id: true}
	before := s.data()
	ver := s.Version
	pt := s.screen(Pt{100, 110})
	b := libraryButton(t, s, "library:Scratchpad")
	q := Pt{b.R.X + b.R.W/2, b.R.Y + b.R.H/2}
	s.input(eventDrag(pt, q))
	if len(s.Scratch.Entries) != 1 || !bytes.Equal(before, s.data()) || s.Version != ver {
		t.Fatalf("drag must capture not move: entries=%d version=%d message=%s", len(s.Scratch.Entries), s.Version, s.Message)
	}
	b = libraryButton(t, s, "scratch:0")
	q = Pt{b.R.X + b.R.W/2, b.R.Y + b.R.H/2}
	s.input(eventDrag(q, Pt{600, 350}))
	if len(cells(s.page())) != 2 || s.Version == ver {
		t.Fatal("drag reusable subgraph failed", s.Message)
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo insertion")
	}
}

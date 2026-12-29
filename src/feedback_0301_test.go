package main

import (
	"bytes"
	"image"
	"os"
	"strings"
	"testing"
)

func TestArrangeTabWithoutSelectionHasNoMutation(t *testing.T) {
	s := librarySession(t)
	s.LayoutW = 1698
	s.LayoutH = 1050
	before := s.data()
	v := s.Version
	b := libraryButton(t, s, "tab:arrange")
	s.input(eventClick(b.R.X+b.R.W/2, b.R.Y+b.R.H/2))
	if s.PropertyTab != "arrange" || !libraryButton(t, s, "tab:arrange").Active {
		t.Fatal("Arrange selection not active")
	}
	for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
		if b.ID == "grid" && b.R.Y > toolbarH || strings.HasPrefix(b.ID, "geometry:") {
			t.Fatal("unexpected inspector content", b)
		}
	}
	if !bytes.Equal(before, s.data()) || s.Version != v {
		t.Fatal("choosing tab edited source")
	}
	id := s.page().addVertex("rect", "", Rect{50, 60, 100, 80})
	s.fit()
	q := s.screen(Pt{100, 100})
	s.input(eventClick(q.X, q.Y))
	if !s.Selected[id] || !libraryButton(t, s, "tab:arrange").Active {
		t.Fatal("selection lost Arrange tab")
	}
	libraryButton(t, s, "geometry:x")
}
func TestGeometricChromeIconsDoNotUseFont(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 2} {
		im := image.NewNRGBA(image.Rect(0, 0, 120, 100))
		p := newPainter(im, scale)
		disclosureIcon(p, 10, 10, false, ink)
		disclosureIcon(p, 25, 10, true, ink)
		if bytes.Count(im.Pix, []byte{ink.R, ink.G, ink.B, ink.A}) < 3 {
			t.Fatal("disclosure not painted", scale)
		}
		for i, id := range []string{"scratchAdd", "scratchEdit", "scratchRename:0", "scratchUp:0", "scratchDown:0", "scratchDelete:0", "shapeClear"} {
			old := append([]byte(nil), im.Pix...)
			if !libraryActionIcon(p, Button{ID: id, R: Rect{float64(i%4)*14 + 1, 25 + float64(i/4)*15, 14, 14}}, ink) || bytes.Equal(im.Pix, old) {
				t.Fatal("icon absent", id, scale)
			}
		}
	}
}
func TestCommonRealStyleReuseAndPageRefresh(t *testing.T) {
	raw, e := os.ReadFile("../tests/qualification/common-reuse.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "common.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	before := s.data()
	s.LayoutW = 1698
	s.LayoutH = 1050
	got := s.usedStyles()
	if len(got) != 6 {
		t.Fatalf("expected six safe distinct templates: %#v", got)
	}
	shapes := map[string]int{}
	var rect, edge int
	for i, u := range got {
		shapes[u.Shape]++
		if strings.Contains(u.Style, "Synthetic") || strings.Contains(u.Style, "https://") || strings.Contains(u.Style, "exitX") || strings.Contains(u.Style, "entryX") {
			t.Fatal("copied label/resource/anchor", u)
		}
		if strings.Contains(u.Style, "fontFamily=Helvetica") {
			rect = i
		}
		if u.Edge {
			edge = i
		}
	}
	if shapes["rect"] != 2 || shapes["round"] != 1 || shapes["text"] != 1 || shapes["connect"] != 1 || shapes["ellipse"] != 1 {
		t.Fatal(shapes)
	}
	s.insertUsedStyle(rect, Pt{300, 400})
	c := s.single()
	if c == nil || c.Value != "" || c.Rect.W != 100 || c.Rect.H != 60 || c.Style != got[rect].Style {
		t.Fatal("rectangle reuse failed", c)
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("reuse undo changed source")
	}
	s.insertUsedStyle(edge, Pt{350, 400})
	c = s.single()
	if c == nil || !c.Edge || c.Source != "" || c.Target != "" || c.Value != "" || !strings.Contains(c.Style, "jettySize=auto") {
		t.Fatal("edge reuse failed", c)
	}
	s.history(false)
	s.uiAction("page:1")
	got = s.usedStyles()
	if len(got) != 1 || got[0].Shape != "diamond" {
		t.Fatal("page change stale", got)
	}
	s.change(func() { s.page().addVertex("ellipse", "", Rect{30, 40, 50, 60}) })
	if len(s.usedStyles()) != 2 {
		t.Fatal("did not refresh after edit")
	}
	s.history(false)
	if len(s.usedStyles()) != 1 {
		t.Fatal("did not refresh after undo")
	}
	s.uiAction("page:0")
	if len(s.usedStyles()) != 6 {
		t.Fatal("did not refresh when returning")
	}
	if !bytes.Equal(before, s.data()) {
		t.Fatal("view/source changed")
	}
	s.ReadOnly = true
	if len(s.usedStyles()) != 0 {
		t.Fatal("read only exposed reusable styles")
	}
}

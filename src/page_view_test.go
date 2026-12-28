package main

import (
	"bytes"
	"image/color"
	"os"
	"testing"
)

func TestOfficialPagePropertiesAndHistory(t *testing.T) {
	b, e := os.ReadFile("../tests/fixtures/official-page-settings.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "example.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	p := s.page()
	if s.Grid || gridSpacing(p) != 20 || !pageVisible(p) || paperSize(p) != (Pt{1169, 827}) || pageBackground(p) != (color.NRGBA{0xe8, 0xf1, 0xff, 255}) {
		t.Fatal("official properties not read")
	}
	root := append([]byte(nil), p.Model.child("root").bytes()...)
	before := s.data()
	s.button("grid")
	s.button("pageView")
	if !s.Grid || pageVisible(s.page()) {
		t.Fatal("toggle mismatch")
	}
	if !s.pageInput("gridSize", "35", "20") {
		t.Fatal("grid input")
	}
	if !s.pageInput("background", "#ffeeaa", p.Model.get("background")) {
		t.Fatal("background")
	}
	if s.page().Model.get("background") != "light-dark(#ffeeaa,#121212)" {
		t.Fatal("dark color lost")
	}
	s.button("paper:A3")
	if paperSize(s.page()) != (Pt{1654, 1169}) {
		t.Fatal(paperSize(s.page()))
	}
	s.button("page:portrait")
	if paperSize(s.page()) != (Pt{1169, 1654}) {
		t.Fatal(paperSize(s.page()))
	}
	if !bytes.Equal(root, s.page().Model.child("root").bytes()) {
		t.Fatal("graph changed")
	}
	for i := 0; i < 6; i++ {
		s.button("undo")
	}
	if !bytes.Equal(before, s.data()) || s.Grid || !pageVisible(s.page()) {
		t.Fatal("undo failed")
	}
	s.button("redo")
	if !s.Grid {
		t.Fatal("redo grid")
	}
	first := s.page().Model.bytes()
	s.button("addPage")
	if !s.Grid || gridSpacing(s.page()) != 10 {
		t.Fatal("new page grid")
	}
	s.pageInput("gridSize", "5", "10")
	s.button("grid")
	s.button("prev")
	if !s.Grid || !bytes.Equal(first, s.page().Model.bytes()) {
		t.Fatal("first page changed")
	}
	s.button("next")
	if s.Grid || gridSpacing(s.page()) != 5 {
		t.Fatal("page-specific grid not restored")
	}
	s.ReadOnly = true
	before = s.data()
	s.button("grid")
	s.button("pageView")
	s.button("paper:A3")
	s.pageInput("gridSize", "15", "5")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("locked page changed")
	}
}
func TestBoundedPaperBackdropAndFit(t *testing.T) {
	s := newSession(1, "paper.drawio", nil)
	_ = s.load(nil)
	s.page().Model.set("pageWidth", "1000000")
	s.page().Model.set("pageHeight", "1000000")
	s.page().Model.set("pageScale", "100")
	s.page().Model.set("background", "#ffeeaa")
	s.LayoutW, s.LayoutH = 1000, 700
	s.InitialView = true
	s.fitPaper()
	im := renderFrame(s, 1000, 700, 1)
	if im.Bounds().Dx() != 1000 || im.Bounds().Dy() != 700 {
		t.Fatal(im.Bounds())
	}
	area := s.screenRect(paperWorld(s.page()))
	r := s.canvasRect()
	if area.W > r.W || area.H > r.H {
		t.Fatal("fit paper does not fit", area, r)
	}
	x, y := int(area.X+area.W/2), int(area.Y+area.H/2)
	if got := im.NRGBAAt(x, y); got != (color.NRGBA{255, 238, 170, 255}) {
		t.Fatal("paper bg", got)
	}
	if got := im.NRGBAAt(int(r.X)+5, int(r.Y)+5); got != panel {
		t.Fatal("outside paper", got)
	}
	before := s.data()
	s.button("zoom+")
	s.PanX += 20
	s.PanY -= 40
	renderFrame(s, 1000, 700, 1)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("view operation changed XML")
	}
	s.button("pageView")
	im = renderFrame(s, 1000, 700, 1)
	if im.NRGBAAt(int(r.X)+5, int(r.Y)+5) != (color.NRGBA{255, 238, 170, 255}) {
		t.Fatal("infinite background")
	}
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] != 255 {
			t.Fatal("frame not opaque")
		}
	}
	if canExport(s.page()) != nil {
		t.Fatal("must allow verified plain background image export")
	}
}

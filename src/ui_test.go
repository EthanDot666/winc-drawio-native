package main

import (
	"bytes"
	"testing"
)

func TestNativeClassicPanels(t *testing.T) {
	s := newSession(1, "new.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 1000, 700
	s.initView()
	canvas := s.canvasRect()
	if canvas.X <= 0 || canvas.W < 400 || canvas.X+canvas.W >= 1000 {
		t.Fatal(canvas)
	}
	button := func(id string) Button {
		for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
			if b.ID == id {
				return b
			}
		}
		t.Fatalf("missing %s", id)
		return Button{}
	}
	click := func(id string) {
		b := button(id)
		s.input([]Event{{Type: "down", Button: "left", X: b.R.X + b.R.W/2, Y: b.R.Y + b.R.H/2}, {Type: "up", Button: "left", X: b.R.X + b.R.W/2, Y: b.R.Y + b.R.H/2}})
	}
	g := button("shape:hexagon")
	x, y := canvas.X+canvas.W/2, canvas.Y+canvas.H/2
	s.input([]Event{{Type: "down", Button: "left", X: g.R.X + 10, Y: g.R.Y + 10}, {Type: "move", X: x, Y: y}, {Type: "up", Button: "left", X: x, Y: y}})
	c := s.single()
	if c == nil || !c.Vertex || !s.Dirty() {
		t.Fatal("palette drag failed")
	}
	if shape, ok := drawShape(c); !ok || shape != "hexagon" {
		t.Fatal("wrong shape", shape)
	}
	click("set:fillColor:#d5e8d4")
	if styleMap(s.single().Style)["fillColor"] != "#d5e8d4" {
		t.Fatal("fill not updated")
	}
	click("tab:text")
	click("adjust:fontSize:1")
	if styleMap(s.single().Style)["fontSize"] != "13" {
		t.Fatal("font size not updated")
	}
	click("tab:arrange")
	click("geometry:x")
	if s.Ask == nil || s.Ask.Kind != "geometry:x" {
		t.Fatal("missing numeric prompt")
	}
	s.Ask = nil
	before := s.data()
	click("toggleFormat")
	if s.rightW() != 0 {
		t.Fatal("right panel not hidden")
	}
	click("toggleShapes")
	if s.leftW() != 0 {
		t.Fatal("left panel not hidden")
	}
	if !bytes.Equal(before, s.data()) {
		t.Fatal("view action changed diagram")
	}
	click("addPage")
	if len(s.Doc.Pages) != 2 || s.Page != 1 {
		t.Fatal("add page")
	}
	click("page:0")
	if s.Page != 0 || len(cells(s.page())) != 1 {
		t.Fatal("direct page switch")
	}
}

func TestResponsiveLayout(t *testing.T) {
	for _, size := range [][2]int{{480, 300}, {800, 420}, {1000, 700}, {1600, 900}} {
		s := newSession(1, "blank.drawio", nil)
		_ = s.load(nil)
		im := renderFrame(s, size[0], size[1], 1)
		if im.Bounds().Dx() != size[0] || im.Bounds().Dy() != size[1] {
			t.Fatal("frame size")
		}
		r := s.canvasRect()
		if r.W <= 0 || r.H <= 0 {
			t.Fatal("invalid canvas")
		}
		for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
			if b.R.X < 0 || b.R.Y < 0 || b.R.X+b.R.W > s.LayoutW+.01 || b.R.Y+b.R.H > s.LayoutH+.01 {
				t.Fatal(b)
			}
		}
	}
}

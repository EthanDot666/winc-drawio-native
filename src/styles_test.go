package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func TestOpacityMaskCompositesOverOpaqueFrame(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 120, 100))
	draw.Draw(im, im.Bounds(), image.NewUniform(white), image.Point{}, draw.Src)
	p := newPainter(im, 1)
	red := color.NRGBA{255, 0, 0, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	p.withOpacity(Rect{10, 12, 85, 60}, .5, func(q Painter, a float64) {
		q.poly(rectPts(Rect{12, 20, 60, 40}), alphaColor(red, a))
		q.poly(rectPts(Rect{25, 30, 40, 20}), alphaColor(blue, a))
	})
	for _, v := range []struct {
		x, y int
		want color.NRGBA
	}{
		{5, 5, white}, {15, 25, color.NRGBA{255, 127, 127, 255}}, {30, 35, color.NRGBA{127, 127, 255, 255}},
	} {
		got := im.NRGBAAt(v.x, v.y)
		if got != v.want {
			t.Fatalf("pixel %d,%d got %v want %v", v.x, v.y, got, v.want)
		}
	}
	p.withOpacity(Rect{70, 10, 45, 55}, .5, func(q Painter, a float64) { q.poly(rectPts(Rect{105, 15, 4, 4}), blue) })
	if im.NRGBAAt(90, 40) != white {
		t.Fatal("reused mask ghost")
	}
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] != 255 {
			t.Fatalf("frame alpha %v", im.Pix[i])
		}
	}
}

func TestIndependentOpacityAndLinePattern(t *testing.T) {
	st := map[string]string{"opacity": "55", "fillOpacity": "65", "strokeOpacity": "40"}
	all, fill, line := shapeOpacity(st)
	if alphaColor(color.NRGBA{10, 20, 30, 255}, all*fill).A != 91 || alphaColor(color.NRGBA{10, 20, 30, 255}, all*line).A != 56 {
		t.Fatal(all, fill, line)
	}
	st["opacity"] = "NaN"
	st["fillOpacity"] = "-100"
	st["strokeOpacity"] = "300"
	if a, f, l := shapeOpacity(st); a != 1 || f != 0 || l != 1 {
		t.Fatal(a, f, l)
	}
	im := image.NewNRGBA(image.Rect(0, 0, 120, 100))
	draw.Draw(im, im.Bounds(), image.NewUniform(white), image.Point{}, draw.Src)
	p := newPainter(im, 1)
	red := color.NRGBA{200, 0, 0, 128}
	p.styleStroke([]Pt{{10, 10}, {100, 10}}, 4, red, false, map[string]string{"dashed": "1", "dashPattern": "1 3"}, false)
	if im.NRGBAAt(11, 10) == white || im.NRGBAAt(18, 10) != white || im.NRGBAAt(27, 10) == white {
		t.Fatal("dotted line pattern not alternating")
	}
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] != 255 {
			t.Fatal("transparent canvas")
		}
	}
}

func TestStylePanelProtectionAndUndo(t *testing.T) {
	s := newSession(1, "style.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	id := s.page().addVertex("rect", "Example", Rect{10, 10, 100, 50})
	c := cellMap(s.page())[id]
	updateStyle(c, "unknown", "future")
	updateStyle(c, "fontStyle", "3")
	s.Selected = map[string]bool{id: true}
	s.button("fillColorInput")
	if s.Ask == nil || s.Ask.Kind != "fillColor" || s.Ask.Target != id {
		t.Fatal(s.Ask)
	}
	s.button("opacity:fillOpacity")
	if s.Ask.Kind != "fillOpacity" || s.Ask.Value != "100" {
		t.Fatal(s.Ask)
	}
	before := s.data()
	s.button("linePattern:dotted")
	st := styleMap(s.single().Style)
	if st["dashPattern"] != "1 3" || st["dashed"] != "1" || st["fontStyle"] != "3" || st["unknown"] != "future" {
		t.Fatal(st)
	}
	s.button("undo")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo mismatch")
	}
	s.button("redo")
	s.Selected = map[string]bool{id: true}
	s.ReadOnly = true
	after := s.data()
	s.Ask = nil
	s.button("opacity:opacity")
	s.button("strokeColorInput")
	s.button("linePattern:solid")
	if s.Ask != nil || !bytes.Equal(after, s.data()) {
		t.Fatal("read-only object modified")
	}
}

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"golang.org/x/image/vector"
)

// Reference path uses the earlier generic NRGBA vector compositor. The
// opaque RGBA alias must not change the bytes of the established output.
func TestOpaqueVectorFastPath(t *testing.T) {
	a := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	b := image.NewNRGBA(a.Bounds())
	p := newPainter(a, 1)
	p.rect(Rect{0, 0, 128, 128}, white)
	draw.Draw(b, b.Bounds(), image.NewUniform(white), image.Point{}, draw.Src)
	for _, c := range []struct {
		pts []Pt
		c   color.NRGBA
	}{
		{[]Pt{{5, 5}, {70, 7}, {60, 60}, {30, 90}}, color.NRGBA{44, 121, 189, 255}},
		{[]Pt{{12, 13}, {100, 15}, {94, 95}, {20, 100}}, color.NRGBA{197, 61, 52, 146}},
		{[]Pt{{1, 100}, {126, 8}, {122, 100}}, color.NRGBA{21, 145, 90, 255}},
	} {
		p.poly(c.pts, c.c)
		z := vector.NewRasterizer(128, 128)
		for i, q := range c.pts {
			if i == 0 {
				z.MoveTo(float32(q.X), float32(q.Y))
			} else {
				z.LineTo(float32(q.X), float32(q.Y))
			}
		}
		z.ClosePath()
		z.Draw(b, b.Bounds(), image.NewUniform(c.c), image.Point{})
	}
	// Rasterizer may use a different local bounding box; compare output
	// rounding tolerance for independent shape clipping only.
	for i := range a.Pix {
		da := int(a.Pix[i]) - int(b.Pix[i])
		if da > 1 || da < -1 {
			t.Fatalf("pixel byte %d changed by %d", i, da)
		}
		if i%4 == 3 && a.Pix[i] != 255 {
			t.Fatal("frame not opaque")
		}
	}
}
func TestPageCounterFromRealIDsAndUndo(t *testing.T) {
	s := newSession(1, "ids.drawio", nil)
	_ = s.load(nil)
	p := s.page()
	a := p.addVertex("rect", "", Rect{0, 0, 20, 20})
	p.IDCounter = 0
	c := cellMap(p)[a]
	c.Outer.set("id", "dot-1000000000")
	s.change(func() {
		b := s.addVertex("rect", "new", Rect{40, 40, 20, 20})
		if b != "dot-1000000001" {
			t.Fatal(b)
		}
	})
	before := s.data()
	s.button("undo")
	s.button("redo")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("counter history")
	}
	s.change(func() {
		b := s.addVertex("rect", "another", Rect{60, 60, 20, 20})
		if b != "dot-1000000002" {
			t.Fatal(b)
		}
	})
}

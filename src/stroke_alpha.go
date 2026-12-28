package main

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/vector"
)

// A solid translucent closed outline is one paint operation, not one alpha
// blend per segment. Rasterize overlapping strips and bevel-join wedges into
// the same nonzero-winding coverage mask. This avoids darkened corners and
// keeps the common opaque/ordinary connector fast paths unchanged.
func (p Painter) alphaOutlineStroke(pts []Pt, width float64, c color.NRGBA) {
	if len(pts) < 3 || c.A == 0 || width <= 0 {
		return
	}
	box := polyBounds(pts)
	m := width/2 + 2
	x0 := int(math.Max(0, math.Floor((box.X-m)*p.scale)-float64(p.ox)))
	y0 := int(math.Max(0, math.Floor((box.Y-m)*p.scale)-float64(p.oy)))
	x1 := int(math.Min(float64(p.im.Bounds().Dx()), math.Ceil((box.X+box.W+m)*p.scale)-float64(p.ox)+1))
	y1 := int(math.Min(float64(p.im.Bounds().Dy()), math.Ceil((box.Y+box.H+m)*p.scale)-float64(p.oy)+1))
	if x1 <= x0 || y1 <= y0 {
		return
	}
	z := p.scratch
	if (x1-x0)*(y1-y0) > retainedRasterPixels {
		z = &vector.Rasterizer{}
	}
	z.Reset(x1-x0, y1-y0)
	add := func(poly []Pt) {
		area := 0.
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			area += a.X*b.Y - b.X*a.Y
		}
		// Identical winding ensures overlapping strips do not subtract.
		for i := range poly {
			j := i
			if area < 0 {
				j = len(poly) - 1 - i
			}
			q := poly[j]
			x, y := float32(q.X*p.scale-float64(x0+p.ox)), float32(q.Y*p.scale-float64(y0+p.oy))
			if i == 0 {
				z.MoveTo(x, y)
			} else {
				z.LineTo(x, y)
			}
		}
		z.ClosePath()
	}
	normal := func(a, b Pt) Pt {
		d := math.Hypot(b.X-a.X, b.Y-a.Y)
		if d < .001 {
			return Pt{}
		}
		return Pt{(b.Y - a.Y) * width / (2 * d), (a.X - b.X) * width / (2 * d)}
	}
	plus := func(a, b Pt) Pt { return Pt{a.X + b.X, a.Y + b.Y} }
	minus := func(a, b Pt) Pt { return Pt{a.X - b.X, a.Y - b.Y} }
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		n := normal(a, b)
		prev := pts[(i+len(pts)-1)%len(pts)]
		q := normal(prev, a)
		add([]Pt{plus(a, n), plus(b, n), minus(b, n), minus(a, n)})
		add([]Pt{a, plus(a, q), plus(a, n)})
		add([]Pt{a, minus(a, q), minus(a, n)})
	}
	z.Draw(p.rgba, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{})
}

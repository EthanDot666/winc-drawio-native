package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"
)

func opacityPercent(st map[string]string, key string) float64 {
	v := num(st[key], 100)
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 100
	}
	return math.Max(0, math.Min(100, v))
}
func alphaColor(c color.NRGBA, f float64) color.NRGBA {
	if f >= 1 {
		return c
	}
	if f <= 0 {
		c.A = 0
		return c
	}
	c.A = uint8(math.Round(float64(c.A) * f))
	return c
}

// Group compositing is scoped to a cell's visible bounding box, not a whole
// frame. The temporary premultiplied surface is never read as NRGBA.
func (p Painter) withOpacity(bounds Rect, opacity float64, paint func(Painter, float64)) {
	if opacity <= 0 {
		return
	}
	if opacity >= 1 {
		paint(p, 1)
		return
	}
	x, y := p.point(bounds.X, bounds.Y)
	x2, y2 := p.point(bounds.X+bounds.W, bounds.Y+bounds.H)
	r := image.Rect(x-2, y-2, x2+2, y2+2).Intersect(p.rgba.Bounds())
	if r.Empty() {
		return
	}
	if r.Dx()*r.Dy() > 512*1024 {
		paint(p, opacity)
		return
	}
	local := image.Rect(0, 0, r.Dx(), r.Dy())
	var tmp *image.RGBA
	n := r.Dx() * r.Dy() * 4
	if p.opacityScratch != nil && n <= retainedRasterPixels*4 {
		if cap(*p.opacityScratch) < n {
			*p.opacityScratch = make([]byte, n)
		} else {
			*p.opacityScratch = (*p.opacityScratch)[:n]
			clear(*p.opacityScratch)
		}
		tmp = &image.RGBA{Pix: *p.opacityScratch, Stride: r.Dx() * 4, Rect: local}
	} else {
		tmp = image.NewRGBA(local)
	}
	q := Painter{im: &image.NRGBA{Pix: tmp.Pix, Stride: tmp.Stride, Rect: tmp.Rect}, rgba: tmp, scratch: p.scratch, scale: p.scale, ox: p.ox + r.Min.X, oy: p.oy + r.Min.Y}
	paint(q, 1)
	draw.DrawMask(p.rgba, r, tmp, image.Point{}, image.NewUniform(color.Alpha{uint8(math.Round(opacity * 255))}), image.Point{}, draw.Over)
}
func shapeOpacity(st map[string]string) (float64, float64, float64) {
	if st["opacity"] == "" && st["fillOpacity"] == "" && st["strokeOpacity"] == "" {
		return 1, 1, 1
	}
	return opacityPercent(st, "opacity") / 100, opacityPercent(st, "fillOpacity") / 100, opacityPercent(st, "strokeOpacity") / 100
}
func (p Painter) styleStroke(pts []Pt, w float64, c color.NRGBA, close bool, st map[string]string, forceDash bool) {
	dash := st["dashed"] == "1" || forceDash
	if !dash || st["dashPattern"] == "" {
		p.stroke(pts, w, c, close, dash)
		return
	}
	pattern := strings.Fields(st["dashPattern"])
	if len(pattern) == 0 || len(pattern) > 12 || len(pattern)%2 != 0 {
		p.stroke(pts, w, c, close, dash)
		return
	}
	lengths := make([]float64, len(pattern))
	for i, v := range pattern {
		n, e := strconv.ParseFloat(v, 64)
		if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < .5 || n > 50 {
			p.stroke(pts, w, c, close, dash)
			return
		}
		lengths[i] = math.Max(.8, n*w)
	}
	if c.A == 0 || len(pts) < 2 {
		return
	}
	n := len(pts) - 1
	if close {
		n++
	}
	idx, remaining := 0, lengths[0]
	for i := 0; i < n; i++ {
		a, b := pts[i], pts[(i+1)%len(pts)]
		actual := math.Hypot(b.X-a.X, b.Y-a.Y)
		if actual <= 0 {
			continue
		}
		length := math.Min(15000, actual)
		for d := 0.; d < length; {
			next := math.Min(length, d+remaining)
			if idx%2 == 0 {
				t, u := d/actual, next/actual
				p.line(Pt{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t}, Pt{a.X + (b.X-a.X)*u, a.Y + (b.Y-a.Y)*u}, w, c)
			}
			remaining -= next - d
			d = next
			if remaining < .00001 {
				idx = (idx + 1) % len(lengths)
				remaining = lengths[idx]
			}
		}
	}
}

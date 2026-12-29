package main

import (
	"image/color"
	"math"
	"sort"
)

// Shadow 1 in a real official Classic rectangle exports as a CSS drop
// shadow, 25% black, offset (2,3), blur 2. Implement the verified solid,
// axis-aligned rectangle subset with an independent bounded separable
// Gaussian coverage approximation. A common tiled mask is emitted for both
// raster and SVG, so no SVG CSS/filter interpretation is required.
func plainShadowShape(c *Cell, st map[string]string) bool {
	if c == nil || !c.Vertex || c.Relative || c.G == nil || group(c) || lane(c) || hasTransformStyle(c.Style) || c.Rect.W <= 0 || c.Rect.H <= 0 {
		return false
	}
	sh, ok := shapeFromStyle(st)
	if !ok || sh != "rect" || st["fillColor"] == "none" || st["dashed"] == "1" || num(st["strokeWidth"], 1) != 1 {
		return false
	}
	overall, fo, so := shapeOpacity(st)
	if overall != 1 || fo != 1 || so != 1 {
		return false
	}
	// Unknown visual effects cannot be combined safely with this new effect.
	for k := range st {
		switch k {
		case "shape", "rounded", "whiteSpace", "html", "fillColor", "strokeColor", "fontColor", "fontSize", "fontStyle", "align", "verticalAlign", "strokeWidth", "dashed", "shadow", "opacity", "fillOpacity", "strokeOpacity", "opacityGroup", "labelPosition", "verticalLabelPosition", "spacing", "spacingTop", "spacingLeft", "spacingBottom", "spacingRight":
		default:
			return false
		}
	}
	return true
}
func shadowMaskRect(r Rect, st map[string]string, scale float64) Rect {
	pad := 0.
	if st["strokeColor"] != "none" {
		pad = scale * .5
	}
	return Rect{r.X + 2*scale - pad, r.Y + 3*scale - pad, r.W + 2*pad, r.H + 2*pad}
}
func shadowBounds(r Rect, st map[string]string, scale float64) Rect {
	m := shadowMaskRect(r, st, scale)
	p := 6 * scale
	return Rect{m.X - p, m.Y - p, m.W + 2*p, m.H + 2*p}
}

type shadowBand struct{ start, end, coverage float64 }

func shadowBands(start, end, scale float64) []shadowBand {
	// At most 26 breakpoints, independent of rectangle width or height.
	var cuts [26]float64
	for i := -6; i <= 6; i++ {
		cuts[i+6] = start + float64(i)*scale
		cuts[i+19] = end + float64(i)*scale
	}
	sort.Float64s(cuts[:])
	var out []shadowBand
	sigma := 2 * scale * math.Sqrt2
	for i := 1; i < len(cuts); i++ {
		a, b := cuts[i-1], cuts[i]
		if b-a < 1e-9 {
			continue
		}
		mid := (a + b) / 2
		cov := .5 * (math.Erf((mid-start)/sigma) - math.Erf((mid-end)/sigma))
		if cov > 0 {
			out = append(out, shadowBand{a, b, cov})
		}
	}
	return out
}
func shadowTiles(r Rect, st map[string]string, scale float64, emit func(Rect, uint8)) {
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return
	}
	m := shadowMaskRect(r, st, scale)
	xs, ys := shadowBands(m.X, m.X+m.W, scale), shadowBands(m.Y, m.Y+m.H, scale)
	for _, y := range ys {
		for _, x := range xs {
			a := uint8(math.Round(255 * .25 * x.coverage * y.coverage))
			if a != 0 {
				q := Rect{x.start, y.start, x.end - x.start, y.end - y.start}
				// The opaque shape covers its interior. Skip fully covered
				// tiles for both SVG and raster, reducing work and size.
				if q.X >= r.X && q.Y >= r.Y && q.X+q.W <= r.X+r.W && q.Y+q.H <= r.Y+r.H {
					continue
				}
				emit(q, a)
			}
		}
	}
}
func drawShadow(p Painter, r Rect, st map[string]string, scale float64) {
	shadowTiles(r, st, scale, func(r Rect, a uint8) { p.rect(r, color.NRGBA{0, 0, 0, a}) })
}

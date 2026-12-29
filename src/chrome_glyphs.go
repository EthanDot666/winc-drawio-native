package main

import (
	"image/color"
	"strings"
)

// Structural chrome symbols must not depend on the selected user font's cmap.
func disclosureIcon(p Painter, cx, cy float64, open bool, c color.NRGBA) {
	if open {
		p.stroke([]Pt{{cx - 3, cy - 2}, {cx, cy + 2}, {cx + 3, cy - 2}}, 1.5, c, false, false)
	} else {
		p.stroke([]Pt{{cx - 2, cy - 3}, {cx + 2, cy}, {cx - 2, cy + 3}}, 1.5, c, false, false)
	}
}
func libraryActionIcon(p Painter, b Button, c color.NRGBA) bool {
	x, y := b.R.X+b.R.W/2, b.R.Y+b.R.H/2
	l := func(a, b, cx, d float64) { p.line(Pt{x + a, y + b}, Pt{x + cx, y + d}, 1.4, c) }
	id, _, _ := strings.Cut(b.ID, ":")
	switch id {
	case "scratchEdit", "scratchRename":
		p.stroke([]Pt{{x - 5, y + 5}, {x - 4, y + 1}, {x + 3, y - 6}, {x + 6, y - 3}, {x - 1, y + 4}, {x - 5, y + 5}}, 1.3, c, false, false)
		l(1, -4, 4, -1)
	case "prev", "next":
		dir := 1.
		if id == "prev" {
			dir = -1
		}
		l(-2*dir, -4, 2*dir, 0)
		l(2*dir, 0, -2*dir, 4)
	case "shapeUp", "shapeDown", "layer", "menuScroll":
		if id == "layer" && b.ID != "layer:scrollUp" && b.ID != "layer:scrollDown" {
			return false
		}
		dir := 1.
		if id == "shapeUp" || b.ID == "layer:scrollUp" || b.ID == "menuScroll:-1" {
			dir = -1
		}
		p.poly([]Pt{{x - 4, y - 2*dir}, {x + 4, y - 2*dir}, {x, y + 3*dir}}, c)
	case "scratchUp", "scratchDown":
		dir := 1.
		if id == "scratchUp" {
			dir = -1
		}
		l(0, -5*dir, 0, 5*dir)
		l(-4, 1*dir, 0, 5*dir)
		l(0, 5*dir, 4, 1*dir)
	case "scratchDelete", "shapeClear":
		l(-3, -3, 3, 3)
		l(-3, 3, 3, -3)
	case "scratchAdd":
		l(-4, 0, 4, 0)
		l(0, -4, 0, 4)
	default:
		return false
	}
	return true
}

// Bounded style preview, not a copied instance: representative dimensions,
// transformed silhouette and stroke/fill/markers, no original label or IDs.
func drawUsedGlyph(p Painter, r Rect, u usedStyle) {
	if u.Composite != nil {
		drawReuseComposite(p, Rect{r.X + r.W*.14, r.Y + r.H*.12, r.W * .72, r.H * .58}, *u.Composite)
		return
	}
	st := styleMap(u.Style)
	original, _ := shapeFromStyle(st)
	fill, col := vertexPaintColors(original, st)
	if u.Shape == "text" {
		drawShapeGlyph(p, r, "text", parseColor(st["fontColor"], ink), fill)
		return
	}
	a := Rect{r.X + r.W*.14, r.Y + r.H*.12, r.W * .72, r.H * .58}
	ratio := u.W / u.H
	if ratio > a.W/a.H {
		height := max(2, a.W/ratio)
		a.Y += (a.H - height) / 2
		a.H = height
	} else {
		width := max(2, a.H*ratio)
		a.X += (a.W - width) / 2
		a.W = width
	}
	// Use the verified original shape geometry on a small rectangle; opacity
	// approximation is limited to icon display, not actual source/insertion.
	pts, details := transformedShapeScaled(a, u.Shape, st, min(a.W/u.W, a.H/u.H))
	if len(pts) > 0 {
		p.poly(pts, fill)
		p.stroke(pts, 1.2, col, true, st["dashed"] == "1")
	}
	for _, d := range details {
		p.stroke(d, 1, col, false, false)
	}
}

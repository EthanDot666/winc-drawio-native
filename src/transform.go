package main

import (
	"math"
	"strings"
)

func directionAngle(st map[string]string) float64 {
	switch st["direction"] {
	case "south":
		return 90
	case "west":
		return 180
	case "north":
		return 270
	}
	return 0
}
func rotationAngle(st map[string]string) float64 { return num(st["rotation"], 0) }
func rotatePoint(q Pt, r Rect, deg float64) Pt {
	if deg == 0 {
		return q
	}
	a := deg * math.Pi / 180
	sin, cos := math.Sincos(a)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	dx, dy := q.X-cx, q.Y-cy
	return Pt{cx + dx*cos - dy*sin, cy + dx*sin + dy*cos}
}
func directionRect(r Rect, d float64) Rect {
	if d == 90 || d == 270 {
		return Rect{r.X + (r.W-r.H)/2, r.Y + (r.H-r.W)/2, r.H, r.W}
	}
	return r
}
func transformShapePts(pts []Pt, r Rect, st map[string]string) {
	d := directionAngle(st)
	rot := rotationAngle(st)
	for i, q := range pts {
		q = rotatePoint(q, r, d)
		if st["flipH"] == "1" {
			q.X = 2*r.X + r.W - q.X
		}
		if st["flipV"] == "1" {
			q.Y = 2*r.Y + r.H - q.Y
		}
		pts[i] = rotatePoint(q, r, rot)
	}
}
func transformedShape(r Rect, sh string, st map[string]string) ([]Pt, [][]Pt) {
	return transformedShapeScaled(r, sh, st, 1)
}
func transformedShapeScaled(r Rect, sh string, st map[string]string, scale float64) ([]Pt, [][]Pt) {
	orig := directionRect(r, directionAngle(st))
	if sh == "closedPolygon" {
		pts, details := closedPolygonGeometry(orig, st)
		transformShapePts(pts, r, st)
		for _, d := range details {
			transformShapePts(d, r, st)
		}
		return pts, details
	}
	if sh == "freehand" {
		pts := freehandGeometry(orig, st)
		transformShapePts(pts, r, st)
		return pts, nil
	}
	if isLibraryShape(sh) {
		pts, details := libraryGeometry(orig, sh, st, scale)
		transformShapePts(pts, r, st)
		for _, d := range details {
			transformShapePts(d, r, st)
		}
		return pts, details
	}
	pts := adjustableOutline(orig, sh, st, scale)
	if pts == nil {
		pts = shapePts(orig, sh)
	}
	details := shapeDetails(orig, sh)
	transformShapePts(pts, r, st)
	for _, d := range details {
		transformShapePts(d, r, st)
	}
	return pts, details
}
func hasTransformStyle(style string) bool {
	d := styleValue(style, "direction")
	return (d == "south" || d == "west" || d == "north" || num(styleValue(style, "rotation"), 0) != 0 || styleValue(style, "flipH") == "1" || styleValue(style, "flipV") == "1")
}
func shapeTransformed(st map[string]string) bool {
	return directionAngle(st) != 0 || rotationAngle(st) != 0 || st["flipH"] == "1" || st["flipV"] == "1"
}
func polyBounds(pts []Pt) Rect {
	if len(pts) == 0 {
		return Rect{}
	}
	l, r, t, b := pts[0].X, pts[0].X, pts[0].Y, pts[0].Y
	for _, q := range pts[1:] {
		l = min(l, q.X)
		r = max(r, q.X)
		t = min(t, q.Y)
		b = max(b, q.Y)
	}
	return Rect{l, t, r - l, b - t}
}
func insidePoly(q Pt, pts []Pt) bool {
	if len(pts) < 3 {
		return false
	}
	inside := false
	for i, j := 0, len(pts)-1; i < len(pts); j, i = i, i+1 {
		a, b := pts[i], pts[j]
		if distance(q, a, b) < .001 {
			return true
		}
		if (a.Y > q.Y) != (b.Y > q.Y) && q.X < (b.X-a.X)*(q.Y-a.Y)/(b.Y-a.Y)+a.X {
			inside = !inside
		}
	}
	return inside
}
func shapeHit(c *Cell, r Rect, q Pt) bool {
	if freehandCell(c) {
		return freehandHit(c, r, q, 4)
	}
	if !hasTransformStyle(c.Style) && !isNewGeneralShapeStyle(c.Style) {
		return r.contains(q.X, q.Y)
	}
	st := styleMap(c.Style)
	sh, ok := shapeFromStyle(st)
	if !ok || group(c) || sh == "text" {
		return r.contains(q.X, q.Y)
	}
	if !shapeTransformed(st) && !isNewGeneral(sh) && !isLibraryShape(sh) && sh != "closedPolygon" {
		return r.contains(q.X, q.Y)
	}
	pts, _ := transformedShape(r, sh, st)
	return insidePoly(q, pts)
}
func shapeRayIntersection(c *Cell, r Rect, t Pt) Pt {
	st := styleMap(c.Style)
	sh, _ := shapeFromStyle(st)
	poly, _ := transformedShape(r, sh, st)
	if sh == "freehand" {
		poly = rectPts(directionRect(r, directionAngle(st)))
		transformShapePts(poly, r, st)
	}
	a := Pt{r.X + r.W/2, r.Y + r.H/2}
	dx, dy := t.X-a.X, t.Y-a.Y
	best := math.Inf(1)
	out := a
	for i, b := range poly {
		e := poly[(i+1)%len(poly)]
		vx, vy := e.X-b.X, e.Y-b.Y
		den := dx*vy - dy*vx
		if math.Abs(den) < .000001 {
			continue
		}
		px, py := b.X-a.X, b.Y-a.Y
		u := (px*vy - py*vx) / den
		v := (px*dy - py*dx) / den
		if u >= 0 && v >= 0 && v <= 1 && u < best {
			best = u
			out = Pt{a.X + u*dx, a.Y + u*dy}
		}
	}
	return out
}
func isNewGeneralShapeStyle(style string) bool {
	sh := styleValue(style, "shape")
	return isLibraryStencil(sh) || isNewGeneral(sh) || sh == "umlActor" || sh == "wedgeCallout" || sh == "xor" || sh == "or" || strings.HasPrefix(sh, "stencil(") && closedPath(freehandPath(sh))
}
func fixedAnchor(c *Cell, r Rect, fx, fy, dx, dy float64) Pt {
	q := fixedAnchorRaw(c, r, fx, fy, dx, dy)
	if isNewGeneralShapeStyle(c.Style) && dx == 0 && dy == 0 && (fx == 0 || fx == 1 || fy == 0 || fy == 1) {
		return shapeRayIntersection(c, r, q)
	}
	return q
}
func fixedAnchorRaw(c *Cell, r Rect, fx, fy, dx, dy float64) Pt {
	st := styleMap(c.Style)
	if st["legacyAnchorPoints"] == "0" {
		b := directionRect(r, directionAngle(st))
		q := Pt{b.X + fx*b.W + dx, b.Y + fy*b.H + dy}
		pts := []Pt{q}
		transformShapePts(pts, r, st)
		return pts[0]
	}
	return rotatePoint(Pt{r.X + fx*r.W + dx, r.Y + fy*r.H + dy}, r, rotationAngle(st))
}
func transformedHandles(c *Cell, r Rect) []resizeHandle {
	a := resizeHandles(r)
	angle := num(styleValue(c.Style, "rotation"), 0)
	for i := range a {
		a[i].At = rotatePoint(a[i].At, r, angle)
	}
	return a
}
func fixedAspect(c *Cell) bool { return styleValue(c.Style, "aspect") == "fixed" }
func constrainRect(original, next Rect, side string) Rect {
	if original.W <= 0 || original.H <= 0 {
		return next
	}
	ratio := original.W / original.H
	w, h := next.W, next.H
	hasX := side == "nw" || side == "w" || side == "sw" || side == "ne" || side == "e" || side == "se"
	hasY := side == "nw" || side == "n" || side == "ne" || side == "sw" || side == "s" || side == "se"
	if hasX && (!hasY || math.Abs(w/original.W-1) >= math.Abs(h/original.H-1)) {
		w = max(w, 12*ratio)
		h = w / ratio
	} else {
		h = max(h, 12/ratio)
		w = h * ratio
	}
	x, y := original.X+(original.W-w)/2, original.Y+(original.H-h)/2
	if hasX {
		if side == "nw" || side == "w" || side == "sw" {
			x = original.X + original.W - w
		} else {
			x = original.X
		}
	}
	if hasY {
		if side == "nw" || side == "n" || side == "ne" {
			y = original.Y + original.H - h
		} else {
			y = original.Y
		}
	}
	return Rect{x, y, w, h}
}
func resizedTransformed(c *Cell, r Rect, side string, dx, dy float64, aspect bool) Rect {
	angle := num(styleValue(c.Style, "rotation"), 0)
	q := rotatePoint(Pt{dx, dy}, Rect{}, -angle)
	next := resized(r, side, q.X, q.Y)
	if aspect || fixedAspect(c) {
		next = constrainRect(r, next, side)
	}
	if angle != 0 {
		center := rotatePoint(Pt{next.X + next.W/2, next.Y + next.H/2}, r, angle)
		next.X = center.X - next.W/2
		next.Y = center.Y - next.H/2
	}
	return next
}
func (s *Session) transformable(c *Cell) bool {
	if c == nil || s.ReadOnly || !c.Vertex || c.G == nil || c.Relative || group(c) || lane(c) {
		return false
	}
	g := s.graph()
	if !g.editable(c.ID) || !layerCell(g.cells[c.Parent]) || len(g.children[c.ID]) > 0 {
		return false
	}
	_, ok := drawShape(c)
	return ok
}
func (s *Session) transformAction(id string) bool {
	switch id {
	case "transform:angle", "transform:rotateShape", "transform:flipH", "transform:flipV", "transform:aspect":
	default:
		return false
	}
	c := s.single()
	if !s.transformable(c) {
		return true
	}
	switch id {
	case "transform:angle":
		s.Ask = &Ask{Kind: "rotation", Value: fmtNum(num(styleValue(c.Style, "rotation"), 0)), Target: c.ID, Page: s.Page, Rev: s.Version}
	case "transform:aspect":
		s.change(func() {
			v := "variable"
			if !fixedAspect(c) {
				v = "fixed"
			}
			updateStyle(c, "aspect", v)
		})
	case "transform:flipH", "transform:flipV":
		key := id[len("transform:"):]
		s.change(func() {
			v := "1"
			if styleValue(c.Style, key) == "1" {
				v = "0"
			}
			updateStyle(c, key, v)
			updateStyle(c, "legacyAnchorPoints", "0")
		})
	case "transform:rotateShape":
		s.change(func() {
			dirs := []string{"east", "south", "west", "north"}
			d := directionAngle(styleMap(c.Style))
			updateStyle(c, "direction", dirs[(int(d)/90+1)%4])
			r := c.Rect
			c.setRect(Rect{r.X + (r.W-r.H)/2, r.Y + (r.H-r.W)/2, r.H, r.W})
		})
	}
	return true
}
func setRotation(c *Cell, n float64) {
	n = math.Mod(n, 360)
	if n < 0 {
		n += 360
	}
	updateStyle(c, "rotation", fmtNum(n))
}
func setGeometryNumber(c *Cell, k string, n float64) {
	if k == "width" || k == "height" {
		n = max(12, n)
		if fixedAspect(c) && c.Rect.W > 0 && c.Rect.H > 0 {
			if k == "width" {
				n = max(n, 12*c.Rect.W/c.Rect.H)
				c.G.set("height", fmtNum(n*c.Rect.H/c.Rect.W))
			} else {
				n = max(n, 12*c.Rect.H/c.Rect.W)
				c.G.set("width", fmtNum(n*c.Rect.W/c.Rect.H))
			}
		}
	}
	if k == "x" || k == "y" {
		c.setPosition(k, n)
	} else if k == "width" || k == "height" {
		c.G.set(k, fmtNum(n))
	}
}
func cellPorts(c *Cell, r Rect) []port {
	p := ports(r)
	if styleValue(c.Style, "portConstraint") == "eastwest" {
		p = []port{p[1], p[3]}
	}
	center := Pt{r.X + r.W/2, r.Y + r.H/2}
	for i := range p {
		a := fixedAnchor(c, r, p[i].Frac.X, p[i].Frac.Y, 0, 0)
		dx, dy := a.X-center.X, a.Y-center.Y
		d := math.Hypot(dx, dy)
		p[i].Anchor = a
		if d > 0 {
			p[i].At = Pt{a.X + 16*dx/d, a.Y + 16*dy/d}
		}
	}
	return p
}
func nearestCellPort(c *Cell, r Rect, q Pt) port {
	p := cellPorts(c, r)
	best := p[0]
	d := math.Inf(1)
	for _, v := range p {
		if x := math.Hypot(q.X-v.Anchor.X, q.Y-v.Anchor.Y); x < d {
			best = v
			d = x
		}
	}
	return best
}

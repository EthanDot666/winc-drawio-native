package main

import (
	"math"
	"strconv"
)

// Style units are independently derived from actual General palette control
// operations. Absolute values are diagram points; wedge offsets are measured
// from the rectangle center in fractions of its width and height.
func limit(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func stepSize(r Rect, st map[string]string, scale float64) float64 {
	if st != nil && st["fixedSize"] != "1" {
		return limit(r.W/6, 0, r.W/2)
	}
	return limit(num(st["size"], 20)*scale, 0, r.W/2)
}
func cardSize(r Rect, st map[string]string, scale float64) float64 {
	return limit(num(st["size"], 30)*scale, 0, math.Min(r.W, r.H))
}
func calloutDepth(r Rect, st map[string]string, scale float64) float64 {
	return limit(num(st["size"], 30)*scale, 0, r.H)
}
func calloutBase(r Rect, st map[string]string, scale float64) (float64, float64) {
	a := limit(num(st["position"], .5), 0, 1) * r.W
	return a, limit(num(st["base"], 20)*scale, 0, r.W-a)
}
func wedgeTip(r Rect, st map[string]string) Pt {
	return Pt{r.X + r.W*(.5+limit(num(st["tipX"], -.25), -4, 4)), r.Y + r.H*(.5+limit(num(st["tipY"], 1), -4, 4))}
}
func adjustableOutline(r Rect, id string, st map[string]string, scale float64) []Pt {
	x, y, w, h := r.X, r.Y, r.W, r.H
	switch id {
	case "step":
		d := stepSize(r, st, scale)
		return []Pt{{x, y}, {x + w - d, y}, {x + w, y + h/2}, {x + w - d, y + h}, {x, y + h}, {x + d, y + h/2}}
	case "card":
		d := cardSize(r, st, scale)
		return []Pt{{x + d, y}, {x + w, y}, {x + w, y + h}, {x, y + h}, {x, y + d}}
	case "callout":
		a, b := calloutBase(r, st, scale)
		yb := y + h - calloutDepth(r, st, scale)
		return []Pt{{x, y}, {x + w, y}, {x + w, yb}, {x + a + b, yb}, {x + w/2, y + h}, {x + a, yb}, {x, yb}}
	case "wedge":
		t := wedgeTip(r, st)
		if r.contains(t.X, t.Y) || w <= 0 || h <= 0 {
			return rectPts(r)
		}
		// Intersect the center-to-tip ray with the body. The pointer's
		// base occupies a bounded interval of the intersected edge.
		dx, dy := (t.X-(x+w/2))/w, (t.Y-(y+h/2))/h
		if math.Abs(dx) >= math.Abs(dy) {
			m := limit(.5+dy/(2*math.Abs(dx)), .11, .89)*h + y
			d := h * .125
			if dx > 0 {
				return []Pt{{x, y}, {x + w, y}, {x + w, m - d}, t, {x + w, m + d}, {x + w, y + h}, {x, y + h}}
			}
			return []Pt{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}, {x, m + d}, t, {x, m - d}}
		}
		m := limit(.5+dx/(2*math.Abs(dy)), .13, .87)*w + x
		d := w * .08
		if dy < 0 {
			return []Pt{{x, y}, {m - d, y}, t, {m + d, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}
		}
		return []Pt{{x, y}, {x + w, y}, {x + w, y + h}, {m + d, y + h}, t, {m - d, y + h}, {x, y + h}}
	}
	return nil
}

func adjustableHandles(r Rect, st map[string]string, sh string) []resizeHandle {
	a := directionRect(r, directionAngle(st))
	x, y, h := a.X, a.Y, a.H
	var hs []resizeHandle
	switch sh {
	case "step":
		// Only fixedSize=1 was verified against the original editor.
		if st["fixedSize"] != "1" {
			return nil
		}
		hs = []resizeHandle{{"size", Pt{x + stepSize(a, st, 1), y + h/2}}}
	case "card":
		d := cardSize(a, st, 1) / 2
		hs = []resizeHandle{{"size", Pt{x + d, y + d}}}
	case "callout":
		p, b := calloutBase(a, st, 1)
		yb := y + h - calloutDepth(a, st, 1)
		hs = []resizeHandle{{"position", Pt{x + p, yb}}, {"base", Pt{x + p + b, yb}}}
	case "wedge":
		hs = []resizeHandle{{"tip", wedgeTip(a, st)}}
	}
	for i := range hs {
		q := []Pt{hs[i].At}
		transformShapePts(q, r, st)
		hs[i].At = q[0]
	}
	return hs
}

func inverseShapePoint(q Pt, r Rect, st map[string]string) Pt {
	q = rotatePoint(q, r, -rotationAngle(st))
	if st["flipV"] == "1" {
		q.Y = 2*r.Y + r.H - q.Y
	}
	if st["flipH"] == "1" {
		q.X = 2*r.X + r.W - q.X
	}
	return rotatePoint(q, r, -directionAngle(st))
}
func editAdjustable(c *Cell, r Rect, handle string, q Pt) {
	st := styleMap(c.Style)
	sh, _ := shapeFromStyle(st)
	q = inverseShapePoint(q, r, st)
	a := directionRect(r, directionAngle(st))
	x, y, w, h := a.X, a.Y, a.W, a.H
	if w <= 0 || h <= 0 {
		return
	}
	set := func(key string, v float64) {
		updateStyle(c, key, strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64))
	}
	switch sh {
	case "step":
		if handle == "size" && st["fixedSize"] == "1" {
			set("size", limit(q.X-x, 0, w/2))
		}
	case "card":
		if handle == "size" {
			set("size", limit(q.X-x+q.Y-y, 0, math.Min(w, h)))
		}
	case "callout":
		p, b := calloutBase(a, st, 1)
		if handle == "position" {
			set("position", limit((q.X-x)/w, 0, (w-b)/w))
			set("size", limit(y+h-q.Y, 0, h))
		}
		if handle == "base" {
			set("base", limit(q.X-x-p, 0, w-p))
		}
	case "wedge":
		if handle == "tip" {
			set("tipX", limit((q.X-x)/w-.5, -4, 4))
			set("tipY", limit((q.Y-y)/h-.5, -4, 4))
		}
	}
}

func (s *Session) applyShapeAdjust(q Pt) {
	g := s.graph()
	if c := g.cells[s.AdjustID]; !s.ReadOnly && c != nil && g.editable(c.ID) && layerCell(g.cells[c.Parent]) {
		editAdjustable(c, absRect(c, g.cells), s.AdjustHandle, Pt{s.AdjustStart.X + q.X - s.Start.X, s.AdjustStart.Y + q.Y - s.Start.Y})
	}
}

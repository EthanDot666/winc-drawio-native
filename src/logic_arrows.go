package main

import "math"

// The actual General palette labels OR/AND correspond to historical XML
// shape keys xor/or respectively. These are independent approximations of
// the visible General shapes, not the more complex electronics stencils.
var logicArrowShapes = []string{"gateOr", "gateAnd", "flexArrow", "flexArrowBoth"}

func gateOutline(r Rect, sh string) []Pt {
	const n = 32
	a := make([]Pt, 0, 2*n+2)
	for i := 0; i <= n; i++ {
		t := float64(i) / n
		a = append(a, Pt{r.X + r.W*math.Sin(math.Pi*t), r.Y + r.H*(1-math.Cos(math.Pi*t))/2})
	}
	if sh == "gateOr" {
		for i := n - 1; i > 0; i-- {
			t := float64(i) / n
			a = append(a, Pt{r.X + r.W*.25*math.Sin(math.Pi*t), r.Y + r.H*t})
		}
	}
	return a
}
func flexCell(c *Cell) bool { return c != nil && c.Edge && styleValue(c.Style, "shape") == "flexArrow" }
func fillable(c *Cell) bool { return c != nil && (c.Vertex && !freehandCell(c) || flexCell(c)) }
func flexID(sh string) bool { return sh == "flexArrow" || sh == "flexArrowBoth" }
func flexStyle(sh string) string {
	st := "shape=flexArrow;endArrow=classic;html=1;rounded=0;defaultLabelBackgroundColor=page;labelPadding=0 4;"
	if sh == "flexArrowBoth" {
		st += "startArrow=classic;"
	}
	return st
}

// For two endpoints, construct one filled closed outline. Head widths and
// capped sizes are approximate; unknown markers are handled by the ordinary
// connector fallback, not rewritten. No per-edge raster buffer is needed.
func flexOutline(path []Pt, st map[string]string, scale float64) []Pt {
	if len(path) != 2 || scale <= 0 {
		return nil
	}
	a, b := path[0], path[1]
	dx, dy := b.X-a.X, b.Y-a.Y
	l := math.Hypot(dx, dy)
	if l < .001 {
		return nil
	}
	start, end := st["startArrow"], st["endArrow"]
	if end == "" {
		end = "classic"
	}
	if start != "" && start != "none" && start != "classic" || end != "none" && end != "classic" {
		return nil
	}
	ux, uy := dx/l, dy/l
	half := math.Min(4.5*scale, l*.12)
	point := func(x, y float64) Pt { return Pt{a.X + ux*x - uy*y, a.Y + uy*x + ux*y} }
	h0, h1 := 0., 0.
	if start == "classic" {
		h0 = math.Min(3*limit(num(st["startSize"], 6), 0, 40)*scale, l*.4)
	}
	if end == "classic" {
		h1 = math.Min(3*limit(num(st["endSize"], 6), 0, 40)*scale, l*.4)
	}
	cap0, cap1 := h0/2+half, h1/2+half
	var p []Pt
	if h0 > 0 {
		p = append(p, a, point(h0, -cap0), point(h0, -half))
	} else {
		p = append(p, point(0, -half))
	}
	if h1 > 0 {
		p = append(p, point(l-h1, -half), point(l-h1, -cap1), b, point(l-h1, cap1), point(l-h1, half))
	} else {
		p = append(p, point(l, -half), point(l, half))
	}
	if h0 > 0 {
		p = append(p, point(h0, half), point(h0, cap0))
	} else {
		p = append(p, point(0, half))
	}
	return p
}
func flexRectPath(r Rect) []Pt { return []Pt{{r.X, r.Y + r.H}, {r.X + r.W, r.Y}} }
func (s *Session) addFlex(sh string, r Rect) string {
	g := s.graph()
	layer := s.activeLayer(g)
	if !flexID(sh) || s.ReadOnly || !g.layerEditable(layer) {
		return ""
	}
	page := s.page()
	id := page.id()
	n := elem("mxCell", map[string]string{"id": id, "parent": layer, "edge": "1", "style": flexStyle(sh), "value": ""})
	geo := elem("mxGeometry", map[string]string{"as": "geometry", "relative": "1", "width": fmtNum(r.W), "height": fmtNum(r.H)})
	for i, q := range flexRectPath(r) {
		as := []string{"sourcePoint", "targetPoint"}[i]
		geo.Kids = append(geo.Kids, elem("mxPoint", map[string]string{"as": as, "x": fmtNum(q.X), "y": fmtNum(q.Y)}))
	}
	n.Kids = []*Node{geo}
	root := page.Model.child("root")
	root.Kids = append(root.Kids, n)
	return id
}

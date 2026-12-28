package main

import "math"

// Alternate bounds are a real mxGeometry child, not a synthetic style.
// If the node is present all four values must be finite and sensible.
func alternateBounds(c *Cell) (*Node, Rect, bool) {
	if c == nil || c.G == nil {
		return nil, Rect{}, false
	}
	var n *Node
	for _, k := range c.G.Kids {
		if k.Kind == 0 && k.get("as") == "alternateBounds" {
			if n != nil || k.Name.Local != "mxRectangle" {
				return nil, Rect{}, false
			}
			n = k
		}
	}
	if n == nil {
		return nil, Rect{}, true
	}
	r := Rect{num(n.get("x"), math.NaN()), num(n.get("y"), math.NaN()), num(n.get("width"), math.NaN()), num(n.get("height"), math.NaN())}
	if !validFoldRect(r) {
		return nil, Rect{}, false
	}
	return n, r, true
}
func validFoldRect(r Rect) bool {
	for _, v := range []float64{r.X, r.Y, r.W, r.H} {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
			return false
		}
	}
	return r.W > 0 && r.H > 0
}
func (c *Cell) setPosition(k string, v float64) {
	c.G.set(k, fmtNum(v))
	if lane(c) && (k == "x" || k == "y") {
		if n, _, ok := alternateBounds(c); ok && n != nil {
			n.set(k, fmtNum(v))
		}
	}
}
func firstFoldSize(c *Cell) Rect {
	st := styleMap(c.Style)
	r := c.Rect
	w, h := 90., 84.
	d := laneHeader(r, st, 1)
	if d > 0 {
		// Caption sizing is independent native text measurement, not
		// vendor CSS/font metrics. Stored alternate bounds are exact.
		caption := math.Max(54, math.Ceil(measure(literalLabel(c.Value), int(limit(num(st["fontSize"], 12), 6, 40)))+34))
		if st["horizontal"] == "0" {
			w, h = math.Max(d, 32), caption
		} else {
			w, h = caption, math.Max(d, 26)
		}
	}
	return Rect{r.X, r.Y, math.Min(r.W, w), math.Min(r.H, h)}
}
func foldable(g *graphIndex, c *Cell) bool {
	if !lane(c) || !g.editable(c.ID) || c.Relative || c.G == nil || hasTransformStyle(c.Style) || !validFoldRect(c.Rect) || styleValue(c.Style, "collapsible") == "0" || len(g.children[c.ID]) == 0 {
		return false
	}
	if v := styleValue(c.Style, "childLayout"); v != "" && v != "stackLayout" {
		return false
	}
	for id, n := c.Parent, 0; id != "" && n < 128; n++ {
		p := g.cells[id]
		if p == nil || layerCell(p) {
			break
		}
		if p.Relative || hasTransformStyle(p.Style) || laneCollapsed(p) || styleValue(p.Style, "childLayout") != "" {
			return false
		}
		id = p.Parent
	}
	n, _, ok := alternateBounds(c)
	if !ok || (laneCollapsed(c) && n == nil) {
		return false
	}
	if !laneCollapsed(c) && n == nil && listLane(c) && !simpleList(g, c) {
		return false
	}
	return true
}
func (s *Session) toggleFold(id string) bool {
	g := s.graph()
	c := g.cells[id]
	if s.ReadOnly || !foldable(g, c) {
		return false
	}
	n, _, _ := alternateBounds(c)
	w, h := "", ""
	if n == nil {
		alt := firstFoldSize(c)
		w, h = fmtNum(alt.W), fmtNum(alt.H)
		n = elem("mxRectangle", map[string]string{"as": "alternateBounds"})
		c.G.Kids = append(c.G.Kids, n)
	} else {
		w, h = n.get("width"), n.get("height")
	}
	// Preserve exact stored numeric strings rather than rounding imported
	// dimensions. Active position is not swapped, and alternate position
	// follows the current parent location.
	x, y := c.G.get("x"), c.G.get("y")
	if x == "" {
		x = "0"
	}
	if y == "" {
		y = "0"
	}
	n.set("x", x)
	n.set("y", y)
	n.set("width", c.G.get("width"))
	n.set("height", c.G.get("height"))
	c.G.set("width", w)
	c.G.set("height", h)
	if laneCollapsed(c) {
		c.Node.unset("collapsed")
	} else {
		c.Node.set("collapsed", "1")
	}
	s.Selected = map[string]bool{id: true}
	return true
}
func foldIcon(r Rect) Rect {
	if r.W < 15 || r.H < 15 {
		return Rect{}
	}
	return Rect{r.X + 4, r.Y + 4, 11, 11}
}
func (s *Session) foldControl(q Pt) bool {
	g := s.graph()
	for i := len(g.order) - 1; i >= 0; i-- {
		c := g.order[i]
		if !foldable(g, c) {
			continue
		}
		r := foldIcon(s.screenRect(absRect(c, g.cells)))
		if r.W > 0 && r.contains(q.X, q.Y) {
			s.change(func() { s.toggleFold(c.ID) })
			return true
		}
	}
	return false
}
func (s *Session) foldAction(id string) bool {
	if id != "toggleFold" {
		return false
	}
	s.change(func() { s.toggleFold(s.only()) })
	return true
}
func drawFoldIcon(p Painter, r Rect, c *Cell) {
	q := foldIcon(r)
	if q.W == 0 {
		return
	}
	p.rect(q, white)
	p.stroke(rectPts(q), 1, uiDark, true, false)
	p.line(Pt{q.X + 2.5, q.Y + q.H/2}, Pt{q.X + q.W - 2.5, q.Y + q.H/2}, 1, uiDark)
	if laneCollapsed(c) {
		p.line(Pt{q.X + q.W/2, q.Y + 2.5}, Pt{q.X + q.W/2, q.Y + q.H - 2.5}, 1, uiDark)
	}
}

func explicitlyHidden(c *Cell) bool {
	return c.Node.get("visible") == "0" || c.Node.get("visible") == "false" || c.Outer.get("visible") == "0" || c.Outer.get("visible") == "false"
}

// A hidden child can project only through a visible folded swimlane, not
// through explicit visibility, a hidden layer, or malformed ancestry.
func visibleFoldTerminal(g *graphIndex, c *Cell) (*Cell, bool) {
	if c == nil || !c.Vertex || explicitlyHidden(c) {
		return nil, false
	}
	if g.visible[c.ID] {
		return c, true
	}
	seen := map[string]bool{c.ID: true}
	for id, n := c.Parent, 0; id != "" && n < 128; n++ {
		p := g.cells[id]
		if p == nil || seen[id] || explicitlyHidden(p) {
			return nil, false
		}
		seen[id] = true
		if laneCollapsed(p) && g.visible[p.ID] {
			return p, true
		}
		id = p.Parent
	}
	return nil, false
}
func proxyAnchorSafe(st map[string]string, prefix string) bool {
	if st[prefix+"Port"] != "" || st[prefix+"Perimeter"] == "0" || num(st[prefix+"Dx"], 0) != 0 || num(st[prefix+"Dy"], 0) != 0 {
		return false
	}
	x, y := st[prefix+"X"], st[prefix+"Y"]
	if x == "" && y == "" {
		return true
	}
	a, b := num(x, -1), num(y, -1)
	return ((a == 0 || a == 1) && b == .5) || ((b == 0 || b == 1) && a == .5)
}
func foldEdgeProjection(g *graphIndex, e *Cell) ([2]string, bool) {
	var ids [2]string
	a, b := g.cells[e.Source], g.cells[e.Target]
	if !g.visible[e.ID] || !layerCell(g.cells[e.Parent]) || a == nil || b == nil {
		return ids, false
	}
	st := styleMap(e.Style)
	// Only the observed basic orthogonal connector, without explicit
	// waypoints/curves/custom port geometry, is preview-projected.
	if st["edgeStyle"] != "orthogonalEdgeStyle" || st["shape"] != "" || st["curved"] == "1" || st["rounded"] == "1" || st["sourcePort"] != "" || st["targetPort"] != "" || e.G == nil || len(explicitWaypoints(e)) > 0 {
		return ids, false
	}
	for _, n := range e.G.Kids {
		if n.Kind == 0 {
			return ids, false
		}
	}
	pa, ok := visibleFoldTerminal(g, a)
	pb, ok2 := visibleFoldTerminal(g, b)
	if !ok || !ok2 || pa == nil || pb == nil || pa.ID == pb.ID {
		return ids, false
	}
	if pa.ID != a.ID && !proxyAnchorSafe(st, "exit") || pb.ID != b.ID && !proxyAnchorSafe(st, "entry") {
		return ids, false
	}
	if pa.ID == a.ID && pb.ID == b.ID {
		return ids, false
	}
	return [2]string{pa.ID, pb.ID}, true
}
func edgeDisplayPath(e *Cell, g *graphIndex) []Pt {
	if pair, ok := g.projected[e.ID]; ok {
		c := *e
		c.Source, c.Target = pair[0], pair[1]
		return edgePath(&c, g.cells)
	}
	return edgePath(e, g.cells)
}

package main

import (
	"math"
	"strings"
)

func (n *Node) unset(key string) {
	for i := len(n.Attr) - 1; i >= 0; i-- {
		if n.Attr[i].Name.Space == "" && n.Attr[i].Name.Local == key {
			n.Attr = append(n.Attr[:i], n.Attr[i+1:]...)
		}
	}
}
func clearAnchor(c *Cell, prefix string) {
	parts := strings.Split(c.Node.get("style"), ";")
	out := parts[:0]
	for _, part := range parts {
		k, _, _ := strings.Cut(part, "=")
		switch k {
		case prefix + "X", prefix + "Y", prefix + "Dx", prefix + "Dy", prefix + "Perimeter":
			continue
		}
		out = append(out, part)
	}
	c.Node.set("style", strings.Join(out, ";"))
}
func pointAttr(c *Cell, kind string) *Node {
	if c.G != nil {
		for _, n := range c.G.Kids {
			if n.Name.Local == "mxPoint" && n.get("as") == kind {
				return n
			}
		}
	}
	return nil
}
func setFreePoint(c *Cell, kind string, q Pt) {
	n := pointAttr(c, kind)
	if n == nil {
		n = elem("mxPoint", map[string]string{"as": kind})
		c.G.Kids = append(c.G.Kids, n)
	}
	n.set("x", fmtNum(q.X))
	n.set("y", fmtNum(q.Y))
}
func removeFreePoint(c *Cell, kind string) {
	if c.G == nil {
		return
	}
	out := c.G.Kids[:0]
	for _, n := range c.G.Kids {
		if n.Name.Local == "mxPoint" && n.get("as") == kind {
			continue
		}
		out = append(out, n)
	}
	c.G.Kids = out
}
func (s *Session) editableEdge(g *graphIndex, c *Cell) bool {
	return c != nil && c.Edge && c.G != nil && !s.ReadOnly && g.editable(c.ID) && layerCell(g.cells[c.Parent])
}
func (s *Session) startEdgeControl(q Pt, g *graphIndex, c *Cell) bool {
	if !s.editableEdge(g, c) {
		return false
	}
	path := edgePath(c, g.cells)
	if len(path) < 2 {
		return false
	}
	for _, a := range []struct {
		end string
		p   Pt
	}{{"source", path[0]}, {"target", path[len(path)-1]}} {
		if near(q, s.screen(a.p), 8) {
			s.DragMode = "endpoint"
			s.WaypointEdge = c.ID
			s.EndpointEnd = a.end
			s.Pointer = q
			s.Before = s.data()
			s.BeforePage = s.Page
			return true
		}
	}
	// Explicit handles take priority over segment midpoints.
	for i, k := range explicitWaypoints(c) {
		if near(q, s.screen(pointFrom(k)), 7) {
			s.DragMode = "waypoint"
			s.WaypointEdge = c.ID
			s.WaypointIndex = i
			s.Before = s.data()
			s.BeforePage = s.Page
			return true
		}
	}
	if styleValue(c.Style, "edgeStyle") != "orthogonalEdgeStyle" || len(path) > 1024 || !simpleSegmentPoints(c) {
		return false
	}
	for i := 1; i < len(path); i++ {
		a, b := s.screen(path[i-1]), s.screen(path[i])
		if math.Hypot(a.X-b.X, a.Y-b.Y) < 28 {
			continue
		}
		if near(q, Pt{(a.X + b.X) / 2, (a.Y + b.Y) / 2}, 7) {
			s.DragMode = "segment"
			s.WaypointEdge = c.ID
			s.SegmentIndex = i
			s.SegmentPath = path
			s.Before = s.data()
			s.BeforePage = s.Page
			return true
		}
	}
	return false
}
func (s *Session) finishEndpoint(q Pt) {
	if !s.canvasRect().contains(q.X, q.Y) {
		return
	}
	g := s.graph()
	edge := g.cells[s.WaypointEdge]
	if !s.editableEdge(g, edge) {
		return
	}
	world := s.world(q)
	kind := s.EndpointEnd
	prefix := "exit"
	if kind == "target" {
		prefix = "entry"
	}
	var target *Cell
	for i := len(g.order) - 1; i >= 0; i-- {
		c := g.order[i]
		if c.Vertex && !group(c) && g.visible[c.ID] && shapeHit(c, absRect(c, g.cells), world) {
			if !g.editable(c.ID) || c.Node.get("connectable") == "0" || tablePart(c) {
				return
			}
			target = c
			break
		}
	}
	if target != nil && ((kind == "source" && target.ID == edge.Target) || (kind == "target" && target.ID == edge.Source)) {
		return
	}
	// Keep endpoint owner and opposite terminal intact; stale old-terminal
	// constraints must not be applied to the newly attached shape.
	clearAnchor(edge, prefix)
	if target == nil {
		edge.Node.unset(kind)
		setFreePoint(edge, kind+"Point", Pt{s.snap(world.X), s.snap(world.Y)})
		return
	}
	edge.Node.set(kind, target.ID)
	removeFreePoint(edge, kind+"Point")
	r := absRect(target, g.cells)
	// Near one of the four side midpoints, explicitly fix the anchor. Dropping
	// in the body is a floating connection (no entry/exit constraint).
	p := nearestCellPort(target, s.screenRect(r), q)
	if near(q, p.Anchor, 12) {
		updateStyle(edge, prefix+"X", fmtNum(p.Frac.X))
		updateStyle(edge, prefix+"Y", fmtNum(p.Frac.Y))
	}
}
func simpleSegmentPoints(c *Cell) bool {
	for _, n := range explicitWaypoints(c) {
		if len(n.Kids) != 0 {
			return false
		}
		for _, a := range n.Attr {
			if a.Name.Space != "" || (a.Name.Local != "x" && a.Name.Local != "y") {
				return false
			}
		}
	}
	return true
}
func setWaypoints(c *Cell, pts []Pt) {
	var a *Node
	for _, n := range c.G.Kids {
		if n.Name.Local == "Array" && n.get("as") == "points" {
			a = n
			break
		}
	}
	if a == nil {
		a = elem("Array", map[string]string{"as": "points"})
		c.G.Kids = append(c.G.Kids, a)
	}
	var out []*Node
	for _, n := range a.Kids {
		if n.Name.Local != "mxPoint" {
			out = append(out, n)
		}
	}
	for _, p := range pts {
		out = append(out, elem("mxPoint", map[string]string{"x": fmtNum(p.X), "y": fmtNum(p.Y)}))
	}
	a.Kids = out
}
func (s *Session) applySegment(q Pt) {
	g := s.graph()
	c := g.cells[s.WaypointEdge]
	i := s.SegmentIndex
	p := s.SegmentPath
	if !s.editableEdge(g, c) || i < 1 || i >= len(p) {
		return
	}
	a, b := p[i-1], p[i]
	dx, dy := q.X-s.Start.X, q.Y-s.Start.Y
	if math.Abs(a.Y-b.Y) < .01 {
		a.Y = s.snap(a.Y + dy)
		b.Y = a.Y
	} else if math.Abs(a.X-b.X) < .01 {
		a.X = s.snap(a.X + dx)
		b.X = a.X
	} else {
		return
	}
	// Use the original full route and preserve the terminal positions. When
	// shifting a terminal-adjacent segment add a bend rather than moving it.
	var out []Pt
	out = append(out, p[:i-1]...)
	if i == 1 {
		out = append(out, p[0])
	}
	out = append(out, a, b)
	if i == len(p)-1 {
		out = append(out, p[len(p)-1])
	}
	out = append(out, p[i+1:]...)
	unique := out[:0]
	for _, v := range out {
		if len(unique) == 0 || unique[len(unique)-1] != v {
			unique = append(unique, v)
		}
	}
	if len(unique) < 2 {
		return
	}
	setWaypoints(c, unique[1:len(unique)-1])
}
func drawEdgeControls(p Painter, s *Session, c *Cell, g *graphIndex) {
	if !s.editableEdge(g, c) {
		return
	}
	path := edgePath(c, g.cells)
	if len(path) < 2 {
		return
	}
	if styleValue(c.Style, "edgeStyle") == "orthogonalEdgeStyle" && len(path) <= 1024 && simpleSegmentPoints(c) {
		for i := 1; i < len(path); i++ {
			a, b := s.screen(path[i-1]), s.screen(path[i])
			if math.Hypot(a.X-b.X, a.Y-b.Y) < 28 {
				continue
			}
			q := Pt{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
			p.poly(shapePts(Rect{q.X - 3, q.Y - 3, 6, 6}, "ellipse"), uiAccent)
		}
	}
	for _, k := range explicitWaypoints(c) {
		q := s.screen(pointFrom(k))
		p.rect(Rect{q.X - 4, q.Y - 4, 8, 8}, white)
		p.stroke(rectPts(Rect{q.X - 4, q.Y - 4, 8, 8}), 1.4, uiAccent, true, false)
	}
	for _, a := range []struct {
		id string
		p  Pt
	}{{c.Source, path[0]}, {c.Target, path[len(path)-1]}} {
		q := s.screen(a.p)
		col := uiAccent
		if g.cells[a.id] != nil {
			col = parseColor("#199955", uiAccent)
		}
		p.poly(shapePts(Rect{q.X - 5, q.Y - 5, 10, 10}, "ellipse"), white)
		p.stroke(shapePts(Rect{q.X - 5, q.Y - 5, 10, 10}, "ellipse"), 1.6, col, true, false)
	}
}

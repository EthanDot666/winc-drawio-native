package main

import (
	"image/color"
	"math"
)

type resizeHandle struct {
	Name string
	At   Pt
}

func resizeHandles(r Rect) []resizeHandle {
	return []resizeHandle{{"nw", Pt{r.X, r.Y}}, {"n", Pt{r.X + r.W/2, r.Y}}, {"ne", Pt{r.X + r.W, r.Y}}, {"e", Pt{r.X + r.W, r.Y + r.H/2}}, {"se", Pt{r.X + r.W, r.Y + r.H}}, {"s", Pt{r.X + r.W/2, r.Y + r.H}}, {"sw", Pt{r.X, r.Y + r.H}}, {"w", Pt{r.X, r.Y + r.H/2}}}
}
func near(a, b Pt, distance float64) bool {
	return math.Abs(a.X-b.X) <= distance && math.Abs(a.Y-b.Y) <= distance
}
func resized(r Rect, side string, dx, dy float64) Rect {
	left, top, right, bottom := r.X, r.Y, r.X+r.W, r.Y+r.H
	switch side {
	case "nw", "w", "sw":
		left = math.Min(right-12, left+dx)
	case "ne", "e", "se":
		right = math.Max(left+12, right+dx)
	}
	switch side {
	case "nw", "n", "ne":
		top = math.Min(bottom-12, top+dy)
	case "sw", "s", "se":
		bottom = math.Max(top+12, bottom+dy)
	}
	return Rect{left, top, right - left, bottom - top}
}
func (c *Cell) setRect(r Rect) {
	if c.G == nil || c.Relative || !c.Vertex {
		return
	}
	c.G.set("x", fmtNum(r.X))
	c.G.set("y", fmtNum(r.Y))
	c.G.set("width", fmtNum(r.W))
	c.G.set("height", fmtNum(r.H))
}

type port struct {
	Side       string
	Anchor, At Pt
	Frac       Pt
}

func ports(r Rect) []port {
	return []port{{"n", Pt{r.X + r.W/2, r.Y}, Pt{r.X + r.W/2, r.Y - 16}, Pt{.5, 0}},
		{"e", Pt{r.X + r.W, r.Y + r.H/2}, Pt{r.X + r.W + 16, r.Y + r.H/2}, Pt{1, .5}},
		{"s", Pt{r.X + r.W/2, r.Y + r.H}, Pt{r.X + r.W/2, r.Y + r.H + 16}, Pt{.5, 1}},
		{"w", Pt{r.X, r.Y + r.H/2}, Pt{r.X - 16, r.Y + r.H/2}, Pt{0, .5}}}
}
func nearestPort(r Rect, q Pt) port {
	best := ports(r)[0]
	d := math.Inf(1)
	for _, b := range ports(r) {
		if v := math.Hypot(q.X-b.Anchor.X, q.Y-b.Anchor.Y); v < d {
			best = b
			d = v
		}
	}
	return best
}
func (s *Session) portOwner(m map[string]*Cell) *Cell {
	if s.Doc == nil || s.ReadOnly || s.Tool != "select" || s.DragMode != "" || !s.canInsert() {
		return nil
	}
	g := s.graph()
	if c := m[s.HoverCell]; c != nil && c.Vertex && !c.Relative && g.editable(c.ID) && !group(c) && !tablePart(c) {
		return c
	}
	if c := m[s.only()]; c != nil && c.Vertex && !c.Relative && g.editable(c.ID) && !group(c) && !tablePart(c) {
		return c
	}
	return nil
}
func (s *Session) startControl(q Pt, m map[string]*Cell) bool {
	if c := m[s.only()]; c != nil && s.graph().editable(c.ID) && !tablePart(c) {
		if validListRow(s.graph(), c) {
			for _, h := range rowHandles(s.screenRect(absRect(c, m))) {
				if near(q, h.At, 6) {
					s.startListDrag(c, "list-resize", h.Name)
					return true
				}
			}
		}
		if c.Vertex && !c.Relative && !group(c) && !lane(c) && !listRow(s.graph(), c) {
			if layerCell(s.graph().cells[c.Parent]) {
				st := styleMap(c.Style)
				sh, _ := shapeFromStyle(st)
				for _, h := range adjustableHandles(absRect(c, m), st, sh) {
					if near(q, s.screen(h.At), 6) {
						s.DragMode = "shape-adjust"
						s.AdjustID = c.ID
						s.AdjustHandle = h.Name
						s.AdjustStart = h.At
						s.Before = s.data()
						s.BeforePage = s.Page
						return true
					}
				}
			}
			for _, h := range transformedHandles(c, s.screenRect(absRect(c, m))) {
				if near(q, h.At, 6) {
					s.DragMode = "resize"
					s.ResizeSide = h.Name
					s.Before = s.data()
					s.BeforePage = s.Page
					s.StartRects = map[string]Rect{c.ID: c.Rect}
					return true
				}
			}
		}
		if c.Edge && s.startEdgeControl(q, s.graph(), c) {
			return true
		}
	}
	if c := s.portOwner(m); c != nil {
		for _, p := range cellPorts(c, s.screenRect(absRect(c, m))) {
			if near(q, p.At, 9) {
				s.DragMode = "quicklink"
				s.LinkFrom = c.ID
				s.LinkPort = p.Frac
				s.Pointer = q
				s.Selected = map[string]bool{c.ID: true}
				return true
			}
		}
	}
	return false
}
func explicitWaypoints(c *Cell) []*Node {
	var out []*Node
	if c.G != nil {
		for _, n := range c.G.Kids {
			if n.Name.Local == "Array" && n.get("as") == "points" {
				for _, k := range n.Kids {
					if k.Name.Local == "mxPoint" {
						out = append(out, k)
					}
				}
			}
		}
	}
	return out
}
func (s *Session) applyWaypoint(q Pt) {
	c := cellMap(s.page())[s.WaypointEdge]
	if c == nil || !s.graph().editable(c.ID) {
		return
	}
	way := explicitWaypoints(c)
	if s.WaypointIndex < 0 || s.WaypointIndex >= len(way) {
		return
	}
	way[s.WaypointIndex].set("x", fmtNum(s.snap(q.X)))
	way[s.WaypointIndex].set("y", fmtNum(s.snap(q.Y)))
}
func (s *Session) finishQuickLink(q Pt) {
	from := s.LinkFrom
	target := s.hit(q.X, q.Y)
	m := cellMap(s.page())
	a, b := m[from], m[target]
	if !s.canvasRect().contains(q.X, q.Y) || a == nil || b == nil || !b.Vertex || from == target {
		s.LinkFrom = ""
		s.Message = s.tr("Drag a connector onto another shape", "将连接线拖到另一个图形")
		return
	}
	dst := nearestCellPort(b, s.screenRect(absRect(b, m)), q)
	s.change(func() {
		id := s.addEdge(from, target)
		if id == "" {
			return
		}
		c := cellMap(s.page())[id]
		for k, v := range map[string]float64{"exitX": s.LinkPort.X, "exitY": s.LinkPort.Y, "entryX": dst.Frac.X, "entryY": dst.Frac.Y} {
			updateStyle(c, k, fmtNum(v))
		}
		s.Selected = map[string]bool{id: true}
	})
	s.LinkFrom = ""
}
func (s *Session) snap(v float64) float64 {
	if !s.Grid || s.Doc == nil {
		return v
	}
	step := gridSpacing(s.page())
	return math.Round(v/step) * step
}
func (s *Session) placePalette(shape string, center Pt, stagger bool) {
	size := shapeSize(shape)
	r := Rect{s.snap(center.X - size.W/2), s.snap(center.Y - size.H/2), size.W, size.H}
	// Repeated click-insert will be staggered rather than hiding the prior shape.
	if stagger {
		m := cellMap(s.page())
		for _, c := range m {
			if c.Vertex {
				a := absRect(c, m)
				if math.Abs(a.X-r.X) < .01 && math.Abs(a.Y-r.Y) < .01 {
					r.X += 20
					r.Y += 20
				}
			}
		}
	}
	s.change(func() {
		var id string
		if shape == "listItem" {
			id = s.appendListAt(center, stagger)
		} else if flexID(shape) {
			id = s.addFlex(shape, r)
		} else {
			parent := ""
			local := r
			if !stagger {
				var ok bool
				parent, local, ok = s.dropLane(r)
				if !ok {
					s.Message = s.tr("Unsupported or locked container drop", "不支持的容器或容器已锁定")
					return
				}
			}
			if containerID(shape) {
				id = s.addContainer(shape, local, parent)
			} else {
				id = s.addVertex(shape, "", local)
				if parent != "" && id != "" {
					s.graph().cells[id].Node.set("parent", parent)
				}
			}
		}
		if id != "" {
			s.Selected = map[string]bool{id: true}
		}
	})
	s.Tool = "select"
}
func drawInteraction(p Painter, s *Session) {
	if s.Doc == nil || (s.DragMode == "" && s.HoverCell == "" && len(s.Selected) == 0) {
		return
	}
	m := s.graph().cells
	if s.DragMode == "list-reorder" {
		g := s.graph()
		c := g.cells[s.ListRowID]
		if _, y, ok := listDestination(g, c, s.listDragPoint(s.world(s.Pointer))); ok {
			r := s.screenRect(absRect(g.cells[c.Parent], g.cells))
			yy := s.screen(Pt{0, y}).Y
			p.line(Pt{r.X, yy}, Pt{r.X + r.W, yy}, 2, uiAccent)
		}
		return
	}
	if s.DragMode == "list-resize" {
		r := s.ListStartRect
		v := s.listResizeValue(s.world(s.Pointer))
		if s.ListResizeKey == "width" {
			r.W = v
		} else {
			r.H = v
		}
		p.stroke(rectPts(s.screenRect(r)), 1.5, uiAccent, true, true)
		return
	}
	if s.DragMode == "quicklink" {
		if c := m[s.LinkFrom]; c != nil {
			r := s.screenRect(absRect(c, m))
			a := fixedAnchor(c, r, s.LinkPort.X, s.LinkPort.Y, 0, 0)
			b := s.Pointer
			mid := (a.X + b.X) / 2
			p.stroke([]Pt{a, {mid, a.Y}, {mid, b.Y}, b}, 1.5, uiAccent, false, true)
			arrow(p, Pt{mid, b.Y}, b, uiAccent)
		}
		return
	}
	if s.DragMode != "" {
		return
	}
	if c := m[s.only()]; c != nil && c.Edge {
		drawEdgeControls(p, s, c, s.graph())
	}
	if c := s.portOwner(m); c != nil {
		r := s.screenRect(absRect(c, m))
		if r.W < 18 || r.H < 18 {
			return
		}
		for _, port := range cellPorts(c, r) {
			if !s.canvasRect().contains(port.At.X, port.At.Y) {
				continue
			}
			color := color.NRGBA{56, 145, 183, 255}
			q := port.At
			a := Pt{(port.Anchor.X + q.X) / 2, (port.Anchor.Y + q.Y) / 2}
			p.line(a, q, 1.5, color)
			arrow(p, a, q, color)
		}
	}
}

// Native shape buttons arm an ordinary drawing gesture. Drag dimensions
// remain world coordinates and the same safe parent/drop rules still apply.
func (s *Session) placeNativeRect(shape string, r Rect) {
	s.change(func() {
		parent, local, ok := s.dropLane(r)
		if !ok {
			s.Message = s.tr("Unsupported or locked container drop", "不支持的容器或容器已锁定")
			return
		}
		id := s.addVertex(shape, "", local)
		if id != "" {
			if parent != "" {
				if c := s.graph().cells[id]; c != nil {
					c.Node.set("parent", parent)
				}
			}
			s.Selected = map[string]bool{id: true}
		}
	})
	s.Tool = "select"
}

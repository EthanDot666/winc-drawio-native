package main

import (
	"math"
	"strings"
)

// Stack order is the sibling XML order observed in the real editor. Reflow
// changes only known y/width/height fields and never recreates a row or edge.
func validListRow(g *graphIndex, c *Cell) bool {
	return listRow(g, c) && simpleList(g, g.cells[c.Parent])
}
func rowHandles(r Rect) []resizeHandle {
	return []resizeHandle{{"height", Pt{r.X + r.W/2, r.Y + r.H}}, {"width", Pt{r.X + r.W, r.Y + r.H/2}}}
}
func listGeometrySet(n *Node, k string, value, current float64) {
	if math.Abs(value-current) > .0001 {
		n.set(k, fmtNum(value))
	}
}
func reflowList(c *Cell, rows []*Cell, width float64) {
	y := 30.
	for _, r := range rows {
		listGeometrySet(r.G, "y", y, r.Rect.Y)
		listGeometrySet(r.G, "width", width, r.Rect.W)
		y += r.Rect.H
	}
	listGeometrySet(c.G, "width", width, c.Rect.W)
	listGeometrySet(c.G, "height", y, c.Rect.H)
}
func (s *Session) resizeListRow(id, key string, value float64) bool {
	g := s.graph()
	row := g.cells[id]
	if s.ReadOnly || !validListRow(g, row) || math.IsNaN(value) || math.IsInf(value, 0) {
		return false
	}
	c := g.cells[row.Parent]
	rows := g.children[c.ID]
	if key == "width" {
		value = limit(value, 24, 4000)
		reflowList(c, rows, value)
		return true
	}
	if key == "height" {
		value = limit(value, 12, math.Min(3000, 29999-c.Rect.H+row.Rect.H))
		listGeometrySet(row.G, "height", value, row.Rect.H)
		row.Rect.H = value
		reflowList(c, rows, c.Rect.W)
		return true
	}
	return false
}

// Destination index among the remaining rows, measured by sibling centers.
// Drop outside the same list is a no-op, never an unverified reparent.
func listDestination(g *graphIndex, row *Cell, p Pt) (int, float64, bool) {
	if !validListRow(g, row) {
		return 0, 0, false
	}
	c := g.cells[row.Parent]
	r := absRect(c, g.cells)
	if !laneBodyRect(r, styleMap(c.Style), 1).contains(p.X, p.Y) {
		return 0, 0, false
	}
	index := 0
	for _, v := range g.children[c.ID] {
		if v.ID == row.ID {
			continue
		}
		if p.Y < r.Y+v.Rect.Y+v.Rect.H/2 {
			return index, r.Y + v.Rect.Y, true
		}
		index++
	}
	return index, r.Y + r.H, true
}
func (s *Session) reorderListRow(id string, index int) bool {
	g := s.graph()
	row := g.cells[id]
	if s.ReadOnly || !validListRow(g, row) {
		return false
	}
	parent := g.cells[row.Parent]
	rows := g.children[parent.ID]
	if index < 0 || index >= len(rows) {
		return false
	}
	old := -1
	rest := make([]*Cell, 0, len(rows)-1)
	for i, c := range rows {
		if c.ID == row.ID {
			old = i
		} else {
			rest = append(rest, c)
		}
	}
	if old < 0 || old == index {
		return old >= 0
	}
	next := append(append(append([]*Cell{}, rest[:index]...), row), rest[index:]...)
	root := s.page().Model.child("root")
	// Reorder only existing row slots; unrelated elements/comments remain.
	set := map[*Node]bool{}
	for _, r := range rows {
		set[r.Outer] = true
	}
	var slots []int
	for i, n := range root.Kids {
		if set[n] {
			slots = append(slots, i)
		}
	}
	if len(slots) != len(next) {
		return false
	}
	for i, k := range slots {
		root.Kids[k] = next[i].Outer
	}
	reflowList(parent, next, parent.Rect.W)
	return true
}
func idChar(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b == '_' || b == '-'
}
func textReferencesID(v, id string) bool {
	for off := 0; off < len(v); {
		i := strings.Index(v[off:], id)
		if i < 0 {
			return false
		}
		i += off
		end := i + len(id)
		if (i == 0 || !idChar(v[i-1])) && (end == len(v) || !idChar(v[end])) {
			return true
		}
		off = i + 1
	}
	return false
}
func nodeReferencesID(n, skip *Node, id string) bool {
	if n == nil || n == skip {
		return false
	}
	for _, a := range n.Attr {
		if textReferencesID(a.Value, id) {
			return true
		}
	}
	if textReferencesID(n.Text, id) {
		return true
	}
	for _, k := range n.Kids {
		if nodeReferencesID(k, skip, id) {
			return true
		}
	}
	return false
}
func (s *Session) listRowDeleteAllowed(g *graphIndex, row *Cell) bool {
	if s.ReadOnly || !validListRow(g, row) || row.ID == "" || len(g.children[row.Parent]) <= 1 {
		return false
	}
	// Incoming edge, port and recognizable unknown references block deletion.
	// Scan decoded models too, so compressed pages are not silently skipped.
	if nodeReferencesID(s.Doc.Root, row.Outer, row.ID) {
		return false
	}
	for _, p := range s.Doc.Pages {
		if nodeReferencesID(p.Model, row.Outer, row.ID) {
			return false
		}
	}
	return true
}
func (s *Session) deleteListRow(id string) bool {
	g := s.graph()
	row := g.cells[id]
	if !s.listRowDeleteAllowed(g, row) {
		return false
	}
	parent := g.cells[row.Parent]
	rows := g.children[parent.ID]
	root := s.page().Model.child("root")
	var next []*Cell
	for _, r := range rows {
		if r.ID != id {
			next = append(next, r)
		}
	}
	out := root.Kids[:0]
	for _, n := range root.Kids {
		if n != row.Outer {
			out = append(out, n)
		}
	}
	root.Kids = out
	reflowList(parent, next, parent.Rect.W)
	return true
}
func (s *Session) startListDrag(c *Cell, mode, key string) {
	s.DragMode = mode
	s.ListRowID = c.ID
	s.ListResizeKey = key
	s.ListStartRect = absRect(c, s.graph().cells)
	s.Pointer = s.screen(s.Start)
	s.Before = s.data()
	s.BeforePage = s.Page
}
func (s *Session) listDragPoint(q Pt) Pt {
	r := s.ListStartRect
	return Pt{r.X + r.W/2 + q.X - s.Start.X, r.Y + r.H/2 + q.Y - s.Start.Y}
}
func (s *Session) listResizeValue(q Pt) float64 {
	r := s.ListStartRect
	if s.ListResizeKey == "width" {
		return limit(r.W+s.snap(q.X-s.Start.X), 24, 4000)
	}
	return limit(r.H+s.snap(q.Y-s.Start.Y), 12, 3000)
}
func (s *Session) finishListDrag(q Pt) {
	if !near(s.screen(q), s.screen(s.Start), 2) {
		if s.DragMode == "list-reorder" {
			g := s.graph()
			row := g.cells[s.ListRowID]
			if _, _, ok := listDestination(g, row, q); ok {
				if i, _, ok := listDestination(g, row, s.listDragPoint(q)); ok {
					s.reorderListRow(s.ListRowID, i)
				}
			}
		} else if s.DragMode == "list-resize" {
			s.resizeListRow(s.ListRowID, s.ListResizeKey, s.listResizeValue(q))
		}
	}
	s.push(s.Before, s.BeforePage)
	s.Before = nil
	s.DragMode = ""
	s.ListRowID = ""
}

package main

import (
	"math"
	"sort"
	"strings"
)

// Layout mutations use direct layer children in world space. Refuse
// relative/rotated/group-internal shapes instead of guessing transforms.
func (s *Session) layoutCells(g *graphIndex) []*Cell {
	if s.ReadOnly {
		return nil
	}
	var out []*Cell
	for _, c := range g.order {
		if !s.Selected[c.ID] {
			continue
		}
		if !g.editable(c.ID) || !c.Vertex || c.G == nil || c.Relative || !layerCell(g.cells[c.Parent]) || num(styleValue(c.Style, "rotation"), 0) != 0 {
			return nil
		}
		out = append(out, c)
	}
	return out
}
func (s *Session) reorderable(g *graphIndex) bool {
	if s.ReadOnly || len(s.Selected) == 0 {
		return false
	}
	for id := range s.Selected {
		c := g.cells[id]
		if !g.editable(id) || c == nil || !layerCell(g.cells[c.Parent]) {
			return false
		}
	}
	return true
}
func (s *Session) arrangeAction(id string) bool {
	if !strings.HasPrefix(id, "arrange:") {
		return false
	}
	key := strings.TrimPrefix(id, "arrange:")
	if key == "spacing" {
		s.EqualSpacing = !s.EqualSpacing
		return true
	}
	g := s.graph()
	if key == "front" || key == "back" {
		if s.reorderable(g) {
			s.change(func() { s.reorderSelection(g, key == "front") })
		}
		return true
	}
	cs := s.layoutCells(g)
	if len(cs) == 0 {
		return true
	}
	switch key {
	case "snap":
		step := math.Max(1, math.Min(100, num(s.page().Model.get("gridSize"), 10)))
		s.change(func() {
			for _, c := range cs {
				c.G.set("x", fmtNum(math.Round(c.Rect.X/step)*step))
				c.G.set("y", fmtNum(math.Round(c.Rect.Y/step)*step))
			}
		})
	case "left", "center", "right", "top", "middle", "bottom":
		if len(cs) < 2 {
			return true
		}
		a := cs[0].Rect
		l, t, r, b := a.X, a.Y, a.X+a.W, a.Y+a.H
		for _, c := range cs[1:] {
			q := c.Rect
			l = min(l, q.X)
			t = min(t, q.Y)
			r = max(r, q.X+q.W)
			b = max(b, q.Y+q.H)
		}
		s.change(func() {
			for _, c := range cs {
				switch key {
				case "left":
					c.G.set("x", fmtNum(l))
				case "center":
					c.G.set("x", fmtNum((l+r-c.Rect.W)/2))
				case "right":
					c.G.set("x", fmtNum(r-c.Rect.W))
				case "top":
					c.G.set("y", fmtNum(t))
				case "middle":
					c.G.set("y", fmtNum((t+b-c.Rect.H)/2))
				case "bottom":
					c.G.set("y", fmtNum(b-c.Rect.H))
				}
			}
		})
	case "horizontal", "vertical":
		if len(cs) < 3 {
			return true
		}
		vertical := key == "vertical"
		pos, size := func(c *Cell) float64 { return c.Rect.X }, func(c *Cell) float64 { return c.Rect.W }
		axis := "x"
		if vertical {
			axis = "y"
			pos = func(c *Cell) float64 { return c.Rect.Y }
			size = func(c *Cell) float64 { return c.Rect.H }
		}
		center := func(c *Cell) float64 { return pos(c) + size(c)/2 }
		if s.EqualSpacing {
			sort.SliceStable(cs, func(i, j int) bool { return pos(cs[i]) < pos(cs[j]) })
			first, last := cs[0], cs[len(cs)-1]
			total := 0.
			for _, c := range cs {
				total += size(c)
			}
			gap := (pos(last) + size(last) - pos(first) - total) / float64(len(cs)-1)
			s.change(func() {
				cur := pos(first) + size(first) + gap
				for _, c := range cs[1 : len(cs)-1] {
					c.G.set(axis, fmtNum(cur))
					cur += size(c) + gap
				}
			})
		} else {
			sort.SliceStable(cs, func(i, j int) bool { return center(cs[i]) < center(cs[j]) })
			first, last := center(cs[0]), center(cs[len(cs)-1])
			step := (last - first) / float64(len(cs)-1)
			s.change(func() {
				for i, c := range cs[1 : len(cs)-1] {
					c.G.set(axis, fmtNum(first+float64(i+1)*step-size(c)/2))
				}
			})
		}
	}
	return true
}

// Stable partition of siblings. A group plus descendants is an indivisible
// block; z-order cannot move the selected cells into another layer.
func (s *Session) reorderSelection(g *graphIndex, front bool) {
	p := s.page()
	root := p.Model.child("root")
	for _, l := range g.layers {
		chosen, others := []*Cell{}, []*Cell{}
		for _, c := range g.children[l.ID] {
			if s.Selected[c.ID] {
				chosen = append(chosen, c)
			} else {
				others = append(others, c)
			}
		}
		if len(chosen) == 0 || len(others) == 0 {
			continue
		}
		ordered := append(append([]*Cell{}, others...), chosen...)
		if !front {
			ordered = append(append([]*Cell{}, chosen...), others...)
		}
		owned := map[*Node]bool{}
		var out []*Node
		var collect func(*Cell, int)
		collect = func(c *Cell, d int) {
			if owned[c.Outer] || d > 128 {
				return
			}
			owned[c.Outer] = true
			out = append(out, c.Outer)
			for _, ch := range g.children[c.ID] {
				collect(ch, d+1)
			}
		}
		for _, c := range ordered {
			collect(c, 0)
		}
		j := 0
		for i, k := range root.Kids {
			if owned[k] {
				root.Kids[i] = out[j]
				j++
			}
		}
	}
}

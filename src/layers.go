package main

import (
	"fmt"
	"strings"
)

// One ephemeral index per graph operation. No persistent copy of XML, no caches
// to invalidate when undo replaces the document, and bounded ancestry walks.
type graphIndex struct {
	cells                    map[string]*Cell
	children                 map[string][]*Cell
	order, layers            []*Cell
	visible, locked, blocked map[string]bool
	projected                map[string][2]string
	exportParents            map[string]bool // only allocated on the read-only image scope
	tableVisual              map[string]bool // per-graph cached plain table validation
	tableDelete              map[string]bool // ephemeral whole-table deletion checks
	reuseTerminalRefs        map[string]bool // lazy reverse terminal set for reuse safety
}

func styleValue(style, key string) string {
	for style != "" {
		part, rest, _ := strings.Cut(style, ";")
		style = rest
		k, v, ok := strings.Cut(part, "=")
		if k == key {
			if ok {
				return v
			}
			return "1"
		}
	}
	return ""
}
func group(c *Cell) bool {
	return c != nil && c.Vertex && (styleValue(c.Style, "group") == "1" || styleValue(c.Style, "shape") == "group")
}
func layerCell(c *Cell) bool {
	return c != nil && c.Layer
}
func indexGraph(p *Page) *graphIndex {
	g := &graphIndex{cells: map[string]*Cell{}, children: map[string][]*Cell{}, visible: map[string]bool{}, locked: map[string]bool{}, blocked: map[string]bool{}}
	cs := allCells(p)
	for _, c := range cs {
		if c.ID != "" {
			g.cells[c.ID] = c
			g.children[c.Parent] = append(g.children[c.Parent], c)
		}
		if layerCell(c) {
			g.layers = append(g.layers, c)
		}
	}
	// Resolve all parent links independently of XML order; malformed ancestry fails closed.
	state := map[string]uint8{}
	var resolve func(*Cell, int)
	resolve = func(c *Cell, depth int) {
		if state[c.ID] == 2 {
			return
		}
		if state[c.ID] == 1 || depth > 128 {
			g.visible[c.ID] = false
			g.locked[c.ID] = true
			state[c.ID] = 2
			return
		}
		state[c.ID] = 1
		v := !explicitlyHidden(c)
		l := styleValue(c.Style, "locked") == "1" || c.Node.get("locked") == "1"
		if parent := g.cells[c.Parent]; parent != nil {
			resolve(parent, depth+1)
			v = v && g.visible[parent.ID] && !laneCollapsed(parent)
			l = l || g.locked[parent.ID]
		}
		if state[c.ID] == 2 {
			return
		}
		g.visible[c.ID] = v
		g.locked[c.ID] = l
		state[c.ID] = 2
	}
	for _, c := range cs {
		resolve(c, 0)
	}
	// Hidden folded descendants can project their external basic edge to
	// their visible folded ancestor. Explicitly hidden layers/cells and
	// unverified routes remain hidden, with original source IDs intact.
	for _, c := range cs {
		if !c.Edge || !g.visible[c.ID] {
			continue
		}
		hidden := false
		for _, id := range []string{c.Source, c.Target} {
			if g.cells[id] != nil && !g.visible[id] {
				hidden = true
			}
		}
		if !hidden {
			continue
		}
		if pair, ok := foldEdgeProjection(g, c); ok {
			if g.projected == nil {
				g.projected = map[string][2]string{}
			}
			g.projected[c.ID] = pair
		} else {
			g.visible[c.ID] = false
		}
	}
	// A group that contains a locked cell cannot be modified as a whole.
	for _, c := range cs {
		if g.locked[c.ID] {
			for id, n := c.Parent, 0; id != "" && n < 128; n++ {
				g.blocked[id] = true
				parent := g.cells[id]
				if parent == nil || parent.Parent == id {
					break
				}
				id = parent.Parent
			}
		}
	}
	visited := map[string]bool{}
	var visit func(*Cell, int)
	visit = func(c *Cell, depth int) {
		if visited[c.ID] || depth > 128 {
			return
		}
		visited[c.ID] = true
		if c.Vertex || c.Edge {
			g.order = append(g.order, c)
		}
		for _, ch := range g.children[c.ID] {
			visit(ch, depth+1)
		}
	}
	// Layer subtree order and sibling order are back-to-front.
	for _, l := range g.layers {
		visit(l, 0)
	}
	for _, c := range cs {
		if c.Vertex || c.Edge {
			visit(c, 0)
		}
	}
	return g
}
func (g *graphIndex) editable(id string) bool {
	c := g.cells[id]
	_, proxy := g.projected[id]
	return c != nil && (c.Vertex || c.Edge) && g.visible[id] && !g.locked[id] && !g.blocked[id] && !proxy
}
func (g *graphIndex) layerEditable(id string) bool {
	return layerCell(g.cells[id]) && g.visible[id] && !g.locked[id]
}

// The renderer is synchronous and read-only. Reuse its index for drawing and
// chrome only; event/model operations always rebuild from the current root.
func (s *Session) graph() *graphIndex {
	if s.FrameGraph != nil {
		return s.FrameGraph
	}
	return indexGraph(s.page())
}
func (s *Session) activeLayer(g *graphIndex) string {
	if layerCell(g.cells[s.Layer]) {
		return s.Layer
	}
	if len(g.layers) > 0 {
		return g.layers[0].ID
	}
	return ""
}
func (s *Session) canInsert() bool {
	if s.ReadOnly || s.Doc == nil {
		return false
	}
	g := s.graph()
	return g.layerEditable(s.activeLayer(g))
}
func (s *Session) sanitizeSelection() {
	g := s.graph()
	for id := range s.Selected {
		if !g.editable(id) {
			delete(s.Selected, id)
		}
	}
	if !g.editable(s.HoverCell) {
		s.HoverCell = ""
	}
	if !g.editable(s.LinkFrom) {
		s.LinkFrom = ""
	}
}
func (s *Session) addVertex(shape, label string, r Rect) string {
	g := s.graph()
	layer := s.activeLayer(g)
	if s.ReadOnly || !g.layerEditable(layer) {
		return ""
	}
	id := s.page().addVertex(shape, label, r)
	if id != "" {
		cellMap(s.page())[id].Node.set("parent", layer)
	}
	return id
}
func (s *Session) addEdge(a, b string) string {
	g := s.graph()
	layer := s.activeLayer(g)
	if s.ReadOnly || !g.layerEditable(layer) || !g.editable(a) || !g.editable(b) || !explicitlyConnectable(g.cells[a]) || !explicitlyConnectable(g.cells[b]) || tablePart(g.cells[a]) || tablePart(g.cells[b]) {
		return ""
	}
	id := s.page().addEdge(a, b)
	if id != "" {
		cellMap(s.page())[id].Node.set("parent", layer)
	}
	return id
}
func layerName(c *Cell) string {
	if c.Value != "" {
		return c.Value
	}
	return "Background"
}
func (s *Session) layerAction(id string) bool {
	if id == "toggleLayers" {
		if s.PropertyTab == "layers" {
			s.PropertyTab = "style"
		} else {
			s.PropertyTab = "layers"
			s.HideFormat = false
		}
		return true
	}
	if !strings.HasPrefix(id, "layer:") {
		return false
	}
	parts := strings.SplitN(id, ":", 3)
	g := s.graph()
	if len(parts) == 2 {
		switch parts[1] {
		case "add":
			s.change(func() {
				p := s.page()
				root := rootCellID(p)
				if root == "" {
					return
				}
				id := p.id()
				n := elem("mxCell", map[string]string{"id": id, "parent": root, "value": fmt.Sprintf("Layer %d", len(g.layers)+1)})
				r := p.Model.child("root")
				r.Kids = append(r.Kids, n)
				s.Layer = id
				s.Selected = map[string]bool{}
				s.LayerScroll = 0
			})
		case "scrollUp":
			s.LayerScroll = max(0, s.LayerScroll-1)
		case "scrollDown":
			s.LayerScroll = min(max(0, len(g.layers)-1), s.LayerScroll+1)
		}
		return true
	}
	c := g.cells[parts[2]]
	if !layerCell(c) {
		return true
	}
	switch parts[1] {
	case "select":
		s.Layer = c.ID
		s.Selected = map[string]bool{}
		s.LinkFrom = ""
		s.HoverCell = ""
	case "visible":
		s.change(func() {
			if c.Node.get("visible") == "0" || c.Node.get("visible") == "false" {
				c.Node.set("visible", "1")
			} else {
				c.Node.set("visible", "0")
			}
		})
	case "lock":
		s.change(func() {
			v := "1"
			if styleValue(c.Style, "locked") == "1" {
				v = "0"
			}
			updateStyle(c, "locked", v)
		})
	case "rename":
		if !s.ReadOnly {
			s.Ask = &Ask{Kind: "layer", Value: layerName(c), Target: c.ID, Page: s.Page, Rev: s.Version}
		}
	case "up", "down":
		step := 1
		if parts[1] == "down" {
			step = -1
		}
		for i, l := range g.layers {
			if l.ID == c.ID && i+step >= 0 && i+step < len(g.layers) {
				s.change(func() { reorderLayers(s.page(), g, i, i+step) })
				break
			}
		}
	}
	s.sanitizeSelection()
	return true
}

// Swap entire top-level layer subtrees without changing parent or edge IDs.
// Keep root metadata in place; all cells in each moved subtree keep their order.
func reorderLayers(p *Page, g *graphIndex, a, b int) {
	g.layers[a], g.layers[b] = g.layers[b], g.layers[a]
	root := p.Model.child("root")
	owned := map[*Node]bool{}
	var ordered []*Node
	var collect func(*Cell, int)
	collect = func(c *Cell, d int) {
		if owned[c.Outer] || d > 128 {
			return
		}
		owned[c.Outer] = true
		ordered = append(ordered, c.Outer)
		for _, ch := range g.children[c.ID] {
			collect(ch, d+1)
		}
	}
	for _, l := range g.layers {
		collect(l, 0)
	}
	j := 0
	for i, n := range root.Kids {
		if owned[n] {
			root.Kids[i] = ordered[j]
			j++
		}
	}
}

// Deleting a vertex can cascade into an attached connector on another layer.
// Refuse the entire mutation if any removed cell is locked.
func (s *Session) canDelete() bool {
	if s.tableSelected() && !s.tableWholeDeleteAllowed(s.single()) {
		return false
	}
	g := s.graph()
	if c := g.cells[s.only()]; listRow(g, c) {
		return s.listRowDeleteAllowed(g, c)
	}
	remove := map[string]bool{}
	for id := range s.Selected {
		if !g.editable(id) || (listRow(g, g.cells[id]) && !s.Selected[g.cells[id].Parent]) {
			return false
		}
		remove[id] = true
	}
	for changed := true; changed; {
		changed = false
		for _, c := range g.order {
			if !remove[c.ID] && (remove[c.Parent] || remove[c.Source] || remove[c.Target]) {
				if g.locked[c.ID] || g.blocked[c.ID] {
					return false
				}
				// A separately hidden external connector is a protected
				// attachment. Nested descendants of the selected parent
				// remain part of the explicit deletion, even when folded.
				if c.Edge && !remove[c.Parent] && !g.visible[c.ID] && (explicitlyHidden(c) || !g.visible[c.Parent]) {
					return false
				}
				remove[c.ID] = true
				changed = true
			}
		}
	}
	return true
}

func (g *graphIndex) selectedAncestor(c *Cell, sel map[string]bool) bool {
	for id, n := c.Parent, 0; id != "" && n < 128; n++ {
		if sel[id] {
			return true
		}
		p := g.cells[id]
		if p == nil || p.Parent == id {
			break
		}
		id = p.Parent
	}
	return false
}

// Initial group/ungroup supports plain non-relative sibling vertices only.
// Refuse nested/group-relative/edge children rather than alter unfamiliar data.
func (s *Session) groupable(g *graphIndex) ([]*Cell, string) {
	var selected []*Cell
	parent := ""
	for _, c := range g.order {
		if !s.Selected[c.ID] {
			continue
		}
		if !g.editable(c.ID) || !c.Vertex || c.Relative || c.G == nil || group(c) || lane(c) || len(g.children[c.ID]) != 0 || !layerCell(g.cells[c.Parent]) {
			return nil, ""
		}
		if parent == "" {
			parent = c.Parent
		} else if parent != c.Parent {
			return nil, ""
		}
		selected = append(selected, c)
	}
	if len(selected) < 2 {
		return nil, ""
	}
	return selected, parent
}
func (s *Session) ungroupable(g *graphIndex) *Cell {
	c := g.cells[s.only()]
	if !group(c) || !g.editable(c.ID) || c.Relative || !layerCell(g.cells[c.Parent]) {
		return nil
	}
	if len(g.children[c.ID]) == 0 {
		return nil
	}
	for _, ch := range g.children[c.ID] {
		if !g.editable(ch.ID) || !ch.Vertex || ch.Relative || ch.G == nil || len(g.children[ch.ID]) != 0 {
			return nil
		}
	}
	for _, e := range g.order {
		if e.Edge && (e.Source == c.ID || e.Target == c.ID) {
			return nil
		}
	}
	return c
}
func (s *Session) groupAction(id string) bool {
	if id != "group" && id != "ungroup" {
		return false
	}
	if s.ReadOnly {
		return true
	}
	g := s.graph()
	if id == "group" {
		children, parent := s.groupable(g)
		if len(children) == 0 {
			return true
		}
		s.change(func() {
			x, y, right, bottom := children[0].Rect.X, children[0].Rect.Y, children[0].Rect.X+children[0].Rect.W, children[0].Rect.Y+children[0].Rect.H
			for _, c := range children[1:] {
				x = min(x, c.Rect.X)
				y = min(y, c.Rect.Y)
				right = max(right, c.Rect.X+c.Rect.W)
				bottom = max(bottom, c.Rect.Y+c.Rect.H)
			}
			id := s.page().id()
			n := elem("mxCell", map[string]string{"id": id, "parent": parent, "vertex": "1", "style": "group;", "connectable": "0", "value": ""})
			n.Kids = []*Node{elem("mxGeometry", map[string]string{"as": "geometry", "x": fmtNum(x), "y": fmtNum(y), "width": fmtNum(right - x), "height": fmtNum(bottom - y)})}
			members := map[*Node]bool{}
			for _, c := range children {
				members[c.Outer] = true
				c.Node.set("parent", id)
				c.G.set("x", fmtNum(c.Rect.X-x))
				c.G.set("y", fmtNum(c.Rect.Y-y))
			}
			// Put the group at the position of its frontmost selected sibling.
			root := s.page().Model.child("root")
			var out []*Node
			for _, k := range root.Kids {
				if k == children[len(children)-1].Outer {
					out = append(out, n)
					for _, ch := range children {
						out = append(out, ch.Outer)
					}
				}
				if !members[k] {
					out = append(out, k)
				}
			}
			root.Kids = out
			s.Selected = map[string]bool{id: true}
		})
	} else {
		c := s.ungroupable(g)
		if c == nil {
			return true
		}
		s.change(func() {
			newsel := map[string]bool{}
			members := map[*Node]bool{}
			for _, ch := range g.children[c.ID] {
				ch.Node.set("parent", c.Parent)
				ch.G.set("x", fmtNum(ch.Rect.X+c.Rect.X))
				ch.G.set("y", fmtNum(ch.Rect.Y+c.Rect.Y))
				newsel[ch.ID] = true
				members[ch.Outer] = true
			}
			root := s.page().Model.child("root")
			var out []*Node
			for _, k := range root.Kids {
				if k == c.Outer {
					for _, ch := range g.children[c.ID] {
						out = append(out, ch.Outer)
					}
				} else if !members[k] {
					out = append(out, k)
				}
			}
			root.Kids = out
			s.Selected = newsel
		})
	}
	return true
}

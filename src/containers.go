package main

import "math"

var containerShapes = []string{"container", "verticalContainer", "horizontalContainer", "list", "listItem"}

func containerID(sh string) bool {
	switch sh {
	case "container", "verticalContainer", "horizontalContainer", "list":
		return true
	}
	return false
}
func laneStyle(st map[string]string) bool { return st["swimlane"] != "" || st["shape"] == "swimlane" }
func lane(c *Cell) bool {
	return c != nil && c.Vertex && (styleValue(c.Style, "swimlane") != "" || styleValue(c.Style, "shape") == "swimlane")
}
func laneCollapsed(c *Cell) bool {
	return lane(c) && (c.Node.get("collapsed") == "1" || c.Node.get("collapsed") == "true")
}
func listLane(c *Cell) bool               { return lane(c) && styleValue(c.Style, "childLayout") == "stackLayout" }
func listRow(g *graphIndex, c *Cell) bool { return c != nil && listLane(g.cells[c.Parent]) }
func laneKind(st map[string]string) string {
	if st["childLayout"] == "stackLayout" {
		return "list"
	}
	if st["startSize"] == "0" {
		return "container"
	}
	if st["horizontal"] == "0" {
		return "horizontalContainer"
	}
	return "verticalContainer"
}
func laneHeader(r Rect, st map[string]string, scale float64) float64 {
	w := r.H
	if st["horizontal"] == "0" {
		w = r.W
	}
	return limit(num(st["startSize"], 23)*scale, 0, w)
}
func laneHeadRect(r Rect, st map[string]string, scale float64) Rect {
	d := laneHeader(r, st, scale)
	if st["horizontal"] == "0" {
		return Rect{r.X, r.Y, d, r.H}
	}
	return Rect{r.X, r.Y, r.W, d}
}
func laneBodyRect(r Rect, st map[string]string, scale float64) Rect {
	d := laneHeader(r, st, scale)
	if st["horizontal"] == "0" {
		return Rect{r.X + d, r.Y, r.W - d, r.H}
	}
	return Rect{r.X, r.Y + d, r.W, r.H - d}
}
func laneLabelRect(r Rect, st map[string]string, scale float64) Rect {
	a := laneHeadRect(r, st, scale)
	if a.W <= 0 || a.H <= 0 {
		return Rect{}
	}
	if st["horizontal"] == "0" {
		cx, cy := a.X+a.W/2, a.Y+a.H/2
		return Rect{cx - a.H/2 + 4, cy - a.W/2 + 2, math.Max(1, a.H-8), math.Max(1, a.W-4)}
	}
	return Rect{a.X + 4, a.Y + 2, math.Max(1, a.W-8), math.Max(1, a.H-4)}
}
func laneDivider(r Rect, st map[string]string, scale float64) []Pt {
	b := laneHeadRect(r, st, scale)
	var a []Pt
	if st["horizontal"] == "0" {
		if b.W > 0 && b.W < r.W {
			a = []Pt{{r.X + b.W, r.Y}, {r.X + b.W, r.Y + r.H}}
		}
	} else if b.H > 0 && b.H < r.H {
		a = []Pt{{r.X, r.Y + b.H}, {r.X + r.W, r.Y + b.H}}
	}
	return a
}
func laneDefaultStyle(sh string) string {
	switch sh {
	case "container":
		return "swimlane;swimlaneCorners=1;startSize=0;"
	case "verticalContainer":
		return "swimlane;swimlaneCorners=1;whiteSpace=wrap;html=1;"
	case "horizontalContainer":
		return "swimlane;swimlaneCorners=1;horizontal=0;whiteSpace=wrap;html=1;"
	case "list":
		return "swimlane;swimlaneCorners=1;fontStyle=0;childLayout=stackLayout;horizontal=1;startSize=30;horizontalStack=0;resizeParent=1;resizeParentMax=0;resizeLast=0;collapsible=1;marginBottom=0;whiteSpace=wrap;html=1;"
	}
	return ""
}

const listItemStyle = "text;strokeColor=none;fillColor=none;align=left;verticalAlign=middle;spacingLeft=4;spacingRight=4;overflow=hidden;points=[[0,0.5],[1,0.5]];portConstraint=eastwest;rotatable=0;whiteSpace=wrap;html=1;"

func (p *Page) createListRow(parent, label string, r Rect) string {
	id := p.id()
	n := elem("mxCell", map[string]string{"id": id, "vertex": "1", "parent": parent, "style": listItemStyle, "value": label})
	n.Kids = []*Node{elem("mxGeometry", map[string]string{"width": fmtNum(r.W), "height": fmtNum(r.H), "y": fmtNum(r.Y), "as": "geometry"})}
	root := p.Model.child("root")
	root.Kids = append(root.Kids, n)
	return id
}
func (s *Session) addContainer(sh string, r Rect, parent string) string {
	g := s.graph()
	if !containerID(sh) || s.ReadOnly || !g.layerEditable(s.activeLayer(g)) {
		return ""
	}
	if parent != "" && (!g.editable(parent) || !simpleLane(g.cells[parent])) {
		return ""
	}
	label := map[string]string{"verticalContainer": "Vertical Container", "horizontalContainer": "Horizontal Container", "list": "List"}[sh]
	id := s.addVertex(sh, label, r)
	if id == "" {
		return ""
	}
	c := s.graph().cells[id]
	c.Node.set("style", laneDefaultStyle(sh))
	if parent != "" {
		c.Node.set("parent", parent)
	}
	if sh == "list" {
		for i, v := range []string{"Item 1", "Item 2", "Item 3"} {
			s.page().createListRow(id, v, Rect{0, 30 + float64(i)*30, r.W, 30})
		}
	}
	return id
}
func simpleLane(c *Cell) bool {
	return lane(c) && !listLane(c) && styleValue(c.Style, "childLayout") == "" && !c.Relative && !hasTransformStyle(c.Style) && !laneCollapsed(c)
}
func containsRect(a, b Rect) bool { return a.contains(b.X, b.Y) && a.contains(b.X+b.W, b.Y+b.H) }

// Only a fully contained drop inside an untransformed ordinary container
// body is reparented. Unknown/managed layout or locked targets are refused.
func (s *Session) dropLane(r Rect) (string, Rect, bool) {
	g := s.graph()
	center := Pt{r.X + r.W/2, r.Y + r.H/2}
	for i := len(g.order) - 1; i >= 0; i-- {
		c := g.order[i]
		if !lane(c) || !g.visible[c.ID] {
			continue
		}
		a := absRect(c, g.cells)
		if !a.contains(center.X, center.Y) {
			continue
		}
		if !simpleLane(c) || !g.editable(c.ID) || !containsRect(laneBodyRect(a, styleMap(c.Style), 1), r) {
			return "", r, false
		}
		return c.ID, Rect{r.X - a.X, r.Y - a.Y, r.W, r.H}, true
	}
	return "", r, true
}
func simpleList(g *graphIndex, c *Cell) bool {
	if !listLane(c) || !g.editable(c.ID) || c.Relative || hasTransformStyle(c.Style) || laneCollapsed(c) || c.G == nil || c.Rect.W < 24 || c.Rect.W > 4000 || c.Rect.H < 30 || len(g.children[c.ID]) > 1000 {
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
	if _, _, ok := alternateBounds(c); !ok {
		return false
	}
	for _, n := range c.G.Kids {
		if n.Kind == 0 && !(n.Name.Local == "mxRectangle" && n.get("as") == "alternateBounds") {
			return false
		}
	}
	st := styleMap(c.Style)
	if st["horizontal"] != "1" || st["horizontalStack"] != "0" || st["startSize"] != "30" || st["resizeParent"] != "1" || st["resizeParentMax"] != "0" || st["resizeLast"] != "0" || st["marginBottom"] != "0" {
		return false
	}
	for k := range st {
		switch k {
		case "swimlane", "shape", "swimlaneCorners", "fontStyle", "fontSize", "fontColor", "fillColor", "strokeColor", "strokeWidth", "opacity", "opacityGroup", "fillOpacity", "strokeOpacity", "align", "verticalAlign", "childLayout", "horizontal", "startSize", "horizontalStack", "resizeParent", "resizeParentMax", "resizeLast", "collapsible", "marginBottom", "whiteSpace", "html", "spacing", "spacingTop", "spacingLeft", "spacingRight", "spacingBottom", "marginTop", "marginLeft", "marginRight", "stackBorder", "stackSpacing":
		default:
			return false
		}
	}
	for _, k := range []string{"spacing", "spacingTop", "spacingLeft", "spacingRight", "spacingBottom", "marginTop", "marginLeft", "marginRight", "stackBorder", "stackSpacing"} {
		if num(st[k], 0) != 0 {
			return false
		}
	}
	y := 30.
	for _, row := range g.children[c.ID] {
		if !g.editable(row.ID) || !row.Vertex || row.Relative || row.G == nil || len(g.children[row.ID]) > 0 || hasTransformStyle(row.Style) || styleValue(row.Style, "text") == "" || styleValue(row.Style, "rotatable") != "0" || math.Abs(row.Rect.X) > .01 || math.Abs(row.Rect.Y-y) > .01 || math.Abs(row.Rect.W-c.Rect.W) > .01 || row.Rect.H < 12 || row.Rect.H > 3000 || row.ID == "" || g.cells[row.ID] != row {
			return false
		}
		for _, n := range row.G.Kids {
			if n.Kind == 0 {
				return false
			}
		}
		y += row.Rect.H
	}
	return math.Abs(c.Rect.H-y) < .01 && y < 30000
}
func (s *Session) appendListAt(center Pt, stagger bool) string {
	g := s.graph()
	var c *Cell
	if stagger {
		c = g.cells[s.only()]
		if listRow(g, c) {
			c = g.cells[c.Parent]
		}
	} else {
		for i := len(g.order) - 1; i >= 0; i-- {
			v := g.order[i]
			if listLane(v) && g.visible[v.ID] && absRect(v, g.cells).contains(center.X, center.Y) {
				c = v
				break
			}
		}
	}
	if !simpleList(g, c) || s.ReadOnly || len(g.children[c.ID]) >= 1000 || c.Rect.H > 29969 {
		return ""
	}
	id := s.page().createListRow(c.ID, "List Item", Rect{0, c.Rect.H, c.Rect.W, 30})
	c.G.set("height", fmtNum(c.Rect.H+30))
	return id
}
func allowGeometry(g *graphIndex, c *Cell, key string) bool {
	if c == nil {
		return false
	}
	if listRow(g, c) {
		return (key == "width" || key == "height") && validListRow(g, c)
	}
	if lane(c) && (key == "width" || key == "height") {
		return false
	}
	return true
}

package main

import (
	"errors"
	"fmt"
	"math"
)

// Export uses a filtered *order*, while retaining the original cell index for
// coordinate resolution. It never mutates visibility, parentage or the model.
// A selected container/group includes visible descendants, not unrelated edges.
func exportScope(g *graphIndex, selection bool, ids map[string]bool) (*graphIndex, error) {
	if len(g.layers) == 0 {
		return nil, errors.New("diagram has no layer")
	}
	if selection {
		n := 0
		for id, chosen := range ids {
			if !chosen {
				continue
			}
			c := g.cells[id]
			if c == nil || !g.visible[id] || !c.Vertex && !c.Edge {
				return nil, errors.New("selection no longer visible")
			}
			n++
		}
		if n == 0 {
			return nil, errors.New("select shapes before exporting selection")
		}
	}
	out := *g
	out.order = make([]*Cell, 0, len(g.order))
	out.exportParents = map[string]bool{}
	for _, c := range g.order {
		if !g.visible[c.ID] {
			continue
		}
		if selection {
			in := false
			for q, n := c, 0; q != nil && n < 128; q, n = g.cells[q.Parent], n+1 {
				if ids[q.ID] {
					in = true
					break
				}
			}
			if !in {
				continue
			}
		}
		out.order = append(out.order, c)
	}
	if selection {
		paintable := false
		for _, c := range out.order {
			if !group(c) {
				paintable = true
				break
			}
		}
		if !paintable {
			return nil, errors.New("selection has no visible artwork")
		}
	}
	return &out, nil
}

func (s *Session) imageGraph() (*graphIndex, error) {
	return exportScope(s.graph(), s.ExportSelection, s.Selected)
}

func exportLayer(c *Cell) bool {
	if !layerCell(c) || c.G != nil {
		return false
	}
	for k, v := range styleMap(c.Style) {
		if k != "locked" || v != "0" && v != "1" {
			return false
		}
	}
	return true
}
func exportGroup(c *Cell) bool {
	if !group(c) || c.Relative || c.Value != "" || !exportGeometry(c) || c.Rect.W <= 0 || c.Rect.H <= 0 || c.Node.get("collapsed") == "1" || c.Node.get("collapsed") == "true" {
		return false
	}
	for k, v := range styleMap(c.Style) {
		if !(k == "group" && v == "1" || k == "shape" && v == "group" || k == "locked" && (v == "0" || v == "1")) {
			return false
		}
	}
	return true
}

func exportList(g *graphIndex, c *Cell) bool {
	// Layout validation is the same canonical stack as the editor, without
	// imposing edit locks on this read-only operation.
	copyGraph := *g
	copyGraph.locked = map[string]bool{}
	copyGraph.blocked = map[string]bool{}
	return simpleList(&copyGraph, c)
}

func exportLane(g *graphIndex, c *Cell) bool {
	if c == nil {
		return false
	}
	if g.exportParents != nil {
		if ok, seen := g.exportParents[c.ID]; seen {
			return ok
		}
		ok := exportLaneCheck(g, c)
		g.exportParents[c.ID] = ok
		return ok
	}
	return exportLaneCheck(g, c)
}
func exportLaneCheck(g *graphIndex, c *Cell) bool {
	if !lane(c) || !exportGeometry(c) || c.Relative || laneCollapsed(c) || hasTransformStyle(c.Style) || c.Rect.W <= 0 || c.Rect.H <= 0 {
		return false
	}
	if _, _, ok := alternateBounds(c); !ok {
		return false
	}
	st := styleMap(c.Style)
	o, f, l := shapeOpacity(st)
	if o != 1 || f != 1 || l != 1 || st["dashed"] == "1" || st["rounded"] == "1" {
		return false
	}
	if listLane(c) && !exportList(g, c) || !listLane(c) && !simpleLane(c) {
		return false
	}
	if st["swimlaneCorners"] != "" && st["swimlaneCorners"] != "1" {
		return false
	}
	if st["horizontal"] != "" && st["horizontal"] != "0" && st["horizontal"] != "1" {
		return false
	}
	dim := c.Rect.H
	if st["horizontal"] == "0" {
		dim = c.Rect.W
	}
	if num(st["startSize"], 23) < 0 || num(st["startSize"], 23) > dim {
		return false
	}
	if c.Value != "" && laneHeader(c.Rect, st, 1) < 12 {
		return false
	}
	for k := range st {
		switch k {
		case "swimlane", "shape", "swimlaneCorners", "startSize", "horizontal", "whiteSpace", "html", "fontStyle", "fontSize", "fontColor", "fillColor", "strokeColor", "strokeWidth", "align", "verticalAlign", "locked":
		case "childLayout", "horizontalStack", "resizeParent", "resizeParentMax", "resizeLast", "collapsible", "marginBottom":
			if !listLane(c) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// One untransformed layer-direct parent, with fully contained basic children.
// No nested transforms/clipping, arbitrary layout or relative ports are guessed.
func exportVertexParent(g *graphIndex, c *Cell) bool {
	parent := g.cells[c.Parent]
	if layerCell(parent) {
		return exportLayer(parent)
	}
	if parent == nil || !parent.Vertex || !exportLayer(g.cells[parent.Parent]) || group(c) || lane(c) || !g.visible[parent.ID] || hasTransformStyle(c.Style) {
		return false
	}
	sh, _ := drawShape(c)
	if sh == "wedge" || sh == "actor" {
		return false
	}
	if exportGroup(parent) {
		return containsRect(parent.Rect, Rect{parent.Rect.X + c.Rect.X, parent.Rect.Y + c.Rect.Y, c.Rect.W, c.Rect.H})
	}
	if !exportLane(g, parent) {
		return false
	}
	if listLane(parent) {
		return listRow(g, c)
	}
	body := laneBodyRect(parent.Rect, styleMap(parent.Style), 1)
	return containsRect(body, Rect{parent.Rect.X + c.Rect.X, parent.Rect.Y + c.Rect.Y, c.Rect.W, c.Rect.H})
}

func exportLabelBox(c *Cell, r Rect, sh string, st map[string]string, size float64) (Rect, float64) {
	if lane(c) {
		if st["fontStyle"] == "" && sh != "list" {
			st["fontStyle"] = "1"
		}
		a := 0.
		if st["horizontal"] == "0" {
			a = -90
		}
		return laneLabelRect(r, st, 1), a
	}
	return generalLabelRect(r, sh, st, size, 1), rotationAngle(st)
}

func exportContextStyle(g *graphIndex, c *Cell, sh, k, v string) bool {
	if k == "locked" {
		return v == "0" || v == "1"
	}
	if lane(c) {
		switch k {
		case "swimlane":
			return v == "1"
		case "swimlaneCorners":
			return v == "1"
		case "horizontal":
			return v == "0" || v == "1"
		case "startSize":
			return num(v, -1) >= 0
		case "childLayout":
			return listLane(c) && v == "stackLayout"
		case "horizontalStack", "resizeParentMax", "resizeLast", "marginBottom":
			return listLane(c) && v == "0"
		case "resizeParent", "collapsible":
			return listLane(c) && v == "1"
		}
	}
	if listRow(g, c) && exportLane(g, g.cells[c.Parent]) {
		switch k {
		case "spacingLeft", "spacingRight":
			return v == "4"
		case "overflow":
			return v == "hidden"
		case "points":
			return v == "[[0,0.5],[1,0.5]]"
		case "portConstraint":
			return v == "eastwest"
		case "rotatable":
			return v == "0"
		}
	}
	if k == "shapeInside" && c.Vertex && v == "1" && (sh == "ellipse" || sh == "diamond") {
		return true
	}
	if k == "roundedPerimeter" && c.Vertex && sh == "round" && v == "1" {
		return true
	}
	if c.Edge && c.Source != c.Target && styleValue(c.Style, "edgeStyle") == "orthogonalEdgeStyle" {
		if k == "orthogonalLoop" && v == "1" || k == "jettySize" && v == "auto" {
			return true
		}
		if k == "entryPerimeter" || k == "exitPerimeter" {
			prefix := k[:len(k)-len("Perimeter")]
			st := styleMap(c.Style)
			x, y := num(st[prefix+"X"], -1), num(st[prefix+"Y"], -1)
			return (v == "0" || v == "1") && x >= 0 && x <= 1 && y >= 0 && y <= 1
		}
		if c.Value == "" && (k == "defaultLabelBackgroundColor" && v == "page" || k == "labelPadding" && v == "0 4") {
			return true
		}
	}
	return false
}

func exportEdgeScope(g *graphIndex, c *Cell, included map[string]bool) error {
	if _, proxy := g.projected[c.ID]; proxy {
		return errors.New("folded connector projection is not verified in image export")
	}
	if c.Source != "" && c.Source == c.Target {
		return errors.New("self-loop export is not verified")
	}
	for _, id := range []string{c.Source, c.Target} {
		if id != "" {
			q := g.cells[id]
			if q == nil || !q.Vertex || !included[id] || q.Relative || group(q) || !exportVertexParent(g, q) {
				return fmt.Errorf("connector %s requires both supported visible endpoints in the export scope", c.ID)
			}
		}
	}
	for _, q := range edgePath(c, g.cells) {
		if math.IsNaN(q.X) || math.IsNaN(q.Y) || math.IsInf(q.X, 0) || math.IsInf(q.Y, 0) {
			return errors.New("invalid connector geometry")
		}
	}
	return nil
}

// Known editable geometry only. A custom offset, invisible port or arbitrary
// geometry child can change the visual even when the main rectangle is valid.
func exportGeometry(c *Cell) bool {
	if c.G == nil {
		return false
	}
	for _, a := range c.G.Attr {
		if a.Name.Space != "" {
			return false
		}
		switch a.Name.Local {
		case "x", "y", "width", "height":
			if math.IsNaN(num(a.Value, math.NaN())) {
				return false
			}
		case "as":
			if a.Value != "geometry" {
				return false
			}
		case "relative":
			if a.Value != "0" && a.Value != "1" {
				return false
			}
		default:
			return false
		}
	}
	if c.Edge && c.Value != "" && c.Relative && (c.Rect.X < -1 || c.Rect.X > 1) {
		return false
	}
	point := func(n *Node) bool {
		if n.Name.Local != "mxPoint" {
			return false
		}
		for _, a := range n.Attr {
			if a.Name.Space != "" {
				return false
			}
			switch a.Name.Local {
			case "x", "y":
				if math.IsNaN(num(a.Value, math.NaN())) {
					return false
				}
			case "as":
				if a.Value != "sourcePoint" && a.Value != "targetPoint" && a.Value != "offset" {
					return false
				}
			default:
				return false
			}
		}
		for _, k := range n.Kids {
			if k.Kind == 0 {
				return false
			}
		}
		return true
	}
	seen := map[string]bool{}
	for _, n := range c.G.Kids {
		if n.Kind != 0 {
			continue
		}
		key := n.get("as")
		if seen[key] {
			return false
		}
		seen[key] = true
		if lane(c) && n.Name.Local == "mxRectangle" && key == "alternateBounds" {
			continue
		}
		if !c.Edge {
			return false
		}
		if n.Name.Local == "mxPoint" && (key == "sourcePoint" || key == "targetPoint" || key == "offset") && point(n) {
			continue
		}
		if n.Name.Local == "Array" && key == "points" && len(n.Attr) == 1 {
			for _, k := range n.Kids {
				if k.Kind == 0 && (!point(k) || k.get("as") != "") {
					return false
				}
			}
			continue
		}
		return false
	}
	return true
}

package main

import (
	"crypto/sha256"
	"fmt"
	"math"
	"strings"
)

const maxReuseCompositeCells = 32
const maxReuseCompositeDepth = 4
const maxReuseCompositeBytes = 64 << 10

// Only these bounded, inert local nodes are captured. Old document identity,
// original coordinates of the outer object, and text are never retained.
type reuseCompositePart struct {
	Parent       int
	Node         *Node
	Shape        string
	Box          Rect // absolute relative to outer origin, in world units
	Path         []Pt // decoration edge path relative to outer origin
	Group, Label bool
}
type reuseComposite struct {
	Key   string
	W, H  float64
	Parts []reuseCompositePart
	Bytes int
}

func compositeNum(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= 1e7 }
func compositeBox(r Rect) bool {
	return compositeNum(r.X) && compositeNum(r.Y) && compositeNum(r.W) && compositeNum(r.H) && r.W >= 1 && r.H >= 1 && r.W <= 10000 && r.H <= 10000
}
func compositeContains(r, b Rect) bool {
	return b.X >= r.X-.0001 && b.Y >= r.Y-.0001 && b.X+b.W <= r.X+r.W+.0001 && b.Y+b.H <= r.Y+r.H+.0001
}
func compositePointIn(r Rect, q Pt) bool {
	return compositeNum(q.X) && compositeNum(q.Y) && q.X >= r.X-.0001 && q.Y >= r.Y-.0001 && q.X <= r.X+r.W+.0001 && q.Y <= r.Y+r.H+.0001
}
func compositePlainCell(c *Cell) bool {
	if c == nil || c.Node == nil || c.Outer != c.Node || !scratchID(c.ID) || !scratchID(c.Parent) || c.G == nil || c.Vertex == c.Edge || !scratchNodeFields(c.Node, "mxCell", "id parent vertex edge value style connectable visible locked source target") {
		return false
	}
	if c.Node.get("source") != "" || c.Node.get("target") != "" || c.Source != "" || c.Target != "" {
		return false
	}
	if v := c.Node.get("vertex"); v != "" && v != "1" {
		return false
	}
	if v := c.Node.get("edge"); v != "" && v != "1" {
		return false
	}
	if v := c.Node.get("visible"); v != "" && v != "1" {
		return false
	}
	if v := c.Node.get("locked"); v != "" && v != "0" && v != "1" {
		return false
	}
	if v := c.Node.get("connectable"); v != "" && v != "0" && v != "1" && v != "true" && v != "false" {
		return false
	}
	for _, n := range c.Node.Kids {
		if n != c.G && !(n.Kind == 't' && strings.TrimSpace(n.Text) == "") {
			return false
		}
	}
	return true
}
func compositeVertexGeometry(c *Cell, root bool, children int) bool {
	g := c.G
	if !scratchNodeFields(g, "mxGeometry", "as x y width height relative") || g.get("as") != "geometry" || !scratchNumber(g, "width", true) || !scratchNumber(g, "height", true) || !scratchNumber(g, "x", false) || !scratchNumber(g, "y", false) || !compositeBox(c.Rect) {
		return false
	}
	for _, n := range g.Kids {
		if n.Kind != 't' || strings.TrimSpace(n.Text) != "" {
			return false
		}
	}
	if c.Relative {
		return !root && children == 0 && g.get("relative") == "1" && c.Rect.X >= 0 && c.Rect.X <= 1 && c.Rect.Y >= 0 && c.Rect.Y <= 1
	}
	return g.get("relative") == "" || g.get("relative") == "0"
}
func compositeLineStyle(c *Cell) (string, bool) {
	if len(c.Style) > maxStyleLength || !scratchStyle(c.Style, true) {
		return "", false
	}
	st := styleMap(c.Style)
	for k, v := range st {
		switch k {
		case "strokeColor":
			if v != "" && (len(v) != 7 || parseColor(v, transparent).A == 0) {
				return "", false
			}
		case "strokeWidth":
			if num(v, -1) < 1 || num(v, -1) > 12 {
				return "", false
			}
		case "startArrow":
			if v != "none" {
				return "", false
			}
		case "endArrow":
			if v != "none" {
				return "", false
			}
		case "edgeStyle":
			if v != "orthogonalEdgeStyle" {
				return "", false
			}
		case "rounded":
			if v != "0" {
				return "", false
			}
		case "html", "dashed", "startFill", "endFill", "connectable", "pointerEvents":
			if v != "0" && v != "1" {
				return "", false
			}
		case "startSize", "endSize":
			if num(v, -1) < 0 || num(v, -1) > 100 {
				return "", false
			}
		default:
			return "", false
		}
	}
	if st["endArrow"] != "none" {
		return "", false
	}
	return c.Style, true
}
func compositeEdgeGeometry(c *Cell) bool {
	g := c.G
	if !scratchGeometry(g, false) {
		return false
	}
	for _, k := range []string{"x", "y", "width", "height"} {
		if !tableClose(num(g.get(k), 0), 0) {
			return false
		}
	}
	a, b := false, false
	for _, n := range g.Kids {
		if n.Kind == 't' {
			continue
		}
		switch n.get("as") {
		case "sourcePoint":
			a = true
		case "targetPoint":
			b = true
		case "points":
			count := 0
			for _, p := range n.Kids {
				if p.Kind == 0 {
					count++
				}
			}
			if count > 8 {
				return false
			}
		default:
			return false
		}
	}
	return a && b
}
func compositeLabelShape(c *Cell, st map[string]string) bool {
	sh, ok := shapeFromStyle(st)
	if !ok || sh != "text" {
		return false
	}
	fill, stroke := vertexPaintColors(sh, st)
	o, f, l := shapeOpacity(st)
	return alphaColor(fill, o*f).A == 0 && alphaColor(stroke, o*l).A == 0
}
func compositeVertexStyle(c *Cell, children int) (string, string, bool, bool) {
	if lane(c) || tablePart(c) || c.Edge {
		return "", "", false, false
	}
	st := styleMap(c.Style)
	if children > 0 && hasTransformStyle(c.Style) || st["shadow"] == "1" {
		return "", "", false, false
	}
	if group(c) {
		if !exportGroup(c) {
			return "", "", false, false
		}
		return "group", c.Style, false, true
	}
	if label := compositeLabelShape(c, st); label {
		v, ok := reusableStyle(c)
		return "text", v, true, ok && children == 0
	}
	sh, ok := closedReuseShape(c, st)
	if !ok || !verifiedLibraryStyle(c, sh, st) {
		return "", "", false, false
	}
	sty, ok := reusableStyle(c)
	if !ok {
		return "", "", false, false
	}
	// The original style controls the actual paint (e.g. a text-backed box).
	actual, valid := shapeFromStyle(st)
	if !valid {
		return "", "", false, false
	}
	return actual, sty, false, true
}
func compositeAncestors(g *graphIndex, c *Cell, editing bool) bool {
	for p, d := g.cells[c.Parent], 0; p != nil && d < maxReuseCompositeDepth; p, d = g.cells[p.Parent], d+1 {
		if layerCell(p) {
			if editing {
				return g.layerEditable(p.ID)
			}
			return exportLayer(p) && g.visible[p.ID]
		}
		if !exportGroup(p) || !g.visible[p.ID] || editing && !g.editable(p.ID) {
			return false
		}
	}
	return false
}
func compositeGeometryKey(v float64) string { return fmt.Sprintf("%.0f", math.Round(v*10000)) }
func compositeOrientation(st map[string]string) string {
	d := directionAngle(st)
	r := math.Mod(rotationAngle(st), 360)
	if r < 0 {
		r += 360
	}
	return fmt.Sprintf("|d%.0f/r%s/h%t/v%t", d, compositeGeometryKey(r), st["flipH"] == "1", st["flipV"] == "1")
}

// Validation walks original sibling order and imposes a strict subtree bound.
// A nested shape with relative coordinates is accepted only as a leaf; the
// existing renderer does not interpret arbitrary relative ancestor transforms.
func buildReuseComposite(g *graphIndex, outer *Cell, editing bool) (reuseComposite, []*Cell, bool) {
	if outer == nil || !connectableVertex(outer) || len(g.children[outer.ID]) == 0 || !compositeAncestors(g, outer, editing) || lane(outer) || tablePart(outer) || !compositeBox(outer.Rect) {
		return reuseComposite{}, nil, false
	}
	outerRect := absRect(outer, g.cells)
	if !compositeBox(outerRect) {
		return reuseComposite{}, nil, false
	}
	out := reuseComposite{W: outerRect.W, H: outerRect.H}
	var cells []*Cell
	ids := map[string]bool{}
	size := 0
	var key strings.Builder
	var visit func(*Cell, *Cell, int, int) bool
	visit = func(c, parent *Cell, pi, depth int) bool {
		if depth > maxReuseCompositeDepth || len(out.Parts) >= maxReuseCompositeCells || !compositePlainCell(c) || ids[c.ID] || g.cells[c.ID] != c || !g.visible[c.ID] || editing && !g.editable(c.ID) {
			return false
		}
		if parent != nil && c.Parent != parent.ID {
			return false
		}
		children := g.children[c.ID]
		if c.Edge && len(children) > 0 {
			return false
		}
		ids[c.ID] = true
		cells = append(cells, c)
		local := reuseCompositePart{Parent: pi}
		var style string
		st := styleMap(c.Style)
		pos := outerRect
		if parent != nil {
			pos = absRect(parent, g.cells)
		}
		if c.Edge {
			if parent == nil || !compositeEdgeGeometry(c) {
				return false
			}
			var ok bool
			style, ok = compositeLineStyle(c)
			if !ok {
				return false
			}
			local.Shape = "connect"
			path := edgePath(c, g.cells)
			if len(path) < 2 || len(path) > 20 {
				return false
			}
			for _, q := range path {
				if !compositePointIn(pos, q) || !compositePointIn(outerRect, q) {
					return false
				}
				local.Path = append(local.Path, Pt{q.X - outerRect.X, q.Y - outerRect.Y})
			}
			key.WriteString("line[")
			for _, q := range local.Path {
				key.WriteString(compositeGeometryKey(q.X/out.W) + "," + compositeGeometryKey(q.Y/out.H) + ";")
			}
			key.WriteString("]")
		} else {
			if !compositeVertexGeometry(c, parent == nil, len(children)) {
				return false
			}
			sh, sty, label, ok := compositeVertexStyle(c, len(children))
			if !ok || parent == nil && (label || sh == "group") {
				return false
			}
			local.Shape, style, local.Label = sh, sty, label
			local.Group = sh == "group"
			r := absRect(c, g.cells)
			if !compositeBox(r) || !compositeContains(pos, r) || !compositeContains(outerRect, r) {
				return false
			}
			local.Box = Rect{r.X - outerRect.X, r.Y - outerRect.Y, r.W, r.H}
			if !local.Group && !local.Label {
				pts, detail := transformedShape(r, sh, st)
				if len(pts) < 3 {
					return false
				}
				for _, q := range pts {
					if !compositePointIn(pos, q) || !compositePointIn(outerRect, q) {
						return false
					}
				}
				for _, line := range detail {
					for _, q := range line {
						if !compositePointIn(pos, q) || !compositePointIn(outerRect, q) {
							return false
						}
					}
				}
			}
			if !local.Label {
				ty := "group"
				if !local.Group {
					var ok bool
					fingerprintShape := sh
					if q, yes := closedReuseShape(c, st); yes {
						fingerprintShape = q
					}
					ty, ok = typeFingerprint(c, fingerprintShape, st)
					if !ok {
						return false
					}
				}
				key.WriteString(ty + "[")
				if parent != nil {
					for _, v := range []float64{local.Box.X / out.W, local.Box.Y / out.H, local.Box.W / out.W, local.Box.H / out.H} {
						key.WriteString(compositeGeometryKey(v) + ",")
					}
					key.WriteString(compositeOrientation(st))
				}
			}
		}
		// Duplicate identities/unknown metadata are never copied. Values are
		// deliberately replaced with empty text, including private child labels.
		n := cloneNode(c.Node)
		n.set("id", "")
		n.set("parent", "")
		n.set("value", "")
		n.set("style", style)
		if parent == nil {
			n.child("mxGeometry").set("x", "0")
			n.child("mxGeometry").set("y", "0")
		}
		size += len(n.bytes()) + 256 + 16*len(local.Path)
		if size > maxReuseCompositeBytes {
			return false
		}
		local.Node = n
		idx := len(out.Parts)
		out.Parts = append(out.Parts, local)
		for _, child := range children {
			if !visit(child, c, idx, depth+1) {
				return false
			}
		}
		if !c.Edge && !local.Label {
			key.WriteString("]")
		}
		return true
	}
	if !visit(outer, nil, -1, 0) {
		return reuseComposite{}, nil, false
	}
	// Existing independent outside connectors to the *outer* vertex are allowed
	// but not copied. References to decorations are not verified port semantics.
	// Lazily build one reverse terminal set for this ephemeral graph. Every
	// captured edge is independent (no terminals), so any inbound/outbound
	// terminal reference to a non-outer child invalidates the decoration.
	if g.reuseTerminalRefs == nil {
		g.reuseTerminalRefs = map[string]bool{}
		for _, e := range g.order {
			if e.Edge {
				if e.Source != "" {
					g.reuseTerminalRefs[e.Source] = true
				}
				if e.Target != "" {
					g.reuseTerminalRefs[e.Target] = true
				}
			}
		}
	}
	for id := range ids {
		if id != outer.ID && g.reuseTerminalRefs[id] {
			return reuseComposite{}, nil, false
		}
	}
	for _, c := range cells {
		if clipUnknownReference(c.Node, c.Node, c.Node, ids) {
			return reuseComposite{}, nil, false
		}
	}
	// An all-label body is still the same leaf shape type. Leave it to the
	// ordinary used-style path rather than advertising a fake composite.
	painted := false
	for _, p := range out.Parts[1:] {
		if !p.Group && !p.Label {
			painted = true
			break
		}
	}
	if !painted {
		return reuseComposite{}, nil, false
	}
	hash := sha256.Sum256([]byte(key.String()))
	out.Key = fmt.Sprintf("composite:%x", hash[:])
	out.Bytes = size
	return out, cells, true
}
func captureReuseComposite(g *graphIndex, c *Cell) (reuseComposite, bool) {
	if g == nil || c == nil {
		return reuseComposite{}, false
	}
	c = g.cells[c.ID]
	u, _, ok := buildReuseComposite(g, c, true)
	return u, ok
}

// Called inside the caller's one atomic Session.change operation. Generate all
// IDs and node clones first; the original XML/label/attachment never reappears.
func insertReuseComposite(s *Session, u reuseComposite, center Pt) string {
	if s == nil || s.Doc == nil || !s.canInsert() || len(u.Parts) < 2 || len(u.Parts) > maxReuseCompositeCells || !compositeNum(center.X) || !compositeNum(center.Y) || u.W < 1 || u.H < 1 || u.W > 10000 || u.H > 10000 || len(s.data())+maxReuseCompositeBytes*2 > maxFile {
		return ""
	}
	layer := s.activeLayer(s.graph())
	x, y := s.snap(center.X-u.W/2), s.snap(center.Y-u.H/2)
	if !compositeNum(x) || !compositeNum(y) {
		return ""
	}
	for i, p := range u.Parts {
		if p.Node == nil || i == 0 && p.Parent != -1 || i > 0 && (p.Parent < 0 || p.Parent >= i) {
			return ""
		}
	}
	page := s.page()
	ids := make([]string, len(u.Parts))
	nodes := make([]*Node, len(u.Parts))
	for i, p := range u.Parts {
		ids[i] = page.id()
		n := cloneNode(p.Node)
		n.set("id", ids[i])
		parent := layer
		if i > 0 {
			parent = ids[p.Parent]
		}
		n.set("parent", parent)
		n.set("value", "")
		if i == 0 {
			g := n.child("mxGeometry")
			g.set("x", fmtNum(x))
			g.set("y", fmtNum(y))
		}
		nodes[i] = n
	}
	root := page.Model.child("root")
	root.Kids = append(root.Kids, nodes...)
	return ids[0]
}

func drawReuseComposite(p Painter, r Rect, u reuseComposite) {
	if u.W <= 0 || u.H <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	scale := min(r.W/u.W, r.H/u.H)
	x, y := r.X+(r.W-u.W*scale)/2, r.Y+(r.H-u.H*scale)/2
	for _, a := range u.Parts {
		if a.Group || a.Label || a.Node == nil {
			continue
		}
		st := styleMap(a.Node.get("style"))
		sw := max(.8, min(3, num(st["strokeWidth"], 1)*scale))
		o, f, l := shapeOpacity(st)
		if len(a.Path) > 1 {
			pts := make([]Pt, len(a.Path))
			for i, q := range a.Path {
				pts[i] = Pt{x + q.X*scale, y + q.Y*scale}
			}
			p.styleStroke(pts, sw, alphaColor(parseColor(st["strokeColor"], ink), o*l), false, st, false)
			continue
		}
		b := Rect{x + a.Box.X*scale, y + a.Box.Y*scale, a.Box.W * scale, a.Box.H * scale}
		pts, details := transformedShapeScaled(b, a.Shape, st, scale)
		fill, stroke := vertexPaintColors(a.Shape, st)
		p.poly(pts, alphaColor(fill, o*f))
		p.styleStroke(pts, sw, alphaColor(stroke, o*l), true, st, false)
		for _, d := range details {
			p.styleStroke(d, sw, alphaColor(stroke, o*l), false, st, false)
		}
	}
}

// Export uses this exact structural validator, but ignores edit locks on
// visible cells. Only complete captured-looking subtrees are added to the
// existing ordinary exporter; partial or unknown stencils remain refused.
func compositeExportCells(g *graphIndex, included map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, c := range g.order {
		if out[c.ID] || !c.Vertex || group(c) || lane(c) || tablePart(c) || len(g.children[c.ID]) == 0 {
			continue
		}
		_, cells, ok := buildReuseComposite(g, c, false)
		if !ok {
			continue
		}
		complete := true
		for _, v := range cells {
			if !included[v.ID] {
				complete = false
				break
			}
		}
		if complete {
			for _, v := range cells {
				out[v.ID] = true
			}
		}
	}
	return out
}
func compositeExportStyle(c *Cell, k, v string) bool {
	if !c.Vertex {
		return c.Edge && (k == "connectable" || k == "pointerEvents") && (v == "0" || v == "1")
	}
	switch k {
	case "points":
		return safeReusePorts(v)
	case "connectable", "pointerEvents", "resizable", "movable", "editable", "deletable", "rotatable", "noLabel":
		return v == "0" || v == "1"
	case "portConstraint":
		return v == "eastwest" || v == "northsouth" || v == "east" || v == "west" || v == "north" || v == "south"
	case "overflow":
		return v == "hidden"
	case "legacyAnchorPoints":
		return v == "0" || v == "1"
	}
	return false
}

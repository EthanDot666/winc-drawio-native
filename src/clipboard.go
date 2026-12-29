package main

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const maxClipboardBytes = 4 << 20
const maxClipboardCells = 1000

// Stable Winc exposes no cross-application graph clipboard in the API used by
// this plugin. Keep this bounded graph selection in the current document tab.
func clipboardNode(n *Node) (*Node, string) {
	if n == nil {
		return nil, ""
	}
	c := n
	if n.Name.Local != "mxCell" {
		c = n.child("mxCell")
	}
	if c == nil {
		return nil, ""
	}
	id := n.get("id")
	if id == "" {
		id = c.get("id")
	}
	return c, id
}
func plainClipboardCell(g *graphIndex, c *Cell) bool {
	if c == nil || c.ID == "" || !g.editable(c.ID) || !layerCell(g.cells[c.Parent]) || len(g.children[c.ID]) != 0 || c.G == nil {
		return false
	}
	if c.Outer != c.Node && c.Node.get("id") != "" && c.Node.get("id") != c.ID {
		return false
	}
	if c.Vertex {
		_, ok := drawShape(c)
		return ok && !c.Relative && !group(c) && !lane(c)
	}
	return c.Edge && styleValue(c.Style, "sourcePort") == "" && styleValue(c.Style, "targetPort") == "" && len(edgePath(c, g.cells)) >= 2
}
func finiteCoord(v string) bool {
	if v == "" {
		return false
	}
	x, e := strconv.ParseFloat(v, 64)
	return e == nil && !math.IsNaN(x) && !math.IsInf(x, 0) && math.Abs(x) <= 1e7
}

// Point coordinates that move with a standalone or internal edge. Relative
// mxGeometry x/y and label offset intentionally remain unchanged.
func clipboardRoutePoints(c *Cell) ([]*Node, bool) {
	var pts []*Node
	if c == nil || c.G == nil {
		return nil, false
	}
	for _, k := range c.G.Kids {
		if k.Kind != 0 {
			continue
		}
		switch {
		case k.Name.Local == "mxPoint" && (k.get("as") == "sourcePoint" || k.get("as") == "targetPoint"):
			pts = append(pts, k)
		case k.Name.Local == "Array" && k.get("as") == "points":
			for _, q := range k.Kids {
				if q.Kind != 0 {
					continue
				}
				if q.Name.Local != "mxPoint" {
					return nil, false
				}
				pts = append(pts, q)
			}
		case k.Name.Local == "mxPoint" && k.get("as") == "offset":
			// relative label offset is unchanged
		default:
			// Unknown coordinate geometry cannot be translated safely.
			return nil, false
		}
	}
	for _, pt := range pts {
		if !finiteCoord(pt.get("x")) || !finiteCoord(pt.get("y")) {
			return nil, false
		}
	}
	return pts, true
}
func translatedPoint(n *Node, dx, dy float64) bool {
	for _, key := range []string{"x", "y"} {
		if v := n.get(key); v != "" && !finiteCoord(v) {
			return false
		}
	}
	x, y := num(n.get("x"), 0)+dx, num(n.get("y"), 0)+dy
	if math.Abs(x) > 1e7 || math.Abs(y) > 1e7 {
		return false
	}
	if dx != 0 {
		n.set("x", strconv.FormatFloat(x, 'f', -1, 64))
	}
	if dy != 0 {
		n.set("y", strconv.FormatFloat(y, 'f', -1, 64))
	}
	return true
}

// Reject recognizable unknown references to copied identities rather than
// silently changing their semantics. Plain text labels are literal text; other
// XML is preserved when it does not reference a copied cell ID.
func clipContainsID(v string, ids map[string]bool, allowNumeric bool) bool {
	for i := 0; i < len(v); {
		for i < len(v) && !idChar(v[i]) {
			i++
		}
		start := i
		for i < len(v) && idChar(v[i]) {
			i++
		}
		if start < i && ids[v[start:i]] {
			_, e := strconv.ParseInt(v[start:i], 10, 64)
			if allowNumeric || e != nil {
				return true
			}
		}
	}
	return false
}

// Numeric geometry and ordinary display settings are not references, even
// when a legacy diagram has numeric cell IDs. Known identity keys and
// recognizable unknown metadata are still checked.
func clipReferenceAttr(n *Node, k, v string, ids map[string]bool) bool {
	if n.Name.Local == "mxGeometry" || n.Name.Local == "mxPoint" || n.Name.Local == "mxRectangle" {
		switch k {
		case "x", "y", "width", "height", "relative", "as":
			return false
		}
	}
	if n.Name.Local == "mxCell" {
		switch k {
		case "vertex", "edge", "visible", "collapsed", "connectable", "locked":
			return false
		}
		if k == "style" {
			for _, part := range strings.Split(v, ";") {
				key, value, ok := strings.Cut(part, "=")
				if !ok {
					continue
				}
				lower := strings.ToLower(key)
				possible := strings.Contains(lower, "ref") || strings.Contains(lower, "port") || strings.Contains(lower, "link") || strings.Contains(lower, "source") || strings.Contains(lower, "target")
				if clipContainsID(value, ids, possible) {
					return true
				}
			}
			return false
		}
	}
	if k == "value" || k == "label" {
		// Plain labels are not identity references; retain linked markup
		// cautiously, and protect recognizable links instead of rewriting.
		if !strings.Contains(v, "href") && !strings.Contains(v, "data:") {
			return false
		}
	}
	return clipContainsID(v, ids, true)
}
func clipUnknownReference(n, root, inner *Node, ids map[string]bool) bool {
	if n == nil {
		return false
	}
	for _, a := range n.Attr {
		k := a.Name.Local
		if a.Name.Space == "" && (n == root || n == inner) && (k == "id" || k == "parent" || k == "source" || k == "target") {
			continue
		}
		if clipReferenceAttr(n, k, a.Value, ids) {
			return true
		}
	}
	if clipContainsID(n.Text, ids, true) {
		return true
	}
	for _, q := range n.Kids {
		if clipUnknownReference(q, root, inner, ids) {
			return true
		}
	}
	return false
}
func (s *Session) clipboardPlan(cut bool) ([]*Cell, map[string]bool, error) {
	g := s.graph()
	sel := map[string]bool{}
	vertices := map[string]bool{}
	if len(s.Selected) == 0 {
		return nil, nil, errors.New("select a diagram subgraph first")
	}
	layer := ""
	for id := range s.Selected {
		c := g.cells[id]
		if !plainClipboardCell(g, c) {
			return nil, nil, errors.New("copy requires supported unlocked direct-layer cells")
		}
		if layer == "" {
			layer = c.Parent
		}
		if layer != c.Parent {
			return nil, nil, errors.New("copy one layer at a time")
		}
		sel[id] = true
		if c.Vertex {
			vertices[id] = true
		}
	}
	for _, c := range g.order {
		if !c.Edge {
			continue
		}
		in0, in1 := vertices[c.Source], vertices[c.Target]
		if in0 && in1 {
			if !plainClipboardCell(g, c) || c.Parent != layer {
				return nil, nil, errors.New("internal connector is locked, hidden or unsupported")
			}
			sel[c.ID] = true
		} else if sel[c.ID] {
			// Free-standing edges are copied with their independent endpoints.
			// Edges attached to an unselected vertex cannot point back to originals.
			if c.Source != "" || c.Target != "" {
				return nil, nil, errors.New("select both connected vertices, or omit external connector")
			}
			if pointAttr(c, "sourcePoint") == nil || pointAttr(c, "targetPoint") == nil {
				return nil, nil, errors.New("free connector is missing endpoints")
			}
		} else if cut && (in0 || in1) {
			return nil, nil, errors.New("cut would remove an external connector; select the complete subgraph")
		}
	}
	seen := map[string]bool{}
	for _, c := range allCells(s.page()) {
		if sel[c.ID] {
			if seen[c.ID] {
				return nil, nil, errors.New("duplicate cell ID; copy refused")
			}
			seen[c.ID] = true
		}
	}
	for id := range sel {
		for i := range len(id) {
			if !idChar(id[i]) {
				return nil, nil, errors.New("unverified cell ID characters; copy refused")
			}
		}
	}
	if len(sel) > maxClipboardCells {
		return nil, nil, errors.New("clipboard cell limit")
	}
	var out []*Cell
	total := 0
	for _, c := range g.order {
		if !sel[c.ID] {
			continue
		}
		if c.Edge {
			if _, ok := clipboardRoutePoints(c); !ok {
				return nil, nil, errors.New("unsupported connector geometry; original preserved")
			}
		}
		if clipUnknownReference(c.Outer, c.Outer, c.Node, sel) {
			return nil, nil, errors.New("clipboard contains unrecognized references")
		}
		total += len(c.Outer.bytes())
		if total > maxClipboardBytes {
			return nil, nil, errors.New("clipboard size limit")
		}
		out = append(out, c)
	}
	if len(out) != len(sel) {
		return nil, nil, errors.New("ambiguous selection")
	}
	if cut {
		if s.ReadOnly || !s.canDelete() {
			return nil, nil, errors.New("selection is protected")
		}
		// Block recognizable references in any retained decoded page/metadata.
		skipped := map[*Node]bool{}
		for _, c := range out {
			skipped[c.Outer] = true
		}
		var refs func(*Node) bool
		refs = func(n *Node) bool {
			if n == nil || skipped[n] {
				return false
			}
			for _, a := range n.Attr {
				if clipReferenceAttr(n, a.Name.Local, a.Value, sel) {
					return true
				}
			}
			// Ignore compressed payload strings, but scan their decoded model below.
			if n.Name.Local != "diagram" && clipContainsID(n.Text, sel, true) {
				return true
			}
			for _, q := range n.Kids {
				if n.Name.Local == "diagram" && q.Kind == 't' {
					continue
				}
				if refs(q) {
					return true
				}
			}
			return false
		}
		if refs(s.Doc.Root) {
			return nil, nil, errors.New("cut would break a retained reference")
		}
		for _, p := range s.Doc.Pages {
			if refs(p.Model) {
				return nil, nil, errors.New("cut would break a retained reference")
			}
		}
	}
	return out, sel, nil
}

func (s *Session) captureClipboard(cut bool) bool {
	cs, ids, e := s.clipboardPlan(cut)
	if e != nil {
		s.Message = e.Error()
		return false
	}
	var copied []*Node
	for _, c := range cs {
		copied = append(copied, cloneNode(c.Outer))
	}
	if cut {
		before := s.Version
		s.change(func() { s.page().remove(ids); s.Selected = map[string]bool{} })
		if s.Version == before {
			s.Message = "Cut not applied"
			return false
		}
	}
	s.Clipboard = copied
	s.ClipboardWasCut = cut
	s.ClipboardPasteCount = 0
	s.Message = fmt.Sprintf(s.tr("Copied %d cells internally", "已内部复制 %d 个对象"), len(copied))
	if cut {
		s.Message = fmt.Sprintf(s.tr("Cut %d cells internally", "已内部剪切 %d 个对象"), len(copied))
	}
	return true
}
func (s *Session) copyCells()  { s.captureClipboard(false) }
func (s *Session) cutCells()   { s.captureClipboard(true) }
func (s *Session) pasteCells() { s.pasteCellsOffset(nil) }

// An explicit offset lets the local scratchpad position a remapped copy without
// replacing the tab clipboard or changing the established paste behavior.
func (s *Session) pasteCellsOffset(offset *Pt) {
	if len(s.Clipboard) == 0 || !s.canInsert() {
		s.Message = s.tr("Paste unavailable: clipboard or active layer", "无法粘贴：剪贴板或活动图层")
		return
	}
	layer := s.activeLayer(s.graph())
	used := map[string]bool{}
	expanded := 0
	elementCount := 0
	var countNodes func(*Node)
	countNodes = func(n *Node) {
		if n == nil {
			return
		}
		if n.Kind == 0 {
			elementCount++
		}
		for _, q := range n.Kids {
			countNodes(q)
		}
	}
	for _, p := range s.Doc.Pages {
		countNodes(p.Model)
		expanded += len(p.Model.bytes())
		for _, c := range allCells(p) {
			used[c.ID] = true
			used[c.Node.get("id")] = true
		}
	}
	mapping := map[string]string{}
	for _, outer := range s.Clipboard {
		inner, id := clipboardNode(outer)
		if inner == nil || id == "" || mapping[id] != "" {
			s.Message = "Invalid clipboard"
			return
		}
		for {
			s.ClipboardSerial++
			q := fmt.Sprintf("dot-copy-%d", s.ClipboardSerial)
			if !used[q] {
				mapping[id] = q
				used[q] = true
				break
			}
		}
	}
	count := s.ClipboardPasteCount + 1
	delta := float64(count * 20)
	if s.ClipboardWasCut {
		delta -= 20
	}
	dx, dy := delta, delta
	if offset != nil {
		dx, dy = offset.X, offset.Y
	}
	var out []*Node
	selected := map[string]bool{}
	size := 0
	for _, old := range s.Clipboard {
		n := cloneNode(old)
		inner, id := clipboardNode(n)
		newID := mapping[id]
		if n == inner || n.get("id") != "" {
			n.set("id", newID)
		}
		if inner.get("id") != "" {
			inner.set("id", newID)
		}
		inner.set("parent", layer)
		for _, k := range []string{"source", "target"} {
			if v := inner.get(k); v != "" {
				dst := mapping[v]
				if dst == "" {
					s.Message = "External clipboard endpoint refused"
					return
				}
				inner.set(k, dst)
			}
		}
		geo := inner.child("mxGeometry")
		if geo == nil {
			s.Message = "Missing clipboard geometry"
			return
		}
		if inner.get("vertex") == "1" {
			if !translatedPoint(geo, dx, dy) {
				s.Message = "Pasted position exceeds limit"
				return
			}
			// Plain direct vertices may carry alternate bounds; move their absolute
			// locations with the primary geometry, leave relative offsets alone.
			for _, q := range geo.Kids {
				if q.Name.Local == "mxRectangle" && q.get("as") == "alternateBounds" {
					if !translatedPoint(q, dx, dy) {
						s.Message = "Alternate bounds exceed limit"
						return
					}
				}
			}
		} else {
			pts, ok := clipboardRoutePoints(&Cell{G: geo})
			if !ok {
				s.Message = "Unsupported clipboard route"
				return
			}
			for _, q := range pts {
				if !translatedPoint(q, dx, dy) {
					s.Message = "Clipboard point exceeds limit"
					return
				}
			}
		}
		size += len(n.bytes())
		countNodes(n)
		out = append(out, n)
		selected[newID] = true
	}
	original := s.data()
	if original == nil || elementCount > 190000 || expanded+size > maxFile || len(original)+size*2+1024 > maxFile {
		s.Message = "Paste exceeds file size limit"
		return
	}
	before := s.Version
	s.change(func() { r := s.page().Model.child("root"); r.Kids = append(r.Kids, out...); s.Selected = selected })
	if s.Version != before {
		s.ClipboardPasteCount = count
		s.Message = fmt.Sprintf(s.tr("Pasted %d cells", "已粘贴 %d 个对象"), len(out))
	}
}

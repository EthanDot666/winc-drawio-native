package main

import (
	"fmt"
	"math"
	"strings"
)

// Standard Classic table XML, observed in actual draw.io 3x3 insertion. It
// remains a real mxGraph table, not a flattened collection of boxes.
const tableParentStyle = "shape=table;startSize=0;container=1;collapsible=0;childLayout=tableLayout;fixedHeader=1;tableRender=collapsed;"
const tableRowStyle = "shape=tableRow;horizontal=0;startSize=0;swimlaneHead=0;swimlaneBody=0;strokeColor=inherit;collapsible=0;dropTarget=0;fillColor=none;points=[[0,0.5],[1,0.5]];portConstraint=eastwest;fixedHeader=1;"
const tableCellStyle = "shape=partialRectangle;html=1;whiteSpace=wrap;connectable=0;strokeColor=inherit;overflow=hidden;fillColor=none;pointerEvents=1;"
const maxTableSide = 12
const tableColumnWidth = 60.
const tableRowHeight = 40.

func tableParent(c *Cell) bool {
	return c != nil && c.Vertex && styleValue(c.Style, "shape") == "table"
}
func tableRow(c *Cell) bool {
	return c != nil && c.Vertex && styleValue(c.Style, "shape") == "tableRow"
}
func tableCell(c *Cell) bool {
	return c != nil && c.Vertex && styleValue(c.Style, "shape") == "partialRectangle"
}
func tablePart(c *Cell) bool { return tableParent(c) || tableRow(c) || tableCell(c) }
func tableOwner(g *graphIndex, c *Cell) *Cell {
	if tableParent(c) {
		return c
	}
	if tableCell(c) {
		c = g.cells[c.Parent]
	}
	if tableRow(c) {
		p := g.cells[c.Parent]
		if tableParent(p) {
			return p
		}
	}
	return nil
}
func tableClose(a, b float64) bool { return math.Abs(a-b) < .0001 }
func tableFinite(v float64) bool   { return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= 1e7 }
func tableColor(v string, allowNone bool) bool {
	return allowNone && v == "none" || len(v) == 7 && parseColor(v, transparent).A == 255
}
func tableStyleValid(c *Cell, expected string) bool {
	want := styleMap(expected)
	got := styleMap(c.Style)
	for k, v := range want {
		if got[k] != v && !(tableCell(c) && k == "html" && got[k] == "0") {
			return false
		}
	}
	seen := map[string]bool{}
	for _, part := range strings.Split(c.Style, ";") {
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok || seen[k] {
			return false
		}
		seen[k] = true
		if _, ok := want[k]; ok {
			continue
		}
		if k == "locked" && (v == "0" || v == "1") {
			continue
		}
		// Plain table supports inherited border and solid background. Labels may
		// use the verified native text styles; merge/span, custom sides or titles
		// are not implied by the simple partialRectangle style.
		if tableParent(c) {
			if (k == "strokeColor" || k == "fillColor") && tableColor(v, k == "fillColor") {
				continue
			}
			if k == "strokeWidth" && num(v, -1) >= 1 && num(v, -1) <= 12 {
				continue
			}
		}
		if tableCell(c) {
			switch k {
			case "fontColor":
				if tableColor(v, false) {
					continue
				}
			case "fontSize":
				if num(v, -1) >= 7 && num(v, -1) <= 65 {
					continue
				}
			case "fontStyle":
				if v == "0" || v == "1" || v == "2" || v == "3" || v == "4" || v == "5" || v == "6" || v == "7" || v == "8" || v == "9" || v == "10" || v == "11" || v == "12" || v == "13" || v == "14" || v == "15" {
					continue
				}
			case "align":
				if v == "left" || v == "center" || v == "right" {
					continue
				}
			case "verticalAlign":
				if v == "top" || v == "middle" || v == "bottom" {
					continue
				}
			}
		}
		return false
	}
	return true
}
func tablePlainNode(c *Cell, expected string, alternate bool) bool {
	if c == nil || c.Outer != c.Node || c.Node == nil || c.Node.Name.Local != "mxCell" || c.Node.Name.Space != "" || c.G == nil || c.G.Name.Local != "mxGeometry" || c.G.Name.Space != "" || c.Relative || c.Edge || !c.Vertex || c.Source != "" || c.Target != "" || c.ID == "" || !tableStyleValid(c, expected) {
		return false
	}
	for _, a := range c.Node.Attr {
		if a.Name.Space != "" {
			return false
		}
		switch a.Name.Local {
		case "id", "parent", "vertex", "style", "value":
		case "locked":
			if a.Value != "0" && a.Value != "1" {
				return false
			}
		case "visible":
			if a.Value != "1" {
				return false
			}
		default:
			return false
		}
	}
	if !tableCell(c) && c.Value != "" {
		return false
	}
	for _, v := range []float64{c.Rect.X, c.Rect.Y, c.Rect.W, c.Rect.H} {
		if !tableFinite(v) {
			return false
		}
	}
	if c.Rect.W < 12 || c.Rect.H < 12 {
		return false
	}
	for _, a := range c.G.Attr {
		if a.Name.Space != "" {
			return false
		}
		switch a.Name.Local {
		case "x", "y", "width", "height":
			if !finiteCoord(a.Value) {
				return false
			}
		case "as":
			if a.Value != "geometry" {
				return false
			}
		default:
			return false
		}
	}
	if c.G.get("as") != "geometry" || c.G.get("width") == "" || c.G.get("height") == "" {
		return false
	}
	for _, kid := range c.Node.Kids {
		if kid != c.G && (kid.Kind != 't' || strings.TrimSpace(kid.Text) != "") {
			return false
		}
	}
	count := 0
	for _, n := range c.G.Kids {
		if n.Kind != 0 {
			if n.Kind != 't' || strings.TrimSpace(n.Text) != "" {
				return false
			}
			continue
		}
		count++
		if !alternate || n.Name.Local != "mxRectangle" || n.Name.Space != "" || n.get("as") != "alternateBounds" {
			return false
		}
		for _, a := range n.Attr {
			if a.Name.Space != "" {
				return false
			}
			switch a.Name.Local {
			case "width", "height":
				if !finiteCoord(a.Value) {
					return false
				}
			case "x", "y":
				if !finiteCoord(a.Value) || num(a.Value, -1) != 0 {
					return false
				}
			case "as":
			default:
				return false
			}
		}
		if !tableClose(num(n.get("width"), -1), c.Rect.W) || !tableClose(num(n.get("height"), -1), c.Rect.H) {
			return false
		}
		for _, kid := range n.Kids {
			if kid.Kind != 't' || strings.TrimSpace(kid.Text) != "" {
				return false
			}
		}
	}
	return (!alternate && count == 0) || (alternate && count == 1)
}

// Verify complete rectangular sibling layout, including every alternate bound.
// Unknown structures remain in XML and are never silently reorganized.
func tableCheck(g *graphIndex, p *Cell, editing bool) bool {
	if !tableParent(p) || !tablePlainNode(p, tableParentStyle, false) || !layerCell(g.cells[p.Parent]) || !g.visible[p.ID] || editing && !g.editable(p.ID) {
		return false
	}
	rows := g.children[p.ID]
	if len(rows) < 1 || len(rows) > maxTableSide {
		return false
	}
	var widths []float64
	y := 0.
	for ri, r := range rows {
		if !tableRow(r) || !tablePlainNode(r, tableRowStyle, false) || !g.visible[r.ID] || editing && !g.editable(r.ID) || !tableClose(r.Rect.X, 0) || !tableClose(r.Rect.Y, y) || !tableClose(r.Rect.W, p.Rect.W) || r.Rect.H > 3000 {
			return false
		}
		cs := g.children[r.ID]
		if len(cs) < 1 || len(cs) > maxTableSide || ri > 0 && len(cs) != len(widths) {
			return false
		}
		x := 0.
		for ci, c := range cs {
			if !tableCell(c) || !tablePlainNode(c, tableCellStyle, true) || len(g.children[c.ID]) != 0 || !g.visible[c.ID] || editing && !g.editable(c.ID) || !tableClose(c.Rect.X, x) || !tableClose(c.Rect.Y, 0) || !tableClose(c.Rect.H, r.Rect.H) || c.Rect.W > 3000 {
				return false
			}
			if ri == 0 {
				widths = append(widths, c.Rect.W)
			} else if !tableClose(c.Rect.W, widths[ci]) {
				return false
			}
			x += c.Rect.W
		}
		if !tableClose(x, p.Rect.W) {
			return false
		}
		y += r.Rect.H
	}
	return tableClose(y, p.Rect.H)
}
func simpleTable(g *graphIndex, c *Cell) bool { return tableCheck(g, c, true) }
func tableVisualSupported(g *graphIndex, c *Cell) bool {
	p := tableOwner(g, c)
	if p == nil {
		return false
	}
	if g.tableVisual == nil {
		g.tableVisual = map[string]bool{}
	}
	if ok, seen := g.tableVisual[p.ID]; seen {
		return ok
	}
	ok := tableCheck(g, p, false)
	g.tableVisual[p.ID] = ok
	return ok
}
func tableIDs(g *graphIndex, p *Cell) map[string]bool {
	ids := map[string]bool{p.ID: true}
	for _, r := range g.children[p.ID] {
		ids[r.ID] = true
		for _, c := range g.children[r.ID] {
			ids[c.ID] = true
		}
	}
	return ids
}
func tableHasExternal(g *graphIndex, p *Cell) bool {
	ids := tableIDs(g, p)
	for _, e := range g.order {
		if e.Edge && (ids[e.Source] || ids[e.Target]) {
			return true
		}
	}
	return false
}
func tableMoveAllowed(g *graphIndex, c *Cell) bool {
	return tableParent(c) && simpleTable(g, c) && !tableHasExternal(g, c)
}
func tableEditLabelAllowed(g *graphIndex, c *Cell) bool {
	return tableCell(c) && simpleTable(g, tableOwner(g, c)) && !tableHasExternal(g, tableOwner(g, c))
}

// Shared effective paint style. The original inherited stroke remains in XML;
// rows are layout-only, cells own grid borders and the parent owns background.
func tablePaintStyle(g *graphIndex, c *Cell, st map[string]string) {
	p := tableOwner(g, c)
	if p == nil {
		return
	}
	if tableParent(c) {
		if st["strokeColor"] == "" {
			st["strokeColor"] = "#000000"
		}
		return
	}
	// Row/cell geometry exists for editing/labels, but the parent owns grid
	// strokes. Painting a common border twice darkens antialiased junctions.
	st["strokeColor"] = "none"
	st["fillColor"] = "none"
}
func tableGridLines(g *graphIndex, p *Cell, r Rect) [][]Pt {
	if !tableParent(p) || !tableVisualSupported(g, p) {
		return nil
	}
	rows := g.children[p.ID]
	cols := g.children[rows[0].ID]
	out := make([][]Pt, 0, len(rows)+len(cols)-2)
	for _, row := range rows[1:] {
		y := r.Y + r.H*row.Rect.Y/p.Rect.H
		out = append(out, []Pt{{r.X, y}, {r.X + r.W, y}})
	}
	for _, cell := range cols[1:] {
		x := r.X + r.W*cell.Rect.X/p.Rect.W
		out = append(out, []Pt{{x, r.Y}, {x, r.Y + r.H}})
	}
	return out
}
func tableExportAllowed(g *graphIndex, c *Cell, included map[string]bool) bool {
	p := tableOwner(g, c)
	if p == nil {
		return false
	}
	if g.exportParents != nil {
		if ok, seen := g.exportParents[p.ID]; seen {
			return ok
		}
	}
	ok := tableVisualSupported(g, c) && exportLayer(g.cells[p.Parent]) && !tableHasExternal(g, p)
	if ok {
		for id := range tableIDs(g, p) {
			if !included[id] {
				ok = false
				break
			}
		}
	}
	if g.exportParents != nil {
		g.exportParents[p.ID] = ok
	}
	return ok
}

func makeTableNode(id, parent, style string, r Rect, cell bool) *Node {
	n := elem("mxCell", map[string]string{"id": id, "parent": parent, "vertex": "1", "style": style, "value": ""})
	attrs := map[string]string{"width": fmtNum(r.W), "height": fmtNum(r.H), "as": "geometry"}
	if r.X != 0 {
		attrs["x"] = fmtNum(r.X)
	}
	if r.Y != 0 {
		attrs["y"] = fmtNum(r.Y)
	}
	g := elem("mxGeometry", attrs)
	n.Kids = []*Node{g}
	if cell {
		g.Kids = []*Node{elem("mxRectangle", map[string]string{"width": fmtNum(r.W), "height": fmtNum(r.H), "as": "alternateBounds"})}
	}
	return n
}
func (s *Session) addTable(rows, cols int, center Pt) bool {
	if s.Doc == nil || !s.canInsert() || rows < 1 || rows > maxTableSide || cols < 1 || cols > maxTableSide || !tableFinite(center.X) || !tableFinite(center.Y) || len(s.data())+100000 > maxFile {
		s.Message = s.tr("Table must be 1–12 rows and columns on an editable layer", "表格须为 1–12 行列且图层可编辑")
		return false
	}
	layer := s.activeLayer(s.graph())
	w, h := float64(cols)*tableColumnWidth, float64(rows)*tableRowHeight
	rect := Rect{s.snap(center.X - w/2), s.snap(center.Y - h/2), w, h}
	if !tableFinite(rect.X) || !tableFinite(rect.Y) {
		return false
	}
	before := s.Version
	s.change(func() {
		p := s.page()
		root := p.Model.child("root")
		id := p.id()
		root.Kids = append(root.Kids, makeTableNode(id, layer, tableParentStyle, rect, false))
		for i := 0; i < rows; i++ {
			rid := p.id()
			root.Kids = append(root.Kids, makeTableNode(rid, id, tableRowStyle, Rect{0, float64(i) * tableRowHeight, w, tableRowHeight}, false))
			for j := 0; j < cols; j++ {
				root.Kids = append(root.Kids, makeTableNode(p.id(), rid, tableCellStyle, Rect{float64(j) * tableColumnWidth, 0, tableColumnWidth, tableRowHeight}, true))
			}
		}
		s.Selected = map[string]bool{id: true}
	})
	return s.Version != before
}

type tableSelection struct {
	parent   *Cell
	rows     []*Cell
	row, col int
}

func (s *Session) selectedTable(g *graphIndex) (tableSelection, bool) {
	if s.ReadOnly || len(s.Selected) != 1 {
		return tableSelection{}, false
	}
	c := g.cells[s.only()]
	p := tableOwner(g, c)
	if p == nil || !simpleTable(g, p) || tableHasExternal(g, p) {
		return tableSelection{}, false
	}
	a := tableSelection{parent: p, rows: g.children[p.ID], row: -1, col: -1}
	for i, r := range a.rows {
		if c.ID == r.ID {
			a.row = i
			break
		}
		for j, v := range g.children[r.ID] {
			if c.ID == v.ID {
				a.row = i
				a.col = j
				break
			}
		}
		if a.row >= 0 {
			break
		}
	}
	return a, true
}
func tableEditIndices(a tableSelection, g *graphIndex, action string) (int, bool) {
	rows, cols := len(a.rows), len(g.children[a.rows[0].ID])
	r, c := a.row, a.col
	if r < 0 {
		r = rows - 1
	}
	if c < 0 {
		c = cols - 1
	}
	switch action {
	case "row-add":
		return r + 1, rows < maxTableSide
	case "row-remove":
		return r, rows > 1
	case "col-add":
		return c + 1, cols < maxTableSide
	case "col-remove":
		return c, cols > 1
	}
	return 0, false
}
func (s *Session) canEditTable(action string) bool {
	if s.Doc == nil {
		return false
	}
	g := s.graph()
	a, ok := s.selectedTable(g)
	if !ok {
		return false
	}
	_, ok = tableEditIndices(a, g, action)
	return ok
}
func insertTableNodes(root *Node, before *Node, items ...*Node) {
	at := len(root.Kids)
	if before != nil {
		for i, k := range root.Kids {
			if k == before {
				at = i
				break
			}
		}
	}
	out := append([]*Node{}, root.Kids[:at]...)
	out = append(out, items...)
	out = append(out, root.Kids[at:]...)
	root.Kids = out
}
func reflowTable(g *graphIndex, p *Cell) {
	rows := g.children[p.ID]
	width := 0.
	for _, c := range g.children[rows[0].ID] {
		width += c.Rect.W
	}
	y := 0.
	for _, r := range rows {
		listGeometrySet(r.G, "x", 0, r.Rect.X)
		listGeometrySet(r.G, "y", y, r.Rect.Y)
		listGeometrySet(r.G, "width", width, r.Rect.W)
		x := 0.
		for _, c := range g.children[r.ID] {
			listGeometrySet(c.G, "x", x, c.Rect.X)
			listGeometrySet(c.G, "y", 0, c.Rect.Y)
			listGeometrySet(c.G, "height", r.Rect.H, c.Rect.H)
			alt := c.G.child("mxRectangle")
			listGeometrySet(alt, "width", c.Rect.W, num(alt.get("width"), -1))
			listGeometrySet(alt, "height", r.Rect.H, num(alt.get("height"), -1))
			x += c.Rect.W
		}
		y += r.Rect.H
	}
	listGeometrySet(p.G, "width", width, p.Rect.W)
	listGeometrySet(p.G, "height", y, p.Rect.H)
}
func tableReference(n *Node, skip map[*Node]bool, ids map[string]bool) bool {
	if n == nil || skip[n] {
		return false
	}
	for _, a := range n.Attr {
		if clipReferenceAttr(n, a.Name.Local, a.Value, ids) {
			return true
		}
	}
	if n.Name.Local != "diagram" && clipContainsID(n.Text, ids, true) {
		return true
	}
	for _, k := range n.Kids {
		if n.Name.Local == "diagram" && k.Kind == 't' {
			continue
		}
		if tableReference(k, skip, ids) {
			return true
		}
	}
	return false
}

// Deletion is destructive to those cell identities (though undoable). Check
// all decoded pages/retained XML, not only conventional connector endpoints.
func (s *Session) tableOutsideReference(g *graphIndex, p *Cell) bool {
	ids := tableIDs(g, p)
	skip := map[*Node]bool{}
	for id := range ids {
		skip[g.cells[id].Outer] = true
	}
	if tableReference(s.Doc.Root, skip, ids) {
		return true
	}
	for _, page := range s.Doc.Pages {
		if tableReference(page.Model, skip, ids) {
			return true
		}
	}
	return false
}
func (s *Session) tableWholeDeleteAllowed(c *Cell) bool {
	if s.Doc == nil || s.ReadOnly || !tableParent(c) {
		return false
	}
	g := s.graph()
	if ok, seen := g.tableDelete[c.ID]; seen {
		return ok
	}
	page := s.page()
	ok := simpleTable(g, c) && !tableHasExternal(g, c) && validateSourceGraph(&Diagram{Root: page.Model, Bare: true, Pages: []*Page{page}}) == nil && !s.tableOutsideReference(g, c)
	// Cache only the ephemeral render graph. Mutation paths rebuild the graph
	// and check all references again against the current source.
	if s.FrameGraph == g {
		if g.tableDelete == nil {
			g.tableDelete = map[string]bool{}
		}
		g.tableDelete[c.ID] = ok
	}
	return ok
}

func (s *Session) editTable(action string) bool {
	if s.Doc == nil {
		return false
	}
	page := s.page()
	if e := validateSourceGraph(&Diagram{Root: page.Model, Bare: true, Pages: []*Page{page}}); e != nil {
		s.Message = "Table edit refused: malformed source graph"
		return false
	}
	g := s.graph()
	a, ok := s.selectedTable(g)
	if !ok {
		s.Message = s.tr("Select a simple unlocked table or cell without external connectors", "请选择无外部连接、未锁定的普通表格或单元格")
		return false
	}
	// Outside metadata pointing into a table may encode nonstandard layout
	// assumptions. Do not resize/reorganize it rather than guessing.
	if s.tableOutsideReference(g, a.parent) {
		s.Message = "Table edit refused: retained external reference"
		return false
	}
	at, ok := tableEditIndices(a, g, action)
	if !ok {
		s.Message = s.tr("Table size must stay between 1 and 12 rows/columns", "表格须保留 1–12 行列")
		return false
	}
	p := s.page()
	root := p.Model.child("root")
	skip := map[*Node]bool{}
	ids := map[string]bool{}
	if action == "row-remove" {
		r := a.rows[at]
		skip[r.Outer] = true
		ids[r.ID] = true
		for _, c := range g.children[r.ID] {
			skip[c.Outer] = true
			ids[c.ID] = true
		}
	}
	if action == "col-remove" {
		for _, r := range a.rows {
			c := g.children[r.ID][at]
			skip[c.Outer] = true
			ids[c.ID] = true
		}
	}
	if len(ids) > 0 {
		if tableReference(s.Doc.Root, skip, ids) {
			s.Message = "Table deletion refused: retained reference"
			return false
		}
		for _, page := range s.Doc.Pages {
			if tableReference(page.Model, skip, ids) {
				s.Message = "Table deletion refused: retained reference"
				return false
			}
		}
	}
	if len(s.data())+100000 > maxFile && strings.HasSuffix(action, "-add") {
		s.Message = "Table insertion exceeds file limit"
		return false
	}
	before := s.Version
	s.change(func() {
		switch action {
		case "row-add":
			previous := a.rows[max(0, at-1)]
			rid := p.id()
			row := makeTableNode(rid, a.parent.ID, tableRowStyle, Rect{0, 0, a.parent.Rect.W, previous.Rect.H}, false)
			newNodes := []*Node{row}
			for _, c := range g.children[previous.ID] {
				newNodes = append(newNodes, makeTableNode(p.id(), rid, tableCellStyle, Rect{0, 0, c.Rect.W, previous.Rect.H}, true))
			}
			var next *Node
			if at < len(a.rows) {
				next = a.rows[at].Outer
			}
			insertTableNodes(root, next, newNodes...)
			s.Selected = map[string]bool{rid: true}
		case "col-add":
			for i, r := range a.rows {
				cells := g.children[r.ID]
				c := cells[max(0, at-1)]
				id := p.id()
				n := makeTableNode(id, r.ID, tableCellStyle, Rect{0, 0, c.Rect.W, r.Rect.H}, true)
				var next *Node
				if at < len(cells) {
					next = cells[at].Outer
				}
				insertTableNodes(root, next, n)
				if i == max(0, a.row) {
					s.Selected = map[string]bool{id: true}
				}
			}
		case "row-remove", "col-remove":
			out := root.Kids[:0]
			for _, n := range root.Kids {
				if !skip[n] {
					out = append(out, n)
				}
			}
			root.Kids = out
			s.Selected = map[string]bool{a.parent.ID: true}
		}
		gg := indexGraph(p)
		reflowTable(gg, gg.cells[a.parent.ID])
	})
	if s.Version == before {
		return false
	}
	s.Message = fmt.Sprintf(s.tr("Table updated (%s)", "表格已更新（%s）"), action)
	return true
}
func (s *Session) tableAction(id string) bool {
	action, ok := strings.CutPrefix(id, "table:")
	if !ok {
		return false
	}
	switch action {
	case "row-add", "row-remove", "col-add", "col-remove":
		s.editTable(action)
		return true
	}
	return false
}

package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

var libraryCategories = []string{"Scratchpad", "In this diagram", "General", "Advanced", "Basic", "Arrows", "Flowchart"}
var libraryChinese = map[string]string{"Scratchpad": "便笺本", "In this diagram": "在此图表中", "General": "通用", "Advanced": "高级", "Basic": "基本", "Arrows": "箭头", "Flowchart": "流程图"}
var baseLibraryCategories = map[string][]string{
	"General":   {"rect", "round", "text", "ellipse", "diamond", "note", "triangle", "hexagon", "connect", "parallelogram", "cylinder", "document", "trapezoid", "cloud", "cube", "storage", "process", "step", "tape", "card", "callout", "wedge", "actor", "dataStorage", "gateOr", "gateAnd", "flexArrow", "flexArrowBoth", "container", "verticalContainer", "horizontalContainer", "list", "listItem"},
	"Advanced":  {"gateOr", "gateAnd", "container", "verticalContainer", "horizontalContainer", "list", "listItem"},
	"Basic":     {"rect", "round", "ellipse", "triangle", "hexagon", "diamond", "cube", "cloud", "note"},
	"Arrows":    {"connect", "flexArrow", "flexArrowBoth", "step"},
	"Flowchart": {"card", "parallelogram", "cylinder", "diamond", "document", "storage", "trapezoid", "process", "dataStorage", "tape", "hexagon", "rect"},
}

func categoryShapes(cat string) []string {
	ids := append([]string(nil), baseLibraryCategories[cat]...)
	for _, e := range newLibraryEntries {
		if e.Category == cat {
			ids = append(ids, e.ID)
		}
	}
	return ids
}
func categoryTerms(id string) string {
	var out strings.Builder
	for _, cat := range libraryCategories[2:] {
		for _, q := range baseLibraryCategories[cat] {
			if q == id {
				out.WriteString(" " + cat + " " + libraryChinese[cat])
				break
			}
		}
	}
	for _, e := range newLibraryEntries {
		if e.ID == id {
			out.WriteString(" " + e.Category + " " + libraryChinese[e.Category])
			break
		}
	}
	return out.String()
}
func libraryShapeID(id string) bool {
	for _, q := range uiShapes {
		if id == q {
			return true
		}
	}
	return false
}

// Style templates are local to one visible, editable page. No label, user
// metadata, anchor IDs, URL, image or private data is retained in this index.
const maxUsedStyles = 48
const maxStyleLength = 4096

var reuseStyleKeys = map[string]bool{}

func init() {
	for _, k := range strings.Fields("rounded whiteSpace html fillColor strokeColor fontColor fontSize fontStyle align verticalAlign shape text label ellipse rhombus triangle hexagon note strokeWidth dashed startArrow endArrow startSize endSize startFill endFill edgeStyle shadow opacity fillOpacity strokeOpacity opacityGroup dashPattern direction rotation flipH flipV aspect arcSize size fixedSize shapeInside perimeter boundedLbl backgroundOutline darkOpacity darkOpacity2 verticalLabelPosition verticalAlign labelPerimeter outlineConnect legacyAnchorPoints labelPosition horizontal textRotation line double dx dy notch points fontFamily spacing spacingTop spacingBottom spacingLeft spacingRight labelBackgroundColor labelBorderColor pointerEvents connectable portConstraint absoluteArcSize perimeterSpacing sourcePerimeterSpacing targetPerimeterSpacing jettySize orthogonalLoop orthogonal curved glass overflow autosize labelWidth labelHeight defaultLabelBackgroundColor labelPadding base position baseSize wedgeWidth wedgeSize arrowWidth arrowSize startWidth endWidth headWidth headSize tailWidth tailSize noLabel resizable movable editable deletable rotatable autosize fontWeight fontVariant") {
		reuseStyleKeys[k] = true
	}
}
func reusableStyle(c *Cell) (string, bool) {
	if c == nil || !c.Vertex || c.Edge || len(c.Style) > maxStyleLength || strings.ContainsAny(c.Style, "\r\n\x00") {
		return "", false
	}
	st := styleMap(c.Style)
	seen := map[string]bool{}
	for _, part := range strings.Split(c.Style, ";") {
		if part == "" {
			continue
		}
		key, value, eq := strings.Cut(part, "=")
		if seen[key] {
			return "", false
		}
		seen[key] = true
		if strings.HasPrefix(key, "entry") || strings.HasPrefix(key, "exit") {
			// Strip attachment coordinates, never recycle source-specific anchors.
			if !c.Edge || !strings.Contains(" entryX entryY entryDx entryDy entryPerimeter exitX exitY exitDx exitDy exitPerimeter ", " "+key+" ") || !eq {
				return "", false
			}
			continue
		}
		if key == "shape" && strings.HasPrefix(value, "stencil(") {
			if !closedPolygonStyle(st) {
				return "", false
			}
			continue
		}
		if key == "points" && !safeReusePorts(value) {
			return "", false
		}
		if !reuseStyleKeys[key] || !eq && !strings.Contains(" text label ellipse rhombus triangle hexagon note ", " "+key+" ") || len(value) > 512 || strings.ContainsAny(value, "<>&\r\n\x00\\/:") || strings.Contains(strings.ToLower(value), "url(") {
			return "", false
		}
	}
	if st["text"] != "" && st["text"] != "0" && st["text"] != "1" {
		return "", false
	}
	if st["html"] != "" && st["html"] != "0" && st["html"] != "1" {
		return "", false
	}
	if st["glass"] != "" && st["glass"] != "0" || st["curved"] != "" && st["curved"] != "0" {
		return "", false
	}
	// Preserve original style order/semantics, stripping only attachment coordinates.
	var parts []string
	for _, p := range strings.Split(c.Style, ";") {
		key := strings.TrimSpace(strings.SplitN(p, "=", 2)[0])
		if key != "" && !strings.HasPrefix(key, "entry") && !strings.HasPrefix(key, "exit") {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return "", true
	}
	return strings.Join(parts, ";") + ";", true
}

type usedStyle struct {
	Shape, Style string
	W, H         float64
	Composite    *reuseComposite
}

// Ports encoded as inert mxGraph numeric arrays are safe to preserve.
func safeReusePorts(value string) bool {
	if len(value) > 4096 {
		return false
	}
	var points [][]float64
	if json.Unmarshal([]byte(value), &points) != nil || len(points) > 64 {
		return false
	}
	for _, p := range points {
		if len(p) < 2 || len(p) > 4 {
			return false
		}
		for i, v := range p {
			if math.IsNaN(v) || math.IsInf(v, 0) || i < 2 && (v < 0 || v > 1) || i >= 2 && math.Abs(v) > 10000 {
				return false
			}
		}
	}
	return true
}
func explicitlyConnectable(c *Cell) bool {
	return c != nil && c.Node.get("connectable") != "0" && c.Node.get("connectable") != "false" && styleValue(c.Style, "connectable") != "0" && styleValue(c.Style, "connectable") != "false"
}
func connectableVertex(c *Cell) bool {
	return explicitlyConnectable(c) && c.Vertex && !c.Edge && !c.Relative && !group(c)
}

// Only actual visible closed geometry qualifies. Text cells are rendered as
// rectangles when explicitly painted, and must use the same rendering defaults
// in the template preview. Pure label text is not a shape just because its
// bounding box exists or a malformed imported edge references it.
func closedReuseShape(c *Cell, st map[string]string) (string, bool) {
	sh, ok := shapeFromStyle(st)
	if !ok || sh == "freehand" || sh == "actor" {
		return "", false
	}
	if !libraryShapeID(sh) && sh != "closedPolygon" {
		return "", false
	}
	fill, stroke := vertexPaintColors(sh, st)
	a, fo, so := shapeOpacity(st)
	if alphaColor(fill, a*fo).A == 0 && alphaColor(stroke, a*so).A == 0 {
		return "", false
	}
	if sh == "text" {
		if st["shape"] != "" && st["shape"] != "text" && st["shape"] != "rectangle" && st["shape"] != "label" {
			return "", false
		}
		sh = "rect" // the actual text renderer paints a rectangular outline
	}
	return sh, true
}

// A leaf in a simple, untranslated-style group is a reusable outline, not the
// group itself. Child-label-only parents may reuse their body; metadata,
// descendants and attached source/target identities are never copied.
func reuseParent(g *graphIndex, c *Cell) bool {
	n := g.cells[c.Parent]
	for depth := 0; n != nil && depth < 128; depth, n = depth+1, g.cells[n.Parent] {
		if layerCell(n) {
			return g.layerEditable(n.ID)
		}
		if !exportGroup(n) || !g.editable(n.ID) {
			return false
		}
	}
	return false
}
func labelOnlyChildren(g *graphIndex, c *Cell) bool {
	for _, child := range g.children[c.ID] {
		if child == nil || !child.Vertex || child.Edge || len(g.children[child.ID]) != 0 {
			return false
		}
		st := styleMap(child.Style)
		sh, ok := shapeFromStyle(st)
		if !ok || sh != "text" {
			return false
		}
		f, l := vertexPaintColors(sh, st)
		a, fo, so := shapeOpacity(st)
		if alphaColor(f, a*fo).A != 0 || alphaColor(l, a*so).A != 0 {
			return false
		}
	}
	return true
}

// Identity is the actual geometry family, not its representative dimensions
// or paint/typography. Verified custom polygons include normalized path and
// interior structure instead of being mislabeled as ordinary rectangles.
func typeFingerprint(c *Cell, sh string, st map[string]string) (string, bool) {
	if sh == "closedPolygon" {
		return closedPolygonFingerprint(st)
	}
	if sh == "" || sh == "unknown" || sh == "text" || sh == "freehand" || !libraryShapeID(sh) {
		return "", false
	}
	return sh, true
}

// Only a top-level body is a module when ordinary parent geometry contains
// structural children. Do not duplicate its decorative triangle as an
// independent shape. A simple grouping-only parent is not a module.
func insideReuseBody(g *graphIndex, c *Cell) bool {
	n := g.cells[c.Parent]
	for depth := 0; n != nil && depth < 128; depth, n = depth+1, g.cells[n.Parent] {
		if layerCell(n) {
			return false
		}
		if !group(n) && !lane(n) {
			if _, ok := closedReuseShape(n, styleMap(n.Style)); ok {
				return true
			}
		}
	}
	return false
}
func (s *Session) usedStyles() []usedStyle {
	if s.Doc == nil || s.ReadOnly {
		s.UsedStylesSkipped = 0
		return nil
	}
	if s.UsedStylesValid && s.UsedStylesPage == s.Page && s.UsedStylesVersion == s.Version {
		return s.UsedStyles
	}
	s.UsedStylesValid = true
	s.UsedStylesPage = s.Page
	s.UsedStylesVersion = s.Version
	s.UsedStyles = nil
	s.UsedStylesSkipped = 0
	g := s.graph()
	seen := map[string]bool{}
	compositeBytes := 0
	for _, c := range g.order {
		if !connectableVertex(c) || !g.editable(c.ID) || c.G == nil || tablePart(c) {
			continue
		}
		st := styleMap(c.Style)
		sh, ok := closedReuseShape(c, st)
		if !ok {
			continue
		}
		w, h := c.Rect.W, c.Rect.H
		if w < 1 || h < 1 || w > 10000 || h > 10000 || math.IsNaN(w) || math.IsNaN(h) {
			s.UsedStylesSkipped++
			continue
		}
		if insideReuseBody(g, c) {
			continue
		}
		if !reuseParent(g, c) || lane(c) || !exportGeometry(c) || !verifiedLibraryStyle(c, sh, st) {
			s.UsedStylesSkipped++
			continue
		}
		sty, ok := reusableStyle(c)
		if !ok {
			s.UsedStylesSkipped++
			continue
		}
		k, ok := typeFingerprint(c, sh, st)
		if !ok {
			s.UsedStylesSkipped++
			continue
		}
		u := usedStyle{Shape: sh, Style: sty, W: w, H: h}
		if !labelOnlyChildren(g, c) {
			comp, valid := captureReuseComposite(g, c)
			if !valid {
				s.UsedStylesSkipped++
				continue
			}
			k = comp.Key
			u.Composite = &comp
		}
		if seen[k] {
			continue
		}
		if len(s.UsedStyles) >= maxUsedStyles || u.Composite != nil && compositeBytes+u.Composite.Bytes > 1<<20 {
			s.UsedStylesSkipped++
			continue
		}
		seen[k] = true
		if u.Composite != nil {
			compositeBytes += u.Composite.Bytes
		}
		s.UsedStyles = append(s.UsedStyles, u)
	}
	return s.UsedStyles
}
func (s *Session) insertUsedStyle(i int, center Pt) {
	a := s.usedStyles()
	if i < 0 || i >= len(a) || !s.canInsert() {
		return
	}
	u := a[i]
	r := Rect{s.snap(center.X - u.W/2), s.snap(center.Y - u.H/2), u.W, u.H}
	s.change(func() {
		g := s.graph()
		layer := s.activeLayer(g)
		if !g.layerEditable(layer) {
			return
		}
		if u.Composite != nil {
			id := insertReuseComposite(s, *u.Composite, center)
			if id != "" {
				s.Selected = map[string]bool{id: true}
			}
			return
		}
		shape := u.Shape
		if shape == "closedPolygon" {
			shape = "rect"
		}
		id := s.addVertex(shape, "", r)
		if c := cellMap(s.page())[id]; c != nil {
			c.Node.set("style", u.Style)
			c.Node.set("value", "")
		}
		if id != "" {
			s.Selected = map[string]bool{id: true}
		}
	})
	s.Tool = "select"
}
func (s *Session) isLibraryOpen(cat string) bool {
	if s.LibraryOpen == nil {
		return cat == "General"
	}
	return s.LibraryOpen[cat]
}
func (s *Session) toggleLibrary(cat string) {
	s.LibraryRevision++
	if s.LibraryOpen == nil {
		s.LibraryOpen = map[string]bool{"General": true}
	}
	s.LibraryOpen[cat] = !s.LibraryOpen[cat]
	if cat == "Scratchpad" && s.LibraryOpen[cat] {
		s.ensureScratch()
		if e := s.Scratch.load(); e != nil {
			s.Message = e.Error()
		} else {
			s.ScratchChanged = true
		}
	}
}
func (s *Session) ensureScratch() {
	if s.Scratch == nil {
		s.Scratch = newScratchStore()
	}
}
func (s *Session) scratchMessage(err error) {
	if err != nil {
		s.Message = err.Error()
		return
	}
	s.ScratchChanged = true
	if s.Scratch != nil && !s.Scratch.Persistent {
		s.Message = s.tr("Scratchpad changed (this session only; verified storage unavailable)", "便笺本已修改（当前会话有效，无法确认本地存储）")
	} else {
		s.Message = s.tr("Scratchpad saved locally", "便笺本已保存在本地")
	}
}
func (s *Session) scratchDefaultName() string {
	s.ensureScratch()
	return fmt.Sprintf(s.tr("Item %d", "条目 %d"), len(s.Scratch.Entries)+1)
}
func scratchEntryKey(e scratchEntry) string {
	h := sha256.New()
	h.Write([]byte(e.Name))
	for _, c := range e.Cells {
		h.Write([]byte{0})
		h.Write([]byte(c))
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func (s *Session) scratchAdd(name string) {
	s.ensureScratch()
	e := s.Scratch.add(s, name)
	s.scratchMessage(e)
	if e == nil && !s.isLibraryOpen("Scratchpad") {
		if s.LibraryOpen == nil {
			s.LibraryOpen = map[string]bool{"General": true}
		}
		s.LibraryOpen["Scratchpad"] = true
		s.ShapeScroll = 0
	}
}
func (s *Session) libraryItemLabel(id string) string {
	if strings.HasPrefix(id, "used:") {
		i, _ := strconv.Atoi(strings.TrimPrefix(id, "used:"))
		a := s.usedStyles()
		if i >= 0 && i < len(a) {
			if a[i].Composite != nil {
				return s.tr("Composite", "复合图形")
			}
			if a[i].Shape == "closedPolygon" {
				return s.tr("Polygon", "多边形")
			}
			return s.shapeLabel(a[i].Shape)
		}
	}
	if strings.HasPrefix(id, "scratch:") && s.Scratch != nil {
		i, _ := strconv.Atoi(strings.TrimPrefix(id, "scratch:"))
		if i >= 0 && i < len(s.Scratch.Entries) {
			return s.Scratch.Entries[i].Name
		}
	}
	return ""
}
func (s *Session) libraryEntryFingerprint(id string) string {
	if !strings.HasPrefix(id, "scratch:") || s.Scratch == nil {
		return ""
	}
	i, e := strconv.Atoi(strings.TrimPrefix(id, "scratch:"))
	if e != nil || i < 0 || i >= len(s.Scratch.Entries) {
		return ""
	}
	return scratchEntryKey(s.Scratch.Entries[i])
}
func (s *Session) placeLibraryItem(id string, center Pt) bool {
	if strings.HasPrefix(id, "used:") {
		i, e := strconv.Atoi(strings.TrimPrefix(id, "used:"))
		if e == nil {
			s.insertUsedStyle(i, center)
		}
		return true
	}
	if strings.HasPrefix(id, "scratch:") {
		if s.LibraryDragKey != "" && s.LibraryDragKey != s.libraryEntryFingerprint(id) {
			s.Message = s.tr("Scratchpad item changed; choose it again", "便笺本条目已变化，请重新选择")
			return true
		}
		i, e := strconv.Atoi(strings.TrimPrefix(id, "scratch:"))
		if e == nil {
			s.ensureScratch()
			if e = s.Scratch.insert(s, i, center); e != nil {
				s.Message = e.Error()
			}
		}
		return true
	}
	return false
}
func (s *Session) libraryAction(id string) bool {
	switch {
	case strings.HasPrefix(id, "library:"):
		cat := strings.TrimPrefix(id, "library:")
		for _, a := range libraryCategories {
			if cat == a {
				s.toggleLibrary(cat)
				return true
			}
		}
		return true
	case id == "scratchAdd":
		s.ensureScratch()
		if len(s.Selected) > 0 && !s.ReadOnly {
			s.Ask = &Ask{Kind: "scratchAdd", Value: s.scratchDefaultName(), Page: s.Page, Rev: s.Version}
		}
		return true
	case id == "scratchEdit":
		s.ensureScratch()
		if !s.isLibraryOpen("Scratchpad") {
			s.toggleLibrary("Scratchpad")
		}
		s.ScratchEdit = !s.ScratchEdit
		s.LibraryRevision++
		return true
	case strings.HasPrefix(id, "scratchRename:") || strings.HasPrefix(id, "scratchDelete:") || strings.HasPrefix(id, "scratchUp:") || strings.HasPrefix(id, "scratchDown:"):
		s.ensureScratch()
		kind, numstr, _ := strings.Cut(id, ":")
		i, e := strconv.Atoi(numstr)
		if e != nil || i < 0 || i >= len(s.Scratch.Entries) {
			return true
		}
		name := s.Scratch.Entries[i].Name
		switch kind {
		case "scratchRename":
			s.Ask = &Ask{Kind: kind, Target: numstr + ":" + scratchEntryKey(s.Scratch.Entries[i]), Value: name, Page: s.Page, Rev: s.Version}
		case "scratchDelete":
			s.Ask = &Ask{Kind: kind, Target: numstr + ":" + scratchEntryKey(s.Scratch.Entries[i]), Value: "", Page: s.Page, Rev: s.Version}
		case "scratchUp":
			s.scratchMessage(s.Scratch.move(i, -1))
		case "scratchDown":
			s.scratchMessage(s.Scratch.move(i, 1))
		}
		return true
	case strings.HasPrefix(id, "scratch:") || strings.HasPrefix(id, "used:"):
		return true
	}
	return false
}

// Each logical row is independently scrollable; only visible rows generate
// actual buttons/glyphs. Headers are fixed-height and large touch targets.
type libraryRow struct {
	H     float64
	Items []Button
}

func (s *Session) libraryRows() []libraryRow {
	lw := s.leftW()
	cols := s.shapeColumns()
	cw := (lw - 20) / float64(cols)
	var rows []libraryRow
	makeBtn := func(id, label string, x, w, h float64, active, disabled bool) Button {
		return Button{ID: id, Label: label, R: Rect{x, 0, w, h}, Active: active, Disabled: disabled}
	}
	addGrid := func(ids []string, used bool) {
		for first := 0; first < len(ids); first += cols {
			r := libraryRow{H: 64}
			for j, id := range ids[first:min(first+cols, len(ids))] {
				label := s.shapeLabel(id)
				action := "shape:" + id
				if used {
					action = id
					label = s.libraryItemLabel(id)
				}
				r.Items = append(r.Items, makeBtn(action, label, 8+float64(j)*cw, cw-3, 60, s.Tool == id, !s.canInsert()))
			}
			rows = append(rows, r)
		}
	}
	if strings.TrimSpace(s.ShapeSearch) != "" {
		addGrid(s.catalog(), false)
		return rows
	}
	for _, cat := range libraryCategories {
		open := s.isLibraryOpen(cat)
		name := s.tr(cat, libraryChinese[cat])
		r := libraryRow{H: 28}
		if cat == "Scratchpad" {
			r.Items = append(r.Items, makeBtn("library:"+cat, name, 8, lw-68, 25, open, false), makeBtn("scratchAdd", "+", lw-57, 24, 25, false, len(s.Selected) == 0 || s.ReadOnly), makeBtn("scratchEdit", s.tr("Edit", "编辑"), lw-30, 24, 25, s.ScratchEdit, false))
		} else {
			r.Items = append(r.Items, makeBtn("library:"+cat, name, 8, lw-16, 25, open, false))
		}
		rows = append(rows, r)
		if !open {
			continue
		}
		switch cat {
		case "Scratchpad":
			if s.Scratch == nil || len(s.Scratch.Entries) == 0 {
				rows = append(rows, libraryRow{H: 30, Items: []Button{makeBtn("scratchEmpty", s.tr("Drag selection here", "拖入选中图形"), 8, lw-16, 27, false, true)}})
				continue
			}
			for i, e := range s.Scratch.Entries {
				n := strconv.Itoa(i)
				label := e.Name + fmt.Sprintf(" (%d)", len(e.Cells))
				w := lw - 16
				if s.ScratchEdit {
					w = lw - 112
				}
				rr := libraryRow{H: 34, Items: []Button{makeBtn("scratch:"+n, label, 8, w, 30, false, !s.canInsert())}}
				if s.ScratchEdit {
					for j, k := range []string{"scratchRename", "scratchUp", "scratchDown", "scratchDelete"} {
						rr.Items = append(rr.Items, makeBtn(k+":"+n, []string{s.tr("Rename", "重命名"), s.tr("Up", "上移"), s.tr("Down", "下移"), s.tr("Remove", "删除")}[j], lw-103+float64(j)*24, 23, 30, false, k == "scratchUp" && i == 0 || k == "scratchDown" && i == len(s.Scratch.Entries)-1))
					}
				}
				rows = append(rows, rr)
			}
		case "In this diagram":
			a := s.usedStyles()
			ids := make([]string, len(a))
			for i := range a {
				ids[i] = "used:" + strconv.Itoa(i)
			}
			if len(ids) == 0 {
				rows = append(rows, libraryRow{H: 30, Items: []Button{makeBtn("usedEmpty", s.tr("No reusable styles", "无可复用样式"), 8, lw-16, 27, false, true)}})
			} else {
				addGrid(ids, true)
			}
			if s.UsedStylesSkipped > 0 {
				rows = append(rows, libraryRow{H: 30, Items: []Button{makeBtn("usedSkipped", fmt.Sprintf(s.tr("%d closed, not reusable", "%d 个封闭图形无法安全复用"), s.UsedStylesSkipped), 8, lw-16, 27, false, true)}})
			}
		default:
			addGrid(categoryShapes(cat), false)
		}
	}
	return rows
}
func (s *Session) libraryMaxScroll(rows []libraryRow, view float64) int {
	if len(rows) == 0 {
		return 0
	}
	n := len(rows) - 1
	remain := view
	for n >= 0 && rows[n].H <= remain {
		remain -= rows[n].H
		n--
	}
	return min(len(rows)-1, max(0, n+1))
}
func (s *Session) libraryButtons(w, h float64) []Button {
	rows := s.libraryRows()
	view := h - footerH - 110 - 36
	if view <= 24 {
		return nil
	}
	limit := s.libraryMaxScroll(rows, view)
	first := min(s.ShapeScroll, limit)
	var out []Button
	y := 110.
	for i := first; i < len(rows) && y+rows[i].H <= 110+view; i++ {
		for _, b := range rows[i].Items {
			b.R.Y = y
			out = append(out, b)
		}
		y += rows[i].H
	}
	if limit > 0 {
		lw := s.leftW()
		out = append(out, Button{ID: "shapeUp", Label: "▲", R: Rect{8, h - footerH - 32, (lw - 20) / 2, 26}, Disabled: first == 0}, Button{ID: "shapeDown", Label: "▼", R: Rect{lw/2 + 2, h - footerH - 32, (lw - 20) / 2, 26}, Disabled: first >= limit})
	}
	return out
}
func (s *Session) scratchDropTarget(q Pt) bool {
	if q.X < 0 || q.X >= s.leftW() || !s.isLibraryOpen("Scratchpad") {
		return false
	}
	for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
		if (b.ID == "library:Scratchpad" || b.ID == "scratchEmpty" || strings.HasPrefix(b.ID, "scratch:")) && b.R.contains(q.X, q.Y) {
			return true
		}
	}
	return false
}

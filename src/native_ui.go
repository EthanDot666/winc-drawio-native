package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// The stable host owns the typography, controls, scrollbars, and focus.
// Winc 0.4.0 has equal-width flex row siblings, no custom widths or CSS;
// show one native tool drawer beside the canvas, or above it on narrow tabs.
// The classic interface is a separate selectable compatibility mode.

const nativeVirtualW = 1250.0
const nativeVirtualH = 1500.0

type nativeParts struct {
	header, main, footer Fields
	panel                Fields
	layout               string
	actions              map[string]string
}

func nativeID(section, action string) string {
	id := "nd:" + section + ":" + action
	if len(id) <= 120 && strings.IndexFunc(id, func(r rune) bool { return r < 33 || r > 126 }) < 0 {
		return id
	}
	h := sha256.Sum256([]byte(action))
	return "nd:" + section + ":" + hex.EncodeToString(h[:16])
}
func nodeBox(id string, children []any, row bool) Fields {
	if children == nil {
		children = []any{}
	}
	n := Fields{"type": "box", "id": id, "gap": 4, "children": children}
	if row {
		n["direction"] = "row"
	}
	return n
}
func nativeText(text string) Fields  { return Fields{"type": "text", "text": text} }
func nativeMuted(text string) Fields { return Fields{"type": "text", "text": text, "muted": true} }
func nativeTitle(text string) Fields {
	return Fields{"type": "text", "spans": []any{Fields{"text": text, "bold": true}}}
}

// Use the established controls' action IDs and disabled rules, without
// using their pixel geometry to hit-test the native GUI. Virtual positions
// are only a stable way to preserve semantic ordering/grouping of controls.
// No Go font measurement or legacy chrome rasterization is used.
func (s *Session) nativeDescriptors() []Button {
	w, h, mode, hs, hf, ss, graph := s.LayoutW, s.LayoutH, s.NativeUI, s.HideShapes, s.HideFormat, s.ShapeScroll, s.FrameGraph
	s.LayoutW, s.LayoutH = nativeVirtualW, nativeVirtualH
	s.NativeUI = false
	s.NativeDescriptors = true
	s.HideShapes = true
	s.HideFormat = false
	s.ShapeScroll = 0
	s.FrameGraph = indexGraph(s.page())
	b := s.buttons(nativeVirtualW, nativeVirtualH)
	s.LayoutW, s.LayoutH = w, h
	s.NativeUI = mode
	s.NativeDescriptors = false
	s.HideShapes = hs
	s.HideFormat = hf
	s.ShapeScroll = ss
	s.FrameGraph = graph
	return b
}
func (s *Session) nativeButton(section string, b Button, actions map[string]string) Fields {
	id := nativeID(section, b.ID)
	label := b.Label
	switch b.ID {
	case "toggleShapes":
		label = s.tr("Shapes", "图形")
		b.Active = !s.HideShapes
	case "toggleFormat":
		label = s.tr("Properties", "属性")
		b.Active = !s.HideFormat
	case "undo":
		label = s.tr("Undo", "撤销")
	case "redo":
		label = s.tr("Redo", "重做")
	case "zoom-":
		label = "−"
	case "zoom+":
		label = "+"
	case "addPage":
		label = s.tr("+ Page", "+ 页面")
	case "pageManage":
		label = s.tr("Manage pages", "页面管理")
	case "shapeSearch":
		label = s.tr("Search shapes…", "搜索图形…")
		if s.ShapeSearch != "" {
			label = s.ShapeSearch
		}
	case "shapeClear":
		label = s.tr("Clear", "清除")
	case "pageInput:pageWidth":
		label = s.tr("Width ", "宽度 ") + label
	case "pageInput:pageHeight":
		label = s.tr("Height ", "高度 ") + label
	case "pageInput:gridSize":
		label = s.tr("Grid spacing ", "网格间距 ") + label
	case "fillColorInput":
		label = s.tr("Custom fill…", "自定义填充…")
	case "strokeColorInput":
		label = s.tr("Custom stroke…", "自定义描边…")
	case "opacity:fillOpacity":
		label = s.tr("Fill ", "填充 ") + label
	case "opacity:strokeOpacity":
		label = s.tr("Stroke ", "描边 ") + label
	case "adjust:strokeWidth:-1":
		label = s.tr("Stroke −", "线宽 −")
	case "adjust:strokeWidth:1":
		label = s.tr("Stroke +", "线宽 +")
	case "adjust:fontSize:-1":
		label = s.tr("Font −", "字号 −")
	case "adjust:fontSize:1":
		label = s.tr("Font +", "字号 +")
	case "transform:angle":
		label = s.tr("Angle ", "角度 ") + label
	}
	if strings.HasPrefix(b.ID, "shape:") {
		k := strings.TrimPrefix(b.ID, "shape:")
		label = s.shapeLabel(k)
		b.Active = s.NativeArmed == k || s.Tool == k
	}
	if strings.HasPrefix(b.ID, "set:") {
		a := strings.SplitN(b.ID, ":", 3)
		if len(a) == 3 {
			label = a[2]
			if label == "none" {
				label = s.tr("None", "无")
			}
		}
	}
	if strings.HasPrefix(b.ID, "geometry:") {
		k := strings.TrimPrefix(b.ID, "geometry:")
		switch k {
		case "x":
			label = "X " + label
		case "y":
			label = "Y " + label
		case "width":
			label = s.tr("Width ", "宽度 ") + label
		case "height":
			label = s.tr("Height ", "高度 ") + label
		}
	}
	if strings.HasPrefix(b.ID, "marker:") {
		a := strings.SplitN(b.ID, ":", 3)
		if len(a) == 3 {
			kind := s.tr("Start ", "起点 ")
			if a[1] == "endArrow" {
				kind = s.tr("End ", "终点 ")
			}
			label = kind + label
		}
	}
	if strings.HasPrefix(b.ID, "layer:select:") {
		label = s.tr("Layer ", "图层 ") + label
	}
	if label == "" {
		label = b.ID
	}
	if len([]rune(label)) > 160 {
		label = string([]rune(label)[:159]) + "…"
	}
	if !b.Disabled {
		actions[id] = b.ID
	}
	n := Fields{"type": "button", "id": id, "text": label, "tooltip": label, "primary": b.Active, "disabled": b.Disabled}
	if strings.HasPrefix(b.ID, "shape:") {
		n["icon"] = "icons/shape/" + strings.TrimPrefix(b.ID, "shape:") + ".svg"
	}
	return n
}
func (s *Session) nativeNewButton(section, action, text string, disabled, active bool, actions map[string]string) Fields {
	return s.nativeButton(section, Button{ID: action, Label: text, Disabled: disabled, Active: active}, actions)
}
func (s *Session) nativeHeight() int {
	h := s.PageH
	if h <= 0 || math.IsNaN(h) || math.IsInf(h, 0) {
		h = 700
	}
	// The host's UI font size isn't exposed. The growing middle region owns
	// scrolling when the measured header/footer leave less room than estimated.
	reserve := 112.0
	if !s.HideShapes || !s.HideFormat {
		reserve += float64(s.nativeShelfHeight()) + 4
	}
	if s.PageW > 0 && s.PageW < 700 {
		reserve += 44
	}
	return int(math.Max(96, math.Min(4096, h-reserve)))
}
func (s *Session) nativeShelfHeight() int {
	h := s.PageH
	if h <= 0 || math.IsNaN(h) || math.IsInf(h, 0) {
		h = 700
	}
	return int(math.Max(80, math.Min(156, h*.20)))
}
func (s *Session) nativeCanvas() Fields {
	return Fields{"type": "canvas", "id": "canvas", "version": 1, "height": s.nativeHeight(), "hover": true, "formats": []string{"rgbaFile", "rgbaBase64"}, "label": "Native diagram editing canvas"}
}
func (s *Session) nativeParts() nativeParts {
	parts := nativeParts{actions: map[string]string{}}
	a := parts.actions
	if s.Doc == nil {
		parts.header = nodeBox("nd-header", []any{nativeTitle("Native Diagrams"), nativeMuted(s.Message)}, false)
		parts.main = nodeBox("nd-main", nil, false)
		parts.footer = nodeBox("nd-footer", nil, false)
		return parts
	}
	desc := s.nativeDescriptors()
	var header, props []Button
	for _, b := range desc {
		if b.R.Y < toolbarH {
			header = append(header, b)
		} else if b.R.X >= nativeVirtualW-250 && b.R.Y < nativeVirtualH-footerH {
			props = append(props, b)
		}
	}
	// Labelled native buttons instead of hand-painted text.
	// Row wraps using real Winc font metrics; no guessed text pixel sizes.
	sort.SliceStable(header, func(i, j int) bool { return header[i].R.Y > header[j].R.Y })
	var toolbar []any
	seen := map[string]bool{}
	for _, b := range header {
		if !seen[b.ID] {
			toolbar = append(toolbar, s.nativeButton("toolbar", b, a))
			seen[b.ID] = true
		}
	}
	if s.singleSVG() {
		toolbar = append(toolbar, s.nativeNewButton("toolbar", "previewSavedSVG", s.tr("Preview saved SVG", "预览已保存SVG"), s.Dirty(), false, a))
	}
	toolbar = append(toolbar, s.nativeNewButton("toolbar", "table:new-custom", s.tr("Table…", "表格…"), !s.canInsert(), false, a), s.nativeNewButton("toolbar", "freehand:toggle", s.tr("Freehand", "手绘"), !s.canInsert() && s.Tool != "freehand", s.Tool == "freehand", a), s.nativeNewButton("toolbar", "layout:show", s.tr("Layout", "布局"), false, s.PropertyTab == "auto-layout" && !s.HideFormat, a))
	status := s.tr("Ctrl+S Save", "Ctrl+S 保存")
	if s.Dirty() {
		status = s.tr("Unsaved · Ctrl+S", "未保存 · Ctrl+S")
	}
	if s.NativeArmed != "" {
		label := s.shapeLabel(s.NativeArmed)
		if label == "" {
			label = s.libraryItemLabel(s.NativeArmed)
		}
		status += " · " + s.tr("Place ", "放置 ") + label
	}
	if s.Message != "" {
		status += " · " + s.Message
	}
	parts.header = nodeBox("nd-header", []any{nodeBox("nd-tools", toolbar, true), nativeMuted(status)}, false)
	// Native shapes and inspector are mutually exclusive to avoid wasting
	// 2/3 of the canvas width on 0.4.0's equal-width flexible row children.
	var panel Fields
	if !s.HideShapes {
		nodes := []any{nativeTitle(s.tr("Shapes", "图形库"))}
		nodes = append(nodes, nodeBox("nd-shape-search", []any{
			s.nativeNewButton("shapes", "shapeSearch", "", false, s.ShapeSearch != "", a),
			s.nativeNewButton("shapes", "shapeClear", "", s.ShapeSearch == "", false, a)}, true))
		nativeSeen := map[string]bool{}
		addShapes := func(ids []string, section string) {
			var shapes []any
			for _, id := range ids {
				if nativeSeen[id] {
					continue
				}
				nativeSeen[id] = true
				shapes = append(shapes, s.nativeNewButton("shapes", "shape:"+id, s.shapeLabel(id), !s.canInsert(), s.NativeArmed == id, a))
			}
			if len(shapes) > 0 {
				nodes = append(nodes, nodeBox("nd-shape-buttons-"+section, shapes, true))
			}
		}
		if s.ShapeSearch != "" {
			addShapes(s.catalog(), "search")
			if len(s.catalog()) == 0 {
				nodes = append(nodes, nativeMuted(s.tr("No matching shapes", "没有匹配图形")))
			}
		} else {
			for _, cat := range libraryCategories {
				open := s.isLibraryOpen(cat)
				head := []any{s.nativeNewButton("shapes", "library:"+cat, s.tr(cat, libraryChinese[cat]), false, open, a)}
				if cat == "Scratchpad" {
					head = append(head, s.nativeNewButton("shapes", "scratchAdd", "+", len(s.Selected) == 0 || s.ReadOnly, false, a), s.nativeNewButton("shapes", "scratchEdit", s.tr("Edit", "编辑"), false, s.ScratchEdit, a))
				}
				nodes = append(nodes, nodeBox("nd-library-"+cat, head, true))
				if !open {
					continue
				}
				switch cat {
				case "Scratchpad":
					if s.Scratch != nil {
						for i, e := range s.Scratch.Entries {
							n := fmt.Sprint(i)
							rr := []any{s.nativeNewButton("shapes", "scratch:"+n, e.Name, !s.canInsert(), s.NativeArmed == "scratch:"+n, a)}
							if s.ScratchEdit {
								rr = append(rr, s.nativeNewButton("shapes", "scratchRename:"+n, s.tr("Rename", "重命名"), false, false, a), s.nativeNewButton("shapes", "scratchUp:"+n, s.tr("Up", "上移"), i == 0, false, a), s.nativeNewButton("shapes", "scratchDown:"+n, s.tr("Down", "下移"), i == len(s.Scratch.Entries)-1, false, a), s.nativeNewButton("shapes", "scratchDelete:"+n, s.tr("Remove", "删除"), false, false, a))
							}
							nodes = append(nodes, nodeBox("nd-scratch-"+n, rr, true))
						}
					}
				case "In this diagram":
					for i := range s.usedStyles() {
						id := "used:" + fmt.Sprint(i)
						nodes = append(nodes, s.nativeNewButton("shapes", id, s.libraryItemLabel(id), !s.canInsert(), s.NativeArmed == id, a))
					}
					if s.UsedStylesSkipped > 0 {
						nodes = append(nodes, nativeMuted(fmt.Sprintf(s.tr("%d closed, not reusable", "%d 个封闭图形无法安全复用"), s.UsedStylesSkipped)))
					}
				default: // duplicate IDs across sections: native host requires globally unique node IDs. Preserve first visible action.
					addShapes(categoryShapes(cat), cat)
				}
			}
		}
		nodes = append(nodes, s.nativeNewButton("shapes", "insertCenter", s.tr("Insert chosen shape at center", "在画布中心插入所选图形"), s.NativeArmed == "" || !s.canInsert(), false, a), nativeMuted(s.tr("Choose a shape, then click to place or drag ordinary shapes to draw. Classic UI supports direct drag from the library.", "选图形后点击放置，普通图形可拖绘。兼容模式支持从图形库直接拖拽。")))
		panel = nodeBox("nd-panel", nodes, false)
	} else if !s.HideFormat {
		panel = nodeBox("nd-panel", s.nativeInspector(props, a), false)
	}
	canvas := s.nativeCanvas()
	middle := []any{canvas}
	if panel != nil {
		panel["maxHeight"] = s.nativeShelfHeight()
		middle = []any{panel, canvas}
	}
	parts.panel = panel
	parts.layout = fmt.Sprintf("%t/%t/%d/%d", s.HideShapes, s.HideFormat, s.nativeShelfHeight(), s.nativeHeight())
	parts.main = nodeBox("nd-main", middle, false)
	parts.main["grow"] = true
	// A real 200-item dropdown preserves page navigation without forcing rows
	// of variable-length page buttons to consume canvas space.
	pages := make([]string, len(s.Doc.Pages))
	for i, p := range s.Doc.Pages {
		pages[i] = fmt.Sprintf("%d. %s", i+1, p.label(i))
	}
	footer := []any{
		s.nativeNewButton("pages", "addPage", "", s.ReadOnly || s.singleSVG() || len(pages) >= 200, false, a),
		s.nativeNewButton("pages", "prev", s.tr("Previous", "上一页"), s.Page == 0, false, a),
		Fields{"type": "select", "id": "nd-page-select", "label": s.tr("Page", "页面"), "options": pages, "value": s.Page, "compact": true, "opens": "up"},
		s.nativeNewButton("pages", "next", s.tr("Next", "下一页"), s.Page == len(pages)-1, false, a),
		s.nativeNewButton("pages", "renamePage", s.tr("Rename", "重命名"), s.ReadOnly, false, a),
		s.nativeNewButton("pages", "pageDelete", s.tr("Delete page", "删除页"), s.ReadOnly || len(pages) <= 1, false, a),
		s.nativeNewButton("pages", "pageManage", "", false, s.PropertyTab == "pages" && !s.HideFormat, a),
	}
	parts.footer = nodeBox("nd-footer", footer, true)
	return parts
}
func (s *Session) nativeInspector(props []Button, a map[string]string) []any {
	// Keep the original property tabs, plus direct native access to the
	// two other inspector modes that used to be top right buttons.
	tab := s.PropertyTab
	if len(s.Selected) == 0 && tab != "pages" && tab != "layers" && tab != "export" && tab != "arrange" && tab != "auto-layout" {
		tab = "style"
	}
	var nodes []any
	nodes = append(nodes, nativeTitle(s.tr("Properties", "属性")))
	var tabs []any
	for _, b := range props {
		if strings.HasPrefix(b.ID, "tab:") {
			tabs = append(tabs, s.nativeButton("inspector", b, a))
		}
	}
	tabs = append(tabs, s.nativeNewButton("inspector", "toggleLayers", s.tr("Layers", "图层"), false, tab == "layers", a), s.nativeNewButton("inspector", "pageManage", s.tr("Pages", "页面"), false, tab == "pages", a))
	nodes = append(nodes, nodeBox("nd-inspector-tabs", tabs, true))
	if tab == "style" && len(s.Selected) > 0 {
		c := s.single()
		st := map[string]string{}
		if c != nil {
			st = styleMap(c.Style)
		}
		nodes = append(nodes, nativeMuted(s.tr("Stroke width ", "线宽 ")+fmtNum(num(st["strokeWidth"], 1))+" pt"))
	} else if tab == "text" && len(s.Selected) > 0 {
		c := s.single()
		st := map[string]string{}
		if c != nil {
			st = styleMap(c.Style)
		}
		nodes = append(nodes, nativeMuted(s.tr("Font size ", "字号 ")+fmtNum(num(st["fontSize"], 12))+" pt"))
	} else if tab == "arrange" && len(s.Selected) == 0 {
		nodes = append(nodes, nativeMuted(s.tr("Select shapes to arrange", "请选择要排列的图形")))
	} else if tab == "export" {
		nodes = append(nodes, nativeMuted(s.tr("Independent export to a new sibling file; editable formats contain model data.", "独立导出同目录新文件；可编辑格式包含模型数据。")))
	}
	// Use legacy semantic ordering (not its measured text or coordinates)
	// and group familiar property families into wrapping native button rows.
	sort.SliceStable(props, func(i, j int) bool {
		if props[i].R.Y == props[j].R.Y {
			return props[i].R.X < props[j].R.X
		}
		return props[i].R.Y < props[j].R.Y
	})
	seen := map[string]bool{}
	group := ""
	var row []any
	serial := 0
	flush := func() {
		if len(row) > 0 {
			serial++
			nodes = append(nodes, nodeBox(fmt.Sprintf("nd-property-row-%d", serial), row, true))
			row = nil
		}
	}
	family := func(b Button) string {
		if strings.HasPrefix(b.ID, "set:fillColor:") {
			return s.tr("Fill", "填充")
		}
		if strings.HasPrefix(b.ID, "set:strokeColor:") {
			return s.tr("Stroke", "描边")
		}
		if strings.HasPrefix(b.ID, "set:fontColor:") {
			return s.tr("Font color", "文字颜色")
		}
		if strings.HasPrefix(b.ID, "marker:startArrow:") {
			return s.tr("Start arrow", "起点箭头")
		}
		if strings.HasPrefix(b.ID, "marker:endArrow:") {
			return s.tr("End arrow", "终点箭头")
		}

		return fmt.Sprintf("row:%.0f", b.R.Y)
	}
	for _, b := range props {
		if strings.HasPrefix(b.ID, "tab:") || seen[b.ID] {
			continue
		}
		seen[b.ID] = true
		g := family(b)
		if group != g {
			flush()
			if !strings.HasPrefix(g, "row:") {
				nodes = append(nodes, nativeTitle(g))
			}
			group = g
		}
		row = append(row, s.nativeButton("inspector", b, a))
	}
	flush()
	return nodes
}
func (s *Session) nativeState() string {
	sel := make([]string, 0, len(s.Selected))
	for id := range s.Selected {
		sel = append(sel, id)
	}
	sort.Strings(sel)
	// Model version changes only at completed edits, so passive hover and
	// dragged pixels don't rebuild control trees. Page/layer/tool visibility
	// and no-op status changes are covered independently.
	return fmt.Sprintf("%d/%d/%t/%t/%t/%t/%t/%d/%d/%d/%g/%g/%q/%q/%q/%q/%q/%q",
		s.Version, s.Page, s.Dirty(), s.HideShapes, s.HideFormat, s.Grid, s.ReadOnly, int(s.Zoom*100), s.LayerScroll, len(s.Clipboard), s.PageW, s.PageH, s.Tool, s.NativeArmed, s.ShapeSearch, s.PropertyTab, s.Layer, s.Message+fmt.Sprintf("%d/%q/%t/%t/%t/%d/%t/%d/%d/%s/%v", s.LibraryRevision, sel, s.ExportPaper, s.ExportSelection, s.ExportTransparent, s.ExportBorder, s.EqualSpacing, len(s.Undo), len(s.Redo), s.Path, s.Remote))
}
func (srv *Server) renderNative(t *Session) {
	p := t.nativeParts()
	f := tabFields(t)
	f["width"] = "wide"
	f["nodes"] = []any{p.header, p.main, p.footer}
	srv.notify("winc/render", f)
	t.NativeSections = map[string][]byte{}
	for _, n := range []Fields{p.header, p.main, p.footer} {
		b, _ := json.Marshal(n)
		t.NativeSections[n["id"].(string)] = b
	}
	if p.panel != nil {
		b, _ := json.Marshal(p.panel)
		t.NativeSections["nd-panel"] = b
	}
	t.NativeLayoutKey = p.layout
	t.NativeActions = p.actions
	t.NativeStamp = t.nativeState()
	t.NativeReady = true
}
func (srv *Server) refreshNative(t *Session) {
	if !t.NativeReady {
		return
	}
	stamp := t.nativeState()
	if stamp == t.NativeStamp {
		return
	}
	p := t.nativeParts()
	t.NativeStamp = stamp
	t.NativeActions = p.actions
	update := func(n Fields) {
		id := n["id"].(string)
		b, _ := json.Marshal(n)
		if bytes.Equal(t.NativeSections[id], b) {
			return
		}
		t.NativeSections[id] = b
		f := tabFields(t)
		f["id"] = id
		f["width"] = "wide"
		f["node"] = n
		srv.notify("winc/update", f)
	}
	update(p.header)
	if p.panel != nil && p.layout == t.NativeLayoutKey && t.NativeSections["nd-panel"] != nil {
		// A property/shape state change replaces only the native drawer,
		// so even the retained canvas declaration is untouched.
		update(p.panel)
		b, _ := json.Marshal(p.main)
		t.NativeSections["nd-main"] = b
	} else {
		update(p.main)
		if p.panel != nil {
			b, _ := json.Marshal(p.panel)
			t.NativeSections["nd-panel"] = b
		} else {
			delete(t.NativeSections, "nd-panel")
		}
	}
	t.NativeLayoutKey = p.layout
	update(p.footer)
}

func (srv *Server) nativeClick(t *Session, id string) {
	if t.Doc == nil || t.DragMode != "" {
		return
	}
	action, ok := t.NativeActions[id]
	if !ok {
		return
	}
	ver := t.Version
	switch {
	case action == "previewSavedSVG":
		if !t.Dirty() && t.singleSVG() {
			t.InlinePreview = true
			srv.openSVG(t)
			return
		}
	case action == "toggleShapes":
		t.HideShapes = !t.HideShapes
		if !t.HideShapes {
			t.HideFormat = true
		}
	case action == "toggleFormat":
		t.HideFormat = !t.HideFormat
		if !t.HideFormat {
			t.HideShapes = true
		}
	case strings.HasPrefix(action, "scratch:") || strings.HasPrefix(action, "used:"):
		if t.canInsert() {
			if t.NativeArmed == action {
				t.NativeArmed = ""
			} else {
				t.NativeArmed = action
				t.LibraryDragKey = t.libraryEntryFingerprint(action)
				t.Tool = "select"
				t.LinkFrom = ""
			}
		}
	case strings.HasPrefix(action, "shape:"):
		shape := strings.TrimPrefix(action, "shape:")
		if shape == "connect" {
			t.NativeArmed = ""
			t.button("connect")
		} else if t.canInsert() {
			t.Tool = "select"
			t.LinkFrom = ""
			if t.NativeArmed == shape {
				t.NativeArmed = ""
			} else {
				t.NativeArmed = shape
			}
		}
	case action == "insertCenter":
		if t.NativeArmed != "" && t.canInsert() {
			r := t.canvasRect()
			center := t.world(Pt{r.X + r.W/2, r.Y + r.H/2})
			if !t.placeLibraryItem(t.NativeArmed, center) {
				t.placePalette(t.NativeArmed, center, true)
			}
			t.NativeArmed = ""
			t.LibraryDragKey = ""
		}
	default:
		if action != "shapeSearch" && action != "shapeClear" {
			t.NativeArmed = ""
		}
		t.button(action)
		if action == "toggleLayers" || action == "layout:show" || action == "paperOptions" || action == "openExport" || action == "pageManage" || strings.HasPrefix(action, "tab:") {
			t.HideShapes = true
			t.HideFormat = false
		}
	}
	if t.Version != ver {
		srv.dirty(t)
	}
	srv.propagateScratch(t)
	srv.redraw(t)
	srv.ask(t)
}

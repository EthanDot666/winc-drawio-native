package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
)

var uiBG = color.NRGBA{240, 242, 244, 255}
var uiLine = color.NRGBA{211, 215, 219, 255}
var uiDark = color.NRGBA{52, 57, 62, 255}
var activeBG = color.NRGBA{222, 235, 250, 255}
var uiAccent = color.NRGBA{23, 104, 190, 255}
var gridMinor = color.NRGBA{241, 243, 245, 255}
var gridMajor = color.NRGBA{218, 222, 225, 255}

var uiShapes = append(append(append(append([]string{"rect", "round", "text", "ellipse", "diamond", "note", "triangle", "hexagon", "connect"}, extraShapes...), newGeneralShapes...), logicArrowShapes...), containerShapes...)
var shapeNames = map[string][2]string{
	"rect": {"Rectangle", "矩形"}, "round": {"Rounded", "圆角"}, "text": {"Text", "文本"}, "ellipse": {"Ellipse", "椭圆"},
	"diamond": {"Diamond", "菱形"}, "note": {"Note", "便笺"}, "triangle": {"Triangle", "三角形"}, "hexagon": {"Hexagon", "六边形"}, "connect": {"Connector", "连接线"},
}

func init() {
	for _, e := range newLibraryEntries {
		uiShapes = append(uiShapes, e.ID)
		shapeNames[e.ID] = [2]string{e.Label, e.Chinese}
	}
	for _, a := range [][3]string{{"parallelogram", "Data", "数据"}, {"cylinder", "Database", "数据库"}, {"document", "Document", "文档"}, {"trapezoid", "Trapezoid", "梯形"}, {"cloud", "Cloud", "云朵"}, {"cube", "Cube", "立方体"}, {"storage", "Storage", "存储"}, {"process", "Process", "子程序"}, {"step", "Step", "步骤"}, {"tape", "Tape", "纸带"}, {"card", "Card", "卡片"}, {"callout", "Callout", "标注"}, {"wedge", "Wedge callout", "尖角标注"}, {"actor", "Actor", "参与者"}, {"dataStorage", "Data storage", "数据存储"}, {"gateOr", "OR", "或门"}, {"gateAnd", "AND", "与门"}, {"flexArrow", "Arrow", "单向粗箭头"}, {"flexArrowBoth", "Both arrows", "双向粗箭头"}, {"container", "Container", "容器"}, {"verticalContainer", "Vertical Container", "纵向容器"}, {"horizontalContainer", "Horizontal Container", "横向容器"}, {"list", "List", "列表"}, {"listItem", "List Item", "列表项"}} {
		shapeNames[a[0]] = [2]string{a[1], a[2]}
	}
}

var fills = []string{"#ffffff", "#f5f5f5", "#dae8fc", "#d5e8d4", "#ffe6cc", "#fff2cc", "#f8cecc", "#e1d5e7", "none"}
var strokes = []string{"#000000", "#666666", "#6c8ebf", "#82b366", "#d79b00", "#d6b656", "#b85450", "#9673a6", "none"}

func (s *Session) tr(en, zh string) string {
	if s.Chinese {
		return zh
	}
	return en
}
func (s *Session) shapeLabel(id string) string { a := shapeNames[id]; return s.tr(a[0], a[1]) }
func shapeSize(id string) Rect {
	switch id {
	case "doubleRect", "doubleRound":
		return Rect{0, 0, 120, 80}
	case "doubleEllipse", "flowTerminator", "flowDelay", "arrowChevron", "arrowTwoWay":
		return Rect{0, 0, 100, 60}
	case "cross", "tee", "sumEllipse", "lineEllipseH", "lineEllipseV":
		return Rect{0, 0, 80, 80}
	case "octagon", "flowSort":
		return Rect{0, 0, 100, 100}
	case "pentagon":
		return Rect{0, 0, 100, 90}
	case "star5":
		return Rect{0, 0, 100, 95}
	case "orthoTriangle", "arrowRight", "arrowLeft":
		return Rect{0, 0, 100, 70}
	case "arrowUp", "arrowDown":
		return Rect{0, 0, 70, 100}
	case "flowOffPage", "flowOnPage":
		return Rect{0, 0, 60, 60}
	case "flowExtract", "flowMerge":
		return Rect{0, 0, 95, 60}
	case "container", "verticalContainer", "horizontalContainer":
		return Rect{0, 0, 200, 200}
	case "list":
		return Rect{0, 0, 140, 120}
	case "listItem":
		return Rect{0, 0, 140, 30}
	case "ellipse", "diamond", "triangle", "hexagon":
		return Rect{0, 0, 100, 80}
	case "text":
		return Rect{0, 0, 120, 40}
	case "note":
		return Rect{0, 0, 100, 90}
	case "cylinder", "gateOr", "gateAnd":
		return Rect{0, 0, 60, 80}
	case "flexArrow":
		return Rect{0, 0, 50, 50}
	case "flexArrowBoth":
		return Rect{0, 0, 100, 100}
	case "document", "cloud", "cube", "step", "callout", "wedge":
		return Rect{0, 0, 120, 80}
	case "storage":
		return Rect{0, 0, 80, 80}
	case "tape":
		return Rect{0, 0, 120, 100}
	case "card":
		return Rect{0, 0, 80, 100}
	case "actor":
		return Rect{0, 0, 30, 60}
	case "dataStorage":
		return Rect{0, 0, 100, 80}
	}
	return Rect{0, 0, 120, 60}
}

const (
	minLeftPanel       = 145.
	minRightPanel      = 188.
	minDrawingViewport = 240.
	maxSidePanel       = 600.
)

func (s *Session) panelWidths() (float64, float64) {
	if s.NativeUI {
		return 0, 0
	}
	w := s.LayoutW
	l, r := 0., 0.
	if !s.HideShapes && w >= 510 {
		l = s.LeftWidth
		if l == 0 || s.NativeDescriptors {
			l = math.Min(220, math.Max(minLeftPanel, w*.18))
		}
		l = limit(l, minLeftPanel, maxSidePanel)
	}
	if !s.HideFormat && w >= 670 {
		r = s.RightWidth
		if r == 0 || s.NativeDescriptors {
			r = math.Min(250, math.Max(minRightPanel, w*.225))
		}
		r = limit(r, minRightPanel, maxSidePanel)
	}
	// Shrink user preferences proportionally only when necessary. Do not
	// overwrite them during window resize, DPI or temporary auto-hide.
	lm, rm := 0., 0.
	if l > 0 {
		lm = minLeftPanel
	}
	if r > 0 {
		rm = minRightPanel
	}
	room := math.Max(lm+rm, w-minDrawingViewport)
	if l+r > room {
		extra := l + r - lm - rm
		if extra > 0 {
			factor := (room - lm - rm) / extra
			l, r = lm+(l-lm)*factor, rm+(r-rm)*factor
		}
	}
	return l, r
}
func (s *Session) leftW() float64  { l, _ := s.panelWidths(); return l }
func (s *Session) rightW() float64 { _, r := s.panelWidths(); return r }
func (s *Session) canvasRect() Rect {
	if s.NativeUI {
		return Rect{0, 0, math.Max(1, s.LayoutW), math.Max(1, s.LayoutH)}
	}
	return Rect{s.leftW(), s.toolbarHeight(), math.Max(1, s.LayoutW-s.leftW()-s.rightW()), math.Max(1, s.LayoutH-s.toolbarHeight()-footerH)}
}
func (s *Session) single() *Cell { return s.graph().cells[s.only()] }
func (s *Session) hasFillable() bool {
	for _, c := range s.graph().order {
		if s.Selected[c.ID] && fillable(c) {
			return true
		}
	}
	return false
}
func (s *Session) buttons(w, h float64) []Button {
	if s.FrameGraph == nil && s.Doc != nil {
		s.FrameGraph = indexGraph(s.page())
		defer func() { s.FrameGraph = nil }()
	}
	offset := s.chromeOffset()
	h += offset
	var out []Button
	add := func(id, label string, r Rect, act, disabled bool) {
		if r.Y >= toolbarH && r.Y < h-footerH && r.Y+r.H > h-footerH {
			return
		}
		if r.W > 0 && r.H > 0 && r.X >= 0 && r.Y >= 0 && r.X+r.W <= w+.01 && r.Y+r.H <= h+.01 {
			if offset > 0 && r.Y < 32 {
				return
			}
			r.Y -= offset
			out = append(out, Button{id, label, r, act, disabled})
		}
	}
	b := func(id, label string, x, y, width, height float64, active, disabled bool) {
		add(id, label, Rect{x, y, width, height}, active, disabled)
	}
	no := len(s.Selected) == 0
	locked := s.ReadOnly
	propertyLocked := locked || group(s.single())
	insertLocked := !s.canInsert()
	// The Winc document tab already supplies the file title and Save command.
	// We use the first row for a small context header and compact controls below.
	b("toggleShapes", "▣", 5, 34, 31, 28, !s.HideShapes, false)
	zoomCaption := fmt.Sprintf("%d%%", int(s.Zoom*100))
	if s.Zoom < .01 {
		zoomCaption = fmt.Sprintf("%.3g%%", s.Zoom*100)
	}
	zoomID := "fit"
	if !s.NativeDescriptors {
		zoomID = "menu:zoom"
		// The disclosure chevron is rendered geometrically below.
	}
	b(zoomID, zoomCaption, 40, 34, 54, 28, false, false)
	b("zoom-", "−", 96, 34, 30, 28, false, false)
	b("zoom+", "+ ", 128, 34, 30, 28, false, false)
	x := 164.
	for _, a := range []struct {
		id, en, zh  string
		off, active bool
		width       float64
	}{
		{"undo", "↶", "↶", locked || len(s.Undo) == 0, false, 30}, {"redo", "↷", "↷", locked || len(s.Redo) == 0, false, 30},
		{"delete", "Delete", "删除", locked || no || !s.canDelete(), false, 48}, {"copy", "Copy", "复制", no, false, 43}, {"paste", "Paste", "粘贴", insertLocked || len(s.Clipboard) == 0, false, 48},
		{"select", "Select", "选择", false, s.Tool == "select", 49}, {"hand", "Pan", "平移", false, s.Tool == "hand", 43}, {"connect", "Link", "连接", insertLocked, s.Tool == "connect", 45},
		{"grid", "Grid", "网格", locked, s.Grid, 43}, {"reload", "Reload", "重载", s.Dirty(), false, 54},
	} {
		if x+a.width < w-110 || s.NativeDescriptors && x+a.width < w-42 {
			b(a.id, s.tr(a.en, a.zh), x, 34, a.width, 28, a.active, a.off)
			x += a.width + 3
		}
	}
	if !s.NativeDescriptors {
		// Keep established core shortcut positions and put additional compact
		// tools directly after them. All actions remain reachable from menus.
		if mw := s.classicMenuWidth(w); mw > 0 {
			for i, m := range classicMenus {
				b("menu:"+m.id, s.tr(m.en, m.zh), 4+float64(i)*mw, 3, mw-2, 25, s.Popup == m.id, false)
			}
		} else {
			b("menu:main", s.tr("Menu", "菜单"), 4, 3, 80, 25, s.Popup == "main", false)
		}
		for _, a := range []struct {
			id, label   string
			off, active bool
		}{
			{"chrome:front", "", !s.classicReorderable(), false}, {"chrome:back", "", !s.classicReorderable(), false},
			{"menu:fill", "", len(s.selectedForChrome("fill")) == 0, false}, {"menu:line", "", len(s.selectedForChrome("line")) == 0, false},
			{"chrome:shadow", "", len(s.selectedForChrome("shadow")) == 0, s.allChrome("shadow", "shadow", "1")},
			{"menu:connection", "", len(s.selectedForChrome("arrow")) == 0, false}, {"menu:route", "", len(s.selectedForChrome("route")) == 0, false},
			{"menu:insert", "", insertLocked, false}, {"menu:shapes", "", insertLocked, false}, {"menu:table", "", false, false}, {"freehand:toggle", "", insertLocked && s.Tool != "freehand", s.Tool == "freehand"}, {"menu:layout", "", !s.canLayout("vertical-flow"), false},
		} {
			if x+29 < w-110 {
				b(a.id, a.label, x, 34, 29, 28, a.active, a.off)
				x += 32
			}
		}
		b("chrome:fullscreen", "", w-104, 34, 30, 28, s.ChromeFullscreen, false)
		b("chrome:collapse", "", w-70, 34, 30, 28, s.ChromeCollapsed, false)
	}
	if !s.NativeDescriptors && w >= 1000 && s.singleSVG() {
		b("previewSavedSVG", s.tr("Preview SVG", "预览 SVG"), w-532, 3, 104, 25, false, s.Dirty())
	}
	if w >= 790 {
		b("paperOptions", s.tr("Paper size", "画布尺寸"), w-421, 3, 90, 25, false, false)
	}
	if w >= 670 {
		b("openExport", s.tr("Export", "导出"), w-327, 3, 92, 25, s.PropertyTab == "export", false)
		b("sourceXML", "XML", w-231, 3, 45, 25, false, false)
		b("cut", s.tr("Cut", "剪切"), w-182, 3, 48, 25, false, locked || no)
		b("toggleLayers", s.tr("Layers", "图层"), w-129, 3, 88, 25, s.PropertyTab == "layers", false)
	}
	b("toggleFormat", "▣", w-36, 34, 31, 28, !s.HideFormat, false)
	// Classic shape library, actual native shape glyphs. Modes selected with
	// a click; dragging from a glyph drops a shape into the graph.
	lw := s.leftW()
	if lw > 0 {
		query := s.ShapeSearch
		if query == "" {
			query = s.tr("Search shapes…", "搜索图形…")
		}
		query = s.ellipsizeChrome(query, 12, lw-48)
		b("shapeSearch", query, 8, 73, lw-42, 26, s.ShapeSearch != "", false)
		b("shapeClear", "×", lw-30, 73, 24, 26, false, s.ShapeSearch == "")
		for _, entry := range s.libraryButtons(w, h) {
			b(entry.ID, entry.Label, entry.R.X, entry.R.Y, entry.R.W, entry.R.H, entry.Active, entry.Disabled)
		}
	}
	rw := s.rightW()
	if rw > 0 {
		left := w - rw
		tab := s.PropertyTab
		if tab == "" || no && tab != "layers" && tab != "pages" && tab != "export" && tab != "auto-layout" && tab != "arrange" {
			tab = "style"
		}
		for i, a := range [][3]string{{"style", "Style", "样式"}, {"text", "Text", "文本"}, {"arrange", "Arrange", "排列"}} {
			label := s.tr(a[1], a[2])
			if no && i == 0 {
				label = s.tr("Diagram", "绘图")
			}
			if no && i == 1 {
				a[0] = "export"
				label = s.tr("Export", "导出")
			}
			b("tab:"+a[0], label, left+float64(i)*rw/3, toolbarH, rw/3, 33, tab == a[0], false)
		}
		if tab == "auto-layout" {
			for i, a := range layoutChoices {
				b("layout:"+a.id, s.tr(a.en, a.zh), left+12, 135+float64(i)*36, rw-24, 30, false, !s.canLayout(a.id))
			}
		} else if s.tableSelected() && tab != "layers" && tab != "pages" && tab != "export" {
			half := (rw - 26) / 2
			g := s.graph()
			c := s.single()
			b("label", s.tr("Edit cell text…", "编辑单元格文字…"), left+12, 135, rw-24, 30, false, !tableEditLabelAllowed(g, c))
			b("table:select-parent", s.tr("Select whole table", "选择整张表格"), left+12, 171, rw-24, 30, false, tableOwner(g, c) == nil)
			for i, a := range []struct{ id, en, zh string }{{"row-add", "+ Row", "+ 行"}, {"row-remove", "− Row", "− 行"}, {"col-add", "+ Column", "+ 列"}, {"col-remove", "− Column", "− 列"}} {
				b("table:"+a.id, s.tr(a.en, a.zh), left+12+float64(i%2)*(half+2), 220+float64(i/2)*36, half, 30, false, !s.canEditTable(a.id))
			}
		} else if tab == "pages" {
			half := (rw - 26) / 2
			b("pageDuplicate", s.tr("Duplicate page", "复制当前页"), left+12, 135, rw-24, 29, false, locked || s.singleSVG() || len(s.Doc.Pages) >= 200)
			b("renamePage", s.tr("Rename page…", "重命名…"), left+12, 170, rw-24, 29, false, locked)
			b("pageEarlier", s.tr("Move left", "向前移动"), left+12, 205, half, 29, false, locked || s.Page == 0)
			b("pageLater", s.tr("Move right", "向后移动"), left+14+half, 205, half, 29, false, locked || s.Page == len(s.Doc.Pages)-1)
			b("pageDelete", s.tr("Remove page…", "删除页面…"), left+12, 240, rw-24, 29, false, locked || len(s.Doc.Pages) <= 1)
			b("pageGoto", s.tr("Go to page…", "跳转页码…"), left+12, 295, rw-24, 29, false, false)
			start := max(0, s.Page-2)
			for i := start; i < len(s.Doc.Pages); i++ {
				y := 337 + float64(i-start)*31
				if y+29 > h-footerH {
					break
				}
				label := fmt.Sprintf("%d. %s", i+1, s.Doc.Pages[i].label(i))
				for !s.NativeDescriptors && len([]rune(label)) > 3 && s.chromeMeasure(label, 12) > rw-30 {
					label = string([]rune(label)[:len([]rune(label))-1])
				}
				b(fmt.Sprintf("page:%d", i), label, left+12, y, rw-24, 29, i == s.Page, false)
			}
		} else if tab == "layers" {
			g := s.graph()
			active := s.activeLayer(g)
			b("layer:add", s.tr("+ Layer", "+ 图层"), left+8, 105, rw-16, 26, false, locked)
			b("layer:scrollUp", "▲", left+8, 137, 30, 24, false, s.LayerScroll == 0)
			b("layer:scrollDown", "▼", left+40, 137, 30, 24, false, s.LayerScroll >= max(0, len(g.layers)-1))
			b("layer:rename:"+active, s.tr("Rename", "重命名"), left+74, 137, rw-82, 24, false, locked || active == "")
			// Frontmost layer displayed first; arrows change stacking, not cell parent.
			for i := len(g.layers) - 1 - s.LayerScroll; i >= 0; i-- {
				c := g.layers[i]
				y := 170 + float64(len(g.layers)-1-s.LayerScroll-i)*36
				if y+30 > h-footerH {
					break
				}
				eye := s.tr("Show", "显示")
				if g.visible[c.ID] {
					eye = s.tr("Hide", "隐藏")
				}
				lock := s.tr("Lock", "锁")
				if g.locked[c.ID] {
					lock = s.tr("Unlock", "解锁")
				}
				label := layerName(c)
				runes := []rune(label)
				for !s.NativeDescriptors && len(runes) > 2 && s.chromeMeasure(string(runes), 12) > rw-132 {
					runes = runes[:len(runes)-1]
				}
				if len(runes) < len([]rune(label)) {
					label = string(runes) + "…"
				}
				b("layer:visible:"+c.ID, eye, left+6, y, 42, 29, g.visible[c.ID], locked)
				b("layer:lock:"+c.ID, lock, left+50, y, 45, 29, g.locked[c.ID], locked)
				b("layer:select:"+c.ID, label, left+97, y, rw-151, 29, active == c.ID, false)
				b("layer:up:"+c.ID, "↑", left+rw-52, y, 22, 29, false, locked || i == len(g.layers)-1)
				b("layer:down:"+c.ID, "↓", left+rw-28, y, 22, 29, false, locked || i == 0)
			}
		} else if tab == "export" && !s.NativeDescriptors {
			for _, entry := range s.exportInspector(w, h).buttons {
				b(entry.ID, entry.Label, entry.R.X, entry.R.Y, entry.R.W, entry.R.H, entry.Active, entry.Disabled)
			}
		} else if tab == "export" {
			half := (rw - 26) / 2
			b("export:drawing", s.tr("Drawing", "图形范围"), left+12, 140, half, 29, !s.ExportPaper && !s.ExportSelection, false)
			b("export:paper", s.tr("Paper", "整张纸"), left+14+half, 140, half, 29, s.ExportPaper, false)
			b("export:transparent", s.tr("Transparent background", "透明背景"), left+12, 200, rw-24, 29, s.ExportTransparent, false)
			b("export:border", s.tr("Border ", "边距 ")+strconv.Itoa(s.ExportBorder)+" px", left+12, 259, rw-24, 29, false, false)
			b("export:selection", s.tr("Selected artwork", "选区图形"), left+12, 300, rw-24, 29, s.ExportSelection, no)
			b("export:svg", "SVG", left+12, 350, half, 29, false, s.Path == "")
			b("export:png", "PNG", left+14+half, 350, half, 29, false, s.Path == "")
			b("export:editable-svg", s.tr("Editable SVG (page)", "可编辑 SVG（当前页）"), left+12, 385, rw-24, 29, false, s.Path == "")
			b("export:editable-png", s.tr("Editable PNG (all pages)", "可编辑 PNG（所有页）"), left+12, 420, rw-24, 29, false, s.Path == "")
		} else if no && tab == "arrange" {
			// The tab is a real selectable view, even with no selection.
		} else if no {
			half := (rw - 26) / 2
			b("grid", s.tr("Grid", "网格"), left+12, 132, half, 29, s.Grid, locked)
			b("pageInput:gridSize", fmtNum(gridSpacing(s.page()))+" pt", left+14+half, 132, half, 29, false, locked)
			b("pageView", s.tr("Page view", "纸张视图"), left+12, 171, rw-24, 29, pageVisible(s.page()), locked)
			bg := s.page().Model.get("background")
			bgCaption := s.tr("Background…", "背景色…")
			if bg != "" && bg != "none" {
				v := pageBackground(s.page())
				bgCaption = s.tr("Background ", "背景色 ") + fmt.Sprintf("#%02X%02X%02X", v.R, v.G, v.B)
			}
			b("pageInput:background", bgCaption, left+12, 212, rw-24, 29, false, locked)
			q := paperSize(s.page())
			b("pageInput:pageWidth", fmtNum(q.X), left+12, 277, half, 29, false, locked)
			b("pageInput:pageHeight", fmtNum(q.Y), left+14+half, 277, half, 29, false, locked)
			for i, a := range []string{"A4", "A3", "Letter", "16:9", "16:10", "4:3"} {
				bw := (rw - 28) / 3
				b("paper:"+a, a, left+12+float64(i%3)*(bw+2), 320+float64(i/3)*31, bw, 28, false, locked)
			}
			b("page:portrait", s.tr("Portrait", "纵向"), left+12, 390, half, 29, q.X <= q.Y, locked)
			b("page:landscape", s.tr("Landscape", "横向"), left+14+half, 390, half, 29, q.X > q.Y, locked)
			b("fitPaper", s.tr("Fit paper", "适应纸张"), left+12, 450, rw-24, 29, false, false)
			b("fit", s.tr("Fit drawing", "适应图形"), left+12, 487, rw-24, 29, false, false)
		} else {
			switch tab {
			case "style":
				sw := (rw - 28) / 5
				for i, v := range fills {
					b("set:fillColor:"+v, "", left+12+float64(i%5)*sw, 137+float64(i/5)*27, sw-4, 23, false, propertyLocked || !s.hasFillable())
				}
				for i, v := range strokes {
					b("set:strokeColor:"+v, "", left+12+float64(i%5)*sw, 247+float64(i/5)*27, sw-4, 23, false, propertyLocked)
				}
				c := s.single()
				st := map[string]string{}
				if c != nil {
					st = styleMap(c.Style)
				}
				half := (rw - 26) / 2
				b("fillColorInput", s.tr("Custom…", "自定义…"), left+12, 191, half, 25, false, propertyLocked || c == nil || !fillable(c))
				b("opacity:fillOpacity", s.tr("Opacity ", "不透明 ")+fmtNum(opacityPercent(st, "fillOpacity"))+"%", left+14+half, 191, half, 25, false, propertyLocked || c == nil || !fillable(c))
				b("strokeColorInput", s.tr("Custom…", "自定义…"), left+12, 298, half, 22, false, propertyLocked || c == nil)
				b("opacity:strokeOpacity", s.tr("Opacity ", "不透明 ")+fmtNum(opacityPercent(st, "strokeOpacity"))+"%", left+14+half, 298, half, 22, false, propertyLocked || c == nil)
				b("adjust:strokeWidth:-1", "−", left+12, 338, 36, 28, false, propertyLocked)
				b("adjust:strokeWidth:1", "+", left+rw-48, 338, 36, 28, false, propertyLocked)
				dashed := st["dashed"] == "1"
				dotted := dashed && st["dashPattern"] == "1 3"
				bwPattern := (rw - 28) / 3
				for i, op := range []string{"solid", "dashed", "dotted"} {
					b("linePattern:"+op, s.tr([]string{"Solid", "Dash", "Dot"}[i], []string{"实线", "虚线", "点线"}[i]), left+12+float64(i)*(bwPattern+2), 380, bwPattern, 29, []bool{!dashed, dashed && !dotted, dotted}[i], propertyLocked)
				}
				opY := 418.
				if c != nil && c.Edge {
					opY = 535
				}
				b("opacity:opacity", s.tr("Opacity ", "不透明度 ")+fmtNum(opacityPercent(st, "opacity"))+"%", left+12, opY, rw-24, 29, false, propertyLocked || c == nil)
				if c != nil && c.Vertex {
					sh, _ := shapeFromStyle(st)
					b("toggle:rounded", s.tr("Rounded corners", "圆角"), left+12, 456, rw-24, 29, st["rounded"] == "1", propertyLocked || (sh != "rect" && sh != "round"))
				}
				if c != nil && c.Edge {
					opts := []struct{ k, label string }{{"none", "—"}, {"classic", "➤"}, {"block", "▶"}, {"open", "→"}, {"diamond", "◆"}, {"oval", "●"}}
					st := styleMap(c.Style)
					bw := (rw - 24) / 6
					for j, k := range []string{"startArrow", "endArrow"} {
						curr := st[k]
						if curr == "" {
							if j == 0 {
								curr = "none"
							} else {
								curr = "classic"
							}
						}
						for i, op := range opts {
							b("marker:"+k+":"+op.k, op.label, left+12+float64(i)*bw, 440+float64(j)*56, bw-2, 26, curr == op.k, locked || (flexCell(c) && op.k != "none" && op.k != "classic"))
						}
					}
				}
			case "text":
				labelTitle := s.tr("Edit label…", "编辑文字…")
				if c := s.single(); c != nil && styleMap(c.Style)["html"] == "1" && strings.ContainsAny(c.Value, "<&") {
					labelTitle = s.tr("Edit raw HTML…", "编辑原始 HTML…")
				}
				b("label", labelTitle, left+12, 130, rw-24, 31, false, propertyLocked || s.only() == "")
				b("adjust:fontSize:-1", "−", left+12, 190, 36, 28, false, propertyLocked)
				b("adjust:fontSize:1", "+", left+rw-48, 190, 36, 28, false, propertyLocked)
				sw := (rw - 28) / 5
				for i, v := range strokes[:8] {
					b("set:fontColor:"+v, "", left+12+float64(i%5)*sw, 272+float64(i/5)*27, sw-4, 23, false, propertyLocked)
				}
				b("fontColorInput", s.tr("Custom color…", "自定义颜色…"), left+12, 329, rw-24, 28, false, propertyLocked || s.only() == "")
				st := map[string]string{}
				if c := s.single(); c != nil {
					st = styleMap(c.Style)
				}
				cw := (rw - 24 - 6) / 4
				for i, op := range []string{"B", "I", "U", "S"} {
					b("fontBit:"+strconv.Itoa(1<<i), op, left+12+float64(i)*(cw+2), 389, cw, 27, fontBits(st)&(1<<i) != 0, propertyLocked)
				}
				bw := (rw - 24 - 4) / 3
				for i, op := range []string{"left", "center", "right"} {
					b("labelAlign:align:"+op, s.tr([]string{"Left", "Center", "Right"}[i], []string{"左", "居中", "右"}[i]), left+12+float64(i)*(bw+2), 449, bw, 27, alignment(st, "align", "center") == op, propertyLocked)
				}
				for i, op := range []string{"top", "middle", "bottom"} {
					b("labelAlign:verticalAlign:"+op, s.tr([]string{"Top", "Middle", "Bottom"}[i], []string{"顶", "居中", "底"}[i]), left+12+float64(i)*(bw+2), 509, bw, 27, alignment(st, "verticalAlign", "middle") == op, propertyLocked)
				}
			case "arrange":
				g := s.graph()
				gcs, _ := s.groupable(g)
				lc := s.layoutCells(g)
				c := s.single()
				x := left + 12
				full := rw - 24
				half := (full - 4) / 2
				if len(s.Selected) > 1 {
					b("arrange:front", s.tr("To front", "置顶"), x, 126, half, 28, false, !s.reorderable(g))
					b("arrange:back", s.tr("To back", "置底"), x+half+4, 126, half, 28, false, !s.reorderable(g))
					for i, op := range [][3]string{{"left", "Left", "左"}, {"center", "Center", "水平居中"}, {"right", "Right", "右"}, {"top", "Top", "顶"}, {"middle", "Middle", "垂直居中"}, {"bottom", "Bottom", "底"}} {
						cw := (full - 4) / 3
						b("arrange:"+op[0], s.tr(op[1], op[2]), x+float64(i%3)*(cw+2), 182+float64(i/3)*31, cw, 27, false, len(lc) < 2)
					}
					b("arrange:horizontal", s.tr("Horizontal", "水平"), x, 267, half, 27, false, len(lc) < 3)
					b("arrange:vertical", s.tr("Vertical", "垂直"), x+half+4, 267, half, 27, false, len(lc) < 3)
					b("arrange:spacing", s.tr("Equal gaps", "等间隙"), x, 299, full, 25, s.EqualSpacing, false)
					b("group", s.tr("Group", "组合"), x, 332, full, 27, false, locked || len(gcs) == 0)
					b("arrange:snap", s.tr("Snap to grid", "吸附网格"), x, 366, full, 27, false, len(lc) == 0)
				} else {
					b("group", s.tr("Group", "组合"), x, 292, full, 30, false, true)
					b("ungroup", s.tr("Ungroup", "取消组合"), x, 329, full, 30, false, locked || s.ungroupable(g) == nil)
					b("arrange:front", s.tr("To front", "置顶"), x, 367, half, 28, false, !s.reorderable(g))
					b("arrange:back", s.tr("To back", "置底"), x+half+4, 367, half, 28, false, !s.reorderable(g))
					b("arrange:snap", s.tr("Snap to grid", "吸附网格"), x, 403, full, 27, false, len(lc) == 0)
					allowed := s.transformable(c)
					if lane(c) {
						caption := s.tr("Collapse", "折叠")
						if laneCollapsed(c) {
							caption = s.tr("Expand", "展开")
						}
						b("toggleFold", caption, x, 536, full, 27, false, locked || !foldable(g, c))
					}
					if c != nil && c.Vertex {
						b("transform:aspect", s.tr("Fixed aspect", "锁定宽高比"), x, 438, full, 26, fixedAspect(c), !allowed)
						b("transform:angle", fmtNum(num(styleValue(c.Style, "rotation"), 0))+"°", x, 469, half, 26, false, !allowed)
						b("transform:rotateShape", s.tr("Shape 90°", "图形 90°"), x+half+4, 469, half, 26, false, !allowed)
						b("transform:flipH", s.tr("Flip H", "水平翻转"), x, 501, half, 26, styleValue(c.Style, "flipH") == "1", !allowed)
						b("transform:flipV", s.tr("Flip V", "垂直翻转"), x+half+4, 501, half, 26, styleValue(c.Style, "flipV") == "1", !allowed)
					}
					if c != nil && c.Vertex && !c.Relative && !group(c) {
						for i, a := range []struct {
							k, en, zh string
							v         float64
						}{{"x", "X", "X", c.Rect.X}, {"y", "Y", "Y", c.Rect.Y}, {"width", "Width", "宽度", c.Rect.W}, {"height", "Height", "高度", c.Rect.H}} {
							b("geometry:"+a.k, fmtNum(a.v), left+rw*.43, 126+float64(i)*38, rw*.57-12, 28, false, locked || !allowGeometry(g, c, a.k))
						}
					}
				}
			}
		}
	}
	// Actual page tabs / navigation, not a status line masquerading as tabs.
	y := h - footerH
	b("addPage", "+", 5, y+3, 28, 26, false, locked || s.singleSVG())
	b("prev", "‹", 37, y+3, 25, 26, false, s.Page == 0)
	b("next", "›", 64, y+3, 25, 26, false, s.Page == len(s.Doc.Pages)-1)
	x = 94
	start := s.Page
	if w >= 590 {
		start = max(0, s.Page-1)
	}
	for i := start; i < len(s.Doc.Pages); i++ {
		label := s.Doc.Pages[i].label(i)
		if len([]rune(label)) > 15 {
			label = string([]rune(label)[:14]) + "…"
		}
		width := 130.0
		if !s.NativeDescriptors {
			width = math.Max(76, math.Min(150, s.chromeMeasure(label, 12)+24))
		}
		if x+width > w-160 {
			break
		}
		b(fmt.Sprintf("page:%d", i), label, x, y+2, width, 28, i == s.Page, false)
		x += width + 3
	}
	if x+76 < w-160 {
		b("renamePage", s.tr("Rename", "重命名"), x, y+3, 70, 26, false, locked)
	}
	if w >= 670 {
		b("pageDelete", s.tr("Delete page", "删除页"), w-155, y+3, 75, 26, false, locked || len(s.Doc.Pages) <= 1)
		b("pageManage", s.tr("Pages…", "页面…"), w-75, y+3, 70, 26, s.PropertyTab == "pages", false)
	} else if w >= 300 {
		b("pageDelete", s.tr("Delete page", "删除页"), w-80, y+3, 75, 26, false, locked || len(s.Doc.Pages) <= 1)
	}
	return out
}
func (s *Session) uiAction(id string) bool {
	if s.libraryAction(id) {
		return true
	}
	switch id {
	case "export:scrollUp":
		s.scrollExport(-s.exportScrollStep())
		return true
	case "export:scrollDown":
		s.scrollExport(s.exportScrollStep())
		return true
	case "previewSavedSVG":
		s.PreviewRequested = !s.Dirty() && s.singleSVG()
		return true
	case "paperOptions":
		s.Selected = map[string]bool{}
		s.PropertyTab = "style"
		s.HideFormat = false
		return true
	case "shapeSearch":
		s.Ask = &Ask{Kind: "shapeSearch", Value: s.ShapeSearch, Page: s.Page, Rev: s.Version}
		return true
	case "shapeClear":
		s.ShapeSearch = ""
		s.ShapeScroll = 0
		return true
	case "shapeUp":
		s.scrollShapes(-1)
		return true
	case "shapeDown":
		s.scrollShapes(1)
		return true
	case "toggleShapes":
		if s.ChromeFullscreen {
			s.ChromeFullscreen = false
			s.HideFormat = s.WasHideFormat
			s.HideShapes = s.WasHideShapes
		}
		s.HideShapes = !s.HideShapes
		return true
	case "toggleFormat":
		if s.ChromeFullscreen {
			s.ChromeFullscreen = false
			s.HideFormat = s.WasHideFormat
			s.HideShapes = s.WasHideShapes
		}
		s.HideFormat = !s.HideFormat
		return true
	}
	if strings.HasPrefix(id, "shape:") {
		s.button(strings.TrimPrefix(id, "shape:"))
		return true
	}
	if strings.HasPrefix(id, "tab:") {
		s.PropertyTab = strings.TrimPrefix(id, "tab:")
		return true
	}
	if strings.HasPrefix(id, "page:") {
		p, e := strconv.Atoi(strings.TrimPrefix(id, "page:"))
		if e == nil && p >= 0 && p < len(s.Doc.Pages) {
			s.Page = p
			s.syncPageGrid()
			s.Layer = ""
			s.LayerScroll = 0
			s.Selected = map[string]bool{}
			s.LinkFrom = ""
			s.fit()
		}
		return true
	}
	if id == "fontColorInput" || id == "fillColorInput" || id == "strokeColorInput" {
		if c := s.single(); c != nil && !group(c) && !s.ReadOnly && s.graph().editable(c.ID) {
			key := strings.TrimSuffix(id, "Input")
			if key == "fillColor" && !fillable(c) {
				return true
			}
			val := styleMap(c.Style)[key]
			if val == "" {
				val = "#000000"
				if key == "fillColor" {
					val = "#ffffff"
				}
			}
			s.Ask = &Ask{Kind: key, Value: val, Target: c.ID, Page: s.Page, Rev: s.Version}
		}
		return true
	}
	parts := strings.Split(id, ":")
	if len(parts) == 2 && parts[0] == "opacity" {
		key := parts[1]
		if key != "opacity" && key != "fillOpacity" && key != "strokeOpacity" {
			return true
		}
		if c := s.single(); c != nil && !group(c) && !s.ReadOnly && s.graph().editable(c.ID) && (key != "fillOpacity" || fillable(c)) {
			s.Ask = &Ask{Kind: key, Value: fmtNum(opacityPercent(styleMap(c.Style), key)), Target: c.ID, Page: s.Page, Rev: s.Version}
		}
		return true
	}
	if len(parts) == 2 && parts[0] == "linePattern" {
		op := parts[1]
		if op != "solid" && op != "dashed" && op != "dotted" {
			return true
		}
		s.change(func() {
			for _, c := range cells(s.page()) {
				if s.Selected[c.ID] && !group(c) {
					if op == "solid" {
						updateStyle(c, "dashed", "0")
					} else {
						updateStyle(c, "dashed", "1")
					}
					pat := ""
					if op == "dotted" {
						pat = "1 3"
					} else if op == "dashed" {
						pat = "3 3"
					}
					if pat != "" {
						updateStyle(c, "dashPattern", pat)
					}
				}
			}
		})
		return true
	}
	if len(parts) == 2 && parts[0] == "fontBit" {
		n, e := strconv.Atoi(parts[1])
		if e != nil || (n != 1 && n != 2 && n != 4 && n != 8) {
			return true
		}
		all := true
		for _, c := range cells(s.page()) {
			if s.Selected[c.ID] && !group(c) && fontBits(styleMap(c.Style))&n == 0 {
				all = false
			}
		}
		s.change(func() {
			for _, c := range cells(s.page()) {
				if s.Selected[c.ID] && !group(c) {
					bits := fontBits(styleMap(c.Style))
					if all {
						bits &^= n
					} else {
						bits |= n
					}
					updateStyle(c, "fontStyle", strconv.Itoa(bits))
				}
			}
		})
		return true
	}
	if len(parts) == 3 && parts[0] == "labelAlign" {
		if !(parts[1] == "align" && (parts[2] == "left" || parts[2] == "center" || parts[2] == "right") || parts[1] == "verticalAlign" && (parts[2] == "top" || parts[2] == "middle" || parts[2] == "bottom")) {
			return true
		}
		s.change(func() {
			for _, c := range cells(s.page()) {
				if s.Selected[c.ID] && !group(c) {
					updateStyle(c, parts[1], parts[2])
				}
			}
		})
		return true
	}
	if len(parts) == 3 && parts[0] == "marker" {
		if c := s.single(); c != nil && c.Edge && s.graph().editable(c.ID) && supportedMarker(parts[2]) && (!flexCell(c) || parts[2] == "classic" || parts[2] == "none") && (parts[1] == "startArrow" || parts[1] == "endArrow") {
			s.change(func() { updateStyle(c, parts[1], parts[2]) })
		}
		return true
	}
	if len(parts) == 3 && parts[0] == "set" {
		s.change(func() {
			for _, c := range cells(s.page()) {
				if s.Selected[c.ID] && !group(c) {
					if parts[1] != "fillColor" || fillable(c) {
						updateStyle(c, parts[1], parts[2])
					}
				}
			}
		})
		return true
	}
	if len(parts) == 3 && parts[0] == "adjust" {
		d, e := strconv.ParseFloat(parts[2], 64)
		if e == nil {
			def, lo, hi := 1., .5, 12.
			if parts[1] == "fontSize" {
				def, lo, hi = 12, 6, 65
			}
			s.change(func() {
				for _, c := range cells(s.page()) {
					if s.Selected[c.ID] && !group(c) {
						v := num(styleMap(c.Style)[parts[1]], def)
						updateStyle(c, parts[1], fmtNum(math.Max(lo, math.Min(hi, v+d))))
					}
				}
			})
		}
		return true
	}
	if len(parts) == 2 && parts[0] == "toggle" {
		s.change(func() {
			for _, c := range cells(s.page()) {
				if s.Selected[c.ID] && !group(c) {
					if parts[1] == "rounded" {
						sh, _ := drawShape(c)
						if !c.Vertex || (sh != "rect" && sh != "round") {
							continue
						}
					}
					value := "1"
					if styleMap(c.Style)[parts[1]] == "1" {
						value = "0"
					}
					updateStyle(c, parts[1], value)
				}
			}
		})
		return true
	}
	if len(parts) == 2 && parts[0] == "geometry" {
		if c := s.single(); c != nil && c.Vertex && !c.Relative && !group(c) && c.G != nil && !s.ReadOnly && allowGeometry(s.graph(), c, parts[1]) {
			s.Ask = &Ask{Kind: "geometry:" + parts[1], Value: c.G.get(parts[1]), Target: c.ID, Page: s.Page, Rev: s.Version}
		}
		return true
	}
	return false
}
func drawShapeGlyph(p Painter, r Rect, id string, col, fill color.NRGBA) {
	a := Rect{r.X + r.W*.22, r.Y + r.H*.18, r.W * .56, r.H * .52}
	switch id {
	case "container", "verticalContainer", "horizontalContainer", "list":
		p.rect(a, fill)
		p.stroke(rectPts(a), 1, col, true, false)
		st := styleMap(laneDefaultStyle(id))
		if id == "list" {
			for _, f := range []float64{.24, .5, .73} {
				p.line(Pt{a.X, a.Y + a.H*f}, Pt{a.X + a.W, a.Y + a.H*f}, 1, col)
			}
		} else if z := laneDivider(a, st, .28); len(z) > 1 {
			p.stroke(z, 1, col, false, false)
		}
	case "listItem":
		p.centered(a, 10, "List item", col)
	case "text":
		p.centered(a, 13, "Text", col)
	case "actor":
		a = Rect{a.X + a.W*.25, a.Y, a.W * .5, a.H}
		head := actorHead(a)
		p.poly(head, fill)
		p.stroke(head, 1, col, true, false)
		for _, d := range actorDetails(a) {
			p.stroke(d, 1, col, false, false)
		}
	case "flexArrow", "flexArrowBoth":
		pts := flexOutline(flexRectPath(a), styleMap(flexStyle(id)), .4)
		p.poly(pts, fill)
		p.stroke(pts, 1, col, true, false)
	case "connect":
		start, end := Pt{a.X, a.Y + a.H*.8}, Pt{a.X + a.W, a.Y + a.H*.2}
		p.line(start, end, 1.4, col)
		arrow(p, start, end, col)
	default:
		if id == "wedge" {
			a.H *= .67
		}
		pts := shapePts(a, id)
		p.poly(pts, fill)
		p.stroke(pts, 1.3, col, true, false)
		for _, detail := range shapeDetails(a, id) {
			p.stroke(detail, 1, col, false, false)
		}
	}
}
func drawChrome(p Painter, s *Session, w, h float64) {
	realPainter := p
	offset := s.chromeOffset()
	realH := h
	h += offset
	p.oy += int(math.Round(offset * p.scale))
	r := s.canvasRect()
	r.Y += offset
	palette := s.workspaceColors()
	p.chrome = s.ChromeFont
	realPainter.chrome = s.ChromeFont
	uiBG, uiLine, uiDark, activeBG, uiAccent := palette.background, palette.line, palette.text, palette.active, palette.accent
	surface, mutedChrome := palette.surface, palette.muted
	p.rect(Rect{0, 0, w, toolbarH}, uiBG)
	p.rect(Rect{0, 0, w, 31}, surface)
	// Winc owns the filename tab; the first row is the Classic menu bar.
	statusX := 92.
	if mw := s.classicMenuWidth(w); mw > 0 {
		statusX = 4 + mw*6 + 14
	}
	if w > statusX+532+130 {
		if s.Dirty() {
			p.text(statusX, 20, 12, s.tr("Unsaved · Ctrl+S", "未保存 · Ctrl+S"), palette.danger)
		} else {
			p.text(statusX, 20, 12, s.tr("Ctrl+S to save", "Ctrl+S 保存"), mutedChrome)
		}
	}
	p.line(Pt{0, 32}, Pt{w, 32}, 1, uiLine)
	p.line(Pt{0, toolbarH}, Pt{w, toolbarH}, 1, uiLine)
	if r.X > 0 {
		p.rect(Rect{0, toolbarH, r.X, h - toolbarH - footerH}, uiBG)
		p.line(Pt{r.X, toolbarH}, Pt{r.X, h - footerH}, 1, uiLine)
		p.line(Pt{8, 102}, Pt{r.X - 8, 102}, 1, uiLine)
		if len(s.catalog()) == 0 {
			p.text(12, 130, 12, s.tr("No matching shape", "无匹配图形"), mutedChrome)
		}
	}
	if s.rightW() > 0 {
		x := r.X + r.W
		rw := s.rightW()
		p.rect(Rect{x, toolbarH, rw, h - toolbarH - footerH}, uiBG)
		p.line(Pt{x, toolbarH}, Pt{x, h - footerH}, 1, uiLine)
		line := func(y float64, t string) {
			if y < h-footerH-8 {
				p.text(x+12, y, 12, t, uiDark)
				p.line(Pt{x + 12, y + 10}, Pt{w - 12, y + 10}, .7, uiLine)
			}
		}
		if s.PropertyTab == "auto-layout" {
			line(122, s.tr("Local flow / tree layout", "本地流 / 树布局"))
		} else if s.tableSelected() && s.PropertyTab != "layers" && s.PropertyTab != "pages" && s.PropertyTab != "export" {
			line(122, s.tr("Simple editable table", "简单可编辑表格"))
			line(213, s.tr("Rows / columns", "行 / 列"))
			p.centered(Rect{x + 12, 306, rw - 24, 70}, 11, s.tr("Select a cell to edit; Alt-click or select parent to move table.", "选择单元格编辑；Alt 点击或选择父表格后移动整表。"), mutedChrome)
		} else if s.PropertyTab == "pages" {
			line(122, s.tr("Page management", "页面管理"))
			line(286, s.tr("Navigation", "页面导航"))
		} else if s.PropertyTab == "layers" {
			// Layer controls are drawn by the standard button renderer.
		} else if s.PropertyTab == "export" {
			s.ExportScale = p.scale
			drawExportInspector(p, s.exportInspector(w, h), uiDark, mutedChrome, uiLine)
		} else if len(s.Selected) == 0 && s.PropertyTab == "arrange" {
			line(122, s.tr("Arrange", "排列"))
			p.centered(Rect{x + 8, 139, rw - 16, 44}, 12, s.ellipsizeChrome(s.tr("Select shapes to arrange", "请选择要排列的图形"), 12, rw-22), mutedChrome)
		} else if len(s.Selected) == 0 {
			line(122, s.tr("View", "视图"))
			line(263, s.tr("Paper width × height", "纸张宽度 × 高度"))
			line(440, s.tr("Fit view", "适应视图"))
		} else {
			c := s.single()
			st := map[string]string{}
			if c != nil {
				st = styleMap(c.Style)
			}
			switch s.PropertyTab {
			case "text":
				line(122, s.tr("Label", "文字"))
				p.text(x+12, 181, 12, s.tr("Font size", "字号"), uiDark)
				p.centered(Rect{x + 50, 190, rw - 100, 28}, 13, fmtNum(num(st["fontSize"], 12))+" pt", uiDark)
				line(257, s.tr("Font color", "文本颜色"))
				line(375, s.tr("Font style", "字体样式"))
				line(435, s.tr("Horizontal align", "水平对齐"))
				line(495, s.tr("Vertical align", "垂直对齐"))
			case "arrange":
				if len(s.Selected) > 1 {
					line(119, s.tr("Layer order", "层内顺序"))
					line(172, s.tr("Align", "对齐"))
					line(256, s.tr("Distribute", "分布"))
				} else {
					line(119, s.tr("Position and size", "位置和大小"))
					if c != nil && c.Vertex && !c.Relative && !group(c) {
						for i, v := range []string{"X", "Y", s.tr("Width", "宽度"), s.tr("Height", "高度")} {
							p.text(x+12, 145+float64(i)*38, 12, v, uiDark)
						}
					} else {
						p.text(x+12, 151, 12, s.tr("Select one shape", "请选择一个图形"), mutedChrome)
					}
				}
			default:
				line(122, s.tr("Fill", "填充"))
				line(232, s.tr("Line", "线条"))
				p.text(x+12, 333, 12, s.tr("Stroke width", "线宽"), uiDark)
				p.centered(Rect{x + 50, 338, rw - 100, 28}, 13, fmtNum(num(st["strokeWidth"], 1))+" pt", uiDark)
				if c != nil && c.Edge {
					line(427, s.tr("Start arrow", "起点箭头"))
					line(483, s.tr("End arrow", "终点箭头"))
				}
			}
		}
	}
	p.rect(Rect{0, h - footerH, w, footerH}, uiBG)
	p.line(Pt{0, h - footerH}, Pt{w, h - footerH}, 1, uiLine)
	for _, b := range s.buttons(w, realH) {
		b.R.Y += offset
		if strings.HasPrefix(b.ID, "shape:") || strings.HasPrefix(b.ID, "used:") {
			if b.Active || s.Hover == b.ID {
				p.rect(b.R, activeBG)
				p.stroke(rectPts(b.R), .8, uiAccent, true, false)
			}
			fg := uiDark
			if b.Disabled {
				fg = mutedChrome
			}
			if strings.HasPrefix(b.ID, "used:") {
				i, _ := strconv.Atoi(strings.TrimPrefix(b.ID, "used:"))
				a := s.usedStyles()
				if i >= 0 && i < len(a) {
					u := a[i]
					drawUsedGlyph(p, b.R, u)
				}
			} else {
				drawShapeGlyph(p, b.R, strings.TrimPrefix(b.ID, "shape:"), fg, surface)
			}
			label := s.ellipsizeChrome(b.Label, 10, b.R.W-2)
			p.centered(Rect{b.R.X, b.R.Y + b.R.H - 17, b.R.W, 17}, 10, label, fg)
		} else if strings.HasPrefix(b.ID, "set:") {
			a := strings.Split(b.ID, ":")
			v := a[2]
			p.rect(b.R, parseColor(v, white))
			p.stroke(rectPts(b.R), .8, mutedChrome, true, false)
			if v == "none" {
				p.line(Pt{b.R.X + 2, b.R.Y + b.R.H - 2}, Pt{b.R.X + b.R.W - 2, b.R.Y + 2}, 1.5, color.NRGBA{197, 61, 52, 255})
			}
			if c := s.single(); c != nil && styleMap(c.Style)[a[1]] == v {
				p.stroke(rectPts(b.R), 2, uiAccent, true, false)
			}
			if b.Disabled {
				p.stroke(rectPts(b.R), 1, uiLine, true, true)
			}
		} else {
			bg := uiBG
			if b.R.Y < 32 {
				bg = surface
			}
			fg := uiDark
			if b.Active {
				bg = activeBG
				fg = palette.activeText()
			} else if strings.HasPrefix(b.ID, "geometry:") {
				bg = surface
			}
			if s.Hover == b.ID && !b.Disabled {
				bg = activeBG
			}
			if b.Disabled {
				fg = palette.disabled
			}
			p.rect(b.R, bg)
			if b.Active || strings.HasPrefix(b.ID, "geometry:") || strings.HasPrefix(b.ID, "tab:") {
				p.stroke(rectPts(b.R), .7, uiLine, true, false)
			}
			if b.R.Y >= 34 && b.R.Y < toolbarH && toolbarIcon(p, b, fg) {
			} else if strings.HasPrefix(b.ID, "library:") {
				disclosureIcon(p, b.R.X+9, b.R.Y+b.R.H/2, b.Active, fg)
				p.text(b.R.X+18, b.R.Y+b.R.H*.68, 12, s.ellipsizeChrome(b.Label, 12, b.R.W-22), fg)
			} else if b.ID == "menu:zoom" || b.ID == "menu:main" {
				r := b.R
				r.W -= 13
				p.centered(r, 12, s.ellipsizeChrome(b.Label, 12, r.W-2), fg)
				disclosureIcon(p, b.R.X+b.R.W-8, b.R.Y+b.R.H/2, true, fg)
			} else if libraryActionIcon(p, b, fg) {
			} else if strings.HasPrefix(b.ID, "scratch:") && s.Scratch != nil {
				i, _ := strconv.Atoi(strings.TrimPrefix(b.ID, "scratch:"))
				if i >= 0 && i < len(s.Scratch.Entries) {
					icon := s.Scratch.Entries[i].Preview
					if icon == "" {
						icon = "rect"
					}
					drawShapeGlyph(p, Rect{b.R.X, b.R.Y, 34, b.R.H + 8}, icon, fg, surface)
					p.text(b.R.X+34, b.R.Y+b.R.H*.68, 12, s.ellipsizeChrome(b.Label, 12, b.R.W-38), fg)
				}
			} else if strings.HasPrefix(b.ID, "export:") {
				drawExportButtonText(p, s, b, fg)
			} else {
				p.centered(b.R, 12, b.Label, fg)
			}
		}
	}
	// A visible splitter is also the hit zone; Winc 0.4 cannot expose
	// custom OS cursor shapes for a canvas. Highlight the selected edge.
	for _, side := range []struct {
		id      string
		x       float64
		visible bool
	}{
		{"sidebar-left", r.X, r.X > 0}, {"sidebar-right", r.X + r.W, s.rightW() > 0},
	} {
		if !side.visible {
			continue
		}
		c := uiLine
		if s.Hover == side.id || s.DragMode == side.id {
			c = uiAccent
		}
		p.rect(Rect{side.x - 1, toolbarH, 2, h - toolbarH - footerH}, c)
		y := toolbarH + (h-toolbarH-footerH)/2
		for i := -1; i <= 1; i++ {
			p.rect(Rect{side.x - 2, y + float64(i)*6, 4, 3}, c)
		}
	}
	// Status/hints are discreet in canvas, without covering the diagram.
	if s.Message != "" && r.W > 130 {
		t := s.Message
		if len([]rune(t)) > 54 {
			t = string([]rune(t)[:53]) + "…"
		}
		width := math.Min(r.W-20, s.chromeMeasure(t, 11)+20)
		hint := Rect{r.X + 10, r.Y + r.H - 26, width, 20}
		p.rect(hint, uiBG)
		p.centered(hint, 11, t, mutedChrome)
	}
	if s.Popup == "" && s.Hover != "" {
		if help := s.toolbarHelp(s.Hover); help != "" {
			tw := math.Min(w-8, s.chromeMeasure(help, 12)+14)
			tx := limit(s.Pointer.X-tw/2, 4, math.Max(4, w-tw-4))
			rr := Rect{tx, toolbarH + 4, tw, 22}
			p.rect(rr, palette.surface)
			p.stroke(rectPts(rr), 1, uiLine, true, false)
			p.centered(rr, 12, help, uiDark)
		}
	}
	drawClassicPopup(realPainter, s)
}

package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
)

type menuItem struct {
	id, label         string
	disabled, checked bool
}
type menuHeading struct{ id, en, zh string }

var classicMenus = []menuHeading{{"file", "File", "文件"}, {"edit", "Edit", "编辑"}, {"view", "View", "查看"}, {"arrange", "Arrange", "排列"}, {"settings", "Settings", "设置"}, {"help", "Help", "帮助"}}

func (s *Session) chromeOffset() float64 {
	if s.NativeUI || s.NativeDescriptors || !s.ChromeCollapsed {
		return 0
	}
	return 32
}
func (s *Session) toolbarHeight() float64 { return toolbarH - s.chromeOffset() }

func (s *Session) classicReorderable() bool {
	g := s.graph()
	if !s.reorderable(g) {
		return false
	}
	parent := ""
	for id := range s.Selected {
		c := g.cells[id]
		if parent == "" {
			parent = c.Parent
		} else if c.Parent != parent {
			return false
		}
	}
	return true
}
func (s *Session) selectedForChrome(kind string) []*Cell {
	if s.ReadOnly || len(s.Selected) == 0 {
		return nil
	}
	g := s.graph()
	out := make([]*Cell, 0, len(s.Selected))
	for _, c := range g.order {
		if !s.Selected[c.ID] {
			continue
		}
		if !g.editable(c.ID) || group(c) || tablePart(c) {
			return nil
		}
		switch kind {
		case "fill":
			if !fillable(c) {
				return nil
			}
		case "line":
			if !c.Vertex && !c.Edge {
				return nil
			}
		case "arrow", "route":
			if !s.editableEdge(g, c) || flexCell(c) || c.Source != "" && c.Source == c.Target {
				return nil
			}
			st := styleMap(c.Style)
			if st["shape"] != "" || st["curved"] == "1" || st["edgeStyle"] != "" && st["edgeStyle"] != "orthogonalEdgeStyle" || st["elbow"] != "" || st["jettySize"] != "" && st["jettySize"] != "auto" || st["noEdgeStyle"] != "" || st["jumpStyle"] != "" {
				return nil
			}
			if kind == "route" && (!simpleSegmentPoints(c) || len(edgePath(c, g.cells)) < 2) {
				return nil
			}
		case "shadow":
			if !layerCell(g.cells[c.Parent]) || len(g.children[c.ID]) > 0 || !plainShadowShape(c, styleMap(c.Style)) {
				return nil
			}
		}
		out = append(out, c)
	}
	if len(out) != len(s.Selected) {
		return nil
	}
	return out
}
func (s *Session) allChrome(kind, key, value string) bool {
	cs := s.selectedForChrome(kind)
	if len(cs) == 0 {
		return false
	}
	for _, c := range cs {
		if styleValue(c.Style, key) != value {
			return false
		}
	}
	return true
}
func (s *Session) menuItems(name string) []menuItem {
	if s.FrameGraph == nil && s.Doc != nil {
		s.FrameGraph = indexGraph(s.page())
		defer func() { s.FrameGraph = nil }()
	}
	var items []menuItem
	add := func(id, en, zh string, off, checked bool) {
		items = append(items, menuItem{id, s.tr(en, zh), off, checked})
	}
	no := len(s.Selected) == 0
	lock := s.ReadOnly
	switch name {
	case "main":
		for _, m := range classicMenus {
			add("menu:"+m.id, m.en+"  ›", m.zh+"  ›", false, false)
		}
	case "file":
		add("guide:open", "New / Open in Winc", "在 Winc 新建 / 打开", false, false)
		add("guide:save", "Save / Save As in Winc", "在 Winc 保存 / 另存", false, false)
		add("reload", "Reload saved diagram", "重载已保存图纸", s.Dirty(), false)
		add("sourceXML", "Edit diagram XML", "编辑图纸 XML", lock, false)
		add("menu:export", "Export images  ›", "导出图像  ›", false, false)
		add("paperOptions", "Page setup", "页面设置", s.LayoutW < 670, false)
		if s.singleSVG() {
			add("previewSavedSVG", "Preview saved SVG", "预览已保存 SVG", s.Dirty(), false)
		}
	case "export":
		for _, v := range []struct{ id, en, zh string }{{"svg", "SVG (image)", "SVG（图片）"}, {"png", "PNG (image)", "PNG（图片）"}, {"editable-svg", "Editable .drawio.svg", "可编辑 .drawio.svg"}, {"editable-png", "Editable .drawio.png", "可编辑 .drawio.png"}} {
			add("export:"+v.id, v.en, v.zh, false, false)
		}
		add("export:drawing", "Drawing crop", "图形范围", false, !s.ExportPaper && !s.ExportSelection)
		add("export:paper", "Whole paper", "整张纸", false, s.ExportPaper)
		add("export:selection", "Selection crop", "选区范围", no, s.ExportSelection)
		add("export:transparent", "Transparent background", "透明背景", false, s.ExportTransparent)
		add("export:border", "Border width…", "边距…", false, false)
	case "edit":
		add("undo", "Undo", "撤销", lock || len(s.Undo) == 0, false)
		add("redo", "Redo", "重做", lock || len(s.Redo) == 0, false)
		add("cut", "Cut", "剪切", lock || no, false)
		add("copy", "Copy", "复制", no, false)
		add("paste", "Paste", "粘贴", !s.canInsert() || len(s.Clipboard) == 0, false)
		add("delete", "Delete", "删除", lock || no || !s.canDelete(), false)
		add("chrome:selectAll", "Select editable shapes", "选择可编辑对象", false, false)
		add("chrome:clearSelection", "Clear selection", "取消选择", no, false)
		add("label", "Edit label", "编辑文字", lock || s.single() == nil || group(s.single()) || !s.allowTableGeneric("label"), false)
		add("menu:styles", "Selection styles  ›", "选区样式  ›", no, false)
	case "view":
		add("toggleShapes", "Shapes panel", "图形栏", s.LayoutW < 510, !s.HideShapes)
		add("toggleFormat", "Format panel", "属性栏", s.LayoutW < 670, !s.HideFormat)
		add("chrome:fullscreen", "Fullscreen canvas", "全屏画布", false, s.ChromeFullscreen)
		add("chrome:collapse", "Collapse menu bar", "收起菜单栏", false, s.ChromeCollapsed)
		add("toggleLayers", "Layers", "图层", s.LayoutW < 670, false)
		add("pageManage", "Manage pages", "管理页面", s.LayoutW < 670, false)
		add("menu:zoom", "Zoom  ›", "缩放  ›", false, false)
		add("grid", "Grid", "网格", lock, s.Grid)
		add("pageView", "Paper view", "纸张视图", lock, pageVisible(s.page()))
	case "zoom":
		add("fit", "Fit drawing", "适应图形", false, false)
		add("fitPaper", "Fit paper", "适应纸张", false, false)
		for _, v := range []int{25, 50, 75, 100, 125, 150, 200, 300, 400} {
			n := strconv.Itoa(v)
			add("zoom:"+n, n+"%", n+"%", false, math.Abs(s.Zoom-float64(v)/100) < .001)
		}
	case "arrange":
		add("chrome:front", "To front", "置顶", !s.classicReorderable(), false)
		add("chrome:back", "To back", "置底", !s.classicReorderable(), false)
		g := s.graph()
		cs, _ := s.groupable(g)
		add("group", "Group", "组合", len(cs) < 2 || lock, false)
		add("ungroup", "Ungroup", "取消组合", s.ungroupable(g) == nil || lock, false)
		layout := s.layoutCells(g)
		add("arrange:left", "Align left", "左对齐", len(layout) < 2, false)
		add("arrange:center", "Align centers", "水平居中", len(layout) < 2, false)
		add("arrange:right", "Align right", "右对齐", len(layout) < 2, false)
		add("arrange:top", "Align top", "顶端对齐", len(layout) < 2, false)
		add("arrange:middle", "Align middles", "垂直居中", len(layout) < 2, false)
		add("arrange:bottom", "Align bottom", "底端对齐", len(layout) < 2, false)
		add("arrange:horizontal", "Distribute horizontally", "水平分布", len(layout) < 3, false)
		add("arrange:vertical", "Distribute vertically", "垂直分布", len(layout) < 3, false)
		add("arrange:snap", "Snap to grid", "对齐网格", len(layout) == 0, false)
		add("menu:insert", "Insert  ›", "插入  ›", !s.canInsert(), false)
		add("menu:shapes", "Shapes  ›", "图形  ›", !s.canInsert(), false)
		add("menu:table", "Table  ›", "表格  ›", false, false)
		add("freehand:toggle", "Freehand drawing", "自由手绘", !s.canInsert() && s.Tool != "freehand", s.Tool == "freehand")
		add("menu:layout", "Local layout  ›", "本地布局  ›", !s.canLayout("vertical-flow"), false)
	case "insert":
		for _, id := range []string{"rect", "ellipse", "diamond", "connect", "note", "text", "flexArrow", "round"} {
			add("insert:"+id, shapeNames[id][0], shapeNames[id][1], !s.canInsert(), false)
		}
		add("menu:shapes", "More shapes  ›", "更多图形  ›", !s.canInsert(), false)
		add("menu:table", "Table  ›", "表格  ›", !s.canInsert(), false)
		add("freehand:toggle", "Freehand drawing", "自由手绘", !s.canInsert() && s.Tool != "freehand", s.Tool == "freehand")
	case "shapes":
		add("insertSearch", "Search all supported shapes…", "搜索全部已支持图形…", !s.canInsert(), false)
		for _, cat := range libraryCategories[2:] {
			add("menu:shapes:"+cat, cat+"  ›", libraryChinese[cat]+"  ›", !s.canInsert(), false)
		}
	case "table":
		for _, v := range []string{"1x1", "2x2", "3x3", "4x4"} {
			add("table:new:"+v, "Insert "+v+" table", "插入 "+v+" 表格", !s.canInsert(), false)
		}
		add("table:new-custom", "Custom 1–12 × 1–12…", "自定义 1–12 × 1–12…", !s.canInsert(), false)
		add("table:select-parent", "Select whole table", "选择整张表格", tableOwner(s.graph(), s.single()) == nil, false)
		for _, a := range []struct{ id, en, zh string }{{"row-add", "Insert row", "插入行"}, {"row-remove", "Remove row", "删除行"}, {"col-add", "Insert column", "插入列"}, {"col-remove", "Remove column", "删除列"}} {
			add("table:"+a.id, a.en, a.zh, !s.canEditTable(a.id), false)
		}
	case "layout":
		for _, a := range layoutChoices {
			add("layout:"+a.id, a.en, a.zh, !s.canLayout(a.id), false)
		}
	case "settings":
		add("guide:theme", "Theme and scale in Winc Settings", "在 Winc 设置主题与缩放", false, false)
		add("guide:appearance", "Current followed appearance", "当前跟随外观", false, false)
		add("guide:fontStatus", "Current UI font / face", "当前界面字体 / 字重", false, false)
		add("guide:quality", "Raster quality in Winc Settings", "在 Winc 设置画布清晰度", false, false)
		add("grid", "Grid", "网格", lock, s.Grid)
		add("pageView", "Paper view", "纸张视图", lock, pageVisible(s.page()))
		add("pageInput:gridSize", "Grid spacing…", "网格间距…", lock, false)
		add("pageInput:background", "Paper background…", "纸张背景…", lock, false)
	case "help":
		add("guide:keys", "Drawing shortcuts", "绘图快捷键", false, false)
		add("guide:save", "Saving source diagrams", "保存图纸", false, false)
		add("guide:pan", "Pan / Zoom", "平移 / 缩放", false, false)
		add("guide:compat", "Compatibility scope", "兼容范围", false, false)
	case "styles":
		add("menu:fill", "Fill color  ›", "填充颜色  ›", len(s.selectedForChrome("fill")) == 0, false)
		add("menu:line", "Line color  ›", "线条颜色  ›", len(s.selectedForChrome("line")) == 0, false)
		add("chrome:shadow", "Shadow (plain rectangle)", "阴影（普通矩形）", len(s.selectedForChrome("shadow")) == 0, s.allChrome("shadow", "shadow", "1"))
		add("menu:connection", "Connector markers  ›", "连接线箭头  ›", len(s.selectedForChrome("arrow")) == 0, false)
		add("menu:route", "Waypoint routing  ›", "路径点样式  ›", len(s.selectedForChrome("route")) == 0, false)
	case "fill", "line":
		kind, key, pal := name, "fillColor", fills
		if name == "line" {
			key = "strokeColor"
			pal = strokes
		}
		off := len(s.selectedForChrome(kind)) == 0
		for _, v := range pal {
			label := v
			if v == "none" {
				label = s.tr("None", "无")
			}
			add("chrome:color:"+kind+":"+v, label, label, off, s.allChrome(kind, key, v))
		}
		add(key+"Input", "Custom #RRGGBB…", "自定义 #RRGGBB…", off || s.single() == nil, false)
	case "connection":
		off := len(s.selectedForChrome("arrow")) == 0
		add("menu:startArrow", "Start marker  ›", "起点箭头  ›", off, false)
		add("menu:endArrow", "End marker  ›", "终点箭头  ›", off, false)
	case "startArrow", "endArrow":
		off := len(s.selectedForChrome("arrow")) == 0
		for _, v := range []struct{ id, en, zh string }{{"none", "None", "无"}, {"classic", "Classic arrow", "经典箭头"}, {"block", "Block", "实心三角"}, {"open", "Open", "开放箭头"}, {"diamond", "Diamond", "菱形"}, {"oval", "Oval", "圆形"}} {
			add("chrome:marker:"+name+":"+v.id, v.en, v.zh, off, s.allChrome("arrow", name, v.id))
		}
	case "route":
		off := len(s.selectedForChrome("route")) == 0
		add("chrome:route:polyline", "Polyline (keep waypoints)", "折线（保留路径点）", off, s.allChrome("route", "edgeStyle", ""))
		add("chrome:route:orthogonal", "Orthogonal (keep waypoints)", "正交（保留路径点）", off, s.allChrome("route", "edgeStyle", "orthogonalEdgeStyle"))
	default:
		if strings.HasPrefix(name, "shapes:") {
			cat := strings.TrimPrefix(name, "shapes:")
			for _, id := range categoryShapes(cat) {
				add("insert:"+id, shapeNames[id][0], shapeNames[id][1], !s.canInsert(), false)
			}
		}
	}
	return items
}

// Menu placement is anchored by the exact clicked toolbar control. Narrow
// and short panes use a scrollable list rather than drawing outside the tab.
func (s *Session) openClassicMenu(name string) {
	if s.NativeUI || s.NativeDescriptors {
		return
	}
	if s.Popup == name {
		s.Popup = ""
		return
	}
	if s.Popup == "" {
		for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
			if b.ID == "menu:"+name {
				s.PopupX, s.PopupY = b.R.X, b.R.Y+b.R.H
				break
			}
		}
	}
	s.Popup = name
	s.PopupScroll = 0
	s.PopupHover = ""
}
func (s *Session) popupButtons() (Rect, []Button) {
	if s.Popup == "" || s.NativeUI {
		return Rect{}, nil
	}
	items := s.menuItems(s.Popup)
	if len(items) == 0 {
		return Rect{}, nil
	}
	w := math.Min(270, math.Max(1, s.LayoutW-8))
	x := limit(s.PopupX, 4, math.Max(4, s.LayoutW-w-4))
	y := limit(s.PopupY, 0, math.Max(0, s.LayoutH-110))
	rowH := 26.
	if s.ChromeFont != nil {
		rowH = math.Max(rowH, math.Ceil(s.ChromeFont.size*1.35+6))
	}
	maxRows := max(1, int((s.LayoutH-y-8)/rowH))
	scroll := len(items) > maxRows
	rows := maxRows
	if scroll && maxRows >= 3 {
		rows -= 2
	}
	n := min(len(items), rows)
	offset := max(0, min(s.PopupScroll, len(items)-n))
	var out []Button
	appendBtn := func(id, label string, off, active bool) {
		out = append(out, Button{id, label, Rect{x + 2, y + 2 + float64(len(out))*rowH, w - 4, rowH}, active, off})
	}
	if scroll && maxRows >= 3 {
		appendBtn("menuScroll:-1", "▲", offset == 0, false)
	}
	for _, m := range items[offset : offset+n] {
		appendBtn(m.id, m.label, m.disabled, m.checked)
	}
	if scroll && maxRows >= 3 {
		appendBtn("menuScroll:1", "▼", offset+n >= len(items), false)
	}
	return Rect{x, y, w, 4 + rowH*float64(len(out))}, out
}
func (s *Session) popupEvent(e Event, q Pt) bool {
	if s.Popup == "" || s.NativeUI {
		return false
	}
	_, bs := s.popupButtons()
	switch e.Type {
	case "cancel":
		s.Popup = ""
		return true
	case "key":
		if strings.EqualFold(e.Key, "escape") || strings.EqualFold(e.Key, "esc") {
			s.Popup = ""
		} else if strings.EqualFold(e.Key, "up") {
			s.PopupScroll = max(0, s.PopupScroll-1)
		} else if strings.EqualFold(e.Key, "down") {
			s.PopupScroll = min(len(s.menuItems(s.Popup))-1, s.PopupScroll+1)
		}
		return true
	case "wheel":
		if e.Dy < 0 {
			s.PopupScroll = max(0, s.PopupScroll-1)
		} else if e.Dy > 0 {
			s.PopupScroll = min(len(s.menuItems(s.Popup))-1, s.PopupScroll+1)
		}
		return true
	case "move":
		s.Pointer = q
		s.PopupHover = ""
		for _, b := range bs {
			if b.R.contains(q.X, q.Y) {
				s.PopupHover = b.ID
				break
			}
		}
		return true
	case "down":
		if e.Button == "left" {
			for _, b := range bs {
				if b.R.contains(q.X, q.Y) {
					if !b.Disabled {
						if strings.HasPrefix(b.ID, "menuScroll:") {
							n, _ := strconv.Atoi(strings.TrimPrefix(b.ID, "menuScroll:"))
							s.PopupScroll = max(0, s.PopupScroll+n)
							return true
						}
						if strings.HasPrefix(b.ID, "menu:") {
							s.openClassicMenu(strings.TrimPrefix(b.ID, "menu:"))
							return true
						}
						s.Popup = ""
						s.button(b.ID)
					}
					return true
				}
			}
			// Switch top-level menus directly while one is open.
			for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
				if strings.HasPrefix(b.ID, "menu:") && b.R.contains(q.X, q.Y) && !b.Disabled {
					same := s.Popup == strings.TrimPrefix(b.ID, "menu:")
					s.Popup = ""
					if !same {
						s.button(b.ID)
					}
					return true
				}
			}
		}
		s.Popup = ""
		return true
	default:
		return true
	}
}

func (s *Session) chromeAction(id string) bool {
	if strings.HasPrefix(id, "menu:") {
		s.openClassicMenu(strings.TrimPrefix(id, "menu:"))
		return true
	}
	if strings.HasPrefix(id, "zoom:") {
		if n, e := strconv.Atoi(strings.TrimPrefix(id, "zoom:")); e == nil && n >= 25 && n <= 400 {
			r := s.canvasRect()
			s.zoomAt((float64(n)/100)/s.Zoom, r.X+r.W/2, r.Y+r.H/2)
		}
		return true
	}
	if strings.HasPrefix(id, "guide:") {
		switch strings.TrimPrefix(id, "guide:") {
		case "open":
			s.Message = s.tr("Create/open files using Winc's file tree.", "通过 Winc 文件树新建或打开文件。")
		case "save":
			s.Message = s.tr("Use Winc Ctrl+S; use its Save As command.", "使用 Winc Ctrl+S 或宿主的另存为命令。")
		case "fontStatus":
			s.Message = s.FontStatus
			if s.Message == "" {
				s.Message = s.tr("Default system font", "默认系统字体")
			}
		case "appearance":
			s.Message = s.AppearanceStatus
			if s.Message == "" {
				s.Message = s.tr("Default workspace appearance", "默认工作区外观")
			}
		case "theme":
			s.Message = s.tr("Winc Settings > Plugins > Native Diagrams > Workspace colors.", "Winc 设置 > 插件 > Native Diagrams > Workspace colors。")
		case "quality":
			s.Message = s.tr("Plugin Settings: Canvas raster quality.", "插件设置：Canvas raster quality。")
		case "keys":
			s.Message = s.tr("U Undo, X Delete, V Select, H Pan; Winc Ctrl+S.", "U 撤销，X 删除，V 选择，H 平移；Ctrl+S 保存。")
		case "pan":
			s.Message = s.tr("Ctrl+left or middle/right drag pans; Shift+wheel scrolls sideways.", "Ctrl+左键或中键/右键拖动平移；Shift+滚轮横向。")
		case "compat":
			s.Message = s.tr("Basic .drawio; unsupported image export refuses safely.", "支持基础 .drawio；不支持的图像导出会安全拒绝。")
		}
		return true
	}
	if !strings.HasPrefix(id, "chrome:") {
		return false
	}
	switch id {
	case "chrome:fullscreen":
		if !s.ChromeFullscreen {
			s.WasHideShapes, s.WasHideFormat = s.HideShapes, s.HideFormat
			s.HideShapes, s.HideFormat = true, true
			s.ChromeFullscreen = true
		} else {
			s.HideShapes, s.HideFormat = s.WasHideShapes, s.WasHideFormat
			s.ChromeFullscreen = false
		}
		return true
	case "chrome:collapse":
		s.ChromeCollapsed = !s.ChromeCollapsed
		s.Popup = ""
		return true
	case "chrome:front", "chrome:back":
		if s.classicReorderable() {
			s.button("arrange:" + strings.TrimPrefix(id, "chrome:"))
		}
		return true
	case "chrome:selectAll":
		g := s.graph()
		s.Selected = map[string]bool{}
		for _, c := range g.order {
			if g.editable(c.ID) && layerCell(g.cells[c.Parent]) && (c.Vertex || c.Edge) {
				s.Selected[c.ID] = true
			}
		}
		return true
	case "chrome:clearSelection":
		s.Selected = map[string]bool{}
		s.LinkFrom = ""
		return true
	case "chrome:shadow":
		cs := s.selectedForChrome("shadow")
		if len(cs) > 0 {
			val := "1"
			if s.allChrome("shadow", "shadow", "1") {
				val = "0"
			}
			s.change(func() {
				for _, c := range cs {
					updateStyle(c, "shadow", val)
				}
			})
		}
		return true
	}
	parts := strings.Split(id, ":")
	if len(parts) == 4 && parts[1] == "color" {
		kind, val := parts[2], parts[3]
		if (kind == "fill" || kind == "line") && (validHexColor(val) || val == "none") {
			cs := s.selectedForChrome(kind)
			key := "fillColor"
			if kind == "line" {
				key = "strokeColor"
			}
			if len(cs) > 0 {
				s.change(func() {
					for _, c := range cs {
						updateStyle(c, key, val)
					}
				})
			}
		}
		return true
	}
	if len(parts) == 4 && parts[1] == "marker" {
		key, val := parts[2], parts[3]
		cs := s.selectedForChrome("arrow")
		if (key == "startArrow" || key == "endArrow") && supportedMarker(val) && len(cs) > 0 {
			s.change(func() {
				for _, c := range cs {
					updateStyle(c, key, val)
				}
			})
		}
		return true
	}
	if len(parts) == 3 && parts[1] == "route" {
		cs := s.selectedForChrome("route")
		if len(cs) > 0 && (parts[2] == "polyline" || parts[2] == "orthogonal") {
			s.change(func() {
				for _, c := range cs {
					if parts[2] == "orthogonal" {
						updateStyle(c, "edgeStyle", "orthogonalEdgeStyle")
					} else {
						removeChromeStyle(c, "edgeStyle")
					}
				}
			})
		}
		return true
	}
	return true
}
func removeChromeStyle(c *Cell, key string) {
	parts := strings.Split(c.Node.get("style"), ";")
	out := parts[:0]
	for _, v := range parts {
		if !strings.HasPrefix(v, key+"=") {
			out = append(out, v)
		}
	}
	c.Node.set("style", strings.Join(out, ";"))
}

func drawClassicPopup(p Painter, s *Session) {
	box, bs := s.popupButtons()
	if len(bs) == 0 {
		return
	}
	pal := s.workspaceColors()
	p.chrome = s.ChromeFont
	p.rect(Rect{box.X + 3, box.Y + 3, box.W, box.H}, color.NRGBA{0, 0, 0, 60})
	p.rect(box, pal.surface)
	p.stroke(rectPts(box), 1, pal.line, true, false)
	for _, b := range bs {
		fg := pal.text
		if b.Disabled {
			fg = pal.disabled
		} else if b.ID == s.PopupHover || b.Active {
			p.rect(b.R, pal.active)
		}
		if strings.HasPrefix(b.ID, "menuScroll:") && libraryActionIcon(p, b, fg) {
			continue
		}
		label := b.Label
		submenu := strings.HasSuffix(label, "  ›")
		if submenu {
			label = strings.TrimSuffix(label, "  ›")
			disclosureIcon(p, b.R.X+b.R.W-12, b.R.Y+b.R.H/2, false, fg)
		}
		if b.Active {
			p.stroke([]Pt{{b.R.X + 8, b.R.Y + b.R.H/2}, {b.R.X + 11, b.R.Y + b.R.H/2 + 3}, {b.R.X + 17, b.R.Y + b.R.H/2 - 4}}, 1.4, fg, false, false)
		}
		if strings.HasPrefix(b.ID, "chrome:color:") {
			v := strings.Split(b.ID, ":")[3]
			sx := b.R.X + 9
			if b.Active {
				sx += 14
			}
			sw := Rect{sx, b.R.Y + 5, 16, 16}
			p.rect(sw, parseColor(v, white))
			p.stroke(rectPts(sw), 1, pal.line, true, false)
			if v == "none" {
				p.line(Pt{sw.X, sw.Y + sw.H}, Pt{sw.X + sw.W, sw.Y}, 1.3, pal.danger)
			}
		}
		x := b.R.X + 9
		if b.Active {
			x += 14
		}
		if strings.HasPrefix(b.ID, "chrome:color:") {
			x += 21
		}
		available := b.R.W - (x - b.R.X) - 6
		if submenu {
			available -= 16
		}
		for len([]rune(label)) > 2 && s.chromeMeasure(label, 12) > available {
			label = string([]rune(label)[:len([]rune(label))-1])
		}
		p.text(x, b.R.Y+b.R.H*.69, 12, s.ellipsizeChrome(label, 12, available), fg)
	}
}

// Original simple line icons, not any copied upstream assets.
func toolbarIcon(p Painter, b Button, fg color.NRGBA) bool {
	x, y := b.R.X+b.R.W/2, b.R.Y+b.R.H/2
	l := func(a, b, c, d float64) { p.line(Pt{x + a, y + b}, Pt{x + c, y + d}, 1.5, fg) }
	box := func(a, b, w, h float64) { p.stroke(rectPts(Rect{x + a, y + b, w, h}), 1.3, fg, true, false) }
	switch b.ID {
	case "toggleShapes", "toggleFormat":
		box(-7, -6, 14, 12)
		if b.ID == "toggleShapes" {
			l(-3, -6, -3, 6)
		} else {
			l(3, -6, 3, 6)
		}
	case "zoom-", "zoom+":
		p.stroke(shapePts(Rect{x - 7, y - 7, 10, 10}, "ellipse"), 1.3, fg, true, false)
		l(1, 1, 7, 7)
		l(-5, -2, 1, -2)
		if b.ID == "zoom+" {
			l(-2, -5, -2, 1)
		}
	case "undo", "redo":
		dir := 1.
		if b.ID == "redo" {
			dir = -1
		}
		l(-5*dir, 4, 4*dir, 4)
		l(4*dir, 4, 6*dir, 1)
		l(6*dir, 1, 4*dir, -2)
		l(4*dir, -2, -6*dir, -2)
		l(-6*dir, -2, -2*dir, -6)
		l(-6*dir, -2, -2*dir, 2)
	case "copy":
		box(-6, -7, 8, 10)
		box(-1, -2, 8, 10)
	case "paste":
		box(-5, -5, 10, 12)
		box(-3, -8, 6, 4)
	case "select":
		p.stroke([]Pt{{x - 5, y - 7}, {x + 6, y + 3}, {x + 1, y + 3}, {x - 1, y + 7}, {x - 5, y - 7}}, 1.3, fg, false, false)
	case "hand":
		p.stroke([]Pt{{x - 5, y + 2}, {x - 6, y - 2}, {x - 4, y - 4}, {x - 2, y - 1}, {x - 2, y - 7}, {x + 1, y - 7}, {x + 1, y - 2}, {x + 4, y - 4}, {x + 6, y - 2}, {x + 5, y + 5}, {x + 2, y + 7}, {x - 2, y + 7}, {x - 5, y + 2}}, 1.2, fg, false, false)
	case "connect":
		box(-7, -4, 4, 8)
		box(3, -4, 4, 8)
		l(-3, 0, 3, 0)
	case "grid":
		box(-6, -6, 12, 12)
		l(-2, -6, -2, 6)
		l(2, -6, 2, 6)
		l(-6, -2, 6, -2)
		l(-6, 2, 6, 2)
	case "reload":
		p.stroke(shapePts(Rect{x - 6, y - 6, 12, 12}, "ellipse"), 1.3, fg, true, false)
		l(5, -5, 7, -1)
		l(7, -1, 2, -1)
	case "delete":
		box(-5, -3, 10, 10)
		l(-7, -5, 7, -5)
		l(-2, -7, 2, -7)
		l(-2, -1, -2, 4)
		l(2, -1, 2, 4)
	case "chrome:front", "chrome:back":
		if b.ID == "chrome:front" {
			box(-7, -7, 10, 10)
			p.rect(Rect{x - 2, y - 2, 9, 9}, fg)
		} else {
			p.rect(Rect{x - 7, y - 7, 9, 9}, fg)
			box(-2, -2, 9, 9)
		}
	case "menu:fill":
		p.stroke([]Pt{{x - 7, y}, {x - 1, y - 6}, {x + 5, y}, {x - 1, y + 6}}, 1.3, fg, true, false)
		l(-7, 7, 7, 7)
	case "menu:line":
		l(-6, 4, 5, -7)
		l(-5, 6, 7, 6)
		l(3, -7, 7, -3)
	case "chrome:shadow":
		p.rect(Rect{x - 2, y - 2, 10, 10}, color.NRGBA{fg.R, fg.G, fg.B, 100})
		box(-6, -6, 10, 10)
	case "menu:connection":
		l(-7, 0, 7, 0)
		l(3, -4, 7, 0)
		l(3, 4, 7, 0)
	case "menu:route":
		l(-7, 5, -2, 5)
		l(-2, 5, -2, -5)
		l(-2, -5, 7, -5)
		box(-8, 4, 2, 2)
		box(6, -6, 2, 2)
	case "menu:insert":
		l(-7, 0, 7, 0)
		l(0, -7, 0, 7)
	case "menu:shapes":
		box(-7, -7, 9, 9)
		p.stroke(shapePts(Rect{x - 1, y - 1, 9, 9}, "ellipse"), 1.3, fg, true, false)
	case "menu:table":
		box(-7, -6, 14, 12)
		l(-7, -2, 7, -2)
		l(-7, 2, 7, 2)
		l(-2, -6, -2, 6)
		l(2, -6, 2, 6)
	case "freehand:toggle":
		p.stroke([]Pt{{x - 7, y + 4}, {x - 3, y - 4}, {x, y + 1}, {x + 4, y - 6}, {x + 7, y + 1}}, 1.5, fg, false, false)
		l(-7, 6, -4, 6)
	case "menu:layout":
		box(-3, -7, 6, 5)
		box(-8, 3, 6, 5)
		box(2, 3, 6, 5)
		l(0, -2, 0, 0)
		l(-5, 0, 5, 0)
		l(-5, 0, -5, 3)
		l(5, 0, 5, 3)
	case "chrome:fullscreen":
		for _, q := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} {
			l(q[0]*7, q[1]*7, q[0]*7, q[1]*3)
			l(q[0]*7, q[1]*7, q[0]*3, q[1]*7)
		}
	case "chrome:collapse":
		if b.Active {
			l(-5, -3, 0, 2)
			l(0, 2, 5, -3)
		} else {
			l(-5, 2, 0, -3)
			l(0, -3, 5, 2)
		}
	default:
		return false
	}
	return true
}
func (s *Session) toolbarHelp(id string) string {
	switch id {
	case "menu:zoom":
		return s.tr("Zoom presets", "缩放比例")
	case "chrome:front":
		return s.tr("To front", "置顶")
	case "chrome:back":
		return s.tr("To back", "置底")
	case "menu:fill":
		return s.tr("Fill color", "填充颜色")
	case "menu:line":
		return s.tr("Line color", "线条颜色")
	case "chrome:shadow":
		return s.tr("Shadow (plain rectangles)", "阴影（普通矩形）")
	case "menu:connection":
		return s.tr("Connection markers", "连接线箭头")
	case "menu:route":
		return s.tr("Waypoint routing", "路径点样式")
	case "menu:insert":
		return s.tr("Insert local shape", "插入本地图形")
	case "menu:shapes":
		return s.tr("Supported shape libraries", "已支持图形库")
	case "menu:table":
		return s.tr("Insert or edit table", "插入或编辑表格")
	case "freehand:toggle":
		return s.tr("Freehand drawing", "自由手绘")
	case "menu:layout":
		return s.tr("Local flow/tree layout", "本地流 / 树布局")
	case "chrome:fullscreen":
		return s.tr("Fullscreen canvas", "全屏画布")
	case "chrome:collapse":
		return s.tr("Collapse / expand menu bar", "收起 / 展开菜单栏")
	case "toggleShapes":
		return s.tr("Toggle shape library", "切换图形栏")
	case "toggleFormat":
		return s.tr("Toggle properties", "切换属性栏")
	case "delete":
		return s.tr("Delete selection", "删除选区")
	case "undo":
		return s.tr("Undo", "撤销")
	case "redo":
		return s.tr("Redo", "重做")
	case "copy":
		return s.tr("Copy", "复制")
	case "paste":
		return s.tr("Paste", "粘贴")
	case "select":
		return s.tr("Select", "选择")
	case "hand":
		return s.tr("Pan", "平移")
	case "connect":
		return s.tr("Connector tool", "连接线")
	case "grid":
		return s.tr("Grid", "网格")
	case "reload":
		return s.tr("Reload saved diagram", "重载已保存图纸")
	case "zoom-", "zoom+":
		return fmt.Sprintf("%s %.0f%%", s.tr("Zoom", "缩放"), s.Zoom*100)
	}
	if strings.HasPrefix(id, "shape:") {
		return s.shapeLabel(strings.TrimPrefix(id, "shape:"))
	}
	return ""
}

func (s *Session) classicMenuWidth(w float64) float64 {
	if w < 900 {
		return 0
	}
	item := 58.
	for _, m := range classicMenus {
		item = math.Max(item, math.Ceil(s.chromeMeasure(s.tr(m.en, m.zh), 12)+10))
	}
	available := w - 421
	if w >= 1000 && s.singleSVG() {
		available = w - 532
	}
	if 4+6*item > available {
		return 0
	}
	return item
}
func (s *Session) ellipsizeChrome(label string, size int, width float64) string {
	if s.chromeMeasure(label, size) <= width {
		return label
	}
	rs := []rune(label)
	for len(rs) > 0 && s.chromeMeasure(string(rs)+"…", size) > width {
		rs = rs[:len(rs)-1]
	}
	return string(rs) + "…"
}

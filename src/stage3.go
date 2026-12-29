package main

import (
	"strconv"
	"strings"
)

type layoutChoice struct{ id, en, zh string }

var layoutChoices = []layoutChoice{{"vertical-flow", "Vertical flow", "纵向流布局"}, {"horizontal-flow", "Horizontal flow", "横向流布局"}, {"vertical-tree", "Vertical tree", "纵向树布局"}, {"horizontal-tree", "Horizontal tree", "横向树布局"}}

func (s *Session) stage3Action(id string) bool {
	switch {
	case strings.HasPrefix(id, "insert:"):
		sh := strings.TrimPrefix(id, "insert:")
		if !s.canInsert() || !libraryShapeID(sh) {
			return true
		}
		if sh == "connect" {
			s.button("connect")
			return true
		}
		r := s.canvasRect()
		s.placePalette(sh, s.world(Pt{r.X + r.W/2, r.Y + r.H/2}), true)
		return true
	case id == "insertSearch":
		s.HideShapes = false
		if s.NativeUI {
			s.HideFormat = true
		}
		s.Ask = &Ask{Kind: "shapeSearch", Value: s.ShapeSearch, Page: s.Page, Rev: s.Version}
		return true
	case id == "table:new-custom":
		if s.canInsert() {
			s.Ask = &Ask{Kind: "tableSize", Value: "3 x 3", Page: s.Page, Rev: s.Version}
		}
		return true
	case strings.HasPrefix(id, "table:new:"):
		raw := strings.TrimPrefix(id, "table:new:")
		s.insertTableSize(raw)
		return true
	case id == "table:select-parent":
		g := s.graph()
		if owner := tableOwner(g, s.single()); owner != nil && g.editable(owner.ID) {
			s.Selected = map[string]bool{owner.ID: true}
			s.Tool = "select"
		}
		return true
	case strings.HasPrefix(id, "table:"):
		return s.tableAction(id)
	case id == "freehand:toggle":
		if s.Tool == "freehand" {
			s.Tool = "select"
			s.FreehandPoints = nil
			s.DragMode = ""
			s.Message = s.tr("Drawing stopped", "停止手绘")
		} else if s.canInsert() {
			s.Tool = "freehand"
			s.NativeArmed = ""
			s.LinkFrom = ""
			s.Selected = map[string]bool{}
			s.Message = s.tr("Draw by dragging; repeat for new strokes. Toggle or Esc to stop.", "按住拖动手绘；可继续绘制。再次点击或 Esc 停止。")
		}
		return true
	case id == "layout:show":
		s.PropertyTab = "auto-layout"
		s.HideFormat = false
		if s.NativeUI {
			s.HideShapes = true
		}
		return true
	case strings.HasPrefix(id, "layout:"):
		kind := strings.TrimPrefix(id, "layout:")
		for _, a := range layoutChoices {
			if kind == a.id {
				if e := s.autoLayout(kind); e != nil {
					s.Message = e.Error()
				}
				return true
			}
		}
		return true
	}
	return false
}
func parseTableSize(raw string) (int, int, bool) {
	a := strings.FieldsFunc(strings.TrimSpace(raw), func(r rune) bool {
		return r == 'x' || r == 'X' || r == '×' || r == ',' || r == '，' || r == ' ' || r == '\t'
	})
	if len(a) != 2 {
		return 0, 0, false
	}
	rows, e := strconv.Atoi(a[0])
	cols, f := strconv.Atoi(a[1])
	return rows, cols, e == nil && f == nil && rows >= 1 && rows <= 12 && cols >= 1 && cols <= 12
}
func (s *Session) insertTableSize(raw string) {
	rows, cols, ok := parseTableSize(raw)
	if !ok {
		s.Message = s.tr("Enter rows × columns, both 1–12 (for example 3 x 4)", "请输入行 × 列，均为1–12（例如 3 x 4）")
		return
	}
	r := s.canvasRect()
	if !s.addTable(rows, cols, s.world(Pt{r.X + r.W/2, r.Y + r.H/2})) {
		if s.Message == "" {
			s.Message = s.tr("Cannot insert table in current layer", "当前图层无法插入表格")
		}
	} else {
		s.Tool = "select"
	}
}
func (s *Session) tableSelected() bool {
	if s.Doc == nil {
		return false
	}
	g := s.graph()
	for id := range s.Selected {
		if tablePart(g.cells[id]) {
			return true
		}
	}
	return false
}
func (s *Session) safeTableMoveSelection() bool {
	if !s.tableSelected() {
		return true
	}
	g := s.graph()
	c := g.cells[s.only()]
	return tableParent(c) && tableMoveAllowed(g, c)
}
func (s *Session) allowTableGeneric(id string) bool {
	if !s.tableSelected() {
		return true
	}
	if id == "delete" {
		return s.tableWholeDeleteAllowed(s.single())
	}
	if id == "label" {
		return tableEditLabelAllowed(s.graph(), s.single())
	}
	// Allow-list global controls; unknown or generic geometry/property actions
	// fail closed when a table or its children are selected.
	if libraryShapeID(id) {
		return true
	}
	for _, prefix := range []string{"shape:", "menu:", "guide:", "layer:", "page:", "pageInput:", "paper:", "export:", "scratch:", "scratchRename:", "scratchDelete:", "scratchUp:", "scratchDown:", "used:", "library:", "tab:", "zoom:"} {
		if strings.HasPrefix(id, prefix) {
			return true
		}
	}
	switch id {
	case "select", "hand", "connect", "undo", "redo", "paste", "fit", "fitPaper", "zoom-", "zoom+", "grid", "pageView", "prev", "next", "addPage", "renamePage", "pageDelete", "pageDuplicate", "pageEarlier", "pageLater", "pageGoto", "pageManage", "paperOptions", "openExport", "toggleLayers", "toggleShapes", "toggleFormat", "reload", "previewSavedSVG", "sourceXML", "shapeSearch", "shapeClear", "shapeUp", "shapeDown", "scratchEdit", "scratchAdd", "chrome:selectAll", "chrome:clearSelection", "chrome:fullscreen", "chrome:collapse":
		return true
	}
	return false
}

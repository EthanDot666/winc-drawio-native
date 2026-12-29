package main

import (
	"bytes"
	"crypto/sha256"
	"math"
	"strings"
)

const toolbarH = 66.
const footerH = 32.

type Event struct {
	Type, Button, Key    string
	Clicks               int
	X, Y, Dx, Dy, Factor float64
	Modifiers, Buttons   []string
}
type Button struct {
	ID, Label        string
	R                Rect
	Active, Disabled bool
}
type Ask struct {
	Kind, Value, Target string
	Page, Rev           int
}
type Snapshot struct {
	Bytes []byte
	Page  int
}
type Session struct {
	FreehandPoints                    []Pt
	LibraryRevision                   uint64
	LibraryOpen                       map[string]bool
	Scratch                           *scratchStore
	ScratchEdit, ScratchChanged       bool
	LibraryDragKey                    string
	ExportScroll, ExportScale         float64
	UsedStyles                        []usedStyle
	UsedStylesValid                   bool
	UsedStylesSkipped                 int
	UsedStylesPage, UsedStylesVersion int

	FontStatus                                                      string
	AppearanceStatus                                                string
	FollowPalette                                                   *chromePalette
	ChromeFont                                                      *chromeTypography
	Popup, PopupHover                                               string
	PopupX, PopupY                                                  float64
	PopupScroll                                                     int
	ChromeCollapsed, ChromeFullscreen, WasHideShapes, WasHideFormat bool

	InlinePreview, PreviewRequested                   bool
	LeftWidth, RightWidth                             float64
	SidebarStartX, SidebarStartWidth, SidebarOriginal float64
	WorkspaceTheme                                    string
	NativeUI, NativeDescriptors                       bool
	NativeArmed                                       string
	PageW, PageH                                      float64
	NativeSections                                    map[string][]byte
	NativeActions                                     map[string]string
	NativeStamp, NativeLayoutKey                      string
	NativeReady                                       bool
	Preview                                           bool
	Quality                                           string
	EqualSpacing                                      bool
	ExportPaper, ExportTransparent                    bool
	ExportSelection                                   bool
	ExportBorder                                      int
	ShapeSearch                                       string
	ShapeScroll                                       int
	Tab                                               int64
	Path                                              string
	Remote                                            any
	Doc                                               *Diagram
	Page                                              int
	Version                                           int
	Saved                                             []byte
	Message                                           string
	Selected                                          map[string]bool
	Undo, Redo                                        []Snapshot
	HistoryBytes                                      int
	SavedHash                                         [32]byte
	CurrentHash                                       [32]byte
	ReadOnly                                          bool
	Chinese                                           bool
	Zoom, PanX, PanY, LayoutW, LayoutH                float64
	Grid                                              bool
	Tool                                              string
	DragMode                                          string
	Start, End, Last                                  Pt
	Before                                            []byte
	BeforePage                                        int
	StartRects                                        map[string]Rect
	LinkFrom                                          string
	Ask                                               *Ask
	Pending                                           map[int64][]byte
	Clipboard                                         []*Node
	ClipboardPasteCount                               int
	ClipboardWasCut                                   bool
	ClipboardSerial                                   uint64
	StartEdgePoints                                   map[string][]Pt
	InitialView                                       bool
	HideShapes, HideFormat                            bool
	PropertyTab, Hover, PaletteDrag                   string
	Layer                                             string
	LayerScroll                                       int
	FrameGraph                                        *graphIndex
	Pointer                                           Pt
	HoverCell, ResizeSide, WaypointEdge               string
	WaypointIndex                                     int
	EndpointEnd                                       string
	SegmentIndex                                      int
	SegmentPath                                       []Pt
	LinkPort                                          Pt
	PaletteStart                                      Pt
	AdjustID, AdjustHandle                            string
	AdjustStart                                       Pt
	ListRowID, ListResizeKey                          string
	ListStartRect                                     Rect
}

func newSession(tab int64, path string, remote any) *Session {
	return &Session{ExportBorder: 24, Tab: tab, Path: path, Remote: remote, Zoom: 1, Grid: true, Tool: "select", PropertyTab: "style", Selected: map[string]bool{}, Pending: map[int64][]byte{}, Message: "Loading diagram…"}
}
func (s *Session) load(data []byte) error {
	data, e := extractModel(data)
	if e != nil {
		return e
	}
	d, e := loadDiagram(data)
	if e != nil {
		return e
	}
	return s.installDoc(d)
}
func (s *Session) installDoc(d *Diagram) error {
	// Parse and serialize first: failed reloads must leave the old tab intact.
	b, e := d.marshal()
	if e != nil {
		return e
	}
	s.Doc = d
	s.FreehandPoints = nil
	s.UsedStylesValid = false
	s.UsedStyles = nil
	s.NativeArmed = ""
	s.Page = 0
	s.Layer = ""
	s.LayerScroll = 0
	s.syncPageGrid()
	s.Selected = map[string]bool{}
	s.Undo = nil
	s.Redo = nil
	s.HistoryBytes = 0
	s.Clipboard = nil
	s.ClipboardPasteCount = 0
	s.ClipboardWasCut = false
	s.Saved = append([]byte(nil), b...)
	s.SavedHash = sha256.Sum256(b)
	s.CurrentHash = s.SavedHash
	s.ReadOnly = d.Root.get("locked") == "true" || d.Root.get("locked") == "1"
	s.Message = ""
	if s.singleSVG() && len(d.Pages) > 1 {
		s.Message = s.tr("Legacy multi-page SVG: Save As .drawio or explicitly remove pages before saving SVG", "旧版多页 SVG：请另存为 .drawio，或明确删除页面后再保存 SVG")
	}
	s.InitialView = false
	return nil
}
func (s *Session) page() *Page { return s.Doc.Pages[max(0, min(s.Page, len(s.Doc.Pages)-1))] }
func (s *Session) data() []byte {
	if s.Doc == nil {
		return nil
	}
	b, e := s.Doc.marshal()
	if e != nil {
		s.Message = e.Error()
		return nil
	}
	return b
}
func (s *Session) Dirty() bool    { return s.CurrentHash != s.SavedHash }
func (s *Session) screen(q Pt) Pt { return Pt{q.X*s.Zoom + s.PanX, q.Y*s.Zoom + s.PanY} }
func (s *Session) world(q Pt) Pt  { return Pt{(q.X - s.PanX) / s.Zoom, (q.Y - s.PanY) / s.Zoom} }
func (s *Session) screenRect(r Rect) Rect {
	return Rect{r.X*s.Zoom + s.PanX, r.Y*s.Zoom + s.PanY, r.W * s.Zoom, r.H * s.Zoom}
}
func (s *Session) initView() {
	if s.InitialView {
		return
	}
	s.fit()
	s.InitialView = true
}
func (s *Session) fit() {
	g := s.graph()
	cs := g.order
	m := g.cells
	minx, miny, maxx, maxy := 0., 0., 600., 360.
	first := true
	for _, c := range cs {
		if (!c.Vertex && !flexCell(c)) || !g.visible[c.ID] {
			continue
		}
		r := absRect(c, m)
		if flexCell(c) {
			a := edgePath(c, m)
			if len(a) < 2 {
				continue
			}
			if p := flexOutline(a, styleMap(c.Style), 1); p != nil {
				a = p
			}
			r = polyBounds(a)
		}
		if styleValue(c.Style, "shape") == "wedgeCallout" {
			a, _ := transformedShape(r, "wedge", styleMap(c.Style))
			r = polyBounds(a)
		}
		if first {
			minx, miny, maxx, maxy = r.X, r.Y, r.X+r.W, r.Y+r.H
			first = false
		} else {
			minx = math.Min(minx, r.X)
			miny = math.Min(miny, r.Y)
			maxx = math.Max(maxx, r.X+r.W)
			maxy = math.Max(maxy, r.Y+r.H)
		}
	}
	c := s.canvasRect()
	availW := math.Max(50, c.W-64)
	availH := math.Max(50, c.H-60)
	s.Zoom = math.Max(.1, math.Min(1.25, math.Min(availW/math.Max(100, maxx-minx), availH/math.Max(100, maxy-miny))))
	s.PanX = c.X + (c.W-(maxx-minx)*s.Zoom)/2 - minx*s.Zoom
	s.PanY = c.Y + (c.H-(maxy-miny)*s.Zoom)/2 - miny*s.Zoom

}
func (s *Session) zoomAt(f, x, y float64) {
	if f <= 0 || math.IsNaN(f) || math.IsInf(f, 0) {
		return
	}
	q := s.world(Pt{x, y})
	s.Zoom = math.Max(.000001, math.Min(5, s.Zoom*f))
	s.PanX = x - q.X*s.Zoom
	s.PanY = y - q.Y*s.Zoom
}
func (s *Session) push(before []byte, page int) {
	if len(before) == 0 {
		return
	}
	after := s.data()
	if after == nil || bytes.Equal(before, after) {
		return
	}
	s.Undo = append(s.Undo, Snapshot{before, page})
	s.HistoryBytes += len(before)
	for _, r := range s.Redo {
		s.HistoryBytes -= len(r.Bytes)
	}
	s.Redo = nil
	for len(s.Undo) > 50 || s.HistoryBytes > maxHistory {
		if len(s.Undo) == 0 {
			break
		}
		s.HistoryBytes -= len(s.Undo[0].Bytes)
		s.Undo = s.Undo[1:]
	}
	s.CurrentHash = sha256.Sum256(after)
	s.Version++
	s.Message = ""
}
func (s *Session) change(f func()) {
	if s.ReadOnly {
		s.Message = "Diagram is locked"
		return
	}
	b := s.data()
	page := s.Page
	f()
	s.sanitizeSelection()
	s.push(b, page)
}
func (s *Session) history(redo bool) {
	src, dst := &s.Undo, &s.Redo
	if redo {
		src, dst = dst, src
	}
	if len(*src) == 0 {
		return
	}
	last := (*src)[len(*src)-1]
	current := s.data()
	d, e := loadDiagram(last.Bytes)
	if e != nil {
		s.Message = e.Error()
		return
	}
	*src = (*src)[:len(*src)-1]
	*dst = append(*dst, Snapshot{current, s.Page})
	s.HistoryBytes += len(current) - len(last.Bytes)
	s.Doc = d
	s.NativeArmed = ""
	oldPage := s.Page
	s.Page = min(last.Page, len(d.Pages)-1)
	s.syncPageGrid()
	if oldPage != s.Page {
		s.fit()
	}
	s.Layer = ""
	s.LayerScroll = 0
	s.HoverCell = ""
	s.LinkFrom = ""
	s.Selected = map[string]bool{}
	s.CurrentHash = sha256.Sum256(last.Bytes)
	s.Version++
	s.Message = ""
}
func mods(e Event, k string) bool {
	for _, v := range e.Modifiers {
		if v == k {
			return true
		}
	}
	return false
}
func (s *Session) hit(x, y float64) string {
	q := s.world(Pt{x, y})
	g := s.graph()
	for i := len(g.order) - 1; i >= 0; i-- {
		c := g.order[i]
		if !g.editable(c.ID) {
			continue
		}
		if c.Vertex && (freehandCell(c) && freehandHit(c, absRect(c, g.cells), q, 6/s.Zoom) || !freehandCell(c) && shapeHit(c, absRect(c, g.cells), q)) {
			if tableCell(c) || tableRow(c) {
				if owner := tableOwner(g, c); owner != nil {
					r := absRect(owner, g.cells)
					if math.Min(math.Min(math.Abs(q.X-r.X), math.Abs(q.X-r.X-r.W)), math.Min(math.Abs(q.Y-r.Y), math.Abs(q.Y-r.Y-r.H))) <= 3/s.Zoom {
						return owner.ID
					}
				}
			}
			return c.ID
		}
		if c.Edge {
			a := edgePath(c, g.cells)
			if flexCell(c) && insidePoly(q, flexOutline(a, styleMap(c.Style), 1)) {
				return c.ID
			}
			for j := 1; j < len(a); j++ {
				if distance(q, a[j-1], a[j]) < 6/s.Zoom {
					return c.ID
				}
			}
		}
	}
	return ""
}
func distance(q, a, b Pt) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	t := 0.
	if dx != 0 || dy != 0 {
		t = math.Max(0, math.Min(1, ((q.X-a.X)*dx+(q.Y-a.Y)*dy)/(dx*dx+dy*dy)))
	}
	return math.Hypot(q.X-a.X-t*dx, q.Y-a.Y-t*dy)
}
func (s *Session) only() string {
	if len(s.Selected) != 1 {
		return ""
	}
	for id := range s.Selected {
		return id
	}
	return ""
}
func (s *Session) dragRect() Rect {
	return Rect{math.Min(s.Start.X, s.End.X), math.Min(s.Start.Y, s.End.Y), math.Abs(s.Start.X - s.End.X), math.Abs(s.Start.Y - s.End.Y)}
}
func (s *Session) textAsk() {
	if c := cellMap(s.page())[s.only()]; c != nil && !group(c) && !s.ReadOnly && s.graph().editable(c.ID) && (!tablePart(c) || tableEditLabelAllowed(s.graph(), c)) {
		kind := "label"
		if styleMap(c.Style)["html"] == "1" && strings.ContainsAny(c.Value, "<&") {
			kind = "markup"
		}
		s.Ask = &Ask{Kind: kind, Value: c.Value, Target: c.ID, Page: s.Page, Rev: s.Version}
	}
}
func (s *Session) button(id string) {
	s.sanitizeSelection()
	if s.stage3Action(id) {
		return
	}
	if !s.allowTableGeneric(id) {
		s.Message = s.tr("Use table controls for the selected table or cell", "请使用表格专用控件编辑所选表格或单元格")
		return
	}
	if libraryShapeID(id) && id != "connect" {
		if s.canInsert() {
			s.Tool = id
			s.LinkFrom = ""
			s.Message = ""
		}
		return
	}
	if s.chromeAction(id) || s.exportAction(id) || s.foldAction(id) || s.pageManagement(id) || s.pageAction(id) || s.layerAction(id) || s.groupAction(id) || s.arrangeAction(id) || s.transformAction(id) || s.uiAction(id) {
		return
	}
	switch id {
	case "select", "hand", "rect", "round", "ellipse", "diamond", "note", "text", "triangle", "hexagon", "connect", "parallelogram", "cylinder", "document", "trapezoid", "cloud", "cube", "storage", "process", "step", "tape", "card", "callout", "wedge", "actor", "dataStorage":
		if id != "select" && id != "hand" && !s.canInsert() {
			return
		}
		s.Tool = id
		s.LinkFrom = ""
		s.Message = ""
		if id == "connect" {
			s.Message = "Select source shape, then target shape"
		}
		return
	case "undo":
		if !s.ReadOnly {
			s.history(false)
		}
	case "redo":
		if !s.ReadOnly {
			s.history(true)
		}
	case "delete":
		if len(s.Selected) > 0 {
			g := s.graph()
			if c := g.cells[s.only()]; listRow(g, c) {
				if s.listRowDeleteAllowed(g, c) {
					s.change(func() {
						if s.deleteListRow(c.ID) {
							s.Selected = map[string]bool{}
						}
					})
				} else {
					s.Message = s.tr("List row is linked or layout is unsupported", "列表行有关联或布局不支持删除")
				}
				return
			}
			if s.canDelete() {
				s.change(func() { s.page().remove(s.Selected); s.Selected = map[string]bool{} })
			} else {
				s.Message = s.tr("Selection has locked attachments", "所选图形存在锁定的关联对象")
			}
		}
	case "label":
		s.textAsk()
	case "copy":
		s.copyCells()
	case "cut":
		s.cutCells()
	case "paste":
		s.pasteCells()
	case "fill", "stroke":
		if len(s.Selected) > 0 {
			key := id + "Color"
			s.change(func() {
				for _, c := range cells(s.page()) {
					if !s.Selected[c.ID] || group(c) {
						continue
					}
					palette := []string{"#dae8fc", "#d5e8d4", "#fff2cc", "#f8cecc", "#e1d5e7", "#ffffff", "none"}
					if id == "stroke" {
						palette = []string{"#6c8ebf", "#82b366", "#d6b656", "#b85450", "#9673a6", "#000000", "none"}
					}
					old := styleMap(c.Style)[key]
					i := -1
					for k, v := range palette {
						if old == v {
							i = k
						}
					}
					updateStyle(c, key, palette[(i+1)%len(palette)])
				}
			})
		}
	case "fit":
		s.fit()
	case "zoom-":
		r := s.canvasRect()
		s.zoomAt(1/1.25, r.X+r.W/2, r.Y+r.H/2)
	case "zoom+":
		r := s.canvasRect()
		s.zoomAt(1.25, r.X+r.W/2, r.Y+r.H/2)
	case "grid":
		s.change(func() {
			v := "1"
			if s.Grid {
				v = "0"
			}
			s.page().Model.set("grid", v)
			s.syncPageGrid()
		})
	case "prev", "next":
		if id == "prev" {
			s.Page = max(0, s.Page-1)
		} else {
			s.Page = min(len(s.Doc.Pages)-1, s.Page+1)
		}
		s.syncPageGrid()
		s.Selected = map[string]bool{}
		s.Layer = ""
		s.LayerScroll = 0
		s.LinkFrom = ""
		s.fit()
	case "addPage":
		if !s.singleSVG() && len(s.Doc.Pages) < 200 {
			s.change(func() {
				s.Doc.addPage()
				s.Page = len(s.Doc.Pages) - 1
				s.syncPageGrid()
				s.Layer = ""
				s.LayerScroll = 0
				s.Selected = map[string]bool{}
				s.fit()
			})
		}
	case "renamePage":
		if !s.ReadOnly {
			s.Ask = &Ask{Kind: "page", Value: s.page().label(s.Page), Page: s.Page, Rev: s.Version}
		}
	case "sourceXML":
		s.askSourceXML()
	case "reload":
		if s.Dirty() {
			s.Message = "Save or undo changes before reloading."
		} else {
			s.Ask = &Ask{Kind: "reload", Rev: s.Version, Page: s.Page}
		}
	}
}
func (s *Session) input(events []Event) {
	for _, e := range events {
		if s.Doc == nil {
			continue
		}
		if math.IsNaN(e.X) || math.IsNaN(e.Y) || math.IsInf(e.X, 0) || math.IsInf(e.Y, 0) {
			continue
		}
		if e.Type == "down" || e.Type == "key" {
			s.sanitizeSelection()
		}
		q := Pt{e.X, e.Y}
		if s.popupEvent(e, q) {
			continue
		}
		if s.sidebarEvent(e, q) {
			continue
		}
		world := s.world(q)
		switch e.Type {
		case "pinch":
			if s.canvasRect().contains(e.X, e.Y) {
				s.zoomAt(e.Factor, e.X, e.Y)
			}
		case "wheel":
			if e.X < s.leftW() && e.Y >= s.toolbarHeight() && e.Y < s.LayoutH-footerH {
				if e.Dy > 0 {
					s.scrollShapes(1)
				} else if e.Dy < 0 {
					s.scrollShapes(-1)
				}
			} else if !s.NativeUI && s.PropertyTab == "export" && s.rightW() > 0 && e.X >= s.LayoutW-s.rightW() && e.Y >= s.toolbarHeight() && e.Y < s.LayoutH-footerH {
				s.scrollExport(e.Dy)
			} else if s.canvasRect().contains(e.X, e.Y) {
				if mods(e, "shift") {
					step := e.Dx
					if step == 0 {
						step = e.Dy
					}
					s.PanX -= step
				} else {
					s.PanX -= e.Dx
					s.PanY -= e.Dy
				}
			}
		case "cancel":
			s.FreehandPoints = nil
			if len(s.Before) > 0 {
				if d, err := loadDiagram(s.Before); err == nil {
					s.Doc = d
					s.Page = s.BeforePage
					s.syncPageGrid()
				}
			}
			s.Before = nil
			s.DragMode = ""
			s.PaletteDrag = ""
			s.LibraryDragKey = ""
			s.NativeArmed = ""
			s.SegmentPath = nil
			s.LinkFrom = ""
		case "down":
			if e.Button == "left" && !s.NativeUI {
				found := false
				for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
					if b.R.contains(e.X, e.Y) {
						if !b.Disabled {
							s.button(b.ID)
							if (strings.HasPrefix(b.ID, "scratch:") || strings.HasPrefix(b.ID, "used:")) && s.canInsert() {
								s.PaletteDrag = b.ID
								s.LibraryDragKey = s.libraryEntryFingerprint(b.ID)
								s.DragMode = "palette"
								s.Pointer = q
								s.PaletteStart = q
							} else if strings.HasPrefix(b.ID, "shape:") && b.ID != "shape:connect" && !s.ReadOnly {
								s.PaletteDrag = strings.TrimPrefix(b.ID, "shape:")
								s.DragMode = "palette"
								s.Pointer = q
								s.PaletteStart = q
							}
						}
						found = true
						break
					}
				}
				if found {
					continue
				}
			}
			if !s.canvasRect().contains(e.X, e.Y) {
				continue
			}
			if e.Button == "middle" || s.Tool == "hand" || e.Button == "right" || e.Button == "left" && (mods(e, "ctrl") || mods(e, "control")) {
				s.DragMode = "pan"
				s.HoverCell = ""
				s.Last = q
				continue
			}
			if e.Button != "left" {
				continue
			}
			if s.Tool == "freehand" {
				if s.canInsert() {
					s.FreehandPoints = appendFreehandPoint(s.FreehandPoints[:0], world, 1/s.Zoom)
					s.DragMode = "freehand"
					s.Before = nil
					s.Pointer = q
				}
				continue
			}
			if s.NativeUI && s.NativeArmed != "" {
				if s.canInsert() {
					s.PaletteDrag = s.NativeArmed
					s.Pointer = q
					s.PaletteStart = q
					// Containers/list rows and wide arrows keep their tested placement
					// geometry. Ordinary shapes can be drawn to a custom rectangle.
					if containerID(s.NativeArmed) || s.NativeArmed == "listItem" || flexID(s.NativeArmed) || strings.HasPrefix(s.NativeArmed, "used:") || strings.HasPrefix(s.NativeArmed, "scratch:") {
						s.DragMode = "palette"
					} else {
						s.DragMode = "native-draw"
						s.Start = world
						s.End = world
						s.Before = nil
					}
				}
				continue
			}
			s.Start = world
			s.End = world
			s.Before = nil
			s.DragMode = ""
			if s.ReadOnly {
				s.Message = "Diagram is locked"
				continue
			}
			if s.Tool == "connect" {
				if !s.canInsert() {
					continue
				}
				id := s.hit(e.X, e.Y)
				if c := cellMap(s.page())[id]; c != nil && c.Vertex && !tablePart(c) {
					if s.LinkFrom == "" {
						s.LinkFrom = id
						s.Selected = map[string]bool{id: true}
						s.Message = "Choose the target shape"
					} else {
						from := s.LinkFrom
						s.change(func() {
							id := s.addEdge(from, id)
							if id != "" {
								s.Selected = map[string]bool{id: true}
							}
						})
						s.LinkFrom = ""
						s.Tool = "select"
					}
				}
				continue
			}
			if s.Tool != "select" {
				if !s.canInsert() {
					continue
				}
				s.DragMode = "draw"
				continue
			}
			m := cellMap(s.page())
			if s.foldControl(q) {
				continue
			}
			if s.startControl(q, m) {
				continue
			}
			id := s.hit(e.X, e.Y)
			if mods(e, "alt") {
				g := s.graph()
				if c := g.cells[id]; tablePart(c) {
					if own := tableOwner(g, c); own != nil && g.editable(own.ID) {
						id = own.ID
					}
				}
			}
			if !mods(e, "alt") {
				g := s.graph()
				for n := 0; n < 128; n++ {
					c := g.cells[id]
					if c == nil || !group(g.cells[c.Parent]) || !g.editable(c.Parent) {
						break
					}
					id = c.Parent
				}
			}
			if id == "" {
				if !mods(e, "shift") {
					s.Selected = map[string]bool{}
				}
				s.DragMode = "marquee"
				continue
			}
			if mods(e, "shift") {
				if s.Selected[id] {
					delete(s.Selected, id)
					continue
				}
				s.Selected[id] = true
			} else if !s.Selected[id] {
				s.Selected = map[string]bool{id: true}
			}
			if e.Clicks >= 2 {
				s.textAsk()
				continue
			}
			if c := m[id]; c != nil && s.only() == id && validListRow(s.graph(), c) {
				s.startListDrag(c, "list-reorder", "")
				continue
			}
			if c := m[id]; c != nil && c.Vertex && !c.Relative && !listRow(s.graph(), c) && s.safeTableMoveSelection() {
				s.DragMode = "move"
				s.Before = s.data()
				s.BeforePage = s.Page
				s.StartRects = map[string]Rect{}
				g := s.graph()
				for sid := range s.Selected {
					if c := m[sid]; c != nil && c.Vertex && !c.Relative && !g.selectedAncestor(c, s.Selected) && !listRow(g, c) && (!tablePart(c) || tableMoveAllowed(g, c)) {
						s.StartRects[sid] = c.Rect
					}
				}
				s.StartEdgePoints = map[string][]Pt{}
				for _, edge := range g.order {
					_, a := s.StartRects[edge.Source]
					_, b := s.StartRects[edge.Target]
					if edge.Edge && a && b && s.editableEdge(g, edge) {
						if nodes, ok := clipboardRoutePoints(edge); ok {
							for _, n := range nodes {
								s.StartEdgePoints[edge.ID] = append(s.StartEdgePoints[edge.ID], pointFrom(n))
							}
						}
					}
				}
			}
		case "move":
			if s.DragMode == "freehand" {
				s.Pointer = q
				if s.canvasRect().contains(q.X, q.Y) {
					s.FreehandPoints = appendFreehandPoint(s.FreehandPoints, world, 1/s.Zoom)
				} else {
					s.FreehandPoints = nil
					s.DragMode = ""
				}
				continue
			}
			s.Pointer = q
			s.Hover = ""
			if !s.NativeUI {
				for _, b := range s.buttons(s.LayoutW, s.LayoutH) {
					if b.R.contains(q.X, q.Y) {
						s.Hover = b.ID
						break
					}
				}
			}
			if s.DragMode == "" && s.Tool == "select" {
				if s.canvasRect().contains(q.X, q.Y) {
					if id := s.hit(q.X, q.Y); id != "" {
						s.HoverCell = id
					} else if c := cellMap(s.page())[s.HoverCell]; c != nil {
						r := s.screenRect(absRect(c, cellMap(s.page())))
						if !(Rect{r.X - 25, r.Y - 25, r.W + 50, r.H + 50}).contains(q.X, q.Y) {
							s.HoverCell = ""
						}
					}
				} else {
					s.HoverCell = ""
				}
			}
			s.End = world
			if s.DragMode == "segment" {
				s.applySegment(world)
			}
			if s.DragMode == "waypoint" {
				s.applyWaypoint(world)
			}
			if s.DragMode == "pan" {
				s.PanX += q.X - s.Last.X
				s.PanY += q.Y - s.Last.Y
				s.Last = q
			}
			if s.DragMode == "move" || s.DragMode == "resize" {
				s.applyDrag(world)
			}
			if s.DragMode == "shape-adjust" {
				s.applyShapeAdjust(world)
			}
		case "up":
			if s.DragMode == "freehand" {
				if s.canvasRect().contains(q.X, q.Y) {
					s.FreehandPoints = appendFreehandPoint(s.FreehandPoints, world, 0)
					if !s.commitFreehand(s.FreehandPoints) {
						s.Message = s.tr("No valid stroke created", "未生成有效笔划")
					}
				}
				s.FreehandPoints = nil
				s.DragMode = ""
				continue
			}
			if s.DragMode == "native-draw" {
				shape := s.NativeArmed
				if shape != "" && s.canvasRect().contains(q.X, q.Y) && s.canInsert() {
					s.End = world
					r := s.dragRect()
					if near(q, s.PaletteStart, 5) || r.W < 8 || r.H < 8 {
						s.placePalette(shape, world, false)
					} else {
						s.placeNativeRect(shape, r)
					}
				}
				s.NativeArmed = ""
				s.PaletteDrag = ""
				s.DragMode = ""
				continue
			}
			if s.DragMode == "list-reorder" || s.DragMode == "list-resize" {
				s.finishListDrag(world)
				continue
			}
			if s.DragMode == "shape-adjust" {
				if !near(q, s.screen(s.Start), 2) {
					s.applyShapeAdjust(world)
				} else if d, e := loadDiagram(s.Before); e == nil {
					s.Doc = d
					s.Page = s.BeforePage
					s.syncPageGrid()
				}
				s.push(s.Before, s.BeforePage)
				s.Before = nil
				s.DragMode = ""
				s.AdjustID = ""
				continue
			}
			if s.DragMode == "endpoint" {
				if !near(q, s.screen(s.Start), 3) {
					s.finishEndpoint(q)
				}
				s.push(s.Before, s.BeforePage)
				s.DragMode = ""
				s.Before = nil
				s.EndpointEnd = ""
				continue
			}
			if s.DragMode == "segment" {
				a, b := s.SegmentPath[s.SegmentIndex-1], s.SegmentPath[s.SegmentIndex]
				moved := (math.Abs(a.Y-b.Y) < .01 && math.Abs(world.Y-s.Start.Y) > 2/s.Zoom) || (math.Abs(a.X-b.X) < .01 && math.Abs(world.X-s.Start.X) > 2/s.Zoom)
				if moved {
					s.applySegment(world)
				} else if d, e := loadDiagram(s.Before); e == nil {
					s.Doc = d
					s.Page = s.BeforePage
					s.syncPageGrid()
				}
				s.push(s.Before, s.BeforePage)
				s.DragMode = ""
				s.Before = nil
				s.SegmentPath = nil
				continue
			}
			if s.DragMode == "palette" {
				shape := s.PaletteDrag
				if shape != "" && !s.ReadOnly {
					if s.canvasRect().contains(q.X, q.Y) {
						if !s.placeLibraryItem(shape, world) {
							s.placePalette(shape, world, false)
						}
					} else if near(q, s.PaletteStart, 5) {
						r := s.canvasRect()
						center := s.world(Pt{r.X + r.W/2, r.Y + r.H/2})
						if !s.placeLibraryItem(shape, center) {
							s.placePalette(shape, center, true)
						}
					}
				}
				s.PaletteDrag = ""
				s.LibraryDragKey = ""
				s.NativeArmed = ""
				s.DragMode = ""
				continue
			}
			if s.DragMode == "quicklink" {
				s.finishQuickLink(q)
				s.DragMode = ""
				continue
			}
			if s.DragMode == "waypoint" {
				s.applyWaypoint(world)
				s.push(s.Before, s.BeforePage)
				s.DragMode = ""
				s.Before = nil
				continue
			}
			if s.DragMode == "move" && s.scratchDropTarget(q) && len(s.Before) > 0 {
				if d, e := loadDiagram(s.Before); e == nil {
					s.Doc = d
					s.Page = s.BeforePage
					s.syncPageGrid()
					s.scratchAdd(s.scratchDefaultName())
				}
				s.DragMode = ""
				s.Before = nil
				continue
			}
			if s.DragMode == "move" || s.DragMode == "resize" {
				s.applyDrag(world)
				s.push(s.Before, s.BeforePage)
			} else if s.DragMode == "draw" && s.canvasRect().contains(q.X, q.Y) {
				s.End = world
				r := s.dragRect()
				if r.W < 8 || r.H < 8 {
					size := shapeSize(s.Tool)
					r = Rect{s.Start.X, s.Start.Y, size.W, size.H}
				}
				shape := s.Tool
				s.change(func() {
					id := s.addVertex(shape, "", r)
					if id != "" {
						s.Selected = map[string]bool{id: true}
					}
				})
				s.Tool = "select"
			} else if s.DragMode == "marquee" {
				r := s.dragRect()
				g := s.graph()
				m := g.cells
				for _, c := range g.order {
					if c.Vertex && g.editable(c.ID) {
						a := absRect(c, m)
						if r.contains(a.X, a.Y) && r.contains(a.X+a.W, a.Y+a.H) {
							s.Selected[c.ID] = true
						}
					}
				}
				for id := range s.Selected {
					if c := g.cells[id]; c != nil && g.selectedAncestor(c, s.Selected) {
						delete(s.Selected, id)
					}
				}
			}
			s.DragMode = ""
			s.Before = nil
		case "key":
			if strings.EqualFold(e.Key, "Escape") || strings.EqualFold(e.Key, "Esc") {
				if s.Tool == "freehand" || s.DragMode == "freehand" {
					s.FreehandPoints = nil
					s.DragMode = ""
					s.Tool = "select"
					continue
				}
			}
			s.NativeArmed = ""
			if mods(e, "ctrl") || mods(e, "control") || mods(e, "meta") {
				switch strings.ToLower(e.Key) {
				case "c":
					s.button("copy")
				case "x":
					s.button("cut")
				case "v":
					s.button("paste")
				case "z":
					if mods(e, "shift") {
						s.button("redo")
					} else {
						s.button("undo")
					}
				case "y":
					s.button("redo")
				}
				continue
			}
			switch strings.ToLower(e.Key) {
			case "u":
				if mods(e, "shift") {
					s.button("redo")
				} else {
					s.button("undo")
				}
			case "x":
				s.button("delete")
			case "delete", "backspace":
				s.button("delete")
			case "enter", "f2":
				s.textAsk()
			case "v":
				s.button("select")
			case "h":
				s.button("hand")
			case "r":
				s.button("rect")
			case "o":
				s.button("ellipse")
			case "d":
				s.button("diamond")
			case "t":
				s.button("text")
			case "a":
				s.button("connect")
			case "+", "=":
				s.button("zoom+")
			case "-":
				s.button("zoom-")
			case "arrowleft", "arrowright", "arrowup", "arrowdown":
				dx, dy := 0., 0.
				switch strings.ToLower(e.Key) {
				case "arrowleft":
					dx = -1
				case "arrowright":
					dx = 1
				case "arrowup":
					dy = -1
				case "arrowdown":
					dy = 1
				}
				if mods(e, "shift") {
					dx *= 10
					dy *= 10
				}
				if len(s.Selected) > 0 && s.safeTableMoveSelection() {
					s.change(func() {
						g := s.graph()
						moved := map[string]bool{}
						for _, c := range g.order {
							if s.Selected[c.ID] && c.Vertex && !c.Relative && !g.selectedAncestor(c, s.Selected) && !listRow(g, c) {
								c.move(dx, dy)
								moved[c.ID] = true
							}
						}
						for _, c := range g.order {
							if c.Edge && moved[c.Source] && moved[c.Target] && s.editableEdge(g, c) {
								if pts, ok := clipboardRoutePoints(c); ok {
									for _, p := range pts {
										translatedPoint(p, dx, dy)
									}
								}
							}
						}
					})
				}
			}
		}
	}
}
func (s *Session) applyDrag(q Pt) {
	dx, dy := q.X-s.Start.X, q.Y-s.Start.Y
	g := s.graph()
	for id, r := range s.StartRects {
		if c := g.cells[id]; c != nil && c.G != nil && g.editable(id) {
			c.Rect = r
			if s.DragMode == "resize" {
				c.setRect(resizedTransformed(c, r, s.ResizeSide, s.snap(dx), s.snap(dy), false))
			} else {
				c.move(s.snap(dx), s.snap(dy))
			}
		}
	}
	if s.DragMode == "move" {
		for id, original := range s.StartEdgePoints {
			edge := g.cells[id]
			if !s.editableEdge(g, edge) {
				continue
			}
			nodes, ok := clipboardRoutePoints(edge)
			if !ok || len(nodes) != len(original) {
				continue
			}
			for i, n := range nodes {
				n.set("x", fmtNum(original[i].X+s.snap(dx)))
				n.set("y", fmtNum(original[i].Y+s.snap(dy)))
			}
		}
	}
}

var chineseButtons = map[string]string{"undo": "撤销", "redo": "重做", "delete": "删除", "label": "文字", "copy": "复制", "paste": "粘贴", "fill": "填充色", "stroke": "线条色", "fit": "适应", "grid": "网格", "addPage": "+ 页面", "renamePage": "重命名", "reload": "重载", "saveHint": "Ctrl+S 保存", "select": "选择", "hand": "平移", "rect": "矩形", "round": "圆角矩形", "ellipse": "椭圆", "diamond": "菱形", "note": "便笺", "text": "文本", "connect": "连接线"}

func (s *Session) pageID() string {
	if s.Preview {
		return "svg-preview"
	}
	return "diagram"
}

func (s *Session) singleSVG() bool {
	path := s.Path
	if path == "" {
		if r, ok := s.Remote.(map[string]any); ok {
			path, _ = r["path"].(string)
		}
	}
	return strings.HasSuffix(strings.ToLower(path), ".drawio.svg")
}

package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
)

type Message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}
type Fields map[string]any
type Server struct {
	Chinese          bool
	Writer           *bufio.Writer
	Tabs             map[int64]*Session
	Frame            *image.NRGBA
	Requests         map[int64]PendingRequest
	Quality          string
	ViewScale        float64
	CompactUI        bool
	WorkspaceTheme   string
	FollowFont       bool
	Appearance       appearanceFollower
	HostAppearance   hostAppearance
	HostFallbackFont chromeTypography
	Scratch          *scratchStore
	Next             int64
}

func readMessage(r *bufio.Reader) (Message, error) {
	var m Message
	n := -1
	for {
		line, e := r.ReadString('\n')
		if e != nil {
			return m, e
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(k, "Content-Length") {
			n, e = strconv.Atoi(strings.TrimSpace(v))
			if e != nil {
				return m, e
			}
		}
		if len(line) > 4096 {
			return m, errors.New("oversize header")
		}
	}
	if n < 1 || n > 16<<20 {
		return m, errors.New("invalid frame size")
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(r, b); e != nil {
		return m, e
	}
	return m, json.Unmarshal(b, &m)
}
func (s *Server) write(m Fields) {
	b, e := json.Marshal(m)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		return
	}
	fmt.Fprintf(s.Writer, "Content-Length: %d\r\n\r\n", len(b))
	s.Writer.Write(b)
	s.Writer.Flush()
}
func (s *Server) notify(method string, p Fields) {
	s.write(Fields{"jsonrpc": "2.0", "method": method, "params": p})
}
func (s *Server) reply(id json.RawMessage, result any) {
	if len(id) == 0 {
		return
	}
	s.write(Fields{"jsonrpc": "2.0", "id": id, "result": result})
}
func (s *Server) fail(id json.RawMessage, msg string) {
	if len(id) == 0 {
		return
	}
	s.write(Fields{"jsonrpc": "2.0", "id": id, "error": Fields{"code": -32000, "message": msg}})
}

type PendingRequest struct {
	Tab      int64
	Callback func(json.RawMessage, error)
}

func (s *Server) request(tab int64, method string, p Fields, f func(json.RawMessage, error)) {
	s.Next++
	id := s.Next
	s.Requests[id] = PendingRequest{tab, f}
	s.write(Fields{"jsonrpc": "2.0", "id": id, "method": method, "params": p})
}
func decode(v json.RawMessage) Fields  { f := Fields{}; json.Unmarshal(v, &f); return f }
func str(f Fields, k string) string    { v, _ := f[k].(string); return v }
func integer(f Fields, k string) int64 { v, _ := f[k].(float64); return int64(v) }
func obj(f Fields, k string) Fields    { v, _ := f[k].(map[string]any); return v }
func tabFields(t *Session) Fields      { return Fields{"page": t.pageID(), "tab": t.Tab} }
func (s *Server) propagateScratch(t *Session) {
	if !t.ScratchChanged {
		return
	}
	t.ScratchChanged = false
	t.LibraryRevision++
	for _, other := range s.Tabs {
		if other != t && other.Doc != nil && other.Scratch == t.Scratch && other.isLibraryOpen("Scratchpad") {
			other.LibraryRevision++
			s.redraw(other)
		}
	}
}
func (s *Server) redraw(t *Session) {
	if t.InlinePreview {
		return
	}
	if t.NativeUI {
		s.refreshNative(t)
		if t.Doc == nil {
			return
		}
	}
	f := tabFields(t)
	f["id"] = "canvas"
	s.notify("winc/redrawCanvas", f)
}
func (s *Server) render(t *Session) {
	if t.InlinePreview {
		s.openSVG(t)
		return
	}
	if t.NativeUI {
		s.renderNative(t)
		return
	}
	f := tabFields(t)
	f["nodes"] = []any{Fields{"type": "canvas", "id": "canvas", "version": 1, "hover": true, "formats": []string{"rgbaFile", "rgbaBase64"}, "label": "Native diagram editing canvas"}}
	s.notify("winc/render", f)
}
func (s *Server) dirty(t *Session) {
	f := tabFields(t)
	f["dirty"] = t.Dirty()
	f["edits"] = []string{"undo", "redo", "delete"}
	f["version"] = t.Version
	s.notify("winc/setDirty", f)
}
func (s *Server) read(t *Session, done func([]byte, error)) {
	p := Fields{"tab": t.Tab, "staged": true}
	if t.Path != "" {
		p["path"] = t.Path
	} else if t.Remote != nil {
		p["remote"] = t.Remote
	} else {
		done(nil, errors.New("no file path"))
		return
	}
	s.request(t.Tab, "winc/readFile", p, func(v json.RawMessage, e error) {
		if e != nil {
			done(nil, e)
			return
		}
		o := obj(decode(v), "content")
		path := str(o, "path")
		n := integer(o, "bytes")
		limit := int64(maxFile)
		if t.Preview || t.InlinePreview {
			limit = previewLimit
		}
		if path == "" || n < 0 || n > limit {
			done(nil, errors.New("invalid/oversize file snapshot"))
			return
		}
		f, e := os.Open(path)
		if e != nil {
			done(nil, e)
			return
		}
		b, e := io.ReadAll(io.LimitReader(f, limit+1))
		f.Close()
		if e != nil || int64(len(b)) != n {
			done(nil, errors.New("snapshot size mismatch"))
			return
		}
		done(b, nil)
	})
}
func (s *Server) open(t *Session) {
	s.read(t, func(b []byte, e error) {
		if s.Tabs[t.Tab] != t {
			return
		}
		if e == nil {
			e = t.load(b)
		}
		if e != nil {
			t.Message = "Cannot open: " + e.Error()
			t.Doc = nil
		}
		if t.Doc != nil {
			s.dirty(t)
		}
		s.render(t)
	})
}
func (s *Server) ask(t *Session) {
	a := t.Ask
	t.Ask = nil
	if a == nil {
		return
	}
	if a.Kind == "reload" {
		s.read(t, func(b []byte, e error) {
			if s.Tabs[t.Tab] != t || t.Version != a.Rev || t.Dirty() || t.Page != a.Page {
				return
			}
			if e == nil {
				e = t.reloadSource(b)
			}
			if e != nil {
				t.Message = e.Error()
			} else {
				t.Version++
				s.dirty(t)
			}
			s.redraw(t)
		})
		return
	}
	title := "Edit shape label (plain text)"
	if a.Kind == "page" {
		title = "Rename page"
	}
	if t.Chinese {
		if a.Kind == "page" {
			title = "重命名页面"
		} else {
			title = "编辑图形文字（纯文本）"
		}
	}
	if a.Kind == "sourceXML" {
		title = t.tr("Source XML (small single-line model; apply to tab, then save)", "源 XML（小型单行模型；应用到标签页后另行保存）")
	}
	if a.Kind == "fontColor" {
		title = t.tr("Font color (#RRGGBB)", "文字颜色（#RRGGBB）")
	}
	if a.Kind == "fillColor" {
		title = t.tr("Fill color (#RRGGBB or none)", "填充颜色（#RRGGBB 或 none）")
	}
	if a.Kind == "strokeColor" {
		title = t.tr("Line color (#RRGGBB or none)", "线条颜色（#RRGGBB 或 none）")
	}
	if a.Kind == "opacity" {
		title = t.tr("Shape opacity (0–100)", "整体不透明度（0–100）")
	}
	if a.Kind == "fillOpacity" {
		title = t.tr("Fill opacity (0–100)", "填充不透明度（0–100）")
	}
	if a.Kind == "strokeOpacity" {
		title = t.tr("Line opacity (0–100)", "线条不透明度（0–100）")
	}
	if a.Kind == "pageDelete" {
		title = t.tr("Remove page (type DELETE; can undo)", "删除页面（输入 DELETE 确认，可撤销）")
	}
	if a.Kind == "pageGoto" {
		title = t.tr("Go to page number", "跳转页码")
	}
	if a.Kind == "markup" {
		title = t.tr("Edit label markup (original HTML)", "编辑原始文字标记（HTML）")
	}
	if strings.HasPrefix(a.Kind, "geometry:") {
		title = t.tr("Edit position / size (number)", "编辑位置 / 大小（数字）")
	}
	if a.Kind == "rotation" {
		title = t.tr("Rotation angle (degrees)", "旋转角度（度）")
	}
	if a.Kind == "exportFile" {
		title = t.tr("Export NEW sibling file (no overwrite; editable embeds model)", "导出新文件到同目录（不覆盖；可编辑格式内嵌模型）")
	}
	if a.Kind == "exportBorder" {
		title = t.tr("Export border (0–512 px)", "导出边距（0–512像素）")
	}
	if a.Kind == "scratchAdd" {
		title = t.tr("Save selection to local Scratchpad (name)", "保存选区至本地便笺本（名称）")
	}
	if a.Kind == "scratchRename" {
		title = t.tr("Rename Scratchpad item", "重命名便笺本条目")
	}
	if a.Kind == "scratchDelete" {
		title = t.tr("Remove local Scratchpad item (type DELETE)", "删除本地便笺本条目（输入 DELETE 确认）")
	}
	if a.Kind == "tableSize" {
		title = t.tr("Table size: rows × columns (both 1–12)", "表格大小：行 × 列（均为1–12）")
	}
	if a.Kind == "shapeSearch" {
		title = t.tr("Search native shapes", "搜索原生图形")
	}
	if a.Kind == "layer" {
		title = t.tr("Rename layer", "重命名图层")
	}
	if strings.HasPrefix(a.Kind, "pageInput:") {
		switch strings.TrimPrefix(a.Kind, "pageInput:") {
		case "pageWidth":
			title = t.tr("Paper width (1–1000000)", "纸张宽度（1–1000000）")
		case "pageHeight":
			title = t.tr("Paper height (1–1000000)", "纸张高度（1–1000000）")
		case "gridSize":
			title = t.tr("Grid spacing (1–1000)", "网格间距（1–1000）")
		case "background":
			title = t.tr("Background (#RRGGBB or none)", "背景色（#RRGGBB 或 none）")
		}
	}
	// Winc 0.4's input overlay overwrites controls and truncates scalar
	// values. Reject unsafe prefill rather than offering a lossy editor.
	if !dialogValueSafe(a.Kind, a.Value) {
		t.Message = t.tr("Input cannot be edited losslessly in Winc's single-line dialog; use a separate XML text copy. Current model unchanged.", "Winc 单行输入框无法无损编辑此内容；请使用单独的 XML 文本副本。当前模型未修改。")
		s.redraw(t)
		return
	}
	s.request(t.Tab, "winc/showInput", Fields{"title": title, "value": a.Value}, func(v json.RawMessage, e error) {
		if s.Tabs[t.Tab] != t || t.Version != a.Rev || t.Page != a.Page {
			return
		}
		if e != nil {
			t.Message = e.Error()
			s.redraw(t)
			return
		}
		if !dialogResponseUnicodeSafe(v) {
			t.Message = t.tr("Invalid Unicode input; current model unchanged", "无效 Unicode 输入；当前模型未修改")
			s.redraw(t)
			return
		}
		f := decode(v)
		val, ok := f["value"].(string)
		if !ok {
			return
		}
		if !dialogValueSafe(a.Kind, val) {
			t.Message = t.tr("Invalid single-line input (controls or more than 10000 Unicode characters); current model unchanged", "无效单行输入（控制字符或超过 10000 个 Unicode 字符）；当前模型未修改")
			s.redraw(t)
			return
		}
		// Accepting unchanged prefill must not normalize existing XML or
		// alter history. Keep actions whose prefill is a proposed new value.
		if val == a.Value && !dialogActionDefault(a.Kind) {
			s.redraw(t)
			return
		}
		if a.Kind == "tableSize" {
			v := t.Version
			t.insertTableSize(val)
			if v != t.Version {
				s.dirty(t)
			}
			s.redraw(t)
			return
		}
		if a.Kind == "sourceXML" {
			t.applySourceXML(a.Value, val)
			s.dirty(t)
			s.redraw(t)
			return
		}
		if a.Kind == "pageGoto" {
			n, e := strconv.Atoi(strings.TrimSpace(val))
			if e == nil && n >= 1 && n <= len(t.Doc.Pages) {
				t.selectPage(n - 1)
			} else {
				t.Message = t.tr("Invalid page number", "无效页码")
			}
			s.redraw(t)
			return
		}
		if a.Kind == "pageDelete" {
			if val == "DELETE" {
				t.change(func() {
					if reason := t.Doc.pageRemovalIssue(t.Page); reason != "" {
						t.Message = reason
						return
					}
					if t.Doc.removePage(t.Page) {
						t.selectPage(t.Page)
					}
				})
				s.dirty(t)
				s.redraw(t)
			}
			return
		}
		if strings.HasPrefix(a.Kind, "pageInput:") {
			t.pageInput(strings.TrimPrefix(a.Kind, "pageInput:"), val, a.Value)
			s.dirty(t)
			s.redraw(t)
			return
		}
		if a.Kind == "exportFile" {
			if e := t.exportNewFile(a.Target, val); e != nil {
				t.Message = e.Error()
			} else {
				t.Message = t.tr("Exported new file: ", "已导出新文件：") + val
			}
			s.redraw(t)
			return
		}
		if a.Kind == "exportBorder" {
			t.setExportBorder(val)
			s.redraw(t)
			return
		}
		if a.Kind == "scratchAdd" {
			t.scratchAdd(val)
			s.propagateScratch(t)
			s.redraw(t)
			return
		}
		if a.Kind == "scratchRename" || a.Kind == "scratchDelete" {
			t.ensureScratch()
			is, key, _ := strings.Cut(a.Target, ":")
			i, e := strconv.Atoi(is)
			if e != nil || i < 0 || i >= len(t.Scratch.Entries) || scratchEntryKey(t.Scratch.Entries[i]) != key {
				t.Message = t.tr("Scratchpad changed; reopen and retry", "便笺本已变化，请重新操作")
			} else if a.Kind == "scratchRename" {
				t.scratchMessage(t.Scratch.rename(i, val))
			} else if val == "DELETE" {
				t.scratchMessage(t.Scratch.delete(i))
			}
			s.propagateScratch(t)
			s.redraw(t)
			return
		}
		if a.Kind == "shapeSearch" {
			t.ShapeSearch = strings.TrimSpace(val)
			t.ShapeScroll = 0
			s.redraw(t)
			return
		}
		t.change(func() {
			if a.Kind == "page" {
				if v := strings.TrimSpace(val); v != "" && len([]rune(v)) <= 160 {
					if t.Doc.Bare {
						t.Doc.wrapBare()
					}
					t.page().Outer.set("name", v)
				}
			} else if a.Kind == "layer" {
				if c := indexGraph(t.page()).cells[a.Target]; layerCell(c) {
					c.label(val)
				}
			} else if c := cellMap(t.page())[a.Target]; c != nil && indexGraph(t.page()).editable(c.ID) {
				if tablePart(c) && ((a.Kind != "label" && a.Kind != "markup") || !tableEditLabelAllowed(indexGraph(t.page()), c)) {
					return
				}
				if a.Kind == "opacity" || a.Kind == "fillOpacity" || a.Kind == "strokeOpacity" {
					if group(c) || a.Kind == "fillOpacity" && !fillable(c) {
						return
					}
					n, e := strconv.ParseFloat(strings.TrimSpace(val), 64)
					if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 100 {
						t.Message = t.tr("Enter opacity 0–100", "请输入 0–100 的数值")
						return
					}
					updateStyle(c, a.Kind, fmtNum(n))
					if a.Kind == "opacity" {
						updateStyle(c, "opacityGroup", "1")
					}
				} else if a.Kind == "fontColor" || a.Kind == "fillColor" || a.Kind == "strokeColor" {
					if group(c) || a.Kind == "fillColor" && !fillable(c) {
						return
					}
					val = strings.TrimSpace(val)
					if a.Kind != "fontColor" && strings.EqualFold(val, "none") {
						updateStyle(c, a.Kind, "none")
						return
					}
					if len(val) != 7 || val[0] != '#' {
						t.Message = t.tr("Use #RRGGBB", "请输入 #RRGGBB")
						return
					}
					if _, e := strconv.ParseUint(val[1:], 16, 24); e != nil {
						t.Message = t.tr("Invalid color", "无效颜色")
						return
					}
					updateStyle(c, a.Kind, strings.ToLower(val))
				} else if a.Kind == "rotation" {
					if !t.transformable(c) {
						return
					}
					n, e := strconv.ParseFloat(strings.TrimSpace(val), 64)
					if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > 1e6 {
						t.Message = t.tr("Invalid angle", "无效角度")
						return
					}
					setRotation(c, n)
				} else if strings.HasPrefix(a.Kind, "geometry:") {
					k := strings.TrimPrefix(a.Kind, "geometry:")
					n, e := strconv.ParseFloat(strings.TrimSpace(val), 64)
					if e != nil || math.IsInf(n, 0) || math.IsNaN(n) || math.Abs(n) > 1e6 || !c.Vertex || c.Relative || c.G == nil || !allowGeometry(indexGraph(t.page()), c, k) {
						t.Message = t.tr("Invalid number", "无效数字")
						return
					}
					if listRow(indexGraph(t.page()), c) {
						t.resizeListRow(c.ID, k, n)
					} else {
						setGeometryNumber(c, k, n)
					}
				} else {
					if val == a.Value {
						return
					}
					c.label(val)
					if a.Kind != "markup" {
						updateStyle(c, "html", "0")
					}
				}
			}
		})
		s.dirty(t)
		s.redraw(t)
	})
}
func (s *Server) handle(m Message) bool {
	if m.Method == "" {
		var id int64
		if json.Unmarshal(m.ID, &id) == nil {
			if f, ok := s.Requests[id]; ok {
				delete(s.Requests, id)
				var e error
				if len(m.Error) > 0 && !bytes.Equal(m.Error, []byte("null")) {
					e = errors.New(str(decode(m.Error), "message"))
					if e.Error() == "" {
						e = errors.New("Winc request failed")
					}
				}
				f.Callback(m.Result, e)
			}
		}
		return true
	}
	p := decode(m.Params)
	tab := integer(p, "tab")
	t := s.Tabs[tab]
	switch m.Method {
	case "winc/initialize":
		s.Chinese = strings.HasPrefix(strings.ToLower(str(p, "locale")), "zh")
		s.HostAppearance = hostAppearance{}
		s.HostAppearance.update(obj(p, "appearance"))
		s.settings(obj(p, "settings"))
		if len(m.ID) > 0 {
			s.reply(m.ID, Fields{})
		}
	case "winc/settingsChanged":
		s.settings(obj(p, "settings"))
	case "winc/appearanceChanged":
		if s.HostAppearance.update(p) {
			// Refresh fallback font family/weight if needed, but use the
			// live native palette and UI size in every diagram tab.
			s.refreshAppearance(true)
			for _, tab := range s.Tabs {
				if !tab.Preview {
					s.applyAppearance(tab)
					if !tab.InlinePreview {
						s.redraw(tab)
					}
				}
			}
		}
	case "winc/action":
		// Legacy v0.27.1 menu action intentionally has no handler.
		// Use the host's built-in Open With → Text Editor instead.
		s.editAction(p)
	case "winc/pageOpened":
		t = newSession(tab, str(p, "path"), p["remote"])
		if str(p, "page") != "svg-preview" {
			if s.Scratch == nil {
				s.Scratch = newScratchStore()
			}
			t.Scratch = s.Scratch
		}
		t.Chinese = s.Chinese
		t.Quality = s.Quality
		t.NativeUI = s.CompactUI
		t.WorkspaceTheme = s.WorkspaceTheme
		if str(p, "page") != "svg-preview" {
			s.refreshAppearance(true)
			s.applyAppearance(t)
		}
		if t.NativeUI {
			t.HideShapes = true
			t.HideFormat = true
		}
		t.PageW, _ = p["width"].(float64)
		t.PageH, _ = p["height"].(float64)
		t.Preview = str(p, "page") == "svg-preview"
		s.Tabs[tab] = t
		if t.Preview {
			s.openSVG(t)
		} else {
			s.open(t)
		}
	case "winc/click":
		if t != nil && t.InlinePreview && str(p, "id") == "return-diagram" {
			t.InlinePreview = false
			t.NativeReady = false
			s.render(t)
			s.redraw(t)
		} else if t != nil && (t.Preview || t.InlinePreview) && str(p, "id") == "refresh" {
			s.openSVG(t)
		} else if t != nil && t.NativeUI && !t.InlinePreview && str(p, "page") == "diagram" {
			s.nativeClick(t, str(p, "id"))
		}
	case "winc/change":
		if t != nil && t.NativeUI && !t.Preview && !t.InlinePreview && t.Doc != nil && str(p, "id") == "nd-page-select" && str(p, "page") == "diagram" && t.DragMode == "" {
			if i, ok := p["value"].(float64); ok && i == math.Trunc(i) && i >= 0 && i < float64(len(t.Doc.Pages)) {
				t.NativeArmed = ""
				t.selectPage(int(i))
				s.redraw(t)
			}
		}
	case "winc/pageResized":
		if t != nil && t.NativeUI && !t.Preview && !t.InlinePreview {
			t.PageW, _ = p["width"].(float64)
			t.PageH, _ = p["height"].(float64)
			s.refreshNative(t)
		}
	case "winc/pageMoved":
		if t != nil {
			t.Path = str(p, "path")
			t.Remote = p["remote"]
			if t.NativeUI && !t.Preview {
				s.refreshNative(t)
			}
		}
	case "winc/pageClosed":
		s.closeTab(tab)
	case "winc/exit":
		s.reply(m.ID, nil)
		return false
	case "winc/canvasFrame":
		if t == nil || t.Preview || t.InlinePreview {
			s.fail(m.ID, "Unknown page")
			break
		}
		var q struct {
			Width, Height int
			Scale         float64
			Format        string
			Initial       bool
			Events        []Event
			Target        struct {
				Path  string
				Token int64
			}
		}
		if e := json.Unmarshal(m.Params, &q); e != nil || q.Width <= 0 || q.Height <= 0 || q.Width > 8192 || q.Height > 8192 || int64(q.Width)*int64(q.Height) > 16777216 || q.Scale <= 0 || math.IsNaN(q.Scale) || math.IsInf(q.Scale, 0) {
			s.fail(m.ID, "Invalid canvas dimensions")
			break
		}
		s.refreshAppearance(false)
		vscale := s.ViewScale
		if vscale <= 0 {
			vscale = 1
		}
		q.Scale *= vscale
		for i := range q.Events {
			e := &q.Events[i]
			e.X /= vscale
			e.Y /= vscale
			e.Dx /= vscale
			e.Dy /= vscale
		}
		w, h, scale := q.Width, q.Height, q.Scale
		if q.Format == "rgbaBase64" && int64(w)*int64(h)*4 > 778240 {
			factor := math.Sqrt(778240 / float64(w*h*4))
			w, h, scale = max(1, int(float64(w)*factor)), max(1, int(float64(h)*factor)), scale*factor
		}
		newW, newH := float64(w)/scale, float64(h)/scale
		if t.NativeUI && t.InitialView && t.LayoutW > 0 && t.LayoutH > 0 && t.DragMode == "" {
			t.PanX += (newW - t.LayoutW) / 2
			t.PanY += (newH - t.LayoutH) / 2
		}
		t.LayoutW, t.LayoutH = newW, newH
		rw, _ := boundedRasterSize(t.Quality, w, h)
		t.ExportScale = float64(rw) / newW
		ver := t.Version
		if t.Doc != nil {
			t.initView()
			t.input(q.Events)
		}
		im := renderFrameInto(t, w, h, scale, s.Frame)
		s.Frame = im
		if q.Format == "rgbaFile" && q.Target.Path != "" {
			f, e := os.OpenFile(q.Target.Path, os.O_WRONLY|os.O_TRUNC, 0)
			if e == nil {
				_, e = f.Write(im.Pix)
				ce := f.Close()
				if e == nil {
					e = ce
				}
			}
			if e != nil {
				s.fail(m.ID, e.Error())
				break
			}
			s.reply(m.ID, Fields{"token": q.Target.Token, "bytes": len(im.Pix), "width": im.Bounds().Dx(), "height": im.Bounds().Dy()})
		} else if q.Format == "rgbaBase64" && len(im.Pix) <= 778240 {
			s.reply(m.ID, Fields{"data": base64.StdEncoding.EncodeToString(im.Pix), "width": im.Bounds().Dx(), "height": im.Bounds().Dy()})
		} else {
			s.fail(m.ID, "rgbaFile required for large canvas")
			break
		}
		if t.Version != ver {
			s.dirty(t)
		}
		if t.NativeUI {
			if q.Initial {
				s.refreshNative(t)
			}
			for _, e := range q.Events {
				if e.Type != "move" {
					s.refreshNative(t)
					break
				}
			}
		}
		s.propagateScratch(t)
		s.ask(t)
		if t.PreviewRequested {
			t.PreviewRequested = false
			if !t.Dirty() && t.singleSVG() && t.DragMode == "" {
				t.InlinePreview = true
				s.openSVG(t)
			}
		}
	case "winc/save":
		if t == nil || t.Doc == nil {
			s.fail(m.ID, "Diagram not loaded")
			break
		}
		if t.DragMode == "move" || t.DragMode == "resize" || t.DragMode == "waypoint" || t.DragMode == "quicklink" || t.DragMode == "freehand" {
			s.fail(m.ID, "Finish dragging before saving")
			break
		}
		o := obj(p, "output")
		path := str(o, "path")
		version := int(integer(p, "version"))
		if path == "" || version != t.Version {
			s.fail(m.ID, "Stale save or missing staging lease")
			break
		}
		dest := str(p, "path")
		if dest == "" {
			dest = t.Path
		}
		if dest == "" {
			if r := obj(p, "remote"); r != nil {
				dest = str(r, "path")
			}
		}
		b, model, e := t.saveBytes(dest)
		if e != nil {
			s.fail(m.ID, e.Error())
			break
		}
		if int64(len(b)) > integer(o, "maxBytes") {
			s.fail(m.ID, "Oversized diagram")
			break
		}
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0)
		if e == nil {
			_, e = f.Write(b)
			ce := f.Close()
			if e == nil {
				e = ce
			}
		}
		if e != nil {
			s.fail(m.ID, e.Error())
			break
		}
		token := integer(o, "token")
		t.Pending[token] = append([]byte(nil), model...)
		s.reply(m.ID, Fields{"version": version, "token": token, "bytes": len(b)})
	case "winc/saveFinished":
		if t != nil {
			token := integer(p, "token")
			b := t.Pending[token]
			delete(t.Pending, token)
			if saved, _ := p["saved"].(bool); saved && b != nil {
				t.Saved = b
				t.SavedHash = sha256.Sum256(b)
				t.Message = "Saved"
				s.redraw(t)
			} else if !saved {
				t.Message = "Save failed; changes remain unsaved"
				s.redraw(t)
			}
		}
	case "winc/revert":
		if t == nil || t.Doc == nil {
			s.fail(m.ID, "Unknown document")
			break
		}
		b := append([]byte(nil), t.Saved...)
		if e := t.load(b); e != nil {
			s.fail(m.ID, e.Error())
		} else {
			t.Version = int(integer(p, "version"))
			s.reply(m.ID, Fields{})
			s.redraw(t)
		}
	default:
		if len(m.ID) > 0 {
			s.fail(m.ID, "Unsupported method "+m.Method)
		}
	}
	return true
}
func main() {
	r := bufio.NewReaderSize(os.Stdin, 64<<10)
	s := &Server{Writer: bufio.NewWriter(os.Stdout), Tabs: map[int64]*Session{}, Requests: map[int64]PendingRequest{}, Next: 10000}
	for {
		m, e := readMessage(r)
		if e != nil {
			if e != io.EOF {
				fmt.Fprintln(os.Stderr, e)
			}
			return
		}
		if !s.handle(m) {
			return
		}
	}
}

func (s *Server) settings(f Fields) {
	if f == nil {
		return
	}
	quality := str(f, "rasterQuality")
	if quality != "sharp" && quality != "economy" {
		quality = "native"
	}
	scale := 1.0
	switch str(f, "canvasViewScale") {
	case "75":
		scale = .75
	case "125":
		scale = 1.25
	case "150":
		scale = 1.5
	}
	compact := str(f, "interfaceLayout") == "compact"
	prevScale := s.ViewScale
	modeChanged := s.CompactUI != compact
	s.Quality = quality
	s.ViewScale = scale
	s.CompactUI = compact
	s.WorkspaceTheme = str(f, "workspaceTheme")
	if s.WorkspaceTheme == "" {
		s.WorkspaceTheme = "follow"
	}
	s.FollowFont = true
	if v, ok := f["followWincFont"].(bool); ok {
		s.FollowFont = v
	}
	if len(s.Tabs) > 0 {
		s.refreshAppearance(true)
	}
	for _, t := range s.Tabs {
		if t.Preview {
			continue
		}
		t.Quality = quality
		t.WorkspaceTheme = s.WorkspaceTheme
		s.applyAppearance(t)
		if t.NativeUI != compact {
			if t.DragMode != "" {
				t.input([]Event{{Type: "cancel"}})
			}
			t.NativeUI = compact
			t.Popup = ""
			t.ChromeFullscreen = false
			t.NativeReady = false
			t.NativeSections = nil
			t.NativeActions = nil
			t.NativeStamp = ""
			t.NativeArmed = ""
			t.HideShapes = compact
			t.HideFormat = compact
			t.InitialView = false
			s.render(t)
		} else if prevScale != scale {
			t.InitialView = false
		}
		s.redraw(t)
	}
	if modeChanged {
		s.Frame = nil
		clearFontCaches()
		clearFreehandCache()
		debug.FreeOSMemory()
	}
}

func (s *Server) editAction(p Fields) {
	c := obj(p, "context")
	if str(c, "plugin") != "dot.drawio-native" || str(c, "page") != "diagram" {
		return
	}
	t := s.Tabs[integer(c, "tab")]
	if t == nil || t.Doc == nil || t.Preview || t.InlinePreview {
		return
	}
	a := str(p, "action")
	if a != "undo" && a != "redo" && a != "delete" {
		return
	}
	v := int(integer(p, "version"))
	if v <= t.Version {
		s.dirty(t)
		return
	}
	if t.DragMode == "" {
		t.button(a)
	}
	t.Version = max(t.Version, v)
	s.dirty(t)
	s.redraw(t)
}
func (s *Server) closeTab(tab int64) {
	delete(s.Tabs, tab)
	for id, r := range s.Requests {
		if r.Tab == tab {
			delete(s.Requests, id)
			s.notify("$/cancelRequest", Fields{"id": id})
		}
	}
	hasDiagram := false
	for _, t := range s.Tabs {
		if !t.Preview {
			hasDiagram = true
			break
		}
	}
	if !hasDiagram {
		s.Appearance.close()
		s.Scratch = nil
		s.Frame = nil
		clearFontCaches()
		debug.FreeOSMemory()
	}
}

func (s *Server) applyAppearance(t *Session) {
	t.FollowPalette = nil
	t.ChromeFont = nil
	t.AppearanceStatus = ""
	t.FontStatus = ""
	if s.WorkspaceTheme == "follow" {
		switch {
		case s.HostAppearance.hasPalette:
			t.FollowPalette = &s.HostAppearance.palette
			t.AppearanceStatus = t.tr("Theme: Winc live palette", "主题：Winc 实时配色")
		case s.Appearance.hasPalette:
			t.FollowPalette = &s.Appearance.palette
			t.AppearanceStatus = "Theme: " + s.Appearance.themeID
		default:
			t.AppearanceStatus = t.tr("Theme fallback (host not resolved)", "主题回退（未识别宿主主题）")
		}
	} else {
		t.AppearanceStatus = t.tr("Manual theme", "手动主题")
	}
	if s.FollowFont {
		t.ChromeFont = s.Appearance.font
		if s.HostAppearance.uiSize > 0 {
			if t.ChromeFont == nil {
				// The host doesn't provide UI family/weight. A missing old
				// config therefore uses the normal fallback faces, at the
				// exact live UI size rather than the editor's code size.
				s.HostFallbackFont.size = s.HostAppearance.uiSize
				t.ChromeFont = &s.HostFallbackFont
			} else {
				t.ChromeFont.size = s.HostAppearance.uiSize
			}
		}
		if t.ChromeFont != nil {
			t.AppearanceStatus += fmt.Sprintf(" · %.0fpx", t.ChromeFont.size)
			if s.HostAppearance.uiSize > 0 {
				t.AppearanceStatus += t.tr(" (live UI size)", "（实时界面字号）")
			}
			if len(t.ChromeFont.fonts) == 0 {
				t.FontStatus = fmt.Sprintf("%s %.0fpx", t.tr("System fallback", "系统回退字体"), t.ChromeFont.size)
				t.AppearanceStatus += t.tr(" (font fallback)", "（字体回退）")
			} else {
				f := t.ChromeFont.fonts[0]
				t.FontStatus = fmt.Sprintf("%s %.0fpx · %d", fontName(f, 4), t.ChromeFont.size, staticFontWeight(f))
			}
		} else {
			t.AppearanceStatus += t.tr(" · font fallback", " · 字体回退")
		}
	}
}

func (s *Server) refreshAppearance(force bool) {
	if s.Appearance.refresh(force, s.WorkspaceTheme == "follow" && !s.HostAppearance.hasPalette, s.FollowFont) {
		for _, t := range s.Tabs {
			if !t.Preview {
				s.applyAppearance(t)
			}
		}
	}
}

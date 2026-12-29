package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/image/font"
)

// The Classic inspector's controls, text and hit regions come from one flow
// layout. Text uses the exact configured chrome font and the current raster
// scale; unlike fixed-height centered captions no information is ellipsized.
type exportTextBlock struct {
	lines                     []string
	size, ascent, step, scale float64
}

func (t exportTextBlock) height() float64 { return t.step * float64(len(t.lines)) }

type exportTextRow struct {
	R              Rect
	text           exportTextBlock
	muted, heading bool
}

type exportInspectorLayout struct {
	buttons   []Button
	texts     []exportTextRow
	viewport  Rect
	maxScroll float64
}

func (s *Session) exportFontSize() float64 {
	if s.ChromeFont != nil && !s.NativeDescriptors && s.ChromeFont.size > 0 {
		return max(7, min(24, s.ChromeFont.size))
	}
	return 12
}
func (s *Session) exportFontScale() float64 {
	sc := s.ExportScale
	if math.IsNaN(sc) || math.IsInf(sc, 0) || sc <= 0 {
		return 1
	}
	return max(.25, min(4, sc))
}
func exportFontFace(chrome *chromeTypography, size int, r rune) font.Face {
	if chrome != nil {
		return chrome.face(size, r)
	}
	fs := getFaces(size)
	if len(fs) == 0 {
		return nil
	}
	return glyphFace(fs, r)
}
func exportBlock(chrome *chromeTypography, size, scale, width float64, text string) exportTextBlock {
	sz := max(1, int(math.Round(size*scale)))
	asc, desc, step := size*.9, size*.3, size*1.2
	for _, r := range text + "Mg" {
		if f := exportFontFace(chrome, sz, r); f != nil {
			m := f.Metrics()
			asc = max(asc, float64(m.Ascent)/64/scale)
			desc = max(desc, float64(m.Descent)/64/scale)
			step = max(step, float64(m.Height)/64/scale)
		}
	}
	// Ceiling protects both glyph descent and independent fractional baseline
	// rounding. The 2px breathing room prevents a divider touching descenders.
	asc = math.Ceil(asc)
	step = math.Ceil(max(step, asc+desc)) + 2
	measure := func(v string) float64 { return chromeMeasure(chrome, v, sz) / scale }
	var lines []string
	for _, paragraph := range strings.Split(text, "\n") {
		rs := []rune(paragraph)
		if len(rs) == 0 {
			lines = append(lines, "")
			continue
		}
		for len(rs) > 0 {
			n, lastSpace := 0, -1
			used := 0.
			for n < len(rs) {
				cw := measure(string(rs[n]))
				if n > 0 && used+cw > max(1, width-2) {
					break
				}
				used += cw
				if unicode.IsSpace(rs[n]) {
					lastSpace = n
				}
				n++
			}
			// Prefer a word boundary, but CJK and long file extensions can wrap at
			// any character. Render the entire risk warning rather than truncating.
			if n < len(rs) && lastSpace > 0 {
				n = lastSpace + 1
			}
			if n == 0 {
				n = 1
			}
			lines = append(lines, strings.TrimSpace(string(rs[:n])))
			rs = rs[n:]
			for len(rs) > 0 && unicode.IsSpace(rs[0]) {
				rs = rs[1:]
			}
		}
	}
	return exportTextBlock{lines, size, asc, step, scale}
}
func (s *Session) inspectorText(width float64, text string) exportTextBlock {
	return exportBlock(s.ChromeFont, s.exportFontSize(), s.exportFontScale(), width, text)
}

// w/h here use the uncollapsed Classic chrome coordinates, just like
// Session.buttons and drawChrome. Header tabs and footer remain fixed.
func (s *Session) exportInspector(w, h float64) exportInspectorLayout {
	rw := s.rightW()
	x := w - rw + 12
	width := rw - 24
	if width <= 0 {
		return exportInspectorLayout{}
	}
	top, bottom := 104., h-footerH-8
	var raw []Button
	var texts []exportTextRow
	y := top
	textAt := func(at float64, label string, muted, heading bool) {
		y = max(y, at)
		block := s.inspectorText(width, label)
		height := block.height()
		if heading {
			height += 4
		}
		texts = append(texts, exportTextRow{Rect{x, y, width, height}, block, muted, heading})
		y += height + 4
	}
	controls := func(at float64, split bool, args ...Button) {
		y = max(y, at)
		bw := width
		if split {
			bw = (width - 2) / 2
		}
		height := 29.
		for _, a := range args {
			height = max(height, s.inspectorText(bw-10, a.Label).height()+8)
		}
		for i, a := range args {
			a.R = Rect{x + float64(i)*(bw+2), y, bw, height}
			raw = append(raw, a)
		}
		y += height + 4
	}
	btn := func(id, label string, active, disabled bool) Button {
		return Button{ID: id, Label: label, Active: active, Disabled: disabled}
	}
	no := len(s.Selected) == 0
	textAt(113, s.tr("Image crop", "导出范围"), false, true)
	controls(140, true, btn("export:drawing", s.tr("Drawing", "图形范围"), !s.ExportPaper && !s.ExportSelection, false), btn("export:paper", s.tr("Paper", "整张纸"), s.ExportPaper, false))
	textAt(175, s.tr("Background (light)", "背景（浅色）"), false, true)
	controls(200, false, btn("export:transparent", s.tr("Transparent background", "透明背景"), s.ExportTransparent, false))
	textAt(234, s.tr("Border width", "边距宽度"), false, true)
	controls(259, false, btn("export:border", s.tr("Border ", "边距 ")+strconv.Itoa(s.ExportBorder)+" px", false, false))
	controls(300, false, btn("export:selection", s.tr("Selected artwork", "选区图形"), s.ExportSelection, no))
	dims := s.tr("Select artwork / check crop", "请选择图形 / 检查范围")
	if r, e := s.exportRect(); e == nil {
		dims = fmt.Sprintf("%.0f × %.0f px", r.W, r.H)
	}
	textAt(332, dims, false, false)
	controls(350, true, btn("export:svg", "SVG", false, s.Path == ""), btn("export:png", "PNG", false, s.Path == ""))
	controls(385, false, btn("export:editable-svg", s.tr("Editable SVG (page)", "可编辑 SVG（当前页）"), false, s.Path == ""))
	controls(420, false, btn("export:editable-png", s.tr("Editable PNG (all pages)", "可编辑 PNG（所有页）"), false, s.Path == ""))
	// Both risk notes follow all buttons. They have separate measured rows and
	// are fully available by scrolling, including large/translated font text.
	textAt(453, s.tr("Editable SVG includes the current page; editable PNG includes every page.", "可编辑 SVG 包含当前页；可编辑 PNG 包含所有页。"), true, false)
	textAt(y, s.tr("Hidden data stays embedded. Not redacted.", "隐藏数据仍嵌入，非脱敏图。"), true, false)
	end := y
	overflow := end > bottom
	scrollH := 0.
	if overflow && bottom-top > 66 {
		scrollH = math.Max(29, s.inspectorText(width/2-8, "▲").height()+6) + 4
		bottom -= scrollH
	}
	if bottom < top {
		bottom = top
	}
	maximum := max(0, end-bottom)
	if math.IsNaN(s.ExportScroll) || math.IsInf(s.ExportScroll, 0) {
		s.ExportScroll = 0
	}
	s.ExportScroll = max(0, min(maximum, s.ExportScroll))
	out := exportInspectorLayout{viewport: Rect{x, top, width, bottom - top}, maxScroll: maximum}
	for _, b := range raw {
		b.R.Y -= s.ExportScroll
		if b.R.Y >= top-.001 && b.R.Y+b.R.H <= bottom+.001 {
			out.buttons = append(out.buttons, b)
		}
	}
	// A wrapped multiline button is never half drawn or hit-testable. Notes
	// can scroll one line at a time, but only complete visible lines are drawn.
	for _, t := range texts {
		t.R.Y -= s.ExportScroll
		if t.R.Y+t.R.H >= top && t.R.Y <= bottom {
			out.texts = append(out.texts, t)
		}
	}
	if scrollH > 0 {
		y := bottom + 4
		bw := (width - 2) / 2
		out.buttons = append(out.buttons, Button{"export:scrollUp", "▲", Rect{x, y, bw, scrollH - 4}, false, s.ExportScroll <= .01}, Button{"export:scrollDown", "▼", Rect{x + bw + 2, y, bw, scrollH - 4}, false, s.ExportScroll >= maximum-.01})
	}
	return out
}

func (s *Session) exportScrollStep() float64 {
	return max(1, min(70, (s.LayoutH+s.chromeOffset()-footerH-144)/2))
}
func (s *Session) scrollExport(d float64) {
	if s.NativeUI || s.NativeDescriptors || s.PropertyTab != "export" || s.Doc == nil || math.IsNaN(d) || math.IsInf(d, 0) {
		return
	}
	limit := s.exportScrollStep()
	s.ExportScroll += max(-limit, min(limit, d))
	s.exportInspector(s.LayoutW, s.LayoutH+s.chromeOffset())
}

func drawExportBlock(p Painter, r Rect, viewport Rect, block exportTextBlock, c color.NRGBA, center bool) {
	for i, line := range block.lines {
		top := r.Y + float64(i)*block.step
		if top < viewport.Y-.001 || top+block.step > viewport.Y+viewport.H+.001 {
			continue
		}
		x := r.X
		if center {
			sz := max(1, int(math.Round(block.size*block.scale)))
			x += (r.W - chromeMeasure(p.chrome, line, sz)/block.scale) / 2
		}
		// textRaw uses the same physical font size as exportBlock.
		p.textRaw(x, top+block.ascent, block.size, line, c)
	}
}
func drawExportInspector(p Painter, l exportInspectorLayout, fg, muted, line color.NRGBA) {
	for _, t := range l.texts {
		col := fg
		if t.muted {
			col = muted
		}
		drawExportBlock(p, t.R, l.viewport, t.text, col, false)
		y := t.R.Y + t.R.H - 1
		if t.heading && y >= l.viewport.Y && y < l.viewport.Y+l.viewport.H {
			p.line(Pt{t.R.X, y}, Pt{t.R.X + t.R.W, y}, .7, line)
		}
	}
}
func drawExportButtonText(p Painter, s *Session, b Button, c color.NRGBA) {
	block := s.inspectorText(b.R.W-10, b.Label)
	// Vertical center uses measured ascent/descent, not a fractional guess.
	r := Rect{b.R.X + 5, b.R.Y + (b.R.H-block.height())/2, b.R.W - 10, block.height()}
	drawExportBlock(p, r, b.R, block, c, true)
}

package main

import (
	"image/color"
	"math"
	"strconv"
	"strings"
)

var paperPresets = map[string]Pt{"A4": {827, 1169}, "A3": {1169, 1654}, "Letter": {850, 1100}, "16:9": {1600, 900}, "16:10": {1920, 1200}, "4:3": {1600, 1200}}

func validHexColor(v string) bool {
	if len(v) != 7 || v[0] != '#' {
		return false
	}
	_, e := strconv.ParseUint(v[1:], 16, 24)
	return e == nil
}
func pageGrid(p *Page) bool    { v := p.Model.get("grid"); return v != "0" && v != "false" }
func pageVisible(p *Page) bool { v := p.Model.get("page"); return v != "0" && v != "false" }
func gridSpacing(p *Page) float64 {
	return math.Max(1, math.Min(1000, num(p.Model.get("gridSize"), 10)))
}
func paperSize(p *Page) Pt {
	return Pt{math.Max(1, math.Min(1e6, num(p.Model.get("pageWidth"), 827))), math.Max(1, math.Min(1e6, num(p.Model.get("pageHeight"), 1169)))}
}
func paperWorld(p *Page) Rect {
	q := paperSize(p)
	scale := math.Max(.01, math.Min(100, num(p.Model.get("pageScale"), 1)))
	return Rect{0, 0, q.X * scale, q.Y * scale}
}
func pageBackground(p *Page) color.NRGBA {
	v := strings.TrimSpace(p.Model.get("background"))
	// The original editor also serializes a light/dark pair. Our neutral
	// native UI uses the light member; the untouched pair remains in XML.
	if strings.HasPrefix(v, "light-dark(") && strings.HasSuffix(v, ")") {
		parts := strings.Split(v[len("light-dark("):len(v)-1], ",")
		if len(parts) == 2 {
			v = strings.TrimSpace(parts[0])
		}
	}
	if validHexColor(v) {
		return parseColor(v, white)
	}
	return white
}
func (s *Session) syncPageGrid() { s.Grid = pageGrid(s.page()) }
func (s *Session) fitPaper() {
	r := s.canvasRect()
	q := paperWorld(s.page())
	if q.W <= 0 || q.H <= 0 {
		return
	}
	s.Zoom = math.Max(.000001, math.Min(2, math.Min(math.Max(40, r.W-48)/q.W, math.Max(40, r.H-48)/q.H)))
	s.PanX = r.X + (r.W-q.W*s.Zoom)/2
	s.PanY = r.Y + (r.H-q.H*s.Zoom)/2
}
func intersection(a, b Rect) Rect {
	x, y := math.Max(a.X, b.X), math.Max(a.Y, b.Y)
	return Rect{x, y, math.Max(0, math.Min(a.X+a.W, b.X+b.W)-x), math.Max(0, math.Min(a.Y+a.H, b.Y+b.H)-y)}
}
func pageGridColors(bg color.NRGBA) (color.NRGBA, color.NRGBA) {
	if bg == white {
		return gridMinor, gridMajor
	}
	t := float64(0)
	if .2126*float64(bg.R)+.7152*float64(bg.G)+.0722*float64(bg.B) < 100 {
		t = 255
	}
	mix := func(f float64) color.NRGBA {
		return color.NRGBA{uint8(math.Round(float64(bg.R)*(1-f) + t*f)), uint8(math.Round(float64(bg.G)*(1-f) + t*f)), uint8(math.Round(float64(bg.B)*(1-f) + t*f)), 255}
	}
	return mix(.055), mix(.12)
}
func drawPageGrid(p Painter, s *Session, r Rect) {
	if r.W <= 0 || r.H <= 0 || !s.Grid || s.Zoom < .03 {
		return
	}
	minor, major := pageGridColors(pageBackground(s.page()))
	step := gridSpacing(s.page()) * s.Zoom
	// A small grid at far zoom is thinned with an integer power-of-two
	// multiple, never changing world-coordinate snap spacing.
	for step < 4 {
		step *= 2
	}
	for i := int(math.Ceil((r.X - s.PanX) / step)); ; i++ {
		x := s.PanX + float64(i)*step
		if x > r.X+r.W {
			break
		}
		c := minor
		if i%5 == 0 {
			c = major
		}
		p.rect(Rect{x, r.Y, math.Min(1, r.X+r.W-x), r.H}, c)
	}
	for i := int(math.Ceil((r.Y - s.PanY) / step)); ; i++ {
		y := s.PanY + float64(i)*step
		if y > r.Y+r.H {
			break
		}
		c := minor
		if i%5 == 0 {
			c = major
		}
		p.rect(Rect{r.X, y, r.W, math.Min(1, r.Y+r.H-y)}, c)
	}
}
func drawPageBackdrop(p Painter, s *Session, r Rect) {
	color := pageBackground(s.page())
	// Infinite view fills only the viewport. With paper enabled display
	// the first paper bounds at world origin, but do not clip off-paper
	// shapes or allocate a separate paper-sized image.
	if !pageVisible(s.page()) {
		p.rect(r, color)
		drawPageGrid(p, s, r)
		return
	}
	p.rect(r, workspacePalette(s.WorkspaceTheme).backdrop)
	area := s.screenRect(paperWorld(s.page()))
	clip := intersection(area, r)
	if clip.W > 0 && clip.H > 0 {
		p.rect(clip, color)
		drawPageGrid(p, s, clip)
	}
	// Paper border, clipped to visible canvas.
	for _, q := range []Rect{{area.X, area.Y, area.W, 1}, {area.X, area.Y + area.H, area.W, 1}, {area.X, area.Y, 1, area.H}, {area.X + area.W, area.Y, 1, area.H}} {
		v := intersection(q, r)
		if v.W > 0 && v.H > 0 {
			p.rect(v, workspacePalette(s.WorkspaceTheme).line)
		}
	}
}
func (s *Session) pageAction(id string) bool {
	switch id {
	case "fitPaper":
		s.fitPaper()
		return true
	case "pageView":
		s.change(func() {
			v := "1"
			if pageVisible(s.page()) {
				v = "0"
			}
			s.page().Model.set("page", v)
		})
		return true
	case "page:portrait", "page:landscape":
		s.change(func() {
			q := paperSize(s.page())
			if (id == "page:portrait" && q.X > q.Y) || (id == "page:landscape" && q.X < q.Y) {
				q.X, q.Y = q.Y, q.X
			}
			s.page().Model.set("pageWidth", fmtNum(q.X))
			s.page().Model.set("pageHeight", fmtNum(q.Y))
		})
		return true
	}
	if strings.HasPrefix(id, "paper:") {
		if q, ok := paperPresets[strings.TrimPrefix(id, "paper:")]; ok {
			s.change(func() {
				old := paperSize(s.page())
				if old.X > old.Y && q.X < q.Y || old.X < old.Y && q.X > q.Y {
					q.X, q.Y = q.Y, q.X
				}
				s.page().Model.set("pageWidth", fmtNum(q.X))
				s.page().Model.set("pageHeight", fmtNum(q.Y))
			})
		}
		return true
	}
	if strings.HasPrefix(id, "pageInput:") {
		key := strings.TrimPrefix(id, "pageInput:")
		if s.ReadOnly {
			return true
		}
		var value string
		q := paperSize(s.page())
		switch key {
		case "pageWidth":
			value = fmtNum(q.X)
		case "pageHeight":
			value = fmtNum(q.Y)
		case "gridSize":
			value = fmtNum(gridSpacing(s.page()))
		case "background":
			value = s.page().Model.get("background")
			if value == "" {
				value = "none"
			}
		default:
			return true
		}
		s.Ask = &Ask{Kind: "pageInput:" + key, Value: value, Page: s.Page, Rev: s.Version}
		return true
	}
	return false
}
func (s *Session) pageInput(key, val, old string) bool {
	if s.ReadOnly {
		return false
	}
	val = strings.TrimSpace(val)
	if val == old {
		return true
	}
	if key == "background" {
		if !validHexColor(val) && !strings.EqualFold(val, "none") {
			s.Message = s.tr("Enter #RRGGBB or none", "请输入 #RRGGBB 或 none")
			return false
		}
		s.change(func() {
			bg := strings.ToLower(val)
			// Replacing the light color of an existing light/dark pair should
			// not silently discard its separately provided dark color.
			if validHexColor(bg) && strings.HasPrefix(old, "light-dark(") && strings.HasSuffix(old, ")") {
				parts := strings.Split(old[len("light-dark("):len(old)-1], ",")
				if len(parts) == 2 && validHexColor(strings.TrimSpace(parts[1])) {
					bg = "light-dark(" + bg + "," + strings.TrimSpace(parts[1]) + ")"
				}
			}
			s.page().Model.set("background", bg)
		})
		return true
	}
	n, e := strconv.ParseFloat(val, 64)
	maxValue := 1e6
	if key == "gridSize" {
		maxValue = 1000
	} else if key != "pageWidth" && key != "pageHeight" {
		return false
	}
	if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 1 || n > maxValue {
		s.Message = s.tr("Invalid page dimension or grid spacing", "无效页面尺寸或网格间距")
		return false
	}
	s.change(func() { s.page().Model.set(key, fmtNum(n)) })
	return true
}

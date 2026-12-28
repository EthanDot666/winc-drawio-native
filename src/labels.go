package main

import (
	"html"
	"image"
	"image/color"
	"image/draw"
	"math"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	fontBold      = 1
	fontItalic    = 2
	fontUnderline = 4
	fontStrike    = 8
	maxLabelRunes = 500
)

type labelStyle struct {
	Bits  int
	Size  float64
	Color color.NRGBA
}
type labelRun struct {
	Text  string
	Style labelStyle
}

func fontBits(st map[string]string) int {
	n, _ := strconv.Atoi(st["fontStyle"])
	return n
}
func alignment(st map[string]string, key, fallback string) string {
	if v := st[key]; v != "" {
		return v
	}
	return fallback
}
func literalLabel(v string) string {
	n := 0
	for i := range v {
		if n >= maxLabelRunes {
			return v[:i] + "…"
		}
		n++
	}
	return v
}

var richTag = regexp.MustCompile(`(?is)<!--.*?-->|<(?:[^>"']|"[^"]*"|'[^']*')*>`)
var richAttr = regexp.MustCompile(`(?i)([a-z][a-z0-9_-]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)

// Basic label interchange is deliberately not an HTML interpreter. The official
// editor uses plain text plus <div> and <br> for ordinary line breaks. Only
// attribute-free, balanced divs and br tags enter the shared export layout.
func basicLabelText(value string, markup bool) (string, bool) {
	if len(value) > 65536 {
		return "", false
	}
	if !markup {
		return strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n"), true
	}
	var b strings.Builder
	depth := 0
	generatedBreak := false
	appendText := func(t string) bool {
		if strings.ContainsAny(t, "<>") {
			return false
		}
		if t != "" {
			b.WriteString(html.UnescapeString(t))
			generatedBreak = false
		}
		return true
	}
	pos := 0
	for _, loc := range richTag.FindAllStringIndex(value, -1) {
		if !appendText(value[pos:loc[0]]) {
			return "", false
		}
		switch strings.ToLower(strings.TrimSpace(value[loc[0]:loc[1]])) {
		case "<div>":
			if depth != 0 {
				return "", false
			}
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
				b.WriteByte('\n')
			}
			depth = 1
			generatedBreak = false
		case "</div>":
			if depth != 1 {
				return "", false
			}
			if !strings.HasSuffix(b.String(), "\n") {
				b.WriteByte('\n')
				generatedBreak = true
			}
			depth = 0
		case "<br>", "<br/>", "<br />":
			b.WriteByte('\n')
			generatedBreak = false
		default:
			return "", false
		}
		pos = loc[1]
	}
	if depth != 0 || !appendText(value[pos:]) {
		return "", false
	}
	t := b.String()
	if generatedBreak {
		t = strings.TrimSuffix(t, "\n")
	}
	return strings.ReplaceAll(strings.ReplaceAll(t, "\r\n", "\n"), "\r", "\n"), true
}

// This bounded, inert preview parser is not an HTML engine. The original value
// is preserved in the model; only text, simple inline styles and line breaks
// are presented. No external resources, links, CSS rules or scripts execute.
func parseLabel(v string, base labelStyle, markup bool) []labelRun {
	if text, ok := basicLabelText(v, markup); ok {
		return []labelRun{{literalLabel(text), base}}
	}
	if !markup {
		return []labelRun{{literalLabel(v), base}}
	}
	v = v[:min(len(v), 65536)]
	type entry struct {
		tag   string
		style labelStyle
	}
	stack := []entry{{"", base}}
	out := []labelRun{}
	left := maxLabelRunes
	skip := ""
	add := func(t string, st labelStyle) {
		if left <= 0 || t == "" {
			return
		}
		r := []rune(html.UnescapeString(t))
		if len(r) > left {
			r = append(r[:left], '…')
			left = 0
		} else {
			left -= len(r)
		}
		t = string(r)
		if len(out) > 0 && out[len(out)-1].Style == st {
			out[len(out)-1].Text += t
		} else {
			out = append(out, labelRun{t, st})
		}
	}
	pos := 0
	for _, m := range richTag.FindAllStringIndex(v, -1) {
		if left <= 0 {
			break
		}
		st := stack[len(stack)-1].style
		if skip == "" {
			add(v[pos:m[0]], st)
		}
		t := strings.TrimSpace(v[m[0]+1 : m[1]-1])
		pos = m[1]
		if t == "" || strings.HasPrefix(t, "!") {
			continue
		}
		closing := strings.HasPrefix(t, "/")
		t = strings.TrimSpace(strings.TrimPrefix(t, "/"))
		fields := strings.Fields(t)
		if len(fields) == 0 {
			continue
		}
		name := strings.ToLower(fields[0])
		name = strings.TrimSuffix(name, "/")
		if skip != "" {
			if closing && name == skip {
				skip = ""
			}
			continue
		}
		if !closing && (name == "script" || name == "style") {
			skip = name
			continue
		}
		if closing {
			if name == "div" || name == "p" {
				add("\n", st)
			}
			for i := len(stack) - 1; i > 0; i-- {
				if stack[i].tag == name {
					stack = stack[:i]
					break
				}
			}
			continue
		}
		if (name == "div" || name == "p") && len(out) > 0 && !strings.HasSuffix(out[len(out)-1].Text, "\n") {
			add("\n", st)
		}
		if name == "br" {
			add("\n", st)
			continue
		}
		if name == "img" || name == "hr" || name == "input" || name == "meta" || name == "link" {
			continue
		}
		if name == "b" || name == "strong" {
			st.Bits |= fontBold
		}
		if name == "i" || name == "em" {
			st.Bits |= fontItalic
		}
		if name == "u" {
			st.Bits |= fontUnderline
		}
		if name == "s" || name == "strike" || name == "del" {
			st.Bits |= fontStrike
		}
		for _, a := range richAttr.FindAllStringSubmatch(t, -1) {
			val := a[2] + a[3] + a[4]
			switch strings.ToLower(a[1]) {
			case "color":
				if name == "font" {
					st.Color = labelColor(val, st.Color)
				}
			case "style":
				for _, part := range strings.Split(val, ";") {
					k, v, ok := strings.Cut(part, ":")
					if !ok {
						continue
					}
					v = strings.ToLower(strings.TrimSpace(v))
					switch strings.ToLower(strings.TrimSpace(k)) {
					case "color":
						st.Color = labelColor(v, st.Color)
					case "font-weight":
						if v == "bold" || v == "bolder" || num(v, 0) >= 600 {
							st.Bits |= fontBold
						} else if v == "normal" || num(v, 0) == 400 {
							st.Bits &^= fontBold
						}
					case "font-style":
						if v == "italic" || v == "oblique" {
							st.Bits |= fontItalic
						} else if v == "normal" {
							st.Bits &^= fontItalic
						}
					case "text-decoration", "text-decoration-line":
						if strings.Contains(v, "underline") {
							st.Bits |= fontUnderline
						}
						if strings.Contains(v, "line-through") {
							st.Bits |= fontStrike
						}
						if v == "none" {
							st.Bits &^= fontUnderline | fontStrike
						}
					}
				}
			}
		}
		if len(stack) < 48 && !strings.HasSuffix(t, "/") {
			stack = append(stack, entry{name, st})
		}
	}
	if skip == "" && left > 0 {
		add(v[pos:], stack[len(stack)-1].style)
	}
	// Block closing tags contribute a break, but shouldn't force a blank final line.
	for len(out) > 0 {
		i := len(out) - 1
		out[i].Text = strings.TrimSuffix(out[i].Text, "\n")
		if out[i].Text != "" {
			break
		}
		out = out[:i]
	}
	return out
}
func labelColor(v string, c color.NRGBA) color.NRGBA {
	v = strings.TrimSpace(strings.ToLower(v))
	if strings.HasPrefix(v, "rgb(") && strings.HasSuffix(v, ")") {
		p := strings.Split(v[4:len(v)-1], ",")
		if len(p) == 3 {
			r := []uint8{}
			for _, n := range p {
				i, e := strconv.Atoi(strings.TrimSpace(n))
				if e != nil || i < 0 || i > 255 {
					return c
				}
				r = append(r, uint8(i))
			}
			return color.NRGBA{r[0], r[1], r[2], 255}
		}
	}
	if len(v) == 4 && v[0] == '#' {
		v = "#" + strings.Repeat(v[1:2], 2) + strings.Repeat(v[2:3], 2) + strings.Repeat(v[3:4], 2)
	}
	switch v {
	case "black":
		return color.NRGBA{0, 0, 0, 255}
	case "white":
		return white
	case "red":
		return color.NRGBA{255, 0, 0, 255}
	case "blue":
		return color.NRGBA{0, 0, 255, 255}
	case "green":
		return color.NRGBA{0, 128, 0, 255}
	}
	return parseColor(v, c)
}

var styledFonts = map[int]*opentype.Font{}
var styledFaces = map[[2]int]font.Face{}

func styledFace(st labelStyle, sz int, r rune) font.Face {
	n := st.Bits & (fontBold | fontItalic)
	sz = max(7, min(128, sz))
	if n != 0 {
		f := styledFonts[n]
		if f == nil {
			d := gobold.TTF
			if n == fontItalic {
				d = goitalic.TTF
			} else if n == fontBold|fontItalic {
				d = gobolditalic.TTF
			}
			f, _ = opentype.Parse(d)
			styledFonts[n] = f
		}
		key := [2]int{n, sz}
		face := styledFaces[key]
		if face == nil && f != nil {
			if len(styledFaces) >= 48 {
				for k, v := range styledFaces {
					v.Close()
					delete(styledFaces, k)
				}
			}
			face, _ = opentype.NewFace(f, &opentype.FaceOptions{Size: float64(sz), DPI: 72, Hinting: font.HintingFull})
			if face != nil {
				styledFaces[key] = face
			}
		}
		if face != nil {
			if _, ok := face.GlyphAdvance(r); ok {
				return face
			}
		}
	}
	a := getFaces(sz)
	if len(a) == 0 {
		return nil
	}
	return glyphFace(a, r)
}

type labelGlyph struct {
	r     rune
	st    labelStyle
	width float64
}
type labelLine struct {
	glyphs []labelGlyph
	width  float64
}

func layoutLabel(runs []labelRun, maxw, scale float64, maxLines int) []labelLine {
	ls := []labelLine{{}}
	for _, run := range runs {
		for _, r := range run.Text {
			q := &ls[len(ls)-1]
			if r == '\n' {
				if len(ls) >= maxLines {
					return ls
				}
				ls = append(ls, labelLine{})
				continue
			}
			f := styledFace(run.Style, int(math.Round(run.Style.Size*scale)), r)
			if f == nil {
				continue
			}
			a, _ := f.GlyphAdvance(r)
			w := float64(a) / 64
			if q.width+w > maxw && len(q.glyphs) > 0 {
				if len(ls) >= maxLines {
					return ls
				}
				ls = append(ls, labelLine{})
				q = &ls[len(ls)-1]
			}
			q.glyphs = append(q.glyphs, labelGlyph{r, run.Style, w})
			q.width += w
		}
	}
	return ls
}
func labelLineOrigin(bounds Rect, lines []labelLine, index int, size float64, hAlign, vAlign string) (float64, float64) {
	advance := size * 1.25
	y := bounds.Y + bounds.H/2 - float64(len(lines)-1)*advance/2 + size*.34
	if vAlign == "top" {
		y = bounds.Y + size
	}
	if vAlign == "bottom" {
		y = bounds.Y + bounds.H - float64(len(lines)-1)*advance - size*.18
	}
	x := bounds.X + (bounds.W-lines[index].width)/2
	if hAlign == "left" {
		x = bounds.X
	}
	if hAlign == "right" {
		x = bounds.X + bounds.W - lines[index].width
	}
	return x, y + float64(index)*advance
}

func drawLabelLines(dst draw.Image, bounds image.Rectangle, lines []labelLine, size, scale float64, hAlign, vAlign string) {
	r := Rect{float64(bounds.Min.X), float64(bounds.Min.Y), float64(bounds.Dx()), float64(bounds.Dy())}
	for i, l := range lines {
		x, y := labelLineOrigin(r, lines, i, size*scale, hAlign, vAlign)
		for _, g := range l.glyphs {
			f := styledFace(g.st, int(math.Round(g.st.Size*scale)), g.r)
			if f != nil {
				d := font.Drawer{Dst: dst, Src: image.NewUniform(g.st.Color), Face: f, Dot: fixed.P(int(math.Round(x)), int(math.Round(y)))}
				d.DrawString(string(g.r))
				for _, b := range []int{fontUnderline, fontStrike} {
					if g.st.Bits&b == 0 {
						continue
					}
					yy := y + size*scale*.13
					if b == fontStrike {
						yy = y - size*scale*.32
					}
					draw.Draw(dst, image.Rect(int(x), int(yy), int(math.Ceil(x+g.width)), int(yy)+max(1, int(size*scale/13))), image.NewUniform(g.st.Color), image.Point{}, draw.Over)
				}
			}
			x += g.width
		}
	}
}
func (p Painter) cellLabel(r Rect, size float64, value string, st map[string]string, angle float64) {
	if value == "" || r.W <= 0 || r.H <= 0 {
		return
	}
	base := labelStyle{fontBits(st), size, labelColor(st["fontColor"], ink)}
	h, v := alignment(st, "align", "center"), alignment(st, "verticalAlign", "middle")
	markup := st["html"] == "1"
	if base.Bits == 0 && h == "center" && v == "middle" && angle == 0 && !strings.ContainsAny(value, "\r\n") && (!markup || !strings.ContainsAny(value, "<&")) {
		text := literalLabel(value)
		w := measure(text, int(math.Round(size*p.scale))) / p.scale
		if w <= r.W {
			p.text(r.X+(r.W-w)/2, r.Y+r.H/2+size*.34, size, text, base.Color)
			return
		}
	}
	runs := parseLabel(value, base, markup)
	x, y := p.point(r.X, r.Y)
	x2, y2 := p.point(r.X+r.W, r.Y+r.H)
	w, ht := x2-x, y2-y
	if w <= 0 || ht <= 0 {
		return
	}
	ls := layoutLabel(runs, r.W*p.scale, p.scale, max(1, min(8, int(r.H/(size*1.25)))))
	bounds := image.Rect(x, y, x+w, y+ht)
	// Rotation of labels is separate from shape direction and mirrors; raster
	// allocation is capped, and the ordinary centered fast path is unchanged.
	if angle == 0 || w > 2048 || ht > 2048 || w*ht > 512*1024 {
		drawLabelLines(p.rgba, bounds, ls, size, p.scale, h, v)
		return
	}
	tmp := image.NewRGBA(image.Rect(0, 0, w, ht))
	drawLabelLines(tmp, tmp.Bounds(), ls, size, p.scale, h, v)
	cx, cy := float64(x)+float64(w)/2, float64(y)+float64(ht)/2
	sin, cos := math.Sincos(angle * math.Pi / 180)
	hw, hh := (math.Abs(cos)*float64(w)+math.Abs(sin)*float64(ht))/2, (math.Abs(sin)*float64(w)+math.Abs(cos)*float64(ht))/2
	clip := image.Rect(int(math.Floor(cx-hw)), int(math.Floor(cy-hh)), int(math.Ceil(cx+hw)), int(math.Ceil(cy+hh))).Intersect(p.rgba.Bounds())
	for yy := clip.Min.Y; yy < clip.Max.Y; yy++ {
		for xx := clip.Min.X; xx < clip.Max.X; xx++ {
			dx, dy := float64(xx)+.5-cx, float64(yy)+.5-cy
			sx, sy := dx*cos+dy*sin+float64(w)/2-.5, -dx*sin+dy*cos+float64(ht)/2-.5
			ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(ix), sy-float64(iy)
			// Bilinear sampling premultiplied RGBA avoids jagged rotated glyphs.
			var ar, ag, ab, aa float64
			for j := 0; j < 2; j++ {
				for i := 0; i < 2; i++ {
					q := tmp.RGBAAt(ix+i, iy+j)
					wx, wy := 1-fx, 1-fy
					if i == 1 {
						wx = fx
					}
					if j == 1 {
						wy = fy
					}
					weight := wx * wy
					ar += float64(q.R) * weight
					ag += float64(q.G) * weight
					ab += float64(q.B) * weight
					aa += float64(q.A) * weight
				}
			}
			a := color.RGBA{uint8(math.Round(ar)), uint8(math.Round(ag)), uint8(math.Round(ab)), uint8(math.Round(aa))}
			if a.A == 0 {
				continue
			}

			b := p.rgba.RGBAAt(xx, yy)
			k := uint32(255 - a.A)
			p.rgba.SetRGBA(xx, yy, color.RGBA{a.R + uint8(uint32(b.R)*k/255), a.G + uint8(uint32(b.G)*k/255), a.B + uint8(uint32(b.B)*k/255), a.A + uint8(uint32(b.A)*k/255)})
		}
	}
}

package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

var (
	white       = color.NRGBA{255, 255, 255, 255}
	ink         = color.NRGBA{30, 41, 59, 255}
	muted       = color.NRGBA{100, 116, 139, 255}
	border      = color.NRGBA{203, 213, 225, 255}
	panel       = color.NRGBA{248, 250, 252, 255}
	blue        = color.NRGBA{37, 99, 235, 255}
	pale        = color.NRGBA{225, 236, 255, 255}
	transparent = color.NRGBA{}
)

type Painter struct {
	chrome *chromeTypography
	im     *image.NRGBA
	// All output pixels are opaque: RGBA and NRGBA have identical memory
	// representations at alpha=255. Alias the single raster for vector/text
	// fast paths, without allocating a second frame.
	rgba           *image.RGBA
	scratch        *vector.Rasterizer
	scale          float64
	ox, oy         int
	opacityScratch *[]byte
}

func newPainter(im *image.NRGBA, scale float64) Painter {
	return Painter{im: im, rgba: &image.RGBA{Pix: im.Pix, Stride: im.Stride, Rect: im.Rect}, scratch: &vector.Rasterizer{}, scale: scale, opacityScratch: new([]byte)}
}

const retainedRasterPixels = 128 * 1024

func (p Painter) point(x, y float64) (int, int) {
	return int(math.Round(x*p.scale)) - p.ox, int(math.Round(y*p.scale)) - p.oy
}
func (p Painter) rect(r Rect, c color.NRGBA) {
	if c.A == 0 {
		return
	}
	x, y := p.point(r.X, r.Y)
	x2, y2 := p.point(r.X+r.W, r.Y+r.H)
	op := draw.Src
	if c.A != 255 {
		op = draw.Over
	}
	draw.Draw(p.rgba, image.Rect(x, y, x2, y2).Intersect(p.im.Bounds()), image.NewUniform(c), image.Point{}, op)
}
func (p Painter) line(a, b Pt, w float64, c color.NRGBA) {
	if c.A == 0 {
		return
	}
	l := math.Hypot(b.X-a.X, b.Y-a.Y)
	if l < 0.001 {
		p.rect(Rect{a.X - w/2, a.Y - w/2, w, w}, c)
		return
	}
	dx := (b.Y - a.Y) * w / (2 * l)
	dy := (a.X - b.X) * w / (2 * l)
	p.poly([]Pt{{a.X + dx, a.Y + dy}, {b.X + dx, b.Y + dy}, {b.X - dx, b.Y - dy}, {a.X - dx, a.Y - dy}}, c)
}
func (p Painter) poly(pts []Pt, c color.NRGBA) {
	if len(pts) < 3 || c.A == 0 {
		return
	}
	minX, minY, maxX, maxY := pts[0].X, pts[0].Y, pts[0].X, pts[0].Y
	for _, q := range pts {
		minX = math.Min(minX, q.X)
		minY = math.Min(minY, q.Y)
		maxX = math.Max(maxX, q.X)
		maxY = math.Max(maxY, q.Y)
	}
	x0 := int(math.Max(0, math.Floor(minX*p.scale)-float64(p.ox)))
	y0 := int(math.Max(0, math.Floor(minY*p.scale)-float64(p.oy)))
	x1 := int(math.Min(float64(p.im.Bounds().Dx()), math.Ceil(maxX*p.scale)-float64(p.ox)+1))
	y1 := int(math.Min(float64(p.im.Bounds().Dy()), math.Ceil(maxY*p.scale)-float64(p.oy)+1))
	if x1 <= x0 || y1 <= y0 {
		return
	}
	z := p.scratch
	if (x1-x0)*(y1-y0) > retainedRasterPixels {
		z = &vector.Rasterizer{}
	}
	z.Reset(x1-x0, y1-y0)
	for i, q := range pts {
		x, y := float32(q.X*p.scale-float64(x0+p.ox)), float32(q.Y*p.scale-float64(y0+p.oy))
		if i == 0 {
			z.MoveTo(x, y)
		} else {
			z.LineTo(x, y)
		}
	}
	z.ClosePath()
	z.Draw(p.rgba, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{})
}
func (p Painter) stroke(pts []Pt, w float64, c color.NRGBA, close, dash bool) {
	if len(pts) < 2 {
		return
	}
	if close && !dash && c.A > 0 && c.A < 255 && len(pts) >= 3 {
		p.alphaOutlineStroke(pts, w, c)
		return
	}
	n := len(pts) - 1
	if close {
		n++
	}
	for i := 0; i < n; i++ {
		a, b := pts[i], pts[(i+1)%len(pts)]
		if !dash {
			p.line(a, b, w, c)
			continue
		}
		length := math.Hypot(b.X-a.X, b.Y-a.Y)
		if length > 15000 {
			length = 15000
		}
		if length <= 0 {
			continue
		}
		for d := 0.; d < length; d += 10 {
			t, u := d/length, math.Min(1, (d+6)/length)
			p.line(Pt{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t}, Pt{a.X + (b.X-a.X)*u, a.Y + (b.Y-a.Y)*u}, w, c)
		}
	}
}
func rectPts(r Rect) []Pt {
	return []Pt{{r.X, r.Y}, {r.X + r.W, r.Y}, {r.X + r.W, r.Y + r.H}, {r.X, r.Y + r.H}}
}
func shapePts(r Rect, shape string) []Pt {
	if pts, ok := extendedOutline(r, shape); ok {
		return pts
	}
	switch shape {
	case "ellipse":
		var a []Pt
		for i := 0; i < 48; i++ {
			t := float64(i) * math.Pi / 24
			a = append(a, Pt{r.X + r.W/2*(1+math.Cos(t)), r.Y + r.H/2*(1+math.Sin(t))})
		}
		return a
	case "diamond":
		return []Pt{{r.X + r.W/2, r.Y}, {r.X + r.W, r.Y + r.H/2}, {r.X + r.W/2, r.Y + r.H}, {r.X, r.Y + r.H/2}}
	case "triangle":
		return []Pt{{r.X, r.Y}, {r.X + r.W, r.Y + r.H/2}, {r.X, r.Y + r.H}}
	case "hexagon":
		return []Pt{{r.X + r.W*.2, r.Y}, {r.X + r.W*.8, r.Y}, {r.X + r.W, r.Y + r.H/2}, {r.X + r.W*.8, r.Y + r.H}, {r.X + r.W*.2, r.Y + r.H}, {r.X, r.Y + r.H/2}}
	case "note":
		s := math.Min(16, math.Min(r.W, r.H)/3)
		return []Pt{{r.X, r.Y}, {r.X + r.W - s, r.Y}, {r.X + r.W, r.Y + s}, {r.X + r.W, r.Y + r.H}, {r.X, r.Y + r.H}}
	case "round":
		v := math.Min(10, math.Min(r.W, r.H)/4)
		if v < 0 {
			return rectPts(r)
		}
		var pts []Pt
		for k, cent := range []Pt{{r.X + r.W - v, r.Y + v}, {r.X + r.W - v, r.Y + r.H - v}, {r.X + v, r.Y + r.H - v}, {r.X + v, r.Y + v}} {
			for i := 0; i <= 6; i++ {
				t := (float64(k)-1)*math.Pi/2 + float64(i)*math.Pi/12
				pts = append(pts, Pt{cent.X + math.Cos(t)*v, cent.Y + math.Sin(t)*v})
			}
		}
		return pts
	}
	return rectPts(r)
}
func vertexPaintColors(sh string, st map[string]string) (color.NRGBA, color.NRGBA) {
	fill, stroke := parseColor(st["fillColor"], white), parseColor(st["strokeColor"], ink)
	if sh == "text" {
		fill, stroke = parseColor(st["fillColor"], transparent), parseColor(st["strokeColor"], transparent)
	}
	if sh == "freehand" || sh == "closedPolygon" && st["strokeColor"] == "default" {
		stroke = freehandStrokeColor(st)
	}
	return fill, stroke
}
func parseColor(s string, def color.NRGBA) color.NRGBA {
	if s == "none" {
		return transparent
	}
	if len(s) == 7 && s[0] == '#' {
		if v, e := strconv.ParseUint(s[1:], 16, 24); e == nil {
			return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
		}
	}
	return def
}

var fonts []*opentype.Font
var faces = map[int][]font.Face{}

func initFonts() {
	if len(fonts) > 0 {
		return
	}
	paths := []string{}
	if runtime.GOOS == "windows" {
		w := os.Getenv("WINDIR")
		if w == "" {
			w = "C:\\Windows"
		}
		paths = []string{filepath.Join(w, "Fonts", "msyh.ttc"), filepath.Join(w, "Fonts", "simsun.ttc"), filepath.Join(w, "Fonts", "segoeui.ttf")}
	} else {
		paths = []string{"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc", "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"}
	}
	for _, path := range paths {
		if b, e := os.ReadFile(path); e == nil && len(b) < 40<<20 {
			if f, e := opentype.Parse(b); e == nil {
				fonts = append(fonts, f)
			} else if c, e := opentype.ParseCollection(b); e == nil {
				if f, e := c.Font(0); e == nil {
					fonts = append(fonts, f)
				}
			}
		}
	}
	if f, e := opentype.Parse(goregular.TTF); e == nil {
		fonts = append(fonts, f)
	}
}
func getFaces(size int) []font.Face {
	initFonts()
	size = max(7, min(128, size))
	if a := faces[size]; len(a) > 0 {
		return a
	}
	if len(faces) > 32 {
		for k, a := range faces {
			for _, f := range a {
				f.Close()
			}
			delete(faces, k)
		}
	}
	var a []font.Face
	for _, f := range fonts {
		if q, e := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull}); e == nil {
			a = append(a, q)
		}
	}
	faces[size] = a
	return a
}
func glyphFace(a []font.Face, r rune) font.Face {
	for _, f := range a {
		if _, ok := f.GlyphAdvance(r); ok {
			return f
		}
	}
	return a[len(a)-1]
}
func measure(t string, sz int) float64 {
	f := getFaces(sz)
	if len(f) == 0 {
		return 0
	}
	n := fixed.Int26_6(0)
	for _, r := range t {
		a, _ := glyphFace(f, r).GlyphAdvance(r)
		n += a
	}
	return float64(n) / 64
}
func (p Painter) text(x, y, size float64, t string, c color.NRGBA) {
	if p.chrome != nil {
		size = p.chrome.textSize(size, 0)
	}
	p.textRaw(x, y, size, t, c)
}
func (p Painter) textRaw(x, y, size float64, t string, c color.NRGBA) {
	sz := int(math.Round(size * p.scale))
	px, py := p.point(x, y)
	d := font.Drawer{Dst: p.rgba, Src: image.NewUniform(c), Dot: fixed.P(px, py)}
	if p.chrome != nil {
		for _, r := range t {
			if f := p.chrome.face(sz, r); f != nil {
				d.Face = f
				d.DrawString(string(r))
			}
		}
		return
	}
	a := getFaces(sz)
	if len(a) == 0 {
		return
	}
	for _, r := range t {
		d.Face = glyphFace(a, r)
		d.DrawString(string(r))
	}
}
func (p Painter) centered(r Rect, size float64, t string, c color.NRGBA) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	if p.chrome != nil {
		size = p.chrome.textSize(size, math.Max(7, r.H-4))
	}
	sz := int(math.Round(size * p.scale))
	width := func(v string) float64 { return chromeMeasure(p.chrome, v, sz) }
	maxw := r.W * p.scale
	var lines []string
	for _, line := range strings.Split(t, "\n") {
		var b strings.Builder
		w := 0.
		for _, ch := range line {
			cw := width(string(ch))
			if w+cw > maxw && b.Len() > 0 {
				lines = append(lines, b.String())
				b.Reset()
				w = 0
			}
			b.WriteRune(ch)
			w += cw
		}
		lines = append(lines, b.String())
	}
	lim := max(1, min(8, int(r.H/(size*1.25))))
	if len(lines) > lim {
		lines = lines[:lim]
		lines[lim-1] += "…"
	}
	// Trim ellipsis overflow when a larger followed font needs the room.
	if p.chrome != nil {
		for i, l := range lines {
			rs := []rune(l)
			for len(rs) > 0 && width(string(rs)) > maxw {
				rs = rs[:len(rs)-1]
			}
			lines[i] = string(rs)
		}
	}
	y := r.Y + r.H/2 - float64(len(lines)-1)*size*.62 + size*.34
	for _, l := range lines {
		p.textRaw(r.X+(r.W-width(l)/p.scale)/2, y, size, l, c)
		y += size * 1.25
	}
}
func drawShape(c *Cell) (string, bool) { return shapeFromStyle(styleMap(c.Style)) }
func shapeFromStyle(s map[string]string) (string, bool) {
	if strings.HasPrefix(s["shape"], "stencil(") {
		if closedPolygonStyle(s) {
			return "closedPolygon", true
		}
		if freehandStyle(s) {
			return "freehand", true
		}
		return "unknown", false
	}
	if id := identifyLibraryShape(s); id != "" {
		return id, true
	}
	if laneStyle(s) {
		return laneKind(s), true
	}
	switch s["shape"] {
	case "xor":
		return "gateOr", true
	case "or":
		return "gateAnd", true
	case "cylinder", "cylinder3":
		return "cylinder", true
	case "internalStorage":
		return "storage", true
	case "parallelogram", "document", "trapezoid", "cloud", "cube", "process", "step", "tape", "card", "callout", "dataStorage":
		return s["shape"], true
	case "wedgeCallout":
		return "wedge", true
	case "umlActor":
		return "actor", true
	}
	if s["ellipse"] != "" || s["shape"] == "ellipse" {
		return "ellipse", true
	}
	if s["rhombus"] != "" || s["shape"] == "rhombus" {
		return "diamond", true
	}
	if s["triangle"] != "" || s["shape"] == "triangle" {
		return "triangle", true
	}
	if s["hexagon"] != "" || s["shape"] == "hexagon" {
		return "hexagon", true
	}
	if s["shape"] == "note" {
		return "note", true
	}
	if s["text"] == "1" || s["shape"] == "text" {
		return "text", true
	}
	if s["shape"] == "label" && s["image"] == "" && s["indicatorShape"] == "" && s["indicatorImage"] == "" {
		return "rect", true
	}
	if s["shape"] != "" && s["shape"] != "rectangle" {
		return "unknown", false
	}
	if s["rounded"] == "1" {
		return "round", true
	}
	return "rect", true
}
func edgePoint(c *Cell, r Rect, t Pt, st map[string]string, prefix string, orth, guide bool) Pt {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	if x, ok := st[prefix+"X"]; ok {
		if y, ok := st[prefix+"Y"]; ok {
			fx, fy := math.Max(0, math.Min(1, num(x, .5))), math.Max(0, math.Min(1, num(y, .5)))
			dx, dy := num(st[prefix+"Dx"], 0), num(st[prefix+"Dy"], 0)
			if st[prefix+"Perimeter"] == "0" {
				return fixedAnchorRaw(c, r, fx, fy, dx, dy)
			}
			return fixedAnchor(c, r, fx, fy, dx, dy)
		}
	}
	if styleValue(c.Style, "portConstraint") == "eastwest" && !hasTransformStyle(c.Style) {
		if t.X < cx {
			return Pt{r.X, cy}
		}
		return Pt{r.X + r.W, cy}
	}
	if hasTransformStyle(c.Style) || isNewGeneralShapeStyle(c.Style) {
		return shapeRayIntersection(c, r, t)
	}
	dx, dy := t.X-cx, t.Y-cy
	if dx == 0 && dy == 0 {
		return Pt{cx, cy}
	}
	if orth {
		if math.Abs(dx)/math.Max(r.W/2, 1) >= math.Abs(dy)/math.Max(r.H/2, 1) {
			y := cy
			if guide && t.Y >= r.Y && t.Y <= r.Y+r.H {
				y = t.Y
			}
			x := r.W / 2
			sh, _ := drawShape(c)
			v := math.Abs(y-cy) / math.Max(r.H/2, 1)
			if sh == "ellipse" {
				x *= math.Sqrt(math.Max(0, 1-v*v))
			} else if sh == "diamond" {
				x *= math.Max(0, 1-v)
			}
			return Pt{cx + math.Copysign(x, dx), y}
		}
		x := cx
		if guide && t.X >= r.X && t.X <= r.X+r.W {
			x = t.X
		}
		y := r.H / 2
		sh, _ := drawShape(c)
		v := math.Abs(x-cx) / math.Max(r.W/2, 1)
		if sh == "ellipse" {
			y *= math.Sqrt(math.Max(0, 1-v*v))
		} else if sh == "diamond" {
			y *= math.Max(0, 1-v)
		}
		return Pt{x, cy + math.Copysign(y, dy)}
	}
	sh, _ := drawShape(c)
	x, y := math.Abs(dx)/math.Max(r.W/2, 1), math.Abs(dy)/math.Max(r.H/2, 1)
	k := 1 / math.Max(x, y)
	if sh == "ellipse" {
		k = 1 / math.Hypot(x, y)
	}
	if sh == "diamond" {
		k = 1 / (x + y)
	}
	return Pt{cx + dx*k, cy + dy*k}
}
func pointFrom(n *Node) Pt { return Pt{num(n.get("x"), 0), num(n.get("y"), 0)} }
func edgePath(c *Cell, m map[string]*Cell) []Pt {
	var a, b Pt
	hasA, hasB := false, false
	if c.G != nil {
		for _, k := range c.G.Kids {
			if k.Name.Local == "mxPoint" {
				if k.get("as") == "sourcePoint" {
					a = pointFrom(k)
					hasA = true
				}
				if k.get("as") == "targetPoint" {
					b = pointFrom(k)
					hasB = true
				}
			}
		}
	}
	offset := Pt{}
	if pr := m[c.Parent]; pr != nil && pr.Vertex {
		r := absRect(pr, m)
		offset = Pt{r.X, r.Y}
	}
	a.X += offset.X
	a.Y += offset.Y
	b.X += offset.X
	b.Y += offset.Y
	src, dst := m[c.Source], m[c.Target]
	if src != nil {
		r := absRect(src, m)
		a = Pt{r.X + r.W/2, r.Y + r.H/2}
		hasA = true
	}
	if dst != nil {
		r := absRect(dst, m)
		b = Pt{r.X + r.W/2, r.Y + r.H/2}
		hasB = true
	}
	if !hasA || !hasB {
		return nil
	}
	var way []Pt
	if c.G != nil {
		for _, k := range c.G.Kids {
			if k.Name.Local == "Array" && k.get("as") == "points" {
				for _, q := range k.Kids {
					if q.Name.Local == "mxPoint" {
						a := pointFrom(q)
						a.X += offset.X
						a.Y += offset.Y
						way = append(way, a)
					}
				}
			}
		}
	}
	aTo, bTo := b, a
	if len(way) > 0 {
		aTo = way[0]
		bTo = way[len(way)-1]
	}
	st := styleMap(c.Style)
	orth := st["edgeStyle"] == "orthogonalEdgeStyle"
	if src != nil {
		a = edgePoint(src, absRect(src, m), aTo, st, "exit", orth, len(way) > 0)
	}
	if dst != nil {
		b = edgePoint(dst, absRect(dst, m), bTo, st, "entry", orth, len(way) > 0)
	}
	if len(way) == 0 && orth && math.Abs(a.X-b.X) > 1 && math.Abs(a.Y-b.Y) > 1 {
		srcVertical := false
		dstVertical := false
		if src != nil {
			r := absRect(src, m)
			srcVertical = math.Abs(a.Y-r.Y) < .1 || math.Abs(a.Y-r.Y-r.H) < .1
		}
		if dst != nil {
			r := absRect(dst, m)
			dstVertical = math.Abs(b.Y-r.Y) < .1 || math.Abs(b.Y-r.Y-r.H) < .1
		}
		switch {
		case srcVertical && dstVertical:
			mid := (a.Y + b.Y) / 2
			way = []Pt{{a.X, mid}, {b.X, mid}}
		case srcVertical && !dstVertical:
			way = []Pt{{a.X, b.Y}}
		case !srcVertical && dstVertical:
			way = []Pt{{b.X, a.Y}}
		default:
			mid := (a.X + b.X) / 2
			way = []Pt{{mid, a.Y}, {mid, b.Y}}
		}
	}
	path := append(append([]Pt{a}, way...), b)
	if !orth || len(path) < 2 {
		return path
	}
	// Keep stored user waypoints intact, but display every orthogonal segment
	// as horizontal/vertical, including after a waypoint moves off-axis.
	out := []Pt{path[0]}
	vertical := false
	for _, next := range path[1:] {
		prev := out[len(out)-1]
		if math.Abs(prev.X-next.X) > .001 && math.Abs(prev.Y-next.Y) > .001 {
			if vertical {
				out = append(out, Pt{next.X, prev.Y})
				vertical = true
			} else {
				out = append(out, Pt{prev.X, next.Y})
				vertical = false
			}
		} else if prev != next {
			vertical = math.Abs(prev.X-next.X) < .001
		}
		if out[len(out)-1] != next {
			out = append(out, next)
		}
	}
	return out
}
func arrow(p Painter, a, b Pt, c color.NRGBA) {
	d := math.Hypot(b.X-a.X, b.Y-a.Y)
	if d < 1 {
		return
	}
	ux, uy := (b.X-a.X)/d, (b.Y-a.Y)/d
	p.poly([]Pt{b, {b.X - 10*ux + 4*uy, b.Y - 10*uy - 4*ux}, {b.X - 10*ux - 4*uy, b.Y - 10*uy + 4*ux}}, c)
}
func renderFrame(s *Session, w, h int, scale float64) *image.NRGBA {
	return renderFrameInto(s, w, h, scale, nil)
}

func boundedRasterSize(quality string, w, h int) (int, int) {
	budget, maxW, maxH := 4000000.0, 3200.0, 2400.0
	switch quality {
	case "economy":
		budget, maxW, maxH = 2400000, 1920, 1440
	case "sharp":
		budget, maxW, maxH = 8000000, 4096, 4096
	}
	factor := math.Min(1, math.Sqrt(budget/float64(w*h)))
	factor = math.Min(factor, math.Min(maxW/float64(w), maxH/float64(h)))
	w = max(1, int(float64(w)*factor))
	h = max(1, int(float64(h)*factor))
	return w, h
}

// The server serializes canvas frames; one reusable buffer across tabs avoids
// allocating a full 4-9 MiB raster on every pointer event.
func renderFrameInto(s *Session, w, h int, scale float64, reuse *image.NRGBA) *image.NRGBA {
	// Logical sizing remains constant when limiting the raster memory budget.
	if scale <= 0 {
		scale = 1
	}
	logicalW, logicalH := float64(w)/scale, float64(h)/scale
	w, h = boundedRasterSize(s.Quality, w, h)
	im := reuse
	if im == nil || im.Bounds() != image.Rect(0, 0, w, h) {
		im = image.NewNRGBA(image.Rect(0, 0, w, h))
	}
	p := newPainter(im, float64(w)/logicalW)
	p.rect(Rect{0, 0, logicalW, logicalH}, white)
	if s.Doc == nil {
		if !s.NativeUI {
			p.text(20, 45, 14, s.Message, ink)
		}
		return im
	}
	s.FrameGraph = indexGraph(s.page())
	defer func() { s.FrameGraph = nil }()
	s.LayoutW = logicalW
	s.LayoutH = logicalH
	s.initView()
	r := s.canvasRect()
	drawPageBackdrop(p, s, r)
	drawGraph(p, s, r.X+r.W, r.Y+r.H, r.X, r.Y)
	if s.DragMode == "freehand" {
		drawFreehandPreview(p, s, s.FreehandPoints)
	}
	if s.DragMode == "native-draw" {
		p.stroke(shapePts(s.screenRect(s.dragRect()), s.NativeArmed), 1.3, uiAccent, true, true)
	}
	if s.DragMode == "draw" || s.DragMode == "marquee" {
		p.stroke(rectPts(s.screenRect(s.dragRect())), 1.3, uiAccent, true, true)
	}
	if s.DragMode == "palette" && s.PaletteDrag != "" && r.contains(s.Pointer.X, s.Pointer.Y) {
		size := shapeSize(s.PaletteDrag)
		preview := Rect{s.Pointer.X - size.W*s.Zoom/2, s.Pointer.Y - size.H*s.Zoom/2, size.W * s.Zoom, size.H * s.Zoom}
		if flexID(s.PaletteDrag) {
			p.stroke(flexOutline(flexRectPath(preview), styleMap(flexStyle(s.PaletteDrag)), s.Zoom), 1.5, uiAccent, true, true)
		} else {
			p.stroke(shapePts(preview, s.PaletteDrag), 1.5, uiAccent, true, true)
		}
	}
	drawInteraction(p, s)
	if !s.NativeUI {
		drawChrome(p, s, logicalW, logicalH)
	}

	return im
}

func drawGraph(p Painter, s *Session, logicalW, logicalH, minX, minY float64) {
	g := s.graph()
	m := g.cells
	for _, c := range g.order {
		if !g.visible[c.ID] {
			continue
		}
		if c.Edge {
			pts := edgeDisplayPath(c, g)
			if len(pts) < 2 {
				continue
			}
			// Compute label geometry before converting the route to viewport pixels.
			st := styleMap(c.Style)
			labelBox := Rect{}
			labelSize := limit(num(st["fontSize"], 12), 7, 65)
			if c.Value != "" {
				labelBox = s.screenRect(edgeLabelRect(c, pts, labelSize, st))
			}
			for i, q := range pts {
				pts[i] = s.screen(q)
			}
			col := parseColor(st["strokeColor"], ink)
			if s.Selected[c.ID] && g.editable(c.ID) {
				col = blue
			}
			sw := math.Max(1, math.Min(12, num(st["strokeWidth"], 1)*s.Zoom))
			overall, _, lineOpacity := shapeOpacity(st)
			if flexCell(c) {
				if outline := flexOutline(pts, st, s.Zoom); outline != nil {
					overall, fo, so := shapeOpacity(st)
					fill := parseColor(st["fillColor"], white)
					paint := func(q Painter, alpha float64) {
						q.poly(outline, alphaColor(fill, fo*alpha))
						q.styleStroke(outline, sw, alphaColor(col, so*alpha), true, st, false)
					}
					if overall < 1 && st["opacityGroup"] == "1" {
						br := polyBounds(outline)
						margin := sw + 3
						p.withOpacity(Rect{br.X - margin, br.Y - margin, br.W + 2*margin, br.H + 2*margin}, overall, paint)
					} else {
						paint(p, overall)
					}
					if c.Value != "" {
						p.cellLabel(labelBox, labelSize*s.Zoom, c.Value, st, 0)
					}
					continue
				}
			}
			m0, m1 := edgeMarker(pts, st, true, s.Zoom), edgeMarker(pts, st, false, s.Zoom)
			paint := func(q Painter, alpha float64) {
				edgeColor := alphaColor(col, lineOpacity*alpha)
				q.styleStroke(pts, sw, edgeColor, false, st, false)
				drawMarker(q, m0, edgeColor, sw)
				drawMarker(q, m1, edgeColor, sw)
			}
			if overall < 1 && st["opacityGroup"] == "1" {
				br := polyBounds(pts)
				margin := math.Max(80*s.Zoom, sw+3)
				p.withOpacity(Rect{br.X - margin, br.Y - margin, br.W + 2*margin, br.H + 2*margin}, overall, paint)
			} else {
				paint(p, overall)
			}
			if c.Value != "" {
				p.cellLabel(labelBox, labelSize*s.Zoom, c.Value, st, 0)
			}
			continue
		}
		if !c.Vertex {
			continue
		}
		r := s.screenRect(absRect(c, m))
		if r.W <= 0 || r.H <= 0 {
			continue
		}
		if styleValue(c.Style, "shadow") != "1" && !hasTransformStyle(c.Style) && (r.X+r.W < minX || r.Y+r.H < minY || r.X > logicalW || r.Y > logicalH) {
			shape := styleValue(c.Style, "shape")
			if shape != "wedgeCallout" && shape != "umlActor" && styleValue(c.Style, "verticalLabelPosition") != "bottom" {
				continue
			}
		}
		st := styleMap(c.Style)
		sh, ok := shapeFromStyle(st)
		if tablePart(c) && tableVisualSupported(g, c) {
			sh, ok = "rect", true
			tablePaintStyle(g, c, st)
		}
		box := r
		var pts []Pt
		var details [][]Pt
		if shapeTransformed(st) || isNewGeneral(sh) || isLibraryShape(sh) || sh == "freehand" || sh == "closedPolygon" {
			pts, details = transformedShapeScaled(r, sh, st, s.Zoom)
			box = polyBounds(pts)
		}
		if (sh == "actor" || libraryBottomLabel(sh, st)) && c.Value != "" {
			// Labels extend below the nominal actor rectangle.
			size := math.Max(7, math.Min(65, num(st["fontSize"], 12)*s.Zoom))
			lb := generalLabelRect(r, sh, st, size, s.Zoom)
			x, y := math.Min(box.X, lb.X), math.Min(box.Y, lb.Y)
			box = Rect{x, y, math.Max(box.X+box.W, lb.X+lb.W) - x, math.Max(box.Y+box.H, lb.Y+lb.H) - y}
		}
		if st["shadow"] == "1" && plainShadowShape(c, st) {
			box = shadowBounds(r, st, s.Zoom)
		}
		if box.X+box.W < minX || box.Y+box.H < minY || box.X > logicalW || box.Y > logicalH {
			continue
		}
		if pts == nil {
			pts = shapePts(r, sh)
			details = shapeDetails(r, sh)
		}
		if tableParent(c) {
			details = append(details, tableGridLines(g, c, r)...)
		}
		if lane(c) {
			b := directionRect(r, directionAngle(st))
			if d := laneDivider(b, st, s.Zoom); len(d) > 1 {
				transformShapePts(d, r, st)
				details = append(details, d)
			}
		}
		fill, stroke := vertexPaintColors(sh, st)
		if group(c) {
			fill, stroke = transparent, transparent
			ok = true
		}
		if !ok {
			fill = color.NRGBA{255, 247, 237, 255}
			stroke = color.NRGBA{234, 88, 12, 255}
		}
		if st["shadow"] == "1" && plainShadowShape(c, st) {
			drawShadow(p, r, st, s.Zoom)
		}
		overall, fillOpacity, lineOpacity := shapeOpacity(st)
		sw := math.Max(.9, math.Min(12, num(st["strokeWidth"], 1)*s.Zoom))
		inkPts := pts
		if sh == "actor" {
			inkPts = actorInk(r, st)
		}
		paint := func(q Painter, alpha float64) {
			fc, sc := alphaColor(fill, fillOpacity*alpha), alphaColor(stroke, lineOpacity*alpha)
			if sh == "freehand" {
				paintFreehand(q, inkPts, sw, sc, st, s.Zoom)
				return
			}
			if lane(c) && !shapeTransformed(st) {
				head := laneHeadRect(r, st, s.Zoom)
				if head.W > 0 && head.H > 0 {
					q.poly(rectPts(head), fc)
				}
			} else {
				q.poly(inkPts, fc)
			}
			q.styleStroke(inkPts, sw, sc, true, st, !ok)
			for _, d := range details {
				q.styleStroke(d, sw, sc, false, st, false)
			}
		}
		if overall < 1 && st["opacityGroup"] == "1" {
			margin := sw + 3
			p.withOpacity(Rect{box.X - margin, box.Y - margin, box.W + 2*margin, box.H + 2*margin}, overall, paint)
		} else {
			paint(p, overall)
		}
		label := c.Value
		if !ok {
			name := st["shape"]
			if strings.HasPrefix(name, "stencil(") {
				name = "unsupported stencil"
			} else if len(name) > 100 {
				name = "unsupported shape"
			}
			label = "[" + name + "] " + label
		}
		angle := rotationAngle(st) + num(st["textRotation"], 0)
		if st["horizontal"] == "0" {
			angle -= 90
		}
		size := math.Max(7, math.Min(65, num(st["fontSize"], 12)*s.Zoom))
		lb := generalLabelRect(r, sh, st, size, s.Zoom)
		if lane(c) {
			lb = laneLabelRect(r, st, s.Zoom)
			if st["fontStyle"] == "" && sh != "list" {
				st["fontStyle"] = "1"
			}
		}
		p.cellLabel(lb, size, label, st, angle)
		if lane(c) && foldable(g, c) && !s.ReadOnly {
			drawFoldIcon(p, r, c)
		}
		if s.Selected[c.ID] && g.editable(c.ID) {
			outline := rectPts(r)
			rotatePts(outline, r, rotationAngle(st))
			p.stroke(outline, 1.6, blue, true, true)
			if listRow(g, c) {
				if s.only() == c.ID && validListRow(g, c) {
					for _, h := range rowHandles(r) {
						q := h.At
						p.rect(Rect{q.X - 3.5, q.Y - 3.5, 7, 7}, white)
						if s.DragMode == "" && s.Tool == "select" && !s.ReadOnly && s.only() == c.ID && near(s.Pointer, q, 7) {
							drawResizeHint(p, q, h.Name, rotationAngle(st))
						}
						p.stroke(rectPts(Rect{q.X - 3.5, q.Y - 3.5, 7, 7}), 1, blue, true, false)
					}
				}
				continue
			}
			if group(c) || lane(c) || tablePart(c) {
				continue
			}
			for _, h := range transformedHandles(c, r) {
				q := h.At
				p.rect(Rect{q.X - 3.5, q.Y - 3.5, 7, 7}, white)
				if s.DragMode == "" && s.Tool == "select" && !s.ReadOnly && s.only() == c.ID && near(s.Pointer, q, 7) {
					drawResizeHint(p, q, h.Name, rotationAngle(st))
				}
				p.stroke(rectPts(Rect{q.X - 3.5, q.Y - 3.5, 7, 7}), 1, blue, true, false)
			}
			if s.only() == c.ID && !c.Relative && layerCell(g.cells[c.Parent]) && !s.ReadOnly {
				for _, h := range adjustableHandles(absRect(c, m), st, sh) {
					q := s.screen(h.At)
					a := []Pt{{q.X, q.Y - 5}, {q.X + 5, q.Y}, {q.X, q.Y + 5}, {q.X - 5, q.Y}}
					p.poly(a, color.NRGBA{245, 176, 35, 255})
					p.stroke(a, 1, white, true, false)
				}
			}
		}
	}
}

func clearFontCaches() {
	for k, a := range faces {
		for _, f := range a {
			f.Close()
		}
		delete(faces, k)
	}
	for k, f := range styledFaces {
		f.Close()
		delete(styledFaces, k)
	}
	clear(styledFonts)
	fonts = nil
}

// Stable Winc canvas has no cursor override. Draw a real directional
// affordance at the hovered handle rather than claiming to change OS cursor.
func drawResizeHint(p Painter, q Pt, side string, angle float64) {
	dx, dy := 1.0, 0.0
	switch side {
	case "n", "s", "height":
		dx, dy = 0, 1
	case "nw", "se":
		dx, dy = 1, 1
	case "ne", "sw":
		dx, dy = 1, -1
	}
	a := angle * math.Pi / 180
	u, v := dx*math.Cos(a)-dy*math.Sin(a), dx*math.Sin(a)+dy*math.Cos(a)
	norm := math.Hypot(u, v)
	u *= 11 / norm
	v *= 11 / norm
	a1, b1 := Pt{q.X - u, q.Y - v}, Pt{q.X + u, q.Y + v}
	p.line(a1, b1, 4, white)
	p.line(a1, b1, 2, uiAccent)
	arrow(p, q, a1, uiAccent)
	arrow(p, q, b1, uiAccent)
}

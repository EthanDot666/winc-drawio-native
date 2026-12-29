package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"hash/maphash"
	"image"
	"image/color"
	"io"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// This is deliberately not a stencil renderer. It accepts only the exact
// single move/line path emitted by the official Freehand tool or a simple
// explicitly closed polygon with optional bounded interior strokes (no brushes,
// macros, resources or arbitrary XML).
const maxFreehandPoints = 512
const maxStencilDetails = 8

type boundedStencil struct {
	outline     []Pt
	details     [][]Pt
	fingerprint string
}

const maxFreehandEncoded = 22000
const maxFreehandXML = 32000
const maxFreehandEscaped = 96000

const maxCachedFreehandPaths = 64
const maxCachedFreehandKeys = 256 << 10
const maxRejectedFreehandPaths = 4096

// Valid shapes require exact string equality; copy only bounded keys to
// avoid retaining the potentially much larger original cell style. Invalid
// keys use a randomized hash; a collision can only fail closed (reject),
// never accept an unvalidated shape. Positive points are at most 512 KiB.
var freehandCache = struct {
	sync.Mutex
	paths    map[string]*boundedStencil
	keyBytes int
	rejected map[uint64]struct{}
	seed     maphash.Seed
}{paths: make(map[string]*boundedStencil), rejected: make(map[uint64]struct{}), seed: maphash.MakeSeed()}

func clearFreehandCache() {
	freehandCache.Lock()
	clear(freehandCache.paths)
	freehandCache.keyBytes = 0
	clear(freehandCache.rejected)
	freehandCache.Unlock()
}

func freehandPath(stencil string) []Pt {
	g := boundedStencilPath(stencil)
	if g != nil {
		return g.outline
	}
	return nil
}
func boundedStencilPath(stencil string) *boundedStencil {
	if len(stencil) > maxFreehandEncoded || !strings.HasPrefix(stencil, "stencil(") || !strings.HasSuffix(stencil, ")") {
		return nil
	}
	freehandCache.Lock()
	defer freehandCache.Unlock()
	if path, ok := freehandCache.paths[stencil]; ok {
		return path
	}
	key := maphash.String(freehandCache.seed, stencil)
	if _, ok := freehandCache.rejected[key]; ok {
		return nil
	}
	path := decodeBoundedStencil(stencil)
	if path == nil {
		if len(freehandCache.rejected) >= maxRejectedFreehandPaths {
			clear(freehandCache.rejected)
		}
		freehandCache.rejected[key] = struct{}{}
		return nil
	}
	if len(freehandCache.paths) >= maxCachedFreehandPaths || freehandCache.keyBytes+len(stencil) > maxCachedFreehandKeys {
		clear(freehandCache.paths)
		freehandCache.keyBytes = 0
	}
	freehandCache.paths[strings.Clone(stencil)] = path
	freehandCache.keyBytes += len(stencil)
	return path
}
func decodeBoundedStencil(stencil string) *boundedStencil {
	data, err := base64.StdEncoding.Strict().DecodeString(stencil[8 : len(stencil)-1])
	if err != nil {
		return nil
	}
	// Raw DEFLATE followed by percent decoding as emitted by draw.io.
	r := flate.NewReader(bytes.NewReader(data))
	escaped, err := io.ReadAll(io.LimitReader(r, maxFreehandEscaped+1))
	r.Close()
	if err != nil || len(escaped) > maxFreehandEscaped {
		return nil
	}
	raw, err := url.PathUnescape(string(escaped))
	if err != nil || len(raw) > maxFreehandXML {
		return nil
	}
	return parseBoundedStencilXML(raw)
}
func parseFreehandXML(raw string) []Pt {
	g := parseBoundedStencilXML(raw)
	if g != nil {
		return g.outline
	}
	return nil
}
func parseBoundedStencilXML(raw string) *boundedStencil {
	d := xml.NewDecoder(strings.NewReader(raw))
	// No declarations, comments, entity loaders, namespaces or arbitrary
	// structural content. All attributes are checked by exact name/value.
	next := func() xml.Token {
		for {
			t, e := d.Token()
			if e != nil {
				return nil
			}
			if c, ok := t.(xml.CharData); ok && strings.TrimSpace(string(c)) == "" {
				continue
			}
			return t
		}
	}
	name := func(n xml.Name, local string) bool { return n.Space == "" && n.Local == local }
	start := func(t xml.Token, local string, attrs int) bool {
		x, ok := t.(xml.StartElement)
		return ok && name(x.Name, local) && len(x.Attr) == attrs
	}
	end := func(t xml.Token, local string) bool {
		x, ok := t.(xml.EndElement)
		return ok && name(x.Name, local)
	}
	t := next()
	root, ok := t.(xml.StartElement)
	if !ok || !name(root.Name, "shape") || len(root.Attr) < 1 || len(root.Attr) > 4 {
		return nil
	}
	w, h := 100., 100.
	inherit := false
	attrs := map[string]bool{}
	for _, a := range root.Attr {
		if a.Name.Space != "" || attrs[a.Name.Local] {
			return nil
		}
		attrs[a.Name.Local] = true
		switch a.Name.Local {
		case "strokewidth":
			if a.Value != "inherit" {
				return nil
			}
			inherit = true
		case "aspect":
			if a.Value != "variable" {
				return nil
			}
		case "w", "h":
			v, e := strconv.ParseFloat(a.Value, 64)
			if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > 10000 {
				return nil
			}
			if a.Name.Local == "w" {
				w = v
			} else {
				h = v
			}
		default:
			return nil
		}
	}
	if !inherit || !start(next(), "foreground", 0) || !start(next(), "path", 0) {
		return nil
	}
	total := 0
	readPath := func() ([]Pt, bool) {
		var p []Pt
		explicit := false
		for {
			t = next()
			if start(t, "close", 0) {
				if len(p) < 3 || total >= maxFreehandPoints || !end(next(), "close") || !end(next(), "path") {
					return nil, false
				}
				p = append(p, p[0])
				total++
				explicit = true
				if !closedPath(p) {
					return nil, false
				}
				break
			}
			if end(t, "path") {
				break
			}
			kind := "line"
			if len(p) == 0 {
				kind = "move"
			}
			if total >= maxFreehandPoints || !start(t, kind, 2) {
				return nil, false
			}
			q := Pt{math.NaN(), math.NaN()}
			for _, attr := range t.(xml.StartElement).Attr {
				if len(attr.Value) > 20 {
					return nil, false
				}
				n, err := strconv.ParseFloat(attr.Value, 64)
				if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 10000 {
					return nil, false
				}
				switch {
				case name(attr.Name, "x") && math.IsNaN(q.X):
					if n > w {
						return nil, false
					}
					q.X = n * 100 / w
				case name(attr.Name, "y") && math.IsNaN(q.Y):
					if n > h {
						return nil, false
					}
					q.Y = n * 100 / h
				default:
					return nil, false
				}
			}
			if math.IsNaN(q.X) || math.IsNaN(q.Y) || !end(next(), kind) {
				return nil, false
			}
			p = append(p, q)
			total++
		}

		if len(p) < 2 || (polyBounds(p).W == 0 && polyBounds(p).H == 0) {
			return nil, false
		}
		return p, explicit
	}
	p, explicit := readPath()
	if p == nil || !start(next(), "fillstroke", 0) || !end(next(), "fillstroke") {
		return nil
	}
	g := &boundedStencil{outline: p}
	t = next()
	for start(t, "path", 0) {
		// Stroke-only paths inside a strictly convex outer ring. No stencil
		// state changes, arbitrary drawing commands or external resources.
		if !explicit || !strictConvexPolygon(p) || len(g.details) >= maxStencilDetails {
			return nil
		}
		detail, _ := readPath()
		if detail == nil || !start(next(), "stroke", 0) || !end(next(), "stroke") {
			return nil
		}
		for _, q := range detail {
			if !insidePoly(q, p) {
				return nil
			}
		}
		g.details = append(g.details, detail)
		t = next()
	}
	if !end(t, "foreground") || !end(next(), "shape") {
		return nil
	}
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if c, ok := t.(xml.CharData); err != nil || !ok || strings.TrimSpace(string(c)) != "" {
			return nil
		}
	}
	if closedPath(g.outline) {
		g.fingerprint = stencilFingerprint(g)
	}
	return g
}

// Each edge must put every other vertex strictly on the same side,
// ruling out self-intersecting rings, repeated vertices and concavity.
func strictConvexPolygon(p []Pt) bool {
	if !closedPath(p) || len(p) > 33 {
		return false
	}
	n := len(p) - 1
	sign := 0.
	for i := 0; i < n; i++ {
		a, b := p[i], p[(i+1)%n]
		for j := 0; j < n; j++ {
			if j == i || j == (i+1)%n {
				continue
			}
			z := p[j]
			cross := (b.X-a.X)*(z.Y-a.Y) - (b.Y-a.Y)*(z.X-a.X)
			if math.Abs(cross) < 1e-8 || (sign != 0 && sign*cross < 0) {
				return false
			}
			sign = cross
		}
	}
	return true
}

// Geometry-only fingerprint, independent of cell dimensions, paint,
// label and compressed XML bytes. The closed ring is canonical across
// starting points and winding and details across order and reversal.
func stencilFingerprint(g *boundedStencil) string {
	if len(g.details) == 0 && len(g.outline) == 5 && strictConvexPolygon(g.outline) {
		corners := map[Pt]bool{{0, 0}: true, {0, 100}: true, {100, 0}: true, {100, 100}: true}
		for _, q := range g.outline[:4] {
			delete(corners, q)
		}
		if len(corners) == 0 {
			return "rect"
		}
	}
	key := func(p []Pt) string {
		closed := len(p) > 2 && p[0] == p[len(p)-1]
		if closed {
			p = p[:len(p)-1]
		}
		type coord struct{ x, y int64 }
		ps := make([]coord, len(p))
		for i, q := range p {
			ps[i] = coord{int64(math.Round(q.X * 1e8)), int64(math.Round(q.Y * 1e8))}
		}
		at := func(start, step, i int) coord { return ps[(start+step*i+len(ps))%len(ps)] }
		x, d := 0, 1
		less := func(start, step int) bool {
			for i := range ps {
				a, b := at(start, step, i), at(x, d, i)
				if a.x != b.x {
					return a.x < b.x
				}
				if a.y != b.y {
					return a.y < b.y
				}
			}
			return false
		}
		if closed {
			for i := range ps {
				for _, step := range []int{1, -1} {
					if less(i, step) {
						x, d = i, step
					}
				}
			}
		} else if less(len(ps)-1, -1) {
			x, d = len(ps)-1, -1
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%t:%d:", closed, len(ps))
		for i := range ps {
			q := at(x, d, i)
			fmt.Fprintf(&b, "%d,%d;", q.x, q.y)
		}
		return b.String()
	}
	h := sha256.New()
	io.WriteString(h, key(g.outline))
	details := make([]string, len(g.details))
	for i, d := range g.details {
		details[i] = key(d)
	}
	sort.Strings(details)
	for _, d := range details {
		io.WriteString(h, d)
	}
	return fmt.Sprintf("polygon:%x", h.Sum(nil))
}
func closedPolygonFingerprint(st map[string]string) (string, bool) {
	if !closedPolygonStyle(st) {
		return "", false
	}
	g := boundedStencilPath(st["shape"])
	if g == nil || g.fingerprint == "" {
		return "", false
	}
	return g.fingerprint, true
}

func closedPolygonGeometry(r Rect, st map[string]string) ([]Pt, [][]Pt) {
	g := boundedStencilPath(st["shape"])
	if g == nil {
		return nil, nil
	}
	mapPts := func(ps []Pt) []Pt {
		out := make([]Pt, len(ps))
		for i, p := range ps {
			out[i] = Pt{r.X + p.X*r.W/100, r.Y + p.Y*r.H/100}
		}
		return out
	}
	var d [][]Pt
	for _, p := range g.details {
		d = append(d, mapPts(p))
	}
	return mapPts(g.outline), d
}

// Closed means an explicit close or the exact repeated first point, with
// nonzero area; a two-point stroke or collinear loop is never a polygon.
func closedPath(p []Pt) bool {
	if len(p) < 4 || p[0] != p[len(p)-1] {
		return false
	}
	area := 0.
	for i := 1; i < len(p); i++ {
		area += p[i-1].X*p[i].Y - p[i].X*p[i-1].Y
	}
	return math.Abs(area) > .0001
}
func closedPolygonStyle(st map[string]string) bool {
	return st["lineShape"] == "" && closedPath(freehandPath(st["shape"]))
}
func freehandStyle(st map[string]string) bool {
	p := freehandPath(st["shape"])
	return st["fillColor"] == "none" && st["lineShape"] == "" && p != nil && !closedPath(p)
}
func freehandCell(c *Cell) bool {
	return c != nil && c.Vertex && strings.HasPrefix(styleValue(c.Style, "shape"), "stencil(") && freehandStyle(styleMap(c.Style))
}

func freehandAllowedPoint(q Pt) bool {
	return !math.IsNaN(q.X) && !math.IsNaN(q.Y) && !math.IsInf(q.X, 0) && !math.IsInf(q.Y, 0) &&
		math.Abs(q.X) <= 1e7 && math.Abs(q.Y) <= 1e7
}

// The point budget is an upper bound throughout a drag. Once saturated,
// evenly decimate accumulated samples to give subsequent movement room;
// retain endpoints, and never allocate unbounded history.
func appendFreehandPoint(p []Pt, q Pt, minDistance float64) []Pt {
	if !freehandAllowedPoint(q) {
		return p
	}
	if len(p) != 0 && math.Hypot(q.X-p[len(p)-1].X, q.Y-p[len(p)-1].Y) < minDistance {
		return p
	}
	if len(p) >= maxFreehandPoints {
		n := 1
		for i := 2; i < len(p)-1; i += 2 {
			p[n] = p[i]
			n++
		}
		p[n] = p[len(p)-1]
		p = p[:n+1]
	}
	return append(p, q)
}

func encodeFreehand(points []Pt) (string, Rect, bool) {
	if len(points) < 2 || len(points) > maxFreehandPoints {
		return "", Rect{}, false
	}
	for _, p := range points {
		if !freehandAllowedPoint(p) {
			return "", Rect{}, false
		}
	}
	r := polyBounds(points)
	if math.Max(r.W, r.H) < .5 {
		return "", Rect{}, false
	}
	// Positive geometry is required by mxGraph. A purely horizontal or
	// vertical line is centered in a thin 1-unit rectangle.
	if r.W < 1 {
		r.X -= (1 - r.W) / 2
		r.W = 1
	}
	if r.H < 1 {
		r.Y -= (1 - r.H) / 2
		r.H = 1
	}
	var x strings.Builder
	x.WriteString(`<shape strokewidth="inherit"><foreground><path>`)
	for i, p := range points {
		tag := "line"
		if i == 0 {
			tag = "move"
		}
		fmt.Fprintf(&x, "<%s x=\"%.2f\" y=\"%.2f\"/>", tag, 100*(p.X-r.X)/r.W, 100*(p.Y-r.Y)/r.H)
	}
	x.WriteString("</path><fillstroke/></foreground></shape>")
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, flate.BestSpeed)
	if err != nil {
		return "", Rect{}, false
	}
	_, err = io.WriteString(w, url.PathEscape(x.String()))
	ce := w.Close()
	if err != nil || ce != nil {
		return "", Rect{}, false
	}
	encoded := "stencil(" + base64.StdEncoding.EncodeToString(b.Bytes()) + ")"
	if freehandPath(encoded) == nil {
		return "", Rect{}, false
	}
	return encoded, r, true
}

func (s *Session) commitFreehand(points []Pt) bool {
	if !s.canInsert() {
		return false
	}
	st, r, ok := encodeFreehand(points)
	before := s.data()
	if !ok || before == nil || len(before)+len(st)+1024 > maxFile {
		return false
	}
	id := ""
	s.change(func() {
		id = s.addVertex("rect", "", r)
		if c := cellMap(s.page())[id]; c != nil {
			c.Node.set("style", "shape="+st+";fillColor=none;strokeColor=default;")
			s.Selected = map[string]bool{id: true}
		}
	})
	return id != ""
}

func freehandGeometry(r Rect, st map[string]string) []Pt {
	src := freehandPath(st["shape"])
	if len(src) < 2 {
		return nil
	}
	out := make([]Pt, len(src))
	for i, p := range src {
		out[i] = Pt{r.X + p.X*r.W/100, r.Y + p.Y*r.H/100}
	}
	return out
}

func freehandHit(c *Cell, r Rect, q Pt, tolerance float64) bool {
	st := styleMap(c.Style)
	a, _ := transformedShape(r, "freehand", st)
	tolerance = math.Max(tolerance, num(st["strokeWidth"], 1)/2)
	for i := 1; i < len(a); i++ {
		if distance(q, a[i-1], a[i]) <= tolerance {
			return true
		}
	}
	return false
}

func freehandStrokeColor(st map[string]string) color.NRGBA {
	return parseColor(st["strokeColor"], color.NRGBA{0, 0, 0, 255})
}

// Render the open polyline (never close, fill or emit a polygon). Dash phase
// continues across segments. Composite the stroke once for translucent ink.
func paintFreehand(p Painter, pts []Pt, w float64, c color.NRGBA, st map[string]string, zoom float64) {
	if len(pts) < 2 || c.A == 0 {
		return
	}
	alpha := float64(c.A) / 255
	c.A = 255
	b := polyBounds(pts)
	p.withOpacity(Rect{b.X - w - 3, b.Y - w - 3, b.W + 2*w + 6, b.H + 2*w + 6}, alpha, func(q Painter, a float64) {
		col := alphaColor(c, a)
		if st["dashed"] != "1" {
			q.stroke(pts, w, col, false, false)
			return
		}
		// Limit total drawn fragments, even for enormous source geometry.
		pattern := []float64{math.Max(.5, 6*zoom), math.Max(.5, 4*zoom)}
		idx, remain, count := 0, pattern[0], 0
		for i := 1; i < len(pts) && count < 24000; i++ {
			a, z := pts[i-1], pts[i]
			length := math.Hypot(z.X-a.X, z.Y-a.Y)
			if length <= 0 {
				continue
			}
			for pos := 0.; pos < length && count < 24000; count++ {
				step := math.Min(length-pos, remain)
				if idx == 0 {
					p0, p1 := pos/length, (pos+step)/length
					q.line(Pt{a.X + (z.X-a.X)*p0, a.Y + (z.Y-a.Y)*p0}, Pt{a.X + (z.X-a.X)*p1, a.Y + (z.Y-a.Y)*p1}, w, col)
				}
				pos += step
				remain -= step
				if remain < .000001 {
					idx = (idx + 1) % 2
					remain = pattern[idx]
				}
			}
		}
	})
}

func drawFreehandPreview(p Painter, s *Session, points []Pt) {
	if len(points) < 2 {
		return
	}
	r := s.canvasRect()
	x, y := p.point(r.X, r.Y)
	x2, y2 := p.point(r.X+r.W, r.Y+r.H)
	clip := image.Rect(x, y, x2, y2).Intersect(p.im.Bounds())
	if clip.Empty() {
		return
	}
	// Reuse the original backing pixels but give the rasterizer a local
	// origin and a clipped viewport; no sidebar/toolbar writes.
	offset := p.im.PixOffset(clip.Min.X, clip.Min.Y)
	im := &image.NRGBA{Pix: p.im.Pix[offset:], Stride: p.im.Stride, Rect: image.Rect(0, 0, clip.Dx(), clip.Dy())}
	q := newPainter(im, p.scale)
	q.ox = p.ox + clip.Min.X
	q.oy = p.oy + clip.Min.Y
	q.scratch = p.scratch
	screen := make([]Pt, len(points))
	for i, q := range points {
		screen[i] = s.screen(q)
	}
	q.stroke(screen, math.Max(.9, math.Min(12, s.Zoom)), color.NRGBA{0, 0, 0, 255}, false, false)
}

func freehandExportOK(c *Cell, r Rect, st map[string]string) bool {
	if !freehandStyle(st) || st["dashPattern"] != "" || st["shadow"] == "1" {
		return false
	}
	for k, v := range st {
		switch k {
		case "shape", "fillColor", "strokeColor", "strokeWidth", "opacity", "strokeOpacity", "opacityGroup", "rotation", "direction", "flipH", "flipV", "fontColor", "fontSize", "fontStyle", "align", "verticalAlign", "whiteSpace", "html":
		case "shadow", "rounded":
			if v != "0" {
				return false
			}
		case "dashed":
			if v != "0" && v != "1" {
				return false
			}
		case "fillOpacity":
			if v != "100" {
				return false
			}
		default:
			return false
		}
	}
	if st["strokeColor"] == "" {
		return false
	}
	// Do not claim fidelity for unsupported shape-specific attributes,
	// exceptionally long dash paths or oversized translucency masks.
	q, _ := transformedShape(r, "freehand", st)
	if len(q) < 2 {
		return false
	}
	length := 0.
	for i := 1; i < len(q); i++ {
		length += math.Hypot(q[i].X-q[i-1].X, q[i].Y-q[i-1].Y)
	}
	if st["dashed"] == "1" && length > 50000 {
		return false
	}
	a, _, o := shapeOpacity(st)
	if a*o < 1 {
		b := polyBounds(q)
		pad := 2*math.Max(1, num(st["strokeWidth"], 1)) + 10
		if (math.Ceil(b.W+pad)+3)*(math.Ceil(b.H+pad)+3) > 512*1024 {
			return false
		}
	}
	return true
}

// Only the verified simple polygon style subset is eligible for exact export.
// The renderer never executes the stencil as instructions; it uses bound points.
func closedPolygonExportOK(st map[string]string) bool {
	if !closedPolygonStyle(st) {
		return false
	}
	if g := boundedStencilPath(st["shape"]); g != nil && len(g.details) > 0 && st["dashed"] == "1" {
		return false
	}
	for k, v := range st {
		switch k {
		case "shape", "fillColor", "strokeColor", "strokeWidth", "opacity", "strokeOpacity", "fillOpacity", "opacityGroup", "rotation", "direction", "flipH", "flipV", "fontColor", "fontSize", "fontStyle", "align", "verticalAlign", "whiteSpace", "html":
		case "rounded", "shadow":
			if v != "0" {
				return false
			}
		case "dashed":
			if v != "0" && v != "1" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

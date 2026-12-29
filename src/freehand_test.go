package main

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestOfficialFreehandStencilSubset(t *testing.T) {
	raw, err := os.ReadFile("../tests/qualification/official-freehand.drawio.xml")
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(1, "official-freehand.drawio", nil)
	if err = s.load(raw); err != nil {
		t.Fatal(err)
	}
	var brush, free *Cell
	for _, c := range s.graph().order {
		if freehandCell(c) {
			free = c
		} else if strings.HasPrefix(styleValue(c.Style, "shape"), "stencil(") {
			brush = c
		}
	}
	if free == nil || brush == nil {
		t.Fatal("expected exact observed freehand and unsupported brush")
	}
	points := freehandPath(styleValue(free.Style, "shape"))
	if len(points) != 9 || points[0] != (Pt{0, 0}) || points[8] != (Pt{100, 100}) {
		t.Fatal(points)
	}
	if sh, ok := drawShape(brush); ok || sh != "unknown" {
		t.Fatal("brush silently recognized", sh)
	}
	if _, _, err = s.saveBytes("brush.drawio.svg"); err == nil {
		t.Fatal("unknown stencil export accepted")
	}
	before := s.data()
	s2 := newSession(2, "roundtrip.drawio", nil)
	if err = s2.load(before); err != nil || !bytes.Equal(before, s2.data()) {
		t.Fatal("raw unknown stencil must survive XML roundtrip", err)
	}
	s.change(func() { s.page().remove(map[string]bool{brush.ID: true}) })
	svg, model, err := s.saveBytes("official.drawio.svg")
	if err != nil || !bytes.Contains(svg, []byte("<polyline points=")) || bytes.Contains(svg, []byte("<polygon points=")) {
		t.Fatal("official stroke export", err)
	}
	if b, e := extractModel(svg); e != nil || !bytes.Equal(model, b) {
		t.Fatal("embedded model not equal", e)
	}
}

func TestFreehandPreviewAndAtomicModel(t *testing.T) {
	s := newSession(1, "freehand.drawio", nil)
	if err := s.load(nil); err != nil {
		t.Fatal(err)
	}
	empty := s.data()
	version := s.Version
	s.FreehandPoints = []Pt{{20, 20}, {90, 20}, {90, 65}}
	s.DragMode = "freehand"
	_ = renderFrame(s, 800, 600, 1.25)
	if !bytes.Equal(empty, s.data()) || s.Version != version || len(s.Undo) != 0 {
		t.Fatal("preview mutated model")
	}
	s.DragMode = ""
	p := []Pt{{100, 100}, {180, 100}, {180, 180}, {220, 200}}
	if !s.commitFreehand(p) || len(s.Undo) != 1 || s.Version != version+1 {
		t.Fatal("freehand commit not atomic")
	}
	id := s.only()
	c := s.graph().cells[id]
	if c == nil || !freehandCell(c) || fillable(c) {
		t.Fatal("not a native stroke")
	}
	inserted := s.data()
	g, _ := transformedShape(c.Rect, "freehand", styleMap(c.Style))
	if len(g) != len(p) {
		t.Fatal(g)
	}
	for i, v := range g {
		if !near(v, p[i], .05) {
			t.Fatal("geometry", i, v, p[i])
		}
	}
	if !shapeHit(c, c.Rect, Pt{150, 100}) || shapeHit(c, c.Rect, Pt{105, 185}) {
		t.Fatal("path hit includes blank space")
	}
	s.history(false)
	if !bytes.Equal(empty, s.data()) {
		t.Fatal("undo failed")
	}
	s.history(true)
	if !bytes.Equal(inserted, s.data()) {
		t.Fatal("redo failed")
	}
	c = s.graph().cells[id]
	r := Rect{120, 130, 240, 200}
	s.change(func() {
		c.setRect(r)
		updateStyle(c, "strokeColor", "#02a6d9")
		updateStyle(c, "strokeWidth", "4")
		updateStyle(c, "dashed", "1")
	})
	if b := polyBounds(freehandGeometry(r, styleMap(c.Style))); b != r {
		t.Fatal(b, r)
	}
	for _, ext := range []string{"svg", "png"} {
		out, model, err := s.saveBytes("stroke.drawio." + ext)
		if err != nil {
			t.Fatal(ext, err)
		}
		if ext == "svg" {
			if !bytes.Contains(out, []byte("<polyline points=")) || !bytes.Contains(out, []byte(`stroke-dasharray="6 4"`)) || !bytes.Contains(out, []byte("#02a6d9")) || bytes.Contains(out, []byte("<polygon points=")) {
				t.Fatal("SVG must retain open line, color, and dash")
			}
		} else {
			im, e := png.Decode(bytes.NewReader(out))
			if e != nil {
				t.Fatal(e)
			}
			colored := 0
			for y := im.Bounds().Min.Y; y < im.Bounds().Max.Y; y++ {
				for x := im.Bounds().Min.X; x < im.Bounds().Max.X; x++ {
					r, g, b, a := im.At(x, y).RGBA()
					if r < 8000 && g > 30000 && g < 50000 && b > 50000 && a > 60000 {
						colored++
					}
				}
			}
			if colored < 100 {
				t.Fatal("stroke color did not rasterize", colored)
			}
		}
		reopen := newSession(3, "reopen.drawio."+ext, nil)
		if e := reopen.load(out); e != nil || !bytes.Equal(model, reopen.data()) {
			t.Fatal(ext, e)
		}
	}
	s.change(func() { s.page().remove(map[string]bool{id: true}) })
	if s.graph().cells[id] != nil {
		t.Fatal("delete stroke failed")
	}
	s.history(false)
	if !freehandCell(s.graph().cells[id]) {
		t.Fatal("undo delete lost freehand")
	}
}

func TestFreehandLimitsAndGrammar(t *testing.T) {
	var pts []Pt
	for i := 0; i < 15000; i++ {
		pts = appendFreehandPoint(pts, Pt{float64(i), float64(i % 10)}, .2)
	}
	if len(pts) > maxFreehandPoints || pts[0] != (Pt{0, 0}) || pts[len(pts)-1] != (Pt{14999, 9}) {
		t.Fatal("sampling bounds", len(pts))
	}
	for _, p := range [][]Pt{{{10, 10}, {100, 10}}, {{10, 10}, {10, 100}}, pts} {
		st, r, ok := encodeFreehand(p)
		if !ok || r.W <= 0 || r.H <= 0 || len(freehandPath(st)) != len(p) {
			t.Fatal("valid bounded path failed", len(p))
		}
	}
	if _, _, ok := encodeFreehand([]Pt{{0, 0}, {0, 0}}); ok {
		t.Fatal("degenerate path accepted")
	}
	invalid := []string{
		`<!DOCTYPE shape [<!ENTITY x SYSTEM "file:///not-permitted">]><shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="100" y="100"/></path><fillstroke/></foreground></shape>`,
		`<shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="100" y="101"/></path><fillstroke/></foreground></shape>`,
		`<shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="100" y="100" href="https://example.invalid"/></path><fillstroke/></foreground></shape>`,
		`<shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="100" y="100"/><close/></path><fillstroke/></foreground></shape>`,
		`<shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="100" y="100"/></path><fillstroke/><image src="file:///not-permitted"/></foreground></shape>`,
		`<shape strokewidth="inherit"><foreground><path><move x="0" y="0"/><line x="100" y="100"/></path><fillstroke/></foreground></shape><script/>`,
		strings.Repeat("A", maxFreehandEscaped+1),
	}
	for _, v := range invalid {
		var b bytes.Buffer
		w, _ := flate.NewWriter(&b, flate.BestCompression)
		_, _ = w.Write([]byte(url.PathEscape(v)))
		_ = w.Close()
		st := "stencil(" + base64.StdEncoding.EncodeToString(b.Bytes()) + ")"
		if freehandPath(st) != nil {
			t.Fatal("unbounded/unknown stencil accepted")
		}
	}
	s := newSession(1, "locked.drawio", nil)
	if err := s.load(nil); err != nil {
		t.Fatal(err)
	}
	before := s.data()
	s.ReadOnly = true
	if s.commitFreehand([]Pt{{0, 0}, {10, 10}}) || !bytes.Equal(before, s.data()) {
		t.Fatal("read-only stroke inserted")
	}
}

func TestFreehandReverseFixture(t *testing.T) {
	s := newSession(1, "freehand.drawio", nil)
	if err := s.load(nil); err != nil {
		t.Fatal(err)
	}
	for _, p := range [][]Pt{{{40, 40}, {80, 40}, {90, 80}, {160, 60}}, {{60, 120}, {160, 120}}, {{195, 40}, {195, 145}}} {
		if !s.commitFreehand(p) {
			t.Fatal("fixture stroke")
		}
	}
	data, _, e := s.saveBytes("freehand.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	path := "../tests/qualification/native-freehand-reverse.drawio.svg"
	if os.Getenv("ND_GENERATE_FREEHAND_FIXTURE") == "1" {
		if e = os.WriteFile(path, data, 0644); e != nil {
			t.Fatal(e)
		}
	}
	existing, e := os.ReadFile(path)
	if e != nil || !bytes.Equal(existing, data) {
		t.Fatal("reverse fixture differs from generated SVG", e)
	}
}

func TestFreehandCacheBoundsAndInvalidReuse(t *testing.T) {
	clearFreehandCache()
	defer clearFreehandCache()
	for i := 0; i < maxRejectedFreehandPaths+9; i++ {
		if freehandPath(fmt.Sprintf("stencil(invalid-%d)", i)) != nil {
			t.Fatal("invalid cached path")
		}
	}
	if len(freehandCache.rejected) > maxRejectedFreehandPaths {
		t.Fatal("unbounded rejection cache")
	}
	for i := 1; i < maxCachedFreehandPaths+9; i++ {
		r, _, ok := encodeFreehand([]Pt{{0, 0}, {float64(i), 10}, {100, 100}})
		if !ok || len(freehandPath(r)) != 3 {
			t.Fatal("valid stroke cache")
		}
	}
	if len(freehandCache.paths) > maxCachedFreehandPaths {
		t.Fatal("unbounded positive cache")
	}
}

func TestFreehandPreviewClipsCanvasOnly(t *testing.T) {
	s := newSession(1, "preview.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 800, 600
	s.Zoom = 1
	r := s.canvasRect()
	im := image.NewNRGBA(image.Rect(0, 0, 1000, 750))
	p := newPainter(im, 1.25)
	p.rect(Rect{0, 0, 800, 600}, white)
	// Deliberately direct out-of-view points, including column and toolbar
	// crossings; no pixel outside the canvas can change.
	drawFreehandPreview(p, s, []Pt{{r.X - 100, r.Y + r.H/2}, {r.X + r.W + 100, r.Y + r.H/2}, {r.X + r.W/2, r.Y - 100}})
	x0, y0 := p.point(r.X, r.Y)
	x1, y1 := p.point(r.X+r.W, r.Y+r.H)
	inside := 0
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			if im.NRGBAAt(x, y) != white {
				if x < x0 || x >= x1 || y < y0 || y >= y1 {
					t.Fatal("preview changed sidebar pixels", x, y)
				}
				inside++
			}
		}
	}
	if inside < 100 {
		t.Fatal("preview missing", inside)
	}
}

func BenchmarkFreehandCachedKnownAndRejected(b *testing.B) {
	points := make([]Pt, maxFreehandPoints)
	for i := range points {
		points[i] = Pt{float64(i), float64(i % 20)}
	}
	st, _, ok := encodeFreehand(points)
	if !ok {
		b.Fatal("sample")
	}
	b.Run("known", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if len(freehandPath(st)) != maxFreehandPoints {
				b.Fatal("sample")
			}
		}
	})
	b.Run("rejected", func(b *testing.B) {
		var z bytes.Buffer
		w, _ := flate.NewWriter(&z, flate.BestSpeed)
		_, _ = w.Write([]byte(url.PathEscape(strings.Repeat("A", maxFreehandEscaped+1))))
		_ = w.Close()
		bad := "stencil(" + base64.StdEncoding.EncodeToString(z.Bytes()) + ")"
		_ = freehandPath(bad)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if freehandPath(bad) != nil {
				b.Fatal("invalid")
			}
		}
	})
}

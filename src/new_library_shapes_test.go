package main

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"testing"
)

func TestOfficialLibraryShapeSamples(t *testing.T) {
	raw, e := os.ReadFile("../tests/qualification/official-library-shapes.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "official.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	observed := map[string]bool{}
	for _, c := range s.graph().order {
		if !c.Vertex {
			continue
		}
		sh, ok := drawShape(c)
		if !ok || !isLibraryShape(sh) {
			continue
		}
		st := styleMap(c.Style)
		if !verifiedLibraryStyle(c, sh, st) {
			continue
		}
		observed[sh] = true
	}
	for _, entry := range newLibraryEntries {
		if !observed[entry.ID] {
			t.Error("missing official style sample", entry.ID)
		}
	}
	// The unimplemented original stencils survive a native .drawio round-trip.
	canonical := s.data()
	s2 := newSession(2, "official-copy.drawio", nil)
	if e = s2.load(canonical); e != nil || !bytes.Equal(canonical, s2.data()) {
		t.Fatal(e)
	}
}

func TestLibraryShapesRasterSVGAndModel(t *testing.T) {
	for _, entry := range newLibraryEntries {
		t.Run(entry.ID, func(t *testing.T) {
			s := newSession(1, "library.drawio", nil)
			if e := s.load(nil); e != nil {
				t.Fatal(e)
			}
			r := Rect{50, 50, 100, 80}
			if entry.ID == "arrowUp" || entry.ID == "arrowDown" {
				r.W, r.H = 70, 100
			}
			beforeInsert := s.data()
			s.change(func() { s.addVertex(entry.ID, "", r) })
			inserted := s.data()
			s.history(false)
			if !bytes.Equal(beforeInsert, s.data()) {
				t.Fatal("undo changed original")
			}
			s.history(true)
			if !bytes.Equal(inserted, s.data()) {
				t.Fatal("redo changed geometry")
			}
			var c *Cell
			for _, v := range s.graph().order {
				if v.Vertex {
					c = v
					break
				}
			}
			if c == nil {
				t.Fatal("no cell")
			}
			sh, ok := drawShape(c)
			if !ok || sh != entry.ID {
				t.Fatal(sh, entry.ID)
			}
			st := styleMap(c.Style)
			a, detail := transformedShape(r, sh, st)
			if len(a) < 3 {
				t.Fatal("outline")
			}
			for _, q := range a {
				if math.IsNaN(q.X) || math.IsNaN(q.Y) || q.X < r.X-.01 || q.X > r.X+r.W+.01 || q.Y < r.Y-.01 || q.Y > r.Y+r.H+.01 {
					t.Fatal(q)
				}
			}
			for _, d := range detail {
				if len(d) < 2 {
					t.Fatal("invalid detail")
				}
			}
			// DPI and zoom use one independent outline rather than separate raster art.
			b, _ := transformedShapeScaled(Rect{r.X * 2, r.Y * 2, r.W * 2, r.H * 2}, sh, st, 2)
			if len(a) != len(b) {
				t.Fatal("DPI topology differs")
			}
			for i, q := range a {
				if math.Abs(q.X*2-b[i].X) > .1 || math.Abs(q.Y*2-b[i].Y) > .1 {
					t.Fatal("DPI geometry differs", i, q, b[i])
				}
			}
			// Label positions outside the body participate in bounds and export.
			c.Node.set("value", "Sample")
			updateStyle(c, "fillColor", "#02a6d9")
			if libraryBottomLabel(sh, st) {
				box := generalLabelRect(r, sh, st, 12, 1)
				if box.Y < r.Y+r.H {
					t.Fatal(box)
				}
			}
			// A second vertex and linked connector exercise perimeter/ID preservation.
			id := s.addVertex("rect", "Target", Rect{300, 70, 100, 60})
			eID := s.addEdge(c.ID, id)
			if eID == "" {
				t.Fatal("edge missing")
			}
			edge := s.graph().cells[eID]
			path := edgePath(edge, s.graph().cells)
			if len(path) < 2 {
				t.Fatal("route")
			}
			// Both image exporters embed precisely the model that was rendered.
			for _, ext := range []string{"svg", "png"} {
				out, model, e := s.saveBytes("sample.drawio." + ext)
				if e != nil {
					t.Fatal(ext, e)
				}
				if ext == "svg" && (!bytes.Contains(out, []byte("<polygon")) || !bytes.Contains(out, []byte("#02A6D9")) && !bytes.Contains(out, []byte("#02a6d9"))) {
					t.Fatal("SVG outline missing")
				}
				if ext == "png" {
					im, e := png.Decode(bytes.NewReader(out))
					if e != nil || im.Bounds().Dx() < 100 {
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
						t.Fatal("rasterized shape fill missing", colored)
					}
				}
				reopen := newSession(2, "reopened.drawio."+ext, nil)
				if e = reopen.load(out); e != nil || !bytes.Equal(model, reopen.data()) {
					t.Fatal(ext, e)
				}
			}
			// Reject new, unverified stencil geometry controls during image export.
			updateStyle(c, "unknownStencilParameter", "8")
			before := s.data()
			if _, _, e := s.saveBytes("wrong.drawio.svg"); e == nil || !bytes.Equal(before, s.data()) {
				t.Fatal("unverified style accepted/changed")
			}
		})
	}
}

// A tiled synthetic document for reverse-opening in the actual official UI.
// This contains only the local original outlines and the tested XML styles.
func TestLibraryReverseFixture(t *testing.T) {
	s := newSession(1, "native-library-reverse.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	for i, entry := range newLibraryEntries {
		x, y := float64(100+i%5*190), float64(100+i/5*150)
		r := Rect{x, y, 105, 75}
		if entry.ID == "arrowUp" || entry.ID == "arrowDown" {
			r.W, r.H = 75, 105
		}
		if id := s.addVertex(entry.ID, "", r); id == "" {
			t.Fatal(entry.ID)
		}
	}
	out, model, e := s.saveBytes("native-library-reverse.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	re := newSession(2, "reverse.drawio.svg", nil)
	if e = re.load(out); e != nil || !bytes.Equal(model, re.data()) {
		t.Fatal(e)
	}
	n := 0
	for _, c := range re.graph().order {
		if c.Vertex {
			sh, ok := drawShape(c)
			if !ok || !isLibraryShape(sh) {
				t.Fatal(sh)
			}
			n++
		}
	}
	if n != len(newLibraryEntries) {
		t.Fatal(n)
	}
	if os.Getenv("ND_GENERATE_SHAPE_FIXTURE") == "1" {
		if e := os.WriteFile("../tests/qualification/native-library-reverse.drawio.svg", out, 0644); e != nil {
			t.Fatal(e)
		}
	}
}

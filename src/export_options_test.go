package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

func rgbClose(t *testing.T, a, b color.NRGBA, tol float64) {
	t.Helper()
	for _, p := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}, {a.A, b.A}} {
		if math.Abs(float64(p[0])-float64(p[1])) > tol {
			t.Fatalf("got %v want %v", a, b)
		}
	}
}
func TestOfficialExportBackgroundCropAndTransparency(t *testing.T) {
	fixtures := []string{"official-background-border.drawio.png", "official-transparent-border.drawio.png", "official-transparent-page.drawio.svg"}
	originals := map[string]image.Image{}
	var source []byte
	for _, name := range fixtures {
		b, e := os.ReadFile("../tests/fixtures/" + name)
		if e != nil {
			t.Fatal(e)
		}
		s := newSession(1, name, nil)
		if e = s.load(b); e != nil {
			t.Fatal(e)
		}
		if len(s.Doc.Pages) != 6 {
			t.Fatal(len(s.Doc.Pages))
		}
		if source == nil {
			source = s.data()
		} else if !bytes.Equal(source, s.data()) {
			t.Fatal("official embeds different model")
		}
		if strings.HasSuffix(name, ".png") {
			im, e := png.Decode(bytes.NewReader(b))
			if e != nil {
				t.Fatal(e)
			}
			originals[name] = im
			if im.Bounds().Dx() != 396 || im.Bounds().Dy() != 322 {
				t.Fatal(im.Bounds())
			}
		}
	}
	s := newSession(1, "source.drawio", nil)
	_ = s.load(source)
	s.selectPage(5)
	before := s.data()
	ver := s.Version
	if !s.setExportBorder("13") {
		t.Fatal("margin")
	}
	b0 := drawingBounds(s.page())
	if r, e := s.exportRect(); e != nil || r.W != b0.W+26 || r.H != b0.H+26 {
		t.Fatal(r, e)
	}
	for _, tr := range []bool{false, true} {
		s.ExportTransparent = tr
		for _, paper := range []bool{false, true} {
			s.ExportPaper = paper
			r, e := s.exportRect()
			if e != nil {
				t.Fatal(e)
			}
			if paper && (r.W != 1195 || r.H != 853 || r.X != -13 || r.Y != -13) {
				t.Fatal(r)
			}
			for _, outExt := range []string{"png", "svg"} {
				out, model, e := fixtureImage(t, s, "export.drawio."+outExt)
				if e != nil {
					t.Fatal(outExt, e)
				}
				reopened := newSession(2, "reopen.drawio."+outExt, nil)
				if e = reopened.load(out); e != nil || outExt == "png" && !bytes.Equal(before, model) || !bytes.Equal(model, reopened.data()) {
					t.Fatal(e)
				}
				if outExt == "png" {
					im, e := png.Decode(bytes.NewReader(out))
					if e != nil {
						t.Fatal(e)
					}
					if im.Bounds().Dx() != int(r.W) || im.Bounds().Dy() != int(r.H) {
						t.Fatal(im.Bounds(), r)
					}
					actual := color.NRGBAModel.Convert(im.At(0, 0)).(color.NRGBA)
					want := color.NRGBA{255, 242, 204, 255}
					name := fixtures[0]
					if tr {
						want = transparent
						name = fixtures[1]
					}
					if actual != want {
						t.Fatal(actual, want)
					}
					// Coordinates from the real SVG and PNG, shifted by the original 13px border.
					offX, offY := 258-13, 198-13
					for _, pt := range []Pt{{280, 220}, {350, 242}, {410, 265}, {558, 438}} {
						got := color.NRGBAModel.Convert(im.At(int(pt.X-r.X), int(pt.Y-r.Y))).(color.NRGBA)
						ref := color.NRGBAModel.Convert(originals[name].At(int(pt.X)-offX, int(pt.Y)-offY)).(color.NRGBA)
						rgbClose(t, got, ref, 5)
					}
					if tr {
						// Rotated glyph paint must not force the whole label bounding box opaque.
						q := color.NRGBAModel.Convert(im.At(int(410-r.X), int(265-r.Y))).(color.NRGBA)
						if q.A < 88 || q.A > 94 {
							t.Fatal("partial alpha lost", q)
						}
					}
				} else {
					x, e := parseXML(out)
					if e != nil {
						t.Fatal(e)
					}
					bg := x.child("rect")
					if tr && bg != nil || !tr && (bg == nil || bg.get("fill") != "#fff2cc") {
						t.Fatal("incorrect SVG background")
					}
					if x.get("width") != fmtNum(r.W) || x.get("height") != fmtNum(r.H) {
						t.Fatal("SVG crop")
					}
				}
			}
		}
	}
	if s.Dirty() || s.Version != ver || !bytes.Equal(before, s.data()) {
		t.Fatal("export options modified model")
	}
}
func TestExportOptionValidationAndRasterBudget(t *testing.T) {
	s := newSession(1, "sample.drawio", nil)
	_ = s.load(nil)
	s.addVertex("rect", "", Rect{20, 20, 80, 40})
	before := s.data()
	ver := s.Version
	s.button("export:transparent")
	s.button("export:paper")
	s.button("export:border")
	if !s.ExportTransparent || !s.ExportPaper || s.Ask == nil || s.Ask.Value != "24" {
		t.Fatal("native option actions")
	}
	if !s.setExportBorder("0") || s.setExportBorder("-1") || s.setExportBorder("513") || s.setExportBorder("NaN") || s.ExportBorder != 0 {
		t.Fatal("border validation")
	}
	if s.Version != ver || !bytes.Equal(before, s.data()) {
		t.Fatal("options changed XML")
	}
	s.page().Model.set("pageWidth", "1000000")
	if _, _, e := s.saveBytes("huge.drawio.png"); e == nil {
		t.Fatal("oversize paper allowed")
	}
	s.page().Model.set("pageWidth", "100")
	s.addVertex("rect", "", Rect{200, 200, 30, 30})
	if _, _, e := s.saveBytes("clip.drawio.svg"); e == nil {
		t.Fatal("paper cannot silently clip outside geometry")
	}
	s.ExportPaper = false
	s.page().Model.set("background", "url(file:///something)")
	if _, _, e := s.saveBytes("unsafe.drawio.png"); e == nil {
		t.Fatal("unknown background accepted")
	}
}

func TestTransparentRotatedLabelDoesNotWriteOpaqueBackdrop(t *testing.T) {
	s := newSession(1, "label.drawio", nil)
	_ = s.load(nil)
	id := s.addVertex("rect", "Rotate", Rect{100, 100, 120, 60})
	c := s.graph().cells[id]
	updateStyle(c, "fillColor", "none")
	updateStyle(c, "strokeColor", "none")
	updateStyle(c, "rotation", "25")
	s.ExportTransparent = true
	out, _, e := s.saveBytes("text.drawio.png")
	if e != nil {
		t.Fatal(e)
	}
	im, e := png.Decode(bytes.NewReader(out))
	if e != nil {
		t.Fatal(e)
	}
	total, partial := 0, 0
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			q := color.NRGBAModel.Convert(im.At(x, y)).(color.NRGBA)
			if q.A > 0 {
				total++
				if q.A < 255 {
					partial++
				}
			}
		}
	}
	if total < 10 || partial < 5 || total > 1500 {
		t.Fatal("unexpected glyph mask; transparent label backdrop was overwritten", total, partial)
	}
}

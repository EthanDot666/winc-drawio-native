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

func TestOfficialEditableImageModels(t *testing.T) {
	var canonical []byte
	for _, ext := range []string{"svg", "png"} {
		b, e := os.ReadFile("../tests/fixtures/official-general-editable.drawio." + ext)
		if e != nil {
			t.Fatal(e)
		}
		s := newSession(1, "image.drawio."+ext, nil)
		if e = s.load(b); e != nil {
			t.Fatal(ext, e)
		}
		if len(s.Doc.Pages) != 5 {
			t.Fatal(ext, len(s.Doc.Pages))
		}
		if canonical != nil && !bytes.Equal(canonical, s.data()) {
			t.Fatal("official images embed different model")
		}
		canonical = s.data()
		for _, page := range []int{2, 3} {
			s.selectPage(page)
			for _, outExt := range []string{"svg", "png"} {
				out, model, e := fixtureImage(t, s, "own.drawio."+outExt)
				if e != nil {
					t.Fatal(page, outExt, e)
				}
				if outExt == "png" && !bytes.Equal(canonical, model) {
					t.Fatal("model changed")
				}
				reopened := newSession(2, "reopen.drawio."+outExt, nil)
				if e = reopened.load(out); e != nil || !bytes.Equal(model, reopened.data()) {
					t.Fatal(outExt, e)
				}
				if outExt == "png" {
					if _, e := png.Decode(bytes.NewReader(out)); e != nil {
						t.Fatal(e)
					}
				} else {
					root, e := parseXML(out)
					if e != nil || root.Name.Local != "svg" {
						t.Fatal(e)
					}
					if page == 2 && bytes.Count(out, []byte("<polygon")) != 7 {
						t.Fatal("seven polygons required")
					}
					if page == 3 && bytes.Count(out, []byte("<polygon")) != 4 {
						t.Fatal("four polygons required")
					}
				}
			}
		}
	}
}
func TestExportGeneralBoundsAndRejection(t *testing.T) {
	s := newSession(1, "new.drawio", nil)
	_ = s.load(nil)
	id := s.addVertex("wedge", "", Rect{100, 100, 100, 100})
	c := s.graph().cells[id]
	updateStyle(c, "tipX", "2")
	updateStyle(c, "tipY", "-2")
	if e := canExport(s.page()); e != nil {
		t.Fatal(e)
	}
	b := bounds(s.page())
	if b.X+b.W < 350 || b.Y > -50 {
		t.Fatal("wedge clipped", b)
	}
	updateStyle(c, "gradientColor", "#ff0000")
	before := s.data()
	for _, ext := range []string{"svg", "png"} {
		if _, _, e := s.saveBytes("bad.drawio." + ext); e == nil {
			t.Fatal("unknown style accepted")
		}
	}
	if !bytes.Equal(before, s.data()) {
		t.Fatal("refusal changed model")
	}
	updateStyle(c, "gradientColor", "")
	// A huge visible wedge must not allocate an image.
	c.G.set("width", "1000000")
	if _, _, e := s.saveBytes("huge.drawio.png"); e == nil {
		t.Fatal("budget bypass")
	}
}

func TestSVGEnvelopeDoesNotResolveExternalResources(t *testing.T) {
	for _, v := range []string{
		`<!DOCTYPE svg SYSTEM "file:///does-not-exist"><svg content="&lt;mxGraphModel&gt;&lt;root/&gt;&lt;/mxGraphModel&gt;"/>`,
		`<!DOCTYPE svg [<!ENTITY payload SYSTEM "file:///does-not-exist">]><svg content="&payload;"/>`,
		`<svg content="&lt;!DOCTYPE mxGraphModel SYSTEM &quot;file:///does-not-exist&quot;&gt;&lt;mxGraphModel&gt;&lt;root/&gt;&lt;/mxGraphModel&gt;"/>`,
	} {
		if e := newSession(1, "bad.svg", nil).load([]byte(v)); e == nil {
			t.Fatal("unsafe model accepted")
		}
	}
	v := `<svg xmlns="http://www.w3.org/2000/svg" content="&lt;mxGraphModel&gt;&lt;root/&gt;&lt;/mxGraphModel&gt;"><image href="file:///does-not-exist"/><script>throw 1</script></svg>`
	if e := newSession(1, "safe.svg", nil).load([]byte(v)); e != nil {
		t.Fatal(e)
	}
}

func TestOfficialStyledImageExport(t *testing.T) {
	var canonical []byte
	var officialPNG image.Image
	b, e := os.ReadFile("../tests/fixtures/official-styled-editable.drawio.png")
	if e != nil {
		t.Fatal(e)
	}
	officialPNG, e = png.Decode(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	for _, ext := range []string{"svg", "png"} {
		b, e := os.ReadFile("../tests/fixtures/official-styled-editable.drawio." + ext)
		if e != nil {
			t.Fatal(e)
		}
		s := newSession(1, "styled.drawio."+ext, nil)
		if e = s.load(b); e != nil {
			t.Fatal(e)
		}
		if len(s.Doc.Pages) != 6 {
			t.Fatal(len(s.Doc.Pages))
		}
		if canonical != nil && !bytes.Equal(canonical, s.data()) {
			t.Fatal("official model mismatch")
		}
		canonical = s.data()
		s.selectPage(5)
		r := bounds(s.page())
		for _, o := range []string{"svg", "png"} {
			out, model, e := fixtureImage(t, s, "native.drawio."+o)
			if e != nil {
				t.Fatal(o, e)
			}
			reopened := newSession(2, "native.drawio."+o, nil)
			if e = reopened.load(out); e != nil || !bytes.Equal(reopened.data(), model) || o == "png" && !bytes.Equal(canonical, model) {
				t.Fatal(o, e)
			}
			if o == "svg" {
				xml, e := parseXML(out)
				if e != nil {
					t.Fatal(e)
				}
				group := xml.child("g")
				if group == nil || group.get("opacity") != "0.55" {
					t.Fatal("missing group opacity")
				}
				q := group.child("polygon")
				if q == nil || q.get("fill-opacity") != "0.65" || q.get("stroke-opacity") != "0.4" {
					t.Fatal("incorrect inner opacity")
				}
				label := xml.child("text")
				if label == nil || !strings.HasPrefix(label.get("transform"), "rotate(25 ") {
					t.Fatal("label must independently rotate outside group")
				}
				found := false
				for _, n := range xml.Kids {
					if n.Name.Local == "polygon" && n.get("fill-opacity") == "0.56" && n.get("stroke-opacity") == "0.595" {
						found = true
					}
				}
				if !found {
					t.Fatal("independent opacity products")
				}
			} else {
				im, e := png.Decode(bytes.NewReader(out))
				if e != nil {
					t.Fatal(e)
				}
				for _, pt := range []Pt{{280, 220}, {350, 242}, {410, 265}, {558, 438}, {391, 231}, {365, 219}} {
					ax, ay := int(pt.X-258), int(pt.Y-198)
					want := color.NRGBAModel.Convert(officialPNG.At(ax, ay)).(color.NRGBA)
					got := color.NRGBAModel.Convert(im.At(int(pt.X-r.X), int(pt.Y-r.Y))).(color.NRGBA)
					if got.A != 255 || math.Abs(float64(got.R)-float64(want.R)) > 5 || math.Abs(float64(got.G)-float64(want.G)) > 5 || math.Abs(float64(got.B)-float64(want.B)) > 5 {
						t.Fatalf("world %v got %v official %v", pt, got, want)
					}
				}
				// Dark glyph pixels are distinct from the translucent stroke and
				// overlapping colored fills. Their positive covariance confirms
				// the text baseline rotates in the PNG, independently of fill.
				n, sx, sy, sxy := 0., 0., 0., 0.
				for y := 243; y <= 273; y++ {
					for x := 343; x <= 413; x++ {
						q := color.NRGBAModel.Convert(im.At(int(float64(x)-r.X), int(float64(y)-r.Y))).(color.NRGBA)
						if q.R < 80 && q.G < 80 && q.B < 80 {
							n++
							sx += float64(x)
							sy += float64(y)
							sxy += float64(x * y)
						}
					}
				}
				if n < 5 || sxy/n-sx*sy/(n*n) <= 0 {
					t.Fatal("rotated label raster missing/wrong direction", n)
				}
			}
		}
	}
}

func TestStyledImageRefusesUnsafeFallback(t *testing.T) {
	s := newSession(1, "safe.drawio", nil)
	_ = s.load(nil)
	id := s.addVertex("rect", "", Rect{0, 0, 800, 800})
	c := s.graph().cells[id]
	updateStyle(c, "opacity", "55")
	updateStyle(c, "opacityGroup", "1")
	if e := canExport(s.page()); e == nil {
		t.Fatal("oversized group should refuse instead of preview downgrade")
	}
	updateStyle(c, "opacityGroup", "0")
	updateStyle(c, "opacity", "invalid")
	if e := canExport(s.page()); e == nil {
		t.Fatal("invalid opacity accepted")
	}
	updateStyle(c, "opacity", "55")
	updateStyle(c, "dashed", "1")
	if e := canExport(s.page()); e == nil {
		t.Fatal("unknown translucent dash accepted")
	}
}

func TestTranslucentClosedOutlineSingleBlend(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	p := newPainter(im, 1)
	p.rect(Rect{0, 0, 100, 100}, white)
	p.stroke(rectPts(Rect{20, 20, 60, 60}), 8, color.NRGBA{0, 0, 0, 128}, true, false)
	// At the inner corner both straight strips overlap: still only one alpha blend.
	for _, q := range []Pt{{22, 22}, {22, 40}, {40, 22}} {
		c := im.NRGBAAt(int(q.X), int(q.Y))
		if c.R < 125 || c.R > 130 || c.A != 255 {
			t.Fatal(q, c)
		}
	}
}

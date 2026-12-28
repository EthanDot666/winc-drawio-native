package main

import (
	"bytes"
	"image/png"
	"os"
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
				out, model, e := s.saveBytes("own.drawio." + outExt)
				if e != nil {
					t.Fatal(page, outExt, e)
				}
				if !bytes.Equal(canonical, model) {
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

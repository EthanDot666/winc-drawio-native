package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func scopeFixture(t *testing.T, name string) *Session {
	t.Helper()
	s := newSession(1, name, nil)
	b, e := os.ReadFile("../tests/fixtures/" + name)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	return s
}
func scopeImages(t *testing.T, s *Session) ([]byte, image.Image) {
	t.Helper()
	model := append([]byte(nil), s.data()...)
	v := s.Version
	dirty := s.Dirty()
	svgSession := s
	if len(s.Doc.Pages) > 1 {
		if out, _, err := s.saveBytes("image.drawio.svg"); err == nil || out != nil {
			t.Fatal("multi-page SVG accepted")
		}
		svgSession = newSession(3, "selected-page.drawio", nil)
		if err := svgSession.load(s.page().Model.bytes()); err != nil {
			t.Fatal(err)
		}
		svgSession.ExportTransparent = s.ExportTransparent
		svgSession.ExportBorder = s.ExportBorder
		svgSession.ExportPaper = s.ExportPaper
		svgSession.ExportSelection = s.ExportSelection
		svgSession.Selected = s.Selected
	}
	svgModel := svgSession.data()
	svg, embedded, e := svgSession.saveBytes("image.drawio.svg")
	if e != nil || !bytes.Equal(svgModel, embedded) {
		t.Fatal("SVG", e)
	}
	b, embedded, e := s.saveBytes("image.drawio.png")
	if e != nil || !bytes.Equal(model, embedded) {
		t.Fatal("PNG", e)
	}
	for i, out := range [][]byte{svg, b} {
		expected := model
		if i == 0 {
			expected = svgModel
		}
		x := newSession(2, "image", nil)
		if e = x.load(out); e != nil || !bytes.Equal(x.data(), expected) {
			t.Fatal("entire model not retained", e)
		}
	}
	if !bytes.Equal(s.data(), model) || s.Version != v || s.Dirty() != dirty {
		t.Fatal("image export mutated source")
	}
	im, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	return svg, im
}
func sampleAt(im image.Image, r Rect, x, y float64) color.NRGBA {
	return color.NRGBAModel.Convert(im.At(int(x-r.X), int(y-r.Y))).(color.NRGBA)
}
func TestOfficialMultilayerGroupHideAndSelection(t *testing.T) {
	s := scopeFixture(t, "official-layer-locked-reordered.drawio")
	s.ExportTransparent = true
	svg, im := scopeImages(t, s)
	r, _ := s.exportRect()
	// Locked blocks layer is above signals, so blue covers yellow.
	if px := sampleAt(im, r, 275, 390); px != (color.NRGBA{218, 232, 252, 255}) {
		t.Fatal("incorrect z-order", px)
	}
	if !bytes.Contains(svg, []byte(">控制</text>")) || !bytes.Contains(svg, []byte(">request</text>")) {
		t.Fatal("group child or connector omitted")
	}
	g := s.graph()
	g.cells["blocks"].Node.set("visible", "0")
	// A hidden unknown object is still in the embedded data, but not in art.
	updateStyle(g.cells["lower"], "shape", "unknown.private.stencil")
	svg, im = scopeImages(t, s)
	r, _ = s.exportRect()
	if px := sampleAt(im, r, 275, 390); px != (color.NRGBA{255, 242, 204, 255}) {
		t.Fatal("hidden layer still painted", px)
	}
	if bytes.Contains(svg, []byte(">request</text>")) || bytes.Contains(svg, []byte(">Lower</text>")) {
		t.Fatal("hidden endpoint/link artwork retained")
	}
	// Selection of group includes visible children and excludes unrelated upper.
	s.Selected = map[string]bool{"group": true}
	s.button("export:selection")
	svg, im = scopeImages(t, s)
	if !bytes.Contains(svg, []byte(">控制</text>")) || bytes.Contains(svg, []byte(">Upper</text>")) || im.Bounds().Dx() > 220 {
		t.Fatal("selection scope incorrect")
	}
	s.Selected = map[string]bool{}
	if _, _, e := s.saveBytes("empty.drawio.png"); e == nil {
		t.Fatal("empty selection silently exported whole diagram")
	}
}

func TestOfficialExpandedContainerImageAndSelection(t *testing.T) {
	s := scopeFixture(t, "official-expanded-containers.drawio.png")
	if len(s.Doc.Pages) != 7 {
		t.Fatal("full pages")
	}
	s.Page = 4
	s.ExportTransparent = true
	s.ExportBorder = 13
	svg, im := scopeImages(t, s)
	r, _ := s.exportRect()
	// The official container body is transparent; ordinary shape / header white.
	official, e := os.Open("../tests/fixtures/official-expanded-containers.drawio.png")
	if e != nil {
		t.Fatal(e)
	}
	want, e := png.Decode(official)
	official.Close()
	if e != nil {
		t.Fatal(e)
	}
	// Coordinates relative to the original first container top-left (158,158).
	for _, xy := range []Pt{{170, 170}, {205, 235}, {525, 195}, {525, 215}, {570, 275}, {700, 610}} {
		a := sampleAt(im, r, xy.X, xy.Y)
		b := color.NRGBAModel.Convert(want.At(int(xy.X-158+13), int(xy.Y-158+13))).(color.NRGBA)
		if a.A != b.A {
			t.Fatal("container body/header alpha differs", xy, a, b)
		}
	}
	for _, label := range []string{"Vertical Container", "Horizontal Container", "List", "Item 3", "Item 1", "List Item"} {
		if !bytes.Contains(svg, []byte(">"+label+"</text>")) {
			t.Fatal("missing label", label)
		}
	}
	if !bytes.Contains(svg, []byte("rotate(-90 ")) {
		t.Fatal("horizontal container label lost orientation")
	}
	// Select only vertical container: its ellipse follows, all seven source pages remain.
	s.Selected = map[string]bool{"QaDlb5ZlsEvPDB_4eYNK-2": true}
	s.button("export:selection")
	svg, im = scopeImages(t, s)
	original := scopeFixture(t, "official-container-selection.drawio.svg")
	if len(original.Doc.Pages) != 1 || len(cells(original.page())) != 2 {
		t.Fatal("official reference changed")
	}
	if im.Bounds().Dx() != 228 || im.Bounds().Dy() != 228 || !bytes.Contains(svg, []byte(">Vertical Container</text>")) || bytes.Contains(svg, []byte(">List</text>")) || bytes.Contains(svg, []byte(">Horizontal Container</text>")) {
		t.Fatal("selected container geometry", im.Bounds())
	}
	r, _ = s.exportRect()
	if sampleAt(im, r, 530, 225).A != 0 || sampleAt(im, r, 570, 275).A != 255 {
		t.Fatal("transparent body or child lost")
	}
}

func TestExportScopeConservativeRejection(t *testing.T) {
	s := scopeFixture(t, "official-expanded-containers.drawio.png")
	s.Page = 4
	one := newSession(6, "selected-page.drawio", nil)
	if e := one.load(s.page().Model.bytes()); e != nil {
		t.Fatal(e)
	}
	s = one
	g := s.graph()
	container := g.cells["QaDlb5ZlsEvPDB_4eYNK-2"]
	child := g.cells["QaDlb5ZlsEvPDB_4eYNK-9"]
	s.Selected = map[string]bool{container.ID: true}
	s.button("export:selection")
	updateStyle(container, "rotation", "10")
	before := s.data()
	if _, _, e := s.saveBytes("bad.drawio.png"); e == nil || !bytes.Equal(s.data(), before) {
		t.Fatal("transformed parent exported or source changed")
	}
	updateStyle(container, "rotation", "")
	updateStyle(child, "futureStyle", "x")
	before = s.data()
	if _, _, e := s.saveBytes("bad.drawio.svg"); e == nil || !bytes.Equal(s.data(), before) {
		t.Fatal("unknown visible style exported or source changed")
	}
	updateStyle(child, "futureStyle", "")
	s.Selected = map[string]bool{"QaDlb5ZlsEvPDB_4eYNK-12": true}
	if _, _, e := s.saveBytes("bad.drawio.png"); e == nil {
		t.Fatal("isolated connected edge accepted")
	}
	s.button("export:drawing")
	container.Node.set("collapsed", "1")
	if _, _, e := s.saveBytes("bad.drawio.svg"); e == nil {
		t.Fatal("folded container exported")
	}
}

func TestPublishedReverseQualificationModels(t *testing.T) {
	want := scopeFixture(t, "official-expanded-containers.drawio.png").data()
	for _, ext := range []string{"svg", "png"} {
		p := newSession(1, "native.drawio."+ext, nil)
		b, e := os.ReadFile("../tests/qualification/native-full-containers.drawio." + ext)
		if e != nil {
			t.Fatal(e)
		}
		if e = p.load(b); e != nil || !bytes.Equal(want, p.data()) || len(p.Doc.Pages) != 7 {
			t.Fatal("reverse fixture differs", ext, e)
		}
		if ext == "svg" {
			if _, _, e := p.saveBytes("copy.drawio.svg"); e == nil {
				t.Fatal("legacy SVG unexpectedly resaved")
			}
			out, _, e := p.saveBytes("copy.drawio")
			if e != nil || !bytes.Equal(want, out) {
				t.Fatal("legacy pages lost", e)
			}
		}
	}
	s := scopeFixture(t, "official-expanded-containers.drawio.png")
	s.Page = 4
	for _, dest := range []string{"plain.svg", "plain.png"} {
		if _, _, e := s.saveBytes(dest); e == nil {
			t.Fatal("ordinary image name may mislead about embedded data")
		}
	}
}

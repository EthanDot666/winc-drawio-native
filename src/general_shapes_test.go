package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"testing"
)

func TestOfficialSevenGeneralShapes(t *testing.T) {
	b, e := os.ReadFile("../tests/fixtures/official-general-seven.drawio")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "seven.drawio", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	s.selectPage(2)
	if len(s.graph().order) != 7 {
		t.Fatal("fixture mismatch")
	}
	seen := map[string]bool{}
	for _, c := range s.graph().order {
		sh, ok := drawShape(c)
		if !ok || !isNewGeneral(sh) {
			t.Fatal(c.Style)
		}
		seen[sh] = true
	}
	for _, sh := range newGeneralShapes {
		if !seen[sh] {
			t.Fatal("missing", sh)
		}
	}
	original := s.data()
	im := renderFrame(s, 1400, 900, 1)
	if !bytes.Equal(original, s.data()) || im.Bounds().Dx() != 1400 {
		t.Fatal("render changed XML")
	}
	for i := 3; i < len(im.Pix); i += 4 {
		if im.Pix[i] != 255 {
			t.Fatal("nonopaque")
		}
	}
	if canExport(s.page()) != nil {
		t.Fatal("verified General shape export should succeed")
	}
	for _, sh := range newGeneralShapes {
		id := s.addVertex(sh, "", shapeSize(sh))
		if id == "" {
			t.Fatal(sh)
		}
		c := cellMap(s.page())[id]
		got, ok := drawShape(c)
		if !ok || got != sh {
			t.Fatal("roundtrip", sh, c.Style)
		}
		for _, key := range []string{"shape", "html"} {
			if styleMap(c.Style)[key] == "" {
				t.Fatal(sh, "missing style", key)
			}
		}
	}
	reopened, e := loadDiagram(s.data())
	if e != nil {
		t.Fatal(e)
	}
	if len(cells(reopened.Pages[2])) != 14 || !bytes.Equal(reopened.Pages[0].Model.bytes(), s.Doc.Pages[0].Model.bytes()) {
		t.Fatal("saved graph mismatch")
	}
}
func TestGeneralShapeBoundsHitAndAnchors(t *testing.T) {
	r := Rect{10, 20, 120, 80}
	for _, sh := range newGeneralShapes {
		a, ok := generalOutline(r, sh)
		if !ok || len(a) < 3 {
			t.Fatal(sh)
		}
		c := &Cell{Style: shapeStyle(sh)}
		for _, p := range a {
			if !r.contains(p.X, p.Y) && sh != "wedge" {
				t.Fatal("outline overflow", sh, p)
			}
		}
		center := Pt{r.X + r.W/2, r.Y + r.H/2}
		if !shapeHit(c, r, center) {
			t.Fatal("center", sh)
		}
		anchor := fixedAnchor(c, r, 0, .5, 0, 0)
		if math.IsNaN(anchor.X) || math.IsNaN(anchor.Y) || !shapeHit(c, r, anchor) {
			t.Fatal("perimeter anchor", sh, anchor)
		}
		c.Style += "rotation=30;"
		out, details := transformedShape(r, sh, styleMap(c.Style))
		if len(out) != len(a) || !shapeHit(c, r, center) {
			t.Fatal(sh, "rotation")
		}
		if sh == "actor" && len(details) != 3 {
			t.Fatal("actor limbs")
		}
		q := shapeRayIntersection(c, r, rotatePoint(Pt{r.X - 100, center.Y}, r, 30))
		if !shapeHit(c, r, q) {
			t.Fatal("rotated perimeter", sh, q)
		}
	}
	c := &Cell{Style: shapeStyle("step")}
	if p := fixedAnchor(c, r, 0, .5, 0, 0); math.Abs(p.X-(r.X+r.W*.167)) > 0.1 {
		t.Fatal("step notch", p)
	}
	if p := fixedAnchorRaw(c, r, 0, .5, 0, 0); p.X != r.X {
		t.Fatal("explicit off-perimeter anchor")
	}
	w := &Cell{Style: shapeStyle("wedge")}
	if !shapeHit(w, r, Pt{r.X + r.W*.30, r.Y + r.H*1.2}) {
		t.Fatal("outside wedge pointer hit")
	}
}
func TestActorInkAndWedgeOpacity(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 240, 200))
	draw.Draw(im, im.Bounds(), image.NewUniform(white), image.Point{}, draw.Src)
	p := newPainter(im, 1)
	r := Rect{50, 20, 40, 80}
	st := map[string]string{"rotation": "20"}
	pts, details := transformedShape(r, "actor", st)
	if len(pts) != 4 || len(details) != 3 {
		t.Fatal("actor semantic geometry")
	}
	head := actorInk(r, st)
	p.poly(head, white)
	p.stroke(head, 1, ink, true, false)
	for _, d := range details {
		p.stroke(d, 1, ink, false, false)
	}
	corners := rectPts(r)
	for _, q := range corners {
		if im.NRGBAAt(int(q.X), int(q.Y)) != white {
			t.Fatal("painted actor bounding rectangle")
		}
	}
	w := Rect{100, 70, 80, 60}
	pts, _ = transformedShape(w, "wedge", map[string]string{})
	box := polyBounds(pts)
	if box.H != 90 {
		t.Fatal("tail clipped", box)
	}
	p.withOpacity(box, .5, func(q Painter, a float64) { q.poly(pts, color.NRGBA{200, 0, 0, 255}) })
	got := im.NRGBAAt(125, 140)
	if got.G >= 255 || got.G <= 0 || got.A != 255 {
		t.Fatal("tail alpha", got)
	}
	s := newSession(1, "seven.drawio", nil)
	_ = s.load(nil)
	if len(s.catalog()) != 33 {
		t.Fatal("shape palette")
	}
	s.ShapeSearch = "参与者"
	if l := s.catalog(); len(l) != 1 || l[0] != "actor" {
		t.Fatal(l)
	}
	s.ShapeSearch = "纸带"
	if l := s.catalog(); len(l) != 1 || l[0] != "tape" {
		t.Fatal(l)
	}
}

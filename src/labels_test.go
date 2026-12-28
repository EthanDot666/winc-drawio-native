package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"
)

func TestRichPreviewRuns(t *testing.T) {
	base := labelStyle{Size: 14, Color: ink}
	r := parseLabel(`<b>A<i>B</i></b><span style="color: rgb(255,0,0);text-decoration:underline">R&amp;</span><br><font color="#0f0">G</font><script>ignored</script><img src="https://example.invalid/never">常`, base, true)
	if len(r) != 6 || r[0].Text != "A" || r[0].Style.Bits != 1 || r[1].Text != "B" || r[1].Style.Bits != 3 || r[2].Text != "R&" || r[2].Style.Color != (color.NRGBA{255, 0, 0, 255}) || r[2].Style.Bits != 4 || r[3].Text != "\n" || r[4].Text != "G" || r[5].Text != "常" {
		t.Fatalf("%#v", r)
	}
	if p := parseLabel("<b> &amp; </b>", base, false); len(p) != 1 || p[0].Text != "<b> &amp; </b>" {
		t.Fatal(p)
	}
	if p := parseLabel("<b>"+strings.Repeat("a", 2000)+"</b>", base, true); len([]rune(p[0].Text)) != 501 {
		t.Fatal("unbounded preview")
	}
	parseLabel("</ ><font title='1>0'><span style='color:#abc'>X", base, true)
}
func labelPixels(st map[string]string, a float64) (Rect, []byte) {
	im := image.NewNRGBA(image.Rect(0, 0, 200, 160))
	draw.Draw(im, im.Bounds(), image.NewUniform(white), image.Point{}, draw.Src)
	newPainter(im, 1).cellLabel(Rect{40, 30, 120, 100}, 20, "Test", st, a)
	x0, y0, x1, y1 := 200, 160, -1, -1
	for y := 0; y < 160; y++ {
		for x := 0; x < 200; x++ {
			if im.NRGBAAt(x, y) != white {
				x0 = min(x0, x)
				y0 = min(y0, y)
				x1 = max(x1, x)
				y1 = max(y1, y)
			}
			if im.NRGBAAt(x, y).A != 255 {
				panic("non-opaque frame")
			}
		}
	}
	return Rect{float64(x0), float64(y0), float64(x1 - x0 + 1), float64(y1 - y0 + 1)}, im.Pix
}
func TestLabelAlignmentRotationAndBold(t *testing.T) {
	left, a := labelPixels(map[string]string{"align": "left", "verticalAlign": "top"}, 0)
	right, b := labelPixels(map[string]string{"align": "right", "verticalAlign": "bottom"}, 0)
	if left.X >= 60 || left.Y >= 50 || right.X <= 100 || right.Y <= 100 || bytes.Equal(a, b) {
		t.Fatalf("alignment %v %v", left, right)
	}
	c, c0 := labelPixels(map[string]string{}, 0)
	rot, _ := labelPixels(map[string]string{}, 90)
	if c.W <= c.H || rot.H <= rot.W {
		t.Fatalf("rotation %v %v", c, rot)
	}
	_, styled := labelPixels(map[string]string{"fontStyle": "3", "fontColor": "#dd0000"}, 0)
	if bytes.Equal(c0, styled) {
		t.Fatal("styled text unchanged")
	}
}
func TestTextPanelPreservesMarkupAndUnknownStyle(t *testing.T) {
	const raw = `<b>Bold</b><span custom="keep">X</span>&amp;`
	s := newSession(1, "text.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	id := s.page().addVertex("rect", raw, Rect{10, 10, 100, 50})
	c := cellMap(s.page())[id]
	updateStyle(c, "html", "1")
	updateStyle(c, "futureStyle", "unknown")
	s.Selected = map[string]bool{id: true}
	s.button("label")
	if s.Ask == nil || s.Ask.Kind != "markup" || s.Ask.Value != raw {
		t.Fatalf("markup must not flatten: %+v", s.Ask)
	}
	s.button("fontBit:1")
	s.button("fontBit:2")
	s.button("fontBit:1")
	s.button("labelAlign:align:right")
	s.button("labelAlign:verticalAlign:bottom")
	d, e := loadDiagram(s.data())
	if e != nil {
		t.Fatal(e)
	}
	c = cellMap(d.Pages[0])[id]
	st := styleMap(c.Style)
	if c.Value != raw || st["futureStyle"] != "unknown" || st["fontStyle"] != "2" || st["align"] != "right" || st["verticalAlign"] != "bottom" {
		t.Fatal(c.Value, st)
	}
	if canExport(d.Pages[0]) == nil {
		t.Fatal("rich export should reject")
	}
}

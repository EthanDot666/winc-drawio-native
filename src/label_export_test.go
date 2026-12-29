package main

import (
	"bytes"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestOfficialTextLinesInterchange(t *testing.T) {
	for _, name := range []string{"official-text-lines.drawio", "official-text-lines.drawio.svg", "official-text-lines.drawio.png"} {
		raw, e := os.ReadFile("../tests/fixtures/" + name)
		if e != nil {
			t.Fatal(e)
		}
		s := newSession(1, name, nil)
		if e = s.load(raw); e != nil {
			t.Fatal(name, e)
		}
		s.Page = len(s.Doc.Pages) - 1
		want := 1
		if name != "official-text-lines.drawio" {
			want = 7
		}
		if len(s.Doc.Pages) != want {
			t.Fatal(name, len(s.Doc.Pages))
		}
		c := cells(s.page())[0]
		if c.Value != "Start<div>验证流程</div>" || fontBits(styleMap(c.Style)) != 7 {
			t.Fatal(name, c.Value, c.Style)
		}
		updateStyle(c, "fontColor", "#dd0000")
		updateStyle(c, "fontStyle", "15")
		before := s.data()
		svg, expectedSVG, e := fixtureImage(t, s, "text.drawio.svg")
		if e != nil {
			t.Fatal(name, e)
		}
		for _, frag := range []string{"font-weight=\"bold\"", "font-style=\"italic\"", "text-decoration=\"underline line-through\"", "fill=\"#dd0000\"", " >Start</text>", ">验证流程</text>"} {
			frag = strings.TrimPrefix(frag, " ")
			if !bytes.Contains(svg, []byte(frag)) {
				t.Fatal(name, "missing SVG style or separate line", frag)
			}
		}
		art, e := parseXML(svg)
		if e != nil {
			t.Fatal(e)
		}
		var lines []*Node
		for _, node := range art.Kids {
			if node.Name.Local == "text" {
				lines = append(lines, node)
			}
		}
		if len(lines) != 2 || lines[0].get("x") != lines[1].get("x") || num(lines[1].get("y"), 0)-num(lines[0].get("y"), 0) != 15 {
			t.Fatal("SVG must preserve two left-aligned lines at 12px size", name)
		}
		extracted, e := extractModel(svg)
		if e != nil || !bytes.Equal(expectedSVG, extracted) {
			t.Fatal(name, "embedded SVG changed model", e)
		}
		pix, pngModel, e := s.saveBytes("text.drawio.png")
		if !bytes.Equal(before, pngModel) {
			t.Fatal("PNG changed full model")
		}
		if e != nil {
			t.Fatal(name, e)
		}
		extracted, e = extractModel(pix)
		if e != nil || !bytes.Equal(before, extracted) {
			t.Fatal(name, "embedded PNG changed model", e)
		}
		im, e := png.Decode(bytes.NewReader(pix))
		if e != nil {
			t.Fatal(e)
		}
		rows := map[int]bool{}
		for y := im.Bounds().Min.Y; y < im.Bounds().Max.Y; y++ {
			for x := im.Bounds().Min.X; x < im.Bounds().Max.X; x++ {
				v := color.NRGBAModel.Convert(im.At(x, y)).(color.NRGBA)
				if v.R > 100 && v.G < 80 && v.B < 80 && v.A > 0 {
					rows[y] = true
				}
			}
		}
		first, last := im.Bounds().Max.Y, 0
		for y := range rows {
			first = min(first, y)
			last = max(last, y)
		}
		if len(rows) < 10 || last-first < 14 {
			t.Fatal(name, "two red lines not represented", len(rows), first, last)
		}
	}
}

func TestExportSimpleWrappedLabelAndRejectComplex(t *testing.T) {
	s := newSession(1, "test.drawio", nil)
	_ = s.load(nil)
	id := s.addVertex("rect", "ONE TWO THREE FOUR", Rect{20, 20, 70, 90})
	c := cellMap(s.page())[id]
	updateStyle(c, "fontStyle", "8")
	updateStyle(c, "align", "right")
	updateStyle(c, "verticalAlign", "bottom")
	out, _, e := s.saveBytes("test.drawio.svg")
	if e != nil || bytes.Count(out, []byte("<text ")) < 2 || !bytes.Contains(out, []byte("line-through")) {
		t.Fatal("wrapped SVG", e)
	}
	for _, value := range []string{"<b>not basic</b>", "<div onclick='run()'>not basic</div>", "<img src='https://example.invalid/never'>", strings.Repeat("wrap ", 150)} {
		c.label(value)
		updateStyle(c, "html", "1")
		if _, _, e := s.saveBytes("test.drawio.svg"); e == nil {
			t.Fatal("unsupported markup accepted", value)
		}
	}
}

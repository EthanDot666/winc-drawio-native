package main

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
)

const complexDoc = `<mxfile custom="keep"><diagram id="a" name="测试"><mxGraphModel grid="1"><root><mxCell id="0"/><mxCell id="1" parent="0"/><object label="中文 &amp; &lt;script&gt;" id="custom" extra="don't lose"><mxCell vertex="1" parent="1" style="shape=mxgraph.special;foo=bar;"><mxGeometry x="10" y="20" width="100" height="40" as="geometry"/></mxCell></object><!--keep this--><mxCell id="text" value="Text" vertex="1" parent="1"><mxGeometry x="180" y="20" width="100" height="40" as="geometry"/></mxCell></root></mxGraphModel></diagram></mxfile>`

func TestPreserveUnknown(t *testing.T) {
	d, e := loadDiagram([]byte(complexDoc))
	if e != nil {
		t.Fatal(e)
	}
	m := cellMap(d.Pages[0])
	m["text"].move(15, 9)
	b, e := d.marshal()
	if e != nil {
		t.Fatal(e)
	}
	d2, e := loadDiagram(b)
	if e != nil {
		t.Fatal(e)
	}
	m2 := cellMap(d2.Pages[0])
	if m2["custom"].Outer.get("extra") != "don't lose" || m2["custom"].Value != "中文 & <script>" || m2["custom"].Style != "shape=mxgraph.special;foo=bar;" || !bytes.Contains(b, []byte("<!--keep this-->")) || m2["text"].Rect.X != 195 {
		t.Fatal(string(b))
	}
}
func TestCompressed(t *testing.T) {
	d := emptyDoc()
	p := d.Pages[0]
	id := p.addVertex("ellipse", "中文", Rect{20, 40, 100, 60})
	s, e := encodeCompressed(p.Model.bytes())
	if e != nil {
		t.Fatal(e)
	}
	src := []byte("<mxfile><diagram id=\"p\" name=\"first\">" + s + "</diagram></mxfile>")
	a, e := loadDiagram(src)
	if e != nil {
		t.Fatal(e)
	}
	b, e := a.marshal()
	if e != nil || !bytes.Equal(src, b) {
		t.Fatal("unchanged compressed page not preserved", e, string(b))
	}
	cellMap(a.Pages[0])[id].label("a+b % & 中文")
	b, e = a.marshal()
	if e != nil {
		t.Fatal(e)
	}
	z, e := loadDiagram(b)
	if e != nil || cellMap(z.Pages[0])[id].Value != "a+b % & 中文" {
		t.Fatal(e)
	}
}
func TestImageRoundTrip(t *testing.T) {
	s := newSession(1, "sample.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	p := s.page()
	a := p.addVertex("rect", "输入", Rect{10, 10, 120, 50})
	b := p.addVertex("ellipse", "Output", Rect{230, 20, 120, 50})
	p.addEdge(a, b)
	for _, ext := range []string{".drawio.svg", ".drawio.png"} {
		image, model, e := s.saveBytes("sample" + ext)
		if e != nil {
			t.Fatal(e)
		}
		if ext == ".drawio.png" {
			if _, e := png.Decode(bytes.NewReader(image)); e != nil {
				t.Fatal(e)
			}
		}
		raw, e := extractModel(image)
		if e != nil || !bytes.Equal(raw, model) {
			t.Fatal(ext, e)
		}
		x, e := loadDiagram(raw)
		if e != nil || len(cells(x.Pages[0])) != 3 {
			t.Fatal(ext, e)
		}
	}
}
func TestExportRejectUnsupported(t *testing.T) {
	s := newSession(1, "sample.drawio", nil)
	if e := s.load([]byte(complexDoc)); e != nil {
		t.Fatal(e)
	}
	for _, ext := range []string{".drawio.svg", ".drawio.png"} {
		if _, _, e := s.saveBytes("sample" + ext); e == nil {
			t.Fatal("unsupported export succeeded")
		}
	}
	if _, _, e := s.saveBytes("sample.drawio"); e != nil {
		t.Fatal(e)
	}
}
func TestInputAndHistory(t *testing.T) {
	s := newSession(1, "new.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.LayoutW = 1000
	s.LayoutH = 700
	s.initView()
	s.Tool = "rect"
	s.input([]Event{{Type: "down", Button: "left", X: 200, Y: 180}, {Type: "move", X: 330, Y: 240}, {Type: "up", Button: "left", X: 330, Y: 240}})
	if len(cells(s.page())) != 1 || !s.Dirty() {
		t.Fatal("drawing failed")
	}
	id := s.only()
	r := cellMap(s.page())[id].Rect
	s.input([]Event{{Type: "down", Button: "left", X: 250, Y: 200}, {Type: "move", X: 280, Y: 220}, {Type: "up", Button: "left", X: 280, Y: 220}})
	r2 := cellMap(s.page())[id].Rect
	if r2.X <= r.X || r2.Y <= r.Y {
		t.Fatal("drag failed", r, r2)
	}
	s.history(false)
	if cellMap(s.page())[id].Rect.X != r.X {
		t.Fatal("undo drag")
	}
	s.history(false)
	if len(cells(s.page())) != 0 || s.Dirty() {
		t.Fatal("undo initial")
	}
	s.history(true)
	if len(cells(s.page())) != 1 || !s.Dirty() {
		t.Fatal("redo")
	}
	s.button("addPage")
	if len(s.Doc.Pages) != 2 {
		t.Fatal("add page")
	}
}
func TestMalformed(t *testing.T) {
	for _, s := range []string{"<!DOCTYPE mxfile><mxfile/>", "<mxfile><diagram>bad!</diagram></mxfile>", "<mxfile/><mxfile/>", "<mxGraphModel><root>"} {
		if _, e := loadDiagram([]byte(s)); e == nil {
			t.Fatal("accepted", s)
		}
	}
	if _, e := extractModel([]byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>")); e == nil {
		t.Fatal("accepted non-diagram SVG")
	}
	if _, e := parseXML([]byte(strings.Repeat("<x>", 130) + strings.Repeat("</x>", 130))); e == nil {
		t.Fatal("accepted deep XML")
	}
}

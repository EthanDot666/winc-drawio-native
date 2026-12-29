package main

import (
	"bytes"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

const classicFixture = `<mxGraphModel grid="0" page="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="2" parent="0"/><mxCell id="a" parent="1" vertex="1" style="rounded=0;whiteSpace=wrap;html=1;" value="A"><mxGeometry x="100" y="100" width="100" height="60" as="geometry"/></mxCell><mxCell id="b" parent="1" vertex="1" style="rounded=0;whiteSpace=wrap;html=1;" value="B"><mxGeometry x="350" y="230" width="100" height="60" as="geometry"/></mxCell><mxCell id="c" parent="2" vertex="1"><mxGeometry x="100" y="350" width="50" height="40" as="geometry"/></mxCell><mxCell id="edge" parent="1" edge="1" source="a" target="b" style="edgeStyle=orthogonalEdgeStyle;endArrow=classic;entryX=0;entryY=0.5;exitX=1;exitY=0.5;html=1;"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="250" y="130"/><mxPoint x="250" y="260"/></Array></mxGeometry></mxCell></root></mxGraphModel>`

func classicSession(t *testing.T) *Session {
	t.Helper()
	s := newSession(1, "example.drawio", nil)
	if e := s.load([]byte(classicFixture)); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 1698, 1050
	s.initView()
	return s
}
func clickClassic(t *testing.T, s *Session, id string, popup bool) {
	t.Helper()
	bs := s.buttons(s.LayoutW, s.LayoutH)
	if popup {
		_, bs = s.popupButtons()
	}
	for _, b := range bs {
		if b.ID == id {
			if b.Disabled {
				t.Fatal("disabled", id)
			}
			x, y := b.R.X+b.R.W/2, b.R.Y+b.R.H/2
			s.input([]Event{{Type: "down", Button: "left", X: x, Y: y}, {Type: "up", Button: "left", X: x, Y: y}})
			return
		}
	}
	t.Fatalf("missing %s (popup=%v)", id, popup)
}
func TestClassicMenuLayoutAndView(t *testing.T) {
	s := classicSession(t)
	original := s.data()
	for _, m := range classicMenus {
		clickClassic(t, s, "menu:"+m.id, false)
		if s.Popup != m.id {
			t.Fatal("menu not open", m)
		}
		_, bs := s.popupButtons()
		if len(bs) < 3 {
			t.Fatal("empty menu", m)
		}
		s.input([]Event{{Type: "key", Key: "Escape"}})
		if s.Popup != "" {
			t.Fatal("Escape failed")
		}
	}
	s.HideShapes = true
	s.HideFormat = false
	clickClassic(t, s, "chrome:fullscreen", false)
	if !s.HideShapes || !s.HideFormat || s.canvasRect().W != 1698 {
		t.Fatal("fullscreen")
	}
	clickClassic(t, s, "chrome:fullscreen", false)
	if !s.HideShapes || s.HideFormat {
		t.Fatal("fullscreen restore")
	}
	clickClassic(t, s, "chrome:collapse", false)
	if !s.ChromeCollapsed || s.canvasRect().Y != 34 {
		t.Fatal("collapse real canvas")
	}
	_ = renderFrame(s, 1698, 1050, 1)
	clickClassic(t, s, "chrome:collapse", false)
	if s.canvasRect().Y != 66 {
		t.Fatal("expand canvas")
	}
	clickClassic(t, s, "menu:zoom", false)
	clickClassic(t, s, "zoom:200", true)
	if math.Abs(s.Zoom-2) > .0001 {
		t.Fatal("zoom preset")
	}
	clickClassic(t, s, "menu:file", false)
	clickClassic(t, s, "guide:save", true)
	if !strings.Contains(s.Message, "Ctrl+S") {
		t.Fatal("host save guidance")
	}
	clickClassic(t, s, "menu:view", false)
	s.input([]Event{{Type: "down", Button: "left", X: 1100, Y: 800}, {Type: "up", Button: "left", X: 1100, Y: 800}})
	if s.Popup != "" || !bytes.Equal(original, s.data()) || s.Dirty() || s.Version != 0 {
		t.Fatal("view/menu mutated document")
	}
	// Narrow pane uses a single menu with real choices. All popup rows fit.
	s.LayoutW, s.LayoutH = 430, 270
	clickClassic(t, s, "menu:main", false)
	clickClassic(t, s, "menu:edit", true)
	box, bs := s.popupButtons()
	if len(bs) == 0 || box.X+box.W > 430 || box.Y+box.H > 270 {
		t.Fatal("narrow popup geometry", box)
	}
	s.input([]Event{{Type: "wheel", Dy: 1}})
	s.input([]Event{{Type: "key", Key: "Escape"}})
	other := classicSession(t)
	if other.Popup != "" || other.ChromeFullscreen || other.ChromeCollapsed {
		t.Fatal("cross-tab chrome state")
	}
}
func TestClassicStylesOrderAndRouting(t *testing.T) {
	s := classicSession(t)
	s.Selected = map[string]bool{"a": true, "c": true}
	if s.classicReorderable() {
		t.Fatal("different-parent z order enabled")
	}
	old := s.data()
	s.button("chrome:front")
	if !bytes.Equal(old, s.data()) {
		t.Fatal("cross-layer reorder")
	}
	s.Selected = map[string]bool{"a": true}
	clickClassic(t, s, "chrome:front", false)
	order := s.graph().children["1"]
	if order[len(order)-1].ID != "a" {
		t.Fatal("front not applied")
	}
	// Reference ids and existing connecting edge retained.
	edge := s.graph().cells["edge"]
	if edge.Source != "a" || edge.Target != "b" {
		t.Fatal("reorder changed connection")
	}
	clickClassic(t, s, "chrome:back", false)
	if s.graph().children["1"][0].ID != "a" {
		t.Fatal("back not applied")
	}
	clickClassic(t, s, "menu:fill", false)
	clickClassic(t, s, "chrome:color:fill:#dae8fc", true)
	if styleValue(s.graph().cells["a"].Style, "fillColor") != "#dae8fc" {
		t.Fatal("fill")
	}
	clickClassic(t, s, "menu:line", false)
	clickClassic(t, s, "chrome:color:line:#6c8ebf", true)
	if styleValue(s.graph().cells["a"].Style, "strokeColor") != "#6c8ebf" {
		t.Fatal("line")
	}
	clickClassic(t, s, "chrome:shadow", false)
	if styleValue(s.graph().cells["a"].Style, "shadow") != "1" {
		t.Fatal("shadow not set")
	}
	s.button("undo")
	if styleValue(s.graph().cells["a"].Style, "shadow") == "1" {
		t.Fatal("shadow undo")
	}
	s.button("redo")
	if styleValue(s.graph().cells["a"].Style, "shadow") != "1" {
		t.Fatal("shadow redo")
	}
	s.Selected = map[string]bool{"edge": true}
	if len(s.selectedForChrome("shadow")) != 0 {
		t.Fatal("edge shadow exposed")
	}
	geometry := s.graph().cells["edge"].G
	before := len(explicitWaypoints(s.graph().cells["edge"]))
	clickClassic(t, s, "menu:connection", false)
	clickClassic(t, s, "menu:endArrow", true)
	clickClassic(t, s, "chrome:marker:endArrow:diamond", true)
	clickClassic(t, s, "menu:route", false)
	clickClassic(t, s, "chrome:route:polyline", true)
	edge = s.graph().cells["edge"]
	if styleValue(edge.Style, "edgeStyle") != "" || styleValue(edge.Style, "endArrow") != "diamond" || edge.Source != "a" || edge.Target != "b" || edge.G != geometry || len(explicitWaypoints(edge)) != before || styleValue(edge.Style, "entryX") != "0" {
		t.Fatal("routing lost model/anchors")
	}
	clickClassic(t, s, "menu:route", false)
	clickClassic(t, s, "chrome:route:orthogonal", true)
	if styleValue(s.graph().cells["edge"].Style, "edgeStyle") != "orthogonalEdgeStyle" {
		t.Fatal("orthogonal routing")
	}
	s.button("undo")
	if styleValue(s.graph().cells["edge"].Style, "edgeStyle") != "" {
		t.Fatal("routing undo")
	}
	s.button("redo")
	if styleValue(s.graph().cells["edge"].Style, "edgeStyle") != "orthogonalEdgeStyle" {
		t.Fatal("routing redo")
	}
	b := s.graph().cells["edge"]
	updateStyle(b, "edgeStyle", "elbowEdgeStyle")
	s.Selected = map[string]bool{"edge": true}
	if len(s.selectedForChrome("route")) != 0 {
		t.Fatal("unverified routing enabled")
	}
	s.ReadOnly = true
	if len(s.selectedForChrome("arrow")) != 0 || s.classicReorderable() {
		t.Fatal("locked toolbar enabled")
	}
}
func TestVerifiedRectangleShadowSVGAndPNG(t *testing.T) {
	b, e := os.ReadFile("../tests/qualification/official-shadow.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(b, []byte("drop-shadow")) || !bytes.Contains(b, []byte("shadow=1;")) {
		t.Fatal("official fixture missing shadow evidence")
	}
	s := newSession(1, "a.drawio.svg", nil)
	if e = s.load(b); e != nil {
		t.Fatal(e)
	}
	g := s.graph()
	c := g.order[0]
	st := styleMap(c.Style)
	if !plainShadowShape(c, st) {
		t.Fatal("official rectangle not accepted")
	}
	s.ExportTransparent = true
	s.ExportBorder = 0
	rect, e := s.exportRect()
	if e != nil {
		t.Fatal(e)
	}
	svg, model, e := s.saveBytes("new.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(svg, []byte("fill-opacity")) {
		t.Fatal("shadow SVG missing native mask")
	}
	if _, _, e := safeSVG(svg); e != nil {
		t.Fatal("generated shadow SVG rejected", e)
	}
	p, _, e := s.saveBytes("new.drawio.png")
	if e != nil {
		t.Fatal(e)
	}
	im, e := png.Decode(bytes.NewReader(p))
	if e != nil {
		t.Fatal(e)
	}
	ar := absRect(c, g.cells)
	x, y := int(ar.X+ar.W+2-rect.X), int(ar.Y+ar.H/2-rect.Y)
	got := color.NRGBAModel.Convert(im.At(x, y)).(color.NRGBA)
	if got.A < 25 || got.A > 64 || got.R != 0 || got.G != 0 || got.B != 0 {
		t.Fatalf("shadow raster sample %v", got)
	}
	for _, data := range [][]byte{svg, p} {
		next := newSession(2, "b", nil)
		if e := next.load(data); e != nil || !bytes.Equal(next.data(), model) {
			t.Fatal("shadow model roundtrip", e)
		}
	}
	if path := os.Getenv("NATIVE_SHADOW_REVERSE"); path != "" {
		if e := os.WriteFile(path, svg, 0600); e != nil {
			t.Fatal(e)
		}
	}
	// Unsupported rounded/opacity combinations must not silently export.
	updateStyle(c, "rounded", "1")
	if _, _, e = s.saveBytes("bad.drawio.svg"); e == nil {
		t.Fatal("unverified shadow combination exported")
	}
}

package main

import (
	"bytes"
	"math"
	"testing"
)

func TestEdgeLabelAnchorDistanceAndOffset(t *testing.T) {
	for _, tc := range []struct {
		name     string
		path     []Pt
		x, y     float64
		offset   Pt
		relative bool
		want     Pt
	}{
		{"straight right", []Pt{{0, 0}, {100, 0}}, 0, 10, Pt{3, 4}, true, Pt{53, -6}},
		{"straight left", []Pt{{100, 0}, {0, 0}}, 0, 10, Pt{3, 4}, true, Pt{53, 14}},
		{"vertical down", []Pt{{10, 10}, {10, 110}}, 0, 8, Pt{-2, 3}, true, Pt{16, 63}},
		{"vertical up", []Pt{{10, 110}, {10, 10}}, 0, 8, Pt{}, true, Pt{2, 60}},
		{"unequal elbow", []Pt{{0, 0}, {160, 0}, {160, 40}}, 0, 10, Pt{4, 5}, true, Pt{104, -5}},
		{"past bend", []Pt{{0, 0}, {160, 0}, {160, 40}}, .8, 10, Pt{4, 5}, true, Pt{174, 25}},
		{"at bend duplicates", []Pt{{0, 0}, {100, 0}, {100, 0}, {100, 100}}, 0, 10, Pt{}, true, Pt{110, 0}},
		{"last endpoint duplicate", []Pt{{0, 0}, {100, 0}, {100, 0}}, 1, 10, Pt{}, true, Pt{100, -10}},
		{"absolute location", []Pt{{0, 0}, {160, 0}, {160, 40}}, .8, 10, Pt{3, 5}, false, Pt{83, 25}},
		{"degenerate", []Pt{{3, 4}, {3, 4}}, 0, 10, Pt{2, 3}, true, Pt{5, 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := elem("mxGeometry", map[string]string{"as": "geometry"})
			g.Kids = append(g.Kids, elem("mxPoint", map[string]string{"as": "offset", "x": fmtNum(tc.offset.X), "y": fmtNum(tc.offset.Y)}))
			c := &Cell{G: g, Relative: tc.relative, Rect: Rect{X: tc.x, Y: tc.y}}
			got := edgeLabelAnchor(c, tc.path)
			if math.Hypot(got.X-tc.want.X, got.Y-tc.want.Y) > 1e-7 {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
		})
	}
}
func TestEdgeLabelExportCoordinatesAndUnknownXML(t *testing.T) {
	source := []byte(`<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="e" parent="1" edge="1" value="A longer connector caption with meaningful offset" style="html=0;endArrow=block;fontSize=12;"><mxGeometry relative="1" x="0.2" y="20" as="geometry"><mxPoint x="10" y="40" as="sourcePoint"/><mxPoint x="210" y="80" as="targetPoint"/><Array as="points"><mxPoint x="210" y="40"/></Array><mxPoint x="3" y="5" as="offset"/></mxGeometry></mxCell></root><vendorMetadata keep="true"/></mxGraphModel>`)
	s := newSession(1, "synthetic.drawio", nil)
	if e := s.load(source); e != nil {
		t.Fatal(e)
	}
	original := s.data()
	c := cellMap(s.page())["e"]
	st := styleMap(c.Style)
	path := edgePath(c, cellMap(s.page()))
	p := edgeLabelAnchor(c, path)
	if p != (Pt{157, 25}) {
		t.Fatalf("bad expected path anchor %+v", p)
	}
	lb := edgeLabelRect(c, path, 12, st)
	if lb.W <= 160 || math.Abs(lb.X+lb.W/2-p.X) > 0.01 || math.Abs(lb.Y+lb.H/2-p.Y) > 0.01 {
		t.Fatal(lb, p)
	}
	svg, expected, e := s.saveBytes("synthetic.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	raw, e := extractModel(svg)
	if e != nil || !bytes.Equal(raw, expected) || !bytes.Equal(s.data(), original) || !bytes.Contains(raw, []byte("vendorMetadata")) || s.Dirty() {
		t.Fatal("source changed", e)
	}
	n, e := parseXML(svg)
	if e != nil {
		t.Fatal(e)
	}
	var label *Node
	for _, k := range n.Kids {
		if k.Name.Local == "text" {
			label = k
			break
		}
	}
	if label == nil {
		t.Fatal("missing SVG label")
	}
	// SVG renderer writes document-space shared label origin and viewBox.
	ls, e := safeExportLabel(c.Value, st, lb, 12, 0)
	if e != nil {
		t.Fatal(e)
	}
	x, y := labelLineOrigin(lb, ls, 0, 12, "center", "middle")
	if math.Abs(num(label.get("x"), 0)-x) > .02 || math.Abs(num(label.get("y"), 0)-y) > .02 {
		t.Fatal("label baseline diverges", label.Attr, x, y)
	}
	if png, _, e := s.saveBytes("synthetic.drawio.png"); e != nil || len(png) == 0 {
		t.Fatal(e)
	}
}
func TestVertexLabelPaddingScalesWithZoom(t *testing.T) {
	world := Rect{20, 30, 100, 40}
	a := generalLabelRect(world, "rect", map[string]string{}, 12, 1)
	for _, z := range []float64{.5, 1.25, 2} {
		zoomed := Rect{world.X * z, world.Y * z, world.W * z, world.H * z}
		b := generalLabelRect(zoomed, "rect", map[string]string{}, 12*z, z)
		if b != (Rect{a.X * z, a.Y * z, a.W * z, a.H * z}) {
			t.Fatal("zoom changes logical label area", z, b)
		}
	}
}

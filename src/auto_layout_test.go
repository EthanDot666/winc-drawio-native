package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

const autoLayoutDemo = `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="root" value="root" vertex="1" parent="1" style="rounded=1;html=0;"><mxGeometry x="300" y="200" width="100" height="50" as="geometry"/></mxCell><mxCell id="left" value="left" vertex="1" parent="1" style="rhombus;html=0;"><mxGeometry x="20" y="70" width="80" height="60" as="geometry"/></mxCell><mxCell id="right" value="right" vertex="1" parent="1" style="ellipse;html=0;"><mxGeometry x="460" y="30" width="120" height="80" as="geometry"/></mxCell><mxCell id="leaf" value="leaf" vertex="1" parent="1" style="html=0;"><mxGeometry x="160" y="310" width="60" height="40" as="geometry"/></mxCell><mxCell id="isolated" value="isolated" vertex="1" parent="1" style="html=0;"><mxGeometry x="800" y="200" width="80" height="60" as="geometry"/></mxCell><mxCell id="edge-left" value="A" edge="1" parent="1" source="root" target="left" style="edgeStyle=orthogonalEdgeStyle;endArrow=block;html=0;"><mxGeometry relative="1" as="geometry" x="0.3" y="5"><mxPoint as="offset" x="3" y="4"/></mxGeometry></mxCell><mxCell id="edge-right" value="B" edge="1" parent="1" source="root" target="right" style="edgeStyle=orthogonalEdgeStyle;endArrow=block;html=0;"><mxGeometry relative="1" as="geometry"/></mxCell><mxCell id="edge-leaf" value="C" edge="1" parent="1" source="left" target="leaf" style="edgeStyle=orthogonalEdgeStyle;endArrow=block;html=0;"><mxGeometry relative="1" as="geometry"/></mxCell></root></mxGraphModel>`

func autoLayoutSession(t *testing.T, raw string) *Session {
	t.Helper()
	s := newSession(1, "layout.drawio", nil)
	if e := s.load([]byte(raw)); e != nil {
		t.Fatal(e)
	}
	return s
}
func TestAutoLayoutModesPreserveDataAndUndo(t *testing.T) {
	for _, kind := range []string{"vertical-flow", "horizontal-flow", "vertical-tree", "horizontal-tree"} {
		t.Run(kind, func(t *testing.T) {
			s := autoLayoutSession(t, autoLayoutDemo)
			initial := s.data()
			old := s.graph()
			oldVersion := s.Version
			if !s.canLayout(kind) {
				t.Fatal("layout not offered")
			}
			if e := s.autoLayout(kind); e != nil {
				t.Fatal(e)
			}
			if s.Version != oldVersion+1 || len(s.Undo) != 1 || !s.Dirty() {
				t.Fatal("not exactly one undo operation")
			}
			next := s.graph()
			h := strings.HasPrefix(kind, "horizontal")
			primary := func(c *Cell) (float64, float64) {
				if h {
					return c.Rect.X, c.Rect.W
				}
				return c.Rect.Y, c.Rect.H
			}
			cross := func(c *Cell) (float64, float64) {
				if h {
					return c.Rect.Y, c.Rect.H
				}
				return c.Rect.X, c.Rect.W
			}
			for _, id := range []string{"root", "left", "right", "leaf", "isolated"} {
				a, b := old.cells[id], next.cells[id]
				if a.Rect.W != b.Rect.W || a.Rect.H != b.Rect.H || a.Style != b.Style || a.Value != b.Value || a.Parent != b.Parent {
					t.Fatal("vertex data changed", id)
				}
			}
			for _, id := range []string{"edge-left", "edge-right", "edge-leaf"} {
				a, b := old.cells[id], next.cells[id]
				if !bytes.Equal(a.Outer.bytes(), b.Outer.bytes()) {
					t.Fatal("edge changed", id)
				}
				x, w := primary(next.cells[b.Source])
				y, _ := primary(next.cells[b.Target])
				if y < x+w+autoLayoutRankGap-0.01 {
					t.Fatal("rank ordering", id, x, w, y)
				}
			}
			left, wl := cross(next.cells["left"])
			right, _ := cross(next.cells["right"])
			if right < left+wl+autoLayoutNodeGap-0.01 {
				t.Fatal("siblings overlap")
			}
			isolated, _ := cross(next.cells["isolated"])
			_, wr := cross(next.cells["right"])
			if isolated < right+wr {
				t.Fatal("disconnected component overlaps")
			}
			after := s.data()
			if e := s.autoLayout(kind); e != nil || !bytes.Equal(after, s.data()) || s.Version != oldVersion+1 {
				t.Fatal("non-idempotent layout", e)
			}
			s.history(false)
			if !bytes.Equal(initial, s.data()) {
				t.Fatal("undo changed source")
			}
			s.history(true)
			if !bytes.Equal(after, s.data()) {
				t.Fatal("redo changed source")
			}
		})
	}
}
func TestAutoLayoutOfficialVerticalOracle(t *testing.T) {
	b, e := os.ReadFile("../tests/qualification/official-vertical-layout.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := autoLayoutSession(t, string(b))
	before := s.data()
	if e = s.autoLayout("vertical-flow"); e != nil || !bytes.Equal(before, s.data()) {
		t.Fatal("official aligned 3-node output should be idempotent and preserve generated waypoints", e)
	}
	if e = s.autoLayout("horizontal-flow"); e == nil || !bytes.Equal(before, s.data()) {
		t.Fatal("differential route movement must refuse", e)
	}
	// Strip explicit points from a test-only copy, de-arrange the vertices while
	// retaining original min bounds, then verify native flow recovers the official
	// three-node vertical positions and dimensions (not claiming engine parity).
	g := s.graph()
	expected := map[string]Rect{}
	for _, c := range g.order {
		if c.Edge {
			c.G.Kids = nil
		} else {
			expected[c.ID] = c.Rect
		}
	}
	for _, c := range g.order {
		if !c.Vertex {
			continue
		}
		switch c.Rect.Y {
		case 360:
			c.G.set("x", "650")
		case 470:
			c.G.set("y", "380")
		case 560:
			c.G.set("y", "720")
		}
	}
	if e = s.autoLayout("vertical-flow"); e != nil {
		t.Fatal(e)
	}
	for id, want := range expected {
		if got := s.graph().cells[id].Rect; got != want {
			t.Fatal("official geometry oracle", id, got, want)
		}
	}
}
func TestAutoLayoutSelectionAndRefusals(t *testing.T) {
	tests := []struct {
		name, raw, kind, reason string
		selected                map[string]bool
	}{
		{"crossing", autoLayoutDemo, "vertical-flow", "outside", map[string]bool{"root": true, "left": true}},
		{"locked edge", strings.Replace(autoLayoutDemo, `id="edge-left" value=`, `id="edge-left" locked="1" value=`, 1), "vertical-flow", "protected", nil},
		{"locked node", strings.Replace(autoLayoutDemo, `id="left" value=`, `id="left" locked="1" value=`, 1), "vertical-flow", "outside", nil},
		{"cycle", strings.Replace(autoLayoutDemo, `source="left" target="leaf"`, `source="left" target="root"`, 1), "vertical-flow", "acyclic", nil},
		{"merge not tree", strings.Replace(autoLayoutDemo, `source="left" target="leaf"`, `source="left" target="right"`, 1), "vertical-tree", "one parent", nil},
		{"route", strings.Replace(autoLayoutDemo, `<mxPoint as="offset" x="3" y="4"/>`, `<mxPoint as="offset" x="3" y="4"/><Array as="points"><mxPoint x="100" y="100"/></Array>`, 1), "vertical-flow", "explicit waypoint", nil},
		{"unknown route", strings.Replace(autoLayoutDemo, `edgeStyle=orthogonalEdgeStyle;endArrow=block`, `edgeStyle=customConnector;endArrow=block`, 1), "vertical-flow", "complex", nil},
		{"duplicate identity", strings.Replace(autoLayoutDemo, `id="isolated" value=`, `id="root" value=`, 1), "vertical-flow", "malformed", nil},
		{"multi-layer", strings.Replace(strings.Replace(autoLayoutDemo, `<mxCell id="1" parent="0"/>`, `<mxCell id="1" parent="0"/><mxCell id="other" parent="0"/>`, 1), `id="isolated" value="isolated" vertex="1" parent="1"`, `id="isolated" value="isolated" vertex="1" parent="other"`, 1), "vertical-flow", "one editable layer", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := autoLayoutSession(t, tt.raw)
			if tt.selected != nil {
				s.Selected = tt.selected
			}
			before := s.data()
			v := s.Version
			e := s.autoLayout(tt.kind)
			if e == nil || !strings.Contains(e.Error(), tt.reason) || !bytes.Equal(before, s.data()) || s.Version != v || len(s.Undo) != 0 {
				t.Fatal("unsafe layout did not refuse atomically", e)
			}
		})
	}
	// A selected closed subtree plus its selected connectors can be laid out
	// without touching a disconnected unselected item.
	s := autoLayoutSession(t, autoLayoutDemo)
	s.Selected = map[string]bool{"root": true, "left": true, "right": true, "leaf": true, "edge-left": true}
	old := s.graph().cells["isolated"].Outer.bytes()
	if e := s.autoLayout("horizontal-tree"); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(old, s.graph().cells["isolated"].Outer.bytes()) {
		t.Fatal("unselected vertex modified")
	}
	// DAG merges are valid for flow, but not for trees.
	s = autoLayoutSession(t, tests[4].raw)
	if e := s.autoLayout("vertical-flow"); e != nil {
		t.Fatal(e)
	}
}
func TestAutoLayoutBounds(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>`)
	for i := 0; i <= maxAutoLayoutVertices; i++ {
		fmt.Fprintf(&b, `<mxCell id="vertex-%d" vertex="1" parent="1" style="html=0;"><mxGeometry x="0" y="0" width="40" height="20" as="geometry"/></mxCell>`, i)
	}
	b.WriteString(`</root></mxGraphModel>`)
	s := autoLayoutSession(t, b.String())
	before := s.data()
	if e := s.autoLayout("vertical-flow"); e == nil || !strings.Contains(e.Error(), "vertex limit") || !bytes.Equal(before, s.data()) {
		t.Fatal("limit was not enforced", e)
	}
}

func TestAutoLayoutTranslatesCommonWaypointDelta(t *testing.T) {
	// Two weak components, each a two-node chain already rank-aligned, but
	// the second component has a large initial offset. Packing it translates
	// both endpoints and its explicit route by the exact same vector.
	raw := `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>
 <mxCell id="a" vertex="1" parent="1"><mxGeometry x="0" y="0" width="80" height="50" as="geometry"/></mxCell>
 <mxCell id="b" vertex="1" parent="1"><mxGeometry x="0" y="80" width="80" height="50" as="geometry"/></mxCell>
 <mxCell id="c" vertex="1" parent="1"><mxGeometry x="500" y="200" width="80" height="50" as="geometry"/></mxCell>
 <mxCell id="d" vertex="1" parent="1"><mxGeometry x="500" y="280" width="80" height="50" as="geometry"/></mxCell>
 <mxCell id="ab" edge="1" parent="1" source="a" target="b" style="edgeStyle=orthogonalEdgeStyle;"><mxGeometry relative="1" as="geometry"/></mxCell>
 <mxCell id="cd" edge="1" parent="1" source="c" target="d" style="edgeStyle=orthogonalEdgeStyle;"><mxGeometry relative="1" as="geometry" x="0.2" y="7"><Array as="points"><mxPoint x="540" y="265"/></Array><mxPoint as="offset" x="5" y="8"/></mxGeometry></mxCell>
 </root></mxGraphModel>`
	s := autoLayoutSession(t, raw)
	before := s.data()
	if e := s.autoLayout("vertical-flow"); e != nil {
		t.Fatal(e)
	}
	g := s.graph()
	c, d, edge := g.cells["c"], g.cells["d"], g.cells["cd"]
	if c.Rect.X != 170 || c.Rect.Y != 0 || d.Rect.X != 170 || d.Rect.Y != 80 || pointFrom(explicitWaypoints(edge)[0]) != (Pt{210, 65}) {
		t.Fatal("expected common offset", c.Rect, d.Rect, pointFrom(explicitWaypoints(edge)[0]))
	}
	if edge.G.get("x") != "0.2" || edge.G.get("y") != "7" || pointFrom(pointAttr(edge, "offset")) != (Pt{5, 8}) {
		t.Fatal("relative label offset changed")
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("waypoint translation not undone")
	}
}

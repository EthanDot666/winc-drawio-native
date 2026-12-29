package main

import (
	"bytes"
	"image/png"
	"os"
	"strings"
	"testing"
)

func compositeFixture(t *testing.T) *Session {
	t.Helper()
	raw, e := os.ReadFile("../tests/qualification/shape-type-reuse.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "reuse.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	return s
}
func TestCompositeTypeFingerprintAndInsert(t *testing.T) {
	s := compositeFixture(t)
	g := s.graph()
	before := s.data()
	a, ok := captureReuseComposite(g, g.cells["unit-alpha"])
	if !ok {
		t.Fatal("alpha composite refused")
	}
	b, ok := captureReuseComposite(g, g.cells["unit-beta"])
	if !ok || a.Key != b.Key {
		t.Fatal("same geometry at other scale/colors", a.Key, b.Key)
	}
	v, ok := captureReuseComposite(g, g.cells["unit-other"])
	if !ok || v.Key == a.Key {
		t.Fatal("different local geometry merged")
	}
	if len(a.Parts) != 3 || a.Bytes <= 0 || a.Bytes > maxReuseCompositeBytes {
		t.Fatal(a)
	}
	for _, p := range a.Parts {
		raw := p.Node.bytes()
		if p.Node.get("id") != "" || p.Node.get("parent") != "" || p.Node.get("value") != "" || bytes.Contains(raw, []byte("unit-alpha")) || bytes.Contains(raw, []byte("Mark A")) {
			t.Fatal("source identity leaked", string(raw))
		}
	}
	if a.Parts[1].Node.child("mxGeometry").get("relative") != "1" || len(a.Parts[2].Path) != 2 {
		t.Fatal("missing true relative triangle or free line")
	}
	if !bytes.Equal(before, s.data()) {
		t.Fatal("capture mutated source")
	}
	target := newSession(2, "native-composite.drawio", nil)
	_ = target.load(nil)
	clean := target.data()
	id := ""
	target.change(func() { id = insertReuseComposite(target, a, Pt{220, 250}) })
	if id == "" {
		t.Fatal("insert failed")
	}
	gg := target.graph()
	outer := gg.cells[id]
	children := gg.children[id]
	if len(children) != 2 || outer.Value != "" || children[0].Value != "" || children[1].Value != "" || !children[0].Relative || children[1].Source != "" || children[1].Target != "" {
		t.Fatal("insert semantics")
	}
	if outer.ID == "unit-alpha" || children[0].ID == "unit-alpha-mark" || children[1].ID == "unit-alpha-line" {
		t.Fatal("old IDs retained")
	}
	r := absRect(outer, gg.cells)
	mark := absRect(children[0], gg.cells)
	path := edgePath(children[1], gg.cells)
	if mark.X-r.X != 6 || mark.Y-r.Y != 36 || path[0] != (Pt{r.X + 5, r.Y + 88}) || path[1] != (Pt{r.X + 19, r.Y + 88}) {
		t.Fatal(r, mark, path)
	}
	if !explicitlyConnectable(outer) || explicitlyConnectable(children[0]) {
		t.Fatal("connectable semantics changed")
	}
	inserted := target.data()
	target.history(false)
	if !bytes.Equal(clean, target.data()) {
		t.Fatal("not atomic undo")
	}
	target.history(true)
	if !bytes.Equal(inserted, target.data()) {
		t.Fatal("redo changed XML")
	}
	// External connectors to the copied outer body use ordinary perimeter ports.
	target.change(func() {
		leaf := target.addVertex("rect", "", Rect{80, 250, 80, 40})
		if target.addEdge(leaf, id) == "" {
			t.Fatal("parent port")
		}
	})
	for _, ext := range []string{"svg", "png"} {
		out, model, e := target.saveBytes("native.drawio." + ext)
		if e != nil {
			t.Fatal(ext, e)
		}
		if ext == "svg" {
			if bytes.Count(out, []byte("<polygon")) < 3 || bytes.Count(out, []byte("<polyline")) < 2 {
				t.Fatal("missing child outline/line")
			}
		} else {
			im, e := png.Decode(bytes.NewReader(out))
			if e != nil || im.Bounds().Dx() < 100 {
				t.Fatal(e)
			}
		}
		re := newSession(3, "reload.drawio."+ext, nil)
		if e = re.load(out); e != nil || !bytes.Equal(model, re.data()) {
			t.Fatal(e)
		}
	}
}
func TestCompositeRefusalsPreserveOriginal(t *testing.T) {
	for _, kind := range []string{"child-link", "unknown-attribute", "unknown-geometry", "hidden", "locked", "relative-ancestor", "outside", "attached-line", "resource", "too-deep"} {
		t.Run(kind, func(t *testing.T) {
			s := compositeFixture(t)
			g := s.graph()
			outer := g.cells["unit-alpha"]
			mark := g.cells["unit-alpha-mark"]
			line := g.cells["unit-alpha-line"]
			switch kind {
			case "child-link":
				s.page().addEdge("rect-first", mark.ID)
			case "unknown-attribute":
				mark.Node.set("custom", "value")
			case "unknown-geometry":
				mark.G.Kids = append(mark.G.Kids, elem("mxPoint", map[string]string{"x": "1", "y": "2", "as": "offset"}))
			case "hidden":
				mark.Node.set("visible", "0")
			case "locked":
				mark.Node.set("locked", "1")
			case "relative-ancestor":
				id := s.page().addVertex("rect", "", Rect{1, 1, 2, 2})
				s.graph().cells[id].Node.set("parent", mark.ID)
			case "outside":
				mark.G.set("x", "0.9")
			case "attached-line":
				line.Node.set("source", outer.ID)
			case "resource":
				updateStyle(mark, "image", "https://example.invalid/file")
			case "too-deep":
				parent := outer.ID
				for i := 0; i < 6; i++ {
					id := s.page().addVertex("rect", "", Rect{0, 0, 12, 12})
					c := s.graph().cells[id]
					c.Node.set("parent", parent)
					parent = id
				}
			}
			before := s.data()
			g = s.graph()
			if _, ok := captureReuseComposite(g, g.cells[outer.ID]); ok || !bytes.Equal(before, s.data()) {
				t.Fatal("unsafe composite accepted or modified", kind)
			}
		})
	}
}
func TestCompositeNestedGroupAndIgnoredLabel(t *testing.T) {
	s := compositeFixture(t)
	g := s.graph()
	outer := g.cells["unit-alpha"]
	first, ok := captureReuseComposite(g, outer)
	if !ok {
		t.Fatal("first")
	}
	id := s.page().addVertex("text", "Extra blanked label", Rect{0, 0, 10, 10})
	c := s.graph().cells[id]
	c.Node.set("parent", outer.ID)
	ng := s.graph()
	second, ok := captureReuseComposite(ng, ng.cells[outer.ID])
	if !ok || first.Key != second.Key || len(second.Parts) != len(first.Parts)+1 {
		t.Fatal("text-only geometry changed type", ok)
	}
	// A simple non-relative group can preserve nesting and sibling paint order.
	groupID := s.page().addVertex("rect", "", Rect{0, 0, 24, 120})
	g = s.graph()
	groupCell := g.cells[groupID]
	groupCell.Node.set("style", "group;")
	groupCell.Node.set("parent", outer.ID)
	g.cells["unit-alpha-mark"].Node.set("parent", groupID)
	g = s.graph()
	v, ok := captureReuseComposite(g, g.cells[outer.ID])
	if !ok || v.Key == first.Key {
		t.Fatal("nested composite shape/order")
	}
	target := newSession(3, "nested.drawio", nil)
	_ = target.load(nil)
	id = ""
	target.change(func() { id = insertReuseComposite(target, v, Pt{100, 100}) })
	if id == "" {
		t.Fatal("nested insert")
	}
	if _, _, e := target.saveBytes("nested.drawio.svg"); e != nil {
		t.Fatal(e)
	}
	for _, p := range v.Parts {
		if strings.Contains(string(p.Node.bytes()), "Extra blanked label") {
			t.Fatal("label leaked")
		}
	}
}

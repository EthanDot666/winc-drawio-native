package main

import (
	"bytes"
	"os"
	"testing"
)

func TestUsedGeometryFamilyDedupAcrossVisualStyleAndAspect(t *testing.T) {
	s := librarySession(t)
	add := func(shape, style, label string, r Rect) string {
		id := s.page().addVertex(shape, label, r)
		c := cellMap(s.page())[id]
		c.Node.set("style", style)
		return id
	}
	rect := add("rect", "whiteSpace=wrap;html=0;fillColor=#ffffff;strokeColor=#000000;", "one", Rect{10, 20, 120, 70})
	add("rect", "text;whiteSpace=wrap;html=0;fillColor=#dae8fc;strokeColor=#000000;fontFamily=Arial;", "two", Rect{180, 20, 15, 100})
	add("rect", "shape=label;fillColor=#fff2cc;strokeColor=#000000;", "three", Rect{300, 20, 80, 40})
	trapezoid := add("trapezoid", "shape=trapezoid;whiteSpace=wrap;html=0;fillColor=#ffffff;", "four", Rect{10, 160, 100, 70})
	add("trapezoid", "shape=trapezoid;html=0;fillColor=#dae8fc;direction=west;", "five", Rect{180, 160, 20, 100})
	add("doubleRect", "shape=ext;double=1;html=0;fillColor=#ffffff;", "six", Rect{300, 160, 80, 40})
	a := s.usedStyles()
	if len(a) != 3 || a[0].Shape != "rect" || a[1].Shape != "trapezoid" || a[2].Shape != "doubleRect" {
		t.Fatal(a)
	}
	original := s.data()
	for i, id := range []string{rect, trapezoid} {
		c := cellMap(s.page())[id]
		u := a[i]
		s.insertUsedStyle(i, Pt{600, 400})
		clone := s.single()
		if clone == nil || clone.Value != "" || clone.Style != u.Style || clone.Rect.W != c.Rect.W || clone.Rect.H != c.Rect.H {
			t.Fatal("representative incorrectly changed", clone)
		}
		s.history(false)
		if !bytes.Equal(original, s.data()) {
			t.Fatal("undo changed original")
		}
	}
}

func TestUsedCompositeTypesDistinctFromOutlineAndScaledDuplicates(t *testing.T) {
	raw, e := os.ReadFile("../tests/qualification/shape-type-reuse.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "types.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	original := s.data()
	a := s.usedStyles()
	if len(a) != 5 || a[0].Shape != "rect" || a[1].Shape != "trapezoid" || a[2].Composite == nil || a[3].Composite == nil || a[4].Shape != "ellipse" || a[2].Composite.Key == a[3].Composite.Key {
		t.Fatalf("wrong geometry types %#v skipped=%d", a, s.UsedStylesSkipped)
	}
	if a[2].W != 24 || a[2].H != 120 || a[3].W != 24 || a[3].H != 120 {
		t.Fatal("representative composite dimensions", a)
	}
	s.insertUsedStyle(2, Pt{720, 380})
	c := s.single()
	if c == nil || c.ID == "unit-alpha" || c.Value != "" || c.Rect.W != 24 || c.Rect.H != 120 {
		t.Fatal("composite root", c)
	}
	g := s.graph()
	if len(g.children[c.ID]) != 2 {
		t.Fatal("composite children missing")
	}
	for _, child := range g.children[c.ID] {
		if child.Value != "" || child.ID == "unit-alpha-mark" || child.ID == "unit-alpha-line" || child.Source != "" || child.Target != "" {
			t.Fatal("copied private or exterior reference", child)
		}
	}
	s.history(false)
	if !bytes.Equal(s.data(), original) {
		t.Fatal("composite undo changed original")
	}
	s.uiAction("page:1")
	if next := s.usedStyles(); len(next) != 1 || next[0].Shape != "diamond" {
		t.Fatal(next)
	}
	s.uiAction("page:0")
	if next := s.usedStyles(); len(next) != 5 {
		t.Fatal(next)
	}
}

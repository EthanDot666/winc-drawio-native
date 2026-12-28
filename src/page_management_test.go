package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestOfficialCopyRootAndPageManagement(t *testing.T) {
	data := fixture(t, "official-pages-copy.drawio")
	s := newSession(1, "pages.drawio", nil)
	if e := s.load(data); e != nil {
		t.Fatal(e)
	}
	if len(s.Doc.Pages) != 2 || s.Doc.Pages[0].label(0) != "Example Copy" || rootCellID(s.page()) == "0" || !s.canInsert() {
		t.Fatal("official remapped root/layer unsupported")
	}
	original := s.page().Model.bytes()
	other := s.Doc.Pages[1].Model.bytes()
	used := map[string]bool{}
	for _, p := range s.Doc.Pages {
		for _, c := range allCells(p) {
			used[c.ID] = true
		}
	}
	s.button("pageDuplicate")
	if len(s.Doc.Pages) != 3 || s.Page != 1 || !s.canInsert() || s.Doc.Root.get("pages") != "3" {
		t.Fatal("duplicate failed", s.Message)
	}
	copy := s.page()
	cid := copy.Outer.get("id")
	if cid == "" || cid == s.Doc.Pages[0].Outer.get("id") {
		t.Fatal("page id collision")
	}
	for _, c := range allCells(copy) {
		if used[c.ID] {
			t.Fatal("copied ID reused", c.ID)
		}
		if c.Edge {
			g := indexGraph(copy)
			if g.cells[c.Source] == nil || g.cells[c.Target] == nil {
				t.Fatal("broken connector", c)
			}
		}
	}
	if !bytes.Equal(original, s.Doc.Pages[0].Model.bytes()) || !bytes.Equal(other, s.Doc.Pages[2].Model.bytes()) {
		t.Fatal("source pages changed")
	}
	s.button("pageEarlier")
	if s.Page != 0 || s.page().Outer.get("id") != cid {
		t.Fatal("move left")
	}
	s.button("pageLater")
	if s.Page != 1 || s.page().Outer.get("id") != cid {
		t.Fatal("move right")
	}
	s.button("pageDelete")
	if s.Ask == nil || s.Ask.Kind != "pageDelete" {
		t.Fatal("missing confirmation")
	}
	before := s.data()
	s.change(func() {
		if !s.Doc.removePage(s.Page) {
			t.Fatal("remove failed")
		}
		s.selectPage(s.Page)
	})
	if len(s.Doc.Pages) != 2 || s.Doc.Root.get("pages") != "2" {
		t.Fatal("remove failed")
	}
	s.button("undo")
	if !bytes.Equal(before, s.data()) || s.page().Outer.get("id") != cid {
		t.Fatal("undo removal")
	}
	s.button("redo")
	if len(s.Doc.Pages) != 2 {
		t.Fatal("redo")
	}
	s.ReadOnly = true
	s.Ask = nil
	locked := s.data()
	s.button("pageDuplicate")
	s.button("pageEarlier")
	s.button("pageDelete")
	if !bytes.Equal(locked, s.data()) || s.Ask != nil {
		t.Fatal("locked doc changed")
	}
}
func TestCompressedPageAndCrossLinksProtected(t *testing.T) {
	d, e := loadDiagram(fixture(t, "roundtrip-compressed.drawio"))
	if e != nil {
		t.Fatal(e)
	}
	a, b := d.Pages[0], d.Pages[1]
	oldA, oldB := a.Original, b.Original
	if d.pageRemovalIssue(1) == "" {
		t.Fatal("inbound link should block deletion")
	}
	if e = d.duplicatePage(0); e != nil {
		t.Fatal(e)
	}
	c := d.Pages[1]
	if c.Outer.get("id") == a.Outer.get("id") || !c.Compressed || c.Original == oldA {
		t.Fatal("compressed duplicate malformed")
	}
	if !d.movePage(1, 0) {
		t.Fatal("reorder")
	}
	if m := d.Pages[0]; m != c {
		t.Fatal("wrong page")
	}
	data, e := d.marshal()
	if e != nil {
		t.Fatal(e)
	}
	reopened, e := loadDiagram(data)
	if e != nil {
		t.Fatal(e)
	}
	if reopened.Pages[1].Original != oldA || reopened.Pages[2].Original != oldB {
		t.Fatal("original compressed payload changed")
	}
	links := 0
	for _, c := range allCells(reopened.Pages[0]) {
		if c.Outer.get("link") == "data:page/id,page-details" {
			links++
			if c.Outer.get("customField") != "keep me" {
				t.Fatal("unknown attrs lost")
			}
		}
	}
	if links != 1 {
		t.Fatal("cross-page link changed")
	}
	if reopened.pageRemovalIssue(2) == "" || reopened.removePage(2) {
		t.Fatal("linked page removed")
	}
	one := emptyDoc()
	if one.removePage(0) {
		t.Fatal("sole page removed")
	}
	bare, e := loadDiagram(one.Pages[0].Model.bytes())
	if e != nil {
		t.Fatal(e)
	}
	if e = bare.duplicatePage(0); e != nil || bare.Bare || len(bare.Pages) != 2 {
		t.Fatal("bare clone", e)
	}
	if strings.TrimSpace(bare.Pages[0].Outer.get("id")) == bare.Pages[1].Outer.get("id") {
		t.Fatal("same page ID")
	}
}

func TestRemappedRootOperationsAndExportGate(t *testing.T) {
	const raw = `<mxGraphModel><root><mxCell id="rootX"/><mxCell id="layerX" parent="rootX"/><mxCell id="a" parent="layerX" vertex="1" style="html=0;"><mxGeometry x="10" y="10" width="80" height="60" as="geometry"/></mxCell><mxCell id="b" parent="layerX" vertex="1" style="html=0;"><mxGeometry x="110" y="10" width="80" height="60" as="geometry"/></mxCell></root></mxGraphModel>`
	s := newSession(1, "remapped.drawio", nil)
	if e := s.load([]byte(raw)); e != nil {
		t.Fatal(e)
	}
	if !s.canInsert() || s.activeLayer(s.graph()) != "layerX" || s.page().layer() != "layerX" {
		t.Fatal("active layer not recognized")
	}
	if e := canExport(s.page()); e != nil {
		t.Fatal("simple remapped layer should export", e)
	}
	s.Selected = map[string]bool{"a": true, "b": true}
	s.button("group")
	c := s.single()
	if c == nil || !group(c) || c.Parent != "layerX" {
		t.Fatal("group failed")
	}
	gid := c.ID
	g := s.graph()
	if g.cells["a"].Parent != gid || g.cells["b"].Parent != gid {
		t.Fatal("group parent")
	}
	s.button("ungroup")
	g = s.graph()
	if g.cells["a"].Parent != "layerX" || g.cells["b"].Parent != "layerX" {
		t.Fatal("ungroup")
	}
	s.button("layer:add")
	newLayer := s.Layer
	g = s.graph()
	if newLayer == "" || g.cells[newLayer].Parent != "rootX" || s.activeLayer(g) != newLayer {
		t.Fatal("new layer uses wrong root")
	}
	id := s.addVertex("rect", "new", Rect{1, 1, 80, 60})
	if id == "" || cellMap(s.page())[id].Parent != newLayer {
		t.Fatal("new shape layer")
	}
	s.button("layer:down:" + newLayer)
	g = s.graph()
	if len(g.layers) != 2 || g.layers[0].ID != newLayer {
		t.Fatal("layer reorder")
	}
	if e := canExport(s.page()); e != nil {
		t.Fatal("remapped root multilayer image export should work", e)
	}
}

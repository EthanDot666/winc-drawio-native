package main

import (
	"bytes"
	"image/png"
	"os"
	"strings"
	"testing"
)

func firstTable(s *Session) *Cell {
	for _, c := range s.graph().order {
		if tableParent(c) {
			return c
		}
	}
	return nil
}
func assertTable(t *testing.T, s *Session, r, c int) *Cell {
	t.Helper()
	g := s.graph()
	p := firstTable(s)
	if p == nil || !simpleTable(g, p) || len(g.children[p.ID]) != r {
		t.Fatal("invalid table", r, c)
	}
	for _, row := range g.children[p.ID] {
		if len(g.children[row.ID]) != c {
			t.Fatal("invalid columns", c)
		}
	}
	return p
}
func TestOfficialTableGeometryAndExport(t *testing.T) {
	raw, e := os.ReadFile("../tests/qualification/official-table.drawio.xml")
	if e != nil {
		t.Fatal(e)
	}
	s := newSession(1, "official.drawio", nil)
	if e = s.load(raw); e != nil {
		t.Fatal(e)
	}
	p := assertTable(t, s, 3, 3)
	if p.Rect.W != 180 || p.Rect.H != 120 {
		t.Fatal(p.Rect)
	}
	g := s.graph()
	c := g.children[g.children[p.ID][0].ID][0]
	if c.Value != "Cell A" || c.Rect.W != 60 || c.Rect.H != 40 || !tableEditLabelAllowed(g, c) {
		t.Fatal(c)
	}
	old := s.data()
	im := renderFrame(s, 1400, 900, 1.25)
	if len(im.Pix) == 0 || !bytes.Equal(old, s.data()) {
		t.Fatal("preview altered model")
	}
	for _, ext := range []string{"svg", "png"} {
		out, embedded, e := s.saveBytes("official.drawio." + ext)
		if e != nil {
			t.Fatal(ext, e)
		}
		if ext == "svg" {
			if !bytes.Contains(out, []byte("Cell A")) || bytes.Count(out, []byte("<polygon")) < 9 || bytes.Count(out, []byte("<polyline")) != 4 {
				t.Fatal("missing grid or label")
			}
		} else {
			if os.Getenv("ND_GENERATE_TABLE_FIXTURE") == "1" {
				_ = os.WriteFile("/tmp/nd-table-sample.png", out, 0644)
			}
			image, e := png.Decode(bytes.NewReader(out))
			if e != nil {
				t.Fatal(e)
			}
			black := 0
			for y := image.Bounds().Min.Y; y < image.Bounds().Max.Y; y++ {
				for x := image.Bounds().Min.X; x < image.Bounds().Max.X; x++ {
					r, g, b, a := image.At(x, y).RGBA()
					if r < 40000 && g < 40000 && b < 40000 && a > 60000 {
						black++
					}
				}
			}
			if black < 250 {
				t.Fatal("missing raster grid", black)
			}
		}
		re := newSession(2, "reopened.drawio."+ext, nil)
		if e = re.load(out); e != nil || !bytes.Equal(re.data(), embedded) {
			t.Fatal(ext, e)
		}
		assertTable(t, re, 3, 3)
	}
	s.Selected = map[string]bool{c.ID: true}
	s.ExportSelection = true
	if _, _, e := s.saveBytes("partial.drawio.svg"); e == nil {
		t.Fatal("partial table export accepted")
	}
	if !bytes.Equal(old, s.data()) {
		t.Fatal("export refusal changed source")
	}
}
func TestTableInsertAndStructuralUndo(t *testing.T) {
	s := newSession(1, "new.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	before := s.data()
	if !s.addTable(3, 3, Pt{200, 200}) {
		t.Fatal(s.Message)
	}
	created := s.data()
	p := assertTable(t, s, 3, 3)
	id := p.ID
	if len(s.Undo) != 1 {
		t.Fatal("not atomic")
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("insert undo")
	}
	s.history(true)
	if !bytes.Equal(created, s.data()) {
		t.Fatal("insert redo")
	}
	p = firstTable(s)
	g := s.graph()
	r := g.children[p.ID][1]
	cell := g.children[r.ID][1]
	cid := cell.ID
	cell.Node.set("value", "Preserve me")
	updateStyle(cell, "html", "0")
	s.Selected = map[string]bool{cid: true}
	snapshot := s.data()
	if !s.editTable("row-add") {
		t.Fatal(s.Message)
	}
	p = assertTable(t, s, 4, 3)
	if p.ID != id || p.Rect.H != 160 {
		t.Fatal(p)
	}
	g = s.graph()
	if g.cells[cid].Value != "Preserve me" || g.cells[cid].Rect.X != 60 || g.cells[cid].Parent != r.ID {
		t.Fatal("row insertion changed cell")
	}
	afterRow := s.data()
	s.history(false)
	if !bytes.Equal(snapshot, s.data()) {
		t.Fatal("row undo")
	}
	s.history(true)
	if !bytes.Equal(afterRow, s.data()) {
		t.Fatal("row redo")
	}
	s.Selected = map[string]bool{cid: true}
	if !s.editTable("col-add") {
		t.Fatal(s.Message)
	}
	p = assertTable(t, s, 4, 4)
	if p.Rect.W != 240 {
		t.Fatal(p.Rect)
	}
	g = s.graph()
	if g.cells[cid].Value != "Preserve me" || g.cells[cid].Rect.X != 60 {
		t.Fatal("column insertion changed cell")
	}
	// Remove the newly inserted selected column, then newly inserted row.
	if !s.editTable("col-remove") {
		t.Fatal(s.Message)
	}
	p = assertTable(t, s, 4, 3)
	g = s.graph()
	s.Selected = map[string]bool{g.children[p.ID][2].ID: true}
	if !s.editTable("row-remove") {
		t.Fatal(s.Message)
	}
	p = assertTable(t, s, 3, 3)
	g = s.graph()
	if p.ID != id || g.cells[cid].Value != "Preserve me" {
		t.Fatal("identities")
	}
	// Parent motion leaves all relative geometry and labels intact.
	if !tableMoveAllowed(g, p) || tableMoveAllowed(g, g.cells[cid]) || !s.tableWholeDeleteAllowed(p) {
		t.Fatal("move guard")
	}
	beforePos := absRect(g.cells[cid], g.cells)
	s.change(func() { p.move(20, 30) })
	g = s.graph()
	afterPos := absRect(g.cells[cid], g.cells)
	if afterPos.X != beforePos.X+20 || afterPos.Y != beforePos.Y+30 {
		t.Fatal("relative move", beforePos, afterPos)
	}
	if _, _, e := s.saveBytes("edited.drawio.svg"); e != nil {
		t.Fatal("plain cell label export", e)
	}
	model := s.data()
	re := newSession(2, "model.drawio", nil)
	if e := re.load(model); e != nil || !bytes.Equal(model, re.data()) {
		t.Fatal(e)
	}
	assertTable(t, re, 3, 3)
}
func TestTableRefusalsPreserveXML(t *testing.T) {
	for _, kind := range []string{"lock", "unknown-style", "merge", "title", "alternate", "external-edge", "external-reference", "unknown-metadata"} {
		t.Run(kind, func(t *testing.T) {
			s := newSession(1, "table.drawio", nil)
			_ = s.load(nil)
			if !s.addTable(2, 2, Pt{160, 160}) {
				t.Fatal(s.Message)
			}
			p := firstTable(s)
			g := s.graph()
			row := g.children[p.ID][0]
			c := g.children[row.ID][0]
			s.Selected = map[string]bool{row.ID: true}
			switch kind {
			case "lock":
				c.Node.set("locked", "1")
			case "unknown-style":
				updateStyle(c, "unsupported", "1")
			case "merge":
				updateStyle(c, "colspan", "2")
			case "title":
				p.Node.set("value", "Title")
			case "alternate":
				c.G.child("mxRectangle").set("width", "31")
			case "external-edge":
				id := s.addVertex("rect", "", Rect{300, 300, 80, 60})
				if s.page().addEdge(c.ID, id) == "" {
					t.Fatal("edge fixture")
				}
				s.Selected = map[string]bool{row.ID: true}
			case "external-reference":
				id := s.addVertex("rect", "", Rect{300, 300, 80, 60})
				s.graph().cells[id].Node.set("customRef", c.ID)
				s.Selected = map[string]bool{row.ID: true}
			case "unknown-metadata":
				c.Node.Kids = append(c.Node.Kids, &Node{Kind: 'c', Text: "unverified extension"})
			}
			before := s.data()
			v := s.Version
			if s.tableWholeDeleteAllowed(firstTable(s)) {
				t.Fatal("whole table unsafe deletion accepted", kind)
			}
			if s.editTable("row-remove") || !bytes.Equal(before, s.data()) || v != s.Version {
				t.Fatal("unsafe table edit", kind)
			}
			if kind != "lock" && kind != "external-reference" {
				if _, _, e := s.saveBytes("unsafe.drawio.svg"); e == nil {
					t.Fatal("unsafe image export", kind)
				}
			}
		})
	}
	s := newSession(1, "one.drawio", nil)
	_ = s.load(nil)
	if !s.addTable(1, 1, Pt{100, 100}) {
		t.Fatal(s.Message)
	}
	before := s.data()
	if s.editTable("row-remove") || s.editTable("col-remove") || s.addTable(13, 1, Pt{100, 100}) || !bytes.Equal(before, s.data()) {
		t.Fatal("size limits")
	}
}
func TestNativeTableReverseFixture(t *testing.T) {
	s := newSession(1, "native-table.drawio", nil)
	_ = s.load(nil)
	if !s.addTable(3, 3, Pt{250, 200}) {
		t.Fatal(s.Message)
	}
	p := firstTable(s)
	g := s.graph()
	for i, r := range g.children[p.ID] {
		for j, c := range g.children[r.ID] {
			c.Node.set("value", strings.Repeat("ABC"[j:j+1], i+1))
		}
	}
	out, model, e := s.saveBytes("native-table-reverse.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	re := newSession(2, "reverse.drawio.svg", nil)
	if e = re.load(out); e != nil || !bytes.Equal(model, re.data()) {
		t.Fatal(e)
	}
	assertTable(t, re, 3, 3)
	if os.Getenv("ND_GENERATE_TABLE_FIXTURE") == "1" {
		if e = os.WriteFile("../tests/qualification/native-table-reverse.drawio.svg", out, 0644); e != nil {
			t.Fatal(e)
		}
	}
}

func TestStandalonePartialRectangleIsNotTable(t *testing.T) {
	s := newSession(1, "standalone.drawio", nil)
	_ = s.load(nil)
	id := s.addVertex("rect", "", Rect{10, 10, 80, 60})
	c := s.graph().cells[id]
	updateStyle(c, "shape", "partialRectangle")
	before := s.data()
	s.Selected = map[string]bool{id: true}
	if s.editTable("row-add") || !bytes.Equal(before, s.data()) {
		t.Fatal("standalone edited as table")
	}
	if _, _, e := s.saveBytes("standalone.drawio.svg"); e == nil {
		t.Fatal("unsupported partial rectangle exported")
	}
}

// Narrow cells may not fit even safe plain labels in all installed fonts.
// Explicit newlines make the exported-overflow refusal font-independent.
func TestTableExportRefusesUnfittableLabelWithoutChangingModel(t *testing.T) {
	raw, err := os.ReadFile("../tests/qualification/official-table.drawio.xml")
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.Replace(raw, []byte("value=\"Cell A\""), []byte("value=\"A&#10;B&#10;C&#10;D&#10;E&#10;F\""), 1)
	s := newSession(1, "long-label.drawio", nil)
	if err = s.load(raw); err != nil {
		t.Fatal(err)
	}
	before := s.data()
	for _, ext := range []string{"svg", "png"} {
		if _, _, err := s.saveBytes("long-label.drawio." + ext); err == nil {
			t.Fatal("export silently omitted overflow", ext)
		}
	}
	if !bytes.Equal(before, s.data()) {
		t.Fatal("export refusal altered source")
	}
}

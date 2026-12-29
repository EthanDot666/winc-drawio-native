package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const scratchDemo = `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="alpha" value="A&lt;br&gt;B" style="rounded=1;html=1;fillColor=#fde68a;" vertex="1" parent="1"><mxGeometry x="20" y="30" width="80" height="40" as="geometry"/></mxCell><mxCell id="beta" value="Finish" style="ellipse;html=0;" vertex="1" parent="1"><mxGeometry x="200" y="130" width="60" height="60" as="geometry"/></mxCell><mxCell id="path" style="edgeStyle=orthogonalEdgeStyle;endArrow=block;html=0;" edge="1" source="alpha" target="beta" parent="1"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="150" y="50"/></Array></mxGeometry></mxCell></root></mxGraphModel>`

func scratchDemoSession(t *testing.T) *Session {
	t.Helper()
	s := newSession(9, "synthetic.drawio", nil)
	if e := s.load([]byte(scratchDemo)); e != nil {
		t.Fatal(e)
	}
	s.Selected = map[string]bool{"alpha": true, "beta": true}
	return s
}
func TestScratchpadStoredCellsAndRemapUndo(t *testing.T) {
	d, _, _ := syntheticDataRoot(t)
	x := scratchAtRoot(d)
	if e := x.load(); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(d, scratchDirectory)); !os.IsNotExist(e) {
		t.Fatal("lazy load must not create store")
	}
	s := scratchDemoSession(t)
	original := s.data()
	s.copyCells()
	clip := s.Clipboard
	ver := s.Version
	if e := x.add(s, "Flow A"); e != nil {
		t.Fatal(e)
	}
	if len(x.Entries) != 1 || len(x.Entries[0].Cells) != 3 || s.Version != ver || s.Dirty() || !bytes.Equal(original, s.data()) {
		t.Fatal("capture mutated source")
	}
	for _, raw := range x.Entries[0].Cells {
		if strings.Contains(raw, "mxGraphModel") || strings.Contains(raw, `id="0"`) {
			t.Fatal("full document copied")
		}
	}
	x2 := scratchAtRoot(d)
	if e := x2.load(); e != nil || len(x2.Entries) != 1 || x2.Entries[0].Name != "Flow A" {
		t.Fatal(e, x2.Entries)
	}
	if e := x2.insert(s, 0, Pt{500, 300}); e != nil {
		t.Fatal(e)
	}
	if len(s.Selected) != 3 || !s.Dirty() || len(clip) != len(s.Clipboard) || clip[0] != s.Clipboard[0] {
		t.Fatal("clipboard/selection changed")
	}
	var alpha, edge *Cell
	for id := range s.Selected {
		c := s.graph().cells[id]
		if c.Vertex && c.Value == "A<br>B" {
			alpha = c
		}
		if c.Edge {
			edge = c
		}
	}
	if alpha == nil || edge == nil || alpha.Rect.X != 380 || alpha.Rect.Y != 220 || !s.Selected[edge.Source] || !s.Selected[edge.Target] || edge.Source != alpha.ID || pointFrom(explicitWaypoints(edge)[0]) != (Pt{510, 240}) {
		t.Fatal("insert offset, endpoint or label", alpha, edge)
	}
	before := s.data()
	prior := edge.ID
	if e := x2.insert(s, 0, Pt{800, 300}); e != nil {
		t.Fatal(e)
	}
	if s.Selected[prior] {
		t.Fatal("id reused")
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("undo second insertion")
	}
	s.history(false)
	if !bytes.Equal(original, s.data()) {
		t.Fatal("undo first insertion")
	}
}
func TestScratchpadRefusalsMemoryAndLimits(t *testing.T) {
	x := scratchAtRoot("")
	if x.Persistent {
		t.Fatal("memory-only flag")
	}
	s := scratchDemoSession(t)
	s.Selected = map[string]bool{"alpha": true}
	if e := x.add(s, "crossing"); e == nil || len(x.Entries) != 0 {
		t.Fatal("accepted crossing edge")
	}
	s.Selected = map[string]bool{"alpha": true, "beta": true}
	g := s.graph()
	g.cells["alpha"].Node.set("style", "rounded=1;image=https://invalid.test/a.png;")
	if e := x.add(s, "resource"); e == nil {
		t.Fatal("accepted external style")
	}
	g.cells["alpha"].Node.set("style", "rounded=1;html=1;")
	g.cells["alpha"].Node.set("value", `<a href="https://invalid.test">link</a>`)
	if e := x.add(s, "url"); e == nil {
		t.Fatal("accepted link markup")
	}
	g.cells["alpha"].Node.set("value", "plain")
	g.cells["alpha"].Node.set("locked", "1")
	if e := x.add(s, "locked"); e == nil {
		t.Fatal("accepted locked cell")
	}
	g.cells["alpha"].Node.set("locked", "0")
	for i := 0; i < maxScratchEntries; i++ {
		if e := x.add(s, fmt.Sprintf("item %d", i)); e != nil {
			t.Fatal(e)
		}
	}
	if e := x.add(s, "extra"); e == nil || len(x.Entries) != maxScratchEntries {
		t.Fatal("entry limit")
	}
	if e := x.rename(0, "renamed"); e != nil {
		t.Fatal(e)
	}
	if e := x.move(0, 1); e != nil || x.Entries[1].Name != "renamed" {
		t.Fatal(e)
	}
	if e := x.delete(1); e != nil || len(x.Entries) != 31 {
		t.Fatal(e)
	}
}
func TestScratchpadConcurrencyAndUnsafePaths(t *testing.T) {
	d, _, _ := syntheticDataRoot(t)
	s := scratchDemoSession(t)
	a, b := scratchAtRoot(d), scratchAtRoot(d)
	if e := a.load(); e != nil {
		t.Fatal(e)
	}
	if e := b.load(); e != nil {
		t.Fatal(e)
	}
	if e := a.add(s, "first"); e != nil {
		t.Fatal(e)
	}
	if e := b.add(s, "stale"); e == nil {
		t.Fatal("stale writer overwrote storage")
	}
	if e := b.load(); e != nil {
		t.Fatal(e)
	}
	if e := b.add(s, "second"); e != nil {
		t.Fatal(e)
	}
	if e := a.rename(0, "wrong"); e == nil {
		t.Fatal("stale index accepted")
	}
	file := filepath.Join(d, scratchDirectory, scratchFilename)
	old, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	lock := filepath.Join(d, scratchDirectory, scratchLock)
	testWrite(t, lock, []byte("other writer"))
	if e := b.delete(0); e == nil {
		t.Fatal("lock ignored")
	}
	if raw, _ := os.ReadFile(lock); string(raw) != "other writer" {
		t.Fatal("foreign lock touched")
	}
	if e := os.Remove(lock); e != nil {
		t.Fatal(e)
	}
	testWrite(t, file, []byte(`{"version":1,"entries":[{"name":"bad","cells":["<mxCell id=\"x\" parent=\"external\"/>"]}]}`))
	invalid, _ := os.ReadFile(file)
	if e := b.load(); e == nil {
		t.Fatal("bad data accepted")
	}
	if e := b.rename(0, "overwrite"); e == nil {
		t.Fatal("corrupt store overwritten")
	}
	if got, _ := os.ReadFile(file); !bytes.Equal(got, invalid) {
		t.Fatal("corrupt store altered")
	}
	testWrite(t, file, old)
	if e := b.load(); e != nil {
		t.Fatal(e)
	}
	external := filepath.Join(t.TempDir(), "external.json")
	testWrite(t, external, old)
	if e := os.Remove(file); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(external, file); e == nil {
		if b.load() == nil || b.delete(0) == nil {
			t.Fatal("symlink followed")
		}
		if got, _ := os.ReadFile(external); !bytes.Equal(got, old) {
			t.Fatal("outside altered")
		}
	}
}

func TestScratchpadAcceptsSupportedPlainShapes(t *testing.T) {
	ids := []string{"rect", "round", "ellipse", "diamond", "note", "text", "triangle", "hexagon", "parallelogram", "cylinder", "document", "trapezoid", "cloud", "cube", "storage", "process", "step", "tape", "card", "callout", "wedge", "actor", "dataStorage", "gateOr", "gateAnd"}
	for _, entry := range newLibraryEntries {
		ids = append(ids, entry.ID)
	}
	for _, sh := range ids {
		t.Run(sh, func(t *testing.T) {
			s := scratchDemoSession(t)
			id := s.page().addVertex(sh, "test", Rect{20, 20, 100, 80})
			if id == "" {
				t.Fatal("shape not added")
			}
			s.Selected = map[string]bool{id: true}
			x := scratchAtRoot("")
			if e := x.add(s, sh); e != nil {
				t.Fatal(e)
			}
			if e := x.insert(s, 0, Pt{500, 500}); e != nil {
				t.Fatal(e)
			}
		})
	}
}

package main

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

func stage3Session(t *testing.T) *Session {
	t.Helper()
	s := librarySession(t)
	s.LayoutW, s.LayoutH = 1698, 1050
	s.fit()
	return s
}
func TestStage3MenusAvailableAndTableSelectionProtected(t *testing.T) {
	s := stage3Session(t)
	for _, id := range []string{"menu:insert", "menu:shapes", "menu:table", "freehand:toggle", "menu:layout"} {
		libraryButton(t, s, id)
	}
	for _, cat := range libraryCategories[2:] {
		if len(s.menuItems("shapes:"+cat)) != len(categoryShapes(cat)) {
			t.Fatal(cat)
		}
	}
	s.button("table:new-custom")
	if s.Ask == nil || s.Ask.Kind != "tableSize" {
		t.Fatal("custom table input not real")
	}
	s.Ask = nil
	before := s.data()
	s.insertTableSize("13 x 2")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("bad size mutates source")
	}
	s.insertTableSize("3 × 3")
	g := s.graph()
	parent := s.single()
	if !tableParent(parent) || len(g.children[parent.ID]) != 3 {
		t.Fatal("table insert failed", s.Message)
	}
	cell := g.children[g.children[parent.ID][0].ID][0]
	s.Selected = map[string]bool{cell.ID: true}
	b := s.data()
	v := s.Version
	for _, a := range []string{"delete", "fill", "stroke", "set:fillColor:#000000", "linePattern:solid", "adjust:strokeWidth:1", "labelAlign:align:left", "geometry:x", "arrange:left", "group", "cut", "chrome:front"} {
		s.button(a)
		if s.Version != v || !bytes.Equal(s.data(), b) {
			t.Fatal("table protected control mutated XML", a)
		}
	}
	s.button("label")
	if s.Ask == nil || s.Ask.Target != cell.ID {
		t.Fatal("cell label unavailable")
	}
	s.Ask = nil
	s.button("table:row-add")
	if len(s.graph().children[parent.ID]) != 4 {
		t.Fatal("row insert failed", s.Message)
	}
	s.Selected = map[string]bool{parent.ID: true}
	s.button("delete")
	if len(cells(s.page())) != 0 {
		t.Fatal("safe delete failed", s.Message)
	}
	s.history(false)
	if len(cells(s.page())) == 0 {
		t.Fatal("delete undo")
	}
}
func TestFreehandInputCancelAndActualStroke(t *testing.T) {
	s := stage3Session(t)
	before := s.data()
	ver := s.Version
	s.button("freehand:toggle")
	if s.Tool != "freehand" {
		t.Fatal("tool not armed")
	}
	s.input([]Event{{Type: "down", Button: "left", X: 500, Y: 300}, {Type: "move", X: 550, Y: 320}, {Type: "cancel"}})
	if s.DragMode != "" || s.Version != ver || !bytes.Equal(before, s.data()) {
		t.Fatal("cancel modified source")
	}
	s.input([]Event{{Type: "down", Button: "left", X: 500, Y: 300}, {Type: "move", X: 540, Y: 330}, {Type: "move", X: 600, Y: 310}, {Type: "up", Button: "left", X: 640, Y: 360}})
	c := s.single()
	if !freehandCell(c) || s.Version == ver || len(s.Undo) != 1 || s.DragMode != "" || len(s.FreehandPoints) != 0 {
		t.Fatal("stroke completion", s.Message)
	}
	s.history(false)
	if !bytes.Equal(before, s.data()) {
		t.Fatal("stroke undo invalid")
	}
	s.button("freehand:toggle")
	if s.Tool != "select" {
		t.Fatal("toggle stop")
	}
}
func TestCompactLibraryRefreshAndStage3NativeActions(t *testing.T) {
	s := nativeTestSession(t)
	srv := Server{Writer: bufio.NewWriter(&bytes.Buffer{})}
	srv.renderNative(s)
	id := nativeID("shapes", "library:Basic")
	if s.NativeActions[id] == "" {
		t.Fatal("missing category")
	}
	srv.nativeClick(s, id)
	if s.NativeActions[nativeID("shapes", "shape:pentagon")] == "" {
		t.Fatal("category toggle did not refresh native drawer")
	}
	for _, id := range []string{"table:new-custom", "freehand:toggle", "layout:show"} {
		if s.NativeActions[nativeID("toolbar", id)] == "" {
			t.Fatal("missing native tool", id)
		}
	}
	srv.nativeClick(s, nativeID("toolbar", "layout:show"))
	if s.PropertyTab != "auto-layout" || s.HideFormat || !s.HideShapes {
		t.Fatal("native layout controls unavailable")
	}
	for _, a := range layoutChoices {
		found := false
		for _, b := range s.nativeDescriptors() {
			if b.ID == "layout:"+a.id {
				found = true
			}
		}
		if !found {
			t.Fatal("missing", a.id)
		}
	}
	for k := range s.NativeActions {
		if strings.Contains(k, "table:new-custom") {
			return
		}
	}
	t.Fatal("native table control disappeared")
}

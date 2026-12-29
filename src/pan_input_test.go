package main

import (
	"bytes"
	"testing"
)

func TestCtrlDragAndShiftWheelViewOnly(t *testing.T) {
	s := librarySession(t)
	id := s.page().addVertex("rect", "synthetic", Rect{100, 100, 100, 60})
	s.fit()
	s.Selected = map[string]bool{id: true}
	before := s.data()
	ver := s.Version
	pan := Pt{s.PanX, s.PanY}
	zoom := s.Zoom
	q := s.screen(Pt{150, 130})
	r := Pt{q.X + 60, q.Y - 40}
	s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y, Modifiers: []string{"ctrl"}}, {Type: "move", X: r.X, Y: r.Y}, {Type: "up", Button: "left", X: r.X, Y: r.Y}})
	if s.PanX != pan.X+60 || s.PanY != pan.Y-40 || s.Version != ver || !bytes.Equal(before, s.data()) || !s.Selected[id] {
		t.Fatal("Ctrl drag must only pan")
	}
	x, y := s.PanX, s.PanY
	s.input([]Event{{Type: "wheel", X: r.X, Y: r.Y, Dy: 45, Modifiers: []string{"shift"}}})
	if s.PanX != x-45 || s.PanY != y || s.Zoom != zoom {
		t.Fatal("shift wheel axis")
	}
	x = s.PanX
	s.input([]Event{{Type: "wheel", X: r.X, Y: r.Y, Dx: 10, Dy: 30, Modifiers: []string{"shift"}}})
	if s.PanX != x-10 || s.PanY != y {
		t.Fatal("hardware horizontal not doubled")
	}
	x = s.PanX
	s.input([]Event{{Type: "wheel", X: 50, Y: 220, Dy: 40, Modifiers: []string{"shift"}}})
	if x != s.PanX || y != s.PanY || s.ShapeScroll != 1 {
		t.Fatal("library wheel leaked to document")
	}
	s.input([]Event{{Type: "pinch", X: 50, Y: 220, Factor: 1.3}})
	if s.Zoom != zoom {
		t.Fatal("sidebar zoom leaked")
	}
	s.input([]Event{{Type: "pinch", X: r.X, Y: r.Y, Factor: 1.2}})
	if s.Zoom == zoom {
		t.Fatal("normal pinch zoom broken")
	}
	if !bytes.Equal(before, s.data()) || s.Version != ver || len(s.Undo) != 0 {
		t.Fatal("view gestures modified document/history")
	}
}

func TestCoordinateFreePanCancelRestoresOrdinaryShapeDrag(t *testing.T) {
	s := librarySession(t)
	id := s.page().addVertex("rect", "synthetic", Rect{100, 100, 100, 60})
	s.fit()
	s.Selected = map[string]bool{id: true}
	original := s.data()
	version := s.Version
	pan := Pt{s.PanX, s.PanY}
	q := s.screen(Pt{150, 130})
	s.input([]Event{{Type: "down", Button: "left", X: q.X, Y: q.Y, Modifiers: []string{"ctrl"}}, {Type: "move", X: q.X + 32, Y: q.Y + 18}, {Type: "cancel"}})
	if s.DragMode != "" || s.PanX != pan.X+32 || s.PanY != pan.Y+18 || !bytes.Equal(original, s.data()) || len(s.Undo) != 0 || s.Version != version {
		t.Fatal("coordinate-free cancel did not terminate view-only pan")
	}
	pan = Pt{s.PanX, s.PanY}
	q = s.screen(Pt{150, 130})
	s.input(eventDrag(q, Pt{q.X + 42, q.Y + 28}))
	c := cellMap(s.page())[id]
	if c.Rect.X <= 100 || c.Rect.Y <= 100 || s.PanX != pan.X || s.PanY != pan.Y || s.Version == version || len(s.Undo) != 1 {
		t.Fatal("next normal drag did not move actual shape", c.Rect, s.PanX, s.PanY, s.Message)
	}
	s.history(false)
	if !bytes.Equal(original, s.data()) {
		t.Fatal("normal drag undo changed original")
	}
}

package main

import (
	"bytes"
	"image/color"
	"testing"
)

func TestWorkspaceThemePresetsAndDocumentIndependence(t *testing.T) {
	for name := range workspaceThemes {
		p := workspacePalette(name)
		if p.background.A != 255 || p.surface.A != 255 || p.backdrop.A != 255 || chromeContrast(p.text, p.background) < 4.5 || chromeContrast(p.activeText(), p.active) < 4.5 {
			t.Fatalf("bad palette %s", name)
		}
	}
	s := newSession(1, "example.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.page().Model.set("page", "1")
	s.page().Model.set("grid", "0")
	s.page().Model.set("pageWidth", "300")
	s.page().Model.set("pageHeight", "200")
	s.Grid = false
	s.page().addVertex("rect", "Synthetic", Rect{60, 40, 100, 60})
	s.InitialView = true
	s.Zoom = 1
	s.PanX = 450
	s.PanY = 270
	baseline := s.data()
	svg, _, e := s.saveBytes("example.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"light", "dark", "winc-paper", "veil-linen", "winc-night", "veil-umber"} {
		s.WorkspaceTheme = name
		p := workspacePalette(name)
		im := renderFrame(s, 1600, 1000, 1)
		if im.NRGBAAt(2, 100) != p.background || im.NRGBAAt(1598, 100) != p.background || im.NRGBAAt(800, 10) != p.surface || im.NRGBAAt(2, 990) != p.background || im.NRGBAAt(400, 250) != p.backdrop || im.NRGBAAt(700, 450) != white {
			t.Fatalf("chrome or paper palette mismatch %s: %v %v %v", name, im.NRGBAAt(400, 250), im.NRGBAAt(700, 450), p)
		}
		for i := 3; i < len(im.Pix); i += 4 {
			if im.Pix[i] != 255 {
				t.Fatal("nonopaque workspace frame")
			}
		}
		out, _, e := s.saveBytes("example.drawio.svg")
		if e != nil || !bytes.Equal(svg, out) || !bytes.Equal(s.data(), baseline) {
			t.Fatal("theme changed model/export", name, e)
		}
	}
	s.page().Model.set("background", "#B4D6C2")
	im := renderFrame(s, 1600, 1000, 1)
	if got := im.NRGBAAt(700, 450); got != (color.NRGBA{180, 214, 194, 255}) {
		t.Fatalf("explicit document background %v", got)
	}
	s.page().Model.set("page", "0")
	im = renderFrame(s, 1600, 1000, 1)
	if got := im.NRGBAAt(400, 250); got != (color.NRGBA{180, 214, 194, 255}) {
		t.Fatalf("infinite document background %v", got)
	}
}

func sidebarDrag(s *Session, x, to float64) {
	s.input([]Event{{Type: "down", Button: "left", X: x, Y: 300}, {Type: "move", X: to, Y: 300}, {Type: "up", Button: "left", X: to, Y: 300}})
}
func TestSidebarResizeFoldNarrowIsolationAndUndo(t *testing.T) {
	s := newSession(1, "example.drawio", nil)
	_ = s.load(nil)
	s.LayoutW, s.LayoutH = 1698, 1050
	s.initView()
	before := s.data()
	pan := Pt{s.PanX, s.PanY}
	sidebarDrag(s, 220, 340)
	if s.leftW() != 340 || s.rightW() != 250 {
		t.Fatalf("left resize %v %v", s.leftW(), s.rightW())
	}
	sidebarDrag(s, 1448, 1280)
	if s.leftW() != 340 || s.rightW() != 418 {
		t.Fatalf("right resize %v %v", s.leftW(), s.rightW())
	}
	s.button("toggleShapes")
	if s.leftW() != 0 || s.rightW() != 418 {
		t.Fatal("left fold")
	}
	s.button("toggleShapes")
	if s.leftW() != 340 {
		t.Fatal("left unfold")
	}
	s.button("toggleFormat")
	if s.rightW() != 0 || s.leftW() != 340 {
		t.Fatal("right fold")
	}
	s.button("toggleFormat")
	if s.rightW() != 418 {
		t.Fatal("right unfold")
	}
	// Cancel returns the actual prior preference; width changes are not document undo.
	s.input([]Event{{Type: "down", Button: "left", X: 340, Y: 300}, {Type: "move", X: 500, Y: 300}, {Type: "cancel"}})
	if s.leftW() != 340 {
		t.Fatal("cancel")
	}
	s.LayoutW = 700
	if s.canvasRect().W < minDrawingViewport-.01 || s.leftW() < minLeftPanel || s.rightW() < minRightPanel {
		t.Fatal("narrow viewport")
	}
	s.LayoutW = 430
	if s.leftW() != 0 || s.rightW() != 0 || s.canvasRect().W != 430 {
		t.Fatal("automatic narrow hide")
	}
	s.LayoutW = 1698
	if s.leftW() != 340 || s.rightW() != 418 {
		t.Fatal("wide preferences not restored")
	}
	// Test both bounds and independent neighboring panel.
	sidebarDrag(s, 340, -500)
	if s.leftW() != minLeftPanel || s.rightW() != 418 {
		t.Fatal("left minimum")
	}
	sidebarDrag(s, s.LayoutW-s.rightW(), -500)
	if s.rightW() != maxSidePanel || s.leftW() != minLeftPanel {
		t.Fatal("right maximum")
	}
	if !bytes.Equal(s.data(), before) || s.Version != 0 || len(s.Undo) > 0 || s.Dirty() || (Pt{s.PanX, s.PanY}) != pan {
		t.Fatal("layout modified document or view origin")
	}
	other := newSession(2, "other.drawio", nil)
	_ = other.load(nil)
	other.LayoutW, other.LayoutH = 1698, 1050
	if other.leftW() != 220 || other.rightW() != 250 {
		t.Fatal("sidebar widths leaked between tabs")
	}
	s.NativeUI = true
	if s.leftW() != 0 || s.rightW() != 0 || s.sidebarAt(Pt{145, 300}) != "" {
		t.Fatal("compact layout intercepted")
	}
	// Compact descriptors have a fixed virtual inspector. User workspace
	// preferences must not cause native controls to disappear.
	for _, b := range s.nativeDescriptors() {
		if b.ID == "fitPaper" && b.R.X < nativeVirtualW-250 {
			t.Fatal("workspace preference changed compact geometry")
		}
	}
	s.NativeUI = false
	if s.leftW() != minLeftPanel || s.rightW() != maxSidePanel {
		t.Fatal("compact switch lost preferences")
	}
}

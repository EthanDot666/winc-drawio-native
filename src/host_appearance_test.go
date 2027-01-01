package main

import (
	"image/color"
	"testing"
)

func testHostAppearance(bg string, size float64) Fields {
	return Fields{"dark": false, "colors": map[string]any{
		"background": bg, "popup": "#e2e4e6ff", "border": "#00000080", "text": "#152637ff", "textMuted": "#364758ff", "accent": "#2173c5ff", "selection": "#17aabb40", "error": "#c02020ff", "textDim": "#708090ff",
	}, "font": map[string]any{"family": "Editor Family Not UI", "size": 23., "weight": 900.}, "uiFont": map[string]any{"size": size}}
}
func TestHostAppearanceWireAndManualFallback(t *testing.T) {
	var s Server
	s.WorkspaceTheme = "follow"
	s.FollowFont = true
	tab := newSession(1, "synthetic.drawio", nil)
	if !s.HostAppearance.update(testHostAppearance("#fcf6e3ff", 17)) {
		t.Fatal("valid snapshot ignored")
	}
	s.applyAppearance(tab)
	p := tab.workspaceColors()
	if p.background != (color.NRGBA{252, 246, 227, 255}) || p.surface != chromeRGB(0xe2e4e6) || p.line.A != 255 || p.active.A != 255 || p.text != chromeRGB(0x152637) {
		t.Fatal(p)
	}
	if tab.ChromeFont == nil || tab.ChromeFont.size != 17 || len(tab.ChromeFont.fonts) != 0 {
		t.Fatal("editor font was used", tab.ChromeFont)
	}
	old := s.HostAppearance
	bad := testHostAppearance("#invalid", 25)
	if s.HostAppearance.update(bad) || s.HostAppearance != old {
		t.Fatal("invalid update changed state")
	}
	if !s.HostAppearance.update(Fields{"uiFont": map[string]any{"size": 22.}}) || s.HostAppearance.palette != old.palette {
		t.Fatal("partial size update changed palette")
	}
	s.applyAppearance(tab)
	if tab.ChromeFont.size != 22 {
		t.Fatal("live size ignored")
	}
	s.WorkspaceTheme = "winc-night"
	tab.WorkspaceTheme = s.WorkspaceTheme
	s.FollowFont = false
	s.applyAppearance(tab)
	if tab.FollowPalette != nil || tab.ChromeFont != nil || tab.workspaceColors() != workspacePalette("winc-night") {
		t.Fatal("manual settings lost")
	}
}
func TestHostAppearanceDoesNotUseEditorFamilyOrSize(t *testing.T) {
	var h hostAppearance
	if h.update(Fields{"font": map[string]any{"family": "Editor", "size": 18., "weight": 700.}}) || h.uiSize != 0 {
		t.Fatal("editor font mistaken for UI")
	}
	if h.update(Fields{"uiFont": map[string]any{"size": "17"}}) || h.uiSize != 0 {
		t.Fatal("invalid size accepted")
	}
}

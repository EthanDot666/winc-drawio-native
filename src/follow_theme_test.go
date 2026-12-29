package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

func testWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if e := os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
}
func testMkdir(t *testing.T, path string) {
	t.Helper()
	if e := os.MkdirAll(path, 0700); e != nil {
		t.Fatal(e)
	}
}
func syntheticDataRoot(t *testing.T) (string, string, string) {
	t.Helper()
	d := filepath.Join(t.TempDir(), "data")
	plugin := filepath.Join(d, "plugins", "dot.drawio-native")
	testMkdir(t, filepath.Join(plugin, "bin"))
	testMkdir(t, filepath.Join(d, "themes"))
	exe := filepath.Join(plugin, "bin", "drawio-native")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	testWrite(t, exe, []byte("synthetic executable path"))
	testWrite(t, filepath.Join(plugin, "plugin.json"), []byte(`{"id":"dot.drawio-native"}`))
	return d, plugin, exe
}
func TestFollowWincWhitelistAndThemeSwitch(t *testing.T) {
	t.Setenv("WINC_THEME", "")
	d, plugin, exe := syntheticDataRoot(t)
	if got := installedConfigRoot(plugin, exe); !pathsEqual(got, d) {
		t.Fatalf("installed data root %q", got)
	}
	if installedConfigRoot(d, exe) != "" || installedConfigRoot(plugin, filepath.Join(d, "some-else")) != "" {
		t.Fatal("unverified plugin root accepted")
	}
	testWrite(t, filepath.Join(d, "themes", "solarized.json"), []byte("{ // synthetic theme\n\"base\":\"winc-day\",\"dark\":false,\"colors\":{\"card\":\"#fdf6e3\",\"frame\":\"#eee8d5\",\"popup\":\"#fdf6e3\",\"text\":\"#586e75\",\"textMuted\":\"#657b83\",\"accent\":\"#268bd2\",\"accentFill\":\"#2aa198\",\"error\":\"#dc322f\",},}"))
	regular := filepath.Join(d, "Regular.ttf")
	bold := filepath.Join(d, "Bold.ttf")
	testWrite(t, regular, goregular.TTF)
	testWrite(t, bold, gobold.TTF)
	cfg := appearanceConfig{Theme: "auto", LightTheme: "solarized", DarkTheme: "winc-night"}
	cfg.UI.Font = regular
	cfg.UI.Size = 13
	cfg.UI.Weight = 620
	raw, _ := json.Marshal(cfg)
	raw = append([]byte("// irrelevant private synthetic fields ignored\n"), raw...)
	testWrite(t, filepath.Join(d, "config.json"), raw)
	f := appearanceFollower{root: d}
	defer f.close()
	if !f.refreshRoot(true, true, true, "light") || !f.hasPalette || f.palette.background != chromeRGB(0xfdf6e3) || f.palette.backdrop != chromeRGB(0xeee8d5) || f.font == nil || f.font.size != 13 || len(f.font.fonts) != 1 {
		t.Fatal("custom palette/font not followed")
	}
	font, file := chooseFont([]string{regular, bold}, "", 620, true)
	if font == nil || staticFontWeight(font) != 700 {
		t.Fatal("nearest real static weight not selected")
	}
	file.Close()
	if !f.refreshRoot(false, true, true, "dark") || f.palette.background != chromeRGB(0x1B1E24) {
		t.Fatal("system theme switch")
	}
	t.Setenv("WINC_THEME", "light")
	if !f.refreshRoot(false, true, true, "dark") || f.palette.background != chromeRGB(0xfdf6e3) {
		t.Fatal("WINC_THEME precedence")
	}
	cfg.Theme = "dark"
	raw, _ = json.Marshal(cfg)
	testWrite(t, filepath.Join(d, "config.json"), raw)
	if !f.refreshRoot(true, true, true, "light") || f.palette.background != chromeRGB(0x1B1E24) {
		t.Fatal("manual host theme precedence")
	}
	if !f.refreshRoot(true, false, true, "light") || f.hasPalette || f.font == nil {
		t.Fatal("manual palette disables following but leaves font")
	}
	if !f.refreshRoot(true, false, false, "light") || f.font != nil {
		t.Fatal("manual font disabling failed")
	}
	// Explicit configured font/size is chrome-only, never the diagram glyphs.
	s := classicSession(t)
	model := s.data()
	svg, _, e := s.saveBytes("sample.drawio.svg")
	if e != nil {
		t.Fatal(e)
	}
	old := renderFrame(s, 1698, 1050, 1)
	s.ChromeFont = loadChromeTypography(bold, 13, 620)
	defer s.ChromeFont.close()
	updated := renderFrame(s, 1698, 1050, 1)
	if bytes.Equal(old.Pix, updated.Pix) {
		t.Fatal("chrome font actually unchanged")
	}
	r := s.canvasRect()
	for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
		i := old.PixOffset(int(r.X)+5, y)
		j := old.PixOffset(int(r.X+r.W)-5, y)
		if !bytes.Equal(old.Pix[i:j], updated.Pix[i:j]) {
			t.Fatal("document canvas changed through chrome font")
		}
	}
	newsvg, _, e := s.saveBytes("sample.drawio.svg")
	if e != nil || !bytes.Equal(svg, newsvg) || !bytes.Equal(model, s.data()) {
		t.Fatal("followed font modified source/export", e)
	}
}
func TestFollowWincRejectsUnsafePathsAndMalformedConfig(t *testing.T) {
	t.Setenv("WINC_THEME", "")
	d, plugin, exe := syntheticDataRoot(t)
	for _, id := range []string{"../secret", "/absolute", "C:drive", "foo\\bar", "..", "con", "foo:bar", "x.json/.."} {
		if validThemeID(id) {
			t.Fatal("unsafe theme ID", id)
		}
	}
	testWrite(t, filepath.Join(plugin, "plugin.json"), []byte(`{"id":"unrelated"}`))
	if installedConfigRoot(plugin, exe) != "" {
		t.Fatal("other plugin accepted")
	}
	f := appearanceFollower{root: d}
	defer f.close()
	cfg := filepath.Join(d, "config.json")
	testWrite(t, cfg, []byte(`{"theme":"light","lightTheme":"../secret","ui":{"font":"unavailable","size":99}}`))
	f.refreshRoot(true, true, true, "light")
	if f.hasPalette || f.font == nil || f.font.size != 13 {
		t.Fatal("unsafe ID or invalid font size")
	}
	testWrite(t, cfg, []byte(strings.Repeat("x", maxAppearanceConfig+1)))
	f.refreshRoot(true, true, true, "light")
	if f.hasPalette || f.font != nil {
		t.Fatal("oversized config")
	}
	testWrite(t, cfg, []byte(`{"theme":"light","lightTheme":"winc-paper",}`))
	f.refreshRoot(true, true, false, "light")
	if !f.hasPalette {
		t.Fatal("valid JSONC fallback")
	}
	testWrite(t, cfg, []byte(`{"theme":"light","lightTheme":"custom"}`))
	outside := filepath.Join(t.TempDir(), "outside.json")
	testWrite(t, outside, []byte(`{"colors":{"card":"#FF0000"}}`))
	if e := os.Symlink(outside, filepath.Join(d, "themes", "custom.json")); e == nil {
		f.refreshRoot(true, true, false, "light")
		if f.hasPalette {
			t.Fatal("theme symlink followed")
		}
	}
	if e := os.Remove(cfg); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(outside, cfg); e == nil {
		f.refreshRoot(true, true, false, "light")
		if f.configValid || f.hasPalette {
			t.Fatal("config symlink followed")
		}
	}
	f.last = time.Now()
	if f.refresh(false, true, true) {
		t.Fatal("refresh polled inside active interval")
	}
}
func TestInstalledFontFamilyResolution(t *testing.T) {
	family := "DejaVu Sans"
	if runtime.GOOS == "windows" {
		family = "Segoe UI"
	}
	paths := matchingFontPaths(family, 620)
	if len(paths) == 0 {
		t.Skip("the OS has no matching registered font")
	}
	font, handle := chooseFont(paths, family, 620, false)
	if font == nil {
		t.Skip("matching installed font is not a safe supported OpenType face")
	}
	defer handle.Close()
	if !fontMatchesFamily(font, family) {
		t.Fatal("font resolver silently selected unrelated family")
	}
}

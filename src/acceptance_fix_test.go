package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSavedSVGPreviewSafety(t *testing.T) {
	fixtures, err := filepath.Glob("../tests/fixtures/*.svg")
	if err != nil || len(fixtures) == 0 {
		t.Fatal(fixtures, err)
	}
	for _, f := range fixtures {
		b, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		safe, strip, e := safeSVG(b)
		if e != nil {
			t.Fatalf("%s: %v", f, e)
		}
		if !strip || bytes.Contains(safe, []byte("<foreignObject")) || bytes.Contains(safe, []byte("<!DOCTYPE")) || !bytes.Contains(safe, []byte("<image")) {
			t.Fatalf("unsafe or no fallback: %s", f)
		}
	}
	base := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100"><rect width="30" height="30" fill="red"/></svg>`
	b, strip, e := safeSVG([]byte(base))
	if e != nil || strip || string(b) != base {
		t.Fatal("original plain SVG changed", e)
	}
	for _, payload := range []string{
		`<script>alert(1)</script>`, `<foreignObject/>`, `<image href="https://example.org/a.png"/>`, `<use href="file:///tmp/a.svg"/>`, `<g style="fill:url(https://example.org)"/>`, `<g onload="x"/>`, `<style>@import 'https://example.org';</style>`, `<image href="data:image/svg+xml;base64,AA=="/>`,
	} {
		if _, _, e := safeSVG([]byte(strings.Replace(base, "</svg>", payload+"</svg>", 1))); e == nil {
			t.Fatal("accepted", payload)
		}
	}
	if _, _, e := safeSVG([]byte(`<!DOCTYPE svg [<!ENTITY x SYSTEM "file:///etc/passwd">]>` + base)); e == nil {
		t.Fatal("accepted external entity")
	}
}
func TestDPRAndLifecycle(t *testing.T) {
	s := newSession(7, "a.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	for _, case1 := range []struct {
		quality   string
		w, h, cap int
		exact     bool
	}{{"native", 2560, 1440, 4000000, true}, {"sharp", 3840, 2160, 8000000, false}, {"economy", 2560, 1440, 2400000, false}} {
		s.Quality = case1.quality
		im := renderFrameInto(s, case1.w, case1.h, 1.5, nil)
		n := im.Bounds().Dx() * im.Bounds().Dy()
		if n > case1.cap || case1.exact && n != case1.w*case1.h {
			t.Fatal(case1, im.Bounds())
		}
	}
	buf := &bytes.Buffer{}
	srv := Server{Tabs: map[int64]*Session{7: s, 8: newSession(8, "b.drawio", nil)}, Requests: map[int64]PendingRequest{1: {7, func(json.RawMessage, error) {}}, 2: {8, func(json.RawMessage, error) {}}}, Writer: bufio.NewWriter(buf), Frame: image.NewNRGBA(image.Rect(0, 0, 100, 100))}
	srv.closeTab(7)
	if len(srv.Tabs) != 1 || len(srv.Requests) != 1 || srv.Frame == nil {
		t.Fatal("other tab harmed")
	}
	srv.closeTab(8)
	if len(srv.Tabs) != 0 || len(srv.Requests) != 0 || srv.Frame != nil || len(fonts) != 0 || len(faces) != 0 || len(styledFaces) != 0 {
		t.Fatal("last close retained state")
	}
}

func TestSingleSVGPolicy(t *testing.T) {
	s := newSession(1, "new.drawio.svg", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	before := s.data()
	s.button("addPage")
	s.button("pageDuplicate")
	if !bytes.Equal(before, s.data()) {
		t.Fatal("created second SVG page")
	}
	d := newSession(2, "new.drawio", nil)
	if e := d.load(nil); e != nil {
		t.Fatal(e)
	}
	d.button("addPage")
	if len(d.Doc.Pages) != 2 {
		t.Fatal("ordinary drawio page disabled")
	}
	if s.applySourceXML(string(before), string(d.data())) {
		t.Fatal("source XML bypassed SVG page policy")
	}
	if _, _, e := d.saveBytes("bad.drawio.svg"); e == nil {
		t.Fatal("multi-page SVG saved")
	}
	legacy := scopeFixture(t, "../qualification/native-full-containers.drawio.svg")
	if len(legacy.Doc.Pages) != 7 {
		t.Fatal("legacy model lost")
	}
	legacy.button("addPage")
	legacy.button("pageDuplicate")
	if len(legacy.Doc.Pages) != 7 {
		t.Fatal("legacy page count increased")
	}
	b, _, e := legacy.saveBytes("copy.drawio")
	if e != nil || !bytes.Equal(b, legacy.data()) {
		t.Fatal("legacy Save As lost content", e)
	}
}

// Historical multi-page fixture exports now pass through the explicit one-page
// export route; PNG and single-page Save As are still exercised as before.
func fixtureImage(t *testing.T, s *Session, name string) ([]byte, []byte, error) {
	t.Helper()
	if strings.HasSuffix(name, ".drawio.svg") && len(s.Doc.Pages) > 1 {
		if _, _, e := s.saveBytes(name); e == nil {
			t.Fatal("legacy multi-page SVG save succeeded")
		}
		b, e := s.exportArtwork("export:editable-svg")
		if e != nil {
			return nil, nil, e
		}
		raw, e := extractModel(b)
		if e != nil {
			return nil, nil, e
		}
		d, e := loadDiagram(raw)
		if e != nil || len(d.Pages) != 1 || !bytes.Equal(d.Pages[0].Model.bytes(), s.page().Model.bytes()) {
			t.Fatal("single-page export changed selected page", e)
		}
		return b, raw, nil
	}
	return s.saveBytes(name)
}

func TestIndependentExport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "design.drawio")
	s := newSession(1, path, nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.page().addVertex("rect", "first", Rect{10, 10, 90, 50})
	s.button("addPage")
	s.page().addVertex("ellipse", "second", Rect{20, 20, 90, 50})
	original := s.data()
	if e := os.WriteFile(path, original, 0600); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		id, name string
		pages    int
	}{{"export:svg", "p.svg", 0}, {"export:png", "p.png", 0}, {"export:editable-svg", "p.drawio.svg", 1}, {"export:editable-png", "p.drawio.png", 2}} {
		if e := s.exportNewFile(tc.id, tc.name); e != nil {
			t.Fatal(tc, e)
		}
		b, e := os.ReadFile(filepath.Join(dir, tc.name))
		if e != nil {
			t.Fatal(e)
		}
		if tc.pages == 0 {
			if _, e = extractModel(b); e == nil {
				t.Fatal("plain image contains diagram XML")
			}
		} else {
			raw, e := extractModel(b)
			if e != nil {
				t.Fatal(e)
			}
			d, e := loadDiagram(raw)
			if e != nil || len(d.Pages) != tc.pages {
				t.Fatal("wrong model pages", tc, e)
			}
			if tc.pages == 1 && !bytes.Equal(d.Pages[0].Model.bytes(), s.page().Model.bytes()) {
				t.Fatal("wrong exported page")
			}
		}
		if e = s.exportNewFile(tc.id, tc.name); e == nil {
			t.Fatal("overwrote existing destination")
		}
		again, _ := os.ReadFile(filepath.Join(dir, tc.name))
		if !bytes.Equal(b, again) {
			t.Fatal("target changed")
		}
	}
	for _, name := range []string{"../x.svg", "C:/x.svg", "NUL.svg", "CON.foo.svg", "a\\b.svg", "x.svg ", "x.drawio.svg", "a:stream.svg"} {
		if e := s.exportNewFile("export:svg", name); e == nil {
			t.Fatal("unsafe path accepted", name)
		}
	}
	if b, e := os.ReadFile(path); e != nil || !bytes.Equal(b, original) || !bytes.Equal(s.data(), original) {
		t.Fatal("source changed", e)
	}
	s.page().Model.set("link", "data:page/id,"+s.Doc.Pages[0].Outer.get("id"))
	if _, e := s.exportArtwork("export:editable-svg"); e == nil {
		t.Fatal("cross-page reference was silently lost")
	}
}

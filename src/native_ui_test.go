package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"testing"
)

func nativeTestSession(t *testing.T) *Session {
	t.Helper()
	s := newSession(8, "test.drawio", nil)
	s.NativeUI = true
	s.HideFormat = true
	s.PageW = 1000
	s.PageH = 700
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = 520, 544
	s.initView()
	return s
}
func walkNative(t *testing.T, n Fields, seen map[string]bool, nodes map[string]Fields) {
	t.Helper()
	id, _ := n["id"].(string)
	if id != "" {
		if seen[id] {
			t.Fatalf("duplicate native node: %s", id)
		}
		seen[id] = true
		nodes[id] = n
	}
	if n["type"] == "button" && n["text"] == "" {
		t.Fatal("missing actual Winc button text", id)
	}
	if n["type"] == "box" {
		children, ok := n["children"].([]any)
		if !ok || children == nil {
			t.Fatal("box requires array", id)
		}
		for _, c := range children {
			walkNative(t, c.(Fields), seen, nodes)
		}
	}
}
func verifyNative(t *testing.T, p nativeParts) map[string]Fields {
	t.Helper()
	seen := map[string]bool{}
	nodes := map[string]Fields{}
	for _, n := range []Fields{p.header, p.main, p.footer} {
		walkNative(t, n, seen, nodes)
	}
	if nodes["canvas"]["height"] == nil || nodes["canvas"]["type"] != "canvas" {
		t.Fatal("embedded canvas must specify height")
	}
	for k := range p.actions {
		if n := nodes[k]; n == nil || n["disabled"] == true {
			t.Fatal("enabled action maps to invalid control", k)
		}
	}
	return nodes
}
func TestNativeControlTreeAndActionCoverage(t *testing.T) {
	s := nativeTestSession(t)
	s.LibraryOpen = map[string]bool{}
	for _, cat := range libraryCategories[2:] {
		s.LibraryOpen[cat] = true
	}
	p := s.nativeParts()
	nodes := verifyNative(t, p)
	if len(s.catalog()) != 58 {
		t.Fatal("shape catalog")
	}
	for _, shape := range s.catalog() {
		id := nativeID("shapes", "shape:"+shape)
		if p.actions[id] != "shape:"+shape || nodes[id]["text"] != s.shapeLabel(shape) {
			t.Fatal("missing native shape", shape)
		}
	}
	if p.actions[nativeID("toolbar", "undo")] != "" {
		t.Fatal("disabled Undo enabled")
	}
	// Native canvas fills only its own logical bounds, so content has no
	// legacy toolbar or side-panel hit zone.
	if s.canvasRect() != (Rect{0, 0, 520, 544}) {
		t.Fatal("canvas rectangle")
	}
	s.NativeArmed = "list"
	s.input(eventDrag(Pt{200, 150}, Pt{300, 250}))
	if len(cells(s.page())) != 4 || s.NativeArmed != "" {
		t.Fatal("native list placement lost child rows")
	}
	s.HideShapes = true
	s.HideFormat = false
	for _, tab := range []string{"style", "text", "arrange", "layers", "pages", "export"} {
		s.PropertyTab = tab
		p = s.nativeParts()
		nodes = verifyNative(t, p)
		// Every visible former property action has a native button, including
		// disabled controls (except the duplicate header/footer copies).
		for _, b := range s.nativeDescriptors() {
			if b.R.X >= nativeVirtualW-250 && b.R.Y >= toolbarH && b.R.Y < nativeVirtualH-footerH {
				id := nativeID("inspector", b.ID)
				if _, ok := nodes[id]; !ok {
					t.Fatal("missing native property", tab, b.ID)
				}
			}
		}
	}
	s.Path = "test.drawio.svg"
	p = s.nativeParts()
	if p.actions[nativeID("pages", "addPage")] != "" {
		t.Fatal("SVG add page enabled")
	}
	s.PageW = 480
	s.PageH = 260
	verifyNative(t, s.nativeParts())
}
func TestNativeLayoutUpdatesOnlyWhenStateChanges(t *testing.T) {
	s := nativeTestSession(t)
	buf := &bytes.Buffer{}
	srv := Server{Writer: bufio.NewWriter(buf), Tabs: map[int64]*Session{8: s}, Requests: map[int64]PendingRequest{}}
	srv.renderNative(s)
	buf.Reset()
	srv.refreshNative(s)
	if buf.Len() != 0 {
		t.Fatal("unchanged state rebuilt UI")
	}
	s.input([]Event{{Type: "move", X: 210, Y: 110}})
	srv.refreshNative(s)
	if buf.Len() != 0 {
		t.Fatal("hover rebuilt UI")
	}
	srv.nativeClick(s, nativeID("shapes", "shape:rect"))
	if s.NativeArmed != "rect" || s.Version != 0 {
		t.Fatal("arm changed model")
	}
	b := append([]byte(nil), buf.Bytes()...)
	if !bytes.Contains(b, []byte("winc/update")) || bytes.Contains(b, []byte("winc/render")) {
		t.Fatal("native action must update, not full render")
	}
	buf.Reset()
	srv.nativeClick(s, nativeID("toolbar", "undo"))
	if buf.Len() != 0 {
		t.Fatal("disabled action handled")
	}
	s.input(eventDrag(Pt{100, 100}, Pt{200, 200}))
	srv.refreshNative(s)
	if s.Version != 1 || len(cells(s.page())) != 1 {
		t.Fatal("native placement not committed")
	}
	// State-only options update UI even if XML version is unchanged.
	s.HideShapes = true
	s.HideFormat = false
	s.PropertyTab = "export"
	srv.refreshNative(s)
	buf.Reset()
	s.ExportTransparent = true
	srv.refreshNative(s)
	if !bytes.Contains(buf.Bytes(), []byte("winc/update")) {
		t.Fatal("export state omitted")
	}
	// Switching settings changes interface only; retains model and history.
	old := s.data()
	srv.settings(Fields{"interfaceLayout": "classic"})
	if s.NativeUI || !bytes.Equal(old, s.data()) || len(s.Undo) == 0 {
		t.Fatal("classic switch lost history")
	}
	srv.settings(Fields{"interfaceLayout": "compact"})
	if !s.NativeUI || !bytes.Equal(old, s.data()) || len(s.Undo) == 0 {
		t.Fatal("native switch lost history")
	}
}
func BenchmarkNativeChromeModes(b *testing.B) {
	for _, mode := range []bool{false, true} {
		b.Run(fmt.Sprintf("native_%v", mode), func(b *testing.B) {
			s := newSession(1, "bench.drawio", nil)
			_ = s.load(nil)
			s.NativeUI = mode
			for i := 0; i < 1000; i++ {
				s.page().addVertex("rect", "", Rect{float64(30 + i%10*100), float64(30 + i/10*70), 90, 60})
			}
			var f *image.NRGBA
			f = renderFrameInto(s, 1280, 800, 1, f)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				f = renderFrameInto(s, 1280, 800, 1, f)
			}
		})
	}
}
func BenchmarkNativeControlCache(b *testing.B) {
	s := newSession(1, "bench.drawio", nil)
	_ = s.load(nil)
	s.NativeUI = true
	s.HideFormat = true
	srv := Server{Writer: bufio.NewWriter(&bytes.Buffer{})}
	srv.renderNative(s)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		srv.refreshNative(s)
	}
}
func TestNativeNodeJSON(t *testing.T) {
	s := nativeTestSession(t)
	p := s.nativeParts()
	raw, e := json.Marshal([]Fields{p.header, p.main, p.footer})
	if e != nil || len(raw) > 1<<20 {
		t.Fatal("native layout exceeds stable budget", len(raw), e)
	}
}

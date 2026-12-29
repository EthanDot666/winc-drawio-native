package main

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"

	"golang.org/x/image/font"
)

func exportLayoutSession(t *testing.T, w, h, size, scale float64) *Session {
	t.Helper()
	s := newSession(1, "/tmp/sample.drawio", nil)
	if e := s.load(nil); e != nil {
		t.Fatal(e)
	}
	s.LayoutW, s.LayoutH = w, h
	s.RightWidth = 176
	s.PropertyTab = "export"
	s.ExportScale = scale
	// The actual configured chrome-size path, using the bundled/local fallback
	// faces when the requested face isn't installed. No user font files.
	s.ChromeFont = &chromeTypography{size: size, faces: map[int][]font.Face{}}
	s.addVertex("rect", "", Rect{100, 70, 1700, 756})
	return s
}
func rectOverlap(a, b Rect) bool {
	return a.X < b.X+b.W-.001 && b.X < a.X+a.W-.001 && a.Y < b.Y+b.H-.001 && b.Y < a.Y+a.H-.001
}
func TestExportInspectorFontMetricsScroll(t *testing.T) {
	required := []string{"export:drawing", "export:paper", "export:transparent", "export:border", "export:selection", "export:svg", "export:png", "export:editable-svg", "export:editable-png"}
	for _, size := range []float64{13, 17, 24} {
		for _, scale := range []float64{1, 1.25} {
			for _, chinese := range []bool{false, true} {
				t.Run(fmt.Sprintf("size%g-scale%g-chinese%v", size, scale, chinese), func(t *testing.T) {
					s := exportLayoutSession(t, 800, 420, size, scale)
					defer s.ChromeFont.close()
					s.Chinese = chinese
					before := s.data()
					v := s.Version
					got := map[string]bool{}
					risk := map[string]bool{}
					previous := -1.
					for times := 0; times < 80; times++ {
						l := s.exportInspector(s.LayoutW, s.LayoutH+s.chromeOffset())
						// Each visible control is fully in its own rect (including measured
						// multiline captions); notes must not intersect any button or each other.
						for i, b := range l.buttons {
							block := s.inspectorText(b.R.W-10, b.Label)
							if block.height() > b.R.H-3 {
								t.Fatal("clipped button", b.ID, b.R, block.height())
							}
							if b.R.X < s.LayoutW-s.rightW() || b.R.X+b.R.W > s.LayoutW || b.R.Y+b.R.H > s.LayoutH+s.chromeOffset()-footerH+.01 {
								t.Fatal("overflow", b)
							}
							for j := i + 1; j < len(l.buttons); j++ {
								if rectOverlap(b.R, l.buttons[j].R) {
									t.Fatal("overlapping buttons", b, l.buttons[j])
								}
							}
							for _, tr := range l.texts {
								r := tr.R
								r.Y = max(r.Y, l.viewport.Y)
								end := min(tr.R.Y+tr.R.H, l.viewport.Y+l.viewport.H)
								r.H = max(0, end-r.Y)
								if r.H > 0 && rectOverlap(b.R, r) {
									t.Fatal("button overlaps note", b, tr)
								}
							}
							got[b.ID] = true
						}
						for i, tr := range l.texts {
							for j := i + 1; j < len(l.texts); j++ {
								if rectOverlap(tr.R, l.texts[j].R) {
									t.Fatal("text overlaps text")
								}
							}
							for j, line := range tr.text.lines {
								y := tr.R.Y + float64(j)*tr.text.step
								if y >= l.viewport.Y-.001 && y+tr.text.step <= l.viewport.Y+l.viewport.H+.001 {
									if chromeMeasure(s.ChromeFont, line, int(math.Round(tr.text.size*scale)))/scale > tr.R.W+.1 {
										t.Fatal("wrapped line overflow", line)
									}
									risk[line] = true
								}
							}
						}
						// Scroll by small steps so every line becomes fully visible at some point;
						// no partial rows become clickable outside the body viewport.
						if s.ExportScroll >= l.maxScroll-.001 {
							break
						}
						if s.ExportScroll <= previous {
							t.Fatal("scroll did not advance")
						}
						previous = s.ExportScroll
						s.scrollExport(30)
					}
					for _, id := range required {
						if !got[id] {
							t.Fatal("unreachable button", id)
						}
					}
					// Risk notes must be reachable, not silently ellipsized.
					all := strings.Builder{}
					for line := range risk {
						all.WriteString(line)
					}
					if chinese {
						if !strings.Contains(all.String(), "隐藏数据") && !strings.Contains(all.String(), "非脱敏图") {
							t.Fatal("missing warning", all.String())
						}
					} else {
						if !strings.Contains(all.String(), "Hidden") || !strings.Contains(all.String(), "redacted") {
							t.Fatal("missing warning", all.String())
						}
					}
					if !bytes.Equal(before, s.data()) || v != s.Version {
						t.Fatal("scroll changed XML or dirty version")
					}
					// Actual 1.25x raster, shared hit rectangle, and full opacity.
					im := renderFrame(s, int(s.LayoutW*scale), int(s.LayoutH*scale), scale)
					if im.Bounds().Dx() != int(s.LayoutW*scale) {
						t.Fatal(im.Bounds())
					}
					for i := 3; i < len(im.Pix); i += 4 {
						if im.Pix[i] != 255 {
							t.Fatal("nonopaque")
						}
					}
					// Collapse/expand toolbar shares offsets, as do new controls.
					s.ChromeCollapsed = true
					s.ExportScroll = 0
					l := s.exportInspector(s.LayoutW, s.LayoutH+s.chromeOffset())
					for _, v := range s.buttons(s.LayoutW, s.LayoutH) {
						if strings.HasPrefix(v.ID, "export:") {
							for _, b := range l.buttons {
								if v.ID == b.ID && math.Abs(v.R.Y-(b.R.Y-s.chromeOffset())) > .01 {
									t.Fatal("paint/hit mismatch")
								}
							}
						}
					}
				})
			}
		}
	}
}
func TestExportInspectorDefaultButtonLayout(t *testing.T) {
	s := exportLayoutSession(t, 1000, 700, 12, 1)
	s.ChromeFont = nil
	s.RightWidth = 224
	l := s.exportInspector(1000, 700)
	for _, b := range l.buttons {
		t.Logf("%s %.0f..%.0f", b.ID, b.R.Y, b.R.Y+b.R.H)
	}
}

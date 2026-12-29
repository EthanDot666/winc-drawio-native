package main

import (
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Chrome fonts are separate from document glyph faces. Only a selected local
// regular font file or OS-installed family is consulted; no arbitrary scan.
// Each configured family resolves once on a setting change, with bounded
// file/collection/cache sizes. Static face weights are closest available;
// variable weight instances are not fabricated.
type chromeTypography struct {
	size  float64
	fonts []*opentype.Font
	files []*os.File
	faces map[int][]font.Face
}

func fontName(f *opentype.Font, id sfnt.NameID) string {
	v, e := f.Name(&sfnt.Buffer{}, id)
	if e != nil {
		return ""
	}
	return v
}
func normalizedFontName(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' || r == '_' {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}
func fontMatchesFamily(f *opentype.Font, requested string) bool {
	n := normalizedFontName(requested)
	for _, id := range []sfnt.NameID{sfnt.NameIDFamily, sfnt.NameIDTypographicFamily, sfnt.NameIDFull} {
		if n == normalizedFontName(fontName(f, id)) {
			return true
		}
	}
	return false
}
func staticFontWeight(f *opentype.Font) int {
	name := normalizedFontName(fontName(f, sfnt.NameIDTypographicSubfamily) + " " + fontName(f, sfnt.NameIDSubfamily) + " " + fontName(f, sfnt.NameIDFull))
	for _, v := range []struct {
		s string
		n int
	}{{"extrablack", 900}, {"black", 900}, {"heavy", 900}, {"extrabold", 800}, {"ultrabold", 800}, {"semibold", 600}, {"demibold", 600}, {"bold", 700}, {"medium", 500}, {"extralight", 200}, {"ultralight", 200}, {"light", 300}, {"thin", 100}} {
		if strings.Contains(name, v.s) {
			return v.n
		}
	}
	return 400
}
func safeFontPath(path string) bool {
	if !filepath.IsAbs(path) || len(path) > 1024 || !secureCanonical(path) {
		return false
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".ttf", ".otf", ".ttc", ".otc":
		return true
	}
	return false
}
func chooseFont(paths []string, family string, weight int, explicit bool) (*opentype.Font, *os.File) {
	var best *opentype.Font
	var bestFile *os.File
	distance := math.MaxInt
	for i, path := range paths {
		if i >= 16 || !safeFontPath(path) {
			continue
		}
		old, e := os.Lstat(path)
		if e != nil || !old.Mode().IsRegular() || old.Size() > 128<<20 {
			continue
		}
		file, e := os.Open(path)
		if e != nil {
			continue
		}
		now, e := file.Stat()
		if e != nil || !os.SameFile(old, now) || !now.Mode().IsRegular() {
			file.Close()
			continue
		}
		// Keep at most the selected face's read-only file open. ReaderAt avoids
		// retaining the full TTC (PingFang-style collections can be tens of MiB).
		reader := io.NewSectionReader(file, 0, now.Size())
		var choices []*opentype.Font
		if f, e := opentype.ParseReaderAt(reader); e == nil {
			choices = append(choices, f)
		} else if c, e := opentype.ParseCollectionReaderAt(reader); e == nil {
			for j := 0; j < min(c.NumFonts(), 32); j++ {
				if f, e := c.Font(j); e == nil {
					choices = append(choices, f)
				}
			}
		}
		for _, f := range choices {
			if !explicit && !fontMatchesFamily(f, family) {
				continue
			}
			n := staticFontWeight(f)
			dist := int(math.Abs(float64(n - weight)))
			sub := strings.ToLower(fontName(f, sfnt.NameIDSubfamily))
			if strings.Contains(sub, "italic") || strings.Contains(sub, "oblique") {
				dist += 1000
			}
			if dist < distance {
				if bestFile != nil && bestFile != file {
					bestFile.Close()
				}
				distance = dist
				best = f
				bestFile = file
			}
		}
		if bestFile != file {
			file.Close()
		}
		if distance == 0 {
			break
		}
	}
	return best, bestFile
}
func loadChromeTypography(names string, size float64, weight int) *chromeTypography {
	t := &chromeTypography{size: size, faces: map[int][]font.Face{}}
	for i, name := range strings.Split(names, ",") {
		if i >= 4 || len(t.fonts) >= 2 {
			break
		}
		name = strings.TrimSpace(name)
		if name == "" || len(name) > 180 {
			continue
		}
		if filepath.IsAbs(name) {
			if f, file := chooseFont([]string{name}, "", weight, true); f != nil {
				t.fonts = append(t.fonts, f)
				t.files = append(t.files, file)
			}
		} else if !strings.ContainsAny(name, "/\\:\x00\r\n") {
			if f, file := chooseFont(matchingFontPaths(name, weight), name, weight, false); f != nil {
				t.fonts = append(t.fonts, f)
				t.files = append(t.files, file)
			}
		}
	}
	if size == 0 && len(t.fonts) == 0 {
		return nil
	}
	return t
}
func (t *chromeTypography) close() {
	if t == nil {
		return
	}
	for _, a := range t.faces {
		for _, f := range a {
			f.Close()
		}
	}
	clear(t.faces)
	for _, file := range t.files {
		file.Close()
	}
	t.files = nil
	t.fonts = nil
}
func (t *chromeTypography) cachedFaces(size int) []font.Face {
	if t == nil || len(t.fonts) == 0 {
		return nil
	}
	size = max(7, min(128, size))
	if a, ok := t.faces[size]; ok {
		return a
	}
	if len(t.faces) > 16 {
		for k, a := range t.faces {
			for _, f := range a {
				f.Close()
			}
			delete(t.faces, k)
		}
	}
	var a []font.Face
	for _, f := range t.fonts {
		if q, e := opentype.NewFace(f, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull}); e == nil {
			a = append(a, q)
		}
	}
	t.faces[size] = a
	return a
}
func (t *chromeTypography) face(size int, r rune) font.Face {
	for _, f := range t.cachedFaces(size) {
		if _, ok := f.GlyphAdvance(r); ok {
			return f
		}
	}
	a := getFaces(size)
	if len(a) == 0 {
		return nil
	}
	return glyphFace(a, r)
}
func (t *chromeTypography) textSize(base, room float64) float64 {
	if t == nil || t.size == 0 {
		return base
	}
	// Use configured logical size for ordinary 13px controls. At very large
	// sizes constrain text to the actual fixed-height control, never clip.
	// Unbounded labels have small margins established by their row layout.
	if room <= 0 {
		room = max(base+4, 16)
	}
	return max(7, min(t.size, room))
}
func chromeMeasure(t *chromeTypography, text string, size int) float64 {
	if t == nil {
		return measure(text, size)
	}
	n := fixed.Int26_6(0)
	for _, r := range text {
		if f := t.face(size, r); f != nil {
			a, _ := f.GlyphAdvance(r)
			n += a
		}
	}
	return float64(n) / 64
}
func (s *Session) chromeMeasure(text string, base int) float64 {
	if s.NativeDescriptors || s.NativeUI || s.ChromeFont == nil {
		return measure(text, base)
	}
	return chromeMeasure(s.ChromeFont, text, int(math.Round(s.ChromeFont.textSize(float64(base), 0))))
}

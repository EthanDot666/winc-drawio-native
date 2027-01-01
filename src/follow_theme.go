package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const maxAppearanceConfig = 1 << 20
const maxAppearanceTheme = 128 << 10

type appearanceConfig struct {
	Theme      string `json:"theme"`
	LightTheme string `json:"lightTheme"`
	DarkTheme  string `json:"darkTheme"`
	UI         struct {
		Font   string  `json:"font"`
		Size   float64 `json:"size"`
		Weight float64 `json:"fontWeight"`
	} `json:"ui"`
}
type appearanceTheme struct {
	Base   string `json:"base"`
	Dark   *bool  `json:"dark"`
	Colors struct {
		Frame      string `json:"frame"`
		Card       string `json:"card"`
		Popup      string `json:"popup"`
		Text       string `json:"text"`
		Muted      string `json:"textMuted"`
		Accent     string `json:"accent"`
		AccentFill string `json:"accentFill"`
		Error      string `json:"error"`
	} `json:"colors"`
}

func pathsEqual(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}
func secureCanonical(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	clean := filepath.Clean(path)
	resolved, e := filepath.EvalSymlinks(clean)
	if e != nil {
		return false
	}
	if !pathsEqual(clean, resolved) {
		// Windows EvalSymlinks expands ordinary NTFS 8.3 names (e.g.
		// RUNNER~1 in TEMP). That spelling is not a symbolic link. Still
		// require the same file identity and check every component below.
		if runtime.GOOS != "windows" {
			return false
		}
		a, ea := os.Lstat(clean)
		b, eb := os.Lstat(resolved)
		if ea != nil || eb != nil || unsafeAppearanceFile(a) || unsafeAppearanceFile(b) || !os.SameFile(a, b) {
			return false
		}
	}
	// Check every existing path component, including Windows reparse points.
	for p := clean; ; p = filepath.Dir(p) {
		info, e := os.Lstat(p)
		if e != nil || unsafeAppearanceFile(info) {
			return false
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	return true
}
func unsafeAppearanceFile(info os.FileInfo) bool {
	return info.Mode()&os.ModeSymlink != 0 || appearanceReparse(info)
}
func readThemeFile(root *os.Root, rel string, maxBytes int) ([]byte, error) {
	if filepath.IsAbs(rel) || filepath.Clean(rel) != rel || !filepath.IsLocal(rel) {
		return nil, errors.New("invalid theme path")
	}
	// OpenRoot keeps the reads within this exact validated data directory.
	p := ""
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		p = filepath.Join(p, part)
		info, e := root.Lstat(p)
		if e != nil || unsafeAppearanceFile(info) {
			return nil, errors.New("unsafe or absent theme file")
		}
	}
	old, e := root.Lstat(rel)
	if e != nil || !old.Mode().IsRegular() || old.Size() > int64(maxBytes) {
		return nil, errors.New("invalid theme file")
	}
	f, e := root.Open(rel)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	now, e := f.Stat()
	if e != nil || !now.Mode().IsRegular() || !os.SameFile(old, now) {
		return nil, errors.New("changed theme file")
	}
	b, e := io.ReadAll(io.LimitReader(f, int64(maxBytes)+1))
	if e != nil || len(b) > maxBytes {
		return nil, errors.New("theme file too large")
	}
	return b, nil
}
func installedConfigRoot(cwd, exe string) string {
	// Winc 0.4 code launch uses exactly installed.folder as CWD. Verify both
	// that own registered plugin layout and the executable path; never scan.
	if !filepath.IsAbs(cwd) || !filepath.IsAbs(exe) || filepath.Base(cwd) != "dot.drawio-native" || filepath.Base(filepath.Dir(cwd)) != "plugins" {
		return ""
	}
	bin := filepath.Dir(exe)
	if !pathsEqual(filepath.Dir(bin), cwd) || filepath.Base(bin) != "bin" && filepath.Base(bin) != ".winc-bin" {
		return ""
	}
	if n := filepath.Base(exe); n != "drawio-native" && n != "drawio-native.exe" {
		return ""
	}
	if !secureCanonical(cwd) || !secureCanonical(exe) {
		return ""
	}
	root, e := os.OpenRoot(cwd)
	if e != nil {
		return ""
	}
	defer root.Close()
	b, e := readThemeFile(root, "plugin.json", 64<<10)
	if e != nil {
		return ""
	}
	var m struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(b, &m) != nil || m.ID != "dot.drawio-native" {
		return ""
	}
	data := filepath.Dir(filepath.Dir(cwd))
	if !secureCanonical(data) {
		return ""
	}
	return data
}

// Strip JSONC comments and trailing commas without interpreting private
// fields; only the small typed whitelist below is unmarshaled.
func appearanceJSONC(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xef && b[1] == 0xbb && b[2] == 0xbf {
		b = b[3:]
	}
	out := make([]byte, 0, len(b))
	quoted, escape := false, false
	for i := 0; i < len(b); i++ {
		c := b[i]
		if quoted {
			out = append(out, c)
			if escape {
				escape = false
			} else if c == '\\' {
				escape = true
			} else if c == '"' {
				quoted = false
			}
			continue
		}
		if c == '"' {
			quoted = true
			out = append(out, c)
			continue
		}
		if c == '/' && i+1 < len(b) {
			if b[i+1] == '/' {
				i += 2
				for i < len(b) && b[i] != '\n' {
					i++
				}
				out = append(out, '\n')
				continue
			}
			if b[i+1] == '*' {
				i += 2
				for i+1 < len(b) && (b[i] != '*' || b[i+1] != '/') {
					i++
				}
				if i+1 >= len(b) {
					return nil
				}
				i++
				out = append(out, ' ')
				continue
			}
		}
		out = append(out, c)
	}
	if quoted {
		return nil
	}
	clean := out[:0]
	quoted, escape = false, false
	for i, c := range out {
		if quoted {
			clean = append(clean, c)
			if escape {
				escape = false
			} else if c == '\\' {
				escape = true
			} else if c == '"' {
				quoted = false
			}
			continue
		}
		if c == '"' {
			quoted = true
		}
		if c == ',' {
			j := i + 1
			for j < len(out) && strings.ContainsRune(" \t\n\r", rune(out[j])) {
				j++
			}
			if j < len(out) && (out[j] == '}' || out[j] == ']') {
				continue
			}
		}
		clean = append(clean, c)
	}
	return clean
}
func validThemeID(id string) bool {
	if len(id) == 0 || len(id) > 128 || strings.HasPrefix(id, ".") || strings.HasSuffix(id, ".") {
		return false
	}
	for _, r := range id {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '.' {
			return false
		}
	}
	// Avoid Windows device aliases and drive/path syntax.
	low := strings.ToLower(strings.Split(id, ".")[0])
	for _, n := range []string{"con", "prn", "aux", "nul", "com1", "com2", "com3", "com4", "com5", "com6", "com7", "com8", "com9", "lpt1", "lpt2", "lpt3", "lpt4", "lpt5", "lpt6", "lpt7", "lpt8", "lpt9"} {
		if low == n {
			return false
		}
	}
	return true
}
func appearanceColor(s string) (uint32, bool) {
	if !strings.HasPrefix(s, "#") {
		return 0, false
	}
	v := s[1:]
	if len(v) == 3 {
		v = string([]byte{v[0], v[0], v[1], v[1], v[2], v[2]})
	}
	if len(v) == 4 && strings.EqualFold(v[3:], "f") {
		v = string([]byte{v[0], v[0], v[1], v[1], v[2], v[2]})
	}
	if len(v) == 8 && strings.EqualFold(v[6:], "ff") {
		v = v[:6]
	}
	if len(v) != 6 {
		return 0, false
	}
	n, e := strconv.ParseUint(v, 16, 24)
	return uint32(n), e == nil
}
func themeIDFor(c appearanceConfig, system string) (string, bool) {
	mode := c.Theme
	if mode == "" || mode == "auto" {
		mode = os.Getenv("WINC_THEME")
		if mode != "light" && mode != "dark" {
			mode = system
		}
	}
	switch mode {
	case "light":
		id := c.LightTheme
		if id == "" {
			id = "winc-day"
		}
		return id, true
	case "dark":
		id := c.DarkTheme
		if id == "" {
			id = "winc-night"
		}
		return id, true
	default:
		return "", false
	}
}
func readAppearancePalette(root *os.Root, id string) (chromePalette, bool) {
	if b, ok := workspaceThemes[id]; ok {
		return paletteFromBase(b), true
	}
	if !validThemeID(id) {
		return chromePalette{}, false
	}
	path := filepath.Join("themes", id+".json")
	b, e := readThemeFile(root, path, maxAppearanceTheme)
	if e != nil {
		return chromePalette{}, false
	}
	var t appearanceTheme
	if json.Unmarshal(appearanceJSONC(b), &t) != nil {
		return chromePalette{}, false
	}
	dark := false
	if t.Dark != nil {
		dark = *t.Dark
	}
	base, ok := workspaceThemes[t.Base]
	if !ok {
		if dark {
			base = workspaceThemes["winc-night"]
		} else {
			base = workspaceThemes["winc-day"]
		}
	}
	values := []struct {
		dest *uint32
		src  string
	}{{&base.frame, t.Colors.Frame}, {&base.card, t.Colors.Card}, {&base.popup, t.Colors.Popup}, {&base.text, t.Colors.Text}, {&base.muted, t.Colors.Muted}, {&base.accent, t.Colors.Accent}, {&base.danger, t.Colors.Error}}
	for _, v := range values {
		if n, ok := appearanceColor(v.src); ok {
			*v.dest = n
		}
	}
	pal := paletteFromBase(base)
	if cf, ok := appearanceColor(t.Colors.AccentFill); ok {
		pal.active = chromeMix(pal.background, chromeRGB(cf), .17)
	}
	return pal, true
}

type appearanceFollower struct {
	root        string
	last        time.Time
	configStamp time.Time
	configSize  int64
	configValid bool
	config      appearanceConfig
	themeID     string
	themeStamp  time.Time
	themeSize   int64
	palette     chromePalette
	hasPalette  bool
	font        *chromeTypography
	fontKey     string
}

func (f *appearanceFollower) close() {
	if f.font != nil {
		f.font.close()
	}
	*f = appearanceFollower{}
}
func (f *appearanceFollower) refresh(force, wantPalette, wantFont bool) bool {
	now := time.Now()
	if !force && now.Sub(f.last) < 3*time.Second {
		return false
	}
	f.last = now
	if !wantPalette && !wantFont {
		if f.root != "" || f.font != nil || f.hasPalette {
			f.close()
			return true
		}
		return false
	}
	if f.root == "" {
		cwd, e1 := os.Getwd()
		exe, e2 := os.Executable()
		if e1 == nil && e2 == nil {
			f.root = installedConfigRoot(cwd, exe)
		}
		if f.root == "" {
			return false
		}
	}
	system := ""
	if wantPalette {
		system = systemAppearance()
	}
	return f.refreshRoot(force, wantPalette, wantFont, system)
}
func (f *appearanceFollower) refreshRoot(force, wantPalette, wantFont bool, system string) bool {
	changed := false
	if !secureCanonical(f.root) {
		f.close()
		return true
	}
	root, e := os.OpenRoot(f.root)
	if e != nil {
		f.configValid = false
		f.hasPalette = false
		if f.font != nil {
			f.font.close()
			f.font = nil
			f.fontKey = ""
		}
		return true
	}
	defer root.Close()
	info, e := root.Lstat("config.json")
	if e != nil || unsafeAppearanceFile(info) || !info.Mode().IsRegular() || info.Size() > maxAppearanceConfig {
		if f.configValid || f.hasPalette || f.font != nil {
			changed = true
		}
		f.configValid = false
		f.hasPalette = false
		if f.font != nil {
			f.font.close()
			f.font = nil
		}
		f.fontKey = ""
		return changed
	}
	if force || !f.configValid || !info.ModTime().Equal(f.configStamp) || info.Size() != f.configSize {
		b, e := readThemeFile(root, "config.json", maxAppearanceConfig)
		var c appearanceConfig
		valid := e == nil && json.Unmarshal(appearanceJSONC(b), &c) == nil
		if !valid || c != f.config {
			changed = true
		}
		f.configValid = valid
		f.config = c
		f.configStamp = info.ModTime()
		f.configSize = info.Size()
	}
	if !f.configValid {
		if f.hasPalette || f.font != nil {
			changed = true
		}
		f.hasPalette = false
		if f.font != nil {
			f.font.close()
			f.font = nil
		}
		f.fontKey = ""
		return changed
	}
	if wantPalette {
		id, ok := themeIDFor(f.config, system)
		var stamp time.Time
		var size int64
		if _, built := workspaceThemes[id]; ok && !built && validThemeID(id) {
			if td, e := root.Lstat("themes"); e == nil && td.IsDir() && !unsafeAppearanceFile(td) {
				if i, e := root.Lstat(filepath.Join("themes", id+".json")); e == nil && !unsafeAppearanceFile(i) {
					stamp, size = i.ModTime(), i.Size()
				}
			}
		}
		if force || id != f.themeID || !stamp.Equal(f.themeStamp) || size != f.themeSize || changed {
			p, valid := chromePalette{}, false
			if ok {
				p, valid = readAppearancePalette(root, id)
			}
			if p != f.palette || valid != f.hasPalette {
				changed = true
			}
			f.palette, f.hasPalette = p, valid
			f.themeID = id
			f.themeStamp = stamp
			f.themeSize = size
		}
	} else if f.hasPalette {
		f.hasPalette = false
		changed = true
	}
	if wantFont {
		ui := f.config.UI
		font := strings.TrimSpace(ui.Font)
		if len(font) > 512 {
			font = ""
		}
		size := ui.Size
		if size < 8 || size > 24 {
			size = 13
		}
		weight := int(ui.Weight)
		if weight < 100 || weight > 900 {
			weight = 400
		}
		key := font + "|" + strconv.FormatFloat(size, 'f', 2, 64) + "|" + strconv.Itoa(weight)
		if key != f.fontKey {
			if f.font != nil {
				f.font.close()
			}
			f.font = loadChromeTypography(font, size, weight)
			f.fontKey = key
			changed = true
		}
	} else if f.font != nil {
		f.font.close()
		f.font = nil
		f.fontKey = ""
		changed = true
	}
	return changed
}
func (s *Session) workspaceColors() chromePalette {
	if s.FollowPalette != nil {
		return *s.FollowPalette
	}
	return workspacePalette(s.WorkspaceTheme)
}

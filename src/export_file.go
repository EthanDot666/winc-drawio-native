package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func exportSuffix(id string) string {
	switch id {
	case "export:svg":
		return ".svg"
	case "export:editable-svg":
		return ".drawio.svg"
	case "export:png":
		return ".png"
	case "export:editable-png":
		return ".drawio.png"
	}
	return ""
}

// Single-page export is deliberately distinct from Save As. Clone first;
// preserve unknown XML on the chosen page and refuse unresolved references.
func (s *Session) currentPageModel() ([]byte, error) {
	original := s.data()
	d, e := loadDiagram(original)
	if e != nil {
		return nil, e
	}
	if len(d.Pages) == 1 {
		return original, nil
	}
	for i := len(d.Pages) - 1; i >= 0; i-- {
		if i != s.Page {
			if issue := d.pageRemovalIssue(i); issue != "" {
				return nil, errors.New("Cannot isolate current page: " + issue)
			}
			if !d.removePage(i) {
				return nil, errors.New("Cannot safely isolate current page")
			}
		}
	}
	if len(d.Pages) != 1 {
		return nil, errors.New("Cannot isolate current page")
	}
	if e := validateSourceGraph(d); e != nil {
		return nil, fmt.Errorf("Current page is not self-contained: %w", e)
	}
	return d.marshal()
}
func (s *Session) exportArtwork(id string) ([]byte, error) {
	suffix := exportSuffix(id)
	if suffix == "" {
		return nil, errors.New("Unknown export format")
	}
	var model []byte
	var e error
	switch id {
	case "export:editable-svg":
		model, e = s.currentPageModel()
	case "export:editable-png":
		model, e = s.Doc.marshal()
	}
	if e != nil {
		return nil, e
	}
	b, _, e := s.renderImage(suffix, model)
	if len(b) > maxFile {
		return nil, errors.New("Export exceeds file limit")
	}
	return b, e
}
func validExportName(name, suffix string) bool {
	if name == "" || len(name) > 240 || suffix == "" || !strings.HasSuffix(strings.ToLower(name), suffix) || len(name) <= len(suffix) || filepath.Base(name) != name || strings.ContainsAny(name, `<>:"/\|?*`) || strings.HasSuffix(name, ".") || strings.TrimSpace(name) != name {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return false
		}
	}
	stem := strings.ToUpper(strings.Split(name, ".")[0])
	if stem == "" || stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" || len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '0' && stem[3] <= '9' {
		return false
	}
	if suffix == ".svg" && strings.HasSuffix(strings.ToLower(name), ".drawio.svg") || suffix == ".png" && strings.HasSuffix(strings.ToLower(name), ".drawio.png") {
		return false
	}
	return true
}

// Stable Winc lacks ChooseSave; an explicit filename prompt authorizes one
// new sibling only. Stage a complete file, then atomically publish with a
// hard link (no overwrite, including races with existing names). Filesystems
// lacking hard links fail safely instead of replacing or partially writing.
func (s *Session) exportNewFile(id, name string) error {
	if !validExportName(name, exportSuffix(id)) {
		return errors.New("Enter a new filename with the required suffix, without directories")
	}
	if s.Path == "" || !filepath.IsAbs(s.Path) || s.Remote != nil {
		return errors.New("Export requires a known local source path")
	}
	parent, e := filepath.EvalSymlinks(filepath.Dir(s.Path))
	if e != nil {
		return e
	}
	dir, e := os.OpenRoot(parent)
	if e != nil {
		return e
	}
	defer dir.Close()
	source, e := dir.Lstat(filepath.Base(s.Path))
	if e != nil || !source.Mode().IsRegular() {
		return errors.New("Export source must be an existing local regular file (not symbolic link)")
	}
	if _, e = dir.Lstat(name); e == nil {
		return errors.New("Export destination already exists; choose a new name")
	} else if !os.IsNotExist(e) {
		return e
	}
	b, e := s.exportArtwork(id)
	if e != nil {
		return e
	}
	var nonce [16]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return e
	}
	tmp := ".native-diagrams-export-" + hex.EncodeToString(nonce[:])
	f, e := dir.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	own, e := f.Stat()
	if e != nil {
		f.Close()
		return e
	}
	defer func() {
		if info, err := dir.Lstat(tmp); err == nil && os.SameFile(own, info) {
			_ = dir.Remove(tmp)
		}
	}()
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return e
	}
	info, e := dir.Lstat(tmp)
	if e != nil || !os.SameFile(own, info) || !info.Mode().IsRegular() {
		return errors.New("Export temporary file changed; publication aborted")
	}
	if e = dir.Link(tmp, name); e != nil {
		return fmt.Errorf("Cannot publish new export without overwrite (filesystem must support hard links): %w", e)
	}
	return nil
}

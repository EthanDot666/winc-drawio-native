package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
)

const sourcePromptCap = 16 << 10

// The stable Winc input dialog is not a multiline source editor. Never
// silently compact, truncate or normalize a large/formatted document. For
// those files use the documented ordinary .xml copy + close/reopen workflow.
func (s *Session) askSourceXML() {
	b := s.data()
	if len(b) == 0 || len(b) > sourcePromptCap || bytes.ContainsAny(b, "\r\n") {
		s.Message = s.tr("Formatted/large XML: Save As a copy ending .xml, close diagram, edit as ordinary text, then reopen .drawio.", "格式化或大型 XML：另存普通 .xml 副本，关闭图纸、按普通文本编辑，再以 .drawio 打开。")
		return
	}
	s.Ask = &Ask{Kind: "sourceXML", Value: string(b), Page: s.Page, Rev: s.Version}
}

func sourceLocked(d *Diagram) bool {
	if d.Root.get("locked") == "1" || d.Root.get("locked") == "true" {
		return true
	}
	for _, page := range d.Pages {
		for _, locked := range indexGraph(page).locked {
			if locked {
				return true
			}
		}
	}
	return false
}

// Strict structure validation for explicitly supplied source/reload, not a
// claim that every custom stencil or style is renderable. No external loads.
func validateUniqueAttrs(n *Node) bool {
	if n.Kind != 0 {
		return true
	}
	attrs := map[xml.Name]bool{}
	for _, attr := range n.Attr {
		if attrs[attr.Name] {
			return false
		}
		attrs[attr.Name] = true
	}
	for _, child := range n.Kids {
		if !validateUniqueAttrs(child) {
			return false
		}
	}
	return true
}
func validateSourceGraph(d *Diagram) error {
	if !validateUniqueAttrs(d.Root) {
		return errors.New("duplicate XML attribute")
	}
	pages := map[string]bool{}
	for _, p := range d.Pages {
		if p.Compressed && !validateUniqueAttrs(p.Model) {
			return errors.New("duplicate XML attribute in compressed page")
		}
		if p.Outer != nil {
			id := p.Outer.get("id")
			if id != "" && pages[id] {
				return fmt.Errorf("duplicate page ID %q", id)
			}
			pages[id] = true
		}
		ids := map[string]*Cell{}
		root := ""
		for _, c := range allCells(p) {
			if c.ID == "" || ids[c.ID] != nil {
				return errors.New("missing or duplicate cell ID")
			}
			ids[c.ID] = c
			if c.Parent == "" {
				if root != "" || c.Edge || c.Vertex {
					return errors.New("invalid graph root")
				}
				root = c.ID
			}
		}
		if root == "" {
			return errors.New("missing graph root")
		}
		for _, c := range ids {
			for _, ref := range []string{c.Parent, c.Source, c.Target} {
				if ref != "" && ids[ref] == nil {
					return errors.New("unknown parent or endpoint ID")
				}
			}
			for cur, n := c, 0; cur.ID != root; n++ {
				if n > 128 || ids[cur.Parent] == nil {
					return errors.New("cyclic or excessive parent ancestry")
				}
				cur = ids[cur.Parent]
			}
		}
	}
	return nil
}

func explicitSource(data []byte) (*Diagram, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("empty source; current model unchanged")
	}
	d, e := loadDiagram(data)
	if e != nil {
		return nil, e
	}
	if e = validateSourceGraph(d); e != nil {
		return nil, e
	}
	return d, nil
}

func (s *Session) applySourceXML(original, value string) bool {
	if value == original {
		return true
	}
	if s.ReadOnly || sourceLocked(s.Doc) {
		s.Message = "Source XML editing is disabled for diagrams with locked cells; current model unchanged"
		return false
	}
	if string(s.data()) != original || len(value) > sourcePromptCap || strings.ContainsAny(value, "\r\n") {
		s.Message = "Stale or oversized/formatted XML; current model unchanged"
		return false
	}
	d, e := explicitSource([]byte(value))
	if e != nil {
		s.Message = "Invalid XML; current model unchanged: " + e.Error()
		return false
	}
	if s.singleSVG() && len(d.Pages) != len(s.Doc.Pages) {
		s.Message = s.tr("SVG page count cannot be changed via XML; use confirmed page deletion or Save As .drawio", "SVG 不允许通过 XML 修改页数；请确认删除页面或另存为 .drawio")
		return false
	}
	if _, e = d.marshal(); e != nil {
		s.Message = "Invalid XML; current model unchanged: " + e.Error()
		return false
	}
	if sourceLocked(d) {
		s.Message = "Lock changes through the source dialog are not supported; current model unchanged"
		return false
	}
	s.change(func() {
		s.Doc = d
		s.selectPage(min(s.Page, len(d.Pages)-1))
		s.Clipboard = nil
		s.ClipboardPasteCount = 0
		s.ClipboardWasCut = false
	})
	return true
}

func (s *Session) reloadSource(data []byte) error {
	raw, e := extractModel(data)
	if e != nil {
		return e
	}
	d, e := explicitSource(raw)
	if e != nil {
		return e
	}
	return s.installDoc(d)
}

package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

func rootCellID(p *Page) string {
	for _, n := range p.Model.child("root").Kids {
		if n.Kind == 0 && n.Name.Local == "mxCell" && n.get("vertex") != "1" && n.get("edge") != "1" && n.get("parent") == "" && n.get("id") != "" {
			return n.get("id")
		}
	}
	return ""
}

func (d *Diagram) updatePageCount() {
	if !d.Bare && (len(d.Pages) > 1 || d.Root.get("pages") != "") {
		d.Root.set("pages", strconv.Itoa(len(d.Pages)))
	}
}
func (d *Diagram) wrapBare() {
	if !d.Bare {
		return
	}
	old := d.Root
	d.Root = elem("mxfile", map[string]string{"compressed": "false"})
	o := elem("diagram", map[string]string{"id": "page-1", "name": "Page-1"})
	o.Kids = []*Node{old}
	d.Root.Kids = []*Node{o}
	d.Pages[0].Outer = o
	d.Bare = false
}
func (d *Diagram) nextPageID() string {
	used := map[string]bool{}
	for _, p := range d.Pages {
		if p.Outer != nil {
			used[p.Outer.get("id")] = true
		}
	}
	for {
		var nonce [12]byte
		// Random page identifiers avoid accidental reuse after removal/undo,
		// even when unknown external documents retain an old page link.
		if _, e := rand.Read(nonce[:]); e != nil {
			continue
		}
		id := "dot-page-" + hex.EncodeToString(nonce[:])
		if !used[id] {
			return id
		}
	}
}

func (d *Diagram) duplicatePage(i int) error {
	if i < 0 || i >= len(d.Pages) || len(d.Pages) >= 200 {
		return errors.New("page limit reached")
	}
	src := d.Pages[i]
	total := len(src.Model.bytes())
	for _, p := range d.Pages {
		total += len(p.Model.bytes())
		if total > maxFile {
			return errors.New("duplicated page exceeds expanded size limit")
		}
	}
	pageID := d.nextPageID()
	used := map[string]bool{}
	for _, p := range d.Pages {
		for _, c := range allCells(p) {
			used[c.ID] = true
			used[c.Node.get("id")] = true
		}
	}
	outer := cloneNode(src.Outer)
	var model *Node
	if outer == nil {
		model = cloneNode(src.Model)
		outer = elem("diagram", nil)
		outer.Kids = []*Node{model}
	} else if src.Compressed {
		model = cloneNode(src.Model)
	} else {
		model = outer.child("mxGraphModel")
	}
	if model == nil {
		return errors.New("invalid page")
	}
	copyPage := &Page{Outer: outer, Model: model, Compressed: src.Compressed, Original: src.Original, ModelBefore: append([]byte(nil), src.ModelBefore...)}
	cs := allCells(copyPage)
	mapping := map[string]string{}
	n := 0
	for _, c := range cs {
		if c.ID == "" || mapping[c.ID] != "" {
			return errors.New("missing or ambiguous cell ID; cannot safely duplicate")
		}
		var id string
		for {
			n++
			id = fmt.Sprintf("%s-cell-%d", pageID, n)
			if !used[id] {
				break
			}
		}
		mapping[c.ID] = id
		used[id] = true
		if inner := c.Node.get("id"); inner != "" && inner != c.ID {
			if mapping[inner] != "" {
				return errors.New("ambiguous wrapped cell ID")
			}
			mapping[inner] = id
		}
	}
	for _, c := range cs {
		for _, key := range []string{"id", "parent", "source", "target"} {
			if val := mapping[c.Node.get(key)]; val != "" {
				c.Node.set(key, val)
			}
		}
		if c.Outer != c.Node {
			if val := mapping[c.Outer.get("id")]; val != "" {
				c.Outer.set("id", val)
			}
		}
		// Ports are cell references in the style map. All unrelated styles,
		// unknown attributes, labels, and cross-page links stay verbatim.
		parts := strings.Split(c.Node.get("style"), ";")
		for j, part := range parts {
			k, v, ok := strings.Cut(part, "=")
			if ok && (k == "sourcePort" || k == "targetPort") && mapping[v] != "" {
				parts[j] = k + "=" + mapping[v]
			}
		}
		if c.Node.get("style") != "" {
			c.Node.set("style", strings.Join(parts, ";"))
		}
	}
	name := "Copy of " + src.label(i)
	found := map[string]bool{}
	for j, p := range d.Pages {
		found[p.label(j)] = true
	}
	if found[name] {
		base := name
		for n := 2; ; n++ {
			name = fmt.Sprintf("%s (%d)", base, n)
			if !found[name] {
				break
			}
		}
	}
	outer.set("id", pageID)
	outer.set("name", name)
	// Validate the actual serialized copy before inserting it in the original.
	// For compressed pages marshal updates only the clone's compressed payload.
	testRoot := elem("mxfile", nil)
	testRoot.Kids = []*Node{outer}
	test := Diagram{Root: testRoot, Pages: []*Page{copyPage}}
	copyBytes, e := test.marshal()
	if e != nil {
		return e
	}
	if copyPage.Compressed {
		var b strings.Builder
		for _, n := range outer.Kids {
			if n.Kind == 't' {
				b.WriteString(n.Text)
			}
		}
		copyPage.Original = strings.TrimSpace(b.String())
		copyPage.ModelBefore = copyPage.Model.bytes()
	}
	original, e := d.marshal()
	if e != nil {
		return e
	}
	if len(original)+len(copyBytes)+128 > maxFile {
		return errors.New("duplicated page exceeds file size limit")
	}
	d.wrapBare()
	src = d.Pages[i]
	// Insert after source while leaving comments/unknown siblings untouched.
	for j, k := range d.Root.Kids {
		if k == src.Outer {
			d.Root.Kids = append(d.Root.Kids, nil)
			copy(d.Root.Kids[j+2:], d.Root.Kids[j+1:])
			d.Root.Kids[j+1] = outer
			break
		}
	}
	d.Pages = append(d.Pages, nil)
	copy(d.Pages[i+2:], d.Pages[i+1:])
	d.Pages[i+1] = copyPage
	d.updatePageCount()
	return nil
}
func (d *Diagram) movePage(from, to int) bool {
	if d.Bare || from < 0 || to < 0 || from >= len(d.Pages) || to >= len(d.Pages) || from == to {
		return false
	}
	p := d.Pages[from]
	if from < to {
		copy(d.Pages[from:to], d.Pages[from+1:to+1])
	} else {
		copy(d.Pages[to+1:from+1], d.Pages[to:from])
	}
	d.Pages[to] = p
	j := 0
	for i, n := range d.Root.Kids {
		if n.Kind == 0 && n.Name.Local == "diagram" {
			d.Root.Kids[i] = d.Pages[j].Outer
			j++
		}
	}
	return true
}
func linkedToPage(n *Node, id string) bool {
	if n == nil || id == "" {
		return false
	}
	check := func(v string) bool {
		if x, e := url.PathUnescape(v); e == nil {
			v = x
		}
		return strings.Contains(v, "data:page/id,"+id)
	}
	if check(n.Text) {
		return true
	}
	for _, a := range n.Attr {
		if check(a.Value) {
			return true
		}
		k := strings.ToLower(a.Name.Local)
		if a.Value == id && (k == "pageid" || k == "targetpage" || k == "sourcepage" || k == "diagramid") {
			return true
		}
	}
	for _, ch := range n.Kids {
		if linkedToPage(ch, id) {
			return true
		}
	}
	return false
}
func (d *Diagram) pageRemovalIssue(i int) string {
	if d.Bare || i < 0 || i >= len(d.Pages) || len(d.Pages) <= 1 {
		return "Cannot remove the only page"
	}
	id := d.Pages[i].Outer.get("id")
	for j, p := range d.Pages {
		if i != j {
			if id != "" && p.Outer.get("id") == id {
				return "Ambiguous page ID; removal blocked"
			}
			if linkedToPage(p.Model, id) || linkedToPage(p.Outer, id) {
				return "Page linked from another page; remove links first"
			}
		}
	}
	if linkedToPage(&Node{Attr: d.Root.Attr, Text: d.Root.Text}, id) {
		return "Page referenced by document metadata; removal blocked"
	}
	for _, n := range d.Root.Kids {
		if n.Name.Local != "diagram" && linkedToPage(n, id) {
			return "Page referenced by document metadata; removal blocked"
		}
	}
	return ""
}
func (d *Diagram) removePage(i int) bool {
	if d.pageRemovalIssue(i) != "" {
		return false
	}
	p := d.Pages[i]
	for j, k := range d.Root.Kids {
		if k == p.Outer {
			d.Root.Kids = append(d.Root.Kids[:j], d.Root.Kids[j+1:]...)
			break
		}
	}
	d.Pages = append(d.Pages[:i], d.Pages[i+1:]...)
	d.updatePageCount()
	return true
}
func (s *Session) selectPage(i int) {
	s.Page = max(0, min(i, len(s.Doc.Pages)-1))
	s.syncPageGrid()
	s.Layer = ""
	s.LayerScroll = 0
	s.Selected = map[string]bool{}
	s.LinkFrom = ""
	s.HoverCell = ""
	s.fit()
}
func (s *Session) pageManagement(id string) bool {
	switch id {
	case "pageManage":
		if s.PropertyTab == "pages" {
			s.PropertyTab = "style"
		} else {
			s.PropertyTab = "pages"
			s.HideFormat = false
		}
		return true
	case "pageDuplicate":
		if s.singleSVG() {
			s.Message = s.tr("SVG allows only one page; use .drawio for multiple pages", "SVG 仅支持一页；多页请另存为 .drawio")
			return true
		}
		s.change(func() {
			if e := s.Doc.duplicatePage(s.Page); e != nil {
				s.Message = e.Error()
				return
			}
			s.selectPage(s.Page + 1)
		})
		return true
	case "pageEarlier", "pageLater":
		s.change(func() {
			to := s.Page - 1
			if id == "pageLater" {
				to = s.Page + 1
			}
			if s.Doc.movePage(s.Page, to) {
				s.Page = to
				s.syncPageGrid()
			}
		})
		return true
	case "pageDelete":
		if s.ReadOnly {
			return true
		}
		if reason := s.Doc.pageRemovalIssue(s.Page); reason != "" {
			s.Message = reason
			return true
		}
		s.Ask = &Ask{Kind: "pageDelete", Value: "", Page: s.Page, Rev: s.Version}
		return true
	case "pageGoto":
		s.Ask = &Ask{Kind: "pageGoto", Value: strconv.Itoa(s.Page + 1), Page: s.Page, Rev: s.Version}
		return true
	}
	return false
}

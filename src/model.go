package main

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
)

const maxFile = 16 << 20
const maxHistory = 32 << 20

type Node struct {
	Name xml.Name
	Attr []xml.Attr
	Kids []*Node
	Text string
	Kind byte
}

func parseXML(b []byte) (*Node, error) {
	if len(b) > maxFile {
		return nil, errors.New("file exceeds 16 MiB safety limit")
	}
	d := xml.NewDecoder(bytes.NewReader(b))
	var stack []*Node
	var root *Node
	count := 0
	for {
		t, e := d.RawToken()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		appendNode := func(n *Node) {
			if len(stack) > 0 {
				p := stack[len(stack)-1]
				p.Kids = append(p.Kids, n)
			}
		}
		switch x := t.(type) {
		case xml.StartElement:
			count++
			if count > 200000 || len(stack) > 128 {
				return nil, errors.New("XML complexity limit")
			}
			n := &Node{Name: x.Name, Attr: append([]xml.Attr(nil), x.Attr...)}
			if len(stack) == 0 {
				if root != nil {
					return nil, errors.New("multiple roots")
				}
				root = n
			} else {
				appendNode(n)
			}
			stack = append(stack, n)
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1].Name != x.Name {
				return nil, errors.New("unbalanced XML")
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) == 0 && strings.TrimSpace(string(x)) != "" {
				return nil, errors.New("text outside root")
			}
			appendNode(&Node{Kind: 't', Text: string(x)})
		case xml.Comment:
			appendNode(&Node{Kind: 'c', Text: string(x)})
		case xml.Directive:
			return nil, errors.New("DTD/directives forbidden")
		case xml.ProcInst:
			if x.Target != "xml" {
				return nil, errors.New("processing instructions unsupported")
			}
		}
	}
	if root == nil || len(stack) != 0 {
		return nil, errors.New("incomplete XML")
	}
	return root, nil
}
func name(n xml.Name) string {
	if n.Space != "" {
		return n.Space + ":" + n.Local
	}
	return n.Local
}
func (n *Node) write(b *bytes.Buffer) {
	switch n.Kind {
	case 't':
		xml.EscapeText(b, []byte(n.Text))
		return
	case 'c':
		b.WriteString("<!--" + n.Text + "-->")
		return
	}
	b.WriteByte('<')
	b.WriteString(name(n.Name))
	for _, a := range n.Attr {
		b.WriteByte(' ')
		b.WriteString(name(a.Name))
		b.WriteString("=\"")
		xml.EscapeText(b, []byte(a.Value))
		b.WriteByte('"')
	}
	if len(n.Kids) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteByte('>')
	for _, k := range n.Kids {
		k.write(b)
	}
	b.WriteString("</" + name(n.Name) + ">")
}
func (n *Node) bytes() []byte { var b bytes.Buffer; n.write(&b); return b.Bytes() }
func (n *Node) get(k string) string {
	for _, a := range n.Attr {
		if a.Name.Space == "" && a.Name.Local == k {
			return a.Value
		}
	}
	return ""
}
func (n *Node) set(k, v string) {
	for i, a := range n.Attr {
		if a.Name.Space == "" && a.Name.Local == k {
			n.Attr[i].Value = v
			return
		}
	}
	n.Attr = append(n.Attr, xml.Attr{Name: xml.Name{Local: k}, Value: v})
}
func (n *Node) child(k string) *Node {
	for _, c := range n.Kids {
		if c.Kind == 0 && c.Name.Local == k {
			return c
		}
	}
	return nil
}
func elem(k string, attrs map[string]string) *Node {
	n := &Node{Name: xml.Name{Local: k}}
	for _, key := range sortedKeys(attrs) {
		n.set(key, attrs[key])
	}
	return n
}
func textNode(s string) *Node { return &Node{Kind: 't', Text: s} }
func cloneNode(n *Node) *Node {
	if n == nil {
		return nil
	}
	c := &Node{Name: n.Name, Attr: append([]xml.Attr(nil), n.Attr...), Text: n.Text, Kind: n.Kind}
	for _, k := range n.Kids {
		c.Kids = append(c.Kids, cloneNode(k))
	}
	return c
}
func sortedKeys(m map[string]string) []string {
	a := make([]string, 0, len(m))
	for k := range m {
		a = append(a, k)
	}
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
	return a
}
func num(s string, def float64) float64 {
	if s == "" {
		return def
	}
	f, e := strconv.ParseFloat(s, 64)
	if e != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > 1e7 {
		return def
	}
	return f
}
func fmtNum(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) }

type Page struct {
	Outer, Model *Node
	Compressed   bool
	Original     string
	ModelBefore  []byte
	IDCounter    uint64
}
type Diagram struct {
	Root  *Node
	Pages []*Page
	Bare  bool
}

func emptyModel() *Node {
	m := elem("mxGraphModel", map[string]string{"grid": "1", "gridSize": "10", "page": "1", "pageWidth": "827", "pageHeight": "1169"})
	r := elem("root", nil)
	r.Kids = []*Node{elem("mxCell", map[string]string{"id": "0"}), elem("mxCell", map[string]string{"id": "1", "parent": "0"})}
	m.Kids = []*Node{r}
	return m
}
func emptyDoc() *Diagram {
	r := elem("mxfile", map[string]string{"host": "dot.drawio-native", "compressed": "false"})
	p := elem("diagram", map[string]string{"id": "page-1", "name": "Page-1"})
	m := emptyModel()
	p.Kids = []*Node{m}
	r.Kids = []*Node{p}
	return &Diagram{Root: r, Pages: []*Page{{Outer: p, Model: m}}}
}
func decodeCompressed(s string) (*Node, error) {
	enc := strings.TrimSpace(s)
	data, e := base64.StdEncoding.DecodeString(enc)
	if e != nil {
		data, e = base64.RawStdEncoding.DecodeString(enc)
	}
	if e != nil {
		return nil, e
	}
	r := flate.NewReader(bytes.NewReader(data))
	defer r.Close()
	content, e := io.ReadAll(io.LimitReader(r, maxFile+1))
	if e != nil || len(content) > maxFile {
		return nil, errors.New("compressed page too large or invalid")
	}
	decoded, e := url.PathUnescape(string(content))
	if e != nil {
		return nil, e
	}
	return parseXML([]byte(decoded))
}
func encodeCompressed(b []byte) (string, error) {
	var buf bytes.Buffer
	w, _ := flate.NewWriter(&buf, flate.DefaultCompression)
	_, e := w.Write([]byte(url.PathEscape(string(b))))
	if e == nil {
		e = w.Close()
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), e
}
func loadDiagram(data []byte) (*Diagram, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return emptyDoc(), nil
	}
	root, e := parseXML(data)
	if e != nil {
		return nil, e
	}
	if root.Name.Local == "mxGraphModel" {
		if root.child("root") == nil {
			return nil, errors.New("missing graph root")
		}
		return &Diagram{Root: root, Bare: true, Pages: []*Page{{Model: root}}}, nil
	}
	if root.Name.Local != "mxfile" {
		return nil, errors.New("not an mxfile or mxGraphModel")
	}
	d := &Diagram{Root: root}
	total := 0
	for _, outer := range root.Kids {
		if outer.Name.Local != "diagram" || outer.Kind != 0 {
			continue
		}
		p := &Page{Outer: outer, Model: outer.child("mxGraphModel")}
		if p.Model == nil {
			var b strings.Builder
			for _, child := range outer.Kids {
				if child.Kind == 't' {
					b.WriteString(child.Text)
				}
			}
			s := strings.TrimSpace(b.String())
			if s == "" {
				return nil, errors.New("empty diagram page")
			}
			p.Model, e = decodeCompressed(s)
			if e != nil {
				return nil, fmt.Errorf("page %s: %w", outer.get("name"), e)
			}
			p.Compressed = true
			p.Original = s
			p.ModelBefore = p.Model.bytes()
		}
		if p.Model.Name.Local != "mxGraphModel" || p.Model.child("root") == nil {
			return nil, errors.New("invalid diagram page model")
		}
		total += len(p.Model.bytes())
		if total > maxFile {
			return nil, errors.New("expanded diagram exceeds safety limit")
		}
		d.Pages = append(d.Pages, p)
		if len(d.Pages) > 200 {
			return nil, errors.New("too many pages")
		}
	}
	if len(d.Pages) == 0 {
		return nil, errors.New("no diagram pages")
	}
	return d, nil
}
func (d *Diagram) marshal() ([]byte, error) {
	if d.Bare {
		return d.Root.bytes(), nil
	}
	for _, p := range d.Pages {
		if p.Compressed {
			current := p.Model.bytes()
			s := p.Original
			if !bytes.Equal(current, p.ModelBefore) {
				var e error
				s, e = encodeCompressed(current)
				if e != nil {
					return nil, e
				}
			}
			replaced := false
			var kids []*Node
			for _, k := range p.Outer.Kids {
				if k.Kind == 't' {
					if !replaced {
						kids = append(kids, textNode(s))
						replaced = true
					}
				} else {
					kids = append(kids, k)
				}
			}
			if !replaced {
				kids = append(kids, textNode(s))
			}
			p.Outer.Kids = kids
		}
	}
	b := d.Root.bytes()
	if len(b) > maxFile {
		return nil, errors.New("diagram exceeds safety limit")
	}
	return b, nil
}
func (d *Diagram) addPage() {
	d.wrapBare()
	id := d.nextPageID()
	used := map[string]bool{}
	for i, p := range d.Pages {
		used[p.label(i)] = true
	}
	n := len(d.Pages) + 1
	name := fmt.Sprintf("Page-%d", n)
	for used[name] {
		n++
		name = fmt.Sprintf("Page-%d", n)
	}
	o := elem("diagram", map[string]string{"id": id, "name": name})
	m := emptyModel()
	o.Kids = []*Node{m}
	d.Root.Kids = append(d.Root.Kids, o)
	d.Pages = append(d.Pages, &Page{Outer: o, Model: m})
	d.updatePageCount()
}

func (p *Page) label(i int) string {
	if p.Outer != nil && p.Outer.get("name") != "" {
		return p.Outer.get("name")
	}
	return fmt.Sprintf("Page-%d", i+1)
}

type Rect struct{ X, Y, W, H float64 }

func (r Rect) contains(x, y float64) bool {
	return x >= r.X && y >= r.Y && x <= r.X+r.W && y <= r.Y+r.H
}

type Pt struct{ X, Y float64 }
type Cell struct {
	Outer, Node, G                           *Node
	ID, Parent, Source, Target, Value, Style string
	Rect                                     Rect
	Vertex, Edge, Relative, Layer            bool
}

func allCells(p *Page) []*Cell {
	r := p.Model.child("root")
	rootID := rootCellID(p)
	out := []*Cell{}
	for _, outer := range r.Kids {
		if outer.Kind != 0 {
			continue
		}
		n := outer
		if n.Name.Local != "mxCell" {
			n = outer.child("mxCell")
		}
		if n == nil {
			continue
		}
		c := &Cell{Outer: outer, Node: n, ID: n.get("id"), Parent: n.get("parent"), Source: n.get("source"), Target: n.get("target"), Value: n.get("value"), Style: n.get("style"), Vertex: n.get("vertex") == "1", Edge: n.get("edge") == "1"}
		if outer != n {
			if outer.get("id") != "" {
				c.ID = outer.get("id")
			}
			if outer.get("label") != "" {
				c.Value = outer.get("label")
			}
		}
		c.Layer = rootID != "" && !c.Vertex && !c.Edge && c.Parent == rootID && c.ID != ""
		c.G = n.child("mxGeometry")
		if c.G != nil {
			c.Rect = Rect{num(c.G.get("x"), 0), num(c.G.get("y"), 0), num(c.G.get("width"), 0), num(c.G.get("height"), 0)}
			c.Relative = c.G.get("relative") == "1"
		}
		out = append(out, c)
	}
	return out
}
func cells(p *Page) []*Cell {
	cs := allCells(p)
	out := cs[:0]
	for _, c := range cs {
		if c.Vertex || c.Edge {
			out = append(out, c)
		}
	}
	return out
}
func cellMap(p *Page) map[string]*Cell {
	m := map[string]*Cell{}
	for _, c := range cells(p) {
		m[c.ID] = c
	}
	return m
}
func absRect(c *Cell, m map[string]*Cell) Rect {
	r := c.Rect
	seen := map[string]bool{c.ID: true}
	for parent := m[c.Parent]; parent != nil && !seen[parent.ID]; parent = m[parent.Parent] {
		seen[parent.ID] = true
		if c.Relative && parent.ID == c.Parent {
			r.X *= parent.Rect.W
			r.Y *= parent.Rect.H
		}
		r.X += parent.Rect.X
		r.Y += parent.Rect.Y
	}
	return r
}
func (c *Cell) label(s string) {
	if c.Outer != c.Node {
		c.Outer.set("label", s)
	} else {
		c.Node.set("value", s)
	}
}
func (c *Cell) move(dx, dy float64) {
	if c.G == nil || c.Relative || !c.Vertex {
		return
	}
	c.setPosition("x", c.Rect.X+dx)
	c.setPosition("y", c.Rect.Y+dy)
}
func (c *Cell) resize(w, h float64) {
	if c.G == nil || !c.Vertex || c.Relative {
		return
	}
	c.G.set("width", fmtNum(math.Max(12, w)))
	c.G.set("height", fmtNum(math.Max(12, h)))
}
func (p *Page) id() string {
	// IDs are only allocated here; loaded and undo/redo pages start at zero
	// and scan once. Avoid thousands of candidate strings and map entries on
	// every insertion into a large drawing.
	if p.IDCounter == 0 {
		p.IDCounter = 1
		inspect := func(id string) {
			if v, ok := strings.CutPrefix(id, "dot-"); ok {
				if n, e := strconv.ParseUint(v, 10, 64); e == nil && n > p.IDCounter {
					p.IDCounter = n
				}
			}
		}
		for _, outer := range p.Model.child("root").Kids {
			if outer.Kind != 0 {
				continue
			}
			inspect(outer.get("id"))
			if n := outer.child("mxCell"); n != nil {
				inspect(n.get("id"))
			}
		}
	}
	if p.IDCounter == ^uint64(0) {
		// An imported document can contain a maximal numeric ID. Rare
		// fallback scans actual string IDs and finds an unused low ID.
		used := map[string]bool{}
		for _, outer := range p.Model.child("root").Kids {
			if outer.Kind != 0 {
				continue
			}
			used[outer.get("id")] = true
			if n := outer.child("mxCell"); n != nil {
				used[n.get("id")] = true
			}
		}
		for i := uint64(2); ; i++ {
			id := "dot-" + strconv.FormatUint(i, 10)
			if !used[id] {
				return id
			}
		}
	}
	p.IDCounter++
	return "dot-" + strconv.FormatUint(p.IDCounter, 10)
}
func (p *Page) layer() string {
	root := rootCellID(p)
	if root == "" {
		return ""
	}
	for _, outer := range p.Model.child("root").Kids {
		if outer.Kind != 0 {
			continue
		}
		c := outer
		if c.Name.Local != "mxCell" {
			c = outer.child("mxCell")
		}
		if c == nil || c.get("parent") != root || c.get("vertex") == "1" || c.get("edge") == "1" {
			continue
		}
		id := c.get("id")
		if c != outer && outer.get("id") != "" {
			id = outer.get("id")
		}
		if id != "" {
			return id
		}
	}
	return ""
}

func (p *Page) addVertex(shape, label string, r Rect) string {
	layer := p.layer()
	if layer == "" {
		return ""
	}
	id := p.id()
	style := "whiteSpace=wrap;html=0;fillColor=#ffffff;strokeColor=#000000;"
	switch shape {
	case "ellipse":
		style += "ellipse;"
	case "diamond":
		style += "rhombus;"
	case "round":
		style += "rounded=1;"
	case "text":
		style = "text;html=0;strokeColor=none;fillColor=none;whiteSpace=wrap;"
	case "note":
		style += "shape=note;"
	case "triangle":
		style += "triangle;"
	case "hexagon":
		style += "hexagon;"
	}
	if isLibraryShape(shape) {
		style = "fillColor=#ffffff;strokeColor=#000000;" + shapeStyle(shape)
	} else {
		style += shapeStyle(shape)
	}
	if shape == "actor" && label == "" {
		label = "Actor"
	}
	n := elem("mxCell", map[string]string{"id": id, "parent": layer, "vertex": "1", "style": style, "value": label})
	g := elem("mxGeometry", map[string]string{"as": "geometry", "x": fmtNum(r.X), "y": fmtNum(r.Y), "width": fmtNum(r.W), "height": fmtNum(r.H)})
	n.Kids = []*Node{g}
	root := p.Model.child("root")
	root.Kids = append(root.Kids, n)
	return id
}
func (p *Page) addEdge(s, t string) string {
	if s == t || s == "" || t == "" {
		return ""
	}
	m := cellMap(p)
	if m[s] == nil || m[t] == nil || !m[s].Vertex || !m[t].Vertex {
		return ""
	}
	layer := p.layer()
	if layer == "" {
		return ""
	}
	id := p.id()
	n := elem("mxCell", map[string]string{"id": id, "parent": layer, "edge": "1", "source": s, "target": t, "style": "edgeStyle=orthogonalEdgeStyle;rounded=0;endArrow=block;html=0;", "value": ""})
	n.Kids = []*Node{elem("mxGeometry", map[string]string{"as": "geometry", "relative": "1"})}
	r := p.Model.child("root")
	r.Kids = append(r.Kids, n)
	return id
}
func (p *Page) remove(sel map[string]bool) {
	all := map[string]bool{}
	for k, v := range sel {
		all[k] = v
	}
	cs := cells(p)
	for changed := true; changed; {
		changed = false
		for _, c := range cs {
			if !all[c.ID] && (all[c.Parent] || all[c.Source] || all[c.Target]) {
				all[c.ID] = true
				changed = true
			}
		}
	}
	remove := map[*Node]bool{}
	for _, c := range cs {
		if all[c.ID] {
			remove[c.Outer] = true
		}
	}
	r := p.Model.child("root")
	var keep []*Node
	for _, n := range r.Kids {
		if !remove[n] {
			keep = append(keep, n)
		}
	}
	r.Kids = keep
}
func updateStyle(c *Cell, key, val string) {
	a := strings.Split(c.Node.get("style"), ";")
	for i, x := range a {
		if strings.HasPrefix(x, key+"=") {
			a[i] = key + "=" + val
			c.Node.set("style", strings.Join(a, ";"))
			return
		}
	}
	c.Node.set("style", strings.TrimSuffix(c.Node.get("style"), ";")+";"+key+"="+val+";")
}
func styleMap(s string) map[string]string {
	m := map[string]string{}
	for s != "" {
		v, rest, _ := strings.Cut(s, ";")
		s = rest
		a, b, ok := strings.Cut(v, "=")
		if ok {
			m[a] = b
		} else if a != "" {
			m[a] = "1"
		}
	}
	return m
}

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxScratchEntries    = 32
	maxScratchCells      = 100
	maxScratchBytes      = 1 << 20
	maxScratchEntryBytes = 128 << 10
	scratchDirectory     = "dot.drawio-native-data"
	scratchFilename      = "scratchpad.json"
	scratchLock          = "scratchpad.lock"
)

type scratchEntry struct {
	Name    string   `json:"name"`
	Cells   []string `json:"cells"`
	Preview string   `json:"-"`
}
type scratchDisk struct {
	Version int            `json:"version"`
	Entries []scratchEntry `json:"entries"`
}
type scratchStore struct {
	Entries    []scratchEntry
	Persistent bool
	dataRoot   string
	loaded     bool
	// Cache the exact file bytes for optimistic concurrency validation.
	fileBytes []byte
}

func newScratchStore() *scratchStore {
	cwd, e1 := os.Getwd()
	exe, e2 := os.Executable()
	if e1 != nil || e2 != nil {
		return &scratchStore{}
	}
	return scratchAtRoot(installedConfigRoot(cwd, exe))
}
func scratchAtRoot(root string) *scratchStore {
	return &scratchStore{Persistent: root != "", dataRoot: root}
}
func scratchName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 80 {
		return "", errors.New("scratchpad name must contain 1–80 characters")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", errors.New("scratchpad name contains control characters")
		}
	}
	return name, nil
}
func scratchNodeFields(n *Node, tag string, fields string) bool {
	if n == nil || n.Kind != 0 || n.Name.Local != tag || n.Name.Space != "" {
		return false
	}
	seen := map[string]bool{}
	for _, a := range n.Attr {
		if a.Name.Space != "" || seen[a.Name.Local] || !strings.Contains(" "+fields+" ", " "+a.Name.Local+" ") {
			return false
		}
		seen[a.Name.Local] = true
	}
	return true
}
func scratchNumber(n *Node, k string, needed bool) bool {
	x := n.get(k)
	return x == "" && !needed || finiteCoord(x)
}
func scratchPoint(n *Node) bool {
	return scratchNodeFields(n, "mxPoint", "as x y") && len(n.Kids) == 0 && scratchNumber(n, "x", true) && scratchNumber(n, "y", true)
}
func scratchStyle(style string, edge bool) bool {
	// Only known, inert, locally rendered style keys. The XML remains unchanged;
	// unsupported custom attributes/resources/links are not stashed.
	const keys = "shapeInside darkOpacity darkOpacity2 outlineConnect legacyAnchorPoints double line rounded whiteSpace html fillColor strokeColor fontColor fontSize fontStyle fontFamily align verticalAlign shape text ellipse rhombus triangle hexagon note strokeWidth dashed dashPattern startArrow endArrow startSize endSize startFill endFill edgeStyle shadow entryX entryY entryDx entryDy exitX exitY exitDx exitDy entryPerimeter exitPerimeter perimeter perimeterSpacing sourcePerimeterSpacing targetPerimeterSpacing orthogonal arcSize absoluteArcSize direction rotation flipH flipV opacity fillOpacity strokeOpacity opacityGroup labelPosition verticalLabelPosition spacing spacingTop spacingBottom spacingLeft spacingRight horizontal fontFamily size fixedSize startSize endSize aspect labelBackgroundColor labelBorderColor pointerEvents connectable portConstraint resizable movable editable deletable rotatable glass sketch strokeColor strokeOpacity fillOpacity gradientColor gradientDirection gradientColor backgroundOutline boundedLbl labelWidth labelHeight linecap linejoin miterLimit points shapeOrientation double dashPattern jettySize orthogonalLoop curved elbow entityRelation loop centerX centerY left right top bottom width height arrowWidth arrowSize startWidth endWidth headWidth headSize tailWidth tailSize wedgeWidth wedgeSize notch notchSize roundedArc cornerSize dx dy side ratio numPoints starSize startAngle endAngle fillStyle isometric shadow strokeWidth labelPerimeter verticalLabelPosition labelPosition overflow autosize"
	seen := map[string]bool{}
	for _, part := range strings.Split(style, ";") {
		if part == "" {
			continue
		}
		k, v, eq := strings.Cut(part, "=")
		if seen[k] || !strings.Contains(" "+keys+" ", " "+k+" ") {
			return false
		}
		seen[k] = true
		if !eq && !strings.Contains(" text ellipse rhombus triangle hexagon note ", " "+k+" ") {
			return false
		}
		if len(v) > 512 || strings.ContainsAny(v, "<>\r\n\x00\\/:") {
			return false
		}
		l := strings.ToLower(v)
		if strings.Contains(l, "://") || strings.Contains(l, "url(") || strings.Contains(l, "data:") || strings.Contains(l, "javascript:") || strings.Contains(l, "file:") || strings.Contains(l, "href") {
			return false
		}
	}
	st := styleMap(style)
	if st["html"] != "" && st["html"] != "0" && st["html"] != "1" {
		return false
	}
	if edge && (st["shape"] != "" && st["shape"] != "flexArrow" || st["edgeStyle"] != "" && st["edgeStyle"] != "orthogonalEdgeStyle" || !supportedMarker(st["startArrow"]) || !supportedMarker(st["endArrow"])) {
		return false
	}
	return true
}
func scratchGeometry(n *Node, vertex bool) bool {
	if !scratchNodeFields(n, "mxGeometry", "as x y width height relative") || n.get("as") != "geometry" {
		return false
	}
	for _, k := range []string{"x", "y", "width", "height"} {
		if !scratchNumber(n, k, false) {
			return false
		}
	}
	if vertex && (n.get("relative") != "" && n.get("relative") != "0" || num(n.get("width"), 0) <= 0 || num(n.get("height"), 0) <= 0) {
		return false
	}
	if !vertex && n.get("relative") != "" && n.get("relative") != "1" {
		return false
	}
	seen := map[string]bool{}
	for _, q := range n.Kids {
		if q.Kind == 't' && strings.TrimSpace(q.Text) == "" {
			continue
		}
		a := q.get("as")
		if seen[a] {
			return false
		}
		seen[a] = true
		switch {
		case q.Name.Local == "mxPoint" && (a == "offset" || !vertex && (a == "sourcePoint" || a == "targetPoint")):
			if !scratchPoint(q) {
				return false
			}
		case vertex && a == "alternateBounds" && scratchNodeFields(q, "mxRectangle", "as x y width height"):
			if len(q.Kids) != 0 {
				return false
			}
			for _, k := range []string{"x", "y", "width", "height"} {
				if !scratchNumber(q, k, true) {
					return false
				}
			}
		case !vertex && a == "points" && scratchNodeFields(q, "Array", "as"):
			if len(q.Kids) > 128 {
				return false
			}
			for _, p := range q.Kids {
				if p.Kind == 't' && strings.TrimSpace(p.Text) == "" {
					continue
				}
				if !scratchPoint(p) || p.get("as") != "" {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}
func scratchID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for i := range len(id) {
		if !idChar(id[i]) {
			return false
		}
	}
	return true
}

// Validate exactly the stored cell set, never whole documents or object/resource
// wrappers. This is also used on hostile/corrupt local JSON after reopening.
func scratchParse(entry scratchEntry) ([]*Node, error) {
	if _, e := scratchName(entry.Name); e != nil {
		return nil, e
	}
	if len(entry.Cells) == 0 || len(entry.Cells) > maxScratchCells {
		return nil, errors.New("scratchpad item cell limit")
	}
	var nodes []*Node
	ids := map[string]bool{}
	vertices := map[string]bool{}
	size := 0
	layer := ""
	for _, raw := range entry.Cells {
		size += len(raw)
		if size > maxScratchEntryBytes {
			return nil, errors.New("scratchpad item exceeds 128 KiB")
		}
		n, e := parseXML([]byte(raw))
		if e != nil || !scratchNodeFields(n, "mxCell", "id parent vertex edge value style source target connectable visible collapsed locked") {
			return nil, errors.New("scratchpad requires plain direct-layer cells without custom metadata")
		}
		id, parent := n.get("id"), n.get("parent")
		if !scratchID(id) || !scratchID(parent) || ids[id] || parent == id {
			return nil, errors.New("scratchpad invalid cell identity")
		}
		ids[id] = true
		if layer == "" {
			layer = parent
		}
		if parent != layer {
			return nil, errors.New("scratchpad requires a single layer")
		}
		v, eFlag := n.get("vertex") == "1", n.get("edge") == "1"
		if v == eFlag || n.get("visible") == "0" || n.get("locked") == "1" || n.get("collapsed") == "1" {
			return nil, errors.New("scratchpad refuses hidden, locked, or complex cells")
		}
		if (n.get("vertex") != "" && n.get("vertex") != "1") || (n.get("edge") != "" && n.get("edge") != "1") {
			return nil, errors.New("scratchpad invalid cell flags")
		}
		if !scratchStyle(n.get("style"), eFlag) {
			return nil, errors.New("scratchpad refuses custom style, reference, or resource")
		}
		if _, ok := basicLabelText(n.get("value"), styleValue(n.get("style"), "html") == "1"); !ok {
			return nil, errors.New("scratchpad supports ordinary text and basic line-break markup only")
		}
		geo := n.child("mxGeometry")
		if !scratchGeometry(geo, v) {
			return nil, errors.New("scratchpad refuses unknown geometry")
		}
		for _, q := range n.Kids {
			if q != geo && !(q.Kind == 't' && strings.TrimSpace(q.Text) == "") {
				return nil, errors.New("scratchpad refuses extra cell children")
			}
		}
		if v {
			if n.get("source") != "" || n.get("target") != "" {
				return nil, errors.New("scratchpad vertex has edge references")
			}
			c := &Cell{Node: n, Outer: n, G: geo, Vertex: true, Style: n.get("style")}
			if _, ok := drawShape(c); !ok || group(c) || lane(c) {
				return nil, errors.New("scratchpad cannot store complex or unsupported shapes")
			}
			vertices[id] = true
		}
		nodes = append(nodes, n)
	}
	if ids[layer] {
		return nil, errors.New("scratchpad parent cannot be a selected cell")
	}
	for _, n := range nodes {
		if clipUnknownReference(n, n, n, ids) {
			return nil, errors.New("scratchpad refuses ambiguous references")
		}
		if n.get("edge") != "1" {
			continue
		}
		a, b := n.get("source"), n.get("target")
		if a == "" && b == "" {
			g := n.child("mxGeometry")
			hasA, hasB := false, false
			for _, p := range g.Kids {
				hasA = hasA || p.get("as") == "sourcePoint"
				hasB = hasB || p.get("as") == "targetPoint"
			}
			if !hasA || !hasB {
				return nil, errors.New("scratchpad free edge needs two independent endpoints")
			}
		} else if !vertices[a] || !vertices[b] {
			return nil, errors.New("scratchpad refuses external endpoints")
		}
	}
	return nodes, nil
}

func scratchPreview(nodes []*Node) string {
	for _, n := range nodes {
		if n.get("vertex") == "1" {
			if id, ok := shapeFromStyle(styleMap(n.get("style"))); ok {
				return id
			}
		}
	}
	return "connect"
}

func (x *scratchStore) openDir(create bool) (*os.Root, error) {
	if !x.Persistent || !secureCanonical(x.dataRoot) {
		return nil, errors.New("scratchpad storage root is unverified")
	}
	parent, e := os.OpenRoot(x.dataRoot)
	if e != nil {
		return nil, e
	}
	defer parent.Close()
	info, e := parent.Lstat(scratchDirectory)
	if os.IsNotExist(e) && create {
		if e = parent.Mkdir(scratchDirectory, 0700); e != nil && !os.IsExist(e) {
			return nil, e
		}
		info, e = parent.Lstat(scratchDirectory)
	}
	if e != nil {
		return nil, e
	}
	if unsafeAppearanceFile(info) || !info.IsDir() {
		return nil, errors.New("scratchpad data directory is unsafe")
	}
	r, e := parent.OpenRoot(scratchDirectory)
	if e != nil {
		return nil, e
	}
	cur, e := r.Stat(".")
	if e != nil || !os.SameFile(info, cur) {
		r.Close()
		return nil, errors.New("scratchpad data directory changed")
	}
	return r, nil
}
func scratchRead(r *os.Root) ([]scratchEntry, []byte, error) {
	st, e := r.Lstat(scratchFilename)
	if os.IsNotExist(e) {
		return nil, nil, nil
	}
	if e != nil {
		return nil, nil, e
	}
	if unsafeAppearanceFile(st) || !st.Mode().IsRegular() || st.Size() > maxScratchBytes {
		return nil, nil, errors.New("unsafe or oversized scratchpad file")
	}
	f, e := r.Open(scratchFilename)
	if e != nil {
		return nil, nil, e
	}
	defer f.Close()
	now, e := f.Stat()
	if e != nil || !os.SameFile(st, now) {
		return nil, nil, errors.New("scratchpad file changed")
	}
	b, e := io.ReadAll(io.LimitReader(f, maxScratchBytes+1))
	if e != nil || len(b) > maxScratchBytes {
		return nil, nil, errors.New("scratchpad file limit")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var d scratchDisk
	if e = dec.Decode(&d); e != nil || dec.Decode(new(any)) != io.EOF || d.Version != 1 || len(d.Entries) > maxScratchEntries {
		return nil, nil, errors.New("invalid scratchpad file; original preserved")
	}
	for i, entry := range d.Entries {
		if nodes, e := scratchParse(entry); e != nil {
			return nil, nil, e
		} else {
			d.Entries[i].Preview = scratchPreview(nodes)
		}
	}
	return d.Entries, b, nil
}
func (x *scratchStore) load() error {
	if !x.Persistent {
		x.loaded = true
		return nil
	}
	r, e := x.openDir(false)
	if os.IsNotExist(e) {
		x.Entries = nil
		x.fileBytes = nil
		x.loaded = true
		return nil
	}
	if e != nil {
		return e
	}
	defer r.Close()
	a, b, e := scratchRead(r)
	if e == nil {
		x.Entries = a
		x.fileBytes = b
		x.loaded = true
	}
	return e
}
func scratchRemoveOwned(r *os.Root, name string, own os.FileInfo) {
	st, e := r.Lstat(name)
	if e == nil && !unsafeAppearanceFile(st) && os.SameFile(st, own) {
		_ = r.Remove(name)
	}
}
func (x *scratchStore) change(fn func([]scratchEntry) ([]scratchEntry, error)) error {
	if !x.loaded {
		if e := x.load(); e != nil {
			return e
		}
	}
	base := append([]scratchEntry(nil), x.Entries...)
	var r *os.Root
	if x.Persistent {
		var e error
		r, e = x.openDir(true)
		if e != nil {
			return e
		}
		defer r.Close()
		// Exclusive per-store lock: never remove a lock we didn't create, even if stale.
		lock, e := r.OpenFile(scratchLock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return errors.New("scratchpad is busy or a previous writer was interrupted; original preserved")
		}
		own, e := lock.Stat()
		if e != nil {
			lock.Close()
			return e
		}
		lock.Close()
		defer scratchRemoveOwned(r, scratchLock, own)
		_, b, e := scratchRead(r)
		if e != nil {
			return e
		}
		if !bytes.Equal(b, x.fileBytes) {
			return errors.New("scratchpad changed in another window; reload before editing")
		}
	}
	next, e := fn(base)
	if e != nil {
		return e
	}
	if len(next) > maxScratchEntries {
		return errors.New("scratchpad entry limit (32)")
	}
	raw, e := json.Marshal(scratchDisk{1, next})
	if e != nil || len(raw) > maxScratchBytes {
		return errors.New("scratchpad total limit (1 MiB)")
	}
	if r != nil {
		nonce := make([]byte, 16)
		if _, e = rand.Read(nonce); e != nil {
			return e
		}
		tmp := "scratchpad-" + hex.EncodeToString(nonce) + ".tmp"
		f, e := r.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		own, e := f.Stat()
		if e != nil {
			f.Close()
			return e
		}
		defer scratchRemoveOwned(r, tmp, own)
		_, e = f.Write(raw)
		if e == nil {
			e = f.Sync()
		}
		closeErr := f.Close()
		if e == nil {
			e = closeErr
		}
		if e != nil {
			return e
		}
		// Check the destination again before replacing; never write through a link.
		_, b, e := scratchRead(r)
		if e != nil {
			return e
		}
		if !bytes.Equal(b, x.fileBytes) {
			return errors.New("scratchpad changed during edit; original preserved")
		}
		if e = r.Rename(tmp, scratchFilename); e != nil {
			return e
		}
		x.fileBytes = raw
	}
	x.Entries = next
	return nil
}
func (x *scratchStore) add(s *Session, name string) error {
	if s == nil || s.Doc == nil || s.ReadOnly {
		return errors.New("no editable diagram selected")
	}
	c, ids, e := s.clipboardPlan(false)
	if e != nil {
		return e
	}
	if len(c) > maxScratchCells {
		return errors.New("scratchpad item cell limit (100)")
	}
	for _, q := range allCells(s.page()) {
		if q.Edge && (ids[q.Source] != ids[q.Target]) {
			return errors.New("scratchpad refuses crossing connectors; select the whole connected subgraph")
		}
	}
	name, e = scratchName(name)
	if e != nil {
		return e
	}
	entry := scratchEntry{Name: name}
	for _, q := range c {
		if q.Outer != q.Node {
			return errors.New("scratchpad refuses object metadata wrappers")
		}
		entry.Cells = append(entry.Cells, string(q.Outer.bytes()))
	}
	if nodes, e := scratchParse(entry); e != nil {
		return e
	} else {
		entry.Preview = scratchPreview(nodes)
	}
	return x.change(func(a []scratchEntry) ([]scratchEntry, error) { return append(a, entry), nil })
}
func (x *scratchStore) rename(index int, name string) error {
	name, e := scratchName(name)
	if e != nil {
		return e
	}
	return x.change(func(a []scratchEntry) ([]scratchEntry, error) {
		if index < 0 || index >= len(a) {
			return nil, errors.New("scratchpad item missing")
		}
		a[index].Name = name
		return a, nil
	})
}
func (x *scratchStore) move(index, delta int) error {
	return x.change(func(a []scratchEntry) ([]scratchEntry, error) {
		j := index + delta
		if (delta != -1 && delta != 1) || index < 0 || index >= len(a) || j < 0 || j >= len(a) {
			return nil, errors.New("scratchpad reorder out of range")
		}
		a[index], a[j] = a[j], a[index]
		return a, nil
	})
}
func (x *scratchStore) delete(index int) error {
	return x.change(func(a []scratchEntry) ([]scratchEntry, error) {
		if index < 0 || index >= len(a) {
			return nil, errors.New("scratchpad item missing")
		}
		return append(a[:index], a[index+1:]...), nil
	})
}
func (x *scratchStore) insert(s *Session, index int, center Pt) error {
	if index < 0 || index >= len(x.Entries) || s == nil || !s.canInsert() {
		return errors.New("scratchpad insertion unavailable")
	}
	nodes, e := scratchParse(x.Entries[index])
	if e != nil {
		return e
	}
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	include := func(x, y float64) {
		minX = math.Min(minX, x)
		minY = math.Min(minY, y)
		maxX = math.Max(maxX, x)
		maxY = math.Max(maxY, y)
	}
	for _, n := range nodes {
		g := n.child("mxGeometry")
		if n.get("vertex") == "1" {
			x, y := num(g.get("x"), 0), num(g.get("y"), 0)
			include(x, y)
			include(x+num(g.get("width"), 0), y+num(g.get("height"), 0))
		} else {
			ps, ok := clipboardRoutePoints(&Cell{G: g})
			if !ok {
				return errors.New("scratchpad invalid route")
			}
			for _, p := range ps {
				include(num(p.get("x"), 0), num(p.get("y"), 0))
			}
		}
	}
	dx, dy := center.X-(minX+maxX)/2, center.Y-(minY+maxY)/2
	if math.IsNaN(dx) || math.IsNaN(dy) || math.IsInf(dx, 0) || math.IsInf(dy, 0) || math.Abs(dx) > 2e7 || math.Abs(dy) > 2e7 {
		return errors.New("scratchpad insertion coordinate limit")
	}
	// Remap cells with the established clipboard path without modifying the ordinary tab clipboard.
	old, cut, count := s.Clipboard, s.ClipboardWasCut, s.ClipboardPasteCount
	defer func() { s.Clipboard = old; s.ClipboardWasCut = cut; s.ClipboardPasteCount = count }()
	s.Clipboard = nodes
	s.ClipboardWasCut = false
	s.ClipboardPasteCount = 0
	before := s.Version
	s.pasteCellsOffset(&Pt{dx, dy})
	if s.Version == before {
		return fmt.Errorf("scratchpad insertion failed: %s", s.Message)
	}
	return nil
}

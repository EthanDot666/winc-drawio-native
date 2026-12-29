package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Deliberately finite, deterministic graph layouts. These are native DAG and
// forest algorithms, not an implementation of draw.io's full routing/layout
// engine. All changes are planned before the existing one-step history commit.
const (
	maxAutoLayoutVertices  = 500
	maxAutoLayoutEdges     = 2000
	autoLayoutNodeGap      = 40.0
	autoLayoutRankGap      = 30.0
	autoLayoutComponentGap = 90.0
)

type autoLayoutGraph struct {
	cells   []*Cell
	byID    map[string]int
	out, in [][]int
	edges   []*Cell
}

type autoLayoutEdit struct {
	node *Node
	x, y string
}

func autoLayoutMode(kind string) (horizontal, tree, ok bool) {
	switch kind {
	case "vertical-flow":
		return false, false, true
	case "horizontal-flow":
		return true, false, true
	case "vertical-tree":
		return false, true, true
	case "horizontal-tree":
		return true, true, true
	default:
		return false, false, false
	}
}

func autoLayoutVertex(g *graphIndex, c *Cell) bool {
	if c == nil || !c.Vertex || tablePart(c) || freehandCell(c) || !plainClipboardCell(g, c) || c.Edge || c.G == nil || !scratchGeometry(c.G, true) || num(styleValue(c.Style, "rotation"), 0) != 0 || styleValue(c.Style, "childLayout") != "" || c.Outer.get("collapsed") == "1" {
		return false
	}
	// Don't infer the meaning of coordinates in alternate bounds for a leaf.
	if alt, _, ok := alternateBounds(c); !ok || alt != nil {
		return false
	}
	return validFoldRect(c.Rect)
}

// Eligibility in the menu is intentionally cheap. Invoke validates every
// relevant connector/vertex, graph identity and coordinate before any change.
func (s *Session) canLayout(kind string) bool {
	_, _, ok := autoLayoutMode(kind)
	if !ok || s == nil || s.Doc == nil || s.ReadOnly {
		return false
	}
	if s.tableSelected() || len(s.Selected) > maxAutoLayoutVertices+maxAutoLayoutEdges {
		return false
	}
	g := s.graph()
	n := 0
	for _, c := range g.order {
		if autoLayoutVertex(g, c) && (len(s.Selected) == 0 || s.Selected[c.ID]) {
			n++
			if n >= 2 {
				return true
			}
		}
	}
	return false
}

// Stable draw.io may include these inert label presentation keys on ordinary
// connectors. They are preserved verbatim, removed only from the strict
// scratchpad-style validation copy. No route attributes are discarded.
func autoLayoutEdgeStyle(style string) bool {
	var parts []string
	seen := map[string]bool{}
	for _, part := range strings.Split(style, ";") {
		if part == "" {
			continue
		}
		k, v, _ := strings.Cut(part, "=")
		if seen[k] {
			return false
		}
		seen[k] = true
		switch k {
		case "defaultLabelBackgroundColor":
			if v != "page" && v != "none" && v != "" {
				return false
			}
		case "labelPadding":
			fields := strings.Fields(v)
			if len(fields) < 1 || len(fields) > 4 {
				return false
			}
			for _, p := range fields {
				if !finiteCoord(p) || num(p, -1) < 0 || num(p, 0) > 1000 {
					return false
				}
			}
		default:
			parts = append(parts, part)
		}
	}
	return scratchStyle(strings.Join(parts, ";"), true)
}

func (s *Session) autoLayoutScope() (*autoLayoutGraph, error) {
	if s == nil || s.Doc == nil || s.ReadOnly {
		return nil, errors.New("diagram is locked or unavailable")
	}
	page := s.page()
	if page == nil {
		return nil, errors.New("diagram is unavailable")
	}
	// Validate only this page; no rewrite or parsing of unrelated pages.
	if err := validateSourceGraph(&Diagram{Root: page.Model, Bare: true, Pages: []*Page{page}}); err != nil {
		return nil, fmt.Errorf("layout refuses malformed graph: %w", err)
	}
	g := indexGraph(page)
	p := &autoLayoutGraph{byID: map[string]int{}}
	layer := ""
	add := func(c *Cell) error {
		if !autoLayoutVertex(g, c) {
			return errors.New("layout requires editable ordinary direct-layer vertices with simple geometry")
		}
		if layer == "" {
			layer = c.Parent
		}
		if layer != c.Parent {
			return errors.New("layout requires vertices in one editable layer")
		}
		if len(p.cells) >= maxAutoLayoutVertices {
			return fmt.Errorf("layout vertex limit (%d)", maxAutoLayoutVertices)
		}
		p.byID[c.ID] = len(p.cells)
		p.cells = append(p.cells, c)
		return nil
	}
	selecting := len(s.Selected) > 0
	if selecting {
		for id, on := range s.Selected {
			if !on {
				continue
			}
			c := g.cells[id]
			if c == nil || (!c.Vertex && !c.Edge) || !g.editable(id) {
				return nil, errors.New("layout refuses an invalid or protected selection")
			}
		}
	}
	for _, c := range g.order {
		if !c.Vertex {
			continue
		}
		if selecting {
			if !s.Selected[c.ID] {
				continue
			}
			if e := add(c); e != nil {
				return nil, e
			}
		} else if autoLayoutVertex(g, c) {
			if e := add(c); e != nil {
				return nil, e
			}
		}
	}
	if len(p.cells) < 2 {
		return nil, errors.New("layout requires at least two ordinary vertices")
	}
	p.out = make([][]int, len(p.cells))
	p.in = make([][]int, len(p.cells))
	seen := map[[2]int]bool{}
	for _, e := range g.order {
		if !e.Edge {
			continue
		}
		a, hasA := p.byID[e.Source]
		b, hasB := p.byID[e.Target]
		if !hasA && !hasB {
			if selecting && s.Selected[e.ID] {
				return nil, errors.New("layout selection contains an unrelated or free connector")
			}
			continue
		}
		if !hasA || !hasB {
			return nil, errors.New("layout refuses a connector to a vertex outside the scope; select the whole connected component")
		}
		if !plainClipboardCell(g, e) || e.Parent != layer || e.G == nil || !scratchGeometry(e.G, false) || !autoLayoutEdgeStyle(e.Style) || flexCell(e) || pointAttr(e, "sourcePoint") != nil || pointAttr(e, "targetPoint") != nil {
			return nil, errors.New("layout refuses protected, external-layer, or complex attached connectors")
		}
		if len(p.edges) >= maxAutoLayoutEdges {
			return nil, fmt.Errorf("layout connector limit (%d)", maxAutoLayoutEdges)
		}
		p.edges = append(p.edges, e)
		if !seen[[2]int{a, b}] {
			seen[[2]int{a, b}] = true
			p.out[a] = append(p.out[a], b)
			p.in[b] = append(p.in[b], a)
		}
	}
	// XML order is our stable sibling/rank ordering, even if connectors were
	// written in a different order. Ties do not depend on hash-map iteration.
	for i := range p.cells {
		sort.Ints(p.out[i])
		sort.Ints(p.in[i])
	}
	return p, nil
}

// Longest-path ranks of a directed acyclic graph, never silently dropping a
// cycle. Parallel connectors between the same vertices count as one relation.
func (g *autoLayoutGraph) ranks(tree bool) ([]int, error) {
	n := len(g.cells)
	rank := make([]int, n)
	degree := make([]int, n)
	done := make([]bool, n)
	for i := range g.cells {
		degree[i] = len(g.in[i])
		if tree && degree[i] > 1 {
			return nil, errors.New("tree layout requires at most one parent per vertex; use flow layout for merges")
		}
	}
	for k := 0; k < n; k++ {
		next := -1
		for i := 0; i < n; i++ {
			if !done[i] && degree[i] == 0 {
				next = i
				break
			}
		}
		if next < 0 {
			return nil, errors.New("layout requires an acyclic graph; remove cycles or arrange manually")
		}
		done[next] = true
		for _, b := range g.out[next] {
			degree[b]--
			rank[b] = max(rank[b], rank[next]+1)
		}
	}
	return rank, nil
}

func (g *autoLayoutGraph) components() [][]int {
	seen := make([]bool, len(g.cells))
	var out [][]int
	for i := range g.cells {
		if seen[i] {
			continue
		}
		seen[i] = true
		q := []int{i}
		for j := 0; j < len(q); j++ {
			u := q[j]
			for _, v := range g.out[u] {
				if !seen[v] {
					seen[v] = true
					q = append(q, v)
				}
			}
			for _, v := range g.in[u] {
				if !seen[v] {
					seen[v] = true
					q = append(q, v)
				}
			}
		}
		sort.Ints(q)
		out = append(out, q)
	}
	return out
}

// Coordinates separate the primary direction of edges from the cross-axis.
// In vertical mode primary=Y, cross=X; horizontal swaps both dimensions.
func autoLayoutSize(c *Cell, horizontal bool) (primary, cross float64) {
	if horizontal {
		return c.Rect.W, c.Rect.H
	}
	return c.Rect.H, c.Rect.W
}
func autoLayoutPoint(primary, cross float64, horizontal bool) Pt {
	if horizontal {
		return Pt{primary, cross}
	}
	return Pt{cross, primary}
}

func (g *autoLayoutGraph) positions(horizontal, tree bool) ([]Pt, error) {
	rank, e := g.ranks(tree)
	if e != nil {
		return nil, e
	}
	pos := make([]Pt, len(g.cells))
	originPrimary, originCross := math.Inf(1), math.Inf(1)
	for _, c := range g.cells {
		u, v := c.Rect.Y, c.Rect.X
		if horizontal {
			u, v = c.Rect.X, c.Rect.Y
		}
		originPrimary = math.Min(originPrimary, u)
		originCross = math.Min(originCross, v)
	}
	componentCross := 0.0
	for _, comp := range g.components() {
		maxRank := 0
		for _, i := range comp {
			maxRank = max(maxRank, rank[i])
		}
		levels := make([][]int, maxRank+1)
		maxSize := make([]float64, maxRank+1)
		rankStart := make([]float64, maxRank+1)
		for _, i := range comp {
			j := rank[i]
			levels[j] = append(levels[j], i)
			p, _ := autoLayoutSize(g.cells[i], horizontal)
			maxSize[j] = math.Max(maxSize[j], p)
		}
		for j := 1; j < len(rankStart); j++ {
			rankStart[j] = rankStart[j-1] + maxSize[j-1] + autoLayoutRankGap
		}
		place := func(i int, cross float64) {
			p, _ := autoLayoutSize(g.cells[i], horizontal)
			j := rank[i]
			primary := originPrimary + rankStart[j] + (maxSize[j]-p)/2
			pos[i] = autoLayoutPoint(primary, originCross+componentCross+cross, horizontal)
		}
		componentWidth := 0.0
		if tree {
			// A connected acyclic graph with at most one parent is one rooted tree;
			// disconnected components are laid out separately as a forest.
			root := -1
			for _, i := range comp {
				if len(g.in[i]) == 0 {
					if root >= 0 {
						return nil, errors.New("tree component has multiple roots")
					}
					root = i
				}
			}
			if root < 0 {
				return nil, errors.New("tree component is missing a root")
			}
			spans := make([]float64, len(g.cells))
			var span func(int) float64
			span = func(i int) float64 {
				_, w := autoLayoutSize(g.cells[i], horizontal)
				sum := 0.0
				for j, b := range g.out[i] {
					if j > 0 {
						sum += autoLayoutNodeGap
					}
					sum += span(b)
				}
				spans[i] = math.Max(w, sum)
				return spans[i]
			}
			componentWidth = span(root)
			var layout func(int, float64)
			layout = func(i int, left float64) {
				_, w := autoLayoutSize(g.cells[i], horizontal)
				place(i, left+(spans[i]-w)/2)
				sum := 0.0
				for j, b := range g.out[i] {
					if j > 0 {
						sum += autoLayoutNodeGap
					}
					sum += spans[b]
				}
				cur := left + (spans[i]-sum)/2
				for _, b := range g.out[i] {
					layout(b, cur)
					cur += spans[b] + autoLayoutNodeGap
				}
			}
			layout(root, 0)
		} else {
			widths := make([]float64, len(levels))
			for j, lev := range levels {
				for k, i := range lev {
					_, w := autoLayoutSize(g.cells[i], horizontal)
					if k > 0 {
						widths[j] += autoLayoutNodeGap
					}
					widths[j] += w
				}
				componentWidth = math.Max(componentWidth, widths[j])
			}
			for j, lev := range levels {
				cur := (componentWidth - widths[j]) / 2
				for _, i := range lev {
					place(i, cur)
					_, w := autoLayoutSize(g.cells[i], horizontal)
					cur += w + autoLayoutNodeGap
				}
			}
		}
		componentCross += componentWidth + autoLayoutComponentGap
	}
	return pos, nil
}

func autoLayoutCoord(n float64) (string, bool) {
	if math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > 1e6 {
		return "", false
	}
	return fmtNum(n), true
}
func (g *autoLayoutGraph) plan(horizontal, tree bool) ([]autoLayoutEdit, error) {
	pos, e := g.positions(horizontal, tree)
	if e != nil {
		return nil, e
	}
	delta := make([]Pt, len(g.cells))
	var edits []autoLayoutEdit
	for i, c := range g.cells {
		px, okX := autoLayoutCoord(pos[i].X)
		py, okY := autoLayoutCoord(pos[i].Y)
		if !okX || !okY || math.Abs(pos[i].X+c.Rect.W) > 1e6 || math.Abs(pos[i].Y+c.Rect.H) > 1e6 {
			return nil, errors.New("layout exceeds safe coordinate limits")
		}
		dx, dy := num(px, 0)-c.Rect.X, num(py, 0)-c.Rect.Y
		delta[i] = Pt{dx, dy}
		if dx != 0 || dy != 0 {
			edits = append(edits, autoLayoutEdit{c.G, px, py})
		}
	}
	for _, edge := range g.edges {
		points, ok := clipboardRoutePoints(edge)
		if !ok {
			return nil, errors.New("layout refuses unknown connector routing geometry")
		}
		if len(points) == 0 {
			continue
		}
		a, b := delta[g.byID[edge.Source]], delta[g.byID[edge.Target]]
		// Reroute only automatic edges. Existing explicit waypoints may be
		// translated, never cleared, but only when both endpoints move together.
		if math.Abs(a.X-b.X) > 1e-8 || math.Abs(a.Y-b.Y) > 1e-8 {
			return nil, errors.New("layout would change an explicit waypoint route; remove waypoints manually or preserve the current arrangement")
		}
		if a.X == 0 && a.Y == 0 {
			continue
		}
		for _, p := range points {
			copy := cloneNode(p)
			if !translatedPoint(copy, a.X, a.Y) {
				return nil, errors.New("layout would exceed connector coordinate limits")
			}
			edits = append(edits, autoLayoutEdit{p, copy.get("x"), copy.get("y")})
		}
	}
	return edits, nil
}

func (s *Session) autoLayout(kind string) error {
	horizontal, tree, ok := autoLayoutMode(kind)
	if !ok {
		return errors.New("unsupported layout mode")
	}
	g, e := s.autoLayoutScope()
	if e != nil {
		return e
	}
	edits, e := g.plan(horizontal, tree)
	if e != nil {
		return e
	}
	if len(edits) == 0 {
		s.Message = s.tr("Layout already up to date", "布局无需调整")
		return nil
	}
	// Do not risk exceeding the input/output XML cap for an already-size-limit
	// drawing. The planned attribute edits add at most 100 bytes each; compare
	// the expanded page/serialized input first. No graph clones or new cells.
	before := s.data()
	if len(before) == 0 || len(before)+100*len(edits) > maxFile {
		return errors.New("layout would exceed diagram size limits")
	}
	expanded := 0
	for _, p := range s.Doc.Pages {
		expanded += len(p.Model.bytes())
		if expanded+100*len(edits) > maxFile {
			return errors.New("layout would exceed expanded diagram size limits")
		}
	}
	s.change(func() {
		for _, edit := range edits {
			edit.node.set("x", edit.x)
			edit.node.set("y", edit.y)
		}
	})
	s.Message = s.tr("Layout applied", "布局已应用")
	return nil
}

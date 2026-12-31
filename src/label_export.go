package main

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// edgeLabelAnchor maps draw.io relative label geometry to a point on
// the rendered polyline. x is progress from -1 (source) to +1 (target),
// y is the signed normal distance in document units. An explicit offset is
// added without rotating it. Non-relative geometry uses endpoint midpoint.
func edgeLabelAnchor(c *Cell, path []Pt) Pt {
	if len(path) < 2 {
		return Pt{}
	}
	off := Pt{}
	if c != nil && c.G != nil {
		for _, node := range c.G.Kids {
			if node.Kind == 0 && node.Name.Local == "mxPoint" && node.get("as") == "offset" {
				off = pointFrom(node)
				break
			}
		}
	}
	start, end := path[0], path[len(path)-1]
	if c != nil && c.G != nil && !c.Relative {
		return Pt{(start.X+end.X)/2 + off.X, (start.Y+end.Y)/2 + off.Y}
	}
	x, y := 0., 0.
	if c != nil && c.Relative {
		x, y = c.Rect.X, c.Rect.Y
	}
	total := 0.
	for i := 1; i < len(path); i++ {
		total += math.Hypot(path[i].X-path[i-1].X, path[i].Y-path[i-1].Y)
	}
	if total == 0 {
		return Pt{start.X + off.X, start.Y + off.Y}
	}
	distance := limit((x+1)/2, 0, 1) * total
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		dx, dy := b.X-a.X, b.Y-a.Y
		length := math.Hypot(dx, dy)
		if length == 0 {
			continue
		}
		if distance < length || i == len(path)-1 || (x >= 1 && distance <= length+1e-8) {
			f := limit(distance/length, 0, 1)
			return Pt{a.X + dx*f + y*dy/length + off.X, a.Y + dy*f - y*dx/length + off.Y}
		}
		distance -= length
		if distance == 0 {
			// At an exact internal corner use the next nonzero segment's
			// direction, matching the direction of travel after the corner.
			continue
		}
	}
	return Pt{end.X + off.X, end.Y + off.Y}
}

// Shared world-space box for canvas, image bounds and SVG. Default edge
// labels are centered at the label point, not at an endpoint or bend.
// Measure text in document units, so zoom does not change wrap geometry.
func edgeLabelRect(c *Cell, path []Pt, size float64, st map[string]string) Rect {
	if len(path) < 2 {
		return Rect{}
	}
	q := edgeLabelAnchor(c, path)
	base := labelStyle{fontBits(st), size, labelColor(st["fontColor"], ink)}
	runs := parseLabel(c.Value, base, st["html"] == "1")
	w := 160.
	// The ordinary path measures once without an artificial wrap limit.
	// For an explicit width, calculate only the requested bounded layout.
	width := num(st["labelWidth"], 0)
	var lines []labelLine
	if width > 0 {
		w = width
		lines = layoutLabel(runs, w, 1, 8)
	} else {
		lines = layoutLabel(runs, 1e7, 1, 8)
		for _, line := range lines {
			w = math.Max(w, line.width+4)
		}
	}
	h := math.Max(size*1.6, float64(len(lines))*size*1.25+size*.35)
	r := Rect{q.X - w/2, q.Y - h/2, w, h}
	if st["align"] == "left" {
		r.X = q.X
	} else if st["align"] == "right" {
		r.X = q.X - w
	}
	if st["verticalAlign"] == "top" {
		r.Y = q.Y
	} else if st["verticalAlign"] == "bottom" {
		r.Y = q.Y - h
	}
	return r
}

// A shared, bounded whole-label layout for SVG and PNG. Reject truncation and
// complex markup rather than replacing an editable source with misleading art.
func safeExportLabel(value string, st map[string]string, bounds Rect, size, angle float64) ([]labelLine, error) {
	if mode := st["html"]; mode != "" && mode != "0" && mode != "1" {
		return nil, errors.New("unsupported label HTML mode")
	}
	if mode := st["whiteSpace"]; mode != "" && mode != "wrap" {
		return nil, errors.New("unsupported whitespace layout")
	}
	text, valid := basicLabelText(value, st["html"] == "1")
	if !valid || len([]rune(text)) > maxLabelRunes {
		return nil, errors.New("complex or oversized label cannot be faithfully exported; save as .drawio")
	}
	// Basic export never interprets arbitrary fonts, RTL/complex shaping, or
	// other unsupported style options. Their original XML is unchanged.
	for _, c := range text {
		if c == '\t' || c < 32 && c != '\n' {
			return nil, errors.New("unsupported label control character")
		}
	}
	bits := fontBits(st)
	if v := st["fontStyle"]; v != "" {
		i, e := strconv.Atoi(v)
		if e != nil || i < 0 || i > 15 {
			return nil, errors.New("unsupported label fontStyle")
		}
	}
	h, v := alignment(st, "align", "center"), alignment(st, "verticalAlign", "middle")
	if h != "left" && h != "center" && h != "right" || v != "top" && v != "middle" && v != "bottom" {
		return nil, errors.New("unsupported label alignment")
	}
	if size < 7 || size > 65 || math.IsNaN(size) || bounds.W <= 0 || bounds.H <= 0 {
		return nil, errors.New("invalid label bounds")
	}
	base := labelStyle{bits, size, labelColor(st["fontColor"], ink)}
	lines := layoutLabel([]labelRun{{text, base}}, bounds.W, 1, 9)
	limit := max(1, min(8, int(bounds.H/(size*1.25))))
	if len(lines) > limit || angle != 0 && len(lines) != 1 {
		return nil, errors.New("label wrapping exceeds safe export bounds; save as .drawio")
	}
	n := 0
	for _, line := range lines {
		n += len(line.glyphs)
		if line.width > bounds.W {
			return nil, errors.New("label width exceeds safe export bounds")
		}
	}
	if n != len([]rune(strings.ReplaceAll(text, "\n", ""))) {
		return nil, errors.New("label layout would omit characters")
	}
	return lines, nil
}

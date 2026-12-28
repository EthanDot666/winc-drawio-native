package main

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

func edgeLabelRect(path []Pt, flex bool, size float64) Rect {
	if len(path) < 2 {
		return Rect{}
	}
	q := path[len(path)/2]
	if flex {
		q = Pt{(path[0].X + path[1].X) / 2, (path[0].Y + path[1].Y) / 2}
		return Rect{q.X - 80, q.Y - size*.8, 160, size * 1.6}
	}
	return Rect{q.X - 80, q.Y - size*1.6, 160, size * 1.6}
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

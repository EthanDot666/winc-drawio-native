package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
)

var pngMagic = []byte{137, 80, 78, 71, 13, 10, 26, 10}

func extractModel(data []byte) ([]byte, error) {
	if len(data) > maxFile {
		return nil, errors.New("file too large")
	}
	if bytes.HasPrefix(data, pngMagic) {
		for pos := 8; pos+12 <= len(data); {
			n := int(binary.BigEndian.Uint32(data[pos : pos+4]))
			if n < 0 || n > len(data)-pos-12 {
				return nil, errors.New("corrupt PNG chunk")
			}
			typ := string(data[pos+4 : pos+8])
			b := data[pos+8 : pos+8+n]
			crc := binary.BigEndian.Uint32(data[pos+8+n : pos+12+n])
			if crc32.ChecksumIEEE(data[pos+4:pos+8+n]) != crc {
				return nil, errors.New("PNG checksum mismatch")
			}
			pos += n + 12
			if typ == "IDAT" || typ == "IEND" {
				break
			}
			if typ != "tEXt" && typ != "zTXt" {
				continue
			}
			key, txt, ok := bytes.Cut(b, []byte{0})
			if !ok || string(key) != "mxfile" && string(key) != "mxGraphModel" {
				continue
			}
			if typ == "zTXt" {
				if len(txt) < 1 || txt[0] != 0 {
					return nil, errors.New("bad compressed PNG model")
				}
				r, e := zlib.NewReader(bytes.NewReader(txt[1:]))
				if e != nil {
					return nil, e
				}
				txt, e = io.ReadAll(io.LimitReader(r, maxFile+1))
				r.Close()
				if e != nil || len(txt) > maxFile {
					return nil, errors.New("invalid PNG model")
				}
			}
			return uriModel(string(txt))
		}
		return nil, errors.New("PNG does not contain editable Draw.io XML")
	}
	if bytes.Contains(data[:min(512, len(data))], []byte("<svg")) {
		// Inspect only the envelope and never interpret/render SVG markup.
		// Official exports carry this exact inert public SVG 1.1 declaration.
		// encoding/xml has no external resource loader; other DTDs are refused.
		d := xml.NewDecoder(bytes.NewReader(data))
		for {
			t, e := d.RawToken()
			if e != nil {
				return nil, e
			}
			switch x := t.(type) {
			case xml.Directive:
				if string(x) != `DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd"` {
					return nil, errors.New("unsupported SVG declaration")
				}
			case xml.StartElement:
				if x.Name.Local != "svg" {
					return data, nil
				}
				for _, a := range x.Attr {
					if a.Name.Space == "" && a.Name.Local == "content" && a.Value != "" {
						return embeddedSVGModel(a.Value)
					}
				}
				return nil, errors.New("SVG does not contain editable Draw.io XML")
			}
		}
	}
	return data, nil
}
func embeddedSVGModel(v string) ([]byte, error) {
	v = strings.TrimSpace(v)
	if !strings.HasPrefix(v, "<") && !strings.HasPrefix(v, "%") {
		raw, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			raw, err = base64.RawStdEncoding.DecodeString(v)
		}
		if err != nil {
			return nil, errors.New("invalid base64 SVG model")
		}
		v = string(raw)
	}
	return uriModel(v)
}
func uriModel(v string) ([]byte, error) {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "%") {
		x, e := url.PathUnescape(v)
		if e != nil {
			return nil, e
		}
		v = x
	}
	if len(v) > maxFile {
		return nil, errors.New("embedded model too large")
	}
	return []byte(v), nil
}
func pngChunk(typ string, d []byte) []byte {
	b := make([]byte, 12+len(d))
	binary.BigEndian.PutUint32(b, uint32(len(d)))
	copy(b[4:8], typ)
	copy(b[8:], d)
	binary.BigEndian.PutUint32(b[8+len(d):], crc32.ChecksumIEEE(b[4:8+len(d)]))
	return b
}
func appendModelPNG(b, xmlData []byte) ([]byte, error) {
	if !bytes.HasPrefix(b, pngMagic) || len(b) < 33 {
		return nil, errors.New("PNG encoding failed")
	}
	d := append([]byte("mxfile\x00"), []byte(url.PathEscape(string(xmlData)))...)
	chunk := pngChunk("tEXt", d)
	off := 8 + 12 + int(binary.BigEndian.Uint32(b[8:12]))
	if off > len(b) {
		return nil, errors.New("invalid IHDR")
	}
	out := append(append(append([]byte{}, b[:off]...), chunk...), b[off:]...)
	if len(out) > maxFile {
		return nil, errors.New("export exceeds file limit")
	}
	return out, nil
}
func drawingBounds(p *Page) Rect {
	m := cellMap(p)
	minX, minY, maxX, maxY := 0., 0., 0., 0.
	first := true
	add := func(x, y float64) {
		if first {
			minX, maxX, minY, maxY = x, x, y, y
			first = false
		} else {
			minX = math.Min(minX, x)
			maxX = math.Max(maxX, x)
			minY = math.Min(minY, y)
			maxY = math.Max(maxY, y)
		}
	}
	for _, c := range cells(p) {
		if c.Vertex {
			r := absRect(c, m)
			st := styleMap(c.Style)
			sh, _ := drawShape(c)
			q, details := transformedShape(r, sh, st)
			pad := math.Max(.5, num(st["strokeWidth"], 1)/2)
			for _, pt := range q {
				add(pt.X-pad, pt.Y-pad)
				add(pt.X+pad, pt.Y+pad)
			}
			for _, line := range details {
				for _, pt := range line {
					add(pt.X-pad, pt.Y-pad)
					add(pt.X+pad, pt.Y+pad)
				}
			}
			if c.Value != "" {
				lb := generalLabelRect(r, sh, st, num(st["fontSize"], 12), 1)
				for _, pt := range rectPts(lb) {
					pt = rotatePoint(pt, lb, rotationAngle(st))
					add(pt.X, pt.Y)
				}
			}
		} else if c.Edge {
			path := edgePath(c, m)
			st := styleMap(c.Style)
			pad := math.Max(.5, num(st["strokeWidth"], 1)/2)
			addEdge := func(pt Pt) { add(pt.X-pad, pt.Y-pad); add(pt.X+pad, pt.Y+pad) }
			for _, pt := range path {
				addEdge(pt)
			}
			if flexCell(c) {
				for _, pt := range flexOutline(path, st, 1) {
					addEdge(pt)
				}
			} else {
				for _, start := range []bool{true, false} {
					for _, pt := range edgeMarker(path, st, start, 1).points {
						addEdge(pt)
					}
				}
			}
			if len(path) > 1 && c.Value != "" {
				pt := path[len(path)/2]
				if flexCell(c) {
					pt = Pt{(path[0].X + path[1].X) / 2, (path[0].Y + path[1].Y) / 2}
				}
				add(pt.X-80, pt.Y-100)
				add(pt.X+80, pt.Y+100)
			}
		}
	}
	if first {
		return Rect{0, 0, 1, 1}
	}
	minX, minY = math.Floor(minX), math.Floor(minY)
	return Rect{minX, minY, math.Max(1, math.Ceil(maxX)-minX), math.Max(1, math.Ceil(maxY)-minY)}
}
func paddedExportRect(r Rect, border int) Rect {
	b := float64(border)
	return Rect{r.X - b, r.Y - b, math.Ceil(r.W) + 2*b, math.Ceil(r.H) + 2*b}
}
func bounds(p *Page) Rect { return paddedExportRect(drawingBounds(p), 24) }

func exportBackground(p *Page) (color.NRGBA, error) {
	b := strings.TrimSpace(p.Model.get("background"))
	if p.Model.get("backgroundImage") != "" || p.Model.get("backgroundGradient") != "" || p.Model.get("backgroundGradientColor") != "" || p.Model.child("backgroundImage") != nil {
		return white, errors.New("complex page background cannot be faithfully exported")
	}
	if b == "" || b == "none" {
		return white, nil
	}
	if validHexColor(b) {
		return parseColor(b, white), nil
	}
	if strings.HasPrefix(b, "light-dark(") && strings.HasSuffix(b, ")") {
		q := strings.Split(strings.TrimSuffix(strings.TrimPrefix(b, "light-dark("), ")"), ",")
		if len(q) == 2 && validHexColor(strings.TrimSpace(q[0])) && validHexColor(strings.TrimSpace(q[1])) {
			return parseColor(strings.TrimSpace(q[0]), white), nil
		}
	}
	return white, errors.New("unverified page background cannot be faithfully exported")
}
func canExport(p *Page) error {
	if p.Model.get("shadow") == "1" || p.Model.get("math") == "1" {
		return errors.New("page math/shadow effects cannot be faithfully image-exported")
	}
	if _, e := exportBackground(p); e != nil {
		return e
	}
	g := indexGraph(p)
	if len(g.layers) != 1 {
		return errors.New("multiple layers are not supported in image export yet; save as .drawio")
	}
	for _, c := range g.order {
		if !g.visible[c.ID] {
			return errors.New("hidden cells are not supported in image export yet; save as .drawio")
		}
	}
	for _, n := range p.Model.child("root").Kids {
		if n.Kind == 0 && n.Name.Local == "mxCell" && n.get("parent") == rootCellID(p) &&
			(n.get("visible") == "0" || n.get("visible") == "false") {
			return errors.New("hidden layers are not supported in image export; save as .drawio")
		}
	}
	allowed := map[string]bool{}
	for _, k := range strings.Fields("rounded whiteSpace html fillColor strokeColor fontColor fontSize fontStyle align verticalAlign shape text ellipse rhombus triangle hexagon note strokeWidth dashed startArrow endArrow startSize endSize startFill endFill edgeStyle entryX entryY entryDx entryDy exitX exitY exitDx exitDy") {
		allowed[k] = true
	}
	m := cellMap(p)
	for _, c := range cells(p) {
		sh, _ := drawShape(c)
		if c.Vertex {
			if _, ok := drawShape(c); !ok || lane(c) || c.Relative || !layerCell(g.cells[c.Parent]) {
				return fmt.Errorf("shape %s uses unsupported geometry; save as .drawio instead", c.ID)
			}
		}
		if c.Edge && styleValue(c.Style, "shape") != "" && !flexCell(c) {
			return fmt.Errorf("unsupported edge shape %s", c.ID)
		}
		if c.Edge && !layerCell(g.cells[c.Parent]) {
			return fmt.Errorf("nested edge %s cannot be faithfully image-exported yet", c.ID)
		}
		if flexCell(c) && flexOutline(edgePath(c, m), styleMap(c.Style), 1) == nil {
			return fmt.Errorf("bent or complex wide arrow %s cannot be faithfully image-exported yet; save as .drawio", c.ID)
		}
		if c.Edge && len(edgePath(c, m)) < 2 {
			return fmt.Errorf("edge %s has unsupported endpoints", c.ID)
		}
		st := styleMap(c.Style)
		if c.Vertex {
			overall, fo, so := shapeOpacity(st)
			styled := overall < 1 || fo < 1 || so < 1
			if styled && st["dashed"] == "1" {
				return errors.New("translucent dashed outline export is not verified")
			}
			// The ordinary view may approximate exceptionally large group masks;
			// exporting such an approximation would misrepresent the file.
			if overall < 1 && st["opacityGroup"] == "1" {
				outline, _ := transformedShape(absRect(c, m), sh, st)
				box := polyBounds(outline)
				margin := num(st["strokeWidth"], 1) + 5
				if (math.Ceil(box.W+2*margin)+3)*(math.Ceil(box.H+2*margin)+3) > 512*1024 {
					return errors.New("opacity group exceeds local compositing budget")
				}
			}
			if rotationAngle(st) != 0 && c.Value != "" {
				lb := generalLabelRect(absRect(c, m), sh, st, num(st["fontSize"], 12), 1)
				if lb.W > 2048 || lb.H > 2048 || math.Ceil(lb.W)*math.Ceil(lb.H) > 512*1024 || lb.H < num(st["fontSize"], 12)*1.25 {
					return errors.New("rotated label exceeds safe one-line export bounds")
				}
			}
		}
		for k, v := range st {
			if !allowed[k] && !generalExportStyle(c, sh, k, v) {
				return fmt.Errorf("style %s is not supported in image export; save as .drawio", k)
			}
			if (k == "fillColor" || k == "strokeColor" || k == "fontColor") && v != "" && v != "none" && (len(v) != 7 || parseColor(v, transparent).A == 0) {
				return fmt.Errorf("unsupported color %s", v)
			}
			if k == "strokeWidth" && (num(v, -1) < 1 || num(v, -1) > 12) || k == "fontSize" && (num(v, -1) < 7 || num(v, -1) > 65) {
				return fmt.Errorf("unsupported export size %s", v)
			}
			if k == "edgeStyle" && v != "orthogonalEdgeStyle" || (k == "endArrow" || k == "startArrow") && !supportedMarker(v) {
				return fmt.Errorf("unsupported connector style %s", v)
			}
		}
		if c.Value != "" {
			size := num(st["fontSize"], 12)
			lb := generalLabelRect(absRect(c, m), sh, st, size, 1)
			if c.Edge {
				lb = edgeLabelRect(edgePath(c, m), flexCell(c), size)
			}
			if _, e := safeExportLabel(c.Value, st, lb, size, rotationAngle(st)); e != nil {
				return e
			}
		}
	}
	return nil
}

// Only style keys whose geometry or label semantics have been exercised in
// the official General palette are admitted. Never accept arbitrary stencils.
func generalExportStyle(c *Cell, sh, k, v string) bool {
	switch k {
	case "opacity", "fillOpacity", "strokeOpacity":
		return c.Vertex && num(v, -1) >= 0 && num(v, -1) <= 100
	case "opacityGroup":
		return c.Vertex && (v == "0" || v == "1")
	case "rotation":
		return c.Vertex && math.Abs(num(v, 361)) <= 360
	case "direction":
		return c.Vertex && (v == "east" || v == "south" || v == "west" || v == "north")
	case "flipH", "flipV":
		return c.Vertex && (v == "0" || v == "1")
	case "perimeter":
		return sh == "step" && v == "stepPerimeter" || sh == "callout" && v == "calloutPerimeter"
	case "shapeInside":
		return isNewGeneral(sh) && v == "1"
	case "fixedSize":
		return (sh == "step" || sh == "dataStorage") && v == "1"
	case "size":
		return (sh == "step" && styleValue(c.Style, "fixedSize") == "1" || sh == "card" || sh == "callout") && num(v, -1) >= 0
	case "base":
		return sh == "callout" && num(v, -1) >= 0
	case "position":
		return sh == "callout" && num(v, -1) >= 0 && num(v, -1) <= 1
	case "tipX", "tipY":
		return sh == "wedge" && math.Abs(num(v, 5)) <= 4
	case "verticalLabelPosition":
		return sh == "actor" && v == "bottom"
	case "verticalAlign":
		return sh == "actor" && v == "top" && styleValue(c.Style, "verticalLabelPosition") == "bottom"
	case "outlineConnect":
		return sh == "actor" && v == "0"
	case "labelPerimeter":
		return sh == "actor" && v == "1"
	case "defaultLabelBackgroundColor":
		return flexCell(c) && v == "page"
	case "labelPadding":
		return flexCell(c) && v == "0 4"
	}
	return false
}
func svgOpacity(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000000)/1000000, 'f', -1, 64)
}
func colorSVG(v color.NRGBA) string {
	if v.A == 0 {
		return "none"
	}
	return fmt.Sprintf("#%02x%02x%02x", v.R, v.G, v.B)
}
func exportSVG(p *Page, data []byte, r Rect, bg color.NRGBA) ([]byte, error) {
	var b bytes.Buffer
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%s\" height=\"%s\" viewBox=\"%s %s %s %s\" content=\"", fmtNum(r.W), fmtNum(r.H), fmtNum(r.X), fmtNum(r.Y), fmtNum(r.W), fmtNum(r.H))
	xml.EscapeText(&b, data)
	b.WriteString("\">")
	if bg.A != 0 {
		fmt.Fprintf(&b, "<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" fill=\"%s\"/>", fmtNum(r.X), fmtNum(r.Y), fmtNum(r.W), fmtNum(r.H), colorSVG(bg))
	}
	points := func(q []Pt) {
		for _, t := range q {
			fmt.Fprintf(&b, "%s,%s ", fmtNum(t.X), fmtNum(t.Y))
		}
	}
	label := func(lb Rect, size float64, value string, st map[string]string, angle float64) error {
		lines, err := safeExportLabel(value, st, lb, size, angle)
		if err != nil {
			return err
		}
		base := labelStyle{fontBits(st), size, labelColor(st["fontColor"], ink)}
		for i, line := range lines {
			if len(line.glyphs) == 0 {
				continue
			}
			x, y := labelLineOrigin(lb, lines, i, size, alignment(st, "align", "center"), alignment(st, "verticalAlign", "middle"))
			fmt.Fprintf(&b, "<text x=\"%s\" y=\"%s\" font-size=\"%s\" text-anchor=\"start\" font-family=\"sans-serif\" fill=\"%s\" xml:space=\"preserve\"", fmtNum(x), fmtNum(y), fmtNum(size), colorSVG(base.Color))
			if line.width > 0 {
				fmt.Fprintf(&b, " textLength=\"%s\" lengthAdjust=\"spacingAndGlyphs\"", fmtNum(line.width))
			}
			if base.Bits&fontBold != 0 {
				b.WriteString(" font-weight=\"bold\"")
			}
			if base.Bits&fontItalic != 0 {
				b.WriteString(" font-style=\"italic\"")
			}
			decor := []string{}
			if base.Bits&fontUnderline != 0 {
				decor = append(decor, "underline")
			}
			if base.Bits&fontStrike != 0 {
				decor = append(decor, "line-through")
			}
			if len(decor) > 0 {
				fmt.Fprintf(&b, " text-decoration=\"%s\"", strings.Join(decor, " "))
			}
			if angle != 0 {
				fmt.Fprintf(&b, " transform=\"rotate(%s %s %s)\"", fmtNum(angle), fmtNum(lb.X+lb.W/2), fmtNum(lb.Y+lb.H/2))
			}
			b.WriteString(">")
			var content strings.Builder
			for _, glyph := range line.glyphs {
				content.WriteRune(glyph.r)
			}
			xml.EscapeText(&b, []byte(content.String()))
			b.WriteString("</text>")
		}
		return nil
	}
	g := indexGraph(p)
	m := g.cells
	for _, c := range g.order {
		if !g.visible[c.ID] {
			continue
		}
		if c.Edge {
			q := edgePath(c, m)
			if len(q) < 2 {
				continue
			}
			st := styleMap(c.Style)
			stroke := parseColor(st["strokeColor"], ink)
			if flexCell(c) {
				b.WriteString("<polygon points=\"")
				points(flexOutline(q, st, 1))
				fmt.Fprintf(&b, "\" fill=\"%s\" stroke=\"%s\" stroke-width=\"%s\"", colorSVG(parseColor(st["fillColor"], white)), colorSVG(stroke), fmtNum(num(st["strokeWidth"], 1)))
				if st["dashed"] == "1" {
					b.WriteString(" stroke-dasharray=\"6 4\"")
				}
				b.WriteString("/>")
				if c.Value != "" {
					size := num(st["fontSize"], 12)
					if e := label(edgeLabelRect(q, true, size), size, c.Value, st, 0); e != nil {
						return nil, e
					}
				}
				continue
			}
			b.WriteString("<polyline fill=\"none\" points=\"")
			points(q)
			fmt.Fprintf(&b, "\" stroke=\"%s\" stroke-width=\"%s\"", colorSVG(stroke), fmtNum(num(st["strokeWidth"], 1)))
			if st["dashed"] == "1" {
				b.WriteString(" stroke-dasharray=\"6 4\"")
			}
			b.WriteString("/>")
			for _, start := range []bool{true, false} {
				mk := edgeMarker(q, st, start, 1)
				if len(mk.points) == 0 {
					continue
				}
				tag := "polyline"
				if mk.closed {
					tag = "polygon"
				}
				fmt.Fprintf(&b, "<%s points=\"", tag)
				points(mk.points)
				fill := "none"
				if mk.fill {
					fill = colorSVG(stroke)
				}
				fmt.Fprintf(&b, "\" stroke=\"%s\" stroke-width=\"%s\" fill=\"%s\"/>", colorSVG(stroke), fmtNum(num(st["strokeWidth"], 1)), fill)
			}
			if c.Value != "" {
				size := num(st["fontSize"], 12)
				if e := label(edgeLabelRect(q, false, size), size, c.Value, st, 0); e != nil {
					return nil, e
				}
			}
			continue
		}
		if !c.Vertex {
			continue
		}
		r := absRect(c, m)
		st := styleMap(c.Style)
		sh, _ := drawShape(c)
		fill, stroke := parseColor(st["fillColor"], white), parseColor(st["strokeColor"], ink)
		if sh == "text" {
			fill = parseColor(st["fillColor"], transparent)
			stroke = parseColor(st["strokeColor"], transparent)
		}
		overall, fo, so := shapeOpacity(st)
		grouped := overall < 1 && st["opacityGroup"] == "1"
		if grouped {
			fmt.Fprintf(&b, "<g opacity=\"%s\">", svgOpacity(overall))
		} else {
			fo *= overall
			so *= overall
		}
		b.WriteString("<polygon points=\"")
		outline, details := transformedShape(r, sh, st)
		if sh == "actor" {
			outline = actorInk(r, st)
		}
		points(outline)
		fmt.Fprintf(&b, "\" fill=\"%s\" stroke=\"%s\" stroke-width=\"%s\"", colorSVG(fill), colorSVG(stroke), fmtNum(num(st["strokeWidth"], 1)))
		b.WriteString(" stroke-linejoin=\"bevel\"")
		if fo != 1 {
			fmt.Fprintf(&b, " fill-opacity=\"%s\"", svgOpacity(fo))
		}
		if so != 1 {
			fmt.Fprintf(&b, " stroke-opacity=\"%s\"", svgOpacity(so))
		}
		if st["dashed"] == "1" {
			b.WriteString(" stroke-dasharray=\"6 4\"")
		}
		b.WriteString("/>")
		for _, detail := range details {
			b.WriteString("<polyline fill=\"none\" points=\"")
			points(detail)
			fmt.Fprintf(&b, "\" stroke=\"%s\" stroke-width=\"%s\"", colorSVG(stroke), fmtNum(num(st["strokeWidth"], 1)))
			if so != 1 {
				fmt.Fprintf(&b, " stroke-opacity=\"%s\"", svgOpacity(so))
			}
			b.WriteString("/>")
		}
		if grouped {
			b.WriteString("</g>")
		}
		if c.Value != "" {
			size := num(st["fontSize"], 12)
			lb := generalLabelRect(r, sh, st, size, 1)
			if e := label(lb, size, c.Value, st, rotationAngle(st)); e != nil {
				return nil, e
			}
		}
	}
	b.WriteString("</svg>")
	if b.Len() > maxFile {
		return nil, errors.New("SVG too large")
	}
	return b.Bytes(), nil
}
func (s *Session) saveBytes(path string) ([]byte, []byte, error) {
	model, e := s.Doc.marshal()
	if e != nil {
		return nil, nil, e
	}
	name := strings.ToLower(path)
	if strings.HasSuffix(name, ".drawio") || strings.HasSuffix(name, ".dio") || strings.HasSuffix(name, ".xml") {
		return model, model, nil
	}
	if !strings.HasSuffix(name, ".svg") && !strings.HasSuffix(name, ".png") {
		return nil, nil, errors.New("unsupported save extension; use .drawio, .drawio.svg or .drawio.png")
	}
	if e = canExport(s.page()); e != nil {
		return nil, nil, e
	}
	r, e := s.exportRect()
	if e != nil {
		return nil, nil, e
	}
	bg, e := exportBackground(s.page())
	if e != nil {
		return nil, nil, e
	}
	if s.ExportTransparent {
		bg = transparent
	}
	if r.W > 4000 || r.H > 4000 || r.W*r.H > 8000000 {
		return nil, nil, errors.New("image export exceeds raster budget")
	}
	if strings.HasSuffix(name, ".svg") {
		b, e := exportSVG(s.page(), model, r, bg)
		return b, model, e
	}
	im := image.NewNRGBA(image.Rect(0, 0, int(math.Ceil(r.W)), int(math.Ceil(r.H))))
	p := newPainter(im, 1)
	p.rect(Rect{0, 0, r.W + 1, r.H + 1}, bg)
	temp := &Session{Doc: s.Doc, Page: s.Page, Zoom: 1, PanX: -r.X, PanY: -r.Y, Selected: map[string]bool{}, ReadOnly: true}
	drawGraph(p, temp, r.W, r.H, 0, 0)
	var buf bytes.Buffer
	if e = png.Encode(&buf, p.rgba); e != nil {
		return nil, nil, e
	}
	b, e := appendModelPNG(buf.Bytes(), model)
	return b, model, e
}

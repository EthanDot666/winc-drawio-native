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
		r, e := parseXML(data)
		if e != nil {
			return nil, e
		}
		if r.Name.Local != "svg" {
			return data, nil
		}
		v := r.get("content")
		if v == "" {
			return nil, errors.New("SVG does not contain editable Draw.io XML")
		}
		return embeddedSVGModel(v)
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
func bounds(p *Page) Rect {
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
			add(r.X, r.Y)
			add(r.X+r.W, r.Y+r.H)
		} else if c.Edge {
			for _, pt := range edgePath(c, m) {
				add(pt.X, pt.Y)
			}
		}
	}
	return Rect{minX - 24, minY - 24, math.Max(100, maxX-minX+48), math.Max(100, maxY-minY+48)}
}
func canExport(p *Page) error {
	b := p.Model.get("background")
	if (b != "" && b != "none" && b != "#ffffff" && b != "#FFFFFF") || p.Model.get("backgroundImage") != "" || p.Model.get("backgroundGradient") != "" {
		return errors.New("page backgrounds cannot be faithfully image-exported yet; save as .drawio")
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
	for _, k := range strings.Fields("rounded whiteSpace html fillColor strokeColor fontColor fontSize shape text ellipse rhombus triangle hexagon note strokeWidth dashed startArrow endArrow startSize endSize startFill endFill edgeStyle entryX entryY entryDx entryDy exitX exitY exitDx exitDy") {
		allowed[k] = true
	}
	m := cellMap(p)
	for _, c := range cells(p) {
		if c.Vertex {
			if sh, ok := drawShape(c); !ok || isNewGeneral(sh) || lane(c) || c.Relative || !layerCell(g.cells[c.Parent]) {
				return fmt.Errorf("shape %s uses unsupported geometry; save as .drawio instead", c.ID)
			}
		}
		if flexCell(c) {
			return fmt.Errorf("wide arrow %s cannot be faithfully image-exported yet; save as .drawio", c.ID)
		}
		if c.Edge && len(edgePath(c, m)) < 2 {
			return fmt.Errorf("edge %s has unsupported endpoints", c.ID)
		}
		for k, v := range styleMap(c.Style) {
			if !allowed[k] {
				return fmt.Errorf("style %s is not supported in image export; save as .drawio", k)
			}
			if k == "edgeStyle" && v != "orthogonalEdgeStyle" || (k == "endArrow" || k == "startArrow") && !supportedMarker(v) {
				return fmt.Errorf("unsupported connector style %s", v)
			}
		}
		if strings.ContainsAny(c.Value, "<>\n\r") || styleMap(c.Style)["html"] == "1" && strings.Contains(c.Value, "&") || len([]rune(c.Value)) > 500 {
			return errors.New("rich/large text cannot be faithfully exported yet; save as .drawio")
		}
	}
	return nil
}
func colorSVG(v color.NRGBA) string {
	if v.A == 0 {
		return "none"
	}
	return fmt.Sprintf("#%02x%02x%02x", v.R, v.G, v.B)
}
func exportSVG(p *Page, data []byte, r Rect) ([]byte, error) {
	var b bytes.Buffer
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%s\" height=\"%s\" viewBox=\"%s %s %s %s\" content=\"", fmtNum(r.W), fmtNum(r.H), fmtNum(r.X), fmtNum(r.Y), fmtNum(r.W), fmtNum(r.H))
	xml.EscapeText(&b, data)
	b.WriteString("\">")
	points := func(q []Pt) {
		for _, t := range q {
			fmt.Fprintf(&b, "%s,%s ", fmtNum(t.X), fmtNum(t.Y))
		}
	}
	label := func(x, y, size float64, v string, cl color.NRGBA) {
		fmt.Fprintf(&b, "<text x=\"%s\" y=\"%s\" font-size=\"%s\" text-anchor=\"middle\" dominant-baseline=\"middle\" font-family=\"sans-serif\" fill=\"%s\">", fmtNum(x), fmtNum(y), fmtNum(size), colorSVG(cl))
		xml.EscapeText(&b, []byte(v))
		b.WriteString("</text>")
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
				v := q[len(q)/2]
				label(v.X, v.Y-8, num(st["fontSize"], 12), c.Value, parseColor(st["fontColor"], ink))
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
		b.WriteString("<polygon points=\"")
		points(shapePts(r, sh))
		fmt.Fprintf(&b, "\" fill=\"%s\" stroke=\"%s\" stroke-width=\"%s\"", colorSVG(fill), colorSVG(stroke), fmtNum(num(st["strokeWidth"], 1)))
		if st["dashed"] == "1" {
			b.WriteString(" stroke-dasharray=\"6 4\"")
		}
		b.WriteString("/>")
		for _, detail := range shapeDetails(r, sh) {
			b.WriteString("<polyline fill=\"none\" points=\"")
			points(detail)
			fmt.Fprintf(&b, "\" stroke=\"%s\" stroke-width=\"%s\"/>", colorSVG(stroke), fmtNum(num(st["strokeWidth"], 1)))
		}
		if c.Value != "" {
			label(r.X+r.W/2, r.Y+r.H/2, num(st["fontSize"], 12), c.Value, parseColor(st["fontColor"], ink))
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
	r := bounds(s.page())
	if r.W > 4000 || r.H > 4000 || r.W*r.H > 8000000 {
		return nil, nil, errors.New("image export exceeds raster budget")
	}
	if strings.HasSuffix(name, ".svg") {
		b, e := exportSVG(s.page(), model, r)
		return b, model, e
	}
	im := image.NewNRGBA(image.Rect(0, 0, int(math.Ceil(r.W)), int(math.Ceil(r.H))))
	p := newPainter(im, 1)
	p.rect(Rect{0, 0, r.W + 1, r.H + 1}, white)
	temp := &Session{Doc: s.Doc, Page: s.Page, Zoom: 1, PanX: -r.X, PanY: -r.Y, Selected: map[string]bool{}}
	drawGraph(p, temp, r.W, r.H, 0, 0)
	var buf bytes.Buffer
	if e = png.Encode(&buf, im); e != nil {
		return nil, nil, e
	}
	b, e := appendModelPNG(buf.Bytes(), model)
	return b, model, e
}

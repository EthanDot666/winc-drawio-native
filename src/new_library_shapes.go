package main

import "math"

// Independently drawn vector shapes, using the names/style attributes observed
// in actual Classic palette insertions. Only the bounded, tested style subset
// below is eligible for image export; untouched XML remains editable.
type libraryShape struct{ ID, Label, Chinese, Category, Style string }

var newLibraryEntries = []libraryShape{
	{"doubleRect", "Double Rectangle", "双线矩形", "Advanced", "shape=ext;double=1;rounded=0;whiteSpace=wrap;html=1;"},
	{"doubleRound", "Double Rounded Rectangle", "双线圆角矩形", "Advanced", "shape=ext;double=1;rounded=1;whiteSpace=wrap;html=1;"},
	{"doubleEllipse", "Double Ellipse", "双线椭圆", "Advanced", "ellipse;shape=doubleEllipse;whiteSpace=wrap;html=1;"},
	{"cross", "Cross", "十字形", "Advanced", "shape=cross;whiteSpace=wrap;html=1;"},
	{"tee", "Tee", "T 字形", "Advanced", "shape=tee;whiteSpace=wrap;html=1;"},
	{"sumEllipse", "Sum", "求和", "Advanced", "shape=sumEllipse;perimeter=ellipsePerimeter;whiteSpace=wrap;html=1;backgroundOutline=1;"},
	{"lineEllipseH", "Ellipse horizontal divider", "水平分隔椭圆", "Advanced", "shape=lineEllipse;perimeter=ellipsePerimeter;whiteSpace=wrap;html=1;backgroundOutline=1;"},
	{"lineEllipseV", "Ellipse vertical divider", "垂直分隔椭圆", "Advanced", "shape=lineEllipse;line=vertical;perimeter=ellipsePerimeter;whiteSpace=wrap;html=1;backgroundOutline=1;"},
	{"octagon", "Octagon", "八边形", "Basic", "whiteSpace=wrap;html=1;shape=mxgraph.basic.octagon2;align=center;verticalAlign=middle;dx=15;"},
	{"pentagon", "Pentagon", "五边形", "Basic", "whiteSpace=wrap;html=1;shape=mxgraph.basic.pentagon;"},
	{"orthoTriangle", "Orthogonal Triangle", "直角三角形", "Basic", "verticalLabelPosition=bottom;verticalAlign=top;html=1;shape=mxgraph.basic.orthogonal_triangle;labelPerimeter=1;"},
	{"star5", "Star", "五角星", "Basic", "verticalLabelPosition=bottom;verticalAlign=top;html=1;shape=mxgraph.basic.star;labelPerimeter=1;"},
	{"arrowRight", "Arrow Right", "右箭头", "Arrows", "html=1;shadow=0;dashed=0;align=center;verticalAlign=middle;shape=mxgraph.arrows2.arrow;dy=0.6;dx=40;notch=0;"},
	{"arrowLeft", "Arrow Left", "左箭头", "Arrows", "html=1;shadow=0;dashed=0;align=center;verticalAlign=middle;shape=mxgraph.arrows2.arrow;dy=0.6;dx=40;flipH=1;notch=0;legacyAnchorPoints=0;"},
	{"arrowUp", "Arrow Up", "上箭头", "Arrows", "html=1;shadow=0;dashed=0;align=center;verticalAlign=middle;shape=mxgraph.arrows2.arrow;dy=0.6;dx=40;direction=north;notch=0;"},
	{"arrowDown", "Arrow Down", "下箭头", "Arrows", "html=1;shadow=0;dashed=0;align=center;verticalAlign=middle;shape=mxgraph.arrows2.arrow;dy=0.6;dx=40;direction=south;notch=0;"},
	{"arrowChevron", "Chevron Arrow", "燕尾箭头", "Arrows", "html=1;shadow=0;dashed=0;align=center;verticalAlign=middle;shape=mxgraph.arrows2.arrow;dy=0;dx=30;notch=30;"},
	{"arrowTwoWay", "Two Way Arrow", "双向箭头", "Arrows", "html=1;shadow=0;dashed=0;align=center;verticalAlign=middle;shape=mxgraph.arrows2.twoWayArrow;dy=0.6;dx=35;"},
	{"flowTerminator", "Terminator", "开始/结束", "Flowchart", "strokeWidth=2;html=1;shape=mxgraph.flowchart.terminator;whiteSpace=wrap;"},
	{"flowDelay", "Delay", "延迟", "Flowchart", "strokeWidth=2;html=1;shape=mxgraph.flowchart.delay;whiteSpace=wrap;"},
	{"flowOffPage", "Off-Page Reference", "跨页引用", "Flowchart", "verticalLabelPosition=bottom;verticalAlign=top;html=1;shape=offPageConnector;rounded=0;size=0.5;labelPerimeter=1;"},
	{"flowOnPage", "On-Page Reference", "页内引用", "Flowchart", "verticalLabelPosition=bottom;verticalAlign=top;html=1;shape=mxgraph.flowchart.on-page_reference;perimeter=ellipsePerimeter;labelPerimeter=1;"},
	{"flowSort", "Sort", "排序", "Flowchart", "verticalLabelPosition=bottom;verticalAlign=top;html=1;shape=mxgraph.flowchart.sort;labelPerimeter=1;"},
	{"flowExtract", "Extract or Measurement", "提取/测量", "Flowchart", "strokeWidth=2;html=1;shape=mxgraph.flowchart.extract_or_measurement;whiteSpace=wrap;"},
	{"flowMerge", "Merge or Storage", "合并/存储", "Flowchart", "strokeWidth=2;html=1;shape=mxgraph.flowchart.merge_or_storage;whiteSpace=wrap;"},
}

var libraryStyles = func() map[string]string {
	m := make(map[string]string, len(newLibraryEntries))
	for _, e := range newLibraryEntries {
		m[e.ID] = e.Style
	}
	return m
}()

func libraryStyle(id string) string { return libraryStyles[id] }
func isLibraryShape(id string) bool { return libraryStyle(id) != "" }

// Fast classification for hit/edge hot paths: avoid constructing a style map
// on every legacy cell merely to discover it is not a library stencil.
func isLibraryStencil(sh string) bool {
	switch sh {
	case "ext", "doubleEllipse", "cross", "tee", "sumEllipse", "lineEllipse", "mxgraph.basic.octagon2", "mxgraph.basic.pentagon", "mxgraph.basic.orthogonal_triangle", "mxgraph.basic.star", "mxgraph.arrows2.arrow", "mxgraph.arrows2.twoWayArrow", "mxgraph.flowchart.terminator", "mxgraph.flowchart.delay", "offPageConnector", "mxgraph.flowchart.on-page_reference", "mxgraph.flowchart.sort", "mxgraph.flowchart.extract_or_measurement", "mxgraph.flowchart.merge_or_storage":
		return true
	}
	return false
}

func identifyLibraryShape(st map[string]string) string {
	switch st["shape"] {
	case "ext":
		if st["double"] == "1" {
			if st["rounded"] == "1" {
				return "doubleRound"
			}
			return "doubleRect"
		}
	case "doubleEllipse", "cross", "tee", "sumEllipse":
		return st["shape"]
	case "lineEllipse":
		if st["line"] == "vertical" {
			return "lineEllipseV"
		}
		return "lineEllipseH"
	case "mxgraph.basic.octagon2":
		return "octagon"
	case "mxgraph.basic.pentagon":
		return "pentagon"
	case "mxgraph.basic.orthogonal_triangle":
		return "orthoTriangle"
	case "mxgraph.basic.star":
		return "star5"
	case "mxgraph.arrows2.arrow":
		if num(st["notch"], 0) > 0 {
			return "arrowChevron"
		}
		if st["direction"] == "north" {
			return "arrowUp"
		}
		if st["direction"] == "south" {
			return "arrowDown"
		}
		if st["flipH"] == "1" || st["direction"] == "west" {
			return "arrowLeft"
		}
		return "arrowRight"
	case "mxgraph.arrows2.twoWayArrow":
		return "arrowTwoWay"
	case "mxgraph.flowchart.terminator":
		return "flowTerminator"
	case "mxgraph.flowchart.delay":
		return "flowDelay"
	case "offPageConnector":
		return "flowOffPage"
	case "mxgraph.flowchart.on-page_reference":
		return "flowOnPage"
	case "mxgraph.flowchart.sort":
		return "flowSort"
	case "mxgraph.flowchart.extract_or_measurement":
		return "flowExtract"
	case "mxgraph.flowchart.merge_or_storage":
		return "flowMerge"
	}
	return ""
}

func ellipsePoints(r Rect, from, to float64, n int) []Pt {
	q := make([]Pt, n+1)
	for i := range q {
		a := from + (to-from)*float64(i)/float64(n)
		q[i] = Pt{r.X + r.W*(.5+.5*math.Cos(a)), r.Y + r.H*(.5+.5*math.Sin(a))}
	}
	return q
}

func libraryRounded(r Rect, radius float64) []Pt {
	v := min(radius, min(r.W, r.H)*.25)
	var pts []Pt
	for k, cent := range []Pt{{r.X + r.W - v, r.Y + v}, {r.X + r.W - v, r.Y + r.H - v}, {r.X + v, r.Y + r.H - v}, {r.X + v, r.Y + v}} {
		for i := 0; i <= 6; i++ {
			a := (float64(k)-1)*math.Pi/2 + float64(i)*math.Pi/12
			pts = append(pts, Pt{cent.X + math.Cos(a)*v, cent.Y + math.Sin(a)*v})
		}
	}
	return pts
}

func libraryGeometry(r Rect, id string, st map[string]string, scale float64) ([]Pt, [][]Pt) {
	pt := func(u, v float64) Pt { return Pt{r.X + r.W*u, r.Y + r.H*v} }
	inset := func(amount float64) Rect {
		d := min(amount, min(r.W, r.H)/4)
		return Rect{r.X + d, r.Y + d, r.W - 2*d, r.H - 2*d}
	}
	closed := func(p []Pt) []Pt { return append(p, p[0]) }
	circle := func(r Rect) []Pt { return ellipsePoints(r, 0, 2*math.Pi, 48)[:48] }
	switch id {
	case "doubleRect", "doubleRound":
		if id == "doubleRound" {
			return libraryRounded(r, 10*scale), [][]Pt{closed(libraryRounded(inset(3*scale), 7*scale))}
		}
		return rectPts(r), [][]Pt{closed(rectPts(inset(3 * scale)))}
	case "doubleEllipse":
		return circle(r), [][]Pt{closed(circle(inset(3 * scale)))}
	case "cross":
		return []Pt{pt(1./3, 0), pt(2./3, 0), pt(2./3, 1./3), pt(1, 1./3), pt(1, 2./3), pt(2./3, 2./3), pt(2./3, 1), pt(1./3, 1), pt(1./3, 2./3), pt(0, 2./3), pt(0, 1./3), pt(1./3, 1./3)}, nil
	case "tee":
		return []Pt{pt(0, 0), pt(1, 0), pt(1, 1./3), pt(2./3, 1./3), pt(2./3, 1), pt(1./3, 1), pt(1./3, 1./3), pt(0, 1./3)}, nil
	case "sumEllipse":
		return circle(r), [][]Pt{{pt(0, .5), pt(1, .5)}, {pt(.5, 0), pt(.5, 1)}}
	case "lineEllipseH":
		return circle(r), [][]Pt{{pt(0, .5), pt(1, .5)}}
	case "lineEllipseV":
		return circle(r), [][]Pt{{pt(.5, 0), pt(.5, 1)}}
	case "octagon":
		d := min(max(0, num(st["dx"], 15)*scale), min(r.W, r.H)/2)
		x, y := d/max(1e-9, r.W), d/max(1e-9, r.H)
		return []Pt{pt(x, 0), pt(1-x, 0), pt(1, y), pt(1, 1-y), pt(1-x, 1), pt(x, 1), pt(0, 1-y), pt(0, y)}, nil
	case "pentagon":
		return []Pt{pt(.5, 0), pt(1, .38), pt(.81, 1), pt(.19, 1), pt(0, .38)}, nil
	case "orthoTriangle":
		return []Pt{pt(0, 0), pt(1, 1), pt(0, 1)}, nil
	case "star5":
		ps := make([]Pt, 10)
		for i := range ps {
			ang := -math.Pi/2 + float64(i)*math.Pi/5
			radius := .5
			if i%2 == 1 {
				radius = .21
			}
			ps[i] = pt(.5+radius*math.Cos(ang), .5+radius*math.Sin(ang))
		}
		return ps, nil
	case "flowTerminator":
		d := min(r.W/2, r.H/2)
		a := ellipsePoints(Rect{r.X + r.W - 2*d, r.Y, 2 * d, r.H}, -math.Pi/2, math.Pi/2, 24)
		return append(a, ellipsePoints(Rect{r.X, r.Y, 2 * d, r.H}, math.Pi/2, 3*math.Pi/2, 24)...), nil
	case "flowDelay":
		return append([]Pt{pt(0, 0)}, append(ellipsePoints(Rect{r.X, r.Y, r.W, r.H}, -math.Pi/2, math.Pi/2, 24), pt(0, 1))...), nil
	case "flowOffPage":
		v := max(0, min(1, num(st["size"], .5)))
		return []Pt{pt(0, 0), pt(1, 0), pt(1, 1-v), pt(.5, 1), pt(0, 1-v)}, nil
	case "flowOnPage":
		return circle(r), nil
	case "flowSort":
		return shapePts(r, "diamond"), [][]Pt{{pt(0, .5), pt(1, .5)}}
	case "flowExtract":
		return []Pt{pt(.5, 0), pt(1, 1), pt(0, 1)}, nil
	case "flowMerge":
		return []Pt{pt(0, 0), pt(1, 0), pt(.5, 1)}, nil
	case "arrowRight", "arrowLeft", "arrowUp", "arrowDown", "arrowChevron", "arrowTwoWay":
		d := 40.
		if id == "arrowChevron" {
			d = 30
		}
		if id == "arrowTwoWay" {
			d = 35
		}
		x := min(max(0, num(st["dx"], d)*scale)/max(r.W, 1e-9), .49)
		shaft := max(0, min(1, num(st["dy"], .6)))
		y := (1 - shaft) / 2.
		if id == "arrowTwoWay" {
			return []Pt{pt(0, .5), pt(x, 0), pt(x, y), pt(1-x, y), pt(1-x, 0), pt(1, .5), pt(1-x, 1), pt(1-x, 1-y), pt(x, 1-y), pt(x, 1)}, nil
		}
		if id == "arrowChevron" {
			n := min(max(0, num(st["notch"], 30)*scale)/max(r.W, 1e-9), .8)
			return []Pt{pt(0, 0), pt(1-x, 0), pt(1, .5), pt(1-x, 1), pt(0, 1), pt(n, .5)}, nil
		}
		return []Pt{pt(0, y), pt(1-x, y), pt(1-x, 0), pt(1, .5), pt(1-x, 1), pt(1-x, 1-y), pt(0, 1-y)}, nil
	}
	return nil, nil
}

func libraryDefaultGeometry(r Rect, id string) ([]Pt, [][]Pt) {
	st := styleMap(libraryStyle(id))
	orig := directionRect(r, directionAngle(st))
	pts, details := libraryGeometry(orig, id, st, .18)
	transformShapePts(pts, r, st)
	for _, d := range details {
		transformShapePts(d, r, st)
	}
	return pts, details
}

func libraryBottomLabel(sh string, st map[string]string) bool {
	return isLibraryShape(sh) && st["verticalLabelPosition"] == "bottom"
}

// No generic allowlist for stencil attributes: exact official observed values
// are accepted, along with the existing ordinary transform/color/text controls.
func libraryExportStyle(c *Cell, sh, k, v string) bool {
	if !c.Vertex || !isLibraryShape(sh) {
		return false
	}
	st := styleMap(libraryStyle(sh))
	expected, ok := st[k]
	return ok && expected == v
}
func verifiedLibraryStyle(c *Cell, sh string, st map[string]string) bool {
	if !isLibraryShape(sh) {
		return true
	}
	// Require the sampled geometry parameters when present; omit only where
	// official defaults are independently known. Arbitrary altered/unknown
	// stencil controls remain editable but cannot silently become images.
	sample := styleMap(libraryStyle(sh))
	for _, key := range []string{"double", "line", "dx", "dy", "notch", "size", "backgroundOutline", "rounded", "verticalLabelPosition", "labelPerimeter"} {
		expected := sample[key]
		got := st[key]
		if expected != got && got != "" {
			return false
		}
	}
	if sh == "arrowChevron" && st["dy"] != "0" {
		return false
	}
	return true
}

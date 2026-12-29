package main

import (
	"math"
	"strings"
)

// Small static catalog; no downloaded stencils, web process, or raster cache.
var extraShapes = []string{"parallelogram", "cylinder", "document", "trapezoid", "cloud", "cube", "storage", "process"}
var shapeAliases = map[string]string{
	"rect":          "rectangle square box 方框 矩形 正方形",
	"round":         "rounded rectangle rounded box 圆角",
	"ellipse":       "circle oval ellipse 圆形 椭圆",
	"diamond":       "decision rhombus decision diamond 菱形 判断 决策",
	"note":          "note sticky 注释 便笺",
	"text":          "text label textbox 文本 文字",
	"triangle":      "triangle 三角形",
	"hexagon":       "hexagon 六边形",
	"connect":       "edge connector arrow link 连接线 箭头",
	"parallelogram": "parallelogram data input output io 平行四边形 输入 输出 数据",
	"cylinder":      "database cylinder sql datastore 数据库 圆柱 数据存储",
	"document":      "document file paper report 文档 文件",
	"trapezoid":     "trapezium trapezoid manual operation 梯形 手动操作",
	"cloud":         "cloud network cloud storage 云 云朵 网络",
	"cube":          "cube box 3d 立方体 三维 方块",
	"storage":       "internalStorage storage memory internal memory 内部存储 存储器 内存",
	"process":       "process predefined subroutine subprocess 程序 子程序 预定义过程",
	"step":          "step chevron 阶段 步骤 箭形",
	"tape":          "tape paper ribbon wave 磁带 纸带 波带",
	"card":          "card punched card 卡片 穿孔卡",
	"callout":       "callout speech bubble speech 注释 标注 对话框 气泡",
	"wedge":         "wedge callout wedge speech 尖角标注 楔形气泡",
	"actor":         "actor uml actor person user 角色 参与者 演员 人形",
	"dataStorage":   "data storage direct access storage 数据存储 直接存取 存储",
	"container":     "container swimlane 容器", "verticalContainer": "vertical container swimlane 纵向容器 垂直容器", "horizontalContainer": "horizontal container swimlane 横向容器 水平容器", "list": "list stack rows 列表", "listItem": "list item row 列表项 条目",
	"gateOr": "OR gate logic 或门 逻辑或", "gateAnd": "AND gate logic 与门 逻辑与", "flexArrow": "single arrow thick filled block 单向箭头 粗箭头", "flexArrowBoth": "bidirectional arrow thick filled block 双向箭头 粗箭头",
}

func (s *Session) catalog() []string {
	if s.ShapeSearch == "" {
		return uiShapes
	}
	q := strings.Fields(strings.ToLower(strings.TrimSpace(s.ShapeSearch)))
	out := make([]string, 0, len(uiShapes))
	for _, id := range uiShapes {
		n := shapeNames[id]
		hay := strings.ToLower(id + " " + n[0] + " " + n[1] + " " + shapeAliases[id] + categoryTerms(id))
		yes := true
		for _, term := range q {
			if !strings.Contains(hay, term) {
				yes = false
				break
			}
		}
		if yes {
			out = append(out, id)
		}
	}
	return out
}
func (s *Session) shapeColumns() int {
	if s.NativeDescriptors {
		return 3
	}
	return max(3, int((s.leftW()-20)/66))
}
func (s *Session) shapeRows() int { return max(1, int((s.LayoutH+s.chromeOffset()-footerH-110-36)/64)) }
func (s *Session) scrollShapes(d int) {
	rows := s.libraryRows()
	view := s.LayoutH + s.chromeOffset() - footerH - 110 - 36
	s.ShapeScroll = max(0, min(s.libraryMaxScroll(rows, view), s.ShapeScroll+d))
}

func shapeStyle(id string) string {
	if v := libraryStyle(id); v != "" {
		return v
	}
	switch id {
	case "parallelogram":
		return "shape=parallelogram;perimeter=parallelogramPerimeter;shapeInside=1;fixedSize=1;"
	case "cylinder":
		return "shape=cylinder3;boundedLbl=1;backgroundOutline=1;size=15;"
	case "document":
		return "shape=document;boundedLbl=1;"
	case "trapezoid":
		return "shape=trapezoid;perimeter=trapezoidPerimeter;shapeInside=1;fixedSize=1;"
	case "cloud":
		return "ellipse;shape=cloud;perimeter=cloudPerimeter;"
	case "cube":
		return "shape=cube;boundedLbl=1;backgroundOutline=1;darkOpacity=0.05;darkOpacity2=0.1;"
	case "storage":
		return "shape=internalStorage;backgroundOutline=1;"
	case "process":
		return "shape=process;backgroundOutline=1;"
	case "gateOr":
		return "shape=xor;shapeInside=1;"
	case "gateAnd":
		return "shape=or;shapeInside=1;"
	case "step":
		return "shape=step;perimeter=stepPerimeter;shapeInside=1;fixedSize=1;"
	case "tape":
		return "shape=tape;"
	case "card":
		return "shape=card;"
	case "callout":
		return "shape=callout;perimeter=calloutPerimeter;"
	case "wedge":
		return "shape=wedgeCallout;"
	case "actor":
		return "shape=umlActor;verticalLabelPosition=bottom;verticalAlign=top;outlineConnect=0;labelPerimeter=1;"
	case "dataStorage":
		return "shape=dataStorage;shapeInside=1;fixedSize=1;"
	}
	return ""
}
func extendedOutline(r Rect, id string) ([]Pt, bool) {
	if isLibraryShape(id) {
		pts, _ := libraryDefaultGeometry(r, id)
		return pts, true
	}
	if id == "gateOr" || id == "gateAnd" {
		return gateOutline(r, id), true
	}
	if isNewGeneral(id) {
		return generalOutline(r, id)
	}
	x, y, w, h := r.X, r.Y, r.W, r.H
	pt := func(u, v float64) Pt { return Pt{x + w*u, y + h*v} }
	switch id {
	case "parallelogram":
		return []Pt{pt(.16, 0), pt(1, 0), pt(.84, 1), pt(0, 1)}, true
	case "trapezoid":
		return []Pt{pt(.17, 0), pt(.83, 0), pt(1, 1), pt(0, 1)}, true
	case "process", "storage":
		return rectPts(r), true
	case "cube":
		return []Pt{pt(0, 0), pt(.83, 0), pt(1, .24), pt(1, 1), pt(.17, 1), pt(0, .76)}, true
	case "cylinder":
		const n = 14
		var a []Pt
		for i := 0; i <= n; i++ {
			t := math.Pi + float64(i)*math.Pi/n
			a = append(a, pt(.5+.5*math.Cos(t), .16+.16*math.Sin(t)))
		}
		for i := 0; i <= n; i++ {
			t := float64(i) * math.Pi / n
			a = append(a, pt(.5+.5*math.Cos(t), .84+.16*math.Sin(t)))
		}
		return a, true
	case "document":
		a := []Pt{pt(0, 0), pt(1, 0), pt(1, .87)}
		for i := 1; i <= 24; i++ {
			u := 1 - float64(i)/24
			v := .87 + .12*math.Sin(2*math.Pi*u)
			a = append(a, pt(u, v))
		}
		return a, true
	case "cloud":
		// Smooth, scalloped cloud silhouette using a bounded parametric outline.
		a := make([]Pt, 80)
		for i := range a {
			t := 2 * math.Pi * float64(i) / float64(len(a))
			rad := .91 + .085*math.Cos(7*t+.45) + .025*math.Sin(3*t)
			a[i] = pt(.5+.5*rad*math.Cos(t), .5+.5*rad*math.Sin(t))
		}
		return a, true
	}
	return nil, false
}
func shapeDetails(r Rect, id string) [][]Pt {
	if isLibraryShape(id) {
		_, d := libraryDefaultGeometry(r, id)
		return d
	}
	pt := func(u, v float64) Pt { return Pt{r.X + r.W*u, r.Y + r.H*v} }
	switch id {
	case "actor":
		return actorDetails(r)
	case "cylinder":
		a := make([]Pt, 29)
		for i := range a {
			t := 2 * math.Pi * float64(i) / float64(len(a)-1)
			a[i] = pt(.5+.5*math.Cos(t), .16+.16*math.Sin(t))
		}
		return [][]Pt{a}
	case "cube":
		return [][]Pt{{pt(0, 0), pt(.17, .24), pt(1, .24)}, {pt(.17, .24), pt(.17, 1)}}
	case "process":
		return [][]Pt{{pt(.11, 0), pt(.11, 1)}, {pt(.89, 0), pt(.89, 1)}}
	case "storage":
		return [][]Pt{{pt(.25, 0), pt(.25, 1)}, {pt(0, .25), pt(1, .25)}}
	case "note":
		return [][]Pt{{Pt{r.X + r.W - math.Min(16, math.Min(r.W, r.H)/3), r.Y}, Pt{r.X + r.W - math.Min(16, math.Min(r.W, r.H)/3), r.Y + math.Min(16, math.Min(r.W, r.H)/3)}, Pt{r.X + r.W, r.Y + math.Min(16, math.Min(r.W, r.H)/3)}}}
	}
	return nil
}
func rotatePts(pts []Pt, r Rect, deg float64) {
	if deg == 0 {
		return
	}
	a := deg * math.Pi / 180
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	sin, cos := math.Sincos(a)
	for i, q := range pts {
		dx, dy := q.X-cx, q.Y-cy
		pts[i] = Pt{cx + dx*cos - dy*sin, cy + dx*sin + dy*cos}
	}
}

package main

import (
	"errors"
	"math"
	"path/filepath"
	"strconv"
	"strings"
)

// This state belongs to the open tab, not the diagram model, and never
// changes the document's dirty version or XML. It affects subsequent
// staged editable image saves only.
func (s *Session) exportAction(id string) bool {
	switch id {
	case "export:svg", "export:editable-svg", "export:png", "export:editable-png":
		if s.Path == "" || !filepath.IsAbs(s.Path) || s.Remote != nil {
			s.Message = s.tr("Export requires a local source file", "独立导出需要本地源文件")
			return true
		}
		suffix := exportSuffix(id)
		base := filepath.Base(s.Path)
		for _, ext := range []string{".drawio.svg", ".drawio.png", ".drawio.xml", ".drawio", ".dio"} {
			if strings.HasSuffix(strings.ToLower(base), ext) {
				base = base[:len(base)-len(ext)]
				break
			}
		}
		s.Ask = &Ask{Kind: "exportFile", Target: id, Value: base + "-export" + suffix, Page: s.Page, Rev: s.Version}
		return true
	case "openExport":
		s.PropertyTab = "export"
		s.HideFormat = false
		return true
	case "export:drawing":
		s.ExportPaper, s.ExportSelection = false, false
	case "export:paper":
		s.ExportPaper, s.ExportSelection = true, false
	case "export:selection":
		if len(s.Selected) == 0 {
			s.Message = s.tr("Select artwork first", "请先选中图形")
			return true
		}
		s.ExportPaper, s.ExportSelection = false, true
	case "export:transparent":
		s.ExportTransparent = !s.ExportTransparent
	case "export:border":
		s.Ask = &Ask{Kind: "exportBorder", Value: strconv.Itoa(s.ExportBorder), Page: s.Page, Rev: s.Version}
		return true
	default:
		return false
	}
	s.Message = s.tr("Image export options updated", "图像导出选项已更新")
	return true
}
func (s *Session) setExportBorder(v string) bool {
	n, e := strconv.Atoi(strings.TrimSpace(v))
	if e != nil || n < 0 || n > 512 {
		s.Message = s.tr("Border must be 0–512 px", "边距需为 0–512 像素")
		return false
	}
	s.ExportBorder = n
	return true
}
func (s *Session) exportRect() (Rect, error) {
	g, e := s.imageGraph()
	if e != nil {
		return Rect{}, e
	}
	return s.exportRectGraph(g)
}
func (s *Session) exportRectGraph(g *graphIndex) (Rect, error) {
	if s.ExportBorder < 0 || s.ExportBorder > 512 {
		return Rect{}, errors.New("invalid image export border")
	}
	r := drawingBoundsGraph(g)
	if s.ExportPaper {
		// Only one paper sheet at world origin has been implemented. Refuse
		// off-paper objects rather than silently dropping their visual content.
		for _, k := range []string{"pageWidth", "pageHeight", "pageScale"} {
			v := s.page().Model.get(k)
			if v != "" && (num(v, -1) <= 0 || k == "pageScale" && num(v, -1) != 1) {
				return Rect{}, errors.New("unverified paper geometry or page scale")
			}
		}
		paper := paperWorld(s.page())
		if len(g.order) > 0 && (r.X < 0 || r.Y < 0 || r.X+r.W > paper.W || r.Y+r.H > paper.H) {
			return Rect{}, errors.New("objects extend outside the first paper sheet; use drawing crop")
		}
		r = paper
	}
	r = paddedExportRect(r, s.ExportBorder)
	if math.IsNaN(r.W) || math.IsNaN(r.H) || r.W <= 0 || r.H <= 0 || r.W > 4000 || r.H > 4000 || r.W*r.H > 8000000 {
		return Rect{}, errors.New("image export exceeds raster budget")
	}
	return r, nil
}

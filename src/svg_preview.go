package main

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"image/png"
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

const previewLimit = 2 << 20
const drawioDTD = `<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd">`

// Validate the actual saved SVG, not the embedded diagram model. The sole
// recognized declaration is removed without fetching it. Foreign HTML is
// omitted from a switch so that the original SVG fallback text can render.
func safeSVG(data []byte) ([]byte, bool, error) {
	if len(data) > previewLimit || !utf8.Valid(data) {
		return nil, false, errors.New("SVG preview requires UTF-8 and at most 2 MiB")
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	var stack []string
	pendingFallback := map[int]bool{}
	var skip int
	var start, last int64
	var out bytes.Buffer
	stripped := false
	root := false
	count := 0
	imagePixels := int64(0)
	fail := func(msg string) ([]byte, bool, error) { return nil, false, errors.New(msg) }
	for {
		before := d.InputOffset()
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return fail("Invalid SVG XML")
		}
		after := d.InputOffset()
		switch t := tok.(type) {
		case xml.Directive:
			if string(data[before:after]) != drawioDTD || root {
				return fail("External or custom XML declarations are not allowed")
			}
			out.Write(data[last:before])
			last = after
		case xml.ProcInst:
			if t.Target != "xml" || root {
				return fail("XML processing instructions are not allowed")
			}
		case xml.StartElement:
			count++
			if count > 10000 || len(stack) >= 64 {
				return fail("SVG complexity exceeds preview limit")
			}
			name := t.Name.Local
			if len(stack) == 0 {
				if root || name != "svg" || t.Name.Space != "http://www.w3.org/2000/svg" {
					return fail("Expected one SVG root")
				}
				root = true
			}
			if skip > 0 {
				skip++
				stack = append(stack, name)
				continue
			}
			if name == "foreignObject" {
				if len(stack) == 0 || stack[len(stack)-1] != "switch" {
					return fail("SVG foreignObject requires a safe SVG switch fallback")
				}
				pendingFallback[len(stack)] = true
				skip = 1
				start = before
				stripped = true
				stack = append(stack, name)
				continue
			}
			if pendingFallback[len(stack)] && (name == "image" || name == "text" || name == "g" || name == "path") {
				delete(pendingFallback, len(stack))
			}
			if t.Name.Space != "http://www.w3.org/2000/svg" {
				return fail("Unsupported SVG namespace")
			}
			switch strings.ToLower(name) {
			case "script", "iframe", "object", "embed", "feimage", "animate", "animatemotion", "animatetransform", "set", "audio", "video":
				return fail("Active or external SVG media is not allowed")
			}
			for _, a := range t.Attr {
				n := strings.ToLower(a.Name.Local)
				v := strings.TrimSpace(a.Value)
				lower := strings.ToLower(v)
				if len(stack) == 0 && (n == "width" || n == "height") {
					vnum := strings.TrimSuffix(lower, "px")
					if num, err := strconv.ParseFloat(vnum, 64); err == nil && (math.IsNaN(num) || math.IsInf(num, 0) || num <= 0 || num > 100000) {
						return fail("SVG size exceeds limit")
					}
				}

				if n == "href" && !strings.HasPrefix(v, "#") {
					if name != "image" || !strings.HasPrefix(v, "data:image/png;base64,") {
						return fail("External SVG href is not allowed")
					}
					raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(v, "data:image/png;base64,"))
					if err != nil {
						return fail("Invalid embedded PNG")
					}
					cfg, err := png.DecodeConfig(bytes.NewReader(raw))
					if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
						return fail("Embedded PNG exceeds size limit")
					}
					imagePixels += int64(cfg.Width) * int64(cfg.Height)
					if imagePixels > 4000000 {
						return fail("Embedded PNG exceeds total pixel limit")
					}
				}
				if strings.HasPrefix(n, "on") || n == "base" {
					return fail("SVG event handlers and base URLs are not allowed")
				}
				if n == "style" || strings.Contains(lower, "url(") {
					if !safeSVGStyle(lower) {
						return fail("External or escaped CSS references are not allowed")
					}
				}
			}
			stack = append(stack, name)
		case xml.EndElement:
			if len(stack) == 0 {
				return fail("Invalid SVG nesting")
			}
			if skip > 0 {
				skip--
				if skip == 0 {
					out.Write(data[last:start])
					last = after
				}
			}
			if skip == 0 && nameOf(stack) == "switch" && pendingFallback[len(stack)] {
				return fail("SVG switch has no safe fallback")
			}
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if skip == 0 && len(stack) > 0 && stack[len(stack)-1] == "style" && !safeSVGStyle(strings.ToLower(string(t))) {
				return fail("External or escaped CSS references are not allowed")
			}
			if len(stack) == 0 && strings.TrimSpace(string(t)) != "" {
				return fail("Unexpected text outside SVG")
			}
		}
	}
	if !root || len(stack) != 0 {
		return fail("Incomplete SVG")
	}
	out.Write(data[last:])
	return out.Bytes(), stripped, nil
}
func safeSVGStyle(s string) bool {
	if strings.ContainsAny(s, "\\") || strings.Contains(s, "/*") || strings.Contains(s, "@import") || strings.Contains(s, "@font-face") || strings.Contains(s, "javascript:") {
		return false
	}
	for _, v := range strings.Split(s, "url(")[1:] {
		v = strings.TrimSpace(v)
		v = strings.TrimLeft(v, "'\"")
		if !strings.HasPrefix(v, "#") {
			return false
		}
	}
	return true
}
func (s *Server) openSVG(t *Session) {
	for _, r := range s.Requests {
		if r.Tab == t.Tab {
			return
		}
	}
	s.read(t, func(b []byte, e error) {
		if s.Tabs[t.Tab] != t {
			return
		}
		if !t.Preview && !t.InlinePreview {
			return
		}
		f := tabFields(t)
		msg := t.tr("Read-only preview of last saved SVG. Save draw.io edits, then reopen or Refresh. Only the saved image range is shown.", "只读预览上次保存的 SVG。编辑后保存，再重新打开或刷新；只显示已保存的图片范围。")
		nodes := []any{Fields{"type": "button", "id": "refresh", "text": t.tr("Refresh", "刷新")}, Fields{"type": "text", "text": msg}}
		if t.InlinePreview {
			nodes = append([]any{Fields{"type": "button", "id": "return-diagram", "text": t.tr("Return to diagram", "返回绘图")}}, nodes...)
		}
		if e == nil {
			var stripped bool
			b, stripped, e = safeSVG(b)
			if e == nil {
				if stripped {
					nodes = append(nodes, Fields{"type": "text", "text": t.tr("HTML excluded; original SVG fallback may differ.", "已排除 HTML，仅显示原 SVG 后备内容，效果可能不同。")})
				}
				nodes = append(nodes, Fields{"type": "image", "mime": "image/svg+xml", "data": base64.StdEncoding.EncodeToString(b), "alt": "Original saved SVG"})
			}
		}
		if e != nil {
			nodes = append(nodes, Fields{"type": "text", "text": t.tr("Preview unavailable: ", "无法预览：") + e.Error()})
		}
		f["nodes"] = nodes
		s.notify("winc/render", f)
	})
}

func nameOf(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[len(s)-1]
}

// The stable host accepts only default or text view for openFile. Never
// claim that a main action can explicitly select a named file provider.
func (s *Server) openSVGText(p Fields) {
	c := obj(p, "context")
	if str(c, "source") != "menu" {
		return
	}
	path := str(c, "path")
	if path == "" || !strings.HasSuffix(strings.ToLower(path), ".svg") {
		return
	}
	for _, t := range s.Tabs {
		if !t.Preview && strings.EqualFold(t.Path, path) && t.Dirty() {
			t.Message = t.tr("Save diagram edits before opening its source text", "请先保存绘图修改，再打开原始文本")
			s.redraw(t)
			return
		}
	}
	s.notify("winc/openFile", Fields{"path": path, "view": "text"})
}

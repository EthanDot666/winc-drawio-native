package main

import (
	"image/color"
	"math"
	"strconv"
)

// Stable Winc 0.4.408 sends the actual palette as #RRGGBBAA and UI size
// independently of the editor font. Do not read appearance.font.family,
// weight or size as UI typography: those belong to the editor.
type hostAppearance struct {
	palette    chromePalette
	hasPalette bool
	uiSize     float64
}

func hostColor(v any) (color.NRGBA, bool) {
	s, ok := v.(string)
	if !ok || len(s) != 9 || s[0] != '#' {
		return color.NRGBA{}, false
	}
	n, e := strconv.ParseUint(s[1:], 16, 32)
	return color.NRGBA{uint8(n >> 24), uint8(n >> 16), uint8(n >> 8), uint8(n)}, e == nil
}

func opaqueHostColor(c, background color.NRGBA) color.NRGBA {
	return chromeMix(background, c, float64(c.A)/255)
}

// Update fields independently, retaining the last valid snapshot when
// a malformed or partial notification arrives. Unknown fields are ignored.
func (h *hostAppearance) update(p Fields) bool {
	before := *h
	colors := obj(p, "colors")
	bg, ok := hostColor(colors["background"])
	if ok && bg.A == 255 {
		named := []string{"popup", "border", "text", "textMuted", "accent", "selection", "error", "textDim"}
		values := make([]color.NRGBA, len(named))
		valid := true
		for i, k := range named {
			c, ok := hostColor(colors[k])
			if !ok {
				valid = false
				break
			}
			values[i] = opaqueHostColor(c, bg)
		}
		if valid {
			h.palette = chromePalette{background: bg, surface: values[0], backdrop: bg, line: values[1], text: values[2], muted: values[3], accent: values[4], active: values[5], danger: values[6], disabled: values[7]}
			h.hasPalette = true
		}
	}
	// Match the host's actual stable Config::UI_SIZE_RANGE.
	if size, ok := obj(p, "uiFont")["size"].(float64); ok && !math.IsNaN(size) && !math.IsInf(size, 0) && size >= 8 && size <= 24 {
		h.uiSize = size
	}
	return before != *h
}

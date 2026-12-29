package main

import (
	"image/color"
	"math"
)

// A manually selected, locally derived workspace palette. The stable host
// sends no current theme information to canvas helpers. Public Winc 0.4.0
// named theme RGB values are data inputs only, not upstream renderer code;
// all UI shade formulas here are this plugin's own. Document colors, paper,
// swatches, and file export are independent of these settings.
type chromePalette struct {
	background, surface, backdrop, line, text, muted, accent, active, danger, disabled color.NRGBA
}
type chromeBase struct{ frame, card, popup, text, muted, accent, danger uint32 }

var workspaceThemes = map[string]chromeBase{
	"winc-day":   {0xE9EBEF, 0xFBFBFC, 0xFFFFFF, 0x24272E, 0x5C6370, 0x2B66D2, 0xC2373A},
	"winc-paper": {0xEAE6DE, 0xF7F4EE, 0xFCFAF6, 0x2A2824, 0x5F5A52, 0x2A62C8, 0xBB3434},
	"sky":        {0xEBECF0, 0xFFFFFF, 0xFFFFFF, 0x1E1F22, 0x6C707E, 0x3574F0, 0xE55765},
	"paper":      {0xF0F0F0, 0xFFFFFF, 0xFFFFFF, 0x3B3B3B, 0x6E6E6E, 0x005FB8, 0xC72E0F},
	"vermilion":  {0xEFF2F5, 0xFFFFFF, 0xFFFFFF, 0x1F2328, 0x656D76, 0x0969DA, 0xCF222E},
	"mist":       {0xE8E8E9, 0xFAFAFA, 0xFFFFFF, 0x383A42, 0x696C77, 0x4078F2, 0xE45649},
	"veil-snow":  {0xEDEFF2, 0xFCFCFD, 0xFFFFFF, 0x14171C, 0x4C5462, 0x194DA8, 0x831C16},
	"veil-linen": {0xF0ECE4, 0xFDFBF7, 0xFFFFFF, 0x1C1814, 0x574E42, 0x7C4307, 0x801F16},
	"winc-night": {0x15171C, 0x1B1E24, 0x23272E, 0xD4D8DF, 0x959CA8, 0x78AEF2, 0xF07F7F},
	"winc-slate": {0x1E2127, 0x252930, 0x2C3038, 0xCED3DB, 0x99A0AC, 0x7DB2F2, 0xF08585},
	"ink":        {0x101114, 0x181A1E, 0x212328, 0xDFE1E5, 0x8C9098, 0x548AF7, 0xF75464},
	"ember":      {0x313335, 0x2B2B2B, 0x3C3F41, 0xBBBBBB, 0x8C8C8C, 0x589DF6, 0xFF6B68},
	"midnight":   {0x181A1C, 0x121514, 0x1E2022, 0xC0C2C1, 0x8C8E90, 0x3FA2CC, 0xF48771},
	"dusk":       {0x1E2227, 0x282C34, 0x2F343E, 0xABB2BF, 0x929BAB, 0x61AFEF, 0xE06C75},
	"veil-night": {0x0A0B0D, 0x101114, 0x1C1E23, 0xF4F5F8, 0xA8AFBC, 0x8DBBFF, 0xFFBFBF},
	"veil-umber": {0x0D0B09, 0x14110E, 0x221D18, 0xF8F5EF, 0xB8AD9E, 0xF0B463, 0xFFBFB7},
}

func chromeRGB(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}
func chromeMix(a, b color.NRGBA, t float64) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*(1-t) + float64(y)*t)) }
	return color.NRGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
}
func workspacePalette(name string) chromePalette {
	if name == "dark" {
		return chromePalette{chromeRGB(0x26282C), chromeRGB(0x1F2125), chromeRGB(0x35383D), chromeRGB(0x464A50), chromeRGB(0xDEE1E6), chromeRGB(0xA5ACB7), chromeRGB(0x84BCF8), chromeRGB(0x2E4155), chromeRGB(0xF08A82), chromeRGB(0x9299A3)}
	}
	if base, ok := workspaceThemes[name]; ok {
		return paletteFromBase(base)
	}
	return chromePalette{uiBG, white, panel, uiLine, uiDark, muted, uiAccent, activeBG, chromeRGB(0xAD4034), chromeRGB(0xA4ABB3)}
}

// Keep active button text legible even if a theme's accent is intended for
// icons rather than small text. A normal theme foreground is the fallback.
func chromeContrast(a, b color.NRGBA) float64 {
	luminance := func(c color.NRGBA) float64 {
		linear := func(n uint8) float64 {
			v := float64(n) / 255
			if v <= .04045 {
				return v / 12.92
			}
			return math.Pow((v+.055)/1.055, 2.4)
		}
		return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
	}
	x, y := luminance(a), luminance(b)
	return (math.Max(x, y) + .05) / (math.Min(x, y) + .05)
}
func (p chromePalette) activeText() color.NRGBA {
	if chromeContrast(p.accent, p.active) >= 4.5 {
		return p.accent
	}
	return p.text
}

func paletteFromBase(base chromeBase) chromePalette {
	card, frame, surface, fg, muted, accent, danger := chromeRGB(base.card), chromeRGB(base.frame), chromeRGB(base.popup), chromeRGB(base.text), chromeRGB(base.muted), chromeRGB(base.accent), chromeRGB(base.danger)
	return chromePalette{card, surface, frame, chromeMix(card, fg, .18), fg, muted, accent, chromeMix(card, accent, .17), danger, chromeMix(card, fg, .42)}
}

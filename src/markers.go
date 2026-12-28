package main

import (
	"image/color"
	"math"
)

type marker struct {
	points       []Pt
	closed, fill bool
}

func markerShape(kind string, from, to Pt, size float64, filled bool) marker {
	d := math.Hypot(to.X-from.X, to.Y-from.Y)
	if d < .001 || kind == "none" {
		return marker{}
	}
	ux, uy := (to.X-from.X)/d, (to.Y-from.Y)/d
	v := func(back, side float64) Pt { return Pt{to.X - back*ux - side*uy, to.Y - back*uy + side*ux} }
	switch kind {
	case "open":
		return marker{[]Pt{v(size, size*.45), to, v(size, -size*.45)}, false, false}
	case "diamond", "diamondThin":
		w := size * .42
		if kind == "diamondThin" {
			w = size * .25
		}
		return marker{[]Pt{to, v(size*.6, w), v(size*1.2, 0), v(size*.6, -w)}, true, filled}
	case "oval":
		pts := make([]Pt, 20)
		for i := range pts {
			a := float64(i) * 2 * math.Pi / float64(len(pts))
			pts[i] = v(size*.5+math.Cos(a)*size*.5, math.Sin(a)*size*.5)
		}
		return marker{pts, true, filled}
	case "block", "blockThin":
		w := size * .42
		if kind == "blockThin" {
			w = size * .27
		}
		return marker{[]Pt{to, v(size, w), v(size, -w)}, true, filled}
	case "", "classic", "classicThin":
		w := size * .42
		if kind == "classicThin" {
			w = size * .27
		}
		return marker{[]Pt{to, v(size, w), v(size*.7, 0), v(size, -w)}, true, filled}
	default:
		return marker{[]Pt{to, v(size, size*.42), v(size, -size*.42)}, true, filled}
	}
}
func edgeMarker(path []Pt, st map[string]string, start bool, zoom float64) marker {
	if len(path) < 2 {
		return marker{}
	}
	k := "end"
	a, b := path[len(path)-2], path[len(path)-1]
	if start {
		k = "start"
		a, b = path[1], path[0]
	}
	kind := st[k+"Arrow"]
	if kind == "" && start {
		kind = "none"
	}
	size := math.Max(3, math.Min(60, num(st[k+"Size"], 6)+3)) * zoom
	return markerShape(kind, a, b, size, st[k+"Fill"] != "0")
}
func drawMarker(p Painter, m marker, col color.NRGBA, width float64) {
	if m.fill {
		p.poly(m.points, col)
	}
	p.stroke(m.points, math.Max(1, width), col, m.closed, false)
}

func supportedMarker(s string) bool {
	switch s {
	case "", "none", "classic", "classicThin", "block", "blockThin", "open", "diamond", "diamondThin", "oval":
		return true
	}
	return false
}

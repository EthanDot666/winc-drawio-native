package main

import "math"

// The outlines below are independent geometric approximations of the seven
// basic General palette items observed in the official editor. Their source
// style keys/unknown attributes are retained. No vendor stencil is embedded.
var newGeneralShapes = []string{"step", "tape", "card", "callout", "wedge", "actor", "dataStorage"}

func isNewGeneral(sh string) bool {
	switch sh {
	case "step", "tape", "card", "callout", "wedge", "actor", "dataStorage":
		return true
	}
	return false
}
func generalOutline(r Rect, id string) ([]Pt, bool) {
	pt := func(u, v float64) Pt { return Pt{r.X + r.W*u, r.Y + r.H*v} }
	switch id {
	case "step":
		return []Pt{pt(0, 0), pt(.833, 0), pt(1, .5), pt(.833, 1), pt(0, 1), pt(.167, .5)}, true
	case "tape":
		const n = 24
		a := make([]Pt, 0, 2*(n+1))
		for i := 0; i <= n; i++ {
			u := float64(i) / n
			a = append(a, pt(u, .19+.18*math.Sin(2*math.Pi*u)))
		}
		for i := n; i >= 0; i-- {
			u := float64(i) / n
			a = append(a, pt(u, .79+.18*math.Sin(2*math.Pi*u)))
		}
		return a, true
	case "card":
		cut := math.Min(r.W, r.H) * .375
		return []Pt{{r.X + cut, r.Y}, pt(1, 0), pt(1, 1), pt(0, 1), {r.X, r.Y + cut}}, true
	case "callout":
		return []Pt{pt(0, 0), pt(1, 0), pt(1, .625), pt(.667, .625), pt(.5, 1), pt(.5, .625), pt(0, .625)}, true
	case "wedge":
		// The official Wedge Callout's pointer extends below its nominal
		// mxGeometry. It participates in rendering and hit bounds.
		return []Pt{pt(0, 0), pt(1, 0), pt(1, 1), pt(.46, 1), pt(.25, 1.5), pt(.30, 1), pt(0, 1)}, true
	case "dataStorage":
		const n = 24
		a := make([]Pt, 0, 2*(n+1))
		for i := 0; i <= n; i++ {
			v := float64(i) / n
			a = append(a, pt(1-.2*math.Sin(math.Pi*v), v))
		}
		for i := n; i >= 0; i-- {
			v := float64(i) / n
			a = append(a, pt(.2-.2*math.Sin(math.Pi*v), v))
		}
		return a, true
	case "actor":
		// The bounding rectangle defines the actor's hit area and connector
		// anchors, not its ink. The renderer paints only the head and limbs.
		return rectPts(r), true
	}
	return nil, false
}
func actorHead(r Rect) []Pt {
	// Keep the head circular while resizing tall or wide figures.
	rad := math.Min(r.W*.25, r.H*.14)
	cx, cy := r.X+r.W/2, r.Y+rad
	const n = 24
	a := make([]Pt, n)
	for i := range a {
		t := 2 * math.Pi * float64(i) / n
		a[i] = Pt{cx + rad*math.Cos(t), cy + rad*math.Sin(t)}
	}
	return a
}
func actorDetails(r Rect) [][]Pt {
	pt := func(u, v float64) Pt { return Pt{r.X + r.W*u, r.Y + r.H*v} }
	rad := math.Min(r.W*.25, r.H*.14)
	neck := Pt{r.X + r.W/2, r.Y + 2*rad}
	return [][]Pt{{neck, pt(.5, .67)}, {pt(0, .33), pt(1, .33)}, {pt(0, 1), pt(.5, .67), pt(1, 1)}}
}
func actorInk(r Rect, st map[string]string) []Pt {
	orig := directionRect(r, directionAngle(st))
	a := actorHead(orig)
	transformShapePts(a, r, st)
	return a
}
func generalLabelRect(r Rect, sh string, st map[string]string, size float64) Rect {
	box := Rect{r.X + 4, r.Y + 2, math.Max(1, r.W-8), math.Max(1, r.H-4)}
	if sh == "callout" {
		box.H = math.Max(1, r.H*.625-4)
	}
	if sh == "actor" && st["verticalLabelPosition"] == "bottom" {
		w := math.Max(r.W, size*7)
		box = Rect{r.X + (r.W-w)/2, r.Y + r.H + 2, w, size * 1.65}
	}
	if sh == "callout" || sh == "actor" {
		center := rotatePoint(Pt{box.X + box.W/2, box.Y + box.H/2}, r, rotationAngle(st))
		box.X = center.X - box.W/2
		box.Y = center.Y - box.H/2
	}
	return box
}

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Icons are original geometry from this plugin's native renderer. Their
// currentColor masks are tinted and rasterized by Winc at its display DPI.
func nativeShapeIcon(id string) []byte {
	var b bytes.Buffer
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><g fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round" stroke-linecap="round">`)
	a := Rect{3, 5, 18, 14}
	poly := func(points []Pt, closed bool) {
		if len(points) < 2 {
			return
		}
		tag := "polyline"
		if closed {
			tag = "polygon"
		}
		fmt.Fprintf(&b, "<%s points=\"", tag)
		for i, p := range points {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%.2f,%.2f", p.X, p.Y)
		}
		b.WriteString("\"/>")
	}
	switch id {
	case "container", "verticalContainer", "horizontalContainer", "list":
		poly(rectPts(a), true)
		if id == "list" {
			for _, f := range []float64{.25, .5, .75} {
				poly([]Pt{{a.X, a.Y + a.H*f}, {a.X + a.W, a.Y + a.H*f}}, false)
			}
		} else {
			poly(laneDivider(a, styleMap(laneDefaultStyle(id)), .28), false)
		}
	case "listItem":
		poly(rectPts(Rect{3, 8, 18, 8}), true)
		poly([]Pt{{6, 12}, {18, 12}}, false)
	case "text":
		poly([]Pt{{5, 5}, {19, 5}}, false)
		poly([]Pt{{12, 5}, {12, 19}}, false)
	case "actor":
		a = Rect{7, 3, 10, 18}
		poly(actorHead(a), true)
		for _, x := range actorDetails(a) {
			poly(x, false)
		}
	case "flexArrow", "flexArrowBoth":
		poly(flexOutline(flexRectPath(a), styleMap(flexStyle(id)), .4), true)
	case "connect":
		poly([]Pt{{3, 19}, {21, 5}}, false)
		poly([]Pt{{14, 5}, {21, 5}, {20, 12}}, false)
	default:
		if id == "wedge" {
			a.H *= .67
		}
		poly(shapePts(a, id), true)
		for _, x := range shapeDetails(a, id) {
			poly(x, false)
		}
	}
	b.WriteString("</g></svg>\n")
	return b.Bytes()
}
func TestNativeShapeIcons(t *testing.T) {
	for _, id := range uiShapes {
		want := nativeShapeIcon(id)
		for _, root := range []string{"..", "../plugins/native-diagrams"} {
			filename := filepath.Join(root, "icons", "shape", id+".svg")
			if os.Getenv("ND_GENERATE_ICONS") == "1" {
				if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filename, want, 0644); err != nil {
					t.Fatal(err)
				}
			}
			got, e := os.ReadFile(filename)
			if e != nil || !bytes.Equal(got, want) {
				t.Fatal(filename, e)
			}
			n, e := parseXML(got)
			if e != nil || n.Name.Local != "svg" {
				t.Fatal(filename, e)
			}
		}
	}
}

package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/png"
	"net/url"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../tests/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Check exact normalized graph preservation, including metadata that the
// native renderer does not yet implement. The compressed fixture was
// generated independently with Python's raw DEFLATE encoder.
func TestRoundTripComplexFixture(t *testing.T) {
	for _, name := range []string{"roundtrip.drawio", "roundtrip-compressed.drawio"} {
		t.Run(name, func(t *testing.T) {
			original := fixture(t, name)
			d, err := loadDiagram(original)
			if err != nil {
				t.Fatal(err)
			}
			first, second := d.Pages[0], d.Pages[1]
			unchanged := second.Model.bytes()
			originalText := second.Original
			cells := cellMap(first)
			cells["source"].label("更新后的输入")
			expected := first.Model.bytes()
			out, err := d.marshal()
			if err != nil {
				t.Fatal(err)
			}
			reopened, err := loadDiagram(out)
			if err != nil {
				t.Fatal(err)
			}
			if len(reopened.Pages) != 2 || reopened.Root.get("custom") != "preserve" ||
				reopened.Pages[0].Outer.get("name") != "主图" || reopened.Pages[1].Outer.get("id") != "page-details" ||
				!bytes.Equal(expected, reopened.Pages[0].Model.bytes()) ||
				!bytes.Equal(unchanged, reopened.Pages[1].Model.bytes()) || reopened.Pages[1].Original != originalText {
				t.Fatal("page, layer, endpoint, geometry, order, or user metadata lost")
			}
			m := cellMap(reopened.Pages[0])
			if m["source"].Value != "更新后的输入" || m["target"].Outer.get("customField") != "keep me" ||
				m["target"].Outer.get("link") != "data:page/id,page-details" ||
				m["connection"].Source != "source" || m["connection"].Target != "target" ||
				m["hidden"].Parent != "hidden-layer" || m["connection"].G.child("Array") == nil {
				t.Fatal("graph invariant lost")
			}
			s := newSession(1, name, nil)
			if err := s.load(original); err != nil {
				t.Fatal(err)
			}
			for _, ext := range []string{".drawio.svg", ".drawio.png"} {
				result, _, err := s.saveBytes("copy" + ext)
				if err == nil || result != nil {
					t.Fatal("unsupported image export must be refused")
				}
			}
		})
	}
}

func TestEmbeddedPayloadVariants(t *testing.T) {
	raw := fixture(t, "roundtrip-compressed.drawio")
	encoded := url.PathEscape(string(raw))
	var pngBytes bytes.Buffer
	if err := png.Encode(&pngBytes, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	plainPNG := pngBytes.Bytes()
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	_, _ = w.Write([]byte(encoded))
	_ = w.Close()
	for _, tc := range []struct {
		typ, key string
		data     []byte
	}{
		{"tEXt", "mxfile", []byte(encoded)},
		{"zTXt", "mxfile", append([]byte{0}, z.Bytes()...)},
		{"tEXt", "mxGraphModel", []byte(encoded)},
	} {
		d := append([]byte(tc.key+"\x00"), tc.data...)
		image := append(append(append([]byte{}, plainPNG[:33]...), pngChunk(tc.typ, d)...), plainPNG[33:]...)
		model, err := extractModel(image)
		if err != nil || !bytes.Equal(model, raw) {
			t.Fatal(tc.typ, tc.key, err)
		}
	}
	for _, v := range []string{string(raw), encoded, base64.StdEncoding.EncodeToString(raw), base64.StdEncoding.EncodeToString([]byte(encoded))} {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(v))
		svg := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" content=\"" + b.String() + "\"/>")
		model, err := extractModel(svg)
		if err != nil || !bytes.Equal(model, raw) {
			t.Fatal("SVG embedding variant", err)
		}
	}
	if _, err := extractModel(plainPNG); err == nil {
		t.Fatal("plain PNG accepted as diagram")
	}
}

func TestImagePreviewChangesWithLabel(t *testing.T) {
	s := newSession(1, "simple.drawio", nil)
	if err := s.load(nil); err != nil {
		t.Fatal(err)
	}
	id := s.page().addVertex("rect", "OLD", Rect{20, 20, 160, 70})
	for _, ext := range []string{".drawio.png", ".drawio.svg"} {
		cellMap(s.page())[id].label("OLD")
		before, _, err := s.saveBytes("simple" + ext)
		if err != nil {
			t.Fatal(err)
		}
		cellMap(s.page())[id].label("NEW")
		after, _, err := s.saveBytes("simple" + ext)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := extractModel(after)
		if err != nil {
			t.Fatal(err)
		}
		d, err := loadDiagram(raw)
		if err != nil || cellMap(d.Pages[0])[id].Value != "NEW" {
			t.Fatal("stale embedded graph", err)
		}
		if strings.HasSuffix(ext, ".png") {
			a, _ := png.Decode(bytes.NewReader(before))
			b, _ := png.Decode(bytes.NewReader(after))
			changed := false
			for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
				for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
					if a.At(x, y) != b.At(x, y) {
						changed = true
						break
					}
				}
			}
			if !changed {
				t.Fatal("PNG pixels unchanged")
			}
		} else if !bytes.Contains(after, []byte(">NEW</text>")) || bytes.Contains(after, []byte(">OLD</text>")) {
			t.Fatal("SVG artwork was not updated")
		}
	}
}

// The official editor serialized this synthetic file after hiding/showing
// each layer, locking Blocks, moving Upper to back within Signals, and
// moving Signals below Blocks. Capture preservation before changing render
// and hit-testing behavior. See tests/LAYERS.md for the upstream UI oracle.
func TestOfficialLayerStructurePreservation(t *testing.T) {
	raw := fixture(t, "official-layer-locked-reordered.drawio")
	d, err := loadDiagram(raw)
	if err != nil {
		t.Fatal(err)
	}
	p := d.Pages[0]
	expected := p.Model.bytes()
	for i := 0; i < 2; i++ {
		b, err := d.marshal()
		if err != nil {
			t.Fatal(err)
		}
		d, err = loadDiagram(b)
		if err != nil || !bytes.Equal(expected, d.Pages[0].Model.bytes()) {
			t.Fatal("layer tree serialization changed", err)
		}
	}
	p = d.Pages[0]
	var order []string
	for _, n := range p.Model.child("root").Kids {
		if n.Kind == 0 && n.Name.Local == "mxCell" && n.get("parent") == "0" {
			order = append(order, n.get("id"))
			if n.get("id") == "blocks" && styleMap(n.get("style"))["locked"] != "1" {
				t.Fatal("layer lock lost")
			}
		}
	}
	if len(order) != 2 || order[0] != "signals" || order[1] != "blocks" {
		t.Fatal("layer order", order)
	}
	m := cellMap(p)
	e := m["cross"]
	if e == nil || e.Parent != "signals" || e.Source != "fifo" || e.Target != "control" || e.Value != "request" ||
		m["control"].Parent != "group" || m["group"].Parent != "signals" || m["fifo"].Parent != "blocks" {
		t.Fatal("cross-layer metadata or ancestry lost")
	}
	w := explicitWaypoints(e)
	if len(w) != 2 || pointFrom(w[0]) != (Pt{350, 152.5}) || pointFrom(w[1]) != (Pt{350, 145}) {
		t.Fatal("waypoint loss")
	}
}

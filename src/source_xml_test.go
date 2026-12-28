package main

import (
	"bytes"
	"strings"
	"testing"
)

const sourceModel = `<mxfile custom="keep"><diagram id="p" name="Source"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="v" value="Before" vertex="1" parent="1" style="rounded=0;custom=future;"><mxGeometry x="30" y="20" width="120" height="60" as="geometry"/></mxCell><!--keep--></root></mxGraphModel></diagram></mxfile>`

func TestBoundedXMLDialogAndHistory(t *testing.T) {
	s := newSession(1, "source.drawio", nil)
	if e := s.load([]byte(sourceModel)); e != nil {
		t.Fatal(e)
	}
	s.button("sourceXML")
	if s.Ask == nil || s.Ask.Kind != "sourceXML" {
		t.Fatal("source dialog missing")
	}
	initial := s.Ask.Value
	before := s.data()
	for _, invalid := range []string{"", "<mxfile>", `<!DOCTYPE mxfile SYSTEM "https://example.invalid/never"><mxfile/>`, strings.Replace(initial, `id="v"`, `id="1"`, 1), strings.Replace(initial, `id="v"`, `id="v" id="duplicate"`, 1), strings.Replace(initial, `parent="1"`, `parent="v"`, 1), strings.Replace(initial, `parent="1"`, `parent="missing"`, 1), strings.Repeat("x", sourcePromptCap+1), initial + "\n"} {
		if s.applySourceXML(initial, invalid) || s.Dirty() || !bytes.Equal(before, s.data()) || s.Version != 0 {
			t.Fatalf("invalid source changed model: %.80s", invalid)
		}
	}
	changed := strings.Replace(initial, "Before", "After", 1)
	if !s.applySourceXML(initial, changed) || !s.Dirty() || s.Version != 1 || cellMap(s.page())["v"].Value != "After" {
		t.Fatal("valid edit failed", s.Message)
	}
	if s.applySourceXML(initial, strings.Replace(initial, "Before", "Stale", 1)) {
		t.Fatal("stale prompt accepted")
	}
	s.history(false)
	if s.Dirty() || !bytes.Equal(s.data(), before) {
		t.Fatal("undo did not restore source")
	}
	s.history(true)
	if cellMap(s.page())["v"].Value != "After" || !bytes.Contains(s.data(), []byte("custom=future")) || !bytes.Contains(s.data(), []byte("<!--keep-->")) {
		t.Fatal("unknown data lost")
	}
}

func TestXMLLockLargeFormattedAndReload(t *testing.T) {
	s := newSession(1, "source.drawio", nil)
	locked := strings.Replace(sourceModel, "custom=future", "locked=1;custom=future", 1)
	if e := s.load([]byte(locked)); e != nil {
		t.Fatal(e)
	}
	s.button("sourceXML")
	if s.Ask == nil || s.applySourceXML(s.Ask.Value, strings.Replace(s.Ask.Value, "Before", "After", 1)) {
		t.Fatal("locked source edit allowed")
	}
	if e := s.load([]byte(strings.Replace(sourceModel, "<root>", "<root>\n", 1))); e != nil {
		t.Fatal(e)
	}
	s.Ask = nil
	s.button("sourceXML")
	// Node serialization can losslessly escape formatting whitespace into a
	// single line. If so, the prompt must contain that exact serialized model.
	if s.Ask != nil && (strings.ContainsAny(s.Ask.Value, "\r\n") || s.Ask.Value != string(s.data())) {
		t.Fatal("formatted source was not represented losslessly")
	}
	if e := s.load([]byte(strings.Replace(sourceModel, "Before", strings.Repeat("x", sourcePromptCap), 1))); e != nil {
		t.Fatal(e)
	}
	s.Ask = nil
	s.button("sourceXML")
	if s.Ask != nil {
		t.Fatal("oversized source prompt")
	}
	original := s.data()
	for _, invalid := range [][]byte{nil, []byte("<mxfile>"), []byte(strings.Replace(sourceModel, `id="v"`, `id="0"`, 1))} {
		if s.reloadSource(invalid) == nil || !bytes.Equal(s.data(), original) {
			t.Fatal("invalid reload overwrote model")
		}
	}
	if e := s.reloadSource([]byte(strings.Replace(sourceModel, "Before", "Reloaded", 1))); e != nil || s.Dirty() || cellMap(s.page())["v"].Value != "Reloaded" {
		t.Fatal("valid reload failed", e)
	}
}

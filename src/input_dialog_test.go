package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestInputDialogScalarAndControlLimits(t *testing.T) {
	for _, prefix := range []string{"", "资料", "😀😀"} {
		for _, n := range []int{9999, 10000, 10001} {
			value := prefix + strings.Repeat("😀", n-len([]rune(prefix)))
			if got := dialogValueSafe("label", value); got != (n <= 10000) {
				t.Fatalf("wrong Unicode scalar boundary for %d: %t", n, got)
			}
		}
	}
	for _, control := range []string{"\n", "\r\n", "\r", "\t", "\x00", "\x1f", "\x7f", "\u0080", "\u009f", string([]byte{0xff})} {
		if dialogValueSafe("label", "before"+control+"after") {
			t.Fatalf("accepted %q", control)
		}
	}
	if !dialogValueSafe("label", "\u200f\ufffd") {
		t.Fatal("non-Control Unicode rejected")
	}
	if dialogValueSafe("sourceXML", strings.Repeat("😀", sourcePromptCap/4+1)) {
		t.Fatal("source byte cap lost")
	}
	for _, n := range []int{9999, 10000, 10001} {
		if dialogValueSafe("sourceXML", strings.Repeat("x", n)) != (n <= 10000) {
			t.Fatal("wrong XML scalar cap", n)
		}
	}
}
func TestInputDialogResponseUnicode(t *testing.T) {
	for _, raw := range []string{`{"value":"\ud83d\ude00"}`, `{"value":"\ufffd"}`, `{"value":"\\ud800"}`, `{"value":"😀"}`, `{"value":"\"\u0041"}`, `{}`, `null`} {
		if !dialogResponseUnicodeSafe([]byte(raw)) {
			t.Fatalf("valid JSON refused: %q", raw)
		}
	}
	for _, raw := range [][]byte{[]byte(`{"value":"\ud800"}`), []byte(`{"value":"\udfff"}`), []byte(`{"value":"\ud800\u0041"}`), []byte(`{"value":"\ud800\\udc00"}`), []byte("{\"value\":\"\xff\"}"), []byte(`{"value":}`)} {
		if dialogResponseUnicodeSafe(raw) {
			t.Fatalf("invalid Unicode JSON accepted: %q", raw)
		}
	}
}
func TestSourceInputUnsafePreservesModelAndHistory(t *testing.T) {
	for _, invalid := range []string{strings.Repeat("x", 10001), "\t", "\n", "\r\n", "\u0085", strings.Repeat("😀", 4097)} {
		s := newSession(1, "source.drawio", nil)
		if err := s.load([]byte(sourceModel)); err != nil {
			t.Fatal(err)
		}
		before := s.data()
		received := strings.Replace(string(before), "Before", invalid, 1)
		if s.applySourceXML(string(before), received) || s.Dirty() || s.Version != 0 || len(s.Undo) != 0 || len(s.Redo) != 0 || !bytes.Equal(before, s.data()) {
			t.Fatalf("invalid XML altered state: %q", invalid[:min(12, len(invalid))])
		}
	}
	// Valid but >10000 scalars and <16 KiB cannot be a native prefill.
	s := newSession(1, "source.drawio", nil)
	if err := s.load([]byte(strings.Replace(sourceModel, "Before", strings.Repeat("x", 10001), 1))); err != nil {
		t.Fatal(err)
	}
	before := s.data()
	s.askSourceXML()
	if s.Ask != nil || s.Dirty() || !bytes.Equal(s.data(), before) || s.Version != 0 || len(s.Undo) != 0 {
		t.Fatal("unsafe source prefill changed model or opened input")
	}
}

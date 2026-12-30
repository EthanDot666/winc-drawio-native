package main

import (
	"encoding/json"
	"strconv"
	"unicode"
	"unicode/utf8"
)

// Exact Winc 0.4.0 editable_line / MAX_FIELD_TEXT contract: Rust
// chars() counts Unicode scalars, not UTF-8 bytes or UTF-16 code units;
// is_control() covers C0, DEL and C1. Never pass content that the host
// would silently replace or truncate. Source XML retains its separate
// memory cap.
const dialogScalarCap = 10000

func dialogValueSafe(kind, value string) bool {
	if !utf8.ValidString(value) || (kind == "sourceXML" && len(value) > sourcePromptCap) {
		return false
	}
	count := 0
	for _, r := range value {
		count++
		if count > dialogScalarCap || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// Go's encoding/json replaces malformed UTF-8 and isolated UTF-16
// surrogate escapes with U+FFFD. Refuse those responses before decoding
// instead of changing the original model. A real U+FFFD remains valid.
func dialogResponseUnicodeSafe(raw []byte) bool {
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return false
	}
	inString := false
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '"':
			inString = !inString
		case '\\':
			if !inString {
				continue
			}
			i++
			if i >= len(raw) {
				return false
			}
			if raw[i] != 'u' {
				continue
			}
			if i+4 >= len(raw) {
				return false
			}
			v, err := strconv.ParseUint(string(raw[i+1:i+5]), 16, 16)
			if err != nil {
				return false
			}
			i += 4
			if v >= 0xDC00 && v <= 0xDFFF {
				return false
			}
			if v >= 0xD800 && v <= 0xDBFF {
				if i+6 >= len(raw) || raw[i+1] != '\\' || raw[i+2] != 'u' {
					return false
				}
				low, err := strconv.ParseUint(string(raw[i+3:i+7]), 16, 16)
				if err != nil || low < 0xDC00 || low > 0xDFFF {
					return false
				}
				i += 6
			}
		}
	}
	return true
}

func dialogActionDefault(kind string) bool {
	switch kind {
	case "tableSize", "exportFile", "scratchAdd":
		return true
	}
	return false
}

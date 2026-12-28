# Native text acceptance
The official Classic editor at https://app.diagrams.net/ was directly
operated using a synthetic rectangle named Start: B, I, horizontal left,
and vertical top. The selection's visible text became bold italic at the
top left. No code or site asset was copied. The native test fixture
`fixtures/text-basic.drawio` is independently authored synthetic XML.

`text_protocol.py` drives the compiled Linux x64 native helper with the
Winc 0.4.0 canvas and staged file protocols, exercises two font style
bits, left/top alignment, custom color, opens original HTML, cancels,
opens again and edits exactly one substring, saves XML with html=1 and
both style bits, and checks the untouched rotated shape and source file.
`labels_test.go` verifies run formatting, inert script/image behavior,
markup preservation, preview bounds, visual text alignment/rotation and
opaque output. The bitmap in `docs/screenshots/text-format.png` is
from the actual helper frame, not Winc desktop chrome.

Limitations: cell-level formatting is a default inherited by HTML runs;
inline formatting overrides it; no HTML engine or WYSIWYG selection,
inside-HTML size or font family, full CSS/HTML layout, links, images, or
guaranteed styled CJK glyphs. Preview uses bounded run counts, 8 lines,
and a temporary rotation mask <=512k pixels. Large label boxes fall back
to unrotated text. Complex/new inline text styles and multiline/oversized rotation remain
rejected in diagram image export; use ordinary .drawio for original data.

## Bounded package B (v0.25)
Actual official Page-7 test: Latin and Chinese in two lines, whole-label bold, italic, underline, left/top. Official exported single-page XML and seven-page editable SVG/PNG are the three `official-text-lines.drawio*` fixtures. `label_export_test.go` checks exact value/full embedded model, separate SVG line positions/styles, PNG red two-line ink, wrap and explicit unsupported HTML refusal. `source_xml_test.go` checks invalid syntax, duplicate identity/attributes, cycles, dangling IDs, locking, stale source, history and invalid reload. `source_text_protocol.py` drives source dialog, invalid/valid input, undo/redo, dirty reload refusal, staged SVG/PNG, actual reopens and explicit invalid/valid snapshots. The text-interchange screenshot is actual native helper output, not Winc desktop. Source dialog supports serialized single-line model ≤16 KiB; formatted or larger files use ordinary text copy and close/reopen, no real-time synchronization. Only official→native and native→native are confirmed here, not full desktop or reverse file chooser.

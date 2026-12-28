# Style and opacity acceptance

Actual official Classic editor synthetic Start rectangle:
- Overall opacity control set to 55%; original visible style editor
  exposed opacity=55 and opacityGroup=1.
- Independent custom fill/line color pickers operated, with visible source
  fill #FF9B19 and stroke #3299FF.
- Opened the two independent 0–100 opacity dialog controls; the original
  editor's exposed Edit style dialog applied fillOpacity=65 and
  strokeOpacity=40, and the visible fill became lighter. No code copied.

The independently authored synthetic fixture `fixtures/style-overlap.drawio`
contains overlapping cells and a preserved unknown style. The compiled helper
stdio test drives actual Style buttons, confirms both custom colors, all
three opacity values, grouping flag, new dotted line style and rounded
corners in staged XML while the untouched cell and original source remain
unchanged, and checks every rendered alpha byte is 255.
`styles_test.go` verifies premultiplied local group opacity (including
overlapping primitives and reusable mask clearing), independent percentages,
dotted pixels, undo, and read-only protection. Actual helper screenshot:
`docs/screenshots/style-opacity.png`.

Opacity is scoped to cell geometry, not nested layer/group cascades;
large local masks (>512k pixels) fall back to per-primitive blending.
Complex styles including new opacity/line patterns remain blocked for
editable graphic export until faithfully supported; save .drawio instead.

# Page/Diagram view verification

Official Classic editor synthetic Start/Valid fixture was directly edited:
grid spacing 20, grid off, page view toggled, A4 landscape, background
light #E8F1FF. [Actual downloaded XML](fixtures/official-page-settings.drawio)
contains the resulting model attributes, including a light/dark color pair.
Only synthetic drawing data, no private diagram. No source or site asset
copied.

`page_protocol.py` uses the actual downloaded first page and appends a
synthetic second page solely for test purposes. Compiled native helper
exercises grid toggles/spacing, page view, custom solid background,
A3 preset and orientation, exact width/height, undo/redo, fit/zoom/pan,
switches between pages and cancels the second-page grid prompt. It verifies
saved first-page attributes and dark color preservation, untouched
first-page cell XML, untouched second page and original file, and frame
alpha=255. Actual helper screenshot: `docs/screenshots/page-view.png`.

`page_view_test.go` independently verifies official XML attribute
parsing, per-page grid, undo/redo, locked-page protection, no document
mutation through pan/zoom, and bounded rendering of a giant logical
100M×100M page into a 1000×700 frame. Page view is limited to the first
sheet at world origin (objects outside it remain visible/editable).
Nonwhite backgrounds, gradient/image backgrounds and exact page/print
export are not represented in the cropped diagram image exporter.

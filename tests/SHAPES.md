# Original editor general shape and search acceptance
2026-12-28 20:05 UTC+08, actual app.diagrams.net Classic editor on a
synthetic document. Round start goal sent via Feishu before beginning.

Typed database in the search box, pressed Enter; the official editor
returned Cylinder, Data Store, Database variants and tables. Chose the
first Cylinder from search and dragged into a newly added Page-2. Then
dragged General palette parallelogram, document, trapezoid, cloud, cube,
internal storage and process, plus plain text. The live page showed nine
shapes. The general library is scrollable; search filters/returns related
shapes across available libraries. This implementation initially searches
only its bundled native shape catalog, including Chinese/English aliases,
not online shape/image/templates search.

Read actual Settings → Edit diagram XML on Page-2 and downloaded via File
→ Save as → Download. Fixture `fixtures/official-general-shapes.drawio`
contains the previous synthetic connector page and the nine-shape page.
Observed original style identifiers: `shape=cylinder3`, `shape=parallelogram`,
`shape=document`, `shape=trapezoid`, `ellipse;shape=cloud`, `shape=cube`,
`shape=internalStorage`, `shape=process`, `text`. Several original styles
have extra perimeter, fixedSize, boundedLbl, backgroundOutline, size and
shading attributes; preserve them, never silently claim arbitrary original
stencil fidelity. Render recognizable independent geometric primitives and
map inserted shapes to these compatible style identifiers. Verify search,
scroll, click/drop, real fixture rendering and round-trip; keep
complex/approximate image export conservative.

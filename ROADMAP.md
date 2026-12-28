# Native Diagrams development roadmap

Goal: an independent, low-memory native Winc diagram editor with progressively
broader draw.io file compatibility and editing behavior. Do not embed a browser,
Electron, WebView2, a server, Node, or a JVM. Use stable Winc APIs, maintain the
Git history, and make no claim of full parity until demonstrated. The official
online editor is a usability and format reference, not a source of copied code
or branding.

## 2026-12-28 reference session

Opened https://app.diagrams.net/ in the cloud browser, switched to Classic,
clicked Rectangle (inserts a selected shape), dragged it, double-clicked to edit
a label, dragged a diamond from the library, and used the source's hover arrow
to connect it to the diamond. Dragged a connector bend to reroute it. Saved a
synthetic XML file using File → Save as → Download. The generated fixture is
`tests/fixtures/official-editor-connector.drawio`. It has two shapes, one
orthogonal connector, explicit entry coordinates and two waypoints. No user
or company diagram was used.

Observed general shape library, shape search and scratchpad; contextual
Style/Text/Arrange tabs; connection controls, page settings, multiple page
tabs, file export and import menus. Other features require dedicated operation
and acceptance tests as development proceeds.

## Incremental milestones

1. **Core manipulation**: direct insert and drag/drop, selection and eight
   resize handles, quick connection from a shape, anchored routing and explicit
   waypoint editing, undo/redo and actual upstream file fixture.
2. **File & rendering compatibility**: realistic diagram fixture gates,
   hidden layers, group geometry and ordering, common connector styles and
   arrowheads, text alignment/format, exact preserved XML on edits. Unsupported
   image exports must refuse safely, never silently discard data or use stale
   previews. Validate reopening in original editor.
3. **General shapes and library**: additional common primitives, searchable
   library, editable presets/default style, user-defined shape libraries,
   extensible lightweight stencil renderer loaded on demand.
4. **Layout / organization**: layer visibility/order/locking, group/ungroup,
   align/distribute, rotate, z-order, grid/guides, snap, page management,
   nested diagram links, metadata and properties.
5. **Advanced editing and interoperability**: richer text styles, tables,
   swimlanes, images, system clipboard, XML editing sync, import/export
   (PNG/SVG first; PDF/printing as supported), themes, advanced connectors,
   keyboard and accessibility. Winc host integrations only where stable APIs
   actually support them.
6. **Scale / usability**: realistic large diagrams and resource measurement,
   lower allocation count, incremental render/cache/dirty-region strategy,
   robust undo memory caps and lazy assets; compare features against actual
   upstream editing tasks and test on Windows.

Order may change when user feedback or compatibility failures merit priority.
For each stage: operate upstream behavior, test a synthetic fixture, implement
a small independently written increment, add unit and actual protocol tests,
run Winc 0.4.0 check/pack, build Windows/Linux x64, report actual limitations.
Never mutate historical release assets or expose private diagrams. Commit every
verified increment, tag and release when useful; preserve MITNC-1.0 and third
party notices.

## Memory acceptance

Measure helper VmRSS after a representative native frame and repeated edits
on Linux (previous typical 1000x700 helper ~50 MiB). Establish a 1280x800
small/large diagram baseline and record peak allocation/runtime where feasible.
The existing raster limit ~2.4M pixels, bounded history and no additional
runtime are non-negotiable. A larger feature should not silently cause dramatic
RSS growth; investigate and document regressions. Do not imply Linux helper
measurements establish Windows Winc/DWM usage. Real Windows GUI and end-to-end
memory measurements are separate acceptance gates, currently unavailable on
the cloud host.

## 0.3.0 milestone result

Core manipulation increment verified: click insertion, drag/drop, eight resize
handles, grid snapping, quick connector arrows, anchored orthogonal paths,
explicit waypoint manipulation, undo/redo and staged XML save. A real official
web-editor-generated fixture was imported and edited; its output graph XML
was applied using the official Settings → Edit diagram dialog, showing the
changed label and connection. The local file chooser did not open in the cloud
browser; this was an XML model round-trip, not a claim of full file reopen or
embedded image compatibility. Actual Windows Winc GUI tests remain pending.

Native protocol server now reuses one same-size raster across all open tabs
and releases it when the last tab closes. 16 Go tests plus vet, two native
protocol harnesses, and CLI package tests. Benchmark 1280×800 (Linux, 3
iterations, measured allocation bytes/op, not RSS):

| Shape count | Allocate each frame | Reuse frame |
| ---: | ---: | ---: |
| 20 | 5,671,200 | 1,574,610 |
| 200 | 9,224,112 | 5,128,101 |
| 1000 | 8,223,376 | 4,127,306 |

Frame allocation savings ≈ 4,096,000 bytes per same-sized frame. Diagram fit
and viewport culling differ by shape count; compare only within a row.
The real 1000×700 protocol harness observed 37,112 kB helper VmRSS. Separate
Windows/Winc measurements remain necessary.

Next priority: hide and lock layers correctly, preserve groups/z-order and
enhance endpoint and segment manipulation. Continue adding real upstream
fixtures, including complex multi-page diagrams and embedded PNG/SVG.

### Next-stage upstream acceptance case (2026-12-28)

[Layer acceptance gate](tests/LAYERS.md) now records a real Classic editor
interaction and a downloaded fixture. Hiding the connector's owner or hiding
its source endpoint's layer suppressed the connector; showing restored it.
Locked-layer objects remained visible but were excluded from clicks and
marquee selection. Moving a shape backward within the higher layer did not
change cross-layer stacking; reordering layers did. The actual exported
layer lock is `style="locked=1;"`, layer ordering follows root subtree order,
and connector ownership, endpoint IDs, group ancestry and explicit waypoints
were preserved. The next increment must verify native rendering/selection
against these observations, not just parse the XML.

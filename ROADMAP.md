# Native Diagrams development roadmap (bounded three-stage Classic additions, after v0.27.3)

Goal: an independent, low-memory native Winc diagram editor with progressively
broader draw.io file compatibility and editing behavior. Do not embed a browser,
Electron, WebView2, a server, Node, or a JVM. Use stable Winc APIs, maintain the
Git history, and make no claim of full parity until demonstrated. The official
online editor is a usability and format reference, not a source of copied code
or branding.

## Finite follow-up scope approved after v0.27.3

This is not a promise of total draw.io parity. See official [Classic toolbar](https://www.drawio.com/docs/manual/editor/toolbars/) and [local menus](https://www.drawio.com/docs/manual/editor/menus/).

| Stage / control | Supported bounded behavior / acceptance |
|---|---|
| 1: File | Local export SVG/PNG (with or without model, existing conservative scope), source XML, reload and clean SVG preview; explicit Winc instructions for creating/opening/saving. No fake programmatic open/Save As, online share, print, library import or server storage. |
| 1: Edit | Undo/redo, delete with guard, in-tab copy/cut/paste, edit label, select/clear editable direct-layer artwork; a style submenu exposes fill/line colors, shadow and supported connectors. All real actions are disabled or refused for unsafe selections; no placeholder fake commands. |
| 1: View | Left/right toggle, layers/pages, grid/paper view, fit drawing/paper and zoom presets; full canvas hides both sidebars and restores prior visibility; collapse menu row frees 32 logical px (the host window itself does not enter fullscreen). |
| 1: Arrange | Same-parent editable top-level z-order; existing group/ungroup/align/distribute/snap safe subsets. Other layout is stage 3. |
| 1: Settings / Help | Local view options, actual host plugin settings instructions and followed appearance status; no fake theme editor or network call. |
| 1: Toolbar | Original native icons for undo/redo/delete, compact view, fill/line colors, layer order, shadow (ordinary opaque untransformed rectangle only), start/end styles for supported connectors, straight polyline / orthogonal switching while retaining explicit intermediate points and endpoint/anchor IDs. |
| 1: Appearance | Verified installed-plugin-root read-only current Winc appearance, including custom palettes and UI font/size, supported Windows system-mode precedence; manual options remain. Synthetic data and hostile path/size tests, no unrelated configuration scan; theme/font does not change model or image exports. |
| 2 (pending) | Scratchpad, current diagram shapes/styles, and bounded General/Advanced/Basic/Arrows/Flowchart categories. |
| 3 (pending) | Local Insert, bounded table and freehand tools and a constrained automatic layout implementation. No AI Generate, server sharing or implicit network usage. |

Stage 1 stops after actual binary/menu, undo, source round-trip, image, view/DPI, configuration security, four-platform CI and user-facing candidate. Windows Winc GUI acceptance remains separate; no new shape library, table, freehand or automatic layout code enters this round.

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

## 0.4.0 milestone: layers and basic groups

Round goal delivered to the dedicated Feishu group on 2026-12-28 after
Ethan requested round-start notices in the middle of this round. The
real upstream fixture is the acceptance basis; no private diagrams used.

- Hierarchy-aware ephemeral index: inherited visibility/locks, cycle
  protection, layer/subtree stacking and matched hit testing. An edge whose
  owner or attached endpoint is hidden is not drawn; metadata remains.
- Native layer panel: reveal/hide, lock/unlock, active layer, add/rename,
  row scroll and layer stacking. New shapes, connectors and paste use active
  editable layer. Locked connected edges cannot be removed by a cascading
  delete. Group containers do not paint a background. Existing groups move
  with children; basic same-layer sibling grouping/ungrouping preserves
  absolute geometry and external connector IDs; Alt-click accesses children.
  Nested transforms, group scaling and complex group edge geometry remain
  separate future work. Multi-layer/hidden image export refuses safely.
- A synchronous frame shares its hierarchy index across rendering, controls
  and hit-independent chrome, then releases it rather than retaining another
  document model. On Linux 1280×800, 3 iterations: with frame reuse 20 shapes
  1,582,565 B/op; 200 shapes 5,191,362 B/op; 1000 shapes 4,598,813 B/op.
  Compared to 0.3.0's earlier measurements the 1000-shape row is ~11% higher;
  initial naive index implementation consumed ~7.0 MB/op, eliminated by
  sharing one frame index. Frame reuse still saves ~4.096 MB per frame.
- The new tests assert overlap pixel colors and draw order, hide/show and
  undo/redo, hidden source and target, locked click/drag/marquee and cascading
  deletion, group geometry and connection preservation. Native integration
  drives the actual binary and saves its layer edits into the staged XML.
  Windows UI remains unverified.

Next round: connector endpoints, segment edits and supported arrow styles.
Operate the original editor using a synthetic fixture and state specific
acceptance tests before expanding functionality.

Final post-optimization native protocol measurements (1000×700, one
representative run each): core manipulation 37,240 kB VmRSS, layer editing
43,332 kB VmRSS. Actual Windows Winc/DWM not measured.

## 0.5.0 milestone: connector editing

Round start goal delivered to Feishu on 2026-12-28 19:54 UTC+08 before
working on this increment. The original editor was operated again:
reconnect a target to a different rectangle, detach to empty canvas,
shift an orthogonal segment while retaining the free endpoint, then select
a different line-end style. The actual downloaded fixture and observations
are in [connector acceptance tests](tests/CONNECTORS.md).
Native implementation supports selected layer-owned connector endpoints,
disconnect-to-free-point, nearest side midpoint or floating attachment,
long orthogonal segment shift, explicit bend editing, and common start/end
marker presets. The other terminal, edge owner and unrelated metadata remain.
The approximate route retains the existing bends when reconnecting, rather
than claiming exact upstream rerouting; unknown waypoint metadata prevents
segment replacement. Group-owned edge coordinates, self-loop creation,
curve/line-jump and complete marker controls remain future work.
SVG uses shared native marker geometry for supported styles and rejects
unsupported styles; complex layer/image export is still conservative.

25 Go tests plus vet and four actual native stdio harnesses passed; fixture
protocol edited segment, reconnected target and selected open / diamond
markers, saved staged XML while preserving source/edge owner/group parent.
Core 1000×700 Linux VmRSS 37,632 kB; layer test 43,864 kB; connector test
1400×900 45,916 kB. Same-size frame allocation benchmark with reuse
20/200/1000 vertices = 1,582,629 / 5,191,362 / 4,598,824 B/op, unchanged
within measurement variability from 0.4.0. Actual Windows Winc GUI and
total DWM memory still not verified.

Next round: general shape library breadth, search, lightweight stencil
rendering and property defaults. Start each round by sending goals in
Feishu, then continue without waiting for approval.

## 0.6.0 milestone: general shape library and bilingual search
Round goal sent to Feishu 20:04 UTC+08 before implementation. The official
Classic shape search for database returned cylinder and related shapes.
Dragged eight General/search primitives plus text into a new synthetic page;
downloaded the actual two-page sample. [Shape acceptance](tests/SHAPES.md).
Static native catalog now has 17 items, including eight independently
implemented common flowchart/engineering primitives. English and Chinese
aliases, search through the host input, clear, scroll, insert and drag/drop;
no downloaded stencils or additional runtime. Shape contours and interior
geometry are recognizable approximations, not exact all-size mxGraph style
or label/perimeter parity. The original fixture's metadata and first page
are preserved when a native shape is added to its second page. Image export
still refuses unsupported style attributes rather than silently degrade.

28 Go tests, vet, five actual native stdio protocol harnesses, Windows/Linux
x64 builds and Winc 0.4.0 check/pack. Linux 1000×700 helper VmRSS: 39,968 kB
core, 45,996 kB layers, 40,212 kB shape search/insertion. 1400×900 connector
test 47,868 kB. Frame reuse benchmark 20/200/1000 shapes:
1,803,832 / 5,412,720 / 4,820,133 B/op (approximately +0.22 MB/frame from
additional rendered palette icons, still saves the ~4.096 MB raster).
Actual Windows UI and precise total Winc/DWM memory remain unverified.

Next round: align/distribute, z-order within a layer, selection-safe layout.
Continue official UI observation and native acceptance; Feishu goals first.

## 0.7.0 milestone: multi-selection arrangement
Feishu goal sent 20:12 UTC+08 before the round. Directly operated original
Arrange controls on a deliberately uneven group of three differently sized
shapes: top alignment, center distribution, equal-gaps distribution, middle
alignment; downloaded the actual original result. [Arrange acceptance](tests/ARRANGE.md).
Native Arrange implements those axes and both horizontal/vertical
distribution modes, grid snap and stable partition to front/back within
each owning layer. Group/children stay together for sibling reordering;
locked/hidden objects cannot be mutated, and parent and connection metadata
remain intact. Relative, rotated and group-internal layout are conservative
future work. Native spacing toggle remains selected until changed (original
clears it after an operation). Native integration reproduced exact official
saved geometry and retained the original first page. 31 Go tests, vet,
6 compiled stdio protocol harnesses, Winc stable validation and both x64
builds verified.

Linux 1000×700 helper: core 39,788 kB, layers 45,660 kB, shape library
40,092 kB, arrangement 41,088 kB. 1400×900 connector 47,552 kB. With frame
reuse 20/200/1000 shape benchmark ~1,803,960/5,412,693/4,820,144 B/op,
unchanged from v0.6.0 within variability. Windows Winc actual GUI and total
DWM memory still pending.

Next round: improve renderer memory and CPU overhead with concrete
repeatable benchmark, preserving all rendering/interaction compatibility.

## 0.8.0 milestone: renderer allocation and CPU improvements
[Performance details and reproducible benchmark](tests/PERFORMANCE.md).
Feishu goal sent 20:19 UTC+08, profile performed before making changes.
Same cloud host 15× 1280×800 frame benchmark vs tagged v0.7.0: allocations
20/200/1000 shapes reduced 93%/94%/71%; 1000-shape time 20.61→5.56 ms/op,
4.82→1.42 MB/op; 10 actual before/after rendered PNGs pixel-identical and
opaque, preserving the single frame buffer and bounded scratch. Core
1000×700 representative RSS 39,788→31,288 kB; layers 45,660→31,784 kB.
33 Go tests, vet, six actual stdio harnesses, Winc 0.4.0 CLI, both x64
builds verified. This is not a Windows or overall Winc/DWM measurement.

Next round: original editor rotation/flip and geometry constraints, with
safe handling of selected/nested/locked shapes and export fidelity.

## 0.9.0 milestone: basic shape transformations
Round start delivered to Feishu 20:27 UTC+08. Actual original Classic
Arrange interaction angled a parallelogram 30°, horizontally flipped it,
fixed aspect and changed width 120→160 (height 60→80, position retained).
Vertically flipped a document and used "rotate shape only by 90°"; angle
stayed 0°, direction=south, dimensions swapped around center. Downloaded
[actual transform fixture and acceptance](tests/TRANSFORM.md).
Native basic layer-owned shapes follow those exact geometry/style changes:
arbitrary angle, shape-only quarter-turn, flip H/V, fixed-aspect numeric and
handle resizing, transformed hit testing, and rotation-aware connector
anchors. A native stdio harness reproduces the official style map and
geometry exactly; prior page stays unchanged. Text is currently drawn
horizontal despite arbitrary angle; nested group transforms, rotation
handle dragging and advanced perimeter routing are not equivalent yet.
Transformed image export stays conservative; save source as .drawio.

35 Go tests, vet, seven compiled stdio protocol harnesses, Winc 0.4.0
check/pack and Windows/Linux x64 builds. Linux helper RSS transformation
32,656 kB (1000×700); same-layout 1000-shape 1280×800 15x benchmark
1,415,943 B/op and 5.06 ms/op, comparable to v0.8.0 (5.56 ms and 1,415,917
B/op), not Windows Winc/DWM. Maintain the renderer low-memory improvement.

Next round: text style/alignment and basic inline-format rendering while
preserving document data, or native packaging/registry-safe CI groundwork if
user prioritizes marketplace readiness; no public registration submission
without specific authorization.


## 0.10.0 milestone: text formatting and basic rich labels
Round goal delivered to Feishu at 20:37 UTC+08. Actual official Classic
Text interaction: selected a synthetic Start rectangle, applied bold and
italic, then horizontal left and vertical top, visibly placing the text at
the upper-left. Native implementation independently adds B/I/U/S, a custom
hex color input, and all three horizontal and vertical alignments. Inert
HTML preview supports a bounded subset of inline formatting while source
markup (even unsupported tags) remains unchanged unless directly edited;
HTML input shows the original markup and cancellation is non-destructive.
Drawing follows basic shape rotation using a bounded temporary premultiplied
raster with bilinear sampling, without spinning up a browser or using an
extra whole-frame buffer. Excessively large masks fall back to unrotated
preview. Image export remains conservative for styled/complex rich or
rotated content.

38 Go tests, vet, eight live compiled stdio harnesses, Winc stable 0.4.0
check/pack and Windows/Linux x64 builds. Text sample is a synthetic fixture,
not claimed to be an actual official XML download. Linux helper RSS in the
new text protocol 33,212 kB (1000×700); core plain protocol 31,296 kB.
The 1000-shape plain benchmark at 1280×800, 15 iterations, 1,332,298 B/op
and 5.39 ms, compared with v0.9.0 1,415,943 B/op and 5.06 ms. This is an
observed same-host run, not a Windows or total Winc RAM measurement.
Windows GUI and native IME remain untested; screenshot comes from actual
compiled plugin RGBA protocol, excluding Winc desktop chrome.

Next milestone: stable-native Style panel improvements, including
whole-cell opacity and custom fill/stroke color, plus representative official
diagram compatibility checks. Continue rejecting unsupported image
export until proven faithful, and preserve original source attributes.


## 0.11.0 milestone: Style panel color and geometry opacity
Round goal delivered to Feishu 20:45–20:46 UTC+08. Original Classic editor
was operated on the synthetic Start shape: overall opacity 55%, separate
custom color controls (visible fill #FF9B19 and stroke #3299FF), and
0–100 fill/stroke opacity dialogs. The original editor's exposed Edit style
showed opacity=55 and opacityGroup=1, and adding fillOpacity=65 and
strokeOpacity=40 through it changed the visible preview. Native style
widgets edit those properties, custom #RRGGBB or none, solid/dash/dot and
rectangle rounding; original unrelated attributes, markup and font styling
survive, with undo and locked layer protection. New complex style image
export stays conservative.

Opaque frames preserve alpha=255. Grouped cell geometry opacity is drawn
into a premultiplied local RGBA mask, retaining at most 128k pixels of
per-frame scratch capacity, with throwaway masks <=512k pixels and a
per-primitive opacity fallback for larger cells. No whole-frame duplicate,
new runtime, or network access. Ordinary opacity multiplies fill/stroke
opacity; labels keep separate text formatting. Nested-group opacity,
gradient/pattern fills, shadow, complex joins, and high-fidelity formatted
image export are not implemented. Pixel tests verify compositing over
opaque frame, overlapping child primitives, independent alpha, mask reuse,
dotted lines and undo/read-only protection.

41 Go tests and vet, nine live native stdio harnesses, Winc 0.4.0
check/pack, Windows/Linux x64 builds. Linux 1000×700 core helper RSS
31,384 kB; overlapping transparent shapes helper 32,460 kB. At 1280×800
15 iterations 1000 shapes, same-frame reuse plain allocation 1,332,349
B/op, 4.86 ms; 1000 group-opacity shapes 1,477,375 B/op, 8.78 ms.
This validates a specific Linux helper workload, not Windows GUI/RAM.
Native screenshot excludes Winc desktop chrome.

Next round: page format and view controls (page size, background, page
view/grid spacing) guided by actual official Classic interaction, model
attribute preservation, and bounded renderer behavior.


## 0.12.0 milestone: page/diagram view
Round goal delivered to Feishu 20:58 UTC+08. Actual original Classic
operated on synthetic Start/Valid diagram: grid spacing 20, grid off,
page view toggled, A4 landscape selected, #E8F1FF background set. Downloaded
the original editor's generated [page fixture](tests/fixtures/official-page-settings.drawio):
grid=0, gridSize=20, page=1, pageScale=1, pageWidth=1169,
pageHeight=827, background=light-dark(#E8F1FF,#121212).
Native no-selection Diagram panel independently reads and edits page
properties per page, six basic paper presets plus custom size, portrait/
landscape, solid background and preserved valid light/dark pair, grid
and spacing, fit paper/drawing. Grid display now changes the document's
grid attribute and remains in sync after page switch, reload, undo or redo;
zoom/pan/fit only affect view. No whole paper sized buffer: the visible
rectangle and grid are painted directly, with adaptive visible density.
Only first paper at origin is shown, no page tiling or print parity.
Complex background export is blocked pending faithful support.

43 Go tests and vet, ten compiled live stdio harnesses (including real
official fixture plus independently generated second page), Winc 0.4.0
check and pack, Windows/Linux x64 builds. Linux 1000×700 core helper
31,620 kB; page edits 33,484 kB. At 1280×800/15 iterations 1000 shapes:
plain 1,334,548 B/op and 5.52 ms; grouped-opacity 1,479,969 B/op and
9.41 ms. Tests verify giant logical page 100,000,000×100,000,000 can fit
in ordinary 1000×700 frame. These are Linux results only; screenshot from
native protocol, not complete Windows Winc application.

Next round: enrich page tabs (duplicate, move/reorder, safe removal and
navigation), or prioritize general shape library additions based on user
feedback. Reversible document edits must retain independent page data.

## 0.13.0 milestone: page tab management
Round goal delivered to Feishu 21:05 UTC+08. Actual official Classic UI:
duplicate synthetic Page-1, rename Example Copy, Move before original,
remove temporary copy and Ctrl+Z restore it. The [downloaded real
two-page fixture](tests/fixtures/official-pages-copy.drawio) demonstrated
that original duplicate reassigns even the structural root and layer
cell IDs. Native layer recognition now derives from the actual graph
root, rather than parent=0 or parent=1. Checked all such hardcoded uses;
only initializing a new standard blank root/layer retains canonical IDs.
Active layer, insertion, group/ungroup, reordering, connector controls
and conservative image export use the dynamic IDs.

Native Pages panel offers duplicate, rename, move-left/right, page-number
navigation and confirmed removal with undo/redo. Duplication assigns a
new random page ID, fresh non-colliding cell IDs, remaps parent/source/
target and known port references. Source XML, compressed data, unknown
attributes and explicit cross-page links stay unchanged. Unknown custom
references are not automatically migrated; known incoming links or
ambiguous IDs block page deletion, and sole-page deletion is disallowed.
Simple document root metadata, locked document and bare single page
are covered.

46 Go tests and vet, eleven compiled actual native stdio harnesses
including real original copied-page fixture, Winc stable 0.4.0 check and
pack, Windows/Linux x64 build. Linux 1000×700 page operations helper
33,924 kB/core 31,516 kB, 1000 shapes plain 1,334,997 B/op 5.98 ms,
group-opacity 1,480,064 B/op 9.40 ms (1280×800/15x).
Actual Windows GUI not independently tested; screenshot from helper
canvas protocol, not full desktop window.

Next round: stable-compatible packaging/CI and registry-ready layout
preparation, without submitting to an external registry or switching to
nightly. Then broaden general shape library using original-editor synthetic
samples and safe native outline/connection behavior, keeping complex
images/export explicitly conservative.

## 0.14.0 milestone: reproducible releases and Registry preparation
Official Winc Registry specification and schemas were checked at
`fd3fe2b435b58e2e415e23171deda5d56cf9fec2`. Canonical
`plugins/native-diagrams/` contains its own localized descriptions,
project license and original Go/x-image/x-text/font license and patent
notices. The authoritative manifest has separately pinned four-architecture
runtime ZIPs; legacy root manifest retains 0.4.0-compatible combined
Windows/Linux x64 ZIP. Exact package SHA/size and ELF/PE machine headers
are verified, all files sorted and epoch-stamped, Go 1.27.5 and verified
module sums fixed. Local independent rebuild produced byte-identical ZIPs.
Official Winc 0.4.0 Linux x64 CLI check validates both installation layouts.
Local manifest and registration TOML pass the two pinned official schemas.

New read-only GitHub Actions workflow reproduces package bytes twice,
validates the Registry candidate without submitting it, and runs real
native archived helper protocols and Go/official Winc CLI checks on
Linux/Windows x64 and ARM64. Full desktop GUI remains a separate validation.
See BUILD.md. No marketplace submission, no nightly, no license change.

## 0.15.0 milestone: seven additional General shapes
Actual official Classic editor operation produced the synthetic
[three-page fixture](tests/fixtures/official-general-seven.drawio).
The seven added catalog items are Step, Tape, Card, Callout, Wedge
Callout, UML Actor and Data Storage (24 total). Independent native
outlines support fill/stroke opacity, rotation, outline hit and connector
attachment; the actor uses a separate lower label and the wedge tail
extends beyond its nominal rectangle. Source XML and unsupported
shape-specific parameters remain intact. Adjustable shape handles and
precise export for the new shapes are not yet implemented.

49 Go tests and vet; 12 compiled archived helper protocol harnesses
including search, insertion, rotation, opacity, actual connector and
save against the official fixture. Linux extended General harness
observed 33,524 kB RSS (1000×700). On the current host, 1280×800
15-iteration 1000-shape ordinary frame reuse allocates 1,333,866 B/op
and takes 7.09 ms; group opacity 1,479,636 B/op and 13.64 ms.
Timing across different runs is not directly comparable. No Windows
desktop or DWM measurement is claimed. See screenshots in README.

## 0.16.0 milestone: native geometry adjustment
Actually dragged the official Classic palette Step notch, Card cut,
Callout base width and left base/depth, and Wedge pointer, saved the
[real three-page synthetic fixture](tests/fixtures/official-shape-handles.drawio).
Observed Step size=36 (fixedSize=1), Card size=42, Callout base=46,
size=59, position=0.22, Wedge tipX=0.758/tipY=-0.112. The units
match absolute diagram points, base fractions and center-relative tip
fractions respectively. Only verified controls are exposed.
Select an editable layer-direct shape and drag yellow diamonds; live
outline/anchor and render use actual parameters, with zoom/rotation/flip,
one undo step, cancel, no-op clicks and .drawio reopen. Wedge base
outline remains an independent approximation; exact image export and
other shape controls (including ordinary Callout tail tip) are unsupported.
Unrecognized attributes are retained.

51 Go tests and vet, 13 compiled actual archived helper stdio harnesses.
Linux 1000×700 shape-handle scenario observed 36,696 kB RSS;
1000-shape 1280×800 reuse benchmark 1,333,852 B/op, 7.69 ms,
opacity 1,479,161 B/op, 10.54 ms (15 iterations, not a cross-run
speed comparison). The protocol screenshot is not a full Winc desktop.

## 0.17.0 milestone: General logic gates and wide arrows
Actually dragged four General palette shapes into a new official Classic
synthetic page. [Real sample](tests/fixtures/official-logic-arrows.drawio)
demonstrates the historically surprising mapping of General OR to
shape=xor and AND to shape=or, and the two broad arrows as true
shape=flexArrow edge cells with explicit sourcePoint/targetPoint (not
vertices). New native approximate gate polygons support outline
hit/anchors/rotation/labels; straight wide arrows have a closed filled
outline and native reconnect/detach, fill/stroke opacity/labels.
Complex routed wide arrows or unverified head markers fall back to
ordinary connector preview with every source property retained;
no false conversion or precise image export. Both new edge palette
entries generate actual independent editable edge models, support
Chinese aliases, and bounds fitting includes their ink. Total 28 items.

53 Go tests and vet, 14 actual compiled native helper protocol
harnesses; new fixture test edits a gate label and color, colors a broad
arrow and reconnects its target to AND, inserts a genuine free arrow,
and keeps other pages/cells and unknown properties intact.
Linux helper RSS 33,952 kB; normal 1000-shape reused frame at 1280×800
1,339,333 B/op and 5.36 ms, opacity scenario 1,484,747 B/op and
8.50 ms (15 iterations, timings not a controlled cross-release comparison).
Full Windows GUI/DWM still unverified.

## 0.18.0 milestone: General container and list models
Actual official Classic UI creation and nested drop operations produced
[the fifth synthetic page](tests/fixtures/official-containers-list.drawio):
three simple swimlane containers, each with one child, and a List
whose 4th real text row was appended via drag and whose parent grew 30pt.
Dragging a Vertical Container by title moved its ellipse without child
coordinate rewrites. The observed keys are swimlane/startSize=0,
default top header (23pt), horizontal=0 left header, and explicit
stackLayout with 30pt headers/rows and compatible resizeParent options.

Native canvas draws the parent and header with child-relative geometry;
parent move, undo/redo, nested simple shape insertion, row label editing,
new List template and canonical List Item append are implemented. Unknown
and unsafe layout properties refuse append rather than guess, container/
managed row resizing and direct row removal remain disabled. Imported
collapsed swimlanes hide descendants without discarding data; folding
controls and broader layout/reorder/transforms remain future work.
Nested explicit routes are parent-local and follow translation; image
export is conservative. List row connection constraints include east/west.

56 Go tests and vet; 15 archived actual native helper protocol harnesses.
Linux 1000×700 edited fixture helper 36,516 kB RSS. Ordinary 1000-shape
1280×800 frame reuse benchmark 1,339,718 B/op and 5.51 ms; opacity
1,484,761 B/op and 9.87 ms (15 iterations, not controlled comparison).
No independent full Windows Winc GUI or DWM measurement.

## 0.19.0 milestone: verified stack List row management
Actually reordered Item 1 after Item 3, resized that row 30→55pt,
deleted Item 2, and widened a row 140→190pt in the original General
List editor. [Official edited sample](tests/fixtures/official-list-edited.drawio)
shows preserved surviving IDs, physical XML sibling order, y coordinates
30/60/115, shared 190pt width and parent 145pt height. Independent native
implementation matches these exact dimensions and IDs in a unit test.

Same-list row drag with insertion line, bottom/right handles and Arrange
width/height fields, canonical sibling reflow and one-step undo/redo are
implemented. Only verified untransformed compatible stacks (including
variable row heights) are edited: cross-list drop is no-op; parent
resize, unknown layout and arbitrary row X/Y remain unsupported.
Deletion refuses last remaining row, noncanonical/locked layout,
incident edges and recognizable references in XML, including other
decoded pages, rather than losing linked data. Original row/edge
identities and unknown XML remain intact; other elements keep their order.
List append remains valid after varying height or width.

59 Go tests and vet, 16 packaged native stdio protocol harnesses.
New native event regression independently reproduces official order,
height and width with drag and delete, undo/redo and untouched pages.
Linux 1000×700 List edits observed 35,288 kB RSS; 1000-shape 1280×800
reused frame 1,339,347 B/op and 5.28 ms; opacity 1,484,758 B/op and
13.31 ms (15 iterations, uncontrolled timing comparison).
No full desktop Winc or Windows DWM measurement.

## 0.20.0 milestone: container fold/expand and display-only projection
Official Classic UI controls actually folded all four General containers
using their visible SVG hit target, producing
[all-folded fixture](tests/fixtures/official-folded-containers.drawio).
Original first-fold dimensions: plain 90×84; Vertical 137×26;
Horizontal 32×147; List 54×30. Moving the folded List by 70×41 then
expanding preserved the new origin 528,489, its 190×145 expanded
dimensions, and alternate 54×30. Actual external Item 1→Horizontal
Container connection was added before folding again; source ID and
complete edge XML remain unchanged while its visible endpoint projects
to the collapsed List. Compare [expanded](tests/fixtures/official-fold-moved-expanded.drawio)
and [folded-with-link](tests/fixtures/official-fold-connected.drawio).

Native +/- icon and Arrange command exchange valid alternateBounds
dimensions using original exact numeric strings, preserve current
position and unknown attributes, update alternate x/y on parent move
or arrangement, and hide/restore existing descendants. First-fold
caption size without stored alternate is an independent approximation.
Visible folded ancestor projection is limited to verified simple
orthogonal layer-direct links with no custom waypoints and compatible
terminal constraints; explicitly hidden endpoint/layer, internal
self-projection and unverified routes remain hidden. Proxy edges are
read-only until expanded; no source/target XML mutation.
Malformed/unsupported alternate geometry and locked containers refuse
toggle. Expanded canonical lists remain editable with valid alternate
geometry. No exact export, complicated nested fold routing or full
automatic layout claimed.

63 Go tests/vet and 17 actual archived helper stdio harnesses, including
new actual connected-fold fixture move, repeated icon toggles, four
container expansions, undo/redo, staged save and full protocol reopen.
Linux helper 36,776 kB RSS; 1000-shape 1280×800 frame reuse 1,339,372
B/op and 6.43ms, opacity 1,484,759 B/op and 11.04ms (15 iterations).
Desktop Windows GUI/DWM not independently measured.

## 0.21 editable image export

Actual official Export as SVG/PNG with Include a copy of my diagram and All pages produced a current Page-3 visual plus all five XML pages. The SVG uses a fixed SVG 1.1 declaration with content XML; PNG uses URI-encoded mxfile tEXt before IDAT. Native import reads just the metadata and never opens external SVG resources. The verified General outlines, adjusted controls, actor, gates and straight wide edges now share geometry in native SVG/PNG export; exported visible bounds include the wedge tip, marker and actor label. Complex or unknown styles continue to refuse. Native protocol verifies both real official formats, staged native outputs, untouched original file, and actual native reopen. Official reverse-open cloud file chooser did not complete, and no claim of pixel-identical drawing or Windows full UI is made. Next: conservative style export extension (opacity, grouped compositing, transforms) using verified visual and model samples.

## 0.22 styled editable export

Official Page-6 via Edit style: overlapping blue rectangle and 25° rotated 8pt outline with opacityGroup=1, 55/65/40%; and Step direction south, both mirrors, 15° rotation, 70/80/85% independent opacity. Actual official SVG and PNG retained all six pages. SVG group opacity=.55; separate shape fill=.65/stroke=.4; rotated label outside group. Step effective fill=.56/stroke=.595. Native export follows that geometry/alpha semantics, with rotated label bounds and single closed-outline coverage mask. Six interior/overlap/stroke pixels sampled in real official PNG are within 5 levels each; label covariance verifies positive orientation. Complex or oversized groups, rich or wrapped rotated text, translucent dashed and edge styles are refused. Exact anti-alias/font parity remains unsupported. Next: official nonwhite/transparent background, crop and border options.

## 0.23 export options and feature freeze

Official Page-6 yellow light background with 13px border: diagram 370×296→396×322, transparent checkbox overrides visual background but preserves model; first pixel opaque (255,242,204,255) vs transparent (0,0,0,0); orange fill alpha about 91. Paper SVG is 1195×853 with no background rectangle. Native no-selection Export panel toggles drawing/paper and transparency, validates 0–512px border, retains full model/version, correct premultiplied transparent PNG and rotated label blending. Paper mode refuses off-sheet geometry and unverified scale. Native staged saves/reopens; raster cap intact. See RELEASE-1.0-CHECKLIST.md for finite acceptance scope and explicit stop condition.

## 0.24 bounded package A: daily editing loop

Actual official Page-1 marquee selected two vertices and one connector, Edit Copy/Paste produced fresh IDs, internal endpoints and shared waypoint offset; fixture preserved. Native tab-local clipboard auto-includes compatible internal edges, fresh globally unused IDs for paste, same offset for all absolute geometry, preserved label offsets, safe cut-refusal across outside links/lock/unknown references, and bounded clipboard size. A fixed independently-created 12-node, 2-layer/2-page workflow runs actual UI protocol selection, copy/cut/paste, nudge, protected delete, orthogonal reconnect, connector delete, undo/redo and reopen. Copy of complex groups or crossed layers remains explicit refusal. Package A safe subset complete; B basic text/XML and true format interchange, C export/release qualification remain. No new shape scope.

## 0.25 bounded package B: text and source interoperability

Actual official Classic Page-7 created a synthetic rectangle, entered Start plus a line break and Chinese, selected whole-label B/I/U and left/top; the real XML is `fontStyle=7;align=left;verticalAlign=top; value=Start<div>验证流程</div>`. Official single-page XML and seven-page editable SVG/PNG downloaded and tested without external content. The helper previously merged the first div line; now basic attribute-free div/br labels have the same bounded line layout in SVG and PNG, with whole-label style/color/size/alignment and conservative refusal of overflow or complex inline HTML. Winc stable native source dialog for serialized single-line XML ≤16 KiB validates exact revision, locks, syntax, duplicate IDs/attributes and cell ancestry/references; valid changes undo/redo, invalid changes leave the tab unchanged. Large/formatted source editing uses explicit ordinary XML copies with diagram tab closed; clean Reload validates fresh staged content, with no concurrent live sync claim. UI fixed light, no extra shape library. Actual Windows Winc GUI and native output reopened in original draw.io/VS Code remain package C; no new shape round.

## 0.26 final bounded package C (feature freeze)
Official selected Vertical Container export and full expanded seven-page container/list PNG generated through real Classic UI. Selection-only original SVG was 228×228 with 13px margin, header white and body transparent; its embedded source was one selected page, while this project explicitly keeps all model pages and hidden/unselected cells. The native filtered order produces the same selected crop, header/body alpha samples agree, multilayer and direct group artwork match layer order, hidden endpoint suppression preserves model, and basic parent/child geometry, canonical lists, actual connector and text are preserved. Unknown visible styles, complex routes/geometry/relative ports, folded projection or unsupported parent transformations are rejected rather than flattened. Native synthetic SVG/PNG actually opened through original File → Open from URL with the seven IDs, 10 shapes/1 connector on Page-5, SVG List Item edit/undo, PNG selectable Item 1→Horizontal Container and bilingual Page-7. See QUALIFICATION.md. No more feature rounds; this is a pre-release candidate until real Windows Winc GUI and original VS Code checks pass, with only verified bugfixes thereafter.

## 0.29.0 bounded stage 2: reusable libraries and verified everyday shapes

Actual Classic UI: expanded General, Advanced, Basic, Arrows, Flowchart; clicked In this diagram to add a second object with a reused style; added a selected rectangle through Scratchpad +; exported a synthetic 36-object XML with its actual styles. No upstream stencil code, artwork or service is bundled. The native palette now has 58 distinct selectable IDs (33 previously supported, plus the 25 below). Groups reuse applicable earlier IDs; independently scroll the left panel; expand/collapse sections; search shape/category in English or Chinese. Only visible glyphs are painted. Compact compatibility mode also exposes these sections, using host native controls and click-to-place.

| Category | Newly verified native shapes (actual original-style XML) |
|---|---|
| Advanced | Double Rectangle, Double Rounded Rectangle, Double Ellipse, Cross, Tee, Sum, horizontal and vertical divider ellipse |
| Basic | Octagon, Pentagon, Orthogonal Triangle, Star |
| Arrows | Arrow Right/Left/Up/Down, Chevron Arrow, Two Way Arrow |
| Flowchart | Terminator, Delay, Off-page Reference, On-page Reference, Sort, Extract or Measurement, Merge or Storage |
| General | Existing 33 reusable General palette shapes and connector/container tools retained unchanged |

The five categories are an intentionally finite subset of the official menus (which contain many more advanced diagrams/stencils). Unsupported examples include complex pools, tree/mindmap/orgchart auto-layout, arbitrary SVG/custom stencils and pattern fills, extra stars, decorative faces, detailed 3D and bend/multi-direction arrows, collate, manual input, display, multi-document and loop-limit stencils; their original XML is preserved rather than falsely interpreted. Existing standard shapes are also available in appropriate categories as equivalent native tools, not claimed to be pixel-identical alternative stencils. Newly added shape outlines are independently authored, with measured representative geometry, not pixel-identical. Arbitrary unsupported geometry knobs are refused for image export. Each new shape is tested for visible colored PNG and SVG geometry, exact model embedding, DPI2 outline, link and undo/redo. Synthetic official and native editable samples are under `tests/qualification/`.

Scratchpad: explicit + saves a legal selected subgraph under a chosen name; drag selected artwork into the expanded Scratchpad without moving the document. Click or drag a saved item to insert fresh IDs and translate geometry and internal edge routes. Edit (pencil) supports rename, move up/down, confirmed remove; no document version/dirty change for store operations. The local bounded stash is independent of the source document; it contains exactly the selected plain cells (including their explicitly selected text), not full pages. Limit 32 entries, 100 cells and 128 KiB each, 1 MiB serialized total. No upload/network access. Stable 0.4.0 has no plugin-specific storage API, so only after own installed plugin cwd/executable and manifest ID are verified, storage uses `data/dot.drawio-native-data/scratchpad.json` (where `data` is the active Winc data root, including installed/portable). This is outside the plugin replacement directory. It refuses symlink/reparse paths, failed or stale concurrent writes and malformed files; a crash can leave a lock that is not deleted automatically. If the verified host root cannot be identified, storage is session-only with an explicit notice. Complex groups, object wrappers, locked/hidden children, crossing connectors, source references and unknown/custom resources/styles are refused. Use `.drawio` source for complex diagrams.

In this diagram: at most 48 deduplicated, visible/editable native style templates for the current page, excludes hidden/locked, unsupported geometry and linked resources; no original label, hidden page content, identity or custom metadata is copied. Click or drag inserts blank-label fresh shapes or freestanding connectors. Templates are in-memory and never added to Scratchpad implicitly.

Stage 3 remains separately bounded (Insert, table, freehand, safe local layout). No full library or network AI claim, and no automatic registry submission. Windows actual GUI retry remains required.


## 0.30.0 final bounded stage 3: local drawing tools

The actual original Classic UI was operated with a synthetic blank document. Its 3×3 table used a table parent, tableRow nodes, partialRectangle cells and relative alternateBounds; the Freehand stroke used a raw-deflate/base64 compressed path stencil; the vertical directed-flow example retained node dimensions and aligned centers with a 30px rank gap. The independently written native implementations accept only the verified safe subsets. Official fixtures and native editable SVG fixtures are in tests/qualification.

| Finite stage | Implemented native subset | Deliberately outside this scope |
|---|---|---|
| 1, 0.28.0 | Six local menus, toolbar, zoom, history, same-layer z-order, common colors and rectangular shadow, basic connectors, workspace/sidebar controls, followed appearance | Host-controlled file operations, full upstream commands, online services |
| 2, 0.29.0 | Five finite searchable categories, 58 native shape IDs, safe explicit local Scratchpad, anonymous current-page style reuse, independent scrolling/gestures | All original stencils, arbitrary complex groups/resources, cross-document implicit data capture |
| 3, 0.30.0 | Insert/Shapes, standard rectangular editable table (1–12 rows and columns, simple cell labels, guarded row/column operations, whole-table move/delete), bounded open freehand path (512 points, editable image export), deterministic horizontal/vertical flow and tree layouts with one undo | Complex merged/irregular tables, externally referenced or locked structures, arbitrary stencil programs/Brush, polygon drawing, cycles or ambiguous trees, unsafe explicit edge routing, clouds/templates, external imports, original full layout engine, AI generation and networking |

Table and freehand are real native model objects rather than flattened images. Unknown XML survives normal source saves; unsupported exact image export and unsafe structural mutations fail closed. Layout is restricted to eligible ordinary top-level nodes in one layer (selected graph or current editable layer), with 500 nodes / 2000 edges at most. Explicit routes are retained only when a common endpoint translation is safe. The packed-helper protocol drives the exposed toolbar, actual pointer gestures and staged saves, with exact model identity checks in SVG/PNG and untouched input files.

Candidate only: actual Windows Winc desktop retesting, original VS Code extension GUI interoperability and supported export comparisons remain. No autonomous fourth feature stage; subsequent work is user-tested fixes and stable-host maintenance rather than adding unlimited tools or claiming full draw.io equivalence.


## 1.0.0 stable acceptance and maintenance

The Windows user explicitly accepted 0.30.3 on 2026-12-29 and requested 1.0.0. This is a release-metadata/documentation update only; the native executable source and payloads are unchanged. The actual original web-editor reverse-open checks described in QUALIFICATION.md were performed on public synthetic fixtures; original VS Code extension reverse-open and separate Windows memory measurement are not independently confirmed. The bounded feature matrix and conservative file/geometry guards remain in force. No more autonomous feature rounds, no claim of complete draw.io equivalence, no marketplace PR. Only verified bug fixes and stable-host maintenance follow 1.0.0.

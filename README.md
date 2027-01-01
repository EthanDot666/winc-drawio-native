# Native Diagrams

**1.0.1 maintenance release for the tested Winc 0.4.0 baseline.** Version 1.0.0 was the user-accepted Windows v0.30.3; 1.0.1 addresses registry-review findings in file association, bounded XML input and access disclosure. The feature scope remains frozen. [Download the combined Windows/Linux x64 installation ZIP](https://github.com/EthanDot666/winc-native-diagrams/releases/download/v1.0.1/winc-native-diagrams-1.0.1.zip). A later Winc release or marketplace installation has not been independently tested merely by meeting a manifest constraint. See [qualification](QUALIFICATION.md) for the actual original web editor reverse-open evidence and remaining separately unverified original VS Code extension checks. See [feedback fixes and retest](WINDOWS-FEEDBACK.md). Feature scope is frozen; subsequent work is maintenance and verified defect fixes.
Independent native diagram editor plugin for Winc 0.4.0, supporting basic .drawio files (including compressed XML and embedded SVG/PNG data). Uses the stable canvas and staged file APIs; no browser, WebView, Electron or external desktop window. The executable is a compiled Go renderer and document model. Native Diagrams is not made, endorsed, or sponsored by draw.io Ltd or Winc. draw.io is a registered trademark of draw.io Ltd. The project implements its own native editor and does not embed the draw.io web editor. It intentionally targets basic diagrams first; the three explicitly bounded toolbar/library/drawing-tool stages are implemented (see roadmap) and full mxGraph compatibility is not claimed. Use a copy for first testing.

## 0.30.3 In this diagram: geometry types and internal structure

The reusable palette keeps one representative of each recognized geometry type, independent of absolute size, aspect ratio, ordinary paint, font or text. A plain rectangle is one type even across framed text/label aliases, and trapezoids coalesce regardless of size. The first safe representative keeps its own actual geometry and style. An outer shape containing a real supported internal decoration is a separate composite type: its local child geometry, structural nesting and internal linear decoration are fingerprinted relative to the outer frame. Proportional copies of the same structure coalesce; meaningfully different internal geometry does not. Safe insertion uses new identities, relative geometry, blank original labels and no original external connections. Only bounded verified structures are admitted. Strictly decoded closed single-path stencils may also have bounded stroke-only interior paths; the actual normalized internal paths participate in the type fingerprint. Unknown/complex named stencils, arbitrary instructions or unsafe references remain refused. The original model remains intact; unsupported known closed objects are counted rather than silently presented as ordinary rectangles. A precise classification of an unknown external file still requires the minimal sanitized actual cell definition.

## 0.30.2 In this diagram: closed, connectable shapes

The current-page reusable palette now recognizes visible closed connectable shapes, not bare style names. A text-style or label cell with actual filled/stroked rectangular body is a shape; the preview matches the rendered outline. Ordinary undecorated text, open edges, open Freehand strokes and explicit connectable=0 are excluded. Existing links are not required: default perimeter ports qualify. 0.30.2 originally separated different aspect ratios; as of 0.30.3, ordinary geometry types coalesce regardless of aspect ratio, while real interior structure remains distinct. A parent with only inert text labels can reuse its body; a safe leaf inside an ordinary untranslated group can reuse its own outline. Unknown or unverified styles/complex hierarchies are not disguised as rectangles; when a known closed outline cannot safely be reused, the palette displays a count. Simple bounded compressed variable-aspect polygons with one move/line path and an actual close are rendered/selected/embedded as true polygons (same strict parser limits, no arbitrary stencil execution). Custom paths that do not satisfy the exact grammar remain unsupported. The source retains its existing labels, IDs and connection references; templates are not stored or shared. Maximum 48 reusable entries.

## 0.30.1 Windows feedback fixes

Arrange stays selected with no object selection and prompts the user to select objects; ordinary safe arrange controls remain available once selected. Disclosure arrows, scratchpad edit/action symbols and zoom/menu navigation are native geometry, independent of the UI font's symbol glyphs. In this diagram recognizes normal default rectangles, text, rounded rectangles, small shapes and, in 0.30.1, standard connector styles with common inert label/spacing/routing fields (0.30.2 excludes open connectors and unframed text), strips endpoint anchors, retains representative geometry and renders a style preview. It remains a bounded (48) current-page style palette, not a literal copied instance or 1:1 stencil collection: unsupported styles/resources, hidden/locked objects and unsafe complex shapes are refused. No original text, object identifiers, or complete diagram is copied or stored.

## 0.30.0 Local drawing tools (stage 3)

Insert and Shapes expose the existing 58 native shape IDs and connector/text tools. Table inserts a standard editable draw.io table, with nested tableRow and partialRectangle cells (1–12 rows and columns). Double-click a cell to edit text; select the table or Alt-drag a cell to move the table, and use the inspector to add/remove a row or column at a selected cell. Safe changes are atomic undo operations. Complex merged/irregular tables, unsupported cells, locked structures and unsafe external references are preserved but not structurally edited or image-exported.

Freehand records one open, bounded stroke (up to 512 sampled points), saves a standard compressed path-only stencil with no arbitrary stencil execution, and supports selection, moving, resizing, Undo/Redo and editable SVG/PNG export. Esc or a cancelled pointer gesture leaves the document unchanged. Brush, polygons, arbitrary stencil programs and external resources are unsupported.

Layout offers horizontal/vertical directed flow and tree arrangements for an eligible selected same-layer graph, or the eligible current layer when nothing is selected. It retains object identity, size and edge references, one undo per operation. Cycles, unsafe explicit routes, external connections, complex containers, hidden/locked data and ambiguous tree parents are refused. This is a deterministic native subset, not the original layout engine. No cloud templates, AI generation, external URL/image insertion, or unsupported file picker. See the [final finite stage matrix](ROADMAP.md#0300-final-bounded-stage-3-local-drawing-tools).

## 0.29.0 Shape library

58 native shape IDs in collapsible General, Advanced, Basic, Arrows and Flowchart groups; category/shape search and independent scrolling. [Exact native shape list, limits and official XML evidence](ROADMAP.md#0290-bounded-stage-2-reusable-libraries-and-verified-everyday-shapes). Scratchpad + or drag explicitly saves only safe selected subgraphs to a bounded local store independent of the editable file. Click or drag to insert with new identities and remapped internal links; pencil permits rename, reorder, confirmed deletion. The active verified Winc data root contains the store under `dot.drawio-native-data/scratchpad.json`; if that root cannot be verified it is memory-only. No network and no implicit capture of complete documents. In this diagram provides current-page visible/unlocked deduplicated closed-shape style templates, without original label/identity data, and never stores these automatically. Advanced shapes/custom stencils are not fully compatible.

Ctrl+left-drag pans the drawing viewport; Shift+wheel scrolls horizontally, normal wheel pans, Ctrl+wheel is host zoom. The left library scrolls separately. The export inspector separates size labels, action buttons and explanations using actual UI font metrics, with scrolling in short/narrow windows.

## Winc 0.4.408 appearance compatibility (v1.0.3 candidate)

The formal stable Winc 0.4.408 host supplies its live palette and UI font size in `winc/initialize.appearance` and `winc/appearanceChanged`. Native Diagrams now prefers those validated values for Follow Winc, including live theme and size changes in open tabs. RGB/alpha colors are composited to an opaque workspace against the host background. The host does not supply UI font family/weight: its `appearance.font` describes the editor font. Existing scoped UI family/weight resolution and system fallback remain, without treating the editor font as the interface font. Winc 0.4.0 retains the existing read-only configuration fallback; on 0.4.408 with a valid native palette the helper skips theme files/system appearance lookup. Manual choices still take precedence, document paper/style/export are not modified. This compatibility candidate does not change the accepted full-pane layout and has not yet been independently exercised in a real desktop GUI.

## Workspace interface (default; v0.28.0 Classic menus and followed appearance)

The default is the full Winc editor pane: a narrow searchable shape library on the left, the remaining drawing viewport in the center, a properties inspector on the right, compact top controls and bottom page tabs. Drag each vertical separator independently to resize (logical minimum 145 px left / 188 px right; keep a 240 px central viewport when possible). Top-left and top-right toggles collapse or restore the last widths. Widths are per open diagram tab, not saved in document XML; narrow panes temporarily hide sidebars. This is a single native CPU RGBA canvas with no browser or second window, supports direct palette dragging, and uses system fonts and native DPR. Set **Canvas interface size** to scale the workspace. The six local Classic-style menus and compact original vector icons expose file guidance/export/XML, editing, view, arrangement, settings and help. Zoom presets, safe same-layer z-order, fill/line colors, basic rectangular shadow, supported connector markers and orthogonal/polyline routing are available; routing preserves explicit waypoints and endpoint references. The right toolbar controls hide/restore both sidebars, toggle the format sidebar, and collapse the first menu row (32 logical px released). Narrow windows use a scrolling local menu. The document file is always owned by Winc; creating/opening/saving uses Winc itself rather than plugin-driven reopen notifications. See the [finite stage matrix](ROADMAP.md).

**Workspace colors → Follow Winc (read-only)** and **Follow Winc interface font** are defaults. The older stable 0.4.0 SDK does not supply the current host palette or UI font, so the helper verifies its installed location and manually reads the exact scoped Winc appearance files listed below. Installed and portable Windows layouts are supported. Linux auto mode without a reliable host/system signal safely falls back; an explicit Winc light/dark setting or manual palette preset is supported. Change the palette to a manual preset and disable Follow Winc interface font to turn off appearance-config reading and followed-font resolution. Existing explicitly selected palette presets stay manual. Follow updates on page open/settings change and during active frames at most every three seconds, without a background watcher.

Only chrome typography follows the Winc setting: named local installed fonts are resolved from the OS font registry or fontconfig, or an explicitly configured regular local font file. Face selection supports collections and nearest available static weight; it does not claim exact variable weight, shaping or platform-specific Winc rasterization. The UI uses the configured logical font size subject to safe control-space clipping limits for very large sizes, and falls back to available fonts if a named face cannot be loaded. Settings menu → Current followed appearance / Current UI font / face reports the local selection or fallback. Document font, white paper, explicit page background and exports are independent.

**Interface layout → Compact** is still available for genuine Winc-rendered controls with inherited font, size and theme. The stable host limits embedded native layout to 1200 logical px and cannot specify unequal sidebar ratios, so Compact has an upper shelf and is no longer the default. Previous “native” preferences now use Workspace; Classic is a compatibility alias. Switching modes preserves the model/history.

For `.drawio.svg` use the built-in **Open With → Open draw.io / Open SVG (Image Preview) / Text Editor**. Ordinary `*.svg` is no longer associated with this plugin at all; Winc retains its normal text/host opener, and this plugin does not supply a generic SVG preview provider for it. SVG preview remains an explicit **Open With → Open SVG (Image Preview)** choice for `.drawio.svg` files. An old manually chosen association may need to be reset in Winc. The extra v0.27.1 top-level “Open SVG source (text)” action was removed after a user reported a host crash. No plugin action reopens the file as text. User confirmed the v0.27.2 layout largely works on Windows; v0.28.0 Classic and followed-theme/font GUI retest remains required; save before changing providers.

## Data and permissions (local helper access)

- **Winc protocol:** the manifest requests `file` plus two narrowly named process commands to launch the bundled `drawio-native.exe` or `drawio-native` helper. It reads the file snapshot staged by Winc for the opened diagram or opted-in `.drawio.svg` preview (also for explicit Reload), and writes RGBA frame and save output only to Winc-supplied staging paths. Winc owns the actual document save. Open models, bounded undo history and frame buffers live in memory; no additional document database is created.
- **Read-only appearance:** to locate the Winc data root, confirm the current working directory is `<Winc data root>/plugins/dot.drawio-native`, its executable is in `bin` or `.winc-bin`, and read that installation's `plugin.json` (64 KiB cap) to verify the plugin ID. With appearance following enabled, read the exact `<Winc data root>/config.json` (at most 1 MiB); the helper consumes only `theme`, `lightTheme`, `darkTheme`, `ui.font`, `ui.size`, and `ui.fontWeight`, not other settings. Only when no valid live host palette is available and theme following is enabled, read a selected custom theme from `themes/<id>.json` (128 KiB cap) and consume `base`, `dark`, and `colors.frame/card/popup/text/textMuted/accent/accentFill/error`. The whole bounded file is read to parse these fields, not persisted or logged. No configuration-directory scan or config/theme writes; symlink/reparse traversal is refused. Automatic appearance respects the `WINC_THEME` environment override and, on Windows, the read-only `AppsUseLightTheme` value under `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`.
- **Local fonts:** the followed UI font is chosen from the configured family or explicitly configured absolute local `.ttf`, `.otf`, `.ttc` or `.otc` file; candidates must be regular files (up to 128 MiB) at verified paths, with bounded face/file counts. On Windows, the helper enumerates installed-font value metadata under the `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts` key in both `HKCU` and `HKLM`, filters the requested family, and resolves matching filenames under `%WINDIR%/Fonts` or registered absolute paths. On Linux, if present, optional fixed executable `/usr/bin/fc-match` resolves the requested font family via local fontconfig (one-second timeout, no shell, no command string supplied by the document); unavailable/mismatched fonts fall back. Document-font fallback separately attempts the fixed local font files `%WINDIR%/Fonts/msyh.ttc`, `simsun.ttc`, `segoeui.ttf` (Windows), `/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc`, `/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc`, `/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf` (Linux), and the bundled Go font. If `WINDIR` is unavailable the fixed Windows fallback is `C:\Windows`. No font download or arbitrary font-directory scan by the helper.
- **Scratchpad:** explicitly adding a permitted selection writes its name and selected cells (which can include original label text and internal connectors) as local plaintext JSON under the same verified root, `dot.drawio-native-data/scratchpad.json`. It uses a local lock `scratchpad.lock` and uniquely named temporary files in that directory for safe updates. Limits are 32 entries, 100 cells and 128 KiB per item, 1 MiB serialized store. If the root cannot be verified, the Scratchpad is session-memory-only. No implicit capture of a complete drawing; **In this diagram** type templates are not persisted. Avoid placing confidential selections in a local stash unless you intend to keep them there.
- **Explicit export:** independently from Winc's staged Save As, Export asks for a new filename with the correct suffix in the local source file's directory. It creates the artwork in a uniquely named temporary sibling, publishes via a hard link only if the destination does not exist, and cleans up its own temp file. No remote/arbitrary-path export or overwrite; unsupported filesystems/unsafe selections fail closed. Editable images can contain hidden/unselected data, so this is not redaction.
- **No external transmission:** no networking, cloud synchronization, telemetry, external server, web browser or shell commands are required; drawing data is not sent to external services. The optional local `fc-match` process above is the explicit font-lookup exception, not a shell or a general arbitrary-process grant. Unsupported styles remain in the model; unsafe image exports are refused.

## Features
Classic-inspired editor layout: top toolbar, scrollable searchable native shape library, gridded canvas, Style/Text/Arrange property panel and bottom page tabs. The right panel offers direct colors, independent custom fill/line colors, overall/fill/line opacity, solid/dashed/dotted line presets, rounded rectangle corners, font size and precise geometry inputs. Panes can be collapsed. Click a library shape to insert it, drag it to place it, use eight resize handles and drag a selected/hovered shape’s connection arrows. Existing explicit connector waypoints can be moved; selected layer-owned connectors show source/target and orthogonal segment handles. Drag an endpoint to another visible editable shape or empty canvas; drag a long segment perpendicular to its direction without moving fixed terminals. The Style panel has native start/end marker presets (none, classic, block, open, diamond, oval). Routing remains approximate. No additional runtime or browser.

The bundled shape catalog has 58 items, including database/cylinder, data/parallelogram, document, trapezoid, cloud, cube, internal storage, predefined process, step, tape, card, callout, wedge callout, UML actor and data storage. Search supports English and Chinese aliases through a native input, without network access. General primitives use recognizable native geometry; complex official shape attributes are retained in .drawio but exact image export is still limited.

The Layers button opens a native layer panel with visibility, lock, active-layer selection, creation, rename and stacking controls. Hidden attached endpoints suppress the cross-layer connector without losing its XML. Locked shapes stay visible but cannot be selected or modified. Arrange also supports basic direct-layer shape angle, 90° shape-only orientation, horizontal/vertical flip and fixed-aspect geometry. Rotated selection handles and fixed connector anchors follow the shape; basic rotated shape labels now follow the rotation, but nested group transformations remain limited; verified direct-vertex transforms now image-export. Arrange additionally offers six alignment axes, center-spacing/equal-gap horizontal and vertical distribution, snap, and layer-local front/back. Simple direct layer children can align in world space without changing parent, and group subtrees move as a block. Arrange → Group/Ungroup supports plain top-level sibling vertices; select a group normally, Alt-click to edit its unlocked child. Grouped children retain their original geometry and external references. Simple visible multilayer and untransformed direct group/container image export is supported; complex nested transforms remain refused.

The Text panel supports whole-label B/I/U/S, horizontal and vertical alignment, a font size control, color presets and a custom #RRGGBB input. Imported HTML labels preview a small inert subset: bold, italic, underline, strike, font colors, inline style colors, and basic line breaks. Inline styles override the cell-level defaults. Raw HTML values (including unknown tags/attributes) remain intact; explicitly editing markup opens the original value, not a flattened preview. This is not a WYSIWYG HTML editor: font families/sizes inside HTML, complex formatting, images and links, complete writing-direction/Unicode shaping and styled CJK fallback are not equivalent. Preview is bounded to 500 runes, at most 8 lines and a capped rotated text mask. Whole-label B/I/U/S, color, size and basic alignment/line wrapping (including attribute-free HTML div/br line breaks) export through a shared bounded layout in PNG/SVG. Complex inline HTML, unsupported styles and wrapped/oversized rotated-label export remain conservative; save the source as .drawio.

New Style controls apply to individual selected cells (line patterns also support multi-selection); source font, markup and unrelated attributes are retained. The renderer blends transparent geometry over the opaque canvas; cell-level grouped opacity uses a reusable bounded local premultiplied mask, not a second full-frame image. Text remains separately formatted, as observed in the original editor. Very large cell masks fall back to per-primitive opacity. Custom fill patterns, gradients, complex shadows, nested-group opacity and complex new style image export remain unsupported or approximate; verified direct-vertex opacity exports.

When no object is selected, the Diagram panel offers grid display and spacing, paper view, solid background color, custom width/height, A4/A3/Letter/16:9/16:10/4:3 presets, portrait/landscape and Fit paper/drawing. These page properties persist independently in the source model and participate in undo/redo; panning and zooming do not modify the file. Official light/dark background pairs are rendered using their light color, and changing that light color preserves the valid dark member. Page view draws the first sheet at world origin and its visible intersection with the viewport, never a full-paper raster; off-paper shapes remain editable. Additional sheet tiling, backgrounds with images/gradients, complete print layout and complex background exports remain future work.

For ordinary .drawio, the bottom Pages button opens page management: duplicate the current page, rename, move earlier/later, navigate by page number, or remove with explicit DELETE confirmation and undo. The last page cannot be removed; detected incoming page links or ambiguous page IDs also block removal. Duplicate pages receive new unique page and cell IDs, remapping known parent/source/target/port references; unrelated metadata, label markup and explicit cross-page links remain intact (including links from the copy back to the original page). Arbitrary custom link formats/references are preserved but not automatically migrated; verify such diagrams before external sharing. Compressed originals remain unchanged. Imported official duplicate pages with nonstandard root/layer IDs support active layer, insertion, grouping and ordering.

## Screenshots

These are actual RGBA frames rendered by the compiled native plugin via Winc's canvas protocol, using a synthetic demo diagram. They show the plug-in area only, not the full Winc desktop window: this test environment cannot start a graphical display. Full-window screenshots from Windows Winc will be added after verification.

**Style** — independent fill/line colors, three opacity controls and basic line/corner styles.

![Style panel](docs/screenshots/style-opacity.png)

**Text** — basic imported rich text, whole-label formatting, color and alignment, with rotated labels.

![Text panel](docs/screenshots/text-format.png)

**Pages** — duplicate/reorder, rename and navigate pages within the native editor.

![Pages panel](docs/screenshots/pages.png)

**Diagram** — grid spacing, paper dimensions, solid background, portrait/landscape, fit the paper.

![Diagram view](docs/screenshots/page-view.png)

**Arrange** — inspect and edit position and dimensions.

![Arrange panel](docs/screenshots/arrange.png)

**Connectors** — drag an existing orthogonal waypoint on a diagram originally created by the official editor.

![Connector editing](docs/screenshots/connectors.png)

**Layers** — original-editor fixture, cross-layer connector, stacking and native layer controls.

![Layers panel](docs/screenshots/layers.png)

**Connection controls** — actual official fixture, terminal reconnection, segment handles and arrow presets.

![Connection controls](docs/screenshots/connector-controls.png)

**General library** — nine original-editor-created shapes rendered by the native plugin; searchable and scrollable palette.

![General library](docs/screenshots/shape-library.png)

**Arrange** — actual official shape fixture with equal-gap distribution and middle alignment.

![Multi-selection arrangement](docs/screenshots/arrange-multiple.png)

**Transform** — independently reproduced angle/flip/aspect/shape-only rotation, using the original editor fixture.

![Transform panel](docs/screenshots/transform.png)

## Roadmap and performance

See [development roadmap](ROADMAP.md). v0.8.0 reuses a bounded vector rasterizer and uses the opaque RGBA fast path without a second frame buffer. In same-host v0.7.0 vs v0.8.0 1280×800 benchmarks (15 iterations, 1000 shapes, buffer reuse), total allocation fell from 4.82 MB to 1.42 MB/frame and CPU time from 20.6 ms to 5.56 ms/frame. The 20/200-shape allocation reductions were approximately 93%/94%. Eight regenerated/previous canvas screenshots plus two previews compared pixel-identical, with opaque alpha. Linux 1000×700 core helper RSS fell from 39,788 to 31,288 kB; actual Windows/DWM not measured. See [performance details](tests/PERFORMANCE.md). Native frame reuse avoids allocating a new
4.096 MB 1280×800 raster on every same-size frame. A representative 1000×700
Linux protocol run measured approximately 37 MiB helper RSS (about 42 MiB after the extended layers test); Windows and total
Winc/DWM usage are not inferred from that number. A real diagram created in
the official web editor was edited through the native protocol, then its
saved graph XML was applied successfully in the official editor. This is a
limited round-trip test, not general file/image parity.

## Install

For Winc stable 0.4.0 on x64 Windows or Linux, download the combined installable ZIP
(winc-native-diagrams-<version>.zip) from [Releases](https://github.com/EthanDot666/winc-native-diagrams/releases), then in Winc 0.4.0 open Settings → Plugins → Add from ZIP. The old internal plugin ID is retained so updating an existing installation does not intentionally create a second plugin.

Native Diagrams v1.0.1 is now listed as a community plugin (not an official Winc-maintained plugin) in the [Winc Registry index](https://github.com/DEEIX-AI/winc-registry/blob/main/index.json), following [merged registration PR #157](https://github.com/DEEIX-AI/winc-registry/pull/157). The [official plugin specification](https://github.com/DEEIX-AI/winc-registry/blob/main/docs/plugins/README.md) says community code plugins appear in Winc versions later than 0.4.0. On such a client, look for Native Diagrams in Settings → Plugins → Browse; this installation path and later Winc versions have not yet been independently tested. Continue using the combined x64 ZIP on Winc 0.4.0. A manual ZIP installation is not verified to switch automatically to the registry update channel.

The registry source layout is at [plugins/native-diagrams](plugins/native-diagrams/), with pinned Windows/Linux x64 and ARM64 runtime archives. See [build and registry validation](BUILD.md) for reproducibility, scope and validation.

See [Chinese documentation](README.zh-CN.md) and [compatibility gate](tests/COMPATIBILITY.md).

Author: Ethan Dot.

## License

Starting with v0.2.1, this project uses [MIT + NO CLAUDE (MITNC-1.0)](LICENSE), a source-available license (not OSI-approved open source). Versions through v0.2.0 remain available under the MIT license supplied with those versions. Third-party code and fonts retain their original licenses in `licenses/`. The MITNC-1.0 text is from [the original version](https://github.com/the-shop/mitnc/blob/main/versions/MITNC-1.0/LICENSE); only the copyright holder line was adapted.

### Extended General shape palette

![Seven official synthetic General shapes rendered in the native helper](docs/screenshots/general-seven.png)

The seven new outlines use independent native approximate geometry. Rotation, opacity, outline selection and connection anchors are supported. The UML actor has a separate lower label and the wedge callout extends beyond its nominal box. Original XML is retained, including unknown shape parameters. Select a single top-level editable Step, Card, Callout or Wedge Callout to show yellow control points. The verified fixed-size step notch, card cut, callout base/height and wedge tip are editable by drag with undo/redo. Other shape-specific options are not yet supported. Basic editable SVG/PNG export is available for the verified General geometry subset; retain .drawio for unknown or complex styles. The screenshot is from the helper protocol, not a full Winc desktop window.

![Native shape-specific yellow handle after adjustment](docs/screenshots/shape-handles.png)

### General logic gates and wide arrows

![Native General OR/AND and wide arrows](docs/screenshots/logic-arrows.png)

![Color and actual edge attachment](docs/screenshots/logic-arrows-edited.png)

The original General palette OR and AND labels use historical shape keys `xor` and `or` respectively; these are matched by their actual visible geometry. Both are normal vertices. The General single-head and double-head wide arrows are genuine `flexArrow` edges, not vertices: they have free source/target geometry, can attach to real shapes, and support basic straight filled rendering, fill/stroke color and opacity, and editable labels. Other marker types and bent/complex wide-arrow paths are not fully supported; their XML remains intact and preview falls back to an ordinary connector. Basic straight wide arrows and gates can be image-exported; bent arrows and unsupported styles still refuse.

### Containers and verified List layout

![Native container and list preview](docs/screenshots/containers-list.png)

![Native parent move, nested insertion and list append](docs/screenshots/containers-list-edited.png)

The General Container, Vertical Container, Horizontal Container and List are actual swimlane parent cells. Drag a parent by its border/body/header (not its child) to move the whole nested structure without rewriting its child geometry. Drag an ordinary palette shape wholly inside the body of a supported unlocked container to insert with local coordinates. The List template includes three real row cells; drag List Item into a verified canonical stack list to append one 30pt row and grow the parent, or select the list and click List Item. Existing row labels are editable with no geometry change. For verified canonical lists, drag a row within its own list to reorder; drag its lower or right handle (or use Arrange field) to change row height or shared list width. Parent height tracks the sum; other rows retain identity and attached connectors. Delete removes only an unreferenced nonfinal row, with automatic compaction. Raw row X/Y, cross-list drag, parent resize and unknown layouts are intentionally disabled. Compatible containers can expand/collapse with native plus/minus or the Arrange button. Existing alternate bounds are swapped exactly, including preserving the current location after moving a folded parent. First-fold caption dimensions are independently approximated. Children hide and reappear without model changes; verified simple orthogonal links project to the visible folded ancestor for display only, with locked projection handles and original child references retained. Explicitly hidden cells/layers or unverified complex folded connectors remain hidden until safe expansion. Arbitrary automatic layout, nested rotations, clipping/complex lane styles and exact image export are not fully implemented. Unknown XML is retained.

![Native list reorder, height and common width after deletion](docs/screenshots/list-edit-after.png)

### Container fold/expand

![Actual folded parent geometry and read-only projected link](docs/screenshots/folded-connected.png)

![Reopened expanded parents and original child connection](docs/screenshots/folded-reopened.png)

### Editable image export

Save as `.drawio.svg` or `.drawio.png` through Winc’s staged save. Only the current page is rendered. SVG Save As requires a single-page model; PNG embeds the entire multipage model. Historical multi-page SVGs import without truncation; use Save As .drawio or the independent current-page SVG export. Verified General shape outlines, adjusted Step/Card/Callout/Wedge, actor and simple straight wide arrows share native geometry; white or verified solid light background, ordinary colors, bounded plain labels. Rendering is approximate, not pixel-identical to the official site. Real official editable SVG/PNG fixtures import all five pages, and PNG export/reopen preserves the full model; explicit SVG export preserves the chosen complete single page. The fixed official SVG 1.1 declaration is recognized without reading external resources; visual SVG markup is ignored on import. Unsupported styles, complex inline rich text, complex nested/transformed geometry, bent wide arrows and unknown or complicated backgrounds refuse rather than silently flattening. PNG keeps the existing 4000px per axis / 8M pixels cap.

![Official editable image reopened in native canvas](docs/screenshots/editable-image-reopen.png)

### Styled editable images

Verified direct-layer native vertices support basic rotation, directional orientation, horizontal/vertical mirror, overall/fill/stroke opacity and local opacity groups in editable SVG/PNG. The SVG paints grouped geometry inside its opacity group and rotates plain labels outside that group, as in actual official export. PNG uses native premultiplied local compositing and a single coverage mask for a translucent closed outline; the ordinary opaque fast path remains unchanged. Export bounds include rotated label rectangles. Oversized opacity groups or oversized/wrapped rotated labels, translucent dashed outlines, complex edge opacity, nested groups and unknown style keys refuse instead of silently falling back. Fonts and bevel/anti-alias details remain approximate; the six official sample pixels (fills, overlaps and stroke) agree within five RGB levels. Editable PNG contains all pages; editable SVG contains one page.

![Styled official image in native Winc canvas](docs/screenshots/styled-image-reopen.png)

### Export options

With nothing selected, open the right-hand **Export** tab. Select Drawing (native cropped geometry) or Paper (single sheet at origin); toggle Transparent background; set Border 0–512px (24 by default). Save As .drawio.svg or .drawio.png. These session-only controls never dirty or alter source XML. A solid page color, including the light member of a valid light/dark pair, is rendered in both formats when transparency is off; otherwise PNG uses real per-pixel alpha and SVG omits its background rectangle. Current visual only; PNG embeds all pages, SVG embeds one. Paper crop refuses content beyond the first sheet rather than hiding it. The native drawing crop accounts for approximate outline/stroke/labels rather than promising the original editor's exact crop pixels. The 4000px axis / 8M pixel cap applies before allocation. Gradients, external backgrounds, unsupported paper scale and style geometry still refuse.

![Native export options](docs/screenshots/export-options.png)

A bounded [1.0 acceptance checklist](RELEASE-1.0-CHECKLIST.md) freezes the shape catalog and defines stopping criteria.

### Safe subgraph editing

Select ordinary direct-layer shapes with Shift-click or marquee. Copy includes compatible internal connectors (even when only endpoints were selected); paste creates fresh IDs, remaps both terminals and offsets every absolute waypoint with the vertices. The clipboard is tab-local; repeated pastes offset by 20pt, a cut's first paste retains the removed position. Cut refuses an external connection, retained reference, locked/hidden connector or unsupported selection instead of deleting something that cannot be restored by paste. Group/nested/port/complex mixed-layer copies and recognizable unknown identity references explicitly refuse. Free standalone edge endpoints and relative label offsets retain their respective semantics. Moving selected endpoints together moves their compatible owned route; normal undo/redo and staged saves preserve the rest of the model. Toolbar Copy/Paste, top-right Cut, and Ctrl+C/X/V/Z/Y (when Winc delivers the keys) are available. No system clipboard is read or written.

![Native 12-node editing test](docs/screenshots/editing-loop-copy.png)

All three finite development packages are implemented for their supported subsets. Actual Windows Winc desktop and original VS Code interoperability qualification still remain before 1.0.

### Bounded source XML and text interoperability (v0.25)

- Top-right **XML** opens the exact serialized model in Winc's stable native input dialog only when it is valid UTF-8, contains at most 10,000 Unicode scalar values and at most 16 KiB, and is single-line and control-character-free. Both the initial model and submitted replacement must satisfy these limits; invalid or oversized input is refused, not truncated. The 10,000-scalar, valid UTF-8 and control-free bounds also apply to the other native single-line input dialogs (including label editing), while XML alone retains its separate 16 KiB cap. It is an explicit source edit, not live dual-pane synchronization. Cancel or unchanged input leaves the model untouched. Invalid syntax, duplicate IDs/attributes, unknown references, cyclic parent ancestry, lock changes or stale revisions are refused. Successful edits are undoable and only change the open tab until Winc saves. Compressed page payloads remain encoded; this is not a decompression/source IDE.
- For large files, use Winc **Open With → Text Editor** on a copy, or Save As ordinary `.xml` (not `.drawio.xml`) if offered. Save and **close the diagram tab before editing the text copy**; close the text tab when finished and reopen the edited copy as `.drawio` (rename/copy it if needed). Never edit the same path simultaneously in the diagram and text editor. Reload reads a fresh staged snapshot only while the diagram is clean; invalid/empty XML and malformed references leave the old open model intact. The stable canvas protocol does not guarantee external-write conflict detection or live text synchronization.
- Actual official Page-7 XML, SVG and PNG exports verify multiline Latin/Chinese labels and the official `Start<div>验证流程</div>` convention. Image exports preserve whole-label bold/italic/underline/strike, color, size and horizontal/vertical alignment for supported shapes; SVG uses explicitly positioned native text lines, PNG uses the matching bounded line layout. Fonts, glyph metrics, CJK style fallback, exact wrapping vs the original and anti-aliasing are approximate; no custom-font download or HTML renderer. Inline formatted markup, overflowing text and multiline rotated text remain refused in image export but source XML stays editable.
- Fixed light native UI (stable host theme palette is not used). Actual original web editor reverse-open of both generated images has now been verified via its public URL input; At that historical candidate stage Windows Winc GUI and the original VS Code extension were unverified; the Windows user later accepted 0.30.3 for 1.0.0, while the original VS Code extension remains separately unverified. Use the public test fixtures, never a confidential company drawing, for the first interoperability check.

![Native basic text and source edit protocol](docs/screenshots/text-interchange.png)

### Final bounded selection and multilayer image export (v0.26 candidate)

Top **Export** (with or without selection) opens the native panel: Drawing, Paper, or Selected artwork. Selected visible parent groups/containers include visible compatible descendants; edges must be explicitly selected or belong to the selected subtree, and connected edges require both supported visible endpoints in scope. Empty selection refuses instead of silently reverting to drawing crop. Visible layer ordering is retained, locked artwork may render, explicitly hidden layers/cells and connectors suppressed by hidden endpoints are excluded from artwork. Untransformed direct groups, ordinary/vertical/horizontal containers and verified canonical stack lists render basic children, text, divider and transparent body; no arbitrary nested auto-layout, relative ports, folded projections, transformed parent, nested edge, self-loop, unsupported route/geometry or unknown visible styles.

**Editable images preserve hidden and unselected cells; PNG additionally contains every page. This is not redaction.** Explicit independent SVG/PNG export without editable model is available in the Export panel, while Save As requires a .drawio.svg or .drawio.png filename. Session crop/background/border state does not alter the model. The previous 4000px/8M pixel and local mask caps remain.

![Native selected container export](docs/screenshots/final-selection-export.png)
![Native hidden layer export](docs/screenshots/final-hidden-layer-export.png)

[Final acceptance and 3–5-minute local verification](QUALIFICATION.md). The 1.0.x supported scope is frozen. Use a disposable copy to verify new or complex model types before editing important diagrams; remaining interoperability and Windows memory observations are documented, not assumed.

Native SVG saving is single-page only in 0.26.1; historical multi-page SVG remains readable and can be saved losslessly as .drawio. Independent Export offers visual-only SVG/PNG and editable current-page SVG/full-model PNG, into a new sibling filename (no overwrite). See [Windows feedback retest](WINDOWS-FEEDBACK.md).

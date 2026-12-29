# Native Diagrams

**1.0.0 stable release** for Winc 0.4.0. The user accepted 0.30.3 in Windows; only release metadata and documentation were updated. The original web editor reverse-open was verified on synthetic samples; original VS Code extension has not been independently qualified. Feature scope is frozen.

A native Winc document-tab editor for basic diagrams.net XML diagrams. It
supports ordinary and compressed .drawio/.dio/.drawio.xml, as well as
editable .drawio.svg/.drawio.png model metadata. It is independently
implemented and does not embed the diagrams.net web editor, Electron,
WebView or an external browser. Not affiliated with draw.io Ltd or Winc.

Features: searchable native shape palette (58 items including step, tape, card, callout, wedge callout, UML actor, data storage, OR/AND and single-/double-head wide arrows, containers and list rows), drawing and selection, basic
connector endpoints and waypoints, layer/group controls, align/distribute,
rotation/flip, text alignment and basic markup preview, custom colors and
opacity, adjustable geometry for four verified General shapes, grid/paper/background, compatible container fold/expand with preserved alternate bounds, verified List reorder/resize/guarded deletion, page lifecycle with undo/redo, and
conservative image export. Exact compatibility with complex diagrams is
not claimed. For details, screenshots and acceptance tests, see the
[complete repository documentation](https://github.com/EthanDot666/winc-native-diagrams).

The helper is written in Go and communicates over Winc's documented stdio
canvas/file protocol. The Windows/Linux x64 and ARM64 binaries are built
from repository source. The direct stable Winc 0.4.0 installation uses
the combined Windows/Linux x64 release ZIP; marketplace installation of
community code plugins requires a later stable Winc version. This directory
is prepared for future registry review and does not imply listing or
approval.

## Data and permissions
- Winc starts the plugin's own native executable only.
- The helper reads the opened diagram through a Winc-provided staged
  file snapshot, and writes rendered RGBA frames and save output to
  Winc-supplied staging paths. Winc controls committing the user's file.
- The helper reads installed fonts for drawing. It holds open diagram
  state, bounded undo history, and frame buffers in memory; it does not
  persist its own document database.
- No network connection, synchronization, telemetry, external server,
  browser or shell commands are needed; user diagram content is not sent
  to external services.
- The file and scoped process permissions are for the helper and Winc
  protocol. Unsupported styles remain in source XML and unsupported image
  exports fail conservatively.

Author: Ethan Dot. Project LicenseRef-MITNC-1.0; third-party original
license and notices are in licenses/. The name draw.io is a registered
trademark of draw.io Ltd.

Basic General shapes and straight wide arrows can now be saved as editable SVG/PNG with complete multipage XML; unknown styles, complex geometry, and complex inline rich text still refuse.

Verified direct-layer vertex rotation/mirror and basic independent/group opacity now image-export, with bounded local masks and non-destructive limits.

Export tab (no selection): drawing/paper crop, transparent background, border. Session-only options preserve source model and version.

Copy/Cut/Paste supported same-layer subgraphs and their internal connectors through the tab-local clipboard; protected or complex selections refuse.

Bounded source XML (16 KiB single-line native dialog), explicit clean Reload with validation, and shared whole-label formatting/wrapping for editable PNG/SVG. Complex markup is preserved as source. No live XML synchronization; see full README for safe external XML editing.

Final feature-frozen candidate v0.26: selection artwork, visible multiple layers, simple untransformed groups/containers and canonical lists. Every editable image contains all original pages and hidden/unselected content, not redacted; only .drawio.svg/.drawio.png. Actual original web editor reverse-open verified; at that historical candidate stage desktop Winc Windows and VS Code qualification were pending. Windows user later accepted 0.30.3; original VS Code extension is still independently unverified.

**0.29.0 candidate**: collapsible General, Advanced, Basic, Arrows and Flowchart groups; 25 new verified common shapes; local bounded Scratchpad and current-page reusable blank-label styles. No complete stencil coverage. Ctrl+left-drag pans and Shift+wheel scrolls horizontally; the export panel uses measured font flow. See [source repository roadmap](https://github.com/EthanDot666/winc-native-diagrams/blob/main/ROADMAP.md) for specifics and limitations.

The 0.30.0 candidate adds standard rectangular editable tables (1–12 rows and columns), a bounded open Freehand path, and safe horizontal/vertical flow and tree arrangements. That historical candidate was the final finite feature stage before the subsequent Windows feedback corrections; complex tables/stencils/layouts and online generation are not supported.

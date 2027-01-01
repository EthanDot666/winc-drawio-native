# Native Diagrams

**1.0.1 maintenance release** for the tested Winc 0.4.0 baseline. The user accepted 0.30.3 in Windows as the basis for 1.0.0. This maintenance update addresses registry-review findings in association, XML input bounds and disclosure. The original web editor reverse-open was verified on synthetic samples; original VS Code extension and later Winc releases have not been independently qualified. Feature scope is frozen.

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
approval. Ordinary `*.svg` has no association with this plugin and retains Winc’s normal text/host opener. `.drawio.svg` remains a diagram format with both native diagram editing and explicit Open With → Open SVG (Image Preview); reset an old manually chosen association in Winc if needed.

## Winc 0.4.408 appearance compatibility (v1.0.3 candidate)

The formal stable Winc 0.4.408 host supplies its live palette and UI font size in `winc/initialize.appearance` and `winc/appearanceChanged`. Native Diagrams now prefers those validated values for Follow Winc, including live theme and size changes in open tabs. RGB/alpha colors are composited to an opaque workspace against the host background. The host does not supply UI font family/weight: its `appearance.font` describes the editor font. Existing scoped UI family/weight resolution and system fallback remain, without treating the editor font as the interface font. Winc 0.4.0 retains the existing read-only configuration fallback; on 0.4.408 with a valid native palette the helper skips theme files/system appearance lookup. Manual choices still take precedence, document paper/style/export are not modified. This compatibility candidate does not change the accepted full-pane layout and has not yet been independently exercised in a real desktop GUI.

## Data and permissions
- **Winc protocol:** the manifest requests `file` plus two narrowly named process commands to launch the bundled `drawio-native.exe` or `drawio-native` helper. It reads the file snapshot staged by Winc for the opened diagram or opted-in `.drawio.svg` preview (also for explicit Reload), and writes RGBA frame and save output only to Winc-supplied staging paths. Winc owns the actual document save. Open models, bounded undo history and frame buffers live in memory; no additional document database is created.
- **Read-only appearance:** to locate the Winc data root, confirm the current working directory is `<Winc data root>/plugins/dot.drawio-native`, its executable is in `bin` or `.winc-bin`, and read that installation's `plugin.json` (64 KiB cap) to verify the plugin ID. With appearance following enabled, read the exact `<Winc data root>/config.json` (at most 1 MiB); the helper consumes only `theme`, `lightTheme`, `darkTheme`, `ui.font`, `ui.size`, and `ui.fontWeight`, not other settings. Only when no valid live host palette is available and theme following is enabled, read a selected custom theme from `themes/<id>.json` (128 KiB cap) and consume `base`, `dark`, and `colors.frame/card/popup/text/textMuted/accent/accentFill/error`. The whole bounded file is read to parse these fields, not persisted or logged. No configuration-directory scan or config/theme writes; symlink/reparse traversal is refused. Automatic appearance respects the `WINC_THEME` environment override and, on Windows, the read-only `AppsUseLightTheme` value under `HKCU\Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`.
- **Local fonts:** the followed UI font is chosen from the configured family or explicitly configured absolute local `.ttf`, `.otf`, `.ttc` or `.otc` file; candidates must be regular files (up to 128 MiB) at verified paths, with bounded face/file counts. On Windows, the helper enumerates installed-font value metadata under the `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts` key in both `HKCU` and `HKLM`, filters the requested family, and resolves matching filenames under `%WINDIR%/Fonts` or registered absolute paths. On Linux, if present, optional fixed executable `/usr/bin/fc-match` resolves the requested font family via local fontconfig (one-second timeout, no shell, no command string supplied by the document); unavailable/mismatched fonts fall back. Document-font fallback separately attempts the fixed local font files `%WINDIR%/Fonts/msyh.ttc`, `simsun.ttc`, `segoeui.ttf` (Windows), `/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc`, `/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc`, `/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf` (Linux), and the bundled Go font. If `WINDIR` is unavailable the fixed Windows fallback is `C:\Windows`. No font download or arbitrary font-directory scan by the helper.
- **Scratchpad:** explicitly adding a permitted selection writes its name and selected cells (which can include original label text and internal connectors) as local plaintext JSON under the same verified root, `dot.drawio-native-data/scratchpad.json`. It uses a local lock `scratchpad.lock` and uniquely named temporary files in that directory for safe updates. Limits are 32 entries, 100 cells and 128 KiB per item, 1 MiB serialized store. If the root cannot be verified, the Scratchpad is session-memory-only. No implicit capture of a complete drawing; **In this diagram** type templates are not persisted. Avoid placing confidential selections in a local stash unless you intend to keep them there.
- **Explicit export:** independently from Winc's staged Save As, Export asks for a new filename with the correct suffix in the local source file's directory. It creates the artwork in a uniquely named temporary sibling, publishes via a hard link only if the destination does not exist, and cleans up its own temp file. No remote/arbitrary-path export or overwrite; unsupported filesystems/unsafe selections fail closed. Editable images can contain hidden/unselected data, so this is not redaction.
- **No external transmission:** no networking, cloud synchronization, telemetry, external server, web browser or shell commands are required; drawing data is not sent to external services. The optional local `fc-match` process above is the explicit font-lookup exception, not a shell or a general arbitrary-process grant. Unsupported styles remain in the model; unsafe image exports are refused.


Author: Ethan Dot. Project LicenseRef-MITNC-1.0; third-party original
license and notices are in licenses/. The name draw.io is a registered
trademark of draw.io Ltd.

Basic General shapes and straight wide arrows can now be saved as editable SVG/PNG with complete multipage XML; unknown styles, complex geometry, and complex inline rich text still refuse.

Verified direct-layer vertex rotation/mirror and basic independent/group opacity now image-export, with bounded local masks and non-destructive limits.

Export tab (no selection): drawing/paper crop, transparent background, border. Session-only options preserve source model and version.

Copy/Cut/Paste supported same-layer subgraphs and their internal connectors through the tab-local clipboard; protected or complex selections refuse.

Bounded source XML (valid UTF-8, at most 10,000 Unicode scalar values and 16 KiB, single-line and control-character-free for both the initial model and replacement; outside those bounds refuse without truncation); all native single-line dialogs share the same 10,000-scalar, valid UTF-8 and control-free constraints. Explicit clean Reload with validation, and shared whole-label formatting/wrapping for editable PNG/SVG. Complex markup is preserved as source. No live XML synchronization; see full README for safe external XML editing.

Final feature-frozen candidate v0.26: selection artwork, visible multiple layers, simple untransformed groups/containers and canonical lists. Every editable image contains all original pages and hidden/unselected content, not redacted; only .drawio.svg/.drawio.png. Actual original web editor reverse-open verified; at that historical candidate stage desktop Winc Windows and VS Code qualification were pending. Windows user later accepted 0.30.3; original VS Code extension is still independently unverified.

**0.29.0 candidate**: collapsible General, Advanced, Basic, Arrows and Flowchart groups; 25 new verified common shapes; local bounded Scratchpad and current-page reusable blank-label styles. No complete stencil coverage. Ctrl+left-drag pans and Shift+wheel scrolls horizontally; the export panel uses measured font flow. See [source repository roadmap](https://github.com/EthanDot666/winc-native-diagrams/blob/main/ROADMAP.md) for specifics and limitations.

The 0.30.0 candidate adds standard rectangular editable tables (1–12 rows and columns), a bounded open Freehand path, and safe horizontal/vertical flow and tree arrangements. That historical candidate was the final finite feature stage before the subsequent Windows feedback corrections; complex tables/stencils/layouts and online generation are not supported.

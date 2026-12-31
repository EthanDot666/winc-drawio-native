# v0.26.1 · Windows feedback retest / 验收反馈修复

This is a bounded prerelease, not final 1.0. It runs under stable Winc 0.4.0. The real Windows desktop retest is still required; CLI and native process protocol tests are not GUI tests.

| Feedback | Fix and retest |
|---|---|
| Blurry text | Default raster quality requests the actual host physical pixel size up to 4M pixels, 3200×2400; previous limit 2.4M/1920×1440 often forced upscaling. In Winc plugin settings, Native / Sharp (8M pixels, 4096 max side) / Economy (old cap). Test at your display DPI. The existing native text rasterizer remains, and tiny labels or very large displays may still look soft. Active Sharp frames cost up to 32 MB of RGBA memory. |
| Ctrl+Z / Delete | Manifest declares Ctrl+Z, Ctrl+Shift+Z, Ctrl+Y, Delete against exact diagram suffixes and the host page's plain-text placeholder language; actual `winc/action` is versioned, validates active plugin page, respects locks and undo history. Plain U / Shift+U / X and toolbar buttons are fallbacks when shortcuts conflict. Disable Diagram shortcuts when editing raw text with the same diagram suffix and plain-text language. The stable host cannot distinguish plugin page vs same-language/suffix text in its binding predicate. |
| Resize cursor | Stable 0.4.0 canvas has no OS cursor-setting field. Hover now requests host events and shows the corresponding directional handle feedback. OS cursor stays controlled by Winc; no OS hooks. |
| Canvas size | Paper size toolbar opens the Diagram panel for document page width/height; undoable XML attributes. Plugin Settings → Canvas interface size changes view/control scale 75–150%, without touching the diagram model. Actual tab viewport dimensions remain host-controlled. |
| Close process | Closing the last diagram tab releases model, outstanding callbacks, raster and font caches immediately and triggers Go memory scavenging. Stable Winc deliberately retains an idle plugin process for 300 seconds and ends it via winc/exit; unrequested early exit is counted as a crash. Closing Winc terminates the helper. No other process is killed. |
| Delete page | Footer Delete page, type DELETE to confirm; at least one page remains; page references and lock checks retained. Undo restores the deleted page. |
| Open With | Current v1.0.1: ordinary .svg is not associated by this plugin, and remains with Winc; .drawio.svg → Open draw.io. Right-click Open With additionally shows Winc’s own Text Editor (original file). Existing host/user associations and already-open tabs take priority. The plugin only associates diagram suffixes; leave the host’s existing default provider selection unchanged. No plugin override of user preferences. |
| Preview updates | Preview shows actual saved SVG using Winc's existing native SVG rasterizer. Save draw.io edits; reopen or click Refresh. No fake live update of unsaved edits; last saved image range/current exported page shown, not all embedded editable pages. Failed publication cannot change preview. |

SVG safety: local staged read (UTF-8 up to 2 MiB); no external resource fetches; reject custom XML declarations, scripts, external href, CSS resource refs and active media. The standard, exact standalone draw.io SVG1.1 DTD is stripped without resolution. HTML foreignObject in SVG switch is stripped; official embedded PNG fallback is retained if validated (total up to 4M pixels); unsupported standalone HTML is refused. Local SVG references and normal SVG text/geometry use Winc native rendering; unsupported SVG effects may differ, no full browser SVG/CSS conformance promised. No WebView, no additional process or renderer dependency.

## Chinese recheck

1. 更新合并安装包，打开一个测试用 .drawio.svg，确认字体变清晰；高 DPI 屏幕仍模糊可选 Sharp，需更多活动帧内存。
2. 在画布选中测试矩形，Delete 删除，Ctrl+Z 撤销、Ctrl+Y 重做；移动鼠标到缩放手柄观察方向提示（系统鼠标样式受 Winc 限制）。
3. 顶栏 Canvas/Paper size（画布尺寸）进入右侧纸张尺寸控制，修改宽高；插件设置 Canvas interface size 是独立的界面大小。
4. 底部 + 新建一页，Delete page（删除页），输入 DELETE 后 Ctrl+Z 恢复；保存重开验证其它页。
5. 右键打开方式：drawio.svg 有画布、SVG 图片和原始文本；普通 svg 有图片与原始文本。编辑画布、保存，再切换图片；预览页可 Refresh。旧的用户默认关联优先。
6. 关掉全部绘图页，进程内存应下降；Winc 0.4.0 的进程缓存期为五分钟（非立即退出），关闭 Winc 则结束。不要用强杀进程验证，以免丢未保存数据。
7. 对原版 draw.io/VS Code 插件反向打开仍按 QUALIFICATION.md 验证。若不一致，保留最小可公开合成样例和 DPI/分辨率即可，不要提交私人设计。

Host reference: Winc 0.4.0 (`4b1a55ec1aafa154ffecc3122385d368af5623c8`), plugin schema and `crates/winc-app/src/app/plugins/code/views/canvas.rs`, `page_input.rs`, `code/targets.rs`, `code/saving.rs`, `code.rs`, `code/process.rs`, `file_pages/menu.rs`, `page_images.rs`; `crates/winc-preview/src/svg.rs`.

## Single-page SVG and independent export (0.26.1)
New and existing single-page .drawio.svg cannot add or duplicate pages; a multi-page Save As to .drawio.svg is refused. Historical multi-page SVGs are read without truncation and can be saved as .drawio preserving all pages, or pages can be explicitly removed and undone before saving SVG. This is a plugin design limit, not a draw.io format restriction. PNG and .drawio retain their existing multi-page behavior.

For a local .drawio, use Export → SVG / PNG (visual-only, no embedded model), Editable SVG (current page, refuses cross-page dependencies), Editable PNG (entire model, current visual range). Export never overwrites the source or another file. The stable host lacks a save-file chooser; the native text prompt confirms a new filename in the source directory, no paths. The helper stages complete bytes using an exclusive temporary file in a rooted directory and publishes by atomic no-clobber hard link; unsupported filesystem or remote sources are refused. This is separate from Save As. Editable images are not redacted; even the isolated SVG page embeds its entire page including hidden elements.

普通 drawio 的 Export 面板新增四个格式。可编辑 SVG 只嵌入当前页，若有跨页依赖则拒绝，不影响原文件；普通 SVG/PNG 不含可编辑模型。可编辑 PNG 保留全模型，不是脱敏。稳定 Winc 无另存文件选择器，因此输入同目录的新文件名确认，不覆盖旧文件；远程文件及不支持原子无覆盖链接的文件系统暂拒绝。


## v0.27.0 Native interface retest

- Settings → Native Diagrams → Interface layout: Native (default), Classic (old full-tab UI and direct drag). Change Winc UI font size/theme and verify that actual native button/text/font/scrollbar nodes follow the editor; internal drawing labels must not change. This test has not been run in the Windows desktop GUI.
- Open synthetic .drawio; use Shapes to choose/arm Rectangle. Click canvas to place or drag an ordinary shape's bounds; test List placement, center insertion, connector, properties/geometry/label and page dropdown. Toggle Shapes/Properties, resize wide and narrow, scroll native drawer; ensure canvas hit-testing and zoom/pan stay correct. Row widths are host-defined; wide content max 1200 logical px, one drawer at a time; Classic preserves full-tab and both panels.
- Save/reopen, switch Native↔Classic with unsaved changes, confirm undo/redo and file/model intact. Also retest SVG Open With, saved-image refresh and independent export from previous candidate.
- Stable 0.4.0 has no native button drag-start events or OS cursor override. Old direct library drag is available in Classic. Native mode click-to-arm uses the canvas's own events; no OS hooks. No GUI screenshots are manufactured.
- Native control trees are sent once per tab/mode, then stable-ID section/drawer updates only on relevant state changes; passive hover and idle don't rebuild the tree. The host generates actual UI font metrics/theme, and native icon masks are original, bounded SVG geometry. No external resources or new dependencies.


## v0.27.1 compact layout and Open With

Native Shapes and Properties initially folded; the canvas occupies 100% of the actual 1200 logical-pixel maximum stable Winc wide column, never a horizontal equal-width split. Opening controls uses a capped horizontal shelf above the canvas. On a 1698px logical pane Winc's 1200 cap uses about 71% of the pane; Classic mode remains the full-pane alternative. This is an explicit host limit, not an invented full-width API.

Right-click **one file in the file tree or its tab**, not inside the drawing canvas (right-click there pans). Settings → Native Diagrams → Open files: both Open draw.io and Open SVG (Image Preview) must be enabled. Stable Winc's approval is version-specific; approve the new installed version. The new svg-preview page is enabled by default; only explicit page-off records disable it. Previous custom default associations still take priority. The independent right-click **Open SVG source (text)** was removed in v0.27.2 after a crash report; choose Winc’s built-in Text Editor instead. In a clean .drawio.svg Native toolbar, Preview saved SVG opens read-only image in the same tab; Return to diagram preserves editable model/history. Save first before preview; no rename or overwrites. Stable Winc has no direct named-provider openFile API.

Raw SVG is normally detected as svg language and raw XML as xml; the Winc plugin placeholder is text. If explicitly assigning raw text language to the typed diagram suffix, disable Diagram shortcuts. Ordinary .drawio/.dio raw text and placeholder both may be text, so Ctrl+Z/Delete are opt-in separately (Plain diagram shortcuts off by default); toolbar, U/Shift+U/X remain functional without intercepting regular text. No hidden command forwarding.


## v0.27.2 full workspace and retired top-level action (unpublished candidate)

User verified all three built-in Open With choices in Windows 0.4.0. The separately added top-level “Open SVG source (text)” crashed Winc. This candidate removes that manifest action and the helper's entire `winc/openFile` path; stale action notifications do nothing. Exact upstream crash/panic has not been reproduced or diagnosed from a Windows log. Use the built-in Text Editor, saving or closing dirty pages first. Both original providers and raw text association remain in unchanged manifest order. Clean editable SVG can also use the toolbar Preview SVG (wide workspace) or Preview saved SVG (Compact), and Return to diagram.

The default root canvas has no fixed height. Pinned stable Winc `view/plugin_page/canvas.rs` selects `paint.area`, which is the full editor layout area from `view/plugin_page.rs`, rather than the centered row. At 1698 logical px the left library is 220 px, right properties 250 px, leaving 1228 px center, no unused centered margins. At narrow widths sidebars shrink/hide; both can fold. The actual helper protocol frame validates 1698 and fractional-DPI 1200, narrow 430, original source unchanged, optional manual dark chrome, and removed unsafe action. Winc is still responsible for native UI controls in the optional Compact mode, which retains its 1200 px cap. Actual user-specific Windows v0.27.2 GUI and crash-path retest remain pending.

Retest: install candidate ZIP and reapprove from Settings → Plugins → Native Diagrams; both Open files pages enabled. Open a copied *.drawio.svg file in the tree: there should be no separate top-level Open SVG source action, and the built-in Open With submenu should contain all three choices. Save/close before opening raw text and preview. Open diagram again, leave Interface layout as Workspace, verify left shapes/right inspector/center remainder and both panel toggles. Resize window; test direct palette drag/undo and file save. In Compact, inspect host-font controls only if desired. If any built-in option crashes, provide Winc crash log (not source diagrams).


## v0.27.3 theme presets and sidebar resizing

The Windows user confirmed v0.27.2 generally works, and requested a theme-colored workspace around a white paper and independently resizable/foldable sidebar widths. Select **Settings → Plugins → Native Diagrams → Workspace colors** to match the Winc theme manually, e.g. Winc Rice Paper (Winc 宣纸). The stable 0.4.0 `winc/initialize`, `winc/settingsChanged` and `winc/canvasFrame` wire messages have no current host theme/palette or UI font. The 16 named palettes map public Winc 0.4.0 numeric colors (see `crates/winc-theme/src/{winc,palettes,veil}.rs` at 4b1a55ec1aafa154ffecc3122385d368af5623c8), independently derive interaction shades, preserve opaque single-frame rendering and never inspect host/user configuration. The plugin's mode is not automatic or pixel-identical. Default paper remains white; explicit document backgrounds and export are untouched. Native Compact controls are host-themed, with the existing width cap.

Drag either separator to resize. The highlighted divider/grip provides the visual cue because stable canvas input cannot change the host OS cursor. The existing toolbar toggles collapse and restore the remembered widths for each open tab; the narrow-window auto-hide does not erase them. The central draw viewport remains at least 240 logical px when possible, with minimum sidebars 145 and 188 and maximum 600. Divider drag does not move diagram coordinates or consume document undo history, and can cancel. Native protocol tests use actual RGBA frames, 1.25 DPR mouse events, two simultaneous tabs, fold/unfold, narrow/wide restore, mid-session palette change, all-opaque pixels, white paper and unchanged model/exports. Real Windows GUI confirmation remains pending.

The exact host-source checks remain required on every CI run. The previous real Linux GUI OCR/approval harness is available as a manual workflow dispatch option, not silently declared passing or retried on every push. User's Windows GUI is the actual acceptance path.

Retest: install the new ZIP, confirm version and existing Open With associations. Select the same theme from Workspace colors, open a diagram copy, verify the panels/toolbar/footer and surround but white or explicitly chosen paper color. Drag each separator, fold/unfold from the top buttons, narrow/resize and check restored widths. Drag a shape, Undo, save and reopen, ensuring artifact unaffected.


## v0.28.0 Classic menus and user-authorized followed appearance

The user requested automatic matching of a custom Solarized palette plus configured UI font and size (example 13 px, weight 620). Stable Winc 0.4 has no palette/font wire messages. The default follows only the verified installed plugin data root's config fields and selected theme, with read-only checks above; use manual Workspace colors and disable Follow Winc interface font to opt out. No private file examples or screenshots used. For Windows the OS font registry resolves a selected family; the independent renderer picks a nearest available static face and reports it rather than pretending to render a variable 620 instance. Theme status and UI face are available in the new Settings dropdown.

Real official Classic Shadow: click a synthetic rectangle and toggle Shadow. The original saved `tests/qualification/official-shadow.drawio.svg` contains shadow=1 and actual browser SVG filter with black at 25%, offset 2/3 and 2px blur. The native renderer approximates this only for opaque, plain, axis-aligned filled rectangles with standard one-point stroke via a bounded tile mask shared by raster and SVG paths, preserves model IDs, and refuses unsupported shadow combinations on image export. The native-generated `tests/qualification/native-shadow-reverse.drawio.svg` is a synthetic editable reverse-test fixture. No upstream implementation code copied.

Retest copied file: follow custom theme, verify the Settings menu reported face/size and theme ID; six Classic menus, zoom dropdown, resize/fold, full canvas toggle and collapse. Select plain rectangle, test fill/line/shadow and undo/redo. Select simple connector and test markers and routing without losing its waypoints. Save/reopen. The original Windows crash-triggering custom OpenFile action remains absent. Linux GUI smoke remains explicitly manual, not a passing claim; real Windows Winc and exact user-selected PingFang face/weight are pending user-side verification.

## v0.29.0 stage 2 and follow-up input/layout feedback

Using a synthetic two-node connected diagram only: verify that Scratchpad + stores the selection with name, that dragging to the expanded Scratchpad does not move or dirty the original, that clicking/dragging its entry inserts fresh cells and remapped internal connector, that pencil controls rename/reorder/delete and work after reopening Winc. Test ordinary/current-page styles, blank labels, grouped search, left-panel scrolling and 25 new common shape outlines. Do not use a private diagram for shared screenshots. On the right export tab set UI size 13 / 17 / 24, shrink the sidebar and window, scroll the right-hand inspector, check output dimensions and both SVG/PNG explanation rows no longer overlap buttons. Ctrl+left-button drag over a shape must pan without modifying it; Shift+wheel horizontally moves the viewport, while left library and right inspector scroll only themselves. Ctrl+wheel zoom remains Winc's native pinch gesture. Candidate is not a full desktop GUI verification; test with a saved copy and report the exact behavior.


## 0.30.0 stage 3 Windows retest

Use a new disposable synthetic .drawio. In Workspace, Table → 3×3, double-click a cell, add one row and one column via the inspector, Alt-drag a cell to move the whole table, then Undo/Redo. Save/reopen to check retained text and relative cell geometry. Freehand → drag a short stroke, cancel a second stroke with Escape, check only one new object; Undo/Redo. Add three rectangles with two directed connectors, select them, choose Layout → Vertical flow and Undo; check geometry and edge endpoints. Export editable SVG/PNG and reopen the SVG in original draw.io (including the original VS Code draw.io extension, not just the native helper). Check menus at the configured UI font and 125% DPI. Do not use a company diagram for this qualification. These are test-candidate instructions, not claims of actual Windows GUI success.


## 0.30.1 three-item real Windows feedback retest

In a new synthetic diagram with a rectangle, text, rounded rectangle, orthogonal arrow and ellipse, clear selection, click Arrange and verify it stays selected and prompts to select shapes; select a rectangle and check the existing geometry controls. Open Scratchpad and In this diagram: disclosure/pencil and zoom dropdown should display even in a font without symbol glyphs. The current-page palette shows representative supported styles; click one, confirm a blank-label copy with new ID, change page, check refreshed palette, and undo. Unsupported custom/locked/hidden/resource-backed items are intentionally not reusable. The independent synthetic fixture and packed helper test verify these paths; real Windows Winc desktop remains the user's retest.


## 0.30.2 closed-shape recognition retest

A new independent synthetic XML fixture tests two framed text-style rectangles with identical style, a narrow bar with the same style but distinct aspect ratio, a standalone connectable rectangle, a plain label shape, an actual closed polygon picker, a small ellipse and a parent with pure child label. Seven reusable outline types are shown; open edge/stroke, pure text (even if already referenced), explicit nonconnectable/hidden and unsafe resource items are not copied. Click each reusable type, verify preserved size/style and new blank identity, switch pages and Undo. The packed helper screenshot demonstrates this path, not the real Windows Winc GUI. Retest using a disposable copy.


## 0.30.3 same-type and composite retest

Use independent disposable shape models. Differently sized and colored rectangles and trapezoids should each occupy only one slot. A rectangle containing a triangle and a short line is not an ordinary rectangle; scaled but proportional copies coalesce, and shifting the internal triangle creates a distinct type. Reuse both composites and inspect their child structure, relative coordinates, new blank labels and new IDs, then Undo. Also verify a strict closed inline stencil with interior stroke-only paths, where these are the actual format used. Complex unknown stencils/resources are not interpreted. No original user design or private screenshot is used; the exact source representation of the reported register-like item is not confirmed.


## 1.0.0 final Windows acceptance

The Windows user confirmed 0.30.3 worked and explicitly requested the formal 1.0.0 GitHub release on 2026-12-29. Only release metadata and documentation change. Prior feedback reports and candidate retest steps are retained as history. This is overall user acceptance, not a claim that the original VS Code extension or Windows independent memory measurements have been separately verified; see QUALIFICATION.md. Preserve feature freeze and use synthetic/sanitized bug reports for maintenance.


## v1.0.2 local candidate: connector caption geometry

Use a disposable diagram copy. Reopen its last-saved SVG image and compare it with the drawing at a matching scale. For a simple straight or orthogonal connector, the caption follows cumulative routed length plus the relative x progress, signed y displacement normal to the segment, and any explicit mxPoint offset. Non-relative edge labels use the midpoint of the endpoints and its explicit offset. This placement is shared by canvas, native image export and image bounds. Longer ordinary edge labels are measured instead of forcing the previous fixed width; common vertex label margins scale with zoom.

The candidate does not promise original draw.io's full HTML/CSS font shaping, all custom label styles or independent edge-child relative label geometry. Source models and unknown XML remain preserved. If a specific cell or caption is still visibly different, use a small anonymized copy of just the affected vertex/connector and its relevant relative geometry, offset and style, not an entire confidential diagram. Save before refreshing the read-only SVG preview. This is a local test build, not a published release or registry update.

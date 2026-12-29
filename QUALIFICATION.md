# v0.26.0 final feature-frozen test candidate / 最后测试候选

Not 1.0.0 yet. No new shape rounds, no full mxGraph parity claim. Only correction of proven defects and the remaining qualification tests before 1.0.

## Actual original-editor reverse verification (2026-12-29, Singapore time)

The original Classic editor exported a selected expanded Vertical Container with ellipse. With transparent background and 13px border its artwork measured 228×228; the SVG had a white header and transparent container body. The original editor embedded only the selected two objects in one new page even though the dialog offered all pages. **Native Diagrams deliberately retains the complete original model** instead: selection controls the artwork, not what information is embedded. Do not share an editable PNG/SVG to redact a diagram; unselected/hidden objects and other pages are recoverable.

The original editor also produced a seven-page editable PNG of Page-5's expanded containers/list and connector. Native output and reopening preserve all seven pages with exact model metadata; original/native sampled transparent body/header alpha agrees and the native selection crop is the same 228×228. The actual original multilayer fixture confirms stacking, group child and connector preservation; hiding a layer excludes its artwork and connected hidden edges without deleting them.

Cloud browser File → Open from → Device did not expose a supported chooser (10-second timeout). The site's **ordinary File → Open from → URL** did succeed for both actual Native Diagrams-generated, public synthetic images:

- [Native SVG fixture](https://raw.githubusercontent.com/EthanDot666/winc-native-diagrams/0ecc1265ace4a112a98117a763cf888f24cba73b/tests/qualification/native-full-containers.drawio.svg)
- [Native PNG fixture](https://raw.githubusercontent.com/EthanDot666/winc-native-diagrams/0ecc1265ace4a112a98117a763cf888f24cba73b/tests/qualification/native-full-containers.drawio.png)

Both opened as editable graphs in actual app.diagrams.net, with seven matching page IDs. On Page-5 both showed 10 shapes and one connector. In SVG, double-clicked the child List Item, changed its text to SVG verified, then used original Undo and confirmed List Item restored. In PNG selected the actual connector; the original UI identified Connector from Item 1 to Horizontal Container. Page-7 showed Start and 验证流程 on two lines. No edits were published or saved externally. Only public synthetic files were used, not private documents. This is direct reverse interoperability evidence for the original web editor; not a Windows host GUI or VS Code extension test.

## Remaining 3–5 minute local checks / 请在 Windows 实测

Assumes Winc 0.4.0 and the original VS Code draw.io extension are already installed. Use copies only.

1. In Winc, close any Native Diagrams tabs. Settings → Plugins → add/import ZIP, select the candidate's combined x64 ZIP. Enable the plugin and approve only its declared helper and workspace file permissions as needed. If returning to v0.25.0, close tabs and reinstall the earlier combined ZIP. Disable the installed plugin from its management entry; use Remove/Uninstall if offered by your Winc build. Saved source files are separate and should remain. No folder deletion is required.
2. Download [original seven-page sample](tests/fixtures/official-expanded-containers.drawio.png) and [original two-layer sample](tests/fixtures/official-layer-locked-reordered.drawio). Open the first copy in Native Diagrams, click Page-5, select the Vertical Container title, top Export → Selected artwork, transparent, border 13. Expected preview size 228×228. Save As trial.drawio.svg and trial.drawio.png (not plain .svg/.png). Reopen both in Winc, check seven page tabs, Page-5 connection and Page-7 bilingual label. Change a label and Undo/Redo, save a .drawio source copy, close/reopen. For a new-file smoke test create an empty demo.drawio and insert/connect two shapes. Open the two-layer copy, hide Blocks and check only Upper and 控制 remain on canvas and in image artwork; show again or undo. Close Winc and reopen the saved source.
3. **Original VS Code extension (still unverified):** Open both files through the installed Draw.io Integration extension using “Open With…” if needed. Verify seven tabs and Page-5 10 shapes/1 editable connector, Page-7 bilingual text. Double-click List Item to verify editing (then Undo or discard). The public native outputs above are immediate alternatives if not generating images yet. Optionally repeat official website File → Open from → Device with your locally generated copies.
4. Windows Task Manager: report Winc/helper idle, file opened, and tab closed (helper may exit when Winc closes it). Please include one screenshot of the entire Winc desktop window and report whether saving/reopening, selection crop, input focus and undo work. These readings are not a claim about DWM memory. No need to share personal diagrams, paths, server details, tokens or private screenshots.

If any step fails, record the actual error and the synthetic file used. Do not force-save over important files. See the bug-report template. If GUI and VS Code reverse-open pass with no data-corruption or crash blocker, the remaining release qualification is complete; otherwise remain at a candidate and correct only verified bugs.


## 0.30.0 stage 3 candidate evidence

The synthetic original table, Freehand and directed-flow XML fixtures were obtained by actually operating Classic. The packed-helper stage3_tools_protocol.py test drives Insert/Shapes/Table/Freehand/Layout, table cell editing and guarded structural mutations, whole-table pointer movement, cancelled and committed strokes, layout undo, editable SVG/PNG model embedding and source-byte preservation. Exact unsafe structures are refused. The final finite supported/unsupported matrix is in ROADMAP.md. The actual Windows desktop and original VS Code extension GUI remain user qualification gates.

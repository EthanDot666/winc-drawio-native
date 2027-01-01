# Native Diagrams

A lightweight, native drawing editor embedded in Winc for block diagrams, flowcharts, architecture diagrams and everyday draw.io files. Edit diagrams without Electron, WebView or an external browser. The drawing canvas, shape library and inspectors run in a compiled Go helper.

## Features

- **Draw and connect:** 58 native shapes across General, Advanced, Basic, Arrows and Flowchart, searchable in English and Chinese; drag shapes into the canvas, adjust geometry and connect them with editable endpoints and waypoints.
- **Organize:** resize or collapse both sidebars, zoom and pan, align and distribute shapes, change layer order, group compatible shapes, and manage multiple pages in ordinary draw.io documents. Includes undo/redo and a guarded tab-local subgraph clipboard.
- **Format:** fill, line, text, transparency, basic rich-text preview, rotation, mirroring, grid, paper and background controls.
- **Reuse and draw:** local Scratchpad, current-diagram shape types, rectangular tables (1–12 rows/columns), bounded freehand strokes, and four basic horizontal/vertical flow and tree layouts.
- **Save and export:** ordinary and compressed `.drawio`, `.dio` and `.drawio.xml`, editable `.drawio.svg` and `.drawio.png`, plus ordinary SVG/PNG image export for supported content.

## Installation

Windows and Linux x64/ARM64 are supported by the community registry packages. On Winc releases that offer community code plugins, open **Settings → Plugins → Browse** and find **Native Diagrams**. Winc 0.4.0 does not list community code plugins; use the combined Windows/Linux x64 installation ZIP from [GitHub Releases](https://github.com/EthanDot666/winc-native-diagrams/releases) with **Settings → Plugins → Add from ZIP**. Enable the plugin and approve its declared file and bundled-helper process permissions.

The current formal release is [v1.0.2](https://github.com/EthanDot666/winc-native-diagrams/releases/tag/v1.0.2). The optional [v1.0.3 preview](https://github.com/EthanDot666/winc-native-diagrams/releases/tag/v1.0.3) adds the Winc 0.4.408 live appearance protocol, retaining backward compatibility. Its real desktop GUI and marketplace installation have not been independently verified. Existing manual ZIP installations are not assumed to migrate automatically to registry updates.

## Quick start

1. Create an empty `.drawio` file in a project and open it. If it opens as text, right-click and select **Open With → Open draw.io**.
2. Drag a shape from the left-hand library, then double-click its label to edit text. Select shapes to adjust styles or geometry in the right-hand inspector.
3. Drag a shape’s connection handle to another shape; select an edge to adjust its endpoints or waypoints. Ctrl+left-drag pans; Shift+wheel scrolls horizontally.
4. Use Winc Save to preserve the editable diagram. Select **Export** with no object selected for drawing/paper scope, background and margin settings. For supported artwork, save or export images with the desired extension.
5. For `.drawio.svg`, **Open With → Open SVG (Image Preview)** displays the last saved SVG. Save and refresh to see changes. Ordinary `*.svg` retains Winc’s normal opener.

For important drawings, keep a source copy before editing.

## Compatibility and limits

Native Diagrams implements a bounded, local subset of diagrams.net, not the full original editor or VS Code extension. It preserves unknown XML and refuses unsupported image export instead of producing misleading artwork. Complex stencils, nested transforms, arbitrary HTML/CSS, complete font shaping, irregular tables, complex routers, online templates and collaboration are outside the supported subset.

- Ordinary diagrams may have multiple pages; saving `.drawio.svg` requires a single-page model. PNG can embed all original pages. Editable images can include hidden or unselected model data and must not be treated as redacted.
- Native single-line input accepts valid UTF-8, at most 10,000 Unicode scalars, with no control characters; the source XML dialog also has a 16 KiB cap. Use an external text copy for larger/formatted XML.
- Follow Winc or choose a manual palette/font. In the preview release, the stable 0.4.408 host supplies live palette and interface size; UI family/weight still come from scoped local configuration or fallback fonts, not the editor font. Document colors and export stay independent of chrome appearance.

## Data and permissions

The plugin runs locally, with no telemetry, networking or cloud synchronization. Its `file` and scoped process permissions launch only the bundled native helper and stage opened diagrams/frames/saves through Winc. Explicit export creates a new file beside the local source without overwriting an existing destination.

Followed appearance can read the verified Winc installation manifest, bounded `config.json` (theme, lightTheme, darkTheme, ui.font, ui.size and ui.fontWeight), and selected `themes/<id>.json` when live colors are unavailable. Windows fallback can read the system appearance and installed-font registry values; Linux can optionally invoke fixed `/usr/bin/fc-match` for a requested font family. No arbitrary shell command, font download or configuration write. Scratchpad explicitly stores bounded selections, including labels/internal connections, in local plaintext `dot.drawio-native-data/scratchpad.json`; do not add confidential selections unless local persistence is intended.

## Screenshots and documentation

[Shape library and canvas](https://github.com/EthanDot666/winc-native-diagrams/blob/06ab9ee80d867df3fd0a555008fd23b71bbe50c9/docs/screenshots/shape-library.png) · [Connector editing](https://github.com/EthanDot666/winc-native-diagrams/blob/06ab9ee80d867df3fd0a555008fd23b71bbe50c9/docs/screenshots/connector-controls.png) · [Style controls](https://github.com/EthanDot666/winc-native-diagrams/blob/06ab9ee80d867df3fd0a555008fd23b71bbe50c9/docs/screenshots/style-opacity.png)

Screenshots show the actual rendered plugin canvas with synthetic demo drawings, not the full Winc desktop.

[Detailed guide](https://github.com/EthanDot666/winc-native-diagrams/blob/main/GUIDE.md) · [Compatibility limits](https://github.com/EthanDot666/winc-native-diagrams/blob/main/QUALIFICATION.md) · [Changelog](https://github.com/EthanDot666/winc-native-diagrams/blob/main/plugins/native-diagrams/CHANGELOG.md) · [Build](https://github.com/EthanDot666/winc-native-diagrams/blob/main/BUILD.md)

## License

Author: Ethan Dot. Source available under [MITNC-1.0](https://github.com/EthanDot666/winc-native-diagrams/blob/main/LICENSE). Third-party licenses and notices remain separate in `licenses/`. Native Diagrams is independently developed and not affiliated with Winc or draw.io Ltd. draw.io is a registered trademark of draw.io Ltd.

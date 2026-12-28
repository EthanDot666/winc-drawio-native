# Draw.io Diagrams Native
Experimental native Winc 0.4.0 plugin. Uses the stable canvas and staged file APIs; no browser, WebView, Electron or external desktop window. The executable is a compiled Go renderer and document model. This is not the official draw.io editor. It intentionally targets basic diagrams first; full mxGraph compatibility is a longer-term goal. Use a copy for first testing.

## 0.2.0
Classic-inspired editor layout: top toolbar, draggable shape library, gridded canvas, Style/Text/Arrange property panel and bottom page tabs. The right panel offers direct colors, line widths, dashed lines, font size and precise geometry inputs. Panes can be collapsed. No additional runtime or browser.

See [Chinese documentation](README.zh-CN.md) and [compatibility gate](tests/COMPATIBILITY.md).

Author: Ethan Dot.

## License

Starting with v0.2.1, this project uses [MIT + NO CLAUDE (MITNC-1.0)](LICENSE), a source-available license (not OSI-approved open source). Versions through v0.2.0 remain available under the MIT license supplied with those versions. Third-party code and fonts retain their original licenses in `licenses/`. The MITNC-1.0 text is from [the original version](https://github.com/the-shop/mitnc/blob/main/versions/MITNC-1.0/LICENSE); only the copyright holder line was adapted.

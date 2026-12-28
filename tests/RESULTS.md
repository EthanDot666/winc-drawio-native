# v0.1.0 validation
- Winc 0.4.0 Linux official CLI: manifest check 0 errors / 0 warnings; pack validated.
- Go 1.27.5 go vet / go test (6 focused tests; preserve unknown XML, compression, embedded SVG/PNG round trips, refuse unsupported image export, interaction & undo/redo, malformed/oversized input).
- Linux & Windows x64 CGO-disabled native binaries, built with -trimpath -ldflags="-s -w".
- Linux binary integration using Winc 0.4.0 documented JSON-RPC protocol: stage read, render 1000 x 700 RGBA, create two shapes, edit Chinese/English labels using simulated host input, connect, stage save, parse saved XML, confirm save, close and exit. Original file untouched until simulated host publishes. RSS after active canvas: 49472 kB (~48.3 MiB), not a Windows or whole Winc measurement.
- Not tested in actual Winc GUI: no graphical display available in cloud environment. Verify on Windows with copied sample before editing important files.

## 0.2.0 (2026-12-28)
- 11 Go tests (including complex file format round-trip, native classic UI, responsive frames) and go vet passed.
- Real Linux binary protocol test exercised palette click-draw and drag-drop, native input, direct fill swatch, font size, numeric geometry, connecting two shapes, staged saving, no direct original file mutation, and shutdown.
- Active protocol frame at 1000x700: ~50 MiB VmRSS for helper only (Linux, not Windows/Winc combined).
- Winc 0.4.0 Linux CLI check and pack; native Linux and Windows x64 builds.
- Actual Windows GUI, upstream draw.io reopen, and pixel-identical complex diagrams remain unverified.

## 0.2.2
- Native Diagrams branding, original monogram, page display name and README screenshots.
- 11 Go tests, vet, real Linux native canvas protocol tests and three reproducible synthetic previews passed.
- Winc 0.4.0 CLI check/pack and Windows/Linux native builds.
- Xorg dummy display could not establish local listening sockets in cloud environment; full Winc window and original-editor reopen remain unverified. The README explicitly identifies the images as native plugin protocol frames, not full desktop screenshots.
- Existing internal plugin ID and executable command names are kept for upgrade continuity; MITNC-1.0 unchanged.

## 0.3.0
- 16 Go unit tests and go vet. Winc 0.4.0 plugin check/pack and native cross-build.
- Linux native protocol: shape drag, direct quick link with fixed anchors, properties, staged saving; helper VmRSS 37,112 kB at 1000x700.
- Real official-editor-generated synthetic XML, native waypoint and label edit, staged save, source untouched. Applied resulting graph XML in actual official editor Settings → Edit diagram: changed label and orthogonal connection visibly accepted. Local file chooser unavailable; not full file reopen.
- 1280x800 frame-buffer reuse saves ~4.096 MB allocation/frame; see ROADMAP benchmark. Does not establish Windows memory results.
- Windows UI still unverified.

# v0.1.0 validation
- Winc 0.4.0 Linux official CLI: manifest check 0 errors / 0 warnings; pack validated.
- Go 1.27.5 go vet / go test (6 focused tests; preserve unknown XML, compression, embedded SVG/PNG round trips, refuse unsupported image export, interaction & undo/redo, malformed/oversized input).
- Linux & Windows x64 CGO-disabled native binaries, built with -trimpath -ldflags="-s -w".
- Linux binary integration using Winc 0.4.0 documented JSON-RPC protocol: stage read, render 1000 x 700 RGBA, create two shapes, edit Chinese/English labels using simulated host input, connect, stage save, parse saved XML, confirm save, close and exit. Original file untouched until simulated host publishes. RSS after active canvas: 49472 kB (~48.3 MiB), not a Windows or whole Winc measurement.
- Not tested in actual Winc GUI: no graphical display available in cloud environment. Verify on Windows with copied sample before editing important files.

# Render performance round, 2026-12-28

Feishu goal delivered at 20:19 UTC+08 before beginning. On same Linux
AMD EPYC 9V45 cloud host, Go 1.27.5, compare git archive of v0.7.0 against
the new code with `go test -run '^$' -bench BenchmarkNativeFrame -benchtime=15x -benchmem`.
These are repeated render operations at 1280×800 with the same RGBA buffer
and same synthetic shape layouts, not Windows Winc/DWM measurements.

| Shape count | Baseline B/op | New B/op | Baseline ms/op | New ms/op |
|---:|---:|---:|---:|---:|
| 20 | 1,803,945 | 127,273 | 15.41 | 2.46 |
| 200 | 5,412,618 | 329,364 | 29.60 | 4.42 |
| 1000 | 4,819,952 | 1,415,917 | 20.61 | 5.56 |

1000-shape allocations/op 478,891 → 21,282. Allocation bytes reduced ~71%
at 1000 vertices and ~93–94% at 20/200; benchmark wall time is a single
observed same-host run and not a guarantee. 4.096 MB savings from existing
frame-buffer reuse remains. Profile found generic NRGBA At pixel allocation,
per-polygon vector rasterizer, style map/parsing and repeated ID generation.
The opaque buffer aliases a RGBA view to use the library's optimized
compositor without a second frame; rasterizer buffers reused within the
frame only and capped for retained small masks (128k pixels). Oversized
polygons use throwaway masks, no permanent larger cache; page ID counter
initializes from loaded IDs, avoids scanning/formatting every candidate,
and uses a safe rare overflow fallback. Empty numeric values avoid parsing
errors. All old protocol fixtures passed.

Compared 10 representative same-size PNGs (8 repository render screenshots
plus two protocol previews, including original/updated versions), zero pixel
difference: max per-channel difference 0, zero changed pixels, alpha 255.
This verifies these samples, not every possible input. New tests compare
opaque vector compositing to the previous generic implementation and verify
ID uniqueness with large numeric IDs and undo/redo.

| Linux native protocol | v0.7.0 VmRSS kB | New VmRSS kB |
|---|---:|---:|
| core 1000×700 | 39,788 | 31,288 |
| layers 1000×700 | 45,660 | 31,784 |
| connectors 1400×900 | 47,552 | 34,956 |
| shapes 1000×700 | 40,092 | 30,784 |
| arrange 1000×700 | 41,088 | 31,348 |

One representative run each; no extra runtime. Windows GUI/DWM still
requires real Windows verification. Raster buffer, history and XML bounds
unchanged.

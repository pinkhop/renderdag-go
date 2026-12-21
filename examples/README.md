# Runnable Examples

Each directory under `examples/` contains a standalone, zero-dependency `package main` program demonstrating a core capability of `github.com/pinkhop/renderdag-go`.

| Example | Command | What It Demonstrates |
| --- | --- | --- |
| [`basic`](./basic/main.go) | `go run ./examples/basic` | Four-ticket branch and diamond join across `BoxDrawing` (Curved), `BoxDrawing` (Square), `ASCII`, `ASCIILarge`, and compact (`MinRowHeight: 1`) layouts. |
| [`vcs-log`](./vcs-log/main.go) | `go run ./examples/vcs-log` | Newest-first commit log with multi-line messages, `Indirect` elided edges (`DashStyleOnce`), `Anonymous` omitted targets, `Reserve`, and `LinkLinePlacementBottom`. |
| [`colored`](./colored/main.go) | `go run ./examples/colored` | Per-edge ANSI coloring via `BuildLineIDAllocatorFromRules` and typed `NextFragments`, comparing all three `ColorRulePresets` alongside independent node-glyph styling. |
| [`cycles`](./cycles/main.go) | `go run ./examples/cycles` | Deterministic DFS topological sorting, back-edge detection and cycle breaking, and `[cycle -> ...]` row annotation before streaming into `TextRenderer`. |
| [`custom-glyphs`](./custom-glyphs/main.go) | `go run ./examples/custom-glyphs` | Custom `BoxDrawingGlyphs` table and `LinkGlyph` override hook, plus composing the three pipeline stages to insert downward arrival markers (`▼`) above non-entry nodes. |

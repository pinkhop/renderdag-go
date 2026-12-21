# renderdag-go

[![CI](https://github.com/pinkhop/renderdag-go/actions/workflows/ci.yaml/badge.svg)](https://github.com/pinkhop/renderdag-go/actions/workflows/ci.yaml)
[![Go Reference](https://pkg.go.dev/badge/github.com/pinkhop/renderdag-go.svg)](https://pkg.go.dev/github.com/pinkhop/renderdag-go)
[![Go Version](https://img.shields.io/badge/go-1.27.5%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/dl/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](./LICENSE)

**Zero-dependency Go port of Meta's `sapling-renderdag` (v0.4.2) for rendering Directed Acyclic Graphs (DAGs) as vertical rail diagrams in a terminal.**

`github.com/pinkhop/renderdag-go` turns topological streams of nodes and outgoing links into compact vertical rail graphs — like `sl`, `jj`, or `git log --graph` — using pure Go (`CGO_ENABLED=0`, standard library only). It preserves exact behavioral and byte-for-byte output parity with upstream `sapling-renderdag`'s built-in renderers while offering a direction-neutral Go API, generic `[N comparable]` node identifiers, per-edge line-ID tracking, and typed styling fragments.


## Why `renderdag-go`

- **Zero External Dependencies:** Pure Go standard library (`CGO_ENABLED=0`) — import it into any CLI without pulling in a TUI framework or C toolchain.
- **Built for Narrow Terminals:** Vertical rail layout keeps deep chains within 80 columns and never duplicates node IDs on branching or diamond joins.
- **Direction-Agnostic:** Version-control tools feed commits newest-first; issue trackers and build systems feed blockers or roots first. The renderer requires only that every link target appears on a later row.
- **Generic Node IDs:** Parameterize renderers over any `comparable` type (`string`, `int`, `[32]byte` commit hashes, or custom ticket IDs) with no boxing.
- **Styling-Library Neutral:** Full line-ID tracking emits typed `TextFragment` values so callers can inject `lipgloss/v2`, raw ANSI escapes, or plain text without coupling the library to any terminal framework.
- **Upstream Parity:** Matches `sapling-renderdag` v0.4.2 byte-for-byte across its golden test suite.


## Renderer Gallery

The same four-node branch and diamond join (`NP-5gg65a` → `[NP-xgxm8k, NP-cqsrp4, NP-a5jkzt]`, `NP-cqsrp4` → `[NP-xgxm8k]`) rendered with each built-in style:

| `BoxDrawing` (Curved, default) | `BoxDrawing` (Square) | `ASCII` (Compact) | `ASCIILarge` (Expanded) |
| --- | --- | --- | --- |
| <pre>●      NP-5gg65a<br>├─┬─╮<br>│ │ ●  NP-a5jkzt<br>│ │<br>│ ●  NP-cqsrp4<br>├─╯<br>●  NP-xgxm8k</pre> | <pre>●      NP-5gg65a<br>├─┬─┐<br>│ │ ●  NP-a5jkzt<br>│ │<br>│ ●  NP-cqsrp4<br>├─┘<br>●  NP-xgxm8k</pre> | <pre>o      NP-5gg65a<br>+-+-.<br>\| \| o  NP-a5jkzt<br>\| \|<br>\| o  NP-cqsrp4<br>\|/<br>o  NP-xgxm8k</pre> | <pre>o        NP-5gg65a<br>\|\\___<br>\| \\  \\<br>\|  \|  o  NP-a5jkzt<br>\|  \|<br>\|  o  NP-cqsrp4<br>\| /<br>\|/<br>o  NP-xgxm8k</pre> |

`BoxDrawingRenderer` also includes a VT100 `DECGraphics` glyph set (`WithDECGraphicsGlyphs`) and accepts custom glyph tables and per-cell `LinkGlyph` overrides via `BoxDrawingGlyphs`.


## Quick Start

Install the module with Go `1.27.5` or later:

```console
$ go get github.com/pinkhop/renderdag-go
```

Feed nodes one row at a time in topological order, where every `Direct` or `Indirect` link points to a node appearing on a later row:

```go
package main

import (
	"fmt"

	"github.com/pinkhop/renderdag-go"
)

func main() {
	renderer := renderdag.NewTextRenderer[string]()
	fmt.Print(renderer.NextText(
		"NP-5gg65a",
		[]renderdag.Link[string]{
			renderdag.Direct("NP-xgxm8k"),
			renderdag.Direct("NP-cqsrp4"),
			renderdag.Direct("NP-a5jkzt"),
		},
		"●",
		"NP-5gg65a",
	))
	fmt.Print(renderer.NextText("NP-a5jkzt", nil, "●", "NP-a5jkzt"))
	fmt.Print(renderer.NextText(
		"NP-cqsrp4",
		[]renderdag.Link[string]{renderdag.Direct("NP-xgxm8k")},
		"●",
		"NP-cqsrp4",
	))
	fmt.Print(renderer.NextText("NP-xgxm8k", nil, "●", "NP-xgxm8k"))
}
```

Output:

```text
●      NP-5gg65a
├─┬─╮
│ │ ●  NP-a5jkzt
│ │
│ ●  NP-cqsrp4
├─╯
●  NP-xgxm8k
```


## Three-Stage Pipeline

`renderdag-go` exposes the same modular three-stage pipeline as `sapling-renderdag` v0.4.2, so you can use `TextRenderer` for the common streaming path or invoke stages independently to cache row shapes or prefix lines:

1.  **`RowShaper[N comparable]`** converts `(node, links)` rows into abstract `RowShape[N]` values containing column placement, `LinkCell` bitmasks, termination flags, and optional `RowLineIDs`.
2.  **`PrefixLineRenderer[N comparable]`** turns each `RowShape[N]` into left-side `PrefixLine` entries holding a glyph placeholder and optional line IDs. Built-in implementations are `BoxDrawingRenderer`, `ASCIIRenderer`, and `ASCIILargeRenderer`.
3.  **`TextFormatter`** fills node-glyph slots, attaches multi-line messages, enforces `MinRowHeight`, and emits strings, `[][]TextFragment`, or `iter.Seq[TextFragment]`.


## Built-In Renderers & Options

Pass any `PrefixLineRenderer[N]` to `NewTextRendererWithPrefixLines`, and call `Configure` (or pass `Options` to `NewRowShaperWithOptions`) to customize layout:

| Option | Default | Effect |
| --- | --- | --- |
| `MinRowHeight` | `2` | Minimum lines emitted per node row (`0` or `1` omits blank-connector pad lines). |
| `StaggerConsecutiveDisconnectedNodes` | `false` | Shifts consecutive unallocated nodes into alternating columns when `MinRowHeight <= 1`. |
| `Style.DashStyle` | `DashStylePersistent` | `DashStylePersistent` keeps indirect edges dashed; `DashStyleOnce` marks indirect once, then continues solid. |
| `Style.LinkLinePlacement` | `LinkLinePlacementTop` | `LinkLinePlacementTop` places link lines directly beneath node lines; `LinkLinePlacementBottom` puts extra message padding above link lines. |
| `Style.CrossingPriority` | `CrossingPriorityRendererDefault` | Controls whether horizontal or vertical strokes stay continuous at crossings. |
| `Style.ColumnSpacing` | `1` | Columns between adjacent vertical rails (`BoxDrawing` honors `0`; `ASCIIRenderer` uses at least `1`; `ASCIILargeRenderer` uses at least `2`). |
| `Style.TextGap` | `1` | Extra spaces between the graph prefix and message text. |


## Line-ID Coloring & Typed Fragments

Enable upstream's full line-ID tracking engine with `BuildLineIDAllocatorFromRules` (or a custom `LineIDAllocator[N]`), then stream typed `TextFragment` values via `NextFragments` or `NextLines`:

```go
allocator, err := renderdag.BuildLineIDAllocatorFromRules[string](renderdag.ColorRulePresets[0], 6)
if err != nil {
	return err
}
renderer := renderdag.NewTextRenderer[string]().WithLineIDAllocator(allocator)

for frag := range renderer.NextFragments(node, links, "●", message) {
	switch frag.Kind {
	case renderdag.FragmentKindGraph:
		// Style frag.Text using frag.LineID when frag.HasLineID is true.
	case renderdag.FragmentKindNodeGlyph:
		// Style the caller-supplied node glyph independently.
	case renderdag.FragmentKindPadding, renderdag.FragmentKindMessage, renderdag.FragmentKindNewline, renderdag.FragmentKindUnspecified:
		// Emit padding, message text, and line terminators verbatim or styled.
	}
}
```

The three built-in `ColorRulePresets` match `sapling-renderdag` v0.4.2:

1.  `"target,incoming,free"` — reuse target IDs, then unused incoming IDs, then the lowest free ID.
2.  `"incoming,next-free"` — continue incoming IDs and cycle through free IDs for new branches.
3.  `"single:node-lane,lane"` — use the node column for single-link rows and the target column otherwise.


## Runnable Examples

Standalone programs under [`examples/`](./examples/) demonstrate each major workflow with zero extra dependencies:

| Example | Command | What It Demonstrates |
| --- | --- | --- |
| [`basic`](./examples/basic/main.go) | `go run ./examples/basic` | Four-ticket diamond rendered across every built-in style and compact mode. |
| [`vcs-log`](./examples/vcs-log/main.go) | `go run ./examples/vcs-log` | Newest-first commit log with multi-line messages, `Indirect` links, `DashStyleOnce`, `Anonymous` targets, `Reserve`, and `LinkLinePlacementBottom`. |
| [`colored`](./examples/colored/main.go) | `go run ./examples/colored` | Per-edge ANSI rail colors comparing all three `ColorRulePresets`. |
| [`cycles`](./examples/cycles/main.go) | `go run ./examples/cycles` | Deterministic DFS cycle breaking with `[cycle -> ...]` annotations. |
| [`custom-glyphs`](./examples/custom-glyphs/main.go) | `go run ./examples/custom-glyphs` | Custom `BoxDrawingGlyphs` table, `LinkGlyph` override, and three-stage composition inserting `▼` arrival markers. |


## Handling Cycles

Like `sapling-renderdag`, `RowShaper` and `TextRenderer` assume an acyclic row stream where every link target appears on a later row. For graphs that may contain cycles (such as post-merge issue-tracker blocker cycles), run a DFS topological sort first, omit back-edges from `links`, and annotate broken targets on the node's message line. See [`examples/cycles/main.go`](./examples/cycles/main.go) and `ExampleTextRenderer_cycleBreaking` in [`example_test.go`](./example_test.go) for runnable walkthroughs.


## Terminology Mapping to `sapling-renderdag` v0.4.2

`renderdag-go` uses one direction-neutral vocabulary across the entire package:

| `renderdag-go` | `sapling-renderdag` |
| --- | --- |
| `Link[N]` | `Ancestor<N>` |
| `Direct(n)` | `Ancestor::Parent(n)` |
| `Indirect(n)` | `Ancestor::Ancestor(n)` |
| `Anonymous()` | `Ancestor::Anonymous` |
| `RowShaper[N]` | `GraphRowShaper<N>` |
| `RowShape[N]` | `GraphRowShape<N>` |
| `RowShape.IsEntry` / `IsTerminal` | `is_head` / `is_root` |
| `RowShape.HasMultipleTargets` | `merge` |
| `RowShape.TargetColumns` | `parent_columns` |
| `RowShape.ContinuationLine` | `ancestry_line` |
| `NodeCellDirect` / `NodeCellIndirect` | `NodeLine::Parent` / `NodeLine::Ancestor` |
| `PadCellDirect` / `PadCellIndirect` | `PadLine::Parent` / `PadLine::Ancestor` |
| `LinkCellNode` | `LinkLine::CHILD` |
| `BoxDrawingGlyphs[N]` | `BoxDrawingGlyphSet` |
| `TextFormatter` | `PrefixLinesToText` |
| `TextRenderer[N]` | `GraphTextRenderer<N>` |
| `LineIDSet` | `LineIds` (`SmallSet`) |
| `LineIDAllocator[N]` | `LineIdAllocator<N>` |
| `BuildLineIDAllocatorFromRules` | `build_line_id_allocator_from_rules` |


## Development & Contributing

Tool versions (Go `1.27.5` and all linters and scanners) are pinned in [`mise.toml`](./mise.toml) and [`mise.lock`](./mise.lock).

```console
$ mise install
$ make ci
```

Common [`Makefile`](./Makefile) targets:

- `make format` — rewrite hand-written Go files with `goimports` and `gofumpt`.
- `make lint` — verify formatting and run `go vet`, `staticcheck`, `errcheck`, `ineffassign`, `exhaustive`, `misspell`, and `typos`.
- `make security` — run `gosec` and `govulncheck`.
- `make test` — run unit and example tests under `-race`.
- `make ci` — run `lint`, `security`, and `test-units`.

See [`CONTRIBUTING.md`](./CONTRIBUTING.md) for contribution guidelines, [`AGENTS.md`](./AGENTS.md) for repository orientation and invariants, and [`SECURITY.md`](./SECURITY.md) for vulnerability reporting.


## Attribution & License

`renderdag-go` is a Go port of [`sapling-renderdag`](https://crates.io/crates/sapling-renderdag) (version `0.4.2`, located at `eden/scm/lib/renderdag` in [`facebook/sapling`](https://github.com/facebook/sapling/tree/main/eden/scm/lib/renderdag)), originally developed by Meta Platforms, Inc. and affiliates under the MIT License.

This project is released under the MIT License. See [`LICENSE`](./LICENSE) for both Meta's original copyright notice and PinkHop's copyright notice.

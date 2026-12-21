# Agents Guide: renderdag-go

This document orients AI coding agents working in the `renderdag-go` repository. It describes the repository layout, three-stage rendering architecture, upstream licensing guardrails, and engineering conventions.


## Project Overview

`github.com/pinkhop/renderdag-go` is a zero-dependency Go `1.27.5` port of Meta's MIT-licensed `sapling-renderdag` library (v0.4.2). It renders Directed Acyclic Graphs (DAGs) as vertical terminal rail diagrams — similar to `sl`, `jj`, or `git log --graph` — in a single root package `package renderdag` with pure direction-neutral terminology, generic `[N comparable]` node identifiers, a full line-ID coloring engine, and typed output fragments for external styling layers.


## Repository Layout

All library source code and tests live in the single root package `package renderdag`, with standalone runnable demonstrations under `examples/`:

```text
.
├── .editorconfig                   # Cross-editor formatting rules
├── .gitattributes                  # Line-ending and diff attributes
├── .github/
│   ├── ISSUE_TEMPLATE/             # Bug report and feature request forms
│   ├── PULL_REQUEST_TEMPLATE.md    # Pull request summary and checklist
│   ├── dependabot.yaml             # Weekly GitHub Actions update configuration
│   └── workflows/
│       ├── ci.yaml                 # Lint, security, and cross-platform tests
│       └── release.yaml            # Semver tag verification and draft release
├── .gitignore                      # Git ignore rules
├── .markdownlint.json              # Markdown house-style linter configuration
├── AGENTS.md                       # Agent orientation and repository guardrails
├── CONTRIBUTING.md                 # Contributor guide and local verification steps
├── LICENSE                         # MIT License (PinkHop and Meta attribution)
├── Makefile                        # Format, lint, security, test, and CI targets
├── README.md                       # Library overview, gallery, and quick start
├── SECURITY.md                     # Vulnerability reporting policy
├── ascii.go                        # Compact ASCII and large ASCII prefix renderers
├── ascii_test.go                   # Upstream ASCII and large ASCII golden tests
├── box_drawing.go                  # Curved, Square, DECGraphics, and custom glyph renderers
├── box_drawing_test.go             # Upstream box-drawing and custom-glyph tests
├── coloring.go                     # LineIDSet, rule-based allocator, and segment tracking
├── coloring_test.go                # Upstream coloring gallery and allocator tests
├── column.go                       # Internal lane reservation and column list
├── dag_helper_test.go              # Test-local fixture definitions and width checks
├── doc.go                          # Package GoDoc and upstream terminology mapping
├── example_test.go                 # Runnable Go Example* doc tests
├── examples/                       # Standalone runnable demonstration programs
│   ├── README.md                   # Index of runnable examples
│   ├── basic/main.go               # Four-ticket diamond across built-in styles
│   ├── colored/main.go             # ANSI rail styling across all ColorRulePresets
│   ├── cycles/main.go              # DFS cycle breaking and row annotation
│   ├── custom-glyphs/main.go       # Custom glyph table and three-stage arrow composition
│   └── vcs-log/main.go             # Multi-line commit log with indirect/anonymous links
├── formatter.go                    # Stage 3: TextFormatter and typed TextFragment output
├── formatter_test.go               # Stage-3, fragment, generic-ID, and option tests
├── go.mod                          # Go module definition (zero external dependencies)
├── mise.lock                       # Reproducible mise tool lockfile
├── mise.toml                       # Pinned Go toolchain and quality tools
├── pipeline_test.go                # Upstream pipeline, spacing, and placement tests
├── prefix_writer.go                # Shared continuation, DEC, and link-ID prefix writer
├── renderer.go                     # High-level TextRenderer convenience wrapper
├── shaper.go                       # Stage 1: RowShaper state machine
└── types.go                        # Direction-neutral types, enums, and bitmasks
```


## Architecture & Pipeline

The library intentionally avoids Ports and Adapters scaffolding; it is a small, cohesive Go library mirroring `sapling-renderdag` v0.4.2's three-stage pipeline without duplicating upstream's deprecated legacy builder layer:

1.  **Stage 1 — `RowShaper[N comparable]` ([`shaper.go`](shaper.go), [`column.go`](column.go), [`coloring.go`](coloring.go)):** Consumes a topological stream of `(node, links)` rows and produces an abstract `RowShape[N]` with column layout, link bitmasks (`LinkCell`), anonymous termination flags, separator hints, and optional `RowLineIDs`.
2.  **Stage 2 — `PrefixLineRenderer[N comparable]` ([`box_drawing.go`](box_drawing.go), [`ascii.go`](ascii.go), [`prefix_writer.go`](prefix_writer.go)):** Converts each `RowShape[N]` into left-side `PrefixLine` entries holding a `PrefixPartKindNodeGlyph` slot and optional line identities. Built-in implementations are `BoxDrawingRenderer` (`Curved`, `Square`, `DECGraphics`, and `BoxDrawingGlyphs.LinkGlyph` overrides), `ASCIIRenderer`, and `ASCIILargeRenderer`.
3.  **Stage 3 — `TextFormatter` ([`formatter.go`](formatter.go)):** Fills glyph slots, attaches multi-line messages, enforces `MinRowHeight`, flushes queued anonymous-termination padding lines, and outputs plain strings, `[][]TextFragment`, or `iter.Seq[TextFragment]`.

For the common streaming case, `TextRenderer[N comparable]` ([`renderer.go`](renderer.go)) wires all three stages together.

### Terminology Mapping to `sapling-renderdag` v0.4.2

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


## Non-Negotiable Invariants & Guardrails

- **Strict MIT Upstream Boundary:** When consulting `facebook/sapling`, read **_only_** files inside `eden/scm/lib/renderdag` (MIT License). Never inspect, port, or copy code from elsewhere in `facebook/sapling` — including `eden/scm/lib/drawdag` or Mercurial-derived GPLv2 modules.
- **Zero External Dependencies:** Keep `go.mod` free of external dependencies (`CGO_ENABLED=0`, standard library only) and free of `tool` directives. Do not import ANSI or TUI libraries such as `lipgloss`.
- **Exact Upstream Parity:** Preserve behavioral and byte-for-byte output parity with `sapling-renderdag` v0.4.2 across all built-in renderers, options (`MinRowHeight`, `StaggerConsecutiveDisconnectedNodes`, `DashStyle`, `LinkLinePlacement`, `CrossingPriority`, `ColumnSpacing`, `TextGap`), and line-ID coloring invariants. Do not add custom arrow modes to the built-in renderers; customization belongs in `PrefixLineRenderer` and `BoxDrawingGlyphs`.
- **Pure Direction-Neutral Vocabulary:** Use one consistent, direction-neutral vocabulary across exported types, fields, and constants. Do not add VCS-centric aliases or duplicate the legacy `OutputRendererBuilder` layer.
- **Renderer-Only Scope:** Keep `package renderdag` strictly a streaming row renderer. Do not add graph data structures, topological sort utilities, or cycle-breaking helpers to the exported API; document the pattern and demonstrate it in [`example_test.go`](example_test.go) and [`examples/cycles/main.go`](examples/cycles/main.go).
- **Single Root Package:** Keep the entire library in `package renderdag` at the repository root.


## Development, Testing & Quality Standards

- **Toolchain Pins:** Go (`1.27.5`) and every quality tool are pinned in [`mise.toml`](mise.toml) and [`mise.lock`](mise.lock). Never introduce `golangci-lint`.
- **Makefile Targets:**
    - `make format` — rewrite hand-written Go files with `goimports` and `gofumpt`.
    - `make lint` — verify formatting and run `go vet`, `staticcheck`, `errcheck -asserts`, `ineffassign`, `exhaustive -d`, `misspell`, and `typos`.
    - `make security` — run `gosec` and `govulncheck`.
    - `make test` (`make test-units`) — run unit and example tests under `-race`.
    - `make ci` — run `lint`, `security`, and `test-units`.
- **Go & Testing Conventions:** Follow Go `1.27.5` idioms (assign every returned error and document any justified `_ =` discard; use `iota` with an explicit unspecified zero value; prefer `slices`, `maps`, `min`/`max`, and `iter.Seq`). Write tests using stdlib `testing` only, `t.Parallel()` by default, `TestTypeName_Scenario_ExpectedOutcome` naming, strict Given/When/Then structure, local test data, and no mocks.
- **Formatting & Prose:** Follow [`.editorconfig`](.editorconfig) (tabs for Go, Make, and Git config files; 4-space Markdown indents; LF endings; UTF-8) and [`.markdownlint.json`](.markdownlint.json) (two blank lines before H1/H2 headers, Title Case headings, single-line paragraphs, American English, Oxford comma, and British-style quotation punctuation).
- **Self-Contained Links:** Never reference, cite, or link to gitignored local-only files from committed code or documentation.
- **Commits:** Use Conventional Commits (`type(scope): subject`).

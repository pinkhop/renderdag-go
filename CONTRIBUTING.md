# Contributing to `renderdag-go`

Thank you for your interest in contributing to `github.com/pinkhop/renderdag-go`. This guide covers local setup, project guardrails, and how changes are verified.


## Prerequisites & Local Setup

`renderdag-go` targets Go `1.27.5` and pins its toolchain and quality analyzers in [`mise.toml`](./mise.toml) and [`mise.lock`](./mise.lock). Install everything with [mise](https://mise.jdx.dev/):

```console
$ mise install
```

Run the full quality gate and standalone examples locally:

```console
$ make ci
$ go run ./examples/basic
```


## Contribution Guidelines

- **Zero External Dependencies:** Keep `go.mod` strictly standard-library-only (`CGO_ENABLED=0`). Do not add runtime dependencies, assertion frameworks, or `go.mod` `tool` directives.
- **Strict Upstream License Boundary:** `renderdag-go` is ported strictly from Meta's MIT-licensed `eden/scm/lib/renderdag` directory inside [`facebook/sapling`](https://github.com/facebook/sapling/tree/main/eden/scm/lib/renderdag). Never inspect or port code from GPLv2-licensed directories elsewhere in `facebook/sapling` (such as `eden/scm/lib/drawdag`).
- **Preserve Built-In Parity:** Built-in renderers (`BoxDrawingRenderer`, `ASCIIRenderer`, and `ASCIILargeRenderer`) and the line-ID coloring engine must preserve exact byte-for-byte parity with `sapling-renderdag` v0.4.2. New presentation styles belong in custom `PrefixLineRenderer` implementations or `BoxDrawingGlyphs` overrides.
- **Keep the API Direction-Neutral:** Use graph-neutral terminology (`Link`, `Direct`, `Indirect`, `Anonymous`, `IsEntry`, `IsTerminal`, and `TargetColumns`) rather than VCS-specific aliases.
- **Keep Scope Focused on Rendering:** Do not add graph algorithms (such as topological sorting or cycle breaking) to the exported library API. Demonstrate caller-side patterns in [`example_test.go`](./example_test.go) or [`examples/`](./examples/).


## Testing & Verification

- Use standard-library `testing` only, with `t.Parallel()` on unit tests and subtests.
- Structure tests with a single Given/When/Then scenario per test, local test data, and no mock generators.
- Name tests `TestTypeName_Scenario_ExpectedOutcome` (or `TestFunctionName_Scenario_ExpectedOutcome`).
- Before opening a pull request, run:

```console
$ make format
$ make ci
$ go test -race -cover ./...
```

Ensure every runnable program under [`examples/`](./examples/) still executes cleanly if you change public API signatures or behavior.


## Pull Requests & Commit Messages

- Format commit messages using [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `test:`, `refactor:`, or `chore:`).
- Keep pull requests focused on a single concern and describe both what changed and how you verified it.

// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var testANSIColors = []string{
	"\x1b[31m", "\x1b[32m", "\x1b[33m", "\x1b[34m", "\x1b[35m", "\x1b[36m",
}

func mustBuildAllocator[N comparable](t *testing.T, rules string, count int) LineIDAllocator[N] {
	t.Helper()
	alloc, err := BuildLineIDAllocatorFromRules[N](rules, count)
	if err != nil {
		t.Fatalf("BuildLineIDAllocatorFromRules(%q, %d) failed: %v", rules, count, err)
	}
	return alloc
}

func filterRowByLineID(rows []RowShape[string], selectedID int, hasFilter bool) string {
	maxCols := 0
	for i := range rows {
		if len(rows[i].NodeLine) > maxCols {
			maxCols = len(rows[i].NodeLine)
		}
	}
	width := maxCols * 2
	renderer := NewBoxDrawingRenderer[string]()
	var out strings.Builder
	for i := range rows {
		row := &rows[i]
		filtered := row.Clone()
		if hasFilter {
			colors := row.LineIDs
			for j := range filtered.NodeLine {
				if !colors.BeforeLink[j].Contains(selectedID) {
					filtered.NodeLine[j] = NodeCellBlank
				}
			}
			if filtered.LinkLine != nil && colors.LinkLine != nil {
				for j := range filtered.LinkLine {
					cellColors := colors.LinkLine[j]
					var mask LinkCell
					if cellColors.Vertical.Contains(selectedID) {
						mask |= LinkCellVertical | LinkCellNode
					}
					if cellColors.Horizontal.Contains(selectedID) {
						mask |= LinkCellHorizontal
					}
					if cellColors.LeftFork.Contains(selectedID) {
						mask |= LinkCellLeftFork
					}
					if cellColors.RightFork.Contains(selectedID) {
						mask |= LinkCellRightFork
					}
					if cellColors.LeftMerge.Contains(selectedID) {
						mask |= LinkCellLeftMerge
					}
					if cellColors.RightMerge.Contains(selectedID) {
						mask |= LinkCellRightMerge
					}
					filtered.LinkLine[j] &= mask
				}
			}
			for j, ids := range colors.AfterLink {
				if !ids.Contains(selectedID) {
					filtered.ContinuationLine[j] = PadCellBlank
					if filtered.TermLine != nil {
						filtered.TermLine[j] = false
					}
				}
			}
		}
		prefixes := renderer.NextPrefixLines(&filtered)
		if row.HasIndirectLink() && !filtered.HasIndirectLink() {
			for idx, line := range prefixes {
				if line.Kind == PrefixLineKindPostContinuation {
					cont := line
					cont.Kind = PrefixLineKindContinuation
					prefixes = slices.Insert(prefixes, idx, cont)
					break
				}
			}
		}
		for _, line := range prefixes {
			if line.Kind == PrefixLineKindPreNode || line.Kind == PrefixLineKindPostNode {
				continue
			}
			var text strings.Builder
			for _, part := range line.Parts {
				if part.Kind == PrefixPartKindNodeGlyph {
					text.WriteByte('o')
				} else {
					text.WriteString(part.Text)
				}
			}
			trimmed := strings.TrimRight(text.String(), " ")
			pad := max(width-displayWidth(trimmed), 0)
			out.WriteString(trimmed)
			out.WriteString(strings.Repeat(" ", pad))
			out.WriteString("  # ")
			out.WriteString(row.Node)
			out.WriteByte(' ')
			out.WriteString(prefixKindLabel(line.Kind))
			out.WriteByte('\n')
		}
	}
	return formatComparable(out.String())
}

func renderColoredLines(lines [][]TextFragment, palette []string) string {
	var out strings.Builder
	for _, line := range lines {
		for _, frag := range line {
			if palette != nil && frag.HasLineID {
				trimmedLeft := strings.TrimLeft(frag.Text, " ")
				leading := len(frag.Text) - len(trimmedLeft)
				body := strings.TrimRight(trimmedLeft, " ")
				out.WriteString(frag.Text[:leading])
				if body != "" {
					out.WriteString(palette[frag.LineID%len(palette)])
					out.WriteString(body)
					out.WriteString("\x1b[39m")
				}
				out.WriteString(frag.Text[leading+len(body):])
			} else {
				out.WriteString(frag.Text)
			}
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func renderFixtureIDs(fixture fixtureDef, prefix PrefixLineRenderer[string], alloc LineIDAllocator[string]) string {
	renderer := NewTextRendererWithPrefixLines(prefix).
		WithLineIDAllocator(alloc).
		Configure(func(opts *Options) { opts.MinRowHeight = 0 })
	for _, node := range fixture.reserve {
		renderer.Reserve(node)
	}
	var out strings.Builder
	for _, row := range buildFixtureRows(fixture) {
		for frag := range renderer.NextFragments(row.node, row.links, "o", row.message) {
			if frag.HasLineID {
				digit := strconv.Itoa(frag.LineID)
				for _, r := range frag.Text {
					if r == ' ' {
						out.WriteByte(' ')
					} else {
						out.WriteString(digit)
					}
				}
			} else {
				out.WriteString(frag.Text)
			}
		}
	}
	return out.String()
}

func buildAllocatorGallery(t *testing.T, fixture fixtureDef) string {
	t.Helper()
	type column struct {
		name  string
		lines []string
	}
	specs := []struct {
		name  string
		alloc LineIDAllocator[string]
	}{
		{"plain", nil},
		{"A", mustBuildAllocator[string](t, ColorRulePresets[0], 6)},
		{"G", mustBuildAllocator[string](t, ColorRulePresets[1], 6)},
		{"D", mustBuildAllocator[string](t, ColorRulePresets[2], 6)},
	}
	cols := make([]column, 0, len(specs))
	maxLen := 0
	for _, spec := range specs {
		text := renderFixtureIDs(fixture, NewBoxDrawingRenderer[string](), spec.alloc)
		rawLines := splitMessageLines(text)
		lines := make([]string, len(rawLines))
		for i, line := range rawLines {
			lines[i] = line
			if w := displayWidth(lines[i]); w > maxLen {
				maxLen = w
			}
		}
		cols = append(cols, column{name: spec.name, lines: lines})
	}
	width := maxLen + 6
	var out strings.Builder
	var header strings.Builder
	for _, col := range cols {
		pad := width - len(col.name)
		header.WriteString(col.name)
		header.WriteString(strings.Repeat(" ", max(pad, 0)))
	}
	out.WriteString(strings.TrimRight(header.String(), " "))
	out.WriteByte('\n')
	for rowIdx := range cols[0].lines {
		var row strings.Builder
		for _, col := range cols {
			if len(col.lines) != len(cols[0].lines) {
				t.Fatalf("column %s has %d lines, want %d", col.name, len(col.lines), len(cols[0].lines))
			}
			line := col.lines[rowIdx]
			row.WriteString(line)
			row.WriteString(strings.Repeat(" ", max(width-displayWidth(line), 0)))
		}
		out.WriteString(strings.TrimRight(row.String(), " "))
		out.WriteByte('\n')
	}
	return formatComparable(out.String())
}

func TestLineIDSet_OperationsAndOverflow(t *testing.T) {
	t.Parallel()
	// Given: sets spanning both inline (< 64) and overflow (>= 64) words.
	a := LineIDSetOf(0, 5, 63, 64, 130)
	b := LineIDSetOf(5, 64, 199)
	a.Insert(-3) // Ignored.

	// When: combining, cloning, and iterating.
	union := a.Clone()
	union.UnionWith(b)
	items := slices.Collect(union.All())

	// Then: every operation returns exact ascending results.
	if a.Contains(-3) {
		t.Errorf("negative ID should not be inserted")
	}
	if !a.Contains(130) || a.Contains(199) {
		t.Errorf("unexpected membership on a")
	}
	if a.Len() != 5 {
		t.Errorf("a.Len() = %d, want 5", a.Len())
	}
	if first, ok := union.First(); !ok || first != 0 {
		t.Errorf("union.First() = (%d, %v), want (0, true)", first, ok)
	}
	want := []int{0, 5, 63, 64, 130, 199}
	if !slices.Equal(items, want) {
		t.Errorf("union.All() = %v, want %v", items, want)
	}
	if !union.Equal(LineIDSetOf(want...)) {
		t.Errorf("Equal failed on matching sets")
	}
	if union.Equal(a) {
		t.Errorf("Equal returned true for differing sets")
	}
	var empty LineIDSet
	if !empty.IsEmpty() || empty.Len() != 0 {
		t.Errorf("zero LineIDSet should be empty")
	}
	if _, ok := empty.First(); ok {
		t.Errorf("empty.First() should return false")
	}
	highOnly := LineIDSetOf(128)
	if first, ok := highOnly.First(); !ok || first != 128 {
		t.Errorf("highOnly.First() = (%d, %v), want (128, true)", first, ok)
	}
	if highOnly.IsEmpty() {
		t.Errorf("highOnly.IsEmpty() = true, want false")
	}
}

func TestColoring_DefaultAllocatorPreservesLineID(t *testing.T) {
	t.Parallel()
	shape := func(alloc LineIDAllocator[string]) []RowShape[string] {
		shaper := NewRowShaper[string]().WithLineIDAllocator(alloc)
		return []RowShape[string]{
			shaper.NextRowShape("H", []Link[string]{Direct("A"), Direct("B")}),
			shaper.NextRowShape("A", nil),
			shaper.NextRowShape("B", []Link[string]{Direct("C")}),
			shaper.NextRowShape("C", nil),
		}
	}

	plain := shape(nil)
	assertGraphEqual(t, filterRowByLineID(plain, 0, false), `
		o     # H Node
		├─╮   # H Link
		│ │   # H PostContinuation
		o │   # A Node
		  │   # A PostContinuation
		  o   # B Node
		  │   # B PostContinuation
		  o   # C Node
		      # C PostContinuation`)

	colored := shape(mustBuildAllocator[string](t, ColorRulePresets[0], 4))
	assertGraphEqual(t, filterRowByLineID(colored, 0, true), `
		o     # H Node
		│     # H Link
		│     # H PostContinuation
		o     # A Node
		      # A PostContinuation
		      # B Node
		      # B PostContinuation
		      # C Node
		      # C PostContinuation`)
	assertGraphEqual(t, filterRowByLineID(colored, 1, true), `
		      # H Node
		╰─╮   # H Link
		  │   # H PostContinuation
		  │   # A Node
		  │   # A PostContinuation
		  o   # B Node
		  │   # B PostContinuation
		  o   # C Node
		      # C PostContinuation`)
}

func TestColoring_GraphColoring(t *testing.T) {
	t.Parallel()
	shape := func(alloc LineIDAllocator[string]) []RowShape[string] {
		shaper := NewRowShaper[string]().WithLineIDAllocator(alloc)
		shaper.Reserve("P")
		return []RowShape[string]{
			shaper.NextRowShape("M", []Link[string]{Direct("A"), Direct("B"), Direct("C")}),
			shaper.NextRowShape("C", []Link[string]{Direct("R")}),
			shaper.NextRowShape("B", []Link[string]{Direct("R"), Anonymous[string]()}),
			shaper.NextRowShape("Z", []Link[string]{Direct("D")}),
			shaper.NextRowShape("A", []Link[string]{Direct("R")}),
			shaper.NextRowShape("R", []Link[string]{Indirect("P")}),
			shaper.NextRowShape("D", nil),
			shaper.NextRowShape("P", nil),
		}
	}

	plain := shape(nil)
	assertGraphEqual(t, filterRowByLineID(plain, 0, false), `
		  o       # M Node
		  ├─┬─╮   # M Link
		  │ │ │   # M PostContinuation
		  │ │ o   # C Node
		  │ │ │   # C PostContinuation
		  │ o │   # B Node
		  │ ├─╮   # B Link
		  │ │ │   # B Term
		  │ ~ │   # B Term
		  │   │   # B PostContinuation
		  │ o │   # Z Node
		  │ │ │   # Z PostContinuation
		  o │ │   # A Node
		  ├───╯   # A Link
		  │ │     # A PostContinuation
		  o │     # R Node
		╭─╯ │     # R Link
		╷   │     # R Continuation
		╷   │     # R PostContinuation
		╷   o     # D Node
		╷         # D Continuation
		╷         # D PostContinuation
		o         # P Node
		          # P PostContinuation`)

	colored := shape(mustBuildAllocator[string](t, ColorRulePresets[0], 4))
	assertGraphEqual(t, filterRowByLineID(colored, 0, true), `
		  o       # M Node
		  │       # M Link
		  │       # M PostContinuation
		  │       # C Node
		  │       # C PostContinuation
		  │       # B Node
		  │       # B Link
		  │       # B Term
		  │       # B Term
		  │       # B PostContinuation
		  │       # Z Node
		  │       # Z PostContinuation
		  o       # A Node
		          # A Link
		          # A PostContinuation
		          # R Node
		          # R Link
		          # R Continuation
		          # R PostContinuation
		          # D Node
		          # D Continuation
		          # D PostContinuation
		          # P Node
		          # P PostContinuation`)
	assertGraphEqual(t, filterRowByLineID(colored, 1, true), `
		          # M Node
		  ╰─╮     # M Link
		    │     # M PostContinuation
		    │     # C Node
		    │     # C PostContinuation
		    o     # B Node
		    │     # B Link
		    │     # B Term
		    ~     # B Term
		          # B PostContinuation
		    o     # Z Node
		    │     # Z PostContinuation
		    │     # A Node
		    │     # A Link
		    │     # A PostContinuation
		    │     # R Node
		    │     # R Link
		    │     # R Continuation
		    │     # R PostContinuation
		    o     # D Node
		          # D Continuation
		          # D PostContinuation
		          # P Node
		          # P PostContinuation`)
	assertGraphEqual(t, filterRowByLineID(colored, 2, true), `
		          # M Node
		  ╰───╮   # M Link
		      │   # M PostContinuation
		      o   # C Node
		      │   # C PostContinuation
		      │   # B Node
		    ╰─╮   # B Link
		      │   # B Term
		      │   # B Term
		      │   # B PostContinuation
		      │   # Z Node
		      │   # Z PostContinuation
		      │   # A Node
		  ├───╯   # A Link
		  │       # A PostContinuation
		  o       # R Node
		╭─╯       # R Link
		╷         # R Continuation
		╷         # R PostContinuation
		╷         # D Node
		╷         # D Continuation
		╷         # D PostContinuation
		o         # P Node
		          # P PostContinuation`)
}

func TestColoring_ReservedTargetMove(t *testing.T) {
	t.Parallel()
	shape := func(alloc LineIDAllocator[string]) []RowShape[string] {
		shaper := NewRowShaper[string]().WithLineIDAllocator(alloc)
		head := shaper.NextRowShape("H", []Link[string]{Direct("N")})
		shaper.Reserve("P")
		return []RowShape[string]{
			head,
			shaper.NextRowShape("N", []Link[string]{Direct("P")}),
			shaper.NextRowShape("P", nil),
		}
	}
	assertGraphEqual(t, filterRowByLineID(shape(nil), 0, false), `
		o     # H Node
		│     # H PostContinuation
		o     # N Node
		├─╯   # N Link
		│     # N PostContinuation
		o     # P Node
		      # P PostContinuation`)
	assertGraphEqual(t, filterRowByLineID(shape(mustBuildAllocator[string](t, ColorRulePresets[0], 8)), 0, true), `
		o     # H Node
		│     # H PostContinuation
		o     # N Node
		├─╯   # N Link
		│     # N PostContinuation
		o     # P Node
		      # P PostContinuation`)
}

func TestColoring_IDRangeAndExhaustion(t *testing.T) {
	t.Parallel()
	shared := NewRowShaper[int]().WithLineIDAllocator(mustBuildAllocator[int](t, ColorRulePresets[0], 70))
	for node := 1; node <= 72; node++ {
		colors := shared.NextRowShape(node, []Link[int]{Direct(0)}).LineIDs
		if !colors.AfterLink[0].Equal(LineIDSetOf(0)) {
			t.Fatalf("node %d afterLink[0] = %v, want {0}", node, slices.Collect(colors.AfterLink[0].All()))
		}
	}

	shaper := NewRowShaper[int]().WithLineIDAllocator(mustBuildAllocator[int](t, ColorRulePresets[0], 70))
	for node := 1; node <= 72; node++ {
		colors := shaper.NextRowShape(node, []Link[int]{Direct(1000 + node)}).LineIDs
		var allocated LineIDSet
		for _, set := range colors.AfterLink {
			allocated.UnionWith(set)
		}
		for id := range allocated.All() {
			if id >= 70 {
				t.Fatalf("node %d got out-of-range id %d", node, id)
			}
		}
		if got, want := allocated.Len(), min(node, 70); got != want {
			t.Fatalf("node %d allocated len = %d, want %d", node, got, want)
		}
	}

	if _, err := BuildLineIDAllocatorFromRules[int](ColorRulePresets[0], 0); err == nil {
		t.Errorf("expected error for lineIDCount 0")
	}
}

func TestColoring_CustomAllocator(t *testing.T) {
	t.Parallel()
	alloc := func(ctx *LineIDContext[string]) int {
		if ctx.Target.HasTarget() && ctx.Target.Target == "P" {
			return 0
		}
		for id := 1; id < 4; id++ {
			if !ctx.AllocatedLineIDs.Contains(id) {
				return id
			}
		}
		return 1
	}
	shape := func(a LineIDAllocator[string]) []RowShape[string] {
		shaper := NewRowShaper[string]().WithLineIDAllocator(a)
		return []RowShape[string]{
			shaper.NextRowShape("H", []Link[string]{Direct("N"), Direct("P")}),
			shaper.NextRowShape("N", []Link[string]{Indirect("P")}),
			shaper.NextRowShape("P", nil),
		}
	}

	assertGraphEqual(t, filterRowByLineID(shape(nil), 0, false), `
		o     # H Node
		├─╮   # H Link
		│ │   # H PostContinuation
		o │   # N Node
		├─╯   # N Link
		│     # N PostContinuation
		o     # P Node
		      # P PostContinuation`)
	colored := shape(alloc)
	assertGraphEqual(t, filterRowByLineID(colored, 0, true), `
		      # H Node
		╰─╮   # H Link
		  │   # H PostContinuation
		  │   # N Node
		├─╯   # N Link
		│     # N PostContinuation
		o     # P Node
		      # P PostContinuation`)
	assertGraphEqual(t, filterRowByLineID(colored, 1, true), `
		o     # H Node
		│     # H Link
		│     # H PostContinuation
		o     # N Node
		      # N Link
		      # N PostContinuation
		      # P Node
		      # P PostContinuation`)

	other := NewRowShaper[string]().WithLineIDAllocator(alloc)
	colors := other.NextRowShape("Q", []Link[string]{Direct("P")}).LineIDs
	if !colors.AfterLink[0].Equal(LineIDSetOf(0)) {
		t.Errorf("other afterLink[0] = %v, want {0}", slices.Collect(colors.AfterLink[0].All()))
	}
}

func TestColoring_IsolatedNodeDoesNotAllocateLine(t *testing.T) {
	t.Parallel()
	shaper := NewRowShaper[string]().WithLineIDAllocator(func(*LineIDContext[string]) int {
		t.Fatalf("isolated node has no outgoing link")
		return 0
	})
	colors := shaper.NextRowShape("A", nil).LineIDs
	if !colors.BeforeLink[0].IsEmpty() || !colors.AfterLink[0].IsEmpty() {
		t.Errorf("expected empty line IDs for isolated node")
	}
}

func TestColoring_NextFreeCursor(t *testing.T) {
	t.Parallel()
	shaper := NewRowShaper[string]().WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[1], 3))
	if got := shaper.NextRowShape("H", []Link[string]{Direct("A")}).LineIDs.AfterLink[0]; !got.Equal(LineIDSetOf(0)) {
		t.Fatalf("H got %v, want {0}", slices.Collect(got.All()))
	}
	if got := shaper.NextRowShape("A", []Link[string]{Direct("B")}).LineIDs.AfterLink[0]; !got.Equal(LineIDSetOf(0)) {
		t.Fatalf("A got %v, want {0}", slices.Collect(got.All()))
	}
	if got := shaper.NextRowShape("Z", []Link[string]{Direct("C")}).LineIDs.AfterLink[1]; !got.Equal(LineIDSetOf(1)) {
		t.Fatalf("Z got %v, want {1}", slices.Collect(got.All()))
	}
	shaper.NextRowShape("B", nil)
	if got := shaper.NextRowShape("Q", []Link[string]{Direct("D")}).LineIDs.AfterLink[0]; !got.Equal(LineIDSetOf(2)) {
		t.Fatalf("Q got %v, want {2}", slices.Collect(got.All()))
	}
	shaper.NextRowShape("C", nil)
	shaper.NextRowShape("D", nil)
	if got := shaper.NextRowShape("R", []Link[string]{Direct("E")}).LineIDs.AfterLink[0]; !got.Equal(LineIDSetOf(0)) {
		t.Fatalf("R got %v, want {0}", slices.Collect(got.All()))
	}

	exhausted := NewRowShaper[string]().WithLineIDAllocator(mustBuildAllocator[string](t, "next-free", 2))
	exhausted.NextRowShape("H", []Link[string]{Direct("A")})
	exhausted.NextRowShape("J", []Link[string]{Direct("B")})
	exhausted.NextRowShape("Z", []Link[string]{Direct("C")}) // Exhausted; must not move cursor.
	for _, node := range []string{"A", "B", "C"} {
		exhausted.NextRowShape(node, nil)
	}
	if got := exhausted.NextRowShape("Q", []Link[string]{Direct("D")}).LineIDs.AfterLink[0]; !got.Equal(LineIDSetOf(0)) {
		t.Fatalf("Q after exhaustion got %v, want {0}", slices.Collect(got.All()))
	}
}

func TestColoring_RuleSyntaxAndNegation(t *testing.T) {
	t.Parallel()
	invalid := []string{
		"",
		" ",
		",",
		"target,",
		"unknown",
		"head:target",
		"single:",
		":target",
		"!head:lane",
		"single:free:incoming",
	}
	for _, rules := range invalid {
		if _, err := BuildLineIDAllocatorFromRules[int](rules, 3); err == nil {
			t.Errorf("expected error for invalid rules %q", rules)
		}
	}

	shaper := NewRowShaper[string]().WithLineIDAllocator(mustBuildAllocator[string](t, "!single:lane,node-lane", 3))
	row := shaper.NextRowShape("H", []Link[string]{Direct("A"), Direct("B")})
	if !row.LineIDs.AfterLink[0].Equal(LineIDSetOf(0)) || !row.LineIDs.AfterLink[1].Equal(LineIDSetOf(1)) {
		t.Errorf("H afterLink unexpected: %+v", row.LineIDs.AfterLink)
	}
	row = shaper.NextRowShape("A", []Link[string]{Direct("B")})
	if !row.LineIDs.AfterLink[0].Equal(LineIDSetOf(0, 1)) {
		t.Errorf("A afterLink[0] = %v, want {0, 1}", slices.Collect(row.LineIDs.AfterLink[0].All()))
	}
}

func TestColoring_ColumnAllocatorMove(t *testing.T) {
	t.Parallel()
	shaper := NewRowShaper[string]().WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[2], 6))
	shaper.NextRowShape("H", []Link[string]{Direct("N")})
	shaper.Reserve("P")
	row := shaper.NextRowShape("N", []Link[string]{Indirect("P")})
	if !slices.Equal(row.TargetColumns, []int{0}) {
		t.Errorf("TargetColumns = %v, want [0]", row.TargetColumns)
	}
	if !row.LineIDs.AfterLink[0].Equal(LineIDSetOf(0)) {
		t.Errorf("AfterLink[0] = %v, want {0}", slices.Collect(row.LineIDs.AfterLink[0].All()))
	}
}

func TestColoring_AllocatorPresetLimits(t *testing.T) {
	t.Parallel()
	for _, rules := range ColorRulePresets {
		if _, err := BuildLineIDAllocatorFromRules[int](rules, 0); err == nil {
			t.Errorf("expected error for limit 0 on %q", rules)
		}
		for _, limit := range []int{1, 3} {
			shaper := NewRowShaper[int]().WithLineIDAllocator(mustBuildAllocator[int](t, rules, limit))
			for node := range 12 {
				row := shaper.NextRowShape(node, []Link[int]{Direct(100 + node), Direct(200 + node)})
				for _, set := range row.LineIDs.AfterLink {
					for id := range set.All() {
						if id >= limit {
							t.Fatalf("rules %q limit %d produced id %d", rules, limit, id)
						}
					}
				}
			}
		}
	}
}

func TestColoring_AllocationContext(t *testing.T) {
	t.Parallel()
	shaper := NewRowShaper[string]().WithLineIDAllocator(func(ctx *LineIDContext[string]) int {
		if ctx.NodeColumn != 0 {
			t.Errorf("node %s NodeColumn = %d, want 0", ctx.Node, ctx.NodeColumn)
		}
		wantCount := 1
		if ctx.Node == "H" {
			wantCount = 2
		}
		if ctx.LinkCount != wantCount {
			t.Errorf("node %s LinkCount = %d, want %d", ctx.Node, ctx.LinkCount, wantCount)
		}
		switch {
		case ctx.Node == "H" && ctx.Target.Target == "A":
			if ctx.TargetColumn != 0 || !ctx.BeforeLink[0].IsEmpty() || !ctx.ColumnLineIDs[0].IsEmpty() || !ctx.AllocatedLineIDs.IsEmpty() {
				t.Errorf("unexpected context for H->A: %+v", ctx)
			}
			return 0
		case ctx.Node == "H" && ctx.Target.Target == "B":
			if ctx.TargetColumn != 1 || !ctx.ColumnLineIDs[0].Equal(LineIDSetOf(0)) || !ctx.AllocatedLineIDs.Equal(LineIDSetOf(0)) {
				t.Errorf("unexpected context for H->B: %+v", ctx)
			}
			return 1
		case ctx.Node == "A" && ctx.Target.Target == "B":
			if ctx.TargetColumn != 1 || !ctx.BeforeLink[0].Equal(LineIDSetOf(0)) || !ctx.BeforeLink[1].Equal(LineIDSetOf(1)) ||
				!ctx.ColumnLineIDs[0].IsEmpty() || !ctx.ColumnLineIDs[1].Equal(LineIDSetOf(1)) || !ctx.AllocatedLineIDs.Equal(LineIDSetOf(1)) {
				t.Errorf("unexpected context for A->B: %+v", ctx)
			}
			return 2
		default:
			t.Fatalf("unexpected allocation call: %+v", ctx)
			return 0
		}
	})
	shaper.NextRowShape("H", []Link[string]{Direct("A"), Direct("B")})
	row := shaper.NextRowShape("A", []Link[string]{Direct("B")})
	if !row.LineIDs.AfterLink[0].Equal(LineIDSetOf(1, 2)) || !row.LineIDs.AfterLink[1].IsEmpty() {
		t.Errorf("A afterLink = %+v", row.LineIDs.AfterLink)
	}
	prefixes := NewBoxDrawingRenderer[string]().NextPrefixLines(&row)
	for _, line := range prefixes {
		if line.Kind == PrefixLineKindPostContinuation {
			if !line.Parts[0].HasLineID || line.Parts[0].LineID != 1 {
				t.Errorf("continuation part[0] = %+v, want LineID 1", line.Parts[0])
			}
		}
	}
	row = shaper.NextRowShape("B", nil)
	prefixes = NewBoxDrawingRenderer[string]().NextPrefixLines(&row)
	for _, line := range prefixes {
		if line.Kind == PrefixLineKindNode {
			if line.Parts[0].Kind != PrefixPartKindNodeGlyph || line.Parts[0].HasLineID {
				t.Errorf("node part[0] = %+v, want untracked NodeGlyph", line.Parts[0])
			}
		}
	}
}

func TestColoring_LineIDsMatchFixtureShapes(t *testing.T) {
	t.Parallel()
	fixtures := []fixtureDef{
		basicFixture(),
		branchesAndMergesFixture(),
		octopusBranchAndMergeFixture(),
		reservedColumnFixture(),
		indirectLinksFixture(),
		splitTargetsFixture(),
		terminationsFixture(),
	}
	for idx, fixture := range fixtures {
		t.Run(fmt.Sprintf("fixture_%d", idx), func(t *testing.T) {
			t.Parallel()
			plain := NewRowShaper[string]()
			colored := NewRowShaper[string]().WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[0], 8))
			for _, node := range fixture.reserve {
				plain.Reserve(node)
				colored.Reserve(node)
			}
			for _, input := range buildFixtureRows(fixture) {
				row := colored.NextRowShape(input.node, input.links)
				ids := row.LineIDs
				row.LineIDs = nil
				plainRow := plain.NextRowShape(input.node, input.links)
				if !slices.Equal(row.NodeLine, plainRow.NodeLine) ||
					!slices.Equal(row.LinkLine, plainRow.LinkLine) ||
					!slices.Equal(row.TermLine, plainRow.TermLine) ||
					!slices.Equal(row.ContinuationLine, plainRow.ContinuationLine) ||
					row.SeparatorLine != plainRow.SeparatorLine {
					t.Fatalf("node %s shape differed with coloring enabled", input.node)
				}
				if len(ids.BeforeLink) != len(row.NodeLine) || len(ids.AfterLink) != len(row.ContinuationLine) {
					t.Fatalf("node %s line ID slice length mismatch", input.node)
				}
				for i, cell := range row.NodeLine {
					isolated := cell == NodeCellNode && row.IsEntry && row.IsTerminal
					if (cell == NodeCellBlank || isolated) != ids.BeforeLink[i].IsEmpty() {
						t.Errorf("node %s beforeLink[%d] mismatch", input.node, i)
					}
				}
				for i, cell := range row.ContinuationLine {
					terminated := row.TermLine != nil && row.TermLine[i]
					if (cell == PadCellBlank && !terminated) != ids.AfterLink[i].IsEmpty() {
						t.Errorf("node %s afterLink[%d] mismatch", input.node, i)
					}
				}
				if (row.LinkLine != nil) != (ids.LinkLine != nil) {
					t.Fatalf("node %s LinkLine presence mismatch", input.node)
				}
				for i, cell := range row.LinkLine {
					cellIDs := ids.LinkLine[i]
					checks := []struct {
						flag LinkCell
						set  LineIDSet
					}{
						{LinkCellVertical, cellIDs.Vertical},
						{LinkCellHorizontal, cellIDs.Horizontal},
						{LinkCellLeftFork, cellIDs.LeftFork},
						{LinkCellRightFork, cellIDs.RightFork},
						{LinkCellLeftMerge, cellIDs.LeftMerge},
						{LinkCellRightMerge, cellIDs.RightMerge},
					}
					for _, ch := range checks {
						if cell.Intersects(ch.flag) != !ch.set.IsEmpty() {
							t.Errorf("node %s link[%d] flag %d mismatch", input.node, i, ch.flag)
						}
						for id := range ch.set.All() {
							if id >= 8 {
								t.Errorf("node %s got id %d >= 8", input.node, id)
							}
						}
					}
				}
			}
		})
	}
}

func TestColoring_AllocatorGallery(t *testing.T) {
	t.Parallel()
	assertGraphEqual(t, buildAllocatorGallery(t, branchesAndMergesFixture()), `
		plain             A                 G                 D
		o  W              o  W              o  W              o  W
		o    V            o    V            o    V            o    V
		├─╮               011               011               011
		│ o    U          0 o    U          0 o    U          0 o    U
		│ ├─╮             0 122             0 122             0 122
		│ │ o  T          0 1 o  T          0 1 o  T          0 1 o  T
		│ o │  S          0 o 2  S          0 o 2  S          0 o 2  S
		o   │  R          o   2  R          o   2  R          o   2  R
		o   │  Q          o   2  Q          o   2  Q          o   2  Q
		├─╮ │             011 2             033 2             011 2
		│ o │    P        0 o 2    P        0 o 2    P        0 o 2    P
		│ ├───╮           0 13333           0 34444           0 13333
		│ │ │ o  O        0 1 2 o  O        0 3 2 o  O        0 1 2 o  O
		│ │ │ o    N      0 1 2 o    N      0 3 2 o    N      0 1 2 o    N
		│ │ │ ├─╮         0 1 2 344         0 3 2 455         0 1 2 344
		│ o │ │ │  M      0 o 2 3 4  M      0 o 2 4 5  M      0 o 2 3 4  M
		│ o │ │ │  L      0 o 2 3 4  L      0 o 2 4 5  L      0 o 2 3 4  L
		o │ │ │ │  K      o 1 2 3 4  K      o 3 2 4 5  K      o 1 2 3 4  K
		├───────╯         444444444         055555555         044444444
		o │ │ │  J        o 1 2 3  J        o 3 2 4  J        o 1 2 3  J
		o │ │ │  I        o 1 2 3  I        o 3 2 4  I        o 1 2 3  I
		├─╯ │ │           111 2 3           033 2 4           011 2 3
		o   │ │  H        o   2 3  H        o   2 4  H        o   2 3  H
		o   │ │  G        o   2 3  G        o   2 4  G        o   2 3  G
		├─────╮           1333333           0111111           0333333
		│   │ o  F        1   2 o  F        0   2 o  F        0   2 o  F
		│   ├─╯           1   222           0   211           0   233
		│   o  E          1   o  E          0   o  E          0   o  E
		o   │  D          o   2  D          o   1  D          o   2  D
		o   │  C          o   2  C          o   1  C          o   2  C
		├───╯             22222             01111             02222
		o  B              o  B              o  B              o  B
		o  A              o  A              o  A              o  A`)

	assertGraphEqual(t, buildAllocatorGallery(t, octopusBranchAndMergeFixture()), `
		plain             A                 G                 D
		o      J          o      J          o      J          o      J
		├─┬─╮             01122             01122             01122
		│ │ o  I          0 1 o  I          0 1 o  I          0 1 o  I
		│ o │      H      0 o 2      H      0 o 2      H      0 o 2      H
		╭─┼─┬─┬─╮         001223344         551030400         001223344
		│ │ │ │ o  G      0 1 2 3 o  G      0 1 2 4 o  G      0 1 2 3 o  G
		│ │ │ o │  E      0 1 2 o 4  E      0 1 2 o 0  E      0 1 2 o 4  E
		│ │ │ ├─╯         0 1 2 444         0 1 2 400         0 1 2 344
		│ │ o │  D        0 1 o 4  D        0 1 o 0  D        0 1 o 3  D
		│ │ ├─╮           0 1 244           0 1 233           0 1 233
		│ o │ │  C        0 o 2 4  C        0 o 2 0  C        0 o 2 3  C
		│ ├───╯           0 44444           0 10000           0 13333
		o │ │  F          o 4 2  F          o 0 2  F          o 1 2  F
		├─╯ │             444 2             500 2             011 2
		o   │  B          o   2  B          o   2  B          o   2  B
		├───╯             22222             02222             02222
		o  A              o  A              o  A              o  A`)

	assertGraphEqual(t, buildAllocatorGallery(t, splitTargetsFixture()), `
		plain           A               G               D
		      o  E            o  E            o  E            o  E
		╭─┬─┬─┤         1131210         1131210         0010203
		╷ │ │ ╷         1 3 2 0         1 3 2 0         0 1 2 3
		╷ o │ ╷  D      1 o 2 0  D      1 o 2 0  D      0 o 2 3  D
		╭─┴─╮ ╷         11122 0         33344 0         00022 3
		│   │ ╷         1   2 0         1   2 0         0   2 3
		│   o ╷  C      1   o 0  C      1   o 0  C      0   o 3  C
		│   ├─╯         1   000         1   200         0   233
		o   │  B        o   0  B        o   0  B        o   2  B
		├───╯           00000           10000           02222
		o  A            o  A            o  A            o  A`)

	assertGraphEqual(t, buildAllocatorGallery(t, indirectLinksFixture()), `
		plain       A           G           D
		  o  Z        o  Z        o  Z        o  Z
		  o  Y        o  Y        o  Y        o  Y
		╭─╯         000         000         111
		o  F        o  F        o  F        o  F
		╷           0           0           0
		╷ o  X      0 o  X      0 o  X      0 o  X
		╭─╯         000         111         111
		│ o  W      0 o  W      0 o  W      0 o  W
		├─╯         000         022         011
		o  E        o  E        o  E        o  E
		╷           0           0           0
		o    D      o    D      o    D      o    D
		├─╮         011         033         011
		│ ╷         0 1         0 3         0 1
		│ o  C      0 o  C      0 o  C      0 o  C
		│ ╷         0 1         0 3         0 1
		o ╷  B      o 1  B      o 3  B      o 1  B
		├─╯         111         033         011
		o  A        o  A        o  A        o  A`)
}

func TestColoring_LinkIDsFollowDrawnSegments(t *testing.T) {
	t.Parallel()
	shaper := NewRowShaper[string]().WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[0], 6))
	shaper.NextRowShape("H", []Link[string]{Direct("A"), Direct("B"), Direct("C")})
	row := shaper.NextRowShape("A", []Link[string]{Direct("C"), Direct("D")})
	cell := row.LineIDs.LinkLine[1]
	if !cell.Vertical.Equal(LineIDSetOf(1)) || !cell.Horizontal.Equal(LineIDSetOf(2)) {
		t.Fatalf("cell[1] unexpected: %+v", cell)
	}

	renderers := []PrefixLineRenderer[string]{
		NewBoxDrawingRenderer[string](),
		NewASCIIRenderer[string](),
	}
	for _, renderer := range renderers {
		row.Style.CrossingPriority = CrossingPriorityRendererDefault
		prefixes := renderer.NextPrefixLines(&row)
		var link PrefixLine
		for _, line := range prefixes {
			if line.Kind == PrefixLineKindLink {
				link = line
			}
		}
		foundHoriz := false
		for _, part := range link.Parts {
			if part.Kind == PrefixPartKindText && (strings.Contains(part.Text, "──") || strings.Contains(part.Text, "--")) && part.HasLineID && part.LineID == 2 {
				foundHoriz = true
			}
			if part.HasLineID && part.LineID == 1 {
				t.Errorf("unexpected vertical id 1 in default crossing: %+v", link.Parts)
			}
		}
		if !foundHoriz {
			t.Errorf("expected horizontal segment with id 2: %+v", link.Parts)
		}

		row.Style.CrossingPriority = CrossingPriorityVertical
		prefixes = renderer.NextPrefixLines(&row)
		for _, line := range prefixes {
			if line.Kind == PrefixLineKindLink {
				link = line
			}
		}
		crossingIdx := -1
		for idx, part := range link.Parts {
			if part.Kind == PrefixPartKindText && (part.Text == "│" || part.Text == "|") && part.HasLineID && part.LineID == 1 {
				crossingIdx = idx
				break
			}
		}
		if crossingIdx < 0 || crossingIdx+1 >= len(link.Parts) {
			t.Fatalf("vertical crossing not found in %+v", link.Parts)
		}
		next := link.Parts[crossingIdx+1]
		if !next.HasLineID || next.LineID != 2 || (!strings.HasPrefix(next.Text, "─") && !strings.HasPrefix(next.Text, "-")) {
			t.Errorf("part after vertical crossing = %+v, want horizontal with id 2", next)
		}
	}
}

func TestColoring_BoxANSIColoring(t *testing.T) {
	t.Parallel()
	render := func(palette []string) string {
		renderer := NewTextRenderer[string]().WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[0], 6))
		var lines [][]TextFragment
		lines = append(lines, renderer.NextLines("H", []Link[string]{Direct("N"), Direct("P")}, "o", "H\nfirst\nsecond")...)
		lines = append(lines, renderer.NextLines("N", []Link[string]{Direct("P")}, "o", "N\nmerge\nlast")...)
		lines = append(lines, renderer.NextLines("P", nil, "o", "P")...)
		return renderColoredLines(lines, palette)
	}

	plain := render(nil)
	assertGraphEqual(t, formatComparable(plain), `
		o    H
		├─╮  first
		│ │  second
		o │  N
		├─╯  merge
		│    last
		o  P`)
	colored := render(testANSIColors)
	if stripSGR(colored) != plain {
		t.Errorf("colored text without SGR does not match plain")
	}
	wantColored := "\n" +
		"o    H\n" +
		"\x1b[31m├\x1b[39m\x1b[32m─╮\x1b[39m  first\n" +
		"\x1b[31m│\x1b[39m \x1b[32m│\x1b[39m  second\n" +
		"o \x1b[32m│\x1b[39m  N\n" +
		"\x1b[32m├─╯\x1b[39m  merge\n" +
		"\x1b[32m│\x1b[39m    last\n" +
		"o  P"
	if formatComparable(colored) != wantColored {
		t.Errorf("box colored mismatch:\n%q\nwant:\n%q", formatComparable(colored), wantColored)
	}
}

func TestColoring_ASCIIJunctionIDs(t *testing.T) {
	t.Parallel()
	small := renderFixtureIDs(splitTargetsFixture(), NewASCIIRenderer[string](), mustBuildAllocator[string](t, ColorRulePresets[0], 6))
	assertGraphEqual(t, formatComparable(small), `
		      o  E
		1131210
		1 3 2 0
		1 o 2 0  D
		11 22 0
		1   2 0
		1   o 0  C
		1   00
		o   0  B
		00000
		o  A`)
	large := renderFixtureIDs(splitTargetsFixture(), NewASCIILargeRenderer[string](), mustBuildAllocator[string](t, ColorRulePresets[0], 6))
	assertGraphEqual(t, formatComparable(large), `
		         o  E
		  11111110
		 1  3  2 0
		1  3  2  0
		1  o  2  0  D
		1 1 2 2  0
		11   22  0
		1     2  0
		1     o  0  C
		1     0 0
		1     00
		o     0  B
		0 0000
		00
		o  A`)
}

func TestColoring_ASCIIANSIColoring(t *testing.T) {
	t.Parallel()
	render := func(large bool, palette []string) string {
		var prefix PrefixLineRenderer[string] = NewASCIIRenderer[string]()
		if large {
			prefix = NewASCIILargeRenderer[string]()
		}
		renderer := NewTextRendererWithPrefixLines(prefix).
			WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[0], 6))
		var lines [][]TextFragment
		lines = append(lines, renderer.NextLines("H", []Link[string]{Direct("N"), Direct("P")}, "o", "H\nfirst\nsecond")...)
		lines = append(lines, renderer.NextLines("N", []Link[string]{Direct("P")}, "o", "N\nmerge\nlast")...)
		lines = append(lines, renderer.NextLines("P", nil, "o", "P")...)
		return renderColoredLines(lines, palette)
	}

	plain := render(false, nil)
	colored := render(false, testANSIColors)
	if stripSGR(colored) != plain {
		t.Errorf("ascii colored without SGR != plain")
	}
	wantSmall := "\n" +
		"o    H\n" +
		"\x1b[31m|\x1b[39m\x1b[32m\\\x1b[39m   first\n" +
		"\x1b[31m|\x1b[39m \x1b[32m|\x1b[39m  second\n" +
		"o \x1b[32m|\x1b[39m  N\n" +
		"\x1b[32m|/\x1b[39m   merge\n" +
		"\x1b[32m|\x1b[39m    last\n" +
		"o  P"
	if formatComparable(colored) != wantSmall {
		t.Errorf("ascii colored mismatch:\n%q\nwant:\n%q", formatComparable(colored), wantSmall)
	}

	plainLarge := render(true, nil)
	coloredLarge := render(true, testANSIColors)
	if stripSGR(coloredLarge) != plainLarge {
		t.Errorf("ascii large colored without SGR != plain")
	}
	wantLarge := "\n" +
		"o     H\n" +
		"\x1b[31m|\x1b[39m\x1b[32m\\\x1b[39m    first\n" +
		"\x1b[31m|\x1b[39m \x1b[32m\\\x1b[39m   second\n" +
		"o  \x1b[32m|\x1b[39m  N\n" +
		"\x1b[32m|\x1b[39m \x1b[32m/\x1b[39m   merge\n" +
		"\x1b[32m|/\x1b[39m    last\n" +
		"o  P"
	if formatComparable(coloredLarge) != wantLarge {
		t.Errorf("ascii large colored mismatch:\n%q\nwant:\n%q", formatComparable(coloredLarge), wantLarge)
	}
}

func TestColoring_PrefixColoringLayout(t *testing.T) {
	t.Parallel()
	for _, dash := range []DashStyle{DashStylePersistent, DashStyleOnce} {
		for _, spacing := range []int{0, 3} {
			for _, placement := range []LinkLinePlacement{LinkLinePlacementTop, LinkLinePlacementBottom} {
				opts := DefaultOptions()
				opts.Style.DashStyle = dash
				opts.Style.ColumnSpacing = spacing
				shaper := NewRowShaperWithOptions[string](opts).
					WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[0], 6))
				shaper.Reserve("R")

				prefixes := []PrefixLineRenderer[string]{
					NewBoxDrawingRenderer[string](),
					NewBoxDrawingRenderer[string]().WithSquareGlyphs(),
					NewBoxDrawingRenderer[string]().WithDECGraphicsGlyphs(),
					NewASCIIRenderer[string](),
					NewASCIILargeRenderer[string](),
				}
				rows := []struct {
					node  string
					links []Link[string]
				}{
					{"H", []Link[string]{Direct("N"), Direct("P")}},
					{"N", []Link[string]{Indirect("R"), Anonymous[string]()}},
					{"P", []Link[string]{Direct("R")}},
					{"R", nil},
				}
				for _, input := range rows {
					row := shaper.NextRowShape(input.node, input.links)
					untracked := row.Clone()
					untracked.LineIDs = nil
					for _, prefix := range prefixes {
						expected := prefix.NextPrefixLines(&untracked)
						actual := prefix.NextPrefixLines(&row)
						if len(actual) != len(expected) {
							t.Fatalf("prefix line count mismatch: %d vs %d", len(actual), len(expected))
						}
						for i := range actual {
							if actual[i].Kind != expected[i].Kind {
								t.Fatalf("kind mismatch at %d: %v vs %v", i, actual[i].Kind, expected[i].Kind)
							}
							for _, part := range actual[i].Parts {
								if part.Kind == PrefixPartKindNodeGlyph && part.HasLineID {
									t.Errorf("node glyph must not carry line ID")
								}
								if part.Kind == PrefixPartKindText && part.HasLineID && strings.Trim(part.Text, " ") != part.Text {
									t.Errorf("colored part has flanking spaces: %q", part.Text)
								}
							}
						}
						msg := "commit\n1\n2\n3\n4\n5"
						plainText := NewTextFormatter().WithLinkLinePlacement(placement).NextText(expected, false, "●", msg, 0)
						coloredLines := NewTextFormatter().WithLinkLinePlacement(placement).NextLines(actual, false, "●", msg, 0)
						coloredText := renderColoredLines(coloredLines, testANSIColors)
						if stripSGR(coloredText) != plainText {
							t.Errorf("colored layout changed text for dash=%d spacing=%d placement=%d", dash, spacing, placement)
						}
					}
				}
			}
		}
	}
}

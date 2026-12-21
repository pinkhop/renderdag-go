// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"slices"
	"strings"
	"testing"
)

func TestSplitMessageLines_EdgeCases(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty string", "", nil},
		{"single line no newline", "hello", []string{"hello"}},
		{"single line with lf", "hello\n", []string{"hello"}},
		{"single line with crlf", "hello\r\n", []string{"hello"}},
		{"two lines trailing lf", "a\nb\n", []string{"a", "b"}},
		{"two lines trailing blank", "a\nb\n\n", []string{"a", "b", ""}},
		{"only newline", "\n", []string{""}},
		{"mixed line endings", "a\r\nb\nc\r\n", []string{"a", "b", "c"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := splitMessageLines(tc.input)
			if !slices.Equal(got, tc.want) {
				t.Errorf("splitMessageLines(%q) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

func TestTextFormatter_FragmentKindsAndLineIDs(t *testing.T) {
	t.Parallel()
	// Given: a colored renderer formatting a two-row graph.
	renderer := NewTextRenderer[string]().WithLineIDAllocator(mustBuildAllocator[string](t, ColorRulePresets[0], 4))

	// When: streaming typed fragments for row A -> [B, C].
	frags := slices.Collect(renderer.NextFragments("A", []Link[string]{Direct("B"), Direct("C")}, "●", "A\t\nsecond"))

	// Then: each fragment carries the expected FragmentKind and line identity.
	want := []TextFragment{
		{Text: "●", Kind: FragmentKindNodeGlyph},
		{Text: "   ", Kind: FragmentKindPadding},
		{Text: " ", Kind: FragmentKindPadding},
		{Text: "A", Kind: FragmentKindMessage},
		{Text: "\n", Kind: FragmentKindNewline},
		{Text: "├", Kind: FragmentKindGraph, LineID: 0, HasLineID: true},
		{Text: "─╮", Kind: FragmentKindGraph, LineID: 1, HasLineID: true},
		{Text: " ", Kind: FragmentKindPadding},
		{Text: " ", Kind: FragmentKindPadding},
		{Text: "second", Kind: FragmentKindMessage},
		{Text: "\n", Kind: FragmentKindNewline},
	}
	if !slices.Equal(frags, want) {
		t.Errorf("fragments mismatch:\ngot:  %#v\nwant: %#v", frags, want)
	}
}

func TestTextFormatter_NextFragmentsEarlyBreakPreservesState(t *testing.T) {
	t.Parallel()
	// Given: a row with an anonymous termination that queues a pad line.
	renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
		opts.MinRowHeight = 0
	})

	// When: breaking out of the first fragment stream after one fragment, then rendering the next row.
	firstCount := 0
	for range renderer.NextFragments("A", []Link[string]{Anonymous[string]()}, "●", "A") {
		firstCount++
		break
	}
	nextRow := renderer.NextText("B", nil, "●", "B")

	// Then: the queued pad line is still flushed before row B.
	if firstCount != 1 {
		t.Fatalf("firstCount = %d, want 1", firstCount)
	}
	if nextRow != "\n●  B\n" {
		t.Errorf("nextRow = %q, want %q", nextRow, "\n●  B\n")
	}
}

func TestOptions_UnspecifiedEnumDefaults(t *testing.T) {
	t.Parallel()
	// Given: zero-value Options with unspecified enums and explicit zero numeric fields.
	var zero Options
	shaper := NewRowShaperWithOptions[string](zero)

	// When: reading normalized options back.
	got := shaper.Options()

	// Then: enums default to upstream values while numeric zeroes are preserved.
	if got.MinRowHeight != 0 {
		t.Errorf("MinRowHeight = %d, want 0", got.MinRowHeight)
	}
	if got.Style.ColumnSpacing != 0 {
		t.Errorf("ColumnSpacing = %d, want 0", got.Style.ColumnSpacing)
	}
	if got.Style.TextGap != 0 {
		t.Errorf("TextGap = %d, want 0", got.Style.TextGap)
	}
	if got.Style.DashStyle != DashStylePersistent {
		t.Errorf("DashStyle = %v, want DashStylePersistent", got.Style.DashStyle)
	}
	if got.Style.LinkLinePlacement != LinkLinePlacementTop {
		t.Errorf("LinkLinePlacement = %v, want LinkLinePlacementTop", got.Style.LinkLinePlacement)
	}
	if got.Style.CrossingPriority != CrossingPriorityRendererDefault {
		t.Errorf("CrossingPriority = %v, want CrossingPriorityRendererDefault", got.Style.CrossingPriority)
	}
}

func TestTextRenderer_NonStringGenericNodeIDs(t *testing.T) {
	t.Parallel()
	// Given: a renderer keyed by [32]byte commit-like digests.
	a := [32]byte{1}
	b := [32]byte{2}
	c := [32]byte{3}
	renderer := NewTextRenderer[([32]byte)]().Configure(func(opts *Options) {
		opts.MinRowHeight = 1
	})

	// When: rendering a diamond-free branch.
	var out strings.Builder
	renderer.WriteNextText(&out, a, []Link[[32]byte]{Direct(b), Direct(c)}, "●", "root")
	renderer.WriteNextText(&out, b, nil, "●", "left")
	renderer.WriteNextText(&out, c, nil, "●", "right")

	// Then: the graph renders identically to string-keyed IDs.
	assertGraphEqual(t, formatComparable(out.String()), `
		●    root
		├─╮
		● │  left
		  ●  right`)
}

func TestTextRenderer_CustomPrefixRendererWidthFallback(t *testing.T) {
	t.Parallel()
	// Given: a custom PrefixLineRenderer without DisplayWidth.
	custom := customStubPrefixRenderer{}
	renderer := NewTextRendererWithPrefixLines[string](custom)

	// When: querying Width for a two-target node.
	node := "A"
	got := renderer.Width(&node, []Link[string]{Direct("B"), Direct("C")})

	// Then: Width falls back to the raw column count from RowShaper.
	if got != 2 {
		t.Errorf("Width() = %d, want 2", got)
	}
}

type customStubPrefixRenderer struct{}

func (customStubPrefixRenderer) NextPrefixLines(*RowShape[string]) []PrefixLine {
	return []PrefixLine{{
		Kind:  PrefixLineKindNode,
		Parts: []PrefixPart{{Kind: PrefixPartKindNodeGlyph}},
	}}
}

func TestTextRenderer_NilPrefixFallsBackToBoxDrawing(t *testing.T) {
	t.Parallel()
	// Given: nil prefix renderer passed to constructor.
	renderer := NewTextRendererWithPrefixLines[string](nil)

	// When: rendering a single branching row.
	got := renderer.NextText("A", []Link[string]{Direct("B"), Direct("C")}, "o", "A")

	// Then: default curved box-drawing glyphs are used.
	if got != "o    A\n├─╮\n" {
		t.Errorf("got %q, want %q", got, "o    A\n├─╮\n")
	}
}

func TestTextRenderer_OptionsReturnsConfiguredCopy(t *testing.T) {
	t.Parallel()
	// Given: a renderer configured with non-default options.
	renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
		opts.MinRowHeight = 4
		opts.Style.ColumnSpacing = 2
		opts.Style.TextGap = 3
		opts.Style.DashStyle = DashStyleOnce
	})

	// When: reading Options.
	got := renderer.Options()

	// Then: all configured fields match.
	if got.MinRowHeight != 4 || got.Style.ColumnSpacing != 2 || got.Style.TextGap != 3 || got.Style.DashStyle != DashStyleOnce {
		t.Errorf("Options() = %+v, unexpected values", got)
	}
}

func TestTextFormatter_NormalizesInvalidInputs(t *testing.T) {
	t.Parallel()
	// Given: a formatter given unspecified placement and negative text gap.
	formatter := NewTextFormatter().
		WithLinkLinePlacement(LinkLinePlacementUnspecified).
		WithTextGap(-5)
	prefixes := []PrefixLine{{
		Kind: PrefixLineKindNode,
		Parts: []PrefixPart{
			{Kind: PrefixPartKindNodeGlyph},
			{Kind: PrefixPartKindText, Text: " "},
		},
	}}

	// When: formatting a single row.
	got := formatter.NextText(prefixes, false, "o", "hello", 0)

	// Then: negative gap becomes zero and output remains valid.
	if got != "o hello\n" {
		t.Errorf("got %q, want %q", got, "o hello\n")
	}
}

func TestRowShaper_ReserveIsIdempotentAndReusesEmptySlot(t *testing.T) {
	t.Parallel()
	// Given: a shaper with an empty slot left by a completed node.
	shaper := NewRowShaper[string]()
	shaper.NextRowShape("A", []Link[string]{Direct("B"), Direct("C")})
	shaper.NextRowShape("B", nil) // Frees column 0 while column 1 holds C.

	// When: reserving D twice.
	shaper.Reserve("D")
	shaper.Reserve("D")
	row := shaper.NextRowShape("D", nil)

	// Then: D occupies the recycled column 0 without growing width.
	if row.NodeColumn != 0 {
		t.Errorf("NodeColumn = %d, want 0", row.NodeColumn)
	}
	if len(row.NodeLine) != 2 {
		t.Errorf("len(NodeLine) = %d, want 2", len(row.NodeLine))
	}
}

func TestPrefixRenderers_DisplayWidthZeroColumns(t *testing.T) {
	t.Parallel()
	if got := NewBoxDrawingRenderer[string]().DisplayWidth(0, 1, 2); got != 2 {
		t.Errorf("BoxDrawing DisplayWidth(0) = %d, want 2", got)
	}
	if got := NewASCIIRenderer[string]().DisplayWidth(0, 1, 2); got != 2 {
		t.Errorf("ASCII DisplayWidth(0) = %d, want 2", got)
	}
	if got := NewASCIILargeRenderer[string]().DisplayWidth(0, 2, 2); got != 2 {
		t.Errorf("ASCIILarge DisplayWidth(0) = %d, want 2", got)
	}
}

func TestLineIDSet_EqualDifferentExtraLengths(t *testing.T) {
	t.Parallel()
	low := LineIDSetOf(1)
	high := LineIDSetOf(1, 130)
	if low.Equal(high) || high.Equal(low) {
		t.Errorf("sets with different extra words must not be equal")
	}
	// Sets with matching bits after trailing-zero growth must remain equal.
	var withZeroExtra LineIDSet
	withZeroExtra.Insert(1)
	withZeroExtra.extra = []uint64{0}
	if !low.Equal(withZeroExtra) {
		t.Errorf("sets differing only in trailing zero extra word should be equal")
	}
}

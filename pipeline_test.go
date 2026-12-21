// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"slices"
	"strings"
	"testing"
)

func TestTextRenderer_CrossingPriority(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		prefix   func() PrefixLineRenderer[string]
		priority CrossingPriority
		want     string
	}{
		{
			name:     "box drawing horizontal",
			prefix:   func() PrefixLineRenderer[string] { return NewBoxDrawingRenderer[string]() },
			priority: CrossingPriorityHorizontal,
			want: `
				o      J
				├─┬─╮
				│ │ o  I
				│ o │      H
				╭─┼─┬─┬─╮
				│ │ │ │ o  G
				│ │ │ o │  E
				│ │ │ ├─╯
				│ │ o │  D
				│ │ ├─╮
				│ o │ │  C
				│ ├───╯
				o │ │  F
				├─╯ │
				o   │  B
				├───╯
				o  A`,
		},
		{
			name:     "box drawing vertical",
			prefix:   func() PrefixLineRenderer[string] { return NewBoxDrawingRenderer[string]() },
			priority: CrossingPriorityVertical,
			want: `
				o      J
				├─┬─╮
				│ │ o  I
				│ o │      H
				╭─┼─┬─┬─╮
				│ │ │ │ o  G
				│ │ │ o │  E
				│ │ │ ├─╯
				│ │ o │  D
				│ │ ├─╮
				│ o │ │  C
				│ ├─│─╯
				o │ │  F
				├─╯ │
				o   │  B
				├───╯
				o  A`,
		},
		{
			name:     "ascii horizontal",
			prefix:   func() PrefixLineRenderer[string] { return NewASCIIRenderer[string]() },
			priority: CrossingPriorityHorizontal,
			want: `
				o      J
				+-+-.
				| | o  I
				| o |      H
				+-+-+-+-.
				| | | | o  G
				| | | o |  E
				| | | |/
				| | o |  D
				| | |\|
				| o | |  C
				| +---'
				o | |  F
				|/  |
				o   |  B
				+---'
				o  A`,
		},
		{
			name:     "ascii vertical",
			prefix:   func() PrefixLineRenderer[string] { return NewASCIIRenderer[string]() },
			priority: CrossingPriorityVertical,
			want: `
				o      J
				+-+-.
				| | o  I
				| o |      H
				+-+-+-+-.
				| | | | o  G
				| | | o |  E
				| | | |/
				| | o |  D
				| | |\|
				| o | |  C
				| +-|-'
				o | |  F
				|/  |
				o   |  B
				+---'
				o  A`,
		},
		{
			name:     "ascii large horizontal",
			prefix:   func() PrefixLineRenderer[string] { return NewASCIILargeRenderer[string]() },
			priority: CrossingPriorityHorizontal,
			want: `
				o        J
				|\___
				| \  \
				|  |  o  I
				|  o  |        H
				| /|\_|____
				|/ | \| \  \
				|  |  |  |  o  G
				|  |  |  o  |  E
				|  |  |  | /
				|  |  |  |/
				|  |  o  |  D
				|  |  |\ |
				|  |  | \|
				|  o  |  |  C
				|  | ___/
				|  |/ |
				o  |  |  F
				| /   |
				|/    |
				o     |  B
				| ___/
				|/
				o  A`,
		},
		{
			name:     "ascii large vertical",
			prefix:   func() PrefixLineRenderer[string] { return NewASCIILargeRenderer[string]() },
			priority: CrossingPriorityVertical,
			want: `
				o        J
				|\___
				| \  \
				|  |  o  I
				|  o  |        H
				| /|\_|____
				|/ | \| \  \
				|  |  |  |  o  G
				|  |  |  o  |  E
				|  |  |  | /
				|  |  |  |/
				|  |  o  |  D
				|  |  |\ |
				|  |  | \|
				|  o  |  |  C
				|  | _|_/
				|  |/ |
				o  |  |  F
				| /   |
				|/    |
				o     |  B
				| ___/
				|/
				o  A`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			renderer := NewTextRendererWithPrefixLines(tc.prefix()).Configure(func(opts *Options) {
				opts.MinRowHeight = 0
				opts.Style.CrossingPriority = tc.priority
			})
			var out strings.Builder
			for _, row := range buildFixtureRows(octopusBranchAndMergeFixture()) {
				renderer.WriteNextText(&out, row.node, row.links, "o", row.message)
			}
			assertGraphEqual(t, formatComparable(out.String()), tc.want)
		})
	}
}

func TestBoxDrawingRenderer_DECCrossingWithIndirectGlyph(t *testing.T) {
	t.Parallel()
	// Given: DEC graphics renderer with vertical crossing priority, one-shot dash, spacing 3.
	shaper := NewRowShaper[string]()
	shaper.NextRowShape("H", []Link[string]{Direct("A"), Indirect("B"), Direct("C")})
	opts := shaper.Options()
	opts.Style.CrossingPriority = CrossingPriorityVertical
	opts.Style.DashStyle = DashStyleOnce
	opts.Style.ColumnSpacing = 3
	shaper.SetOptions(opts)
	row := shaper.NextRowShape("A", []Link[string]{Direct("C"), Direct("D")})

	// When: rendering DEC prefix lines.
	prefixes := NewBoxDrawingRenderer[string]().WithDECGraphicsGlyphs().NextPrefixLines(&row)

	// Then: link line contains DEC-wrapped indirect glyph followed by horizontal fill.
	found := false
	for _, line := range prefixes {
		if line.Kind != PrefixLineKindLink {
			continue
		}
		for _, part := range line.Parts {
			if part.Kind == PrefixPartKindText && strings.Contains(part.Text, "\x1b(B:\x1b(0qqq\x1b(B") {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("expected link line to contain DEC indirect crossing, got %+v", prefixes)
	}
}

func TestTextRenderer_BoxDrawingColumnSpacing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		spacing int
		want    string
	}{
		{
			name:    "spacing 3",
			spacing: 3,
			want: `
				        o    F
				╭───┬───┤    message 1
				│   ╷   │    message 2
				│   ╷   ~    message 3
				│   ╷        message 4
				│   ╷        message 5`,
		},
		{
			name:    "spacing 0",
			spacing: 0,
			want: `
				  o F
				╭┬┤ message 1
				│╷│ message 2
				│╷~ message 3
				│╷  message 4
				│╷  message 5`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
				opts.Style.ColumnSpacing = tc.spacing
			})
			renderer.Reserve("A")
			renderer.Reserve("B")
			got := formatComparable(renderer.NextText(
				"F",
				[]Link[string]{Direct("A"), Indirect("B"), Anonymous[string]()},
				"o",
				"F\nmessage 1\nmessage 2\nmessage 3\nmessage 4\nmessage 5",
			))
			assertGraphEqual(t, got, tc.want)
		})
	}
}

func TestTextRenderer_BoxDrawingColumnSpacingGlyphSets(t *testing.T) {
	t.Parallel()
	square := NewTextRendererWithPrefixLines(NewBoxDrawingRenderer[string]().WithSquareGlyphs()).
		Configure(func(opts *Options) { opts.Style.ColumnSpacing = 3 })
	square.Reserve("A")
	if got := square.NextText("B", []Link[string]{Direct("A")}, "o", "B\nlink"); got != "    o    B\n┌───┘    link\n" {
		t.Errorf("square = %q, want %q", got, "    o    B\n┌───┘    link\n")
	}

	dec := NewTextRendererWithPrefixLines(NewBoxDrawingRenderer[string]().WithDECGraphicsGlyphs()).
		Configure(func(opts *Options) { opts.Style.ColumnSpacing = 3 })
	dec.Reserve("A")
	wantDEC := "    o    B\n\x1B(0lqqq\x1B(B\x1B(0j   \x1B(B link\n"
	if got := dec.NextText("B", []Link[string]{Direct("A")}, "o", "B\nlink"); got != wantDEC {
		t.Errorf("dec = %q, want %q", got, wantDEC)
	}
}

func TestTextRenderer_ASCIIColumnSpacing(t *testing.T) {
	t.Parallel()
	render := func(large bool, spacing int) string {
		var prefix PrefixLineRenderer[string] = NewASCIIRenderer[string]()
		if large {
			prefix = NewASCIILargeRenderer[string]()
		}
		renderer := NewTextRendererWithPrefixLines(prefix).Configure(func(opts *Options) {
			opts.MinRowHeight = 0
			opts.Style.ColumnSpacing = spacing
		})
		var out strings.Builder
		renderer.WriteNextText(&out, "F", []Link[string]{Direct("A"), Direct("B")}, "o", "F")
		renderer.WriteNextText(&out, "B", []Link[string]{Direct("A")}, "o", "B")
		renderer.WriteNextText(&out, "A", nil, "o", "A")
		return formatComparable(out.String())
	}

	assertGraphEqual(t, render(false, 3), `
		o        F
		|\
		| \
		|  \
		|   o    B
		|  /
		| /
		|/
		o    A`)
	assertGraphEqual(t, render(true, 3), `
		o      F
		|\_
		|  \
		|   o  B
		| _/
		|/
		o  A`)
	if got0, got1 := render(false, 0), render(false, 1); got0 != got1 {
		t.Errorf("ascii spacing 0 != spacing 1:\n%s\nvs\n%s", got0, got1)
	}
	if got0, got2 := render(true, 0), render(true, 2); got0 != got2 {
		t.Errorf("ascii large spacing 0 != spacing 2:\n%s\nvs\n%s", got0, got2)
	}
	if got1, got2 := render(true, 1), render(true, 2); got1 != got2 {
		t.Errorf("ascii large spacing 1 != spacing 2:\n%s\nvs\n%s", got1, got2)
	}
}

func TestTextRenderer_ASCIILargeWiderColumnConnections(t *testing.T) {
	t.Parallel()
	renderLinks := func(spacing int, target Link[string]) string {
		renderer := NewTextRendererWithPrefixLines(NewASCIILargeRenderer[string]()).Configure(func(opts *Options) {
			opts.MinRowHeight = 0
			opts.Style.ColumnSpacing = spacing
		})
		renderer.Reserve("A")
		renderer.Reserve("B")
		rendered := renderer.NextText("C", []Link[string]{target}, "o", "C")
		lines := strings.Split(rendered, "\n")
		return formatComparable(strings.Join(lines[1:3], "\n"))
	}

	assertGraphEqual(t, renderLinks(3, Direct("A")), `
		  _____/
		 /`)
	assertGraphEqual(t, renderLinks(4, Direct("A")), `
		  _______/
		 /`)
	assertGraphEqual(t, renderLinks(4, Indirect("A")), `
		  ........
		 .`)
}

func TestRowShape_DerivedPaddingLines(t *testing.T) {
	t.Parallel()
	row := RowShape[string]{
		Node:             "A",
		IsEntry:          true,
		IsTerminal:       false,
		NodeColumn:       0,
		TargetColumns:    []int{1},
		NodeLine:         []NodeCell{NodeCellNode, NodeCellDirect, NodeCellIndirect, NodeCellBlank},
		ContinuationLine: []PadCell{PadCellIndirect, PadCellDirect, PadCellBlank},
	}

	if !row.HasIndirectLink() {
		t.Errorf("HasIndirectLink() = false, want true")
	}
	if got, want := row.PreNodeLine(), []PadCell{PadCellBlank, PadCellDirect, PadCellIndirect, PadCellBlank}; !slices.Equal(got, want) {
		t.Errorf("PreNodeLine() = %v, want %v", got, want)
	}
	if got, want := row.PostNodeLine(), []PadCell{PadCellDirect, PadCellDirect, PadCellIndirect, PadCellBlank}; !slices.Equal(got, want) {
		t.Errorf("PostNodeLine() = %v, want %v", got, want)
	}
	if got, want := row.PostContinuationLine(), []PadCell{PadCellDirect, PadCellDirect, PadCellBlank}; !slices.Equal(got, want) {
		t.Errorf("PostContinuationLine() = %v, want %v", got, want)
	}
}

func TestTextRenderer_DashStyleOnce(t *testing.T) {
	t.Parallel()
	render := func(style DashStyle) string {
		renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
			opts.Style.DashStyle = style
		})
		var out strings.Builder
		renderer.WriteNextText(&out, "A", []Link[string]{Indirect("B")}, "o", "A")
		renderer.WriteNextText(&out, "C", nil, "o", "C")
		renderer.WriteNextText(&out, "B", nil, "o", "B")
		return formatComparable(out.String())
	}

	assertGraphEqual(t, render(DashStylePersistent), `
		o  A
		╷
		╷ o  C
		╷
		o  B`)
	assertGraphEqual(t, render(DashStyleOnce), `
		o  A
		┆
		│ o  C
		│
		o  B`)
}

func TestTextRenderer_NodePaddingPrefixes(t *testing.T) {
	t.Parallel()
	render := func(placement LinkLinePlacement, dash DashStyle) string {
		renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
			opts.Style.LinkLinePlacement = placement
			opts.Style.DashStyle = dash
		})
		renderer.Reserve("A")
		renderer.Reserve("B")
		lines := renderer.NextPrefixLines("F", []Link[string]{Direct("A"), Indirect("B"), Anonymous[string]()})
		var out strings.Builder
		for _, line := range lines {
			var text strings.Builder
			for _, part := range line.Parts {
				if part.Kind == PrefixPartKindNodeGlyph {
					text.WriteByte('o')
				} else {
					text.WriteString(part.Text)
				}
			}
			tstr := strings.TrimRight(text.String(), " ")
			out.WriteString(tstr)
			out.WriteString("  ")
			out.WriteString(prefixKindLabel(line.Kind))
			out.WriteByte('\n')
		}
		return formatComparable(out.String())
	}

	for _, placement := range []LinkLinePlacement{LinkLinePlacementTop, LinkLinePlacementBottom} {
		assertGraphEqual(t, render(placement, DashStylePersistent), `
			  PreNode
			    o  Node
			    │  PostNode
			╭─┬─┤  Link
			│ ╷ │  Term
			│ ╷ ~  Term
			│ ╷  Continuation
			│ ╷  PostContinuation`)
		assertGraphEqual(t, render(placement, DashStyleOnce), `
			  PreNode
			    o  Node
			    │  PostNode
			╭─┬─┤  Link
			│ ┆ │  Term
			│ ┆ ~  Term
			│ ┆  Continuation
			│ │  PostContinuation`)
	}
}

func prefixKindLabel(k PrefixLineKind) string {
	switch k {
	case PrefixLineKindSeparator:
		return "Separator"
	case PrefixLineKindPreNode:
		return "PreNode"
	case PrefixLineKindNode:
		return "Node"
	case PrefixLineKindPostNode:
		return "PostNode"
	case PrefixLineKindLink:
		return "Link"
	case PrefixLineKindTerm:
		return "Term"
	case PrefixLineKindContinuation:
		return "Continuation"
	case PrefixLineKindPostContinuation:
		return "PostContinuation"
	case PrefixLineKindUnspecified:
		return "Unspecified"
	default:
		return "Unknown"
	}
}

func TestTextRenderer_ContinuationWithSingleLineMessage(t *testing.T) {
	t.Parallel()
	render := func(dash DashStyle) string {
		renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
			opts.MinRowHeight = 0
			opts.Style.DashStyle = dash
		})
		var out strings.Builder
		renderer.WriteNextText(&out, "A", []Link[string]{Indirect("B")}, "o", "A")
		renderer.WriteNextText(&out, "B", nil, "o", "B")
		return formatComparable(out.String())
	}
	assertGraphEqual(t, render(DashStyleOnce), `
		o  A
		┆
		o  B`)
	assertGraphEqual(t, render(DashStylePersistent), `
		o  A
		╷
		o  B`)
}

func TestTextRenderer_DashStyleOnceWithLongMessage(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
		opts.MinRowHeight = 0
		opts.Style.DashStyle = DashStyleOnce
	})
	var out strings.Builder
	renderer.WriteNextText(&out, "A", []Link[string]{Indirect("B")}, "o", "A\nmessage 1\nmessage 2\nmessage 3")
	renderer.WriteNextText(&out, "B", nil, "o", "B")
	assertGraphEqual(t, formatComparable(out.String()), `
		o  A
		┆  message 1
		│  message 2
		│  message 3
		o  B`)
}

func TestTextFormatter_PlacementsAndTextGapWithCachedPrefixes(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	renderer.Reserve("A")
	renderer.Reserve("B")
	prefixes := renderer.NextPrefixLines("F", []Link[string]{Direct("A"), Indirect("B"), Anonymous[string]()})
	msg := "F\nmessage 1\nmessage 2\nmessage 3\nmessage 4\nmessage 5\nmessage 6"

	render := func(placement LinkLinePlacement, gap int) string {
		formatter := NewTextFormatter().WithLinkLinePlacement(placement).WithTextGap(gap)
		return formatComparable(formatter.NextText(prefixes, false, "o", msg, 0))
	}

	assertGraphEqual(t, render(LinkLinePlacementTop, 1), `
		    o  F
		╭─┬─┤  message 1
		│ ╷ │  message 2
		│ ╷ ~  message 3
		│ ╷    message 4
		│ ╷    message 5
		│ ╷    message 6`)
	assertGraphEqual(t, render(LinkLinePlacementBottom, 1), `
		    o  F
		    │  message 1
		    │  message 2
		╭─┬─┤  message 3
		│ ╷ │  message 4
		│ ╷ ~  message 5
		│ ╷    message 6`)
	assertGraphEqual(t, render(LinkLinePlacementTop, 0), `
		    o F
		╭─┬─┤ message 1
		│ ╷ │ message 2
		│ ╷ ~ message 3
		│ ╷   message 4
		│ ╷   message 5
		│ ╷   message 6`)
	assertGraphEqual(t, render(LinkLinePlacementBottom, 0), `
		    o F
		    │ message 1
		    │ message 2
		╭─┬─┤ message 3
		│ ╷ │ message 4
		│ ╷ ~ message 5
		│ ╷   message 6`)
	assertGraphEqual(t, render(LinkLinePlacementBottom, 3), `
		    o    F
		    │    message 1
		    │    message 2
		╭─┬─┤    message 3
		│ ╷ │    message 4
		│ ╷ ~    message 5
		│ ╷      message 6`)
}

func TestTextRenderer_TextGapConfigure(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		prefix PrefixLineRenderer[string]
		direct string
	}{
		{"box drawing", NewBoxDrawingRenderer[string](), "│"},
		{"ascii", NewASCIIRenderer[string](), "|"},
		{"ascii large", NewASCIILargeRenderer[string](), "|"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			renderer := NewTextRendererWithPrefixLines(tc.prefix).Configure(func(opts *Options) {
				opts.Style.TextGap = 0
			})
			got := renderer.NextText("A", []Link[string]{Direct("B")}, "o", "A\ncontinued")
			want := "o A\n" + tc.direct + " continued\n"
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}

	tight := NewTextRenderer[string]().Configure(func(opts *Options) {
		opts.Style.ColumnSpacing = 0
		opts.Style.TextGap = 0
	})
	if got := tight.NextText("A", []Link[string]{Direct("B")}, "o", "A\ncontinued"); got != "oA\n│continued\n" {
		t.Errorf("tight = %q, want %q", got, "oA\n│continued\n")
	}
}

func TestTextRenderer_BottomTerminations(t *testing.T) {
	t.Parallel()
	render := func(placement LinkLinePlacement, msg string) string {
		renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
			opts.MinRowHeight = 0
			opts.Style.LinkLinePlacement = placement
		})
		renderer.Reserve("A")
		renderer.Reserve("B")
		var out strings.Builder
		renderer.WriteNextText(&out, "F", []Link[string]{Direct("A"), Direct("B"), Anonymous[string]()}, "o", msg)
		renderer.WriteNextText(&out, "A", nil, "o", "A")
		renderer.WriteNextText(&out, "B", nil, "o", "B")
		return formatComparable(out.String())
	}

	long := "F\nmessage 1\nmessage 2\nmessage 3\nmessage 4\nmessage 5"
	assertGraphEqual(t, render(LinkLinePlacementTop, long), `
		    o  F
		╭─┬─┤  message 1
		│ │ │  message 2
		│ │ ~  message 3
		│ │    message 4
		│ │    message 5
		o │  A
		  o  B`)
	assertGraphEqual(t, render(LinkLinePlacementBottom, long), `
		    o  F
		    │  message 1
		    │  message 2
		╭─┬─┤  message 3
		│ │ │  message 4
		│ │ ~  message 5
		│ │
		o │  A
		  o  B`)
	assertGraphEqual(t, render(LinkLinePlacementBottom, "F"), `
		    o  F
		╭─┬─┤
		│ │ │
		│ │ ~
		│ │
		o │  A
		  o  B`)
}

func TestTextRenderer_BottomWithoutLinkLine(t *testing.T) {
	t.Parallel()
	render := func(msg string, minRowHeight int) string {
		renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
			opts.MinRowHeight = minRowHeight
			opts.Style.DashStyle = DashStyleOnce
			opts.Style.LinkLinePlacement = LinkLinePlacementBottom
		})
		var out strings.Builder
		renderer.WriteNextText(&out, "A", []Link[string]{Indirect("B")}, "o", msg)
		renderer.WriteNextText(&out, "B", nil, "o", "B")
		return formatComparable(out.String())
	}

	assertGraphEqual(t, render("A\nmessage 1\nmessage 2\nmessage 3", 0), `
		o  A
		│  message 1
		│  message 2
		┆  message 3
		o  B`)
	assertGraphEqual(t, render("A", 0), `
		o  A
		┆
		o  B`)
	assertGraphEqual(t, render("A", 5), `
		o  A
		│
		│
		│
		┆
		o  B`)
}

func TestTextRenderer_OnceGlyphs(t *testing.T) {
	t.Parallel()
	colonGlyphs := CurvedBoxDrawingGlyphs[string]()
	colonGlyphs.Table[GlyphIndirectOnce] = ": "

	render := func(prefix PrefixLineRenderer[string]) string {
		renderer := NewTextRendererWithPrefixLines(prefix).Configure(func(opts *Options) {
			opts.MinRowHeight = 0
			opts.Style.DashStyle = DashStyleOnce
		})
		var out strings.Builder
		renderer.WriteNextText(&out, "A", []Link[string]{Indirect("B")}, "o", "A\nmessage 1\nmessage 2")
		renderer.WriteNextText(&out, "B", nil, "o", "B")
		return formatComparable(out.String())
	}

	assertGraphEqual(t, render(NewASCIIRenderer[string]()), `
		o  A
		:  message 1
		|  message 2
		o  B`)
	assertGraphEqual(t, render(NewASCIILargeRenderer[string]()), `
		o  A
		:  message 1
		|  message 2
		o  B`)
	assertGraphEqual(t, render(NewBoxDrawingRenderer[string]().WithSquareGlyphs()), `
		o  A
		┆  message 1
		│  message 2
		o  B`)
	assertGraphEqual(t, render(NewBoxDrawingRendererWithGlyphs(colonGlyphs)), `
		o  A
		:  message 1
		│  message 2
		o  B`)
}

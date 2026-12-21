// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"slices"
	"strings"
	"testing"
)

func TestBoxDrawingRenderer_Basic(t *testing.T) {
	t.Parallel()
	// Given: a linear chain A -> B -> C rendered with default box drawing.
	renderer := NewTextRenderer[string]()

	// When: rendering all rows.
	got := renderFixtureWithWidthCheck(t, basicFixture(), renderer)

	// Then: output matches upstream box_drawing::tests::basic verbatim.
	assertGraphEqual(t, got, `
		o  C
		│
		o  B
		│
		o  A`)
}

func TestBoxDrawingRenderer_BasicDisconnected(t *testing.T) {
	t.Parallel()
	// Given: a connected pair and two isolated nodes.
	renderer := NewTextRenderer[string]()

	// When: rendering all rows.
	got := renderFixtureWithWidthCheck(t, basicDisconnectedFixture(), renderer)

	// Then: blank separators distinguish isolated nodes.
	assertGraphEqual(t, got, `
		o  D
		│
		o  C

		o  B

		o  A`)
}

func TestBoxDrawingRenderer_BasicDisconnectedMissing(t *testing.T) {
	t.Parallel()
	// Given: disconnected graph with C missing.
	fixture := basicDisconnectedFixture()
	fixture.missing = map[string]bool{"C": true}
	renderer := NewTextRenderer[string]()

	// When: rendering all rows.
	got := renderFixtureWithWidthCheck(t, fixture, renderer)

	// Then: D terminates with ~ before the disconnected nodes.
	assertGraphEqual(t, got, `
		o  D
		│
		~

		o  B

		o  A`)
}

func TestBoxDrawingRenderer_BasicDisconnectedMinRowHeight1(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		missing  map[string]bool
		messages map[string]string
		want     string
	}{
		{
			name: "plain",
			want: `
				o  D
				o  C

				o  B

				o  A`,
		},
		{
			name:    "missing C",
			missing: map[string]bool{"C": true},
			want: `
				o  D
				│
				~

				o  B

				o  A`,
		},
		{
			name:     "blank message lines",
			messages: map[string]string{"C": "\n\n", "B": "\n"},
			want: `
				o  D
				o  C


				o  B

				o  A`,
		},
		{
			name:     "multiline message on C",
			messages: map[string]string{"C": "line 1\nline 2\n"},
			want: `
				o  D
				o  C
				   line 1
				   line 2
				o  B

				o  A`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Given: min row height 1.
			fixture := basicDisconnectedFixture()
			fixture.missing = tc.missing
			fixture.messages = tc.messages
			renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
				opts.MinRowHeight = 1
			})

			// When: rendering all rows.
			got := renderFixtureWithWidthCheck(t, fixture, renderer)

			// Then: output matches upstream verbatim.
			assertGraphEqual(t, got, tc.want)
		})
	}
}

func TestBoxDrawingRenderer_BasicDisconnectedMinRowHeight0(t *testing.T) {
	t.Parallel()
	// Given: min row height 0 (as used by jj-vcs).
	renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
		opts.MinRowHeight = 0
	})

	// When: rendering all rows.
	got := renderFixtureWithWidthCheck(t, basicDisconnectedFixture(), renderer)

	// Then: output matches upstream verbatim.
	assertGraphEqual(t, got, `
		o  D
		o  C

		o  B

		o  A`)
}

func TestBoxDrawingRenderer_BasicDisconnectedStaggered(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		minRowHeight int
		want         string
	}{
		{
			name:         "min row height 0",
			minRowHeight: 0,
			want: `
				o  D
				o  C
				  o  B
				o  A`,
		},
		{
			name:         "min row height 1",
			minRowHeight: 1,
			want: `
				o  D
				o  C
				  o  B
				o  A`,
		},
		{
			name:         "min row height 2 does not stagger",
			minRowHeight: 2,
			want: `
				o  D
				│
				o  C

				o  B

				o  A`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Given: staggered disconnected nodes enabled.
			renderer := NewTextRenderer[string]().Configure(func(opts *Options) {
				opts.MinRowHeight = tc.minRowHeight
				opts.StaggerConsecutiveDisconnectedNodes = true
			})

			// When: rendering all rows.
			got := renderFixtureWithWidthCheck(t, basicDisconnectedFixture(), renderer)

			// Then: output matches upstream verbatim.
			assertGraphEqual(t, got, tc.want)
		})
	}
}

func TestBoxDrawingRenderer_BranchesAndMerges(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	got := renderFixtureWithWidthCheck(t, branchesAndMergesFixture(), renderer)
	assertGraphEqual(t, got, `
		o  W
		│
		o    V
		├─╮
		│ o    U
		│ ├─╮
		│ │ o  T
		│ │ │
		│ o │  S
		│   │
		o   │  R
		│   │
		o   │  Q
		├─╮ │
		│ o │    P
		│ ├───╮
		│ │ │ o  O
		│ │ │ │
		│ │ │ o    N
		│ │ │ ├─╮
		│ o │ │ │  M
		│ │ │ │ │
		│ o │ │ │  L
		│ │ │ │ │
		o │ │ │ │  K
		├───────╯
		o │ │ │  J
		│ │ │ │
		o │ │ │  I
		├─╯ │ │
		o   │ │  H
		│   │ │
		o   │ │  G
		├─────╮
		│   │ o  F
		│   ├─╯
		│   o  E
		│   │
		o   │  D
		│   │
		o   │  C
		├───╯
		o  B
		│
		o  A`)
}

func TestBoxDrawingRenderer_OctopusBranchAndMerge(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	got := renderFixtureWithWidthCheck(t, octopusBranchAndMergeFixture(), renderer)
	assertGraphEqual(t, got, `
		o      J
		├─┬─╮
		│ │ o  I
		│ │ │
		│ o │      H
		╭─┼─┬─┬─╮
		│ │ │ │ o  G
		│ │ │ │ │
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
		o  A`)
}

func TestBoxDrawingRenderer_ReservedColumn(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	got := renderFixtureWithWidthCheck(t, reservedColumnFixture(), renderer)
	assertGraphEqual(t, got, `
		  o  Z
		  │
		  o  Y
		  │
		  o  X
		╭─╯
		│ o  W
		├─╯
		o  G
		│
		o    F
		├─╮
		│ o  E
		│ │
		│ o  D
		│
		o  C
		│
		o  B
		│
		o  A`)
}

func TestBoxDrawingRenderer_IndirectLinks(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	got := renderFixtureWithWidthCheck(t, indirectLinksFixture(), renderer)
	assertGraphEqual(t, got, `
		  o  Z
		  │
		  o  Y
		╭─╯
		o  F
		╷
		╷ o  X
		╭─╯
		│ o  W
		├─╯
		o  E
		╷
		o    D
		├─╮
		│ ╷
		│ o  C
		│ ╷
		o ╷  B
		├─╯
		o  A`)
}

func TestBoxDrawingRenderer_SplitTargets(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	got := renderFixtureWithWidthCheck(t, splitTargetsFixture(), renderer)
	assertGraphEqual(t, got, `
		      o  E
		╭─┬─┬─┤
		╷ │ │ ╷
		╷ o │ ╷  D
		╭─┴─╮ ╷
		│   │ ╷
		│   o ╷  C
		│   ├─╯
		o   │  B
		├───╯
		o  A`)
}

func TestBoxDrawingRenderer_Terminations(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	got := renderFixtureWithWidthCheck(t, terminationsFixture(), renderer)
	assertGraphEqual(t, got, `
		  o  K
		  │
		  │ o  J
		  ├─╯
		  o    I
		╭─┼─╮
		│ │ │
		│ ~ │
		│   │
		│   o  H
		│   │
		o   │  E
		├───╯
		o  D
		│
		~

		o  C
		│
		o  B
		│
		~`)
}

func TestBoxDrawingRenderer_LongMessages(t *testing.T) {
	t.Parallel()
	renderer := NewTextRenderer[string]()
	got := renderFixtureWithWidthCheck(t, longMessagesFixture(), renderer)
	assertGraphEqual(t, got, `
		o      F
		├─┬─╮  very long message 1
		│ │ │  very long message 2
		│ │ ~  very long message 3
		│ │
		│ │    very long message 4
		│ │    very long message 5
		│ │    very long message 6
		│ │
		│ o  E
		│ │
		│ o  D
		│ │
		o │  C
		├─╯  long message 1
		│    long message 2
		│    long message 3
		│
		o  B
		│
		o  A
		│  long message 1
		~  long message 2
		   long message 3`)
}

func TestBoxDrawingRenderer_DifferentOrders(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		fixture fixtureDef
		order   []string
		want    string
	}{
		{
			name:    "orders1 KJIHGFEDCBZA",
			fixture: orders1Fixture(),
			order:   strings.Split("KJIHGFEDCBZA", ""),
			want: `
				o    K
				├─╮
				│ o    J
				│ ├─╮
				│ │ o    I
				│ │ ├─╮
				│ │ │ o    H
				│ │ │ ├─╮
				│ │ │ │ o    G
				│ │ │ │ ├─╮
				o │ │ │ │ │  F
				│ │ │ │ │ │
				│ o │ │ │ │  E
				├─╯ │ │ │ │
				│   o │ │ │  D
				├───╯ │ │ │
				│     o │ │  C
				├─────╯ │ │
				│       o │  B
				├───────╯ │
				│         o  Z
				│
				o  A`,
		},
		{
			name:    "orders1 KJIHGZBCDEFA",
			fixture: orders1Fixture(),
			order:   strings.Split("KJIHGZBCDEFA", ""),
			want: `
				o    K
				├─╮
				│ o    J
				│ ├─╮
				│ │ o    I
				│ │ ├─╮
				│ │ │ o    H
				│ │ │ ├─╮
				│ │ │ │ o    G
				│ │ │ │ ├─╮
				│ │ │ │ │ o  Z
				│ │ │ │ │
				│ │ │ │ o  B
				│ │ │ │ │
				│ │ │ o │  C
				│ │ │ ├─╯
				│ │ o │  D
				│ │ ├─╯
				│ o │  E
				│ ├─╯
				o │  F
				├─╯
				o  A`,
		},
		{
			name:    "orders2 default order",
			fixture: orders2Fixture(),
			want: `
				o    K
				├─╮
				│ o  J
				│ │
				o │    F
				├───╮
				│ │ o  I
				│ ├─╯
				o │    E
				├───╮
				│ │ o  H
				│ ├─╯
				o │    D
				├───╮
				│ │ o  G
				│ ├─╯
				o │    C
				├───╮
				│ │ o  Z
				│ │
				o │  B
				├─╯
				o  A`,
		},
		{
			name:    "orders1 KFJEIDHCGZBA",
			fixture: orders1Fixture(),
			order:   strings.Split("KFJEIDHCGZBA", ""),
			want: `
				o    K
				├─╮
				o │  F
				│ │
				│ o    J
				│ ├─╮
				│ o │  E
				├─╯ │
				│   o  I
				│ ╭─┤
				│ │ o  D
				├───╯
				│ o    H
				│ ├─╮
				│ o │  C
				├─╯ │
				│   o  G
				│ ╭─┤
				│ o │  Z
				│   │
				│   o  B
				├───╯
				o  A`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fixture := tc.fixture
			fixture.order = tc.order
			renderer := NewTextRenderer[string]()
			got := renderFixtureWithWidthCheck(t, fixture, renderer)
			assertGraphEqual(t, got, tc.want)
		})
	}
}

func TestBoxDrawingRenderer_CustomLinkGlyphsAndFallback(t *testing.T) {
	t.Parallel()
	// Given: custom LinkGlyph hook overriding right-merge, right-fork, and vertical crossings.
	customGlyphs := CurvedBoxDrawingGlyphs[string]()
	customGlyphs.LinkGlyph = func(row *RowShape[string], column int, cell LinkCell) (string, LinkCell, bool) {
		switch {
		case cell.Intersects(LinkCellRightMerge):
			return "m", cell, true
		case cell.Intersects(LinkCellRightFork):
			return "f", cell, true
		case row.Style.CrossingPriority == CrossingPriorityVertical && cell.IsCrossing():
			if row.NodeLine[column] != NodeCellDirect {
				t.Errorf("expected NodeCellDirect at column %d, got %v", column, row.NodeLine[column])
			}
			return "v", LinkCellVertical, true
		default:
			return "", 0, false
		}
	}
	baseRow := RowShape[string]{
		NodeLine: []NodeCell{NodeCellDirect, NodeCellDirect, NodeCellDirect, NodeCellDirect, NodeCellDirect},
		LinkLine: []LinkCell{
			LinkCellVertDirect | LinkCellRightMergeDirect,
			LinkCellVertDirect | LinkCellRightForkDirect,
			LinkCellVertDirect,
			LinkCellVertDirect | LinkCellHorizDirect,
			LinkCellHorizDirect,
		},
		ContinuationLine: []PadCell{PadCellDirect, PadCellDirect, PadCellDirect, PadCellDirect, PadCellDirect},
		Style:            DefaultRowStyle(),
	}

	// When: extracting link-line text across default, custom, vertical spacing=2, and spacing=0.
	linkText := func(renderer *BoxDrawingRenderer[string], row *RowShape[string]) string {
		lines := renderer.NextPrefixLines(row)
		for _, line := range lines {
			if line.Kind == PrefixLineKindLink {
				var b strings.Builder
				for _, part := range line.Parts {
					if part.Kind == PrefixPartKindNodeGlyph {
						t.Fatalf("unexpected node glyph in link line")
					}
					b.WriteString(part.Text)
				}
				return b.String()
			}
		}
		t.Fatalf("link line not found")
		return ""
	}

	rowCopy := baseRow.Clone()
	gotCurved := linkText(NewBoxDrawingRenderer[string](), &rowCopy)
	gotCustom := linkText(NewBoxDrawingRendererWithGlyphs(customGlyphs), &rowCopy)

	rowCopy.Style.CrossingPriority = CrossingPriorityVertical
	rowCopy.Style.ColumnSpacing = 2
	gotSpacing2 := linkText(NewBoxDrawingRendererWithGlyphs(customGlyphs), &rowCopy)

	rowCopy.Style.ColumnSpacing = 0
	gotSpacing0 := linkText(NewBoxDrawingRendererWithGlyphs(customGlyphs), &rowCopy)

	// Then: custom glyphs override matching cells and preserve spacing.
	if gotCurved != "├─├─│ ────" {
		t.Errorf("curved link = %q, want %q", gotCurved, "├─├─│ ────")
	}
	if gotCustom != "m─f─│ ────" {
		t.Errorf("custom link = %q, want %q", gotCustom, "m─f─│ ────")
	}
	if gotSpacing2 != "m──f──│  v─────" {
		t.Errorf("custom spacing 2 link = %q, want %q", gotSpacing2, "m──f──│  v─────")
	}
	if gotSpacing0 != "mf│v─" {
		t.Errorf("custom spacing 0 link = %q, want %q", gotSpacing0, "mf│v─")
	}
}

func TestBoxDrawingRenderer_CustomLinkGlyphsPreserveIDs(t *testing.T) {
	t.Parallel()
	// Given: custom LinkGlyph hook and explicit per-segment line IDs.
	customGlyphs := CurvedBoxDrawingGlyphs[string]()
	customGlyphs.LinkGlyph = func(row *RowShape[string], _ int, cell LinkCell) (string, LinkCell, bool) {
		switch {
		case cell.Intersects(LinkCellRightMerge):
			return "m", cell, true
		case cell.Intersects(LinkCellRightFork):
			return "f", cell, true
		case row.Style.CrossingPriority == CrossingPriorityVertical && cell.IsCrossing():
			return "v", LinkCellVertical, true
		default:
			return "", 0, false
		}
	}
	cells := make([]LinkCellLineIDs, 5)
	cells[0].Vertical.Insert(1)
	cells[0].RightMerge.Insert(2)
	cells[1].Vertical.Insert(1)
	cells[1].RightFork.Insert(3)
	cells[3].Vertical.Insert(4)
	cells[3].Horizontal.Insert(5)
	style := DefaultRowStyle()
	style.CrossingPriority = CrossingPriorityVertical
	row := RowShape[string]{
		NodeLine: []NodeCell{NodeCellDirect, NodeCellDirect, NodeCellDirect, NodeCellDirect, NodeCellDirect},
		LinkLine: []LinkCell{
			LinkCellVertDirect | LinkCellRightMergeDirect,
			LinkCellVertDirect | LinkCellRightForkDirect,
			LinkCellVertDirect,
			LinkCellVertDirect | LinkCellHorizDirect,
			LinkCellHorizDirect,
		},
		ContinuationLine: []PadCell{PadCellDirect, PadCellDirect, PadCellDirect, PadCellDirect, PadCellDirect},
		Style:            style,
		LineIDs: &RowLineIDs{
			BeforeLink: make([]LineIDSet, 5),
			LinkLine:   cells,
			AfterLink:  make([]LineIDSet, 5),
		},
	}

	// When: rendering prefix lines.
	lines := NewBoxDrawingRendererWithGlyphs(customGlyphs).NextPrefixLines(&row)

	// Then: junction and connector fragments carry their independent line IDs.
	type tagged struct {
		text string
		id   int
	}
	var got []tagged
	for _, line := range lines {
		if line.Kind != PrefixLineKindLink {
			continue
		}
		for _, part := range line.Parts {
			if part.HasLineID {
				got = append(got, tagged{text: part.Text, id: part.LineID})
			}
		}
	}
	want := []tagged{
		{"m", 1}, {"─", 2}, {"f", 1}, {"─", 3}, {"v", 4}, {"─", 5},
	}
	if !slices.Equal(got, want) {
		t.Errorf("tagged parts = %v, want %v", got, want)
	}
}

func TestBoxDrawingRenderer_WithGlyphVariants(t *testing.T) {
	t.Parallel()
	// Given: a single branching row rendered with Square, DECGraphics, and WithGlyphs.
	square := NewBoxDrawingRenderer[string]().WithSquareGlyphs()
	dec := NewBoxDrawingRenderer[string]().WithDECGraphicsGlyphs()
	custom := CurvedBoxDrawingGlyphs[string]()
	custom.Table[GlyphDirect] = "┃ "
	thick := NewBoxDrawingRenderer[string]().WithGlyphs(custom)

	links := []Link[string]{Direct("B"), Direct("C")}

	// When: rendering row A with each variant.
	gotSquare := NewTextRendererWithPrefixLines(square).NextText("A", links, "o", "A")
	gotDEC := NewTextRendererWithPrefixLines(dec).NextText("A", links, "o", "A")
	gotThick := NewTextRendererWithPrefixLines(thick).NextText("A", links, "o", "A")

	// Then: each variant uses its own glyph table.
	if gotSquare != "o    A\n├─┐\n" {
		t.Errorf("square = %q, want %q", gotSquare, "o    A\n├─┐\n")
	}
	if gotDEC != "o    A\n\x1b(0tq\x1b(B\x1b(0k \x1b(B\n" {
		t.Errorf("dec = %q, want %q", gotDEC, "o    A\n\x1b(0tq\x1b(B\x1b(0k \x1b(B\n")
	}
	if gotThick != "o    A\n├─╮\n" {
		t.Errorf("thick = %q, want %q", gotThick, "o    A\n├─╮\n")
	}
	// Verify thick vertical line on subsequent row.
	thickRow := NewTextRendererWithPrefixLines(thick)
	if line := thickRow.NextText("A", []Link[string]{Direct("B")}, "o", "A"); line != "o  A\n┃\n" {
		t.Errorf("thick first row = %q, want %q", line, "o  A\n┃\n")
	}
	if line := thickRow.NextText("B", nil, "o", "B"); line != "o  B\n\n" {
		t.Errorf("thick follow-up = %q, want %q", line, "o  B\n\n")
	}
}

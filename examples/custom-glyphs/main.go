// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

// Command custom-glyphs demonstrates both extension points exposed by
// renderdag: customizing BoxDrawingGlyphs (table entries and LinkGlyph) and
// composing RowShaper, BoxDrawingRenderer, and TextFormatter to insert a
// downward arrival marker above non-entry nodes without shifting node messages.
package main

import (
	"fmt"
	"strings"

	"github.com/pinkhop/renderdag-go"
)

func formatArrivalArrowLine(row *renderdag.RowShape[string]) string {
	pre := row.PreNodeLine()
	var buf strings.Builder
	gap := strings.Repeat(" ", row.Style.ColumnSpacing)
	for i, cell := range pre {
		switch {
		case i == row.NodeColumn:
			buf.WriteString("▼")
		case cell == renderdag.PadCellDirect:
			buf.WriteString("│")
		case cell == renderdag.PadCellIndirect:
			buf.WriteString("╷")
		default:
			buf.WriteString(" ")
		}
		buf.WriteString(gap)
	}
	return strings.TrimRight(buf.String(), " ") + "\n"
}

func renderSample(renderer *renderdag.TextRenderer[string], glyph string) string {
	return renderer.NextText(
		"start",
		[]renderdag.Link[string]{
			renderdag.Direct("join"),
			renderdag.Direct("middle"),
		},
		glyph,
		"start",
	) +
		renderer.NextText("middle", []renderdag.Link[string]{renderdag.Direct("join")}, glyph, "middle") +
		renderer.NextText("join", nil, glyph, "join")
}

func main() {
	// 1. Custom BoxDrawingGlyphs: heavy rails and custom crossing glyph.
	heavy := renderdag.CurvedBoxDrawingGlyphs[string]()
	heavy.Table[renderdag.GlyphHorizontal] = "━━"
	heavy.Table[renderdag.GlyphDirect] = "┃ "
	heavy.Table[renderdag.GlyphMergeLeft] = "┛ "
	heavy.Table[renderdag.GlyphMergeRight] = "┗━"
	heavy.Table[renderdag.GlyphMergeBoth] = "┻━"
	heavy.Table[renderdag.GlyphForkLeft] = "┓ "
	heavy.Table[renderdag.GlyphForkRight] = "┏━"
	heavy.Table[renderdag.GlyphForkBoth] = "┳━"
	heavy.Table[renderdag.GlyphJoinLeft] = "┫ "
	heavy.Table[renderdag.GlyphJoinRight] = "┣━"
	heavy.Table[renderdag.GlyphJoinBoth] = "╋━"
	heavy.LinkGlyph = func(_ *renderdag.RowShape[string], _ int, cell renderdag.LinkCell) (string, renderdag.LinkCell, bool) {
		if cell.IsCrossing() {
			return "┼", renderdag.LinkCellHorizontal | renderdag.LinkCellVertical, true
		}
		return "", 0, false
	}

	fmt.Println("=== Custom BoxDrawingGlyphs (Heavy Rails) ===")
	heavyRenderer := renderdag.NewTextRendererWithPrefixLines(renderdag.NewBoxDrawingRendererWithGlyphs(heavy))
	fmt.Print(renderSample(heavyRenderer, "◉"))

	// 2. Composing the three pipeline stages to insert "▼" arrival lines
	// above non-entry nodes while keeping messages aligned on the node row.
	fmt.Println("=== Three-Stage Pipeline (Arrival Arrows) ===")
	opts := renderdag.DefaultOptions()
	opts.MinRowHeight = 1
	shaper := renderdag.NewRowShaperWithOptions[string](opts)
	prefix := renderdag.NewBoxDrawingRenderer[string]()
	formatter := renderdag.NewTextFormatter()

	rows := []struct {
		node  string
		links []renderdag.Link[string]
	}{
		{"start", []renderdag.Link[string]{renderdag.Direct("join"), renderdag.Direct("middle")}},
		{"middle", []renderdag.Link[string]{renderdag.Direct("join")}},
		{"join", nil},
	}
	for _, input := range rows {
		shape := shaper.NextRowShape(input.node, input.links)
		if !shape.IsEntry {
			fmt.Print(formatArrivalArrowLine(&shape))
		}
		lines := prefix.NextPrefixLines(&shape)
		fmt.Print(formatter.NextText(lines, shape.SeparatorLine, "●", input.node, opts.MinRowHeight))
	}
}

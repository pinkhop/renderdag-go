// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"slices"
	"strings"
)

// ASCIIRenderer converts stage-1 RowShape values into compact ASCII prefix
// lines. It implements PrefixLineRenderer[N].
type ASCIIRenderer[N comparable] struct{}

// NewASCIIRenderer creates a compact ASCII prefix-line renderer.
func NewASCIIRenderer[N comparable]() *ASCIIRenderer[N] {
	return &ASCIIRenderer[N]{}
}

// DisplayWidth computes the column width of the graph prefix (including
// textGap) for the given number of active columns.
func (r *ASCIIRenderer[N]) DisplayWidth(columns, columnSpacing, textGap int) int {
	if columns <= 0 {
		return textGap
	}
	spacing := max(columnSpacing, 1)
	return columns*(1+spacing) + textGap
}

type asciiCellPair struct {
	column            rune
	connector         rune
	columnSegments    LinkCell
	connectorSegments LinkCell
}

// NextPrefixLines converts row into compact ASCII PrefixLine values.
func (r *ASCIIRenderer[N]) NextPrefixLines(row *RowShape[N]) []PrefixLine {
	writer := newPrefixWriter(row)
	lines := make([]PrefixLine, 0, 8)
	spacing := max(row.Style.ColumnSpacing, 1)
	gap := strings.Repeat(" ", spacing)
	indirect := '.'
	if row.Style.DashStyle == DashStyleOnce {
		indirect = ':'
	}

	lines = append(lines, renderASCIIPadLine(writer, indirect, gap, row.PreNodeLine(), PrefixLineKindPreNode))

	nodeLine := newPrefixLine(PrefixLineKindNode)
	for i, entry := range row.NodeLine {
		if entry == NodeCellNode {
			nodeLine.Parts = append(nodeLine.Parts, PrefixPart{Kind: PrefixPartKindNodeGlyph})
			writer.writePlain(gap, &nodeLine)
			continue
		}
		var glyph rune
		switch entry {
		case NodeCellDirect:
			glyph = '|'
		case NodeCellIndirect:
			glyph = indirect
		case NodeCellUnspecified, NodeCellBlank, NodeCellNode:
			glyph = ' '
		default:
			glyph = ' '
		}
		writer.pushColumn(&nodeLine, i, string(glyph))
		writer.writePlain(gap, &nodeLine)
	}
	lines = append(lines, nodeLine)

	lines = append(lines, renderASCIIPadLine(writer, indirect, gap, row.PostNodeLine(), PrefixLineKindPostNode))

	if row.LinkLine != nil {
		anyHorizontal := slices.ContainsFunc(row.LinkLine, func(c LinkCell) bool {
			return c.Intersects(LinkCellHorizontal)
		})
		linkLine := newPrefixLine(PrefixLineKindLink)
		var cellPairs []asciiCellPair
		hasDiagonal := false

		for i, cur := range row.LinkLine {
			var next LinkCell
			if i+1 < len(row.LinkLine) {
				next = row.LinkLine[i+1]
			}
			preferVertical := row.Style.CrossingPriority == CrossingPriorityVertical && cur.IsCrossing()

			var column rune
			var columnSegments LinkCell
			switch {
			case cur.Intersects(LinkCellHorizontal) && !preferVertical:
				if cur.Intersects(LinkCellNode | LinkCellAnyForkOrMerge) {
					column = '+'
					columnSegments = LinkCellVertical | LinkCellHorizontal | LinkCellAnyForkOrMerge
				} else {
					column = '-'
					columnSegments = LinkCellHorizontal
				}
			case cur.Intersects(LinkCellVertical):
				switch {
				case cur.Intersects(LinkCellAnyForkOrMerge) && anyHorizontal:
					column = '+'
					columnSegments = LinkCellVertical | LinkCellAnyForkOrMerge
				case cur.Intersects(LinkCellVertDirect):
					column = '|'
					columnSegments = LinkCellVertical
				default:
					column = indirect
					columnSegments = LinkCellVertical
				}
			case cur.Intersects(LinkCellAnyMerge) && anyHorizontal:
				column = '\''
				columnSegments = LinkCellAnyMerge
			case cur.Intersects(LinkCellAnyFork) && anyHorizontal:
				column = '.'
				columnSegments = LinkCellAnyFork
			default:
				column = ' '
			}

			var connector rune
			var connectorSegments LinkCell
			switch {
			case cur.Intersects(LinkCellHorizontal):
				connector = '-'
				connectorSegments = LinkCellHorizontal | LinkCellRightMerge | LinkCellRightFork
			case cur.Intersects(LinkCellRightMerge):
				if next.Intersects(LinkCellLeftFork) && !anyHorizontal {
					connector = '\\'
				} else {
					connector = '-'
				}
				connectorSegments = LinkCellRightMerge
			case cur.Intersects(LinkCellRightFork):
				if next.Intersects(LinkCellLeftMerge) && !anyHorizontal {
					connector = '/'
				} else {
					connector = '-'
				}
				connectorSegments = LinkCellRightFork
			default:
				connector = ' '
			}

			if spacing == 1 {
				writer.writeJunctionRune(i, columnSegments, column, &linkLine)
				writer.writeLinkRune(i, connectorSegments, connector, &linkLine)
			} else {
				if connector == '/' || connector == '\\' {
					hasDiagonal = true
				}
				cellPairs = append(cellPairs, asciiCellPair{
					column:            column,
					connector:         connector,
					columnSegments:    columnSegments,
					connectorSegments: connectorSegments,
				})
			}
		}

		if spacing == 1 {
			lines = append(lines, linkLine)
		} else {
			height := 1
			if hasDiagonal {
				height = spacing
			}
			for rowIdx := range height {
				expanded := newPrefixLine(PrefixLineKindLink)
				for i, pair := range cellPairs {
					writer.writeJunctionRune(i, pair.columnSegments, pair.column, &expanded)
					switch pair.connector {
					case '\\':
						writer.writePlain(gap[:rowIdx], &expanded)
						writer.writeLinkRune(i, pair.connectorSegments, '\\', &expanded)
						writer.writePlain(gap[:spacing-rowIdx-1], &expanded)
					case '/':
						writer.writePlain(gap[:spacing-rowIdx-1], &expanded)
						writer.writeLinkRune(i, pair.connectorSegments, '/', &expanded)
						writer.writePlain(gap[:rowIdx], &expanded)
					default:
						for range spacing {
							writer.writeLinkRune(i, pair.connectorSegments, pair.connector, &expanded)
						}
					}
				}
				lines = append(lines, expanded)
			}
		}
	}

	if row.TermLine != nil {
		for _, termGlyph := range [2]rune{'|', '~'} {
			termLine := newPrefixLine(PrefixLineKindTerm)
			for i, isTerm := range row.TermLine {
				glyph := termGlyph
				if !isTerm {
					glyph = padCellToASCIIRune(row.ContinuationLine[i], indirect)
				}
				writer.writeColumn(i, PrefixLineKindTerm, string(glyph), &termLine)
				writer.writePlain(gap, &termLine)
			}
			lines = append(lines, termLine)
		}
	}

	for _, stage := range continuationLines(row) {
		lines = append(lines, renderASCIIPadLine(writer, indirect, gap, stage.columns, stage.kind))
	}

	return lines
}

func renderASCIIPadLine(writer prefixWriter, indirect rune, gap string, line []PadCell, kind PrefixLineKind) PrefixLine {
	out := newPrefixLine(kind)
	for i, entry := range line {
		writer.writeColumn(i, kind, string(padCellToASCIIRune(entry, indirect)), &out)
		writer.writePlain(gap, &out)
	}
	return out
}

func padCellToASCIIRune(cell PadCell, indirect rune) rune {
	switch cell {
	case PadCellDirect:
		return '|'
	case PadCellIndirect:
		return indirect
	case PadCellUnspecified, PadCellBlank:
		return ' '
	default:
		return ' '
	}
}

// ASCIILargeRenderer converts stage-1 RowShape values into wider, taller ASCII
// prefix lines. It implements PrefixLineRenderer[N].
type ASCIILargeRenderer[N comparable] struct{}

// NewASCIILargeRenderer creates a large ASCII prefix-line renderer.
func NewASCIILargeRenderer[N comparable]() *ASCIILargeRenderer[N] {
	return &ASCIILargeRenderer[N]{}
}

// DisplayWidth computes the column width of the graph prefix (including
// textGap) for the given number of active columns.
func (r *ASCIILargeRenderer[N]) DisplayWidth(columns, columnSpacing, textGap int) int {
	if columns <= 0 {
		return textGap
	}
	spacing := max(columnSpacing, 2)
	return columns*(1+spacing) - (spacing - 1) + textGap
}

// NextPrefixLines converts row into large ASCII PrefixLine values.
func (r *ASCIILargeRenderer[N]) NextPrefixLines(row *RowShape[N]) []PrefixLine {
	writer := newPrefixWriter(row)
	lines := make([]PrefixLine, 0, 9)
	spacing := max(row.Style.ColumnSpacing, 2)
	leadingGap := strings.Repeat(" ", spacing-1)
	indirect := '.'
	indirectLine := ". "
	if row.Style.DashStyle == DashStyleOnce {
		indirect = ':'
		indirectLine = ": "
	}

	lines = append(lines, renderASCIILargePadLine(writer, indirectLine, leadingGap, row.PreNodeLine(), PrefixLineKindPreNode))

	nodeLine := newPrefixLine(PrefixLineKindNode)
	for i, entry := range row.NodeLine {
		leading := ""
		if i > 0 {
			leading = leadingGap
		}
		switch entry {
		case NodeCellNode:
			if i > 0 {
				writer.writePlain(leadingGap, &nodeLine)
			}
			nodeLine.Parts = append(nodeLine.Parts, PrefixPart{Kind: PrefixPartKindNodeGlyph})
			writer.writePlain(" ", &nodeLine)
		case NodeCellDirect:
			pushASCIILargeText(writer, &nodeLine, i, leading, "| ")
		case NodeCellIndirect:
			pushASCIILargeText(writer, &nodeLine, i, leading, indirectLine)
		case NodeCellUnspecified, NodeCellBlank:
			pushASCIILargeText(writer, &nodeLine, i, leading, "  ")
		default:
			pushASCIILargeText(writer, &nodeLine, i, leading, "  ")
		}
	}
	lines = append(lines, nodeLine)

	lines = append(lines, renderASCIILargePadLine(writer, indirectLine, leadingGap, row.PostNodeLine(), PrefixLineKindPostNode))

	if row.LinkLine != nil {
		topLink := newPrefixLine(PrefixLineKindLink)
		botLink := newPrefixLine(PrefixLineKindLink)
		for i, cur := range row.LinkLine {
			if i > 0 {
				prev := row.LinkLine[i-1]
				// Horizontal strokes join the two diagonal endpoints.
				middle := ' '
				switch {
				case prev.Intersects(LinkCellRightMergeDirect|LinkCellHorizDirect) ||
					cur.Intersects(LinkCellLeftMergeDirect|LinkCellHorizDirect):
					middle = '_'
				case prev.Intersects(LinkCellRightMergeIndirect|LinkCellHorizIndirect) ||
					cur.Intersects(LinkCellLeftMergeIndirect|LinkCellHorizIndirect):
					middle = '.'
				}
				refs := []linkSegmentRef{
					{index: i - 1, segments: LinkCellRightMerge | LinkCellHorizontal},
					{index: i, segments: LinkCellLeftMerge | LinkCellHorizontal},
				}
				for range spacing - 2 {
					writer.writeLinksRune(refs, middle, &topLink)
					writer.writePlain(" ", &botLink)
				}
			}

			// Top left.
			if i > 0 {
				switch {
				case cur.Intersects(LinkCellLeftMergeDirect):
					writer.writeLinkRune(i, LinkCellLeftMerge, '/', &topLink)
				case cur.Intersects(LinkCellLeftMergeIndirect):
					writer.writeLinkRune(i, LinkCellLeftMerge, '.', &topLink)
				case cur.Intersects(LinkCellHorizDirect):
					writer.writeLinkRune(i, LinkCellHorizontal, '_', &topLink)
				case cur.Intersects(LinkCellHorizIndirect):
					writer.writeLinkRune(i, LinkCellHorizontal, '.', &topLink)
				default:
					writer.writeLinkRune(i, 0, ' ', &topLink)
				}
			}

			// Top center.
			preferHorizontal := row.Style.CrossingPriority == CrossingPriorityHorizontal && cur.IsCrossing()
			switch {
			case cur.Intersects(LinkCellVertDirect) && !preferHorizontal:
				writer.writeJunctionRune(i, LinkCellVertical, '|', &topLink)
			case cur.Intersects(LinkCellVertIndirect) && !preferHorizontal:
				writer.writeJunctionRune(i, LinkCellVertical, indirect, &topLink)
			case cur.Intersects(LinkCellAnyMerge):
				writer.writeJunctionRune(i, 0, ' ', &topLink)
			case cur.Intersects(LinkCellHorizDirect):
				writer.writeJunctionRune(i, LinkCellHorizontal, '_', &topLink)
			case cur.Intersects(LinkCellHorizIndirect):
				writer.writeJunctionRune(i, LinkCellHorizontal, '.', &topLink)
			default:
				writer.writeJunctionRune(i, 0, ' ', &topLink)
			}

			// Top right.
			switch {
			case cur.Intersects(LinkCellRightMergeDirect):
				writer.writeLinkRune(i, LinkCellRightMerge, '\\', &topLink)
			case cur.Intersects(LinkCellRightMergeIndirect):
				writer.writeLinkRune(i, LinkCellRightMerge, '.', &topLink)
			case cur.Intersects(LinkCellHorizDirect):
				writer.writeLinkRune(i, LinkCellHorizontal, '_', &topLink)
			case cur.Intersects(LinkCellHorizIndirect):
				writer.writeLinkRune(i, LinkCellHorizontal, '.', &topLink)
			default:
				writer.writeLinkRune(i, 0, ' ', &topLink)
			}

			// Bottom left.
			if i > 0 {
				switch {
				case cur.Intersects(LinkCellLeftForkDirect):
					writer.writeLinkRune(i, LinkCellLeftFork, '\\', &botLink)
				case cur.Intersects(LinkCellLeftForkIndirect):
					writer.writeLinkRune(i, LinkCellLeftFork, '.', &botLink)
				default:
					writer.writeLinkRune(i, 0, ' ', &botLink)
				}
			}

			// Bottom center.
			switch {
			case cur.Intersects(LinkCellVertDirect):
				writer.writeJunctionRune(i, LinkCellVertical, '|', &botLink)
			case cur.Intersects(LinkCellVertIndirect):
				writer.writeJunctionRune(i, LinkCellVertical, indirect, &botLink)
			default:
				writer.writeJunctionRune(i, 0, ' ', &botLink)
			}

			// Bottom right.
			switch {
			case cur.Intersects(LinkCellRightForkDirect):
				writer.writeLinkRune(i, LinkCellRightFork, '/', &botLink)
			case cur.Intersects(LinkCellRightForkIndirect):
				writer.writeLinkRune(i, LinkCellRightFork, '.', &botLink)
			default:
				writer.writeLinkRune(i, 0, ' ', &botLink)
			}
		}
		lines = append(lines, topLink, botLink)
	}

	if row.TermLine != nil {
		for _, termStr := range [2]string{"| ", "~ "} {
			termLine := newPrefixLine(PrefixLineKindTerm)
			for i, isTerm := range row.TermLine {
				if i > 0 {
					writer.writePlain(leadingGap, &termLine)
				}
				text := termStr
				if !isTerm {
					text = padCellToASCIILargeText(row.ContinuationLine[i], indirectLine)
				}
				writer.writeColumn(i, PrefixLineKindTerm, text, &termLine)
			}
			lines = append(lines, termLine)
		}
	}

	for _, stage := range continuationLines(row) {
		lines = append(lines, renderASCIILargePadLine(writer, indirectLine, leadingGap, stage.columns, stage.kind))
	}

	return lines
}

func renderASCIILargePadLine(writer prefixWriter, indirectLine, leadingGap string, line []PadCell, kind PrefixLineKind) PrefixLine {
	out := newPrefixLine(kind)
	for i, entry := range line {
		if i > 0 {
			writer.writePlain(leadingGap, &out)
		}
		writer.writeColumn(i, kind, padCellToASCIILargeText(entry, indirectLine), &out)
	}
	return out
}

func padCellToASCIILargeText(cell PadCell, indirectLine string) string {
	switch cell {
	case PadCellDirect:
		return "| "
	case PadCellIndirect:
		return indirectLine
	case PadCellUnspecified, PadCellBlank:
		return "  "
	default:
		return "  "
	}
}

func pushASCIILargeText(writer prefixWriter, line *PrefixLine, index int, leadingGap, glyph string) {
	writer.writePlain(leadingGap, line)
	writer.pushColumn(line, index, glyph)
}

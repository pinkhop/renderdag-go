// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import "strings"

// GlyphSlot indexes entries in a BoxDrawingGlyphs table.
type GlyphSlot int

const (
	// GlyphSpace is a blank cell.
	GlyphSpace GlyphSlot = iota
	// GlyphHorizontal is a horizontal connector.
	GlyphHorizontal
	// GlyphDirect is a vertical line carrying a direct link.
	GlyphDirect
	// GlyphIndirect is a vertical line carrying an indirect link in persistent dash mode.
	GlyphIndirect
	// GlyphMergeLeft is an upward line turning left.
	GlyphMergeLeft
	// GlyphMergeRight is an upward line turning right.
	GlyphMergeRight
	// GlyphMergeBoth is an upward line branching left and right.
	GlyphMergeBoth
	// GlyphForkLeft is a downward line turning left.
	GlyphForkLeft
	// GlyphForkRight is a downward line turning right.
	GlyphForkRight
	// GlyphForkBoth is a downward line branching left and right.
	GlyphForkBoth
	// GlyphJoinLeft is a vertical line with a branch to the left.
	GlyphJoinLeft
	// GlyphJoinRight is a vertical line with a branch to the right.
	GlyphJoinRight
	// GlyphJoinBoth is a vertical line with branches to both sides.
	GlyphJoinBoth
	// GlyphTermination marks the end of an anonymous link.
	GlyphTermination
	// GlyphIndirectOnce is a vertical line carrying an indirect link in one-shot dash mode.
	GlyphIndirectOnce
	// GlyphCount is the number of entries in a box-drawing glyph table.
	GlyphCount
)

var (
	curvedGlyphTable = [GlyphCount]string{
		"  ", "──", "│ ", "╷ ", "╯ ", "╰─", "┴─", "╮ ", "╭─", "┬─", "┤ ", "├─", "┼─", "~ ", "┆ ",
	}
	squareGlyphTable = [GlyphCount]string{
		"  ", "──", "│ ", "· ", "┘ ", "└─", "┴─", "┐ ", "┌─", "┬─", "┤ ", "├─", "┼─", "~ ", "┆ ",
	}
	decGraphicsGlyphTable = [GlyphCount]string{
		"  ",
		"\x1B(0qq\x1B(B",
		"\x1B(0x \x1B(B",
		"\x1B(0~ \x1B(B",
		"\x1B(0j \x1B(B",
		"\x1B(0mq\x1B(B",
		"\x1B(0vq\x1B(B",
		"\x1B(0k \x1B(B",
		"\x1B(0lq\x1B(B",
		"\x1B(0wq\x1B(B",
		"\x1B(0u \x1B(B",
		"\x1B(0tq\x1B(B",
		"\x1B(0nq\x1B(B",
		"~ ",
		": ",
	}
)

const rightConnectorMask = LinkCellHorizontal | LinkCellRightFork | LinkCellRightMerge

// BoxDrawingGlyphs defines the glyph table and optional per-cell link-glyph
// hook used by BoxDrawingRenderer.
type BoxDrawingGlyphs[N comparable] struct {
	// Table holds one column glyph plus one fill character per GlyphSlot,
	// optionally wrapped in DEC special-graphics escapes.
	Table [GlyphCount]string

	// LinkGlyph optionally overrides the glyph rendered for a link-line cell
	// before fallback to Table. When it returns ok == true, glyph must occupy
	// one display column without padding, and segments reports which LinkCell
	// strokes the glyph actually draws for coloring and horizontal fill.
	LinkGlyph func(row *RowShape[N], column int, cell LinkCell) (glyph string, segments LinkCell, ok bool)
}

// CurvedBoxDrawingGlyphs returns the default curved Unicode box-drawing glyphs.
func CurvedBoxDrawingGlyphs[N comparable]() BoxDrawingGlyphs[N] {
	return BoxDrawingGlyphs[N]{Table: curvedGlyphTable}
}

// SquareBoxDrawingGlyphs returns square-corner Unicode box-drawing glyphs.
func SquareBoxDrawingGlyphs[N comparable]() BoxDrawingGlyphs[N] {
	return BoxDrawingGlyphs[N]{Table: squareGlyphTable}
}

// DECGraphicsBoxDrawingGlyphs returns VT100 DEC special-graphics glyphs.
func DECGraphicsBoxDrawingGlyphs[N comparable]() BoxDrawingGlyphs[N] {
	return BoxDrawingGlyphs[N]{Table: decGraphicsGlyphTable}
}

// BoxDrawingRenderer converts stage-1 RowShape values into box-drawing prefix
// lines. It implements PrefixLineRenderer[N].
type BoxDrawingRenderer[N comparable] struct {
	glyphs        BoxDrawingGlyphs[N]
	columnSpacing int
	spacedGlyphs  [GlyphCount]string
	hasSpaced     bool
}

// NewBoxDrawingRenderer creates a BoxDrawingRenderer using curved Unicode
// box-drawing glyphs.
func NewBoxDrawingRenderer[N comparable]() *BoxDrawingRenderer[N] {
	return NewBoxDrawingRendererWithGlyphs(CurvedBoxDrawingGlyphs[N]())
}

// NewBoxDrawingRendererWithGlyphs creates a BoxDrawingRenderer using glyphs.
func NewBoxDrawingRendererWithGlyphs[N comparable](glyphs BoxDrawingGlyphs[N]) *BoxDrawingRenderer[N] {
	return &BoxDrawingRenderer[N]{
		glyphs:        glyphs,
		columnSpacing: 1,
	}
}

// WithSquareGlyphs returns a new BoxDrawingRenderer configured with square
// box-drawing glyphs.
func (r *BoxDrawingRenderer[N]) WithSquareGlyphs() *BoxDrawingRenderer[N] {
	return NewBoxDrawingRendererWithGlyphs(SquareBoxDrawingGlyphs[N]())
}

// WithDECGraphicsGlyphs returns a new BoxDrawingRenderer configured with DEC
// special-graphics glyphs.
func (r *BoxDrawingRenderer[N]) WithDECGraphicsGlyphs() *BoxDrawingRenderer[N] {
	return NewBoxDrawingRendererWithGlyphs(DECGraphicsBoxDrawingGlyphs[N]())
}

// WithGlyphs returns a new BoxDrawingRenderer configured with glyphs.
func (r *BoxDrawingRenderer[N]) WithGlyphs(glyphs BoxDrawingGlyphs[N]) *BoxDrawingRenderer[N] {
	return NewBoxDrawingRendererWithGlyphs(glyphs)
}

// DisplayWidth computes the column width of the graph prefix (including
// textGap) for the given number of active columns.
func (r *BoxDrawingRenderer[N]) DisplayWidth(columns, columnSpacing, textGap int) int {
	if columns <= 0 {
		return textGap
	}
	return columns*(1+columnSpacing) + textGap
}

func (r *BoxDrawingRenderer[N]) setColumnSpacing(columnSpacing int) {
	if r.columnSpacing == columnSpacing {
		return
	}
	r.columnSpacing = columnSpacing
	if columnSpacing == 1 {
		r.hasSpaced = false
		return
	}
	for i := range GlyphCount {
		prefix, column, spacing, suffix := splitGlyph(r.glyphs.Table[i])
		var b strings.Builder
		b.Grow(len(prefix) + len(column) + len(spacing)*columnSpacing + len(suffix))
		b.WriteString(prefix)
		b.WriteString(column)
		for range columnSpacing {
			b.WriteString(spacing)
		}
		b.WriteString(suffix)
		r.spacedGlyphs[i] = b.String()
	}
	r.hasSpaced = true
}

func (r *BoxDrawingRenderer[N]) activeGlyphs() *[GlyphCount]string {
	if r.hasSpaced {
		return &r.spacedGlyphs
	}
	return &r.glyphs.Table
}

// NextPrefixLines converts row into box-drawing PrefixLine values.
func (r *BoxDrawingRenderer[N]) NextPrefixLines(row *RowShape[N]) []PrefixLine {
	r.setColumnSpacing(row.Style.ColumnSpacing)
	glyphs := r.activeGlyphs()

	indirect := GlyphIndirect
	if row.Style.DashStyle == DashStyleOnce {
		indirect = GlyphIndirectOnce
	}

	writer := newPrefixWriter(row)
	lines := make([]PrefixLine, 0, 8)

	lines = append(lines, renderBoxPadLine(writer, glyphs, indirect, row.PreNodeLine(), PrefixLineKindPreNode))

	nodeLine := newPrefixLine(PrefixLineKindNode)
	nodeGap := strings.Repeat(" ", row.Style.ColumnSpacing)
	for i, entry := range row.NodeLine {
		switch entry {
		case NodeCellNode:
			nodeLine.Parts = append(nodeLine.Parts, PrefixPart{Kind: PrefixPartKindNodeGlyph})
			writer.writePlain(nodeGap, &nodeLine)
		case NodeCellDirect:
			writer.pushColumn(&nodeLine, i, glyphs[GlyphDirect])
		case NodeCellIndirect:
			writer.pushColumn(&nodeLine, i, glyphs[indirect])
		case NodeCellUnspecified, NodeCellBlank:
			writer.pushColumn(&nodeLine, i, glyphs[GlyphSpace])
		default:
			writer.pushColumn(&nodeLine, i, glyphs[GlyphSpace])
		}
	}
	lines = append(lines, nodeLine)

	lines = append(lines, renderBoxPadLine(writer, glyphs, indirect, row.PostNodeLine(), PrefixLineKindPostNode))

	if row.LinkLine != nil {
		linkLine := newPrefixLine(PrefixLineKindLink)
		for i, cur := range row.LinkLine {
			if r.glyphs.LinkGlyph != nil {
				if glyph, segments, ok := r.glyphs.LinkGlyph(row, i, cur); ok {
					writer.writeJunction(i, segments, glyph, &linkLine)
					connectorSegments := segments & rightConnectorMask
					if cur.IsCrossing() {
						connectorSegments = LinkCellHorizontal
					}
					if connectorSegments == 0 {
						_, _, spacing, _ := splitGlyph(glyphs[GlyphSpace])
						writer.writePlain(spacing, &linkLine)
					} else {
						writeHorizontalConnector(writer, i, connectorSegments, glyphs[GlyphHorizontal], &linkLine)
					}
					continue
				}
			}

			preferVertical := row.Style.CrossingPriority == CrossingPriorityVertical && cur.IsCrossing()
			selected := selectBoxDrawingGlyph(cur, row.HasMultipleTargets, preferVertical, indirect)
			writeBoxLinkGlyph(writer, i, selected, glyphs, preferVertical, &linkLine)
		}
		lines = append(lines, linkLine)
	}

	if row.TermLine != nil {
		termGlyphs := [2]string{glyphs[GlyphDirect], glyphs[GlyphTermination]}
		for _, termStr := range termGlyphs {
			termLine := newPrefixLine(PrefixLineKindTerm)
			for i, isTerm := range row.TermLine {
				text := termStr
				if !isTerm {
					text = glyphs[padCellToGlyph(row.ContinuationLine[i], indirect)]
				}
				writer.writeColumn(i, PrefixLineKindTerm, text, &termLine)
			}
			lines = append(lines, termLine)
		}
	}

	for _, stage := range continuationLines(row) {
		lines = append(lines, renderBoxPadLine(writer, glyphs, indirect, stage.columns, stage.kind))
	}

	return lines
}

func selectBoxDrawingGlyph(cur LinkCell, hasMultipleTargets, preferVertical bool, indirect GlyphSlot) GlyphSlot {
	switch {
	case cur.Intersects(LinkCellHorizontal) && !preferVertical:
		switch {
		case cur.Intersects(LinkCellNode):
			return GlyphJoinBoth
		case cur.Intersects(LinkCellAnyFork) && cur.Intersects(LinkCellAnyMerge):
			return GlyphJoinBoth
		case cur.Intersects(LinkCellAnyFork) && cur.Intersects(LinkCellVertDirect) && !hasMultipleTargets:
			return GlyphJoinBoth
		case cur.Intersects(LinkCellAnyFork):
			return GlyphForkBoth
		case cur.Intersects(LinkCellAnyMerge):
			return GlyphMergeBoth
		default:
			return GlyphHorizontal
		}
	case cur.Intersects(LinkCellVertDirect) && !hasMultipleTargets:
		left := cur.Intersects(LinkCellLeftMerge | LinkCellLeftFork)
		right := cur.Intersects(LinkCellRightMerge | LinkCellRightFork)
		switch {
		case left && right:
			return GlyphJoinBoth
		case left:
			return GlyphJoinLeft
		case right:
			return GlyphJoinRight
		default:
			return GlyphDirect
		}
	case cur.Intersects(LinkCellVertical) && !cur.Intersects(LinkCellAnyFork):
		left := cur.Intersects(LinkCellLeftMerge)
		right := cur.Intersects(LinkCellRightMerge)
		switch {
		case left && right:
			return GlyphJoinBoth
		case left:
			return GlyphJoinLeft
		case right:
			return GlyphJoinRight
		case cur.Intersects(LinkCellVertIndirect):
			return indirect
		default:
			return GlyphDirect
		}
	case cur.Intersects(LinkCellLeftFork) && cur.Intersects(LinkCellLeftMerge|LinkCellNode):
		return GlyphJoinLeft
	case cur.Intersects(LinkCellRightFork) && cur.Intersects(LinkCellRightMerge|LinkCellNode):
		return GlyphJoinRight
	case cur.Intersects(LinkCellLeftMerge) && cur.Intersects(LinkCellRightMerge):
		return GlyphMergeBoth
	case cur.Intersects(LinkCellLeftFork) && cur.Intersects(LinkCellRightFork):
		return GlyphForkBoth
	case cur.Intersects(LinkCellLeftFork):
		return GlyphForkLeft
	case cur.Intersects(LinkCellLeftMerge):
		return GlyphMergeLeft
	case cur.Intersects(LinkCellRightFork):
		return GlyphForkRight
	case cur.Intersects(LinkCellRightMerge):
		return GlyphMergeRight
	default:
		return GlyphSpace
	}
}

func writeBoxLinkGlyph(writer prefixWriter, index int, selected GlyphSlot, glyphs *[GlyphCount]string, horizontalConnector bool, out *PrefixLine) {
	text := glyphs[selected]
	if writer.isPlain() && !horizontalConnector {
		writer.writePlain(text, out)
		return
	}
	prefix, column, connector, suffix := splitGlyph(text)
	var segments LinkCell
	switch selected {
	case GlyphHorizontal:
		segments = LinkCellHorizontal
	case GlyphDirect, GlyphIndirect, GlyphIndirectOnce:
		segments = LinkCellVertical
	case GlyphMergeLeft:
		segments = LinkCellLeftMerge
	case GlyphMergeRight:
		segments = LinkCellRightMerge
	case GlyphMergeBoth:
		segments = LinkCellLeftMerge | LinkCellRightMerge
	case GlyphForkLeft:
		segments = LinkCellLeftFork
	case GlyphForkRight:
		segments = LinkCellRightFork
	case GlyphForkBoth:
		segments = LinkCellLeftFork | LinkCellRightFork | LinkCellHorizontal
	case GlyphJoinLeft:
		segments = LinkCellVertical | LinkCellLeftMerge | LinkCellLeftFork
	case GlyphJoinRight:
		segments = LinkCellVertical | LinkCellRightMerge | LinkCellRightFork
	case GlyphJoinBoth:
		segments = LinkCellVertical | LinkCellHorizontal | LinkCellAnyForkOrMerge
	case GlyphSpace, GlyphTermination, GlyphCount:
		segments = 0
	default:
		segments = 0
	}
	writer.writePlain(prefix, out)
	writer.writeJunction(index, segments, column, out)
	if horizontalConnector {
		writer.writePlain(suffix, out)
		writeHorizontalConnector(writer, index, LinkCellHorizontal, glyphs[GlyphHorizontal], out)
		return
	}
	if strings.Trim(connector, " ") == "" {
		writer.writePlain(connector, out)
	} else {
		// The connector carries its own line IDs independently of the junction glyph.
		writer.writeLink(index, rightConnectorMask, connector, out)
	}
	writer.writePlain(suffix, out)
}

func writeHorizontalConnector(writer prefixWriter, index int, segments LinkCell, horizontalGlyph string, out *PrefixLine) {
	prefix, _, connector, suffix := splitGlyph(horizontalGlyph)
	if connector != "" {
		writer.writePlain(prefix, out)
		writer.writeLink(index, segments, connector, out)
		writer.writePlain(suffix, out)
	}
}

func renderBoxPadLine(writer prefixWriter, glyphs *[GlyphCount]string, indirect GlyphSlot, line []PadCell, kind PrefixLineKind) PrefixLine {
	out := newPrefixLine(kind)
	for i, entry := range line {
		writer.writeColumn(i, kind, glyphs[padCellToGlyph(entry, indirect)], &out)
	}
	return out
}

func padCellToGlyph(cell PadCell, indirect GlyphSlot) GlyphSlot {
	switch cell {
	case PadCellDirect:
		return GlyphDirect
	case PadCellIndirect:
		return indirect
	case PadCellUnspecified, PadCellBlank:
		return GlyphSpace
	default:
		return GlyphSpace
	}
}

// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"slices"
)

// DefaultMinRowHeight is the default minimum number of lines emitted per node
// row when formatting text output.
const DefaultMinRowHeight = 2

// LinkKind classifies an outgoing edge from the current node row to a node on
// a later row.
type LinkKind uint8

const (
	// LinkKindUnspecified is the zero value for LinkKind.
	LinkKindUnspecified LinkKind = iota

	// LinkKindDirect represents a direct edge to a node on a later row.
	LinkKindDirect

	// LinkKindIndirect represents an indirect or elided edge to a node on a
	// later row.
	LinkKindIndirect

	// LinkKindAnonymous represents a dangling edge whose target is missing or
	// omitted from the rendered stream.
	LinkKindAnonymous
)

// Link describes an outgoing edge from the current node to a target appearing
// on a later row.
type Link[N comparable] struct {
	Kind   LinkKind
	Target N
}

// Direct constructs a direct link to target.
func Direct[N comparable](target N) Link[N] {
	return Link[N]{
		Kind:   LinkKindDirect,
		Target: target,
	}
}

// Indirect constructs an indirect (elided) link to target.
func Indirect[N comparable](target N) Link[N] {
	return Link[N]{
		Kind:   LinkKindIndirect,
		Target: target,
	}
}

// Anonymous constructs a link whose target is absent from the stream.
func Anonymous[N comparable]() Link[N] {
	return Link[N]{
		Kind: LinkKindAnonymous,
	}
}

// HasTarget reports whether the link identifies a target node.
func (l Link[N]) HasTarget() bool {
	return l.Kind == LinkKindDirect || l.Kind == LinkKindIndirect
}

// IsDirect reports whether the link should be drawn with direct (solid)
// styling. Anonymous links are treated as direct until their termination row.
func (l Link[N]) IsDirect() bool {
	return l.Kind != LinkKindIndirect
}

// DashStyle controls how indirect-link dashes continue across rows.
type DashStyle uint8

const (
	// DashStyleUnspecified defaults to DashStylePersistent.
	DashStyleUnspecified DashStyle = iota

	// DashStylePersistent keeps indirect edges dashed until they reach their
	// target or disappear.
	DashStylePersistent

	// DashStyleOnce draws the indirect marker once per edge, then continues
	// with solid lines.
	DashStyleOnce
)

// LinkLinePlacement controls where extra padding lines are placed relative to
// the node line and link line.
type LinkLinePlacement uint8

const (
	// LinkLinePlacementUnspecified defaults to LinkLinePlacementTop.
	LinkLinePlacementUnspecified LinkLinePlacement = iota

	// LinkLinePlacementTop places the link line directly beneath the node line,
	// with additional message padding below.
	LinkLinePlacementTop

	// LinkLinePlacementBottom places extra message padding between the node
	// line and the link line.
	LinkLinePlacementBottom
)

// CrossingPriority selects which stroke remains continuous when two unrelated
// edges cross in text output.
type CrossingPriority uint8

const (
	// CrossingPriorityUnspecified defaults to CrossingPriorityRendererDefault.
	CrossingPriorityUnspecified CrossingPriority = iota

	// CrossingPriorityRendererDefault uses each renderer's usual style:
	// horizontal in box drawing and ASCII, vertical in large ASCII.
	CrossingPriorityRendererDefault

	// CrossingPriorityHorizontal draws the horizontal stroke through crossings.
	CrossingPriorityHorizontal

	// CrossingPriorityVertical draws the vertical stroke through crossings.
	CrossingPriorityVertical
)

// RowStyle groups visual styling choices that affect row shape and prefix
// formatting.
type RowStyle struct {
	// DashStyle controls how indirect-link dashes continue across rows.
	DashStyle DashStyle

	// LinkLinePlacement controls where link-related padding lines appear.
	LinkLinePlacement LinkLinePlacement

	// CrossingPriority controls which edge stays continuous at crossings.
	CrossingPriority CrossingPriority

	// ColumnSpacing is the requested number of character columns between
	// adjacent vertical rails. Box drawing honors 0; ASCII uses at least 1;
	// large ASCII uses at least 2.
	ColumnSpacing int

	// TextGap is the number of additional spaces placed between the graph
	// prefix and message text.
	TextGap int
}

// DefaultRowStyle returns the default RowStyle matching sapling-renderdag
// v0.4.2.
func DefaultRowStyle() RowStyle {
	return RowStyle{
		DashStyle:         DashStylePersistent,
		LinkLinePlacement: LinkLinePlacementTop,
		CrossingPriority:  CrossingPriorityRendererDefault,
		ColumnSpacing:     1,
		TextGap:           1,
	}
}

func normalizeRowStyle(style RowStyle) RowStyle {
	if style.DashStyle == DashStyleUnspecified {
		style.DashStyle = DashStylePersistent
	}
	if style.LinkLinePlacement == LinkLinePlacementUnspecified {
		style.LinkLinePlacement = LinkLinePlacementTop
	}
	if style.CrossingPriority == CrossingPriorityUnspecified {
		style.CrossingPriority = CrossingPriorityRendererDefault
	}
	return style
}

// Options configures layout and text-output behavior across the rendering
// pipeline.
type Options struct {
	// MinRowHeight is the minimum number of lines emitted per node row.
	MinRowHeight int

	// StaggerConsecutiveDisconnectedNodes shifts unallocated nodes into a
	// different column than the immediately preceding node when MinRowHeight
	// is at most 1.
	StaggerConsecutiveDisconnectedNodes bool

	// Style holds row-shape and text-placement preferences.
	Style RowStyle
}

// DefaultOptions returns the default Options matching sapling-renderdag v0.4.2.
func DefaultOptions() Options {
	return Options{
		MinRowHeight: DefaultMinRowHeight,
		Style:        DefaultRowStyle(),
	}
}

func normalizeOptions(opts Options) Options {
	opts.Style = normalizeRowStyle(opts.Style)
	return opts
}

// NodeCell describes one column of a row's node line.
type NodeCell uint8

const (
	// NodeCellUnspecified is the zero value for NodeCell.
	NodeCellUnspecified NodeCell = iota

	// NodeCellBlank is an empty column.
	NodeCellBlank

	// NodeCellIndirect is a vertical line carrying an indirect link.
	NodeCellIndirect

	// NodeCellDirect is a vertical line carrying a direct link.
	NodeCellDirect

	// NodeCellNode marks the column holding the current row's node glyph.
	NodeCellNode
)

// PadCell describes one column of a padding or continuation line.
type PadCell uint8

const (
	// PadCellUnspecified is the zero value for PadCell.
	PadCellUnspecified PadCell = iota

	// PadCellBlank is an empty column.
	PadCellBlank

	// PadCellIndirect is a vertical line carrying an indirect link.
	PadCellIndirect

	// PadCellDirect is a vertical line carrying a direct link.
	PadCellDirect
)

// LinkCell is a bitmask describing the edge segments passing through one
// column of a link line.
type LinkCell uint16

const (
	// LinkCellHorizDirect marks a horizontal segment connecting to a direct target.
	LinkCellHorizDirect LinkCell = 1 << iota

	// LinkCellHorizIndirect marks a horizontal segment connecting to an indirect target.
	LinkCellHorizIndirect

	// LinkCellVertDirect marks a vertical segment carrying a direct edge.
	LinkCellVertDirect

	// LinkCellVertIndirect marks a vertical segment carrying an indirect edge.
	LinkCellVertIndirect

	// LinkCellLeftForkDirect marks a direct target linked in this row whose
	// source node lies to the left.
	LinkCellLeftForkDirect

	// LinkCellLeftForkIndirect marks an indirect target linked in this row
	// whose source node lies to the left.
	LinkCellLeftForkIndirect

	// LinkCellRightForkDirect marks a direct target linked in this row whose
	// source node lies to the right.
	LinkCellRightForkDirect

	// LinkCellRightForkIndirect marks an indirect target linked in this row
	// whose source node lies to the right.
	LinkCellRightForkIndirect

	// LinkCellLeftMergeDirect marks the source node connecting to direct
	// targets on the left.
	LinkCellLeftMergeDirect

	// LinkCellLeftMergeIndirect marks the source node connecting to indirect
	// targets on the left.
	LinkCellLeftMergeIndirect

	// LinkCellRightMergeDirect marks the source node connecting to direct
	// targets on the right.
	LinkCellRightMergeDirect

	// LinkCellRightMergeIndirect marks the source node connecting to indirect
	// targets on the right.
	LinkCellRightMergeIndirect

	// LinkCellNode disambiguates the current node's column on the link line
	// from unrelated vertical pass-through rails.
	LinkCellNode

	// LinkCellHorizontal matches either horizontal flag.
	LinkCellHorizontal = LinkCellHorizDirect | LinkCellHorizIndirect

	// LinkCellVertical matches either vertical flag.
	LinkCellVertical = LinkCellVertDirect | LinkCellVertIndirect

	// LinkCellLeftFork matches either left-fork flag.
	LinkCellLeftFork = LinkCellLeftForkDirect | LinkCellLeftForkIndirect

	// LinkCellRightFork matches either right-fork flag.
	LinkCellRightFork = LinkCellRightForkDirect | LinkCellRightForkIndirect

	// LinkCellLeftMerge matches either left-merge flag.
	LinkCellLeftMerge = LinkCellLeftMergeDirect | LinkCellLeftMergeIndirect

	// LinkCellRightMerge matches either right-merge flag.
	LinkCellRightMerge = LinkCellRightMergeDirect | LinkCellRightMergeIndirect

	// LinkCellAnyMerge matches any merge flag.
	LinkCellAnyMerge = LinkCellLeftMerge | LinkCellRightMerge

	// LinkCellAnyFork matches any fork flag.
	LinkCellAnyFork = LinkCellLeftFork | LinkCellRightFork

	// LinkCellAnyForkOrMerge matches any fork or merge flag.
	LinkCellAnyForkOrMerge = LinkCellAnyMerge | LinkCellAnyFork
)

// Has reports whether all bits in flags are set on c.
func (c LinkCell) Has(flags LinkCell) bool {
	return c&flags == flags
}

// Intersects reports whether any bit in flags is set on c.
func (c LinkCell) Intersects(flags LinkCell) bool {
	return c&flags != 0
}

// IsCrossing reports whether two unrelated edges pass through this cell
// without joining.
func (c LinkCell) IsCrossing() bool {
	return c.Intersects(LinkCellHorizontal) &&
		c.Intersects(LinkCellVertical) &&
		!c.Intersects(LinkCellNode|LinkCellAnyForkOrMerge)
}

// RowShape is the abstract output of stage 1 (RowShaper) for one node row.
// It captures column layout, edge geometry, and optional line identities
// without committing to glyph characters or message text.
type RowShape[N comparable] struct {
	// Node is the identifier of the node represented by this row.
	Node N

	// HasMultipleTargets is true when this row links to more than one target.
	HasMultipleTargets bool

	// SeparatorLine is true when a blank line should separate this row from
	// the preceding single-line row.
	SeparatorLine bool

	// Style is the normalized RowStyle active when this row was shaped.
	Style RowStyle

	// IsEntry is true when no earlier row linked to this node (a new column
	// or a reserved column).
	IsEntry bool

	// IsTerminal is true when this node has no outgoing links.
	IsTerminal bool

	// NodeColumn is the zero-based column containing this row's node glyph.
	NodeColumn int

	// TargetColumns lists the sorted columns occupied by this row's targets.
	TargetColumns []int

	// NodeLine holds the abstract cells of the node line.
	NodeLine []NodeCell

	// LinkLine holds the abstract cells connecting this node to its targets,
	// or nil when no explicit link line is needed.
	LinkLine []LinkCell

	// TermLine marks columns carrying anonymous-link terminators, or nil when
	// no edge terminates on this row.
	TermLine []bool

	// ContinuationLine holds the abstract cells continuing edges below this row.
	ContinuationLine []PadCell

	// LineIDs holds optional per-segment line identities when coloring is enabled.
	LineIDs *RowLineIDs
}

// HasIndirectLink reports whether ContinuationLine contains any indirect edge.
func (r *RowShape[N]) HasIndirectLink() bool {
	return slices.Contains(r.ContinuationLine, PadCellIndirect)
}

// PreNodeLine derives the repeatable padding line placed above the node line.
func (r *RowShape[N]) PreNodeLine() []PadCell {
	out := make([]PadCell, len(r.NodeLine))
	for i, cell := range r.NodeLine {
		out[i] = nodeCellToPadCell(cell, r.IsEntry)
	}
	return out
}

// PostNodeLine derives the repeatable padding line placed below the node line.
func (r *RowShape[N]) PostNodeLine() []PadCell {
	out := make([]PadCell, len(r.NodeLine))
	for i, cell := range r.NodeLine {
		out[i] = nodeCellToPadCell(cell, r.IsTerminal)
	}
	return out
}

// PostContinuationLine derives the repeatable padding line placed below the
// continuation line, converting indirect markers to solid lines.
func (r *RowShape[N]) PostContinuationLine() []PadCell {
	out := make([]PadCell, len(r.ContinuationLine))
	for i, cell := range r.ContinuationLine {
		if cell == PadCellIndirect {
			out[i] = PadCellDirect
		} else {
			out[i] = cell
		}
	}
	return out
}

// Clone returns a deep copy of r.
func (r RowShape[N]) Clone() RowShape[N] {
	return RowShape[N]{
		Node:               r.Node,
		HasMultipleTargets: r.HasMultipleTargets,
		SeparatorLine:      r.SeparatorLine,
		Style:              r.Style,
		IsEntry:            r.IsEntry,
		IsTerminal:         r.IsTerminal,
		NodeColumn:         r.NodeColumn,
		TargetColumns:      slices.Clone(r.TargetColumns),
		NodeLine:           slices.Clone(r.NodeLine),
		LinkLine:           slices.Clone(r.LinkLine),
		TermLine:           slices.Clone(r.TermLine),
		ContinuationLine:   slices.Clone(r.ContinuationLine),
		LineIDs:            r.LineIDs.Clone(),
	}
}

func nodeCellToPadCell(cell NodeCell, blankForNode bool) PadCell {
	switch cell {
	case NodeCellUnspecified, NodeCellBlank:
		return PadCellBlank
	case NodeCellIndirect:
		return PadCellIndirect
	case NodeCellDirect:
		return PadCellDirect
	case NodeCellNode:
		if blankForNode {
			return PadCellBlank
		}
		return PadCellDirect
	default:
		return PadCellBlank
	}
}

// PrefixLineKind identifies the semantic role of a prefix line within a row.
type PrefixLineKind uint8

const (
	// PrefixLineKindUnspecified is the zero value for PrefixLineKind.
	PrefixLineKindUnspecified PrefixLineKind = iota

	// PrefixLineKindSeparator is a blank line separating disconnected rows.
	PrefixLineKindSeparator

	// PrefixLineKindPreNode is a repeatable line above the node line.
	PrefixLineKindPreNode

	// PrefixLineKindNode is the line containing the node glyph slot.
	PrefixLineKindNode

	// PrefixLineKindPostNode is a repeatable line between the node line and
	// the link line.
	PrefixLineKindPostNode

	// PrefixLineKindLink connects the node to its target columns.
	PrefixLineKindLink

	// PrefixLineKindTerm terminates an anonymous link.
	PrefixLineKindTerm

	// PrefixLineKindContinuation continues direct and indirect edges below a row.
	PrefixLineKindContinuation

	// PrefixLineKindPostContinuation is a repeatable continuation line below
	// the initial continuation marker.
	PrefixLineKindPostContinuation
)

// IsRepeatable reports whether k can be repeated to carry extra message lines.
func (k PrefixLineKind) IsRepeatable() bool {
	return k == PrefixLineKindPreNode ||
		k == PrefixLineKindPostNode ||
		k == PrefixLineKindPostContinuation
}

// PrefixPartKind distinguishes literal graph text from the node-glyph slot.
type PrefixPartKind uint8

const (
	// PrefixPartKindUnspecified is the zero value for PrefixPartKind.
	PrefixPartKindUnspecified PrefixPartKind = iota

	// PrefixPartKindText holds literal graph characters or spacing.
	PrefixPartKindText

	// PrefixPartKindNodeGlyph marks where stage 3 inserts the node glyph.
	PrefixPartKindNodeGlyph
)

// PrefixPart is one fragment of a PrefixLine.
type PrefixPart struct {
	Kind      PrefixPartKind
	Text      string
	LineID    int
	HasLineID bool
}

// PrefixLine is one left-side graph prefix line produced by stage 2 before
// glyph insertion and message attachment.
type PrefixLine struct {
	Parts []PrefixPart
	Kind  PrefixLineKind
}

func newPrefixLine(kind PrefixLineKind) PrefixLine {
	capacity := 1
	if kind == PrefixLineKindNode {
		capacity = 4
	}
	return PrefixLine{
		Parts: make([]PrefixPart, 0, capacity),
		Kind:  kind,
	}
}

// PrefixLineRenderer converts stage-1 row shapes into stage-2 prefix lines.
type PrefixLineRenderer[N comparable] interface {
	NextPrefixLines(row *RowShape[N]) []PrefixLine
}

// FragmentKind classifies a TextFragment emitted by stage 3 so callers can
// style graph rails, node glyphs, padding, messages, and newlines cleanly.
type FragmentKind uint8

const (
	// FragmentKindUnspecified is the zero value for FragmentKind.
	FragmentKindUnspecified FragmentKind = iota

	// FragmentKindGraph marks visible graph-rail and junction text.
	FragmentKindGraph

	// FragmentKindNodeGlyph marks the caller-supplied node glyph.
	FragmentKindNodeGlyph

	// FragmentKindPadding marks whitespace padding in the prefix or text gap.
	FragmentKindPadding

	// FragmentKindMessage marks trimmed message text for a line.
	FragmentKindMessage

	// FragmentKindNewline marks a line terminator fragment ("\n").
	FragmentKindNewline
)

// TextFragment is a typed piece of formatted row output with optional line
// identity for per-edge styling.
type TextFragment struct {
	Text      string
	Kind      FragmentKind
	LineID    int
	HasLineID bool
}

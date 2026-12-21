// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

// Package renderdag renders Directed Acyclic Graphs (DAGs) as vertical
// terminal rail diagrams. It is a zero-dependency Go port of Meta's MIT-licensed
// sapling-renderdag library (v0.4.2).
//
// # Direction-Agnostic Ordering
//
// Rows are fed one at a time in topological order. The renderer makes no
// assumption about what the edges represent: version-control tools feed commits
// newest-first (child linking downward to parents), while issue trackers and
// build systems often feed roots-first (blocker linking downward to blocked
// tasks). The only requirement is that every Direct or Indirect link target
// appears on a later row. Use Anonymous for links whose targets are omitted or
// missing.
//
// # Three-Stage Pipeline
//
// The package exposes the same three-stage pipeline as sapling-renderdag:
//
//  1. Stage 1 — RowShaper converts a stream of (node, links) rows into
//     abstract RowShape values describing column placement, edge geometry, and
//     optional per-segment line identities (RowLineIDs).
//  2. Stage 2 — PrefixLineRenderer converts RowShape values into left-side
//     PrefixLine slices containing a node-glyph slot and optional line IDs.
//     Built-in implementations are BoxDrawingRenderer (Curved, Square, and
//     DECGraphics glyph sets, plus BoxDrawingGlyphs.LinkGlyph overrides),
//     ASCIIRenderer, and ASCIILargeRenderer.
//  3. Stage 3 — TextFormatter fills glyph slots, attaches multi-line messages,
//     enforces minimum row height, inserts blank separators between
//     disconnected single-line rows, and emits plain text or typed TextFragment
//     streams for external styling (for example, lipgloss/v2).
//
// For the common streaming path, TextRenderer wires all three stages together.
//
// # Cycle Handling
//
// Like sapling-renderdag, the core state machine assumes an acyclic row order.
// Callers that may encounter cycles should detect and break back-edges during
// topological sorting before calling NextText, and annotate broken edges on the
// node row. See ExampleTextRenderer_cycleBreaking for a complete pattern.
//
// # Terminology Mapping to sapling-renderdag v0.4.2
//
// This package uses direction-neutral identifiers throughout:
//
//	renderdag-go                        sapling-renderdag
//	Link[N]                             Ancestor<N>
//	Direct(n)                           Ancestor::Parent(n)
//	Indirect(n)                         Ancestor::Ancestor(n)
//	Anonymous()                         Ancestor::Anonymous
//	RowShaper[N]                        GraphRowShaper<N>
//	RowShape[N]                         GraphRowShape<N>
//	RowShape.IsEntry / IsTerminal       is_head / is_root
//	RowShape.HasMultipleTargets         merge
//	RowShape.TargetColumns              parent_columns
//	RowShape.ContinuationLine           ancestry_line
//	NodeCellDirect / NodeCellIndirect   NodeLine::Parent / NodeLine::Ancestor
//	PadCellDirect / PadCellIndirect     PadLine::Parent / PadLine::Ancestor
//	LinkCellNode                        LinkLine::CHILD
//	BoxDrawingGlyphs[N]                 BoxDrawingGlyphSet
//	TextFormatter                       PrefixLinesToText
//	TextRenderer[N]                     GraphTextRenderer<N>
//	LineIDSet                           LineIds (SmallSet)
//	LineIDAllocator[N]                  LineIdAllocator<N>
//	BuildLineIDAllocatorFromRules       build_line_id_allocator_from_rules
package renderdag

// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"maps"
	"slices"
)

// RowShaper is stage 1 of the rendering pipeline. It consumes a topological
// stream of (node, links) rows and emits an abstract RowShape per node.
type RowShaper[N comparable] struct {
	columns            columnList[N]
	options            Options
	previousNodeColumn int
	hasPreviousNode    bool
	coloring           coloringState
	lineIDAllocator    LineIDAllocator[N]
}

// NewRowShaper creates a RowShaper with default options.
func NewRowShaper[N comparable]() *RowShaper[N] {
	return NewRowShaperWithOptions[N](DefaultOptions())
}

// NewRowShaperWithOptions creates a RowShaper using opts. Unspecified enum
// fields fall back to their defaults; explicit numeric zero values are kept.
func NewRowShaperWithOptions[N comparable](opts Options) *RowShaper[N] {
	return &RowShaper[N]{
		options: normalizeOptions(opts),
	}
}

// WithLineIDAllocator configures line-identity tracking for every outgoing
// link. Pass nil to disable tracking. Configure this before shaping the first
// row so incoming lines are tracked.
func (s *RowShaper[N]) WithLineIDAllocator(allocator LineIDAllocator[N]) *RowShaper[N] {
	s.lineIDAllocator = allocator
	return s
}

// Options returns the current Options used by s.
func (s *RowShaper[N]) Options() Options {
	return s.options
}

// SetOptions replaces the Options used by s. Unspecified enum fields fall back
// to their defaults.
func (s *RowShaper[N]) SetOptions(opts Options) {
	s.options = normalizeOptions(opts)
}

// Reserve reserves a column for node before it is emitted in the stream.
func (s *RowShaper[N]) Reserve(node N) {
	if _, found := s.columns.find(node); found {
		return
	}
	if index, ok := s.columns.firstEmpty(); ok {
		s.columns[index] = column[N]{kind: columnReserved, node: node}
		return
	}
	s.columns = append(s.columns, column[N]{kind: columnReserved, node: node})
}

// Width returns the number of graph columns needed after optionally placing
// node and its outgoing links.
func (s *RowShaper[N]) Width(node *N, links []Link[N]) int {
	return s.WidthWithOptions(node, links, s.options)
}

// WidthWithOptions returns the number of graph columns needed under opts after
// optionally placing node and its outgoing links.
func (s *RowShaper[N]) WidthWithOptions(node *N, links []Link[N], opts Options) int {
	opts = normalizeOptions(opts)
	width := len(s.columns)
	emptyColumns := 0
	for _, col := range s.columns {
		if col.kind == columnEmpty {
			emptyColumns++
		}
	}

	if node != nil {
		if _, found := s.columns.find(*node); !found {
			if opts.MinRowHeight <= 1 && opts.StaggerConsecutiveDisconnectedNodes && s.hasPreviousNode {
				prev := s.previousNodeColumn
				if prev < len(s.columns) && s.columns[prev].kind == columnEmpty {
					// Dense stagger mode avoids placing an unallocated node in
					// the previous node's column.
					if emptyColumns > 0 {
						emptyColumns--
					}
				} else if prev == len(s.columns) {
					// The previous node's column was trimmed; add a blank
					// placeholder column plus a new column for the node.
					width++
				}
			}
			if emptyColumns == 0 {
				width++
			} else {
				emptyColumns--
			}
		}
	}

	if links != nil {
		unallocated := 0
		for _, link := range links {
			if !link.HasTarget() {
				unallocated++
				continue
			}
			if _, found := s.columns.find(link.Target); !found {
				unallocated++
			}
		}
		if unallocated > emptyColumns {
			unallocated -= emptyColumns
		} else {
			unallocated = 0
		}
		if unallocated > 1 {
			width += unallocated - 1
		}
	}

	return width
}

// NextRowShape advances the state machine by one row and returns its abstract
// RowShape.
func (s *RowShaper[N]) NextRowShape(node N, links []Link[N]) RowShape[N] {
	existingCol, hasExisting := s.columns.find(node)
	col := existingCol
	if !hasExisting {
		col = s.findColumnForUnallocatedNode()
	}

	isEntry := !hasExisting || s.columns[existingCol].kind == columnReserved
	isTerminal := len(links) == 0

	var rowColor *rowColoring
	if s.lineIDAllocator != nil {
		rc := s.coloring.beginRow(len(s.columns), col)
		rowColor = &rc
	}

	var zero N
	s.columns[col] = column[N]{kind: columnEmpty, node: zero}

	hasMultipleTargets := len(links) > 1

	nodeLine := make([]NodeCell, len(s.columns))
	linkLine := make([]LinkCell, len(s.columns))
	termLine := make([]bool, len(s.columns))
	continuationLine := make([]PadCell, len(s.columns))
	for i, c := range s.columns {
		nodeLine[i] = columnToNodeCell(c.kind)
		linkLine[i] = columnToLinkCell(c.kind)
		continuationLine[i] = columnToPadCell(c.kind)
	}
	nodeLine[col] = NodeCellNode

	needLinkLine := false
	needTermLine := false

	targetMap := make(map[int]Link[N], len(links))
	for _, link := range links {
		var index int
		if link.HasTarget() {
			if existing, found := s.columns.find(link.Target); found {
				s.columns[existing].merge(linkToColumn(link))
				index = existing
			} else if empty, found := s.columns.findEmpty(col); found {
				s.columns[empty].merge(linkToColumn(link))
				index = empty
			} else {
				index = len(s.columns)
				nodeLine = append(nodeLine, NodeCellBlank)
				continuationLine = append(continuationLine, PadCellBlank)
				linkLine = append(linkLine, 0)
				termLine = append(termLine, false)
				s.columns = append(s.columns, linkToColumn(link))
			}
		} else if empty, found := s.columns.findEmpty(col); found {
			s.columns[empty].merge(linkToColumn(link))
			index = empty
		} else {
			index = len(s.columns)
			nodeLine = append(nodeLine, NodeCellBlank)
			continuationLine = append(continuationLine, PadCellBlank)
			linkLine = append(linkLine, 0)
			termLine = append(termLine, false)
			s.columns = append(s.columns, linkToColumn(link))
		}

		if rowColor != nil {
			s.coloring.addTarget(rowColor, index, func(beforeLink, columnIDs []LineIDSet, allocated LineIDSet) int {
				return s.lineIDAllocator(&LineIDContext[N]{
					Node:             node,
					Target:           link,
					LinkCount:        len(links),
					NodeColumn:       col,
					TargetColumn:     index,
					BeforeLink:       beforeLink,
					ColumnLineIDs:    columnIDs,
					AllocatedLineIDs: allocated,
				})
			})
		}
		targetMap[index] = link
	}

	for index, link := range targetMap {
		if !link.HasTarget() {
			termLine[index] = true
			needTermLine = true
		}
	}

	separatorLine := !hasExisting &&
		s.options.MinRowHeight <= 1 &&
		!s.options.StaggerConsecutiveDisconnectedNodes &&
		s.hasPreviousNode &&
		col == s.previousNodeColumn &&
		!needTermLine

	if len(links) == 1 {
		for targetCol, link := range targetMap {
			if targetCol > col {
				s.columns[col], s.columns[targetCol] = s.columns[targetCol], s.columns[col]
				if rowColor != nil {
					s.coloring.moveTarget(rowColor, targetCol)
				}
				delete(targetMap, targetCol)
				targetMap[col] = link

				wasDirect := linkLine[targetCol].Has(LinkCellVertDirect)
				if wasDirect {
					linkLine[col] |= LinkCellRightForkDirect
					for i := col + 1; i < targetCol; i++ {
						linkLine[i] |= LinkCellHorizDirect
					}
					linkLine[targetCol] = LinkCellLeftMergeDirect
				} else {
					linkLine[col] |= LinkCellRightForkIndirect
					for i := col + 1; i < targetCol; i++ {
						linkLine[i] |= LinkCellHorizIndirect
					}
					linkLine[targetCol] = LinkCellLeftMergeIndirect
				}
				needLinkLine = true
				continuationLine[targetCol] = PadCellBlank
			}
			break
		}
	}

	targetCols := slices.Sorted(maps.Keys(targetMap))
	if bounds, ok := newTargetColumnBounds(targetCols, targetMap, col); ok {
		for i := bounds.minIndirect + 1; i < bounds.maxIndirect; i++ {
			linkLine[i] |= bounds.horizontalCell(i)
			needLinkLine = true
		}

		switch {
		case bounds.maxDirect > col:
			linkLine[col] |= LinkCellRightMergeDirect
			needLinkLine = true
		case bounds.maxIndirect > col:
			linkLine[col] |= LinkCellRightMergeIndirect
			needLinkLine = true
		}

		switch {
		case bounds.minDirect < col:
			linkLine[col] |= LinkCellLeftMergeDirect
			needLinkLine = true
		case bounds.minIndirect < col:
			linkLine[col] |= LinkCellLeftMergeIndirect
			needLinkLine = true
		}

		for _, index := range targetCols {
			link := targetMap[index]
			continuationLine[index] = columnToPadCell(s.columns[index].kind)
			switch {
			case index < col:
				linkLine[index] |= linkToLinkCell(link, LinkCellRightForkDirect, LinkCellRightForkIndirect)
			case index == col:
				linkLine[index] |= LinkCellNode | linkToLinkCell(link, LinkCellVertDirect, LinkCellVertIndirect)
			default:
				linkLine[index] |= linkToLinkCell(link, LinkCellLeftForkDirect, LinkCellLeftForkIndirect)
			}
		}
	}

	if s.options.Style.DashStyle == DashStyleOnce {
		s.columns.convertIndirectToDirect()
	}
	s.columns.reset()
	s.previousNodeColumn = col
	s.hasPreviousNode = true

	var finalLinkLine []LinkCell
	if needLinkLine {
		finalLinkLine = linkLine
	}
	var finalTermLine []bool
	if needTermLine {
		finalTermLine = termLine
	}
	var lineIDs *RowLineIDs
	if rowColor != nil {
		lineIDs = s.coloring.finishRowWithKinds(rowColor, finalLinkLine, len(s.columns), func(i int) bool {
			return s.columns[i].kind == columnDirect || s.columns[i].kind == columnIndirect
		})
	}

	return RowShape[N]{
		Node:               node,
		HasMultipleTargets: hasMultipleTargets,
		IsEntry:            isEntry,
		IsTerminal:         isTerminal,
		Style:              s.options.Style,
		NodeColumn:         col,
		TargetColumns:      targetCols,
		NodeLine:           nodeLine,
		LinkLine:           finalLinkLine,
		TermLine:           finalTermLine,
		ContinuationLine:   continuationLine,
		SeparatorLine:      separatorLine,
		LineIDs:            lineIDs,
	}
}

func (s *RowShaper[N]) findColumnForUnallocatedNode() int {
	if s.options.MinRowHeight <= 1 && s.options.StaggerConsecutiveDisconnectedNodes {
		for i, col := range s.columns {
			if col.kind == columnEmpty && (!s.hasPreviousNode || i != s.previousNodeColumn) {
				return i
			}
		}
		if s.hasPreviousNode && s.previousNodeColumn == len(s.columns) {
			s.columns = append(s.columns, column[N]{kind: columnEmpty})
		}
		return s.columns.newEmpty()
	}
	if i, ok := s.columns.firstEmpty(); ok {
		return i
	}
	return s.columns.newEmpty()
}

type targetColumnBounds struct {
	target      int
	minIndirect int
	minDirect   int
	maxDirect   int
	maxIndirect int
}

func newTargetColumnBounds[N comparable](sortedCols []int, targetMap map[int]Link[N], target int) (targetColumnBounds, bool) {
	if len(sortedCols) == 0 {
		return targetColumnBounds{}, false
	}
	minIndirect := min(sortedCols[0], target)
	maxIndirect := max(sortedCols[len(sortedCols)-1], target)
	minDirect := target
	for _, col := range sortedCols {
		if targetMap[col].IsDirect() {
			minDirect = min(col, target)
			break
		}
	}
	maxDirect := target
	for _, col := range slices.Backward(sortedCols) {
		if targetMap[col].IsDirect() {
			maxDirect = max(col, target)
			break
		}
	}
	return targetColumnBounds{
		target:      target,
		minIndirect: minIndirect,
		minDirect:   minDirect,
		maxDirect:   maxDirect,
		maxIndirect: maxIndirect,
	}, true
}

func (b targetColumnBounds) horizontalCell(index int) LinkCell {
	if index == b.target {
		return 0
	}
	if index > b.minDirect && index < b.maxDirect {
		return LinkCellHorizDirect
	}
	if index > b.minIndirect && index < b.maxIndirect {
		return LinkCellHorizIndirect
	}
	return 0
}

func linkToColumn[N comparable](link Link[N]) column[N] {
	switch link.Kind {
	case LinkKindIndirect:
		return column[N]{kind: columnIndirect, node: link.Target}
	case LinkKindDirect:
		return column[N]{kind: columnDirect, node: link.Target}
	case LinkKindAnonymous, LinkKindUnspecified:
		return column[N]{kind: columnBlocked}
	default:
		return column[N]{kind: columnBlocked}
	}
}

func linkToLinkCell[N comparable](link Link[N], direct, indirect LinkCell) LinkCell {
	if link.IsDirect() {
		return direct
	}
	return indirect
}

func columnToNodeCell(kind columnKind) NodeCell {
	switch kind {
	case columnIndirect:
		return NodeCellIndirect
	case columnDirect:
		return NodeCellDirect
	case columnEmpty, columnBlocked, columnReserved:
		return NodeCellBlank
	default:
		return NodeCellBlank
	}
}

func columnToLinkCell(kind columnKind) LinkCell {
	switch kind {
	case columnIndirect:
		return LinkCellVertIndirect
	case columnDirect:
		return LinkCellVertDirect
	case columnEmpty, columnBlocked, columnReserved:
		return 0
	default:
		return 0
	}
}

func columnToPadCell(kind columnKind) PadCell {
	switch kind {
	case columnIndirect:
		return PadCellIndirect
	case columnDirect:
		return PadCellDirect
	case columnEmpty, columnBlocked, columnReserved:
		return PadCellBlank
	default:
		return PadCellBlank
	}
}

// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"fmt"
	"iter"
	"math/bits"
	"slices"
	"strings"
	"sync/atomic"
)

// LineIDSet is a compact bitset of non-negative line identifiers used for
// tracking graph-edge colors. Its zero value is the empty set.
type LineIDSet struct {
	low   uint64
	extra []uint64
}

// LineIDSetOf constructs a LineIDSet containing the given non-negative IDs.
func LineIDSetOf(ids ...int) LineIDSet {
	var set LineIDSet
	for _, id := range ids {
		set.Insert(id)
	}
	return set
}

// Insert adds id to the set. Negative IDs are ignored.
func (s *LineIDSet) Insert(id int) {
	if id < 0 {
		return
	}
	if id < 64 {
		s.low |= 1 << uint(id)
		return
	}
	wordIndex := (id - 64) / 64
	bitIndex := uint((id - 64) % 64)
	if wordIndex >= len(s.extra) {
		grown := make([]uint64, wordIndex+1)
		copy(grown, s.extra)
		s.extra = grown
	}
	s.extra[wordIndex] |= 1 << bitIndex
}

// Contains reports whether id is present in the set.
func (s LineIDSet) Contains(id int) bool {
	if id < 0 {
		return false
	}
	if id < 64 {
		return s.low&(1<<uint(id)) != 0
	}
	wordIndex := (id - 64) / 64
	if wordIndex >= len(s.extra) {
		return false
	}
	bitIndex := uint((id - 64) % 64)
	return s.extra[wordIndex]&(1<<bitIndex) != 0
}

// IsEmpty reports whether the set contains no elements.
func (s LineIDSet) IsEmpty() bool {
	if s.low != 0 {
		return false
	}
	for _, word := range s.extra {
		if word != 0 {
			return false
		}
	}
	return true
}

// Len returns the number of elements in the set.
func (s LineIDSet) Len() int {
	count := bits.OnesCount64(s.low)
	for _, word := range s.extra {
		count += bits.OnesCount64(word)
	}
	return count
}

// First returns the lowest ID in the set and true, or (0, false) if empty.
func (s LineIDSet) First() (int, bool) {
	if s.low != 0 {
		return bits.TrailingZeros64(s.low), true
	}
	for i, word := range s.extra {
		if word != 0 {
			return 64 + i*64 + bits.TrailingZeros64(word), true
		}
	}
	return 0, false
}

// UnionWith inserts every ID from other into s.
func (s *LineIDSet) UnionWith(other LineIDSet) {
	s.low |= other.low
	if len(other.extra) == 0 {
		return
	}
	if len(other.extra) > len(s.extra) {
		grown := make([]uint64, len(other.extra))
		copy(grown, s.extra)
		s.extra = grown
	}
	for i, word := range other.extra {
		s.extra[i] |= word
	}
}

// Clone returns an independent copy of s.
func (s LineIDSet) Clone() LineIDSet {
	return LineIDSet{
		low:   s.low,
		extra: slices.Clone(s.extra),
	}
}

// Equal reports whether s and other contain the exact same IDs.
func (s LineIDSet) Equal(other LineIDSet) bool {
	if s.low != other.low {
		return false
	}
	limit := max(len(s.extra), len(other.extra))
	for i := range limit {
		var left, right uint64
		if i < len(s.extra) {
			left = s.extra[i]
		}
		if i < len(other.extra) {
			right = other.extra[i]
		}
		if left != right {
			return false
		}
	}
	return true
}

// All yields every ID in the set in ascending order.
func (s LineIDSet) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		word := s.low
		for word != 0 {
			tz := bits.TrailingZeros64(word)
			if !yield(tz) {
				return
			}
			word &= word - 1
		}
		for i, extraWord := range s.extra {
			base := 64 + i*64
			for extraWord != 0 {
				tz := bits.TrailingZeros64(extraWord)
				if !yield(base + tz) {
					return
				}
				extraWord &= extraWord - 1
			}
		}
	}
}

// RowLineIDs stores line identities before, within, and after a row's link
// stage. The slices align with the corresponding slices in RowShape.
type RowLineIDs struct {
	// BeforeLink holds IDs for each column of the node line and its pre-/post-
	// node padding lines.
	BeforeLink []LineIDSet

	// LinkLine holds per-segment IDs for each link-line cell, or nil when
	// RowShape.LinkLine is nil.
	LinkLine []LinkCellLineIDs

	// AfterLink holds IDs for continuation and termination columns below the
	// link line, including anonymous edges until they terminate.
	AfterLink []LineIDSet
}

// Clone returns a deep copy of r. A nil receiver returns nil.
func (r *RowLineIDs) Clone() *RowLineIDs {
	if r == nil {
		return nil
	}
	var linkCopy []LinkCellLineIDs
	if r.LinkLine != nil {
		linkCopy = make([]LinkCellLineIDs, len(r.LinkLine))
		for i, cell := range r.LinkLine {
			linkCopy[i] = cell.Clone()
		}
	}
	return &RowLineIDs{
		BeforeLink: cloneLineIDSlice(r.BeforeLink),
		LinkLine:   linkCopy,
		AfterLink:  cloneLineIDSlice(r.AfterLink),
	}
}

func cloneLineIDSlice(src []LineIDSet) []LineIDSet {
	if src == nil {
		return nil
	}
	dst := make([]LineIDSet, len(src))
	for i, set := range src {
		dst[i] = set.Clone()
	}
	return dst
}

// LinkCellLineIDs stores line identities for the six drawable segments of one
// link-line cell.
type LinkCellLineIDs struct {
	Vertical   LineIDSet
	Horizontal LineIDSet
	LeftFork   LineIDSet
	RightFork  LineIDSet
	LeftMerge  LineIDSet
	RightMerge LineIDSet
}

// Clone returns a deep copy of c.
func (c LinkCellLineIDs) Clone() LinkCellLineIDs {
	return LinkCellLineIDs{
		Vertical:   c.Vertical.Clone(),
		Horizontal: c.Horizontal.Clone(),
		LeftFork:   c.LeftFork.Clone(),
		RightFork:  c.RightFork.Clone(),
		LeftMerge:  c.LeftMerge.Clone(),
		RightMerge: c.RightMerge.Clone(),
	}
}

// LineIDContext describes the graph state supplied to a LineIDAllocator when
// choosing a line ID for one outgoing link.
type LineIDContext[N comparable] struct {
	// Node is the node being shaped.
	Node N

	// Target is the outgoing link (direct, indirect, or anonymous).
	Target Link[N]

	// LinkCount is the total number of outgoing links on the current row.
	LinkCount int

	// NodeColumn is the current node's column in this row.
	NodeColumn int

	// TargetColumn is the selected target column before final trimming.
	TargetColumn int

	// BeforeLink holds incoming line IDs at the start of this row.
	BeforeLink []LineIDSet

	// ColumnLineIDs holds current column IDs after releasing the node's
	// incoming lines and allocating earlier links in this row.
	ColumnLineIDs []LineIDSet

	// AllocatedLineIDs is the union of ColumnLineIDs.
	AllocatedLineIDs LineIDSet
}

// LineIDAllocator selects a non-negative line ID for each outgoing link.
type LineIDAllocator[N comparable] func(ctx *LineIDContext[N]) int

// ColorRulePresets provides the three built-in allocation rule presets from
// sapling-renderdag v0.4.2:
//   - index 0: reuse target IDs, then unused incoming IDs, then the lowest free ID.
//   - index 1: continue incoming IDs and cycle through free IDs for new lines.
//   - index 2: use the node column for single-link rows, the target column otherwise.
var ColorRulePresets = [3]string{
	"target,incoming,free",
	"incoming,next-free",
	"single:node-lane,lane",
}

type ruleCondition uint8

const (
	ruleConditionAlways ruleCondition = iota
	ruleConditionSingle
	ruleConditionNotSingle
)

type ruleSource uint8

const (
	ruleSourceTarget ruleSource = iota
	ruleSourceIncoming
	ruleSourceFree
	ruleSourceNextFree
	ruleSourceLane
	ruleSourceNodeLane
)

type colorRule struct {
	condition ruleCondition
	source    ruleSource
}

// BuildLineIDAllocatorFromRules parses a comma-separated priority list of
// "[COND:]SOURCE" rules and returns a LineIDAllocator restricted to
// [0, lineIDCount).
//
// Supported conditions are "single" (LinkCount == 1) and "!single"
// (LinkCount != 1). Supported sources are "target", "incoming", "free",
// "next-free", "lane", and "node-lane".
//
// It returns an error when lineIDCount is not positive or when any rule token
// is empty or invalid.
func BuildLineIDAllocatorFromRules[N comparable](rules string, lineIDCount int) (LineIDAllocator[N], error) {
	if lineIDCount <= 0 {
		return nil, fmt.Errorf("renderdag: lineIDCount must be positive, got %d", lineIDCount)
	}
	parsed, err := parseColorRules(rules)
	if err != nil {
		return nil, err
	}

	var cursor atomic.Int64
	cursor.Store(int64(lineIDCount - 1))

	return func(ctx *LineIDContext[N]) int {
		for _, rule := range parsed {
			if !ruleMatches(rule.condition, ctx.LinkCount) {
				continue
			}
			if id, ok := evalRuleSource(rule.source, ctx, lineIDCount, &cursor); ok {
				return id
			}
		}
		return 0
	}, nil
}

func parseColorRules(rules string) ([]colorRule, error) {
	parts := strings.Split(rules, ",")
	parsed := make([]colorRule, 0, len(parts))
	for _, raw := range parts {
		text := strings.TrimSpace(raw)
		if text == "" {
			return nil, fmt.Errorf("renderdag: empty color rule in %q", rules)
		}
		cond := ruleConditionAlways
		sourceText := text
		if condText, rest, hasColon := strings.Cut(text, ":"); hasColon {
			switch condText {
			case "single":
				cond = ruleConditionSingle
			case "!single":
				cond = ruleConditionNotSingle
			default:
				return nil, fmt.Errorf("renderdag: invalid color rule condition %q", condText)
			}
			sourceText = rest
		}
		var source ruleSource
		switch sourceText {
		case "target":
			source = ruleSourceTarget
		case "incoming":
			source = ruleSourceIncoming
		case "free":
			source = ruleSourceFree
		case "next-free":
			source = ruleSourceNextFree
		case "lane":
			source = ruleSourceLane
		case "node-lane":
			source = ruleSourceNodeLane
		default:
			return nil, fmt.Errorf("renderdag: invalid color rule source %q", sourceText)
		}
		parsed = append(parsed, colorRule{
			condition: cond,
			source:    source,
		})
	}
	return parsed, nil
}

func ruleMatches(cond ruleCondition, linkCount int) bool {
	switch cond {
	case ruleConditionAlways:
		return true
	case ruleConditionSingle:
		return linkCount == 1
	case ruleConditionNotSingle:
		return linkCount != 1
	default:
		return false
	}
}

func evalRuleSource[N comparable](source ruleSource, ctx *LineIDContext[N], lineIDCount int, cursor *atomic.Int64) (int, bool) {
	switch source {
	case ruleSourceTarget:
		id, ok := ctx.ColumnLineIDs[ctx.TargetColumn].First()
		if ok && id < lineIDCount {
			return id, true
		}
		return 0, false
	case ruleSourceIncoming:
		for id := range ctx.BeforeLink[ctx.NodeColumn].All() {
			if id >= lineIDCount {
				break
			}
			if !ctx.AllocatedLineIDs.Contains(id) {
				return id, true
			}
		}
		return 0, false
	case ruleSourceFree:
		for id := range lineIDCount {
			if !ctx.AllocatedLineIDs.Contains(id) {
				return id, true
			}
		}
		return 0, false
	case ruleSourceNextFree:
		previous := int(cursor.Load())
		start := 0
		if previous+1 != lineIDCount {
			start = previous + 1
		}
		for id := start; id < lineIDCount; id++ {
			if !ctx.AllocatedLineIDs.Contains(id) {
				cursor.Store(int64(id))
				return id, true
			}
		}
		for id := range start {
			if !ctx.AllocatedLineIDs.Contains(id) {
				cursor.Store(int64(id))
				return id, true
			}
		}
		return 0, false
	case ruleSourceLane:
		return ctx.TargetColumn % lineIDCount, true
	case ruleSourceNodeLane:
		return ctx.NodeColumn % lineIDCount, true
	default:
		return 0, false
	}
}

type coloringState struct {
	columnIDs []LineIDSet
}

type rowColoring struct {
	nodeColumn        int
	beforeLink        []LineIDSet
	connections       []LineIDSet
	headLineID        int
	hasHeadLineID     bool
	movedTargetColumn int
	hasMovedTarget    bool
}

func (s *coloringState) allocatedLineIDs() LineIDSet {
	var allocated LineIDSet
	for _, ids := range s.columnIDs {
		allocated.UnionWith(ids)
	}
	return allocated
}

func (s *coloringState) beginRow(width, nodeColumn int) rowColoring {
	s.columnIDs = growLineIDSlice(s.columnIDs, width)
	beforeLink := cloneLineIDSlice(s.columnIDs)
	s.columnIDs[nodeColumn] = LineIDSet{}
	return rowColoring{
		nodeColumn:  nodeColumn,
		beforeLink:  beforeLink,
		connections: make([]LineIDSet, width),
	}
}

func (s *coloringState) addTarget(row *rowColoring, index int, allocate func(beforeLink, columnIDs []LineIDSet, allocated LineIDSet) int) {
	width := max(len(s.columnIDs), index+1)
	s.columnIDs = growLineIDSlice(s.columnIDs, width)
	row.beforeLink = growLineIDSlice(row.beforeLink, width)
	row.connections = growLineIDSlice(row.connections, width)

	allocated := s.allocatedLineIDs()
	id := allocate(row.beforeLink, s.columnIDs, allocated)
	ids := LineIDSetOf(id)
	if !row.hasHeadLineID {
		row.headLineID = id
		row.hasHeadLineID = true
	}
	s.columnIDs[index].UnionWith(ids)
	row.connections[index].UnionWith(ids)
}

func (s *coloringState) moveTarget(row *rowColoring, targetColumn int) {
	s.columnIDs[row.nodeColumn], s.columnIDs[targetColumn] = s.columnIDs[targetColumn], s.columnIDs[row.nodeColumn]
	row.connections[row.nodeColumn], row.connections[targetColumn] = row.connections[targetColumn], row.connections[row.nodeColumn]
	row.movedTargetColumn = targetColumn
	row.hasMovedTarget = true
}

func (s *coloringState) finishRowWithKinds(row *rowColoring, linkLine []LinkCell, columnCount int, keep func(int) bool) *RowLineIDs {
	var linkIDs []LinkCellLineIDs
	if linkLine != nil {
		linkIDs = row.linkLineIDs(linkLine)
	}
	// Populate an entry node's ID only after all its outgoing links have
	// been allocated so every allocator call observes the same incoming snapshot.
	if row.beforeLink[row.nodeColumn].IsEmpty() && row.hasHeadLineID {
		row.beforeLink[row.nodeColumn] = LineIDSetOf(row.headLineID)
	}
	// Snapshot before clearing anonymous targets and trimmed columns.
	afterLink := cloneLineIDSlice(s.columnIDs)
	if columnCount < len(s.columnIDs) {
		s.columnIDs = s.columnIDs[:columnCount]
	}
	for i := range s.columnIDs {
		if !keep(i) {
			s.columnIDs[i] = LineIDSet{}
		}
	}
	return &RowLineIDs{
		BeforeLink: row.beforeLink,
		LinkLine:   linkIDs,
		AfterLink:  afterLink,
	}
}

func (r *rowColoring) linkLineIDs(line []LinkCell) []LinkCellLineIDs {
	ids := make([]LinkCellLineIDs, len(line))
	for i, cell := range line {
		if i != r.nodeColumn && cell.Intersects(LinkCellVertical) {
			ids[i].Vertical = r.beforeLink[i].Clone()
		}
	}
	for i, conn := range r.connections {
		if conn.IsEmpty() {
			continue
		}
		switch {
		case i < r.nodeColumn:
			ids[i].RightFork.UnionWith(conn)
			ids[r.nodeColumn].LeftMerge.UnionWith(conn)
			for j := i + 1; j < r.nodeColumn; j++ {
				ids[j].Horizontal.UnionWith(conn)
			}
		case i > r.nodeColumn:
			ids[i].LeftFork.UnionWith(conn)
			ids[r.nodeColumn].RightMerge.UnionWith(conn)
			for j := r.nodeColumn + 1; j < i; j++ {
				ids[j].Horizontal.UnionWith(conn)
			}
		default:
			ids[i].Vertical.UnionWith(conn)
		}
	}
	if r.hasMovedTarget {
		targetCol := r.movedTargetColumn
		conn := r.beforeLink[targetCol]
		if conn.IsEmpty() {
			// A reserved target has no incoming line; use the new connection.
			conn = r.connections[r.nodeColumn]
		}
		ids[r.nodeColumn].RightFork.UnionWith(conn)
		ids[targetCol].LeftMerge.UnionWith(conn)
		for j := r.nodeColumn + 1; j < targetCol; j++ {
			ids[j].Horizontal.UnionWith(conn)
		}
	}
	return ids
}

func growLineIDSlice(slice []LineIDSet, width int) []LineIDSet {
	if len(slice) >= width {
		return slice
	}
	return append(slice, make([]LineIDSet, width-len(slice))...)
}

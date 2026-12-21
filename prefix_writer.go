// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"strings"
	"unicode/utf8"
)

const (
	decEnter = "\x1b(0"
	decExit  = "\x1b(B"
)

type continuationStage struct {
	kind    PrefixLineKind
	columns []PadCell
}

func continuationLines[N comparable](row *RowShape[N]) []continuationStage {
	stages := make([]continuationStage, 0, 2)
	if row.HasIndirectLink() {
		stages = append(stages, continuationStage{
			kind:    PrefixLineKindContinuation,
			columns: row.ContinuationLine,
		})
	}
	postCols := row.ContinuationLine
	if row.Style.DashStyle == DashStyleOnce {
		postCols = row.PostContinuationLine()
	}
	stages = append(stages, continuationStage{
		kind:    PrefixLineKindPostContinuation,
		columns: postCols,
	})
	return stages
}

// stripDEC splits DEC special-graphics shift escapes from drawable text.
func stripDEC(text string) (prefix, body, suffix string) {
	if inner, ok := strings.CutPrefix(text, decEnter); ok {
		if stripped, hasEnd := strings.CutSuffix(inner, decExit); hasEnd {
			return decEnter, stripped, decExit
		}
	}
	return "", text, ""
}

// splitGlyph separates a glyph entry into optional DEC prefix, single column
// rune, trailing spacing/connector fill, and optional DEC suffix.
func splitGlyph(text string) (prefix, column, fill, suffix string) {
	prefix, body, suffix := stripDEC(text)
	_, size := utf8.DecodeRuneInString(body)
	if size == 0 || size >= len(body) {
		return prefix, body, "", suffix
	}
	return prefix, body[:size], body[size:], suffix
}

type linkSegmentRef struct {
	index    int
	segments LinkCell
}

type prefixWriter struct {
	lineIDs *RowLineIDs
}

func newPrefixWriter[N comparable](row *RowShape[N]) prefixWriter {
	return prefixWriter{lineIDs: row.LineIDs}
}

func (w prefixWriter) isPlain() bool {
	return w.lineIDs == nil
}

func (w prefixWriter) writeColumn(index int, kind PrefixLineKind, text string, out *PrefixLine) {
	if w.lineIDs != nil {
		var cols []LineIDSet
		switch kind {
		case PrefixLineKindPreNode, PrefixLineKindNode, PrefixLineKindPostNode:
			cols = w.lineIDs.BeforeLink
		case PrefixLineKindSeparator, PrefixLineKindLink, PrefixLineKindTerm,
			PrefixLineKindContinuation, PrefixLineKindPostContinuation, PrefixLineKindUnspecified:
			cols = w.lineIDs.AfterLink
		default:
			cols = w.lineIDs.AfterLink
		}
		id, hasID := cols[index].First()
		w.writeText(text, id, hasID, out)
		return
	}
	w.writePlain(text, out)
}

func (w prefixWriter) pushColumn(line *PrefixLine, index int, text string) {
	w.writeColumn(index, line.Kind, text, line)
}

func (w prefixWriter) writePlain(text string, out *PrefixLine) {
	appendPrefixPart(text, 0, false, out)
}

func (w prefixWriter) writeJunction(index int, segments LinkCell, text string, out *PrefixLine) {
	w.writeLinks([]linkSegmentRef{{index: index, segments: segments}}, true, text, out)
}

func (w prefixWriter) writeLink(index int, segments LinkCell, text string, out *PrefixLine) {
	w.writeLinks([]linkSegmentRef{{index: index, segments: segments}}, false, text, out)
}

func (w prefixWriter) writeJunctionRune(index int, segments LinkCell, r rune, out *PrefixLine) {
	w.writeRune([]linkSegmentRef{{index: index, segments: segments}}, true, r, out)
}

func (w prefixWriter) writeLinkRune(index int, segments LinkCell, r rune, out *PrefixLine) {
	w.writeLinksRune([]linkSegmentRef{{index: index, segments: segments}}, r, out)
}

func (w prefixWriter) writeLinksRune(parts []linkSegmentRef, r rune, out *PrefixLine) {
	w.writeRune(parts, false, r, out)
}

func (w prefixWriter) writeRune(parts []linkSegmentRef, junction bool, r rune, out *PrefixLine) {
	text := string(r)
	if w.isPlain() || r == ' ' {
		w.writePlain(text, out)
		return
	}
	w.writeLinks(parts, junction, text, out)
}

func (w prefixWriter) writeLinks(parts []linkSegmentRef, junction bool, text string, out *PrefixLine) {
	if w.lineIDs != nil && w.lineIDs.LinkLine != nil {
		cells := w.lineIDs.LinkLine
		// A terminal character carries a single foreground color even at an
		// intersection; prefer any drawn vertical segment first.
		for _, part := range parts {
			if part.segments.Intersects(LinkCellVertical) {
				if id, ok := cells[part.index].Vertical.First(); ok {
					w.writeText(text, id, true, out)
					return
				}
			}
		}

		var chosen int
		hasChosen := false
		choose := func(set LineIDSet) {
			if id, ok := set.First(); ok {
				if !hasChosen || id < chosen {
					chosen = id
					hasChosen = true
				}
			}
		}

		for _, part := range parts {
			cell := cells[part.index]
			if part.segments.Intersects(LinkCellHorizontal) && !junction {
				choose(cell.Horizontal)
			}
			if part.segments.Intersects(LinkCellLeftFork) {
				choose(cell.LeftFork)
			}
			if part.segments.Intersects(LinkCellRightFork) {
				choose(cell.RightFork)
			}
			if part.segments.Intersects(LinkCellLeftMerge) {
				choose(cell.LeftMerge)
			}
			if part.segments.Intersects(LinkCellRightMerge) {
				choose(cell.RightMerge)
			}
		}

		if junction && !hasChosen {
			// Junctions prefer local fork/merge IDs over a passing horizontal line.
			for _, part := range parts {
				if part.segments.Intersects(LinkCellHorizontal) {
					choose(cells[part.index].Horizontal)
				}
			}
		}

		w.writeText(text, chosen, hasChosen, out)
		return
	}
	w.writePlain(text, out)
}

func (w prefixWriter) writeText(text string, id int, hasID bool, out *PrefixLine) {
	if !hasID {
		w.writePlain(text, out)
		return
	}
	// Character-set switches and flanking spaces carry no line identity.
	prefix, inner, suffix := stripDEC(text)
	trimmedLeft := strings.TrimLeft(inner, " ")
	leading := len(inner) - len(trimmedLeft)
	body := strings.TrimRight(trimmedLeft, " ")

	w.writePlain(prefix, out)
	w.writePlain(inner[:leading], out)
	appendPrefixPart(body, id, true, out)
	w.writePlain(inner[leading+len(body):], out)
	w.writePlain(suffix, out)
}

func appendPrefixPart(text string, id int, hasID bool, out *PrefixLine) {
	if text == "" {
		return
	}
	if n := len(out.Parts); n > 0 {
		last := &out.Parts[n-1]
		if last.Kind == PrefixPartKindText && last.HasLineID == hasID && last.LineID == id {
			last.Text += text
			return
		}
	}
	out.Parts = append(out.Parts, PrefixPart{
		Kind:      PrefixPartKindText,
		Text:      text,
		LineID:    id,
		HasLineID: hasID,
	})
}

// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"iter"
	"slices"
	"strings"
	"unicode"
)

// TextFormatter is stage 3 of the rendering pipeline. It fills node-glyph
// slots, attaches multi-line messages, enforces minimum row height, and tracks
// blank separators between consecutive single-line disconnected rows.
type TextFormatter struct {
	queuedPadLine     []TextFragment
	rowHeight         int
	linkLinePlacement LinkLinePlacement
	textGap           string
}

// NewTextFormatter creates a TextFormatter with default placement
// (LinkLinePlacementTop) and a single-space text gap.
func NewTextFormatter() *TextFormatter {
	return &TextFormatter{
		linkLinePlacement: LinkLinePlacementTop,
		textGap:           " ",
	}
}

// WithLinkLinePlacement selects where extra padding lines appear relative to
// the node line and link line. Unspecified defaults to LinkLinePlacementTop.
func (f *TextFormatter) WithLinkLinePlacement(placement LinkLinePlacement) *TextFormatter {
	if placement == LinkLinePlacementUnspecified {
		placement = LinkLinePlacementTop
	}
	f.linkLinePlacement = placement
	return f
}

// WithTextGap sets the number of additional spaces placed between the graph
// prefix and message text. Negative values are treated as zero.
func (f *TextFormatter) WithTextGap(textGap int) *TextFormatter {
	if textGap < 0 {
		textGap = 0
	}
	f.textGap = strings.Repeat(" ", textGap)
	return f
}

// NextText renders one row into a single string with trailing newlines on each
// emitted line.
func (f *TextFormatter) NextText(prefixLines []PrefixLine, separatorLine bool, glyph, message string, minRowHeight int) string {
	var out strings.Builder
	f.WriteNextText(&out, prefixLines, separatorLine, glyph, message, minRowHeight)
	return out.String()
}

// WriteNextText appends one formatted row directly into out.
func (f *TextFormatter) WriteNextText(out *strings.Builder, prefixLines []PrefixLine, separatorLine bool, glyph, message string, minRowHeight int) {
	lines := f.NextLines(prefixLines, separatorLine, glyph, message, minRowHeight)
	for _, line := range lines {
		for _, frag := range line {
			out.WriteString(frag.Text)
		}
		out.WriteByte('\n')
	}
}

// NextLines renders one row into slices of typed TextFragment values, one
// slice per output line. Newline terminators are implied by slice boundaries.
func (f *TextFormatter) NextLines(prefixLines []PrefixLine, separatorLine bool, glyph, message string, minRowHeight int) [][]TextFragment {
	var out [][]TextFragment
	rawLines := splitMessageLines(message)
	totalLines := max(len(rawLines), minRowHeight)
	msgIdx := 0

	nextMessage := func() (string, bool) {
		if msgIdx >= totalLines {
			return "", false
		}
		var text string
		if msgIdx < len(rawLines) {
			text = rawLines[msgIdx]
		}
		msgIdx++
		return text, true
	}

	extraMessageLines := 0
	if f.linkLinePlacement == LinkLinePlacementBottom {
		fixedLines := 0
		for _, line := range prefixLines {
			if !line.Kind.IsRepeatable() {
				fixedLines++
			}
		}
		if totalLines > fixedLines {
			extraMessageLines = totalLines - fixedLines
		}
	}

	f.beginRow(&out, separatorLine)

	var repeatable *PrefixLine
	hasTermRow := false
	for i := range prefixLines {
		prefixLine := &prefixLines[i]
		// Text starts at the node; extra lines precede links only for Bottom.
		if prefixLine.Kind == PrefixLineKindPreNode {
			continue
		}
		if prefixLine.Kind == PrefixLineKindPostNode {
			if extraMessageLines > 0 {
				frags := prefixToFragments(prefixLine, glyph)
				for range extraMessageLines {
					msg, ok := nextMessage()
					if !ok {
						break
					}
					f.pushLine(&out, frags, msg, true)
				}
			}
			continue
		}
		if prefixLine.Kind.IsRepeatable() {
			repeatable = prefixLine
			continue
		}
		if prefixLine.Kind == PrefixLineKindTerm {
			hasTermRow = true
		}
		frags := prefixToFragments(prefixLine, glyph)
		msg, hasMsg := nextMessage()
		f.pushLine(&out, frags, msg, hasMsg)
	}

	if repeatable != nil {
		frags := prefixToFragments(repeatable, glyph)
		emitted := false
		for {
			msg, ok := nextMessage()
			if !ok {
				break
			}
			f.pushLine(&out, frags, msg, true)
			emitted = true
		}
		if !emitted && hasTermRow {
			f.queuedPadLine = frags
		}
	}

	return out
}

// NextFragments yields all typed TextFragment values for one row, ending each
// line with a FragmentKindNewline fragment. The full row state is updated
// before iteration begins so early termination cannot corrupt subsequent rows.
func (f *TextFormatter) NextFragments(prefixLines []PrefixLine, separatorLine bool, glyph, message string, minRowHeight int) iter.Seq[TextFragment] {
	lines := f.NextLines(prefixLines, separatorLine, glyph, message, minRowHeight)
	return func(yield func(TextFragment) bool) {
		for _, line := range lines {
			for _, frag := range line {
				if !yield(frag) {
					return
				}
			}
			if !yield(TextFragment{Text: "\n", Kind: FragmentKindNewline}) {
				return
			}
		}
	}
}

func (f *TextFormatter) beginRow(out *[][]TextFragment, separatorLine bool) {
	if f.queuedPadLine != nil {
		queued := f.queuedPadLine
		f.queuedPadLine = nil
		f.pushLine(out, queued, "", false)
	}
	if separatorLine && f.rowHeight == 1 {
		*out = append(*out, nil)
	}
	f.rowHeight = 0
}

func (f *TextFormatter) pushLine(out *[][]TextFragment, prefix []TextFragment, message string, hasMessage bool) {
	var line []TextFragment
	trimmedMsg := ""
	if hasMessage {
		trimmedMsg = trimEndSpace(message)
	}

	if trimmedMsg != "" {
		for _, frag := range prefix {
			if frag.Text != "" {
				line = append(line, frag)
			}
		}
		if f.textGap != "" {
			line = append(line, TextFragment{
				Text: f.textGap,
				Kind: FragmentKindPadding,
			})
		}
		line = append(line, TextFragment{
			Text: trimmedMsg,
			Kind: FragmentKindMessage,
		})
	} else {
		lastVisible := -1
		for i, p := range slices.Backward(prefix) {
			if trimEndSpace(p.Text) != "" {
				lastVisible = i
				break
			}
		}
		if lastVisible >= 0 {
			for i := 0; i <= lastVisible; i++ {
				frag := prefix[i]
				if i == lastVisible {
					frag.Text = trimEndSpace(frag.Text)
				}
				if frag.Text != "" {
					line = append(line, frag)
				}
			}
		}
	}

	*out = append(*out, line)
	f.rowHeight++
}

func prefixToFragments(prefixLine *PrefixLine, glyph string) []TextFragment {
	frags := make([]TextFragment, len(prefixLine.Parts))
	for i, part := range prefixLine.Parts {
		if part.Kind == PrefixPartKindNodeGlyph {
			frags[i] = TextFragment{
				Text: glyph,
				Kind: FragmentKindNodeGlyph,
			}
			continue
		}
		kind := FragmentKindGraph
		if strings.Trim(part.Text, " ") == "" {
			kind = FragmentKindPadding
		}
		frags[i] = TextFragment{
			Text:      part.Text,
			Kind:      kind,
			LineID:    part.LineID,
			HasLineID: part.HasLineID,
		}
	}
	return frags
}

// splitMessageLines matches Rust's str::lines(): an empty string yields zero
// lines, both "\n" and "\r\n" terminate lines, and a trailing newline does not
// produce an extra empty line.
func splitMessageLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(s, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	return lines
}

func trimEndSpace(s string) string {
	return strings.TrimRightFunc(s, unicode.IsSpace)
}

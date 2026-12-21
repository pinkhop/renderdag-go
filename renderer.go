// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"iter"
	"strings"
)

type displayWidthSizer interface {
	DisplayWidth(columns, columnSpacing, textGap int) int
}

// TextRenderer is a convenience wrapper that runs all three stages of the
// rendering pipeline: RowShaper, PrefixLineRenderer, and TextFormatter.
type TextRenderer[N comparable] struct {
	shaper      *RowShaper[N]
	prefixLines PrefixLineRenderer[N]
	formatter   *TextFormatter
}

// NewTextRenderer creates a TextRenderer using curved Unicode box-drawing
// glyphs and default options.
func NewTextRenderer[N comparable]() *TextRenderer[N] {
	return NewTextRendererWithPrefixLines(NewBoxDrawingRenderer[N]())
}

// NewTextRendererWithPrefixLines creates a TextRenderer using prefixLines and
// default options. If prefixLines is nil, it falls back to curved Unicode
// box-drawing glyphs.
func NewTextRendererWithPrefixLines[N comparable](prefixLines PrefixLineRenderer[N]) *TextRenderer[N] {
	if prefixLines == nil {
		prefixLines = NewBoxDrawingRenderer[N]()
	}
	return &TextRenderer[N]{
		shaper:      NewRowShaper[N](),
		prefixLines: prefixLines,
		formatter:   NewTextFormatter(),
	}
}

// WithLineIDAllocator configures line-identity tracking before the first row
// is rendered. Pass nil to disable tracking.
func (r *TextRenderer[N]) WithLineIDAllocator(allocator LineIDAllocator[N]) *TextRenderer[N] {
	r.shaper.WithLineIDAllocator(allocator)
	return r
}

// Configure updates renderer options in place and synchronizes stage-3
// text-gap and link-line-placement settings.
func (r *TextRenderer[N]) Configure(configure func(opts *Options)) *TextRenderer[N] {
	opts := r.shaper.Options()
	if configure != nil {
		configure(&opts)
	}
	opts = normalizeOptions(opts)
	r.shaper.SetOptions(opts)
	r.formatter.
		WithTextGap(opts.Style.TextGap).
		WithLinkLinePlacement(opts.Style.LinkLinePlacement)
	return r
}

// Options returns the current Options configured on r.
func (r *TextRenderer[N]) Options() Options {
	return r.shaper.Options()
}

// Reserve reserves a column for node before it is rendered.
func (r *TextRenderer[N]) Reserve(node N) {
	r.shaper.Reserve(node)
}

// Width returns the display width of the graph prefix (including text gap) for
// the given optional next node and outgoing links when using a built-in prefix
// renderer. For custom PrefixLineRenderer implementations that do not expose
// DisplayWidth(columns, columnSpacing, textGap int) int, it returns the raw
// column count from RowShaper.Width.
func (r *TextRenderer[N]) Width(node *N, links []Link[N]) int {
	columns := r.shaper.Width(node, links)
	if sizer, ok := r.prefixLines.(displayWidthSizer); ok {
		style := r.shaper.Options().Style
		return sizer.DisplayWidth(columns, style.ColumnSpacing, style.TextGap)
	}
	return columns
}

// NextText renders the next node row into a string.
func (r *TextRenderer[N]) NextText(node N, links []Link[N], glyph, message string) string {
	var out strings.Builder
	r.WriteNextText(&out, node, links, glyph, message)
	return out.String()
}

// WriteNextText appends the next rendered node row into out.
func (r *TextRenderer[N]) WriteNextText(out *strings.Builder, node N, links []Link[N], glyph, message string) {
	rowShape := r.shaper.NextRowShape(node, links)
	prefixLines := r.prefixLines.NextPrefixLines(&rowShape)
	r.formatter.WriteNextText(out, prefixLines, rowShape.SeparatorLine, glyph, message, r.shaper.Options().MinRowHeight)
}

// NextLines renders the next node row into slices of typed TextFragment values,
// one slice per output line.
func (r *TextRenderer[N]) NextLines(node N, links []Link[N], glyph, message string) [][]TextFragment {
	rowShape := r.shaper.NextRowShape(node, links)
	prefixLines := r.prefixLines.NextPrefixLines(&rowShape)
	return r.formatter.NextLines(prefixLines, rowShape.SeparatorLine, glyph, message, r.shaper.Options().MinRowHeight)
}

// NextFragments renders the next node row and streams its typed TextFragment
// values, ending each line with a FragmentKindNewline fragment.
func (r *TextRenderer[N]) NextFragments(node N, links []Link[N], glyph, message string) iter.Seq[TextFragment] {
	rowShape := r.shaper.NextRowShape(node, links)
	prefixLines := r.prefixLines.NextPrefixLines(&rowShape)
	return r.formatter.NextFragments(prefixLines, rowShape.SeparatorLine, glyph, message, r.shaper.Options().MinRowHeight)
}

// NextPrefixLines advances stages 1 and 2 and returns the resulting prefix
// lines without attaching glyph or message text.
func (r *TextRenderer[N]) NextPrefixLines(node N, links []Link[N]) []PrefixLine {
	rowShape := r.shaper.NextRowShape(node, links)
	return r.prefixLines.NextPrefixLines(&rowShape)
}

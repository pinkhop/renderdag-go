// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

// Command basic renders the same four-ticket branch and diamond join across
// every built-in renderer style.
package main

import (
	"fmt"

	"github.com/pinkhop/renderdag-go"
)

func renderDiamond(renderer *renderdag.TextRenderer[string], glyph string) string {
	return renderer.NextText(
		"NP-5gg65a",
		[]renderdag.Link[string]{
			renderdag.Direct("NP-xgxm8k"),
			renderdag.Direct("NP-cqsrp4"),
			renderdag.Direct("NP-a5jkzt"),
		},
		glyph,
		"NP-5gg65a",
	) +
		renderer.NextText("NP-a5jkzt", nil, glyph, "NP-a5jkzt") +
		renderer.NextText(
			"NP-cqsrp4",
			[]renderdag.Link[string]{renderdag.Direct("NP-xgxm8k")},
			glyph,
			"NP-cqsrp4",
		) +
		renderer.NextText("NP-xgxm8k", nil, glyph, "NP-xgxm8k")
}

func main() {
	variants := []struct {
		title    string
		renderer *renderdag.TextRenderer[string]
		glyph    string
	}{
		{
			title:    "BoxDrawing (Curved, default)",
			renderer: renderdag.NewTextRenderer[string](),
			glyph:    "●",
		},
		{
			title:    "BoxDrawing (Curved, MinRowHeight: 1)",
			renderer: renderdag.NewTextRenderer[string]().Configure(func(opts *renderdag.Options) { opts.MinRowHeight = 1 }),
			glyph:    "●",
		},
		{
			title:    "BoxDrawing (Square)",
			renderer: renderdag.NewTextRendererWithPrefixLines(renderdag.NewBoxDrawingRenderer[string]().WithSquareGlyphs()),
			glyph:    "●",
		},
		{
			title:    "ASCII (Compact)",
			renderer: renderdag.NewTextRendererWithPrefixLines(renderdag.NewASCIIRenderer[string]()),
			glyph:    "o",
		},
		{
			title:    "ASCIILarge (Expanded)",
			renderer: renderdag.NewTextRendererWithPrefixLines(renderdag.NewASCIILargeRenderer[string]()).Configure(func(opts *renderdag.Options) { opts.MinRowHeight = 3 }),
			glyph:    "o",
		},
	}

	prevEndedBlank := false
	for i, variant := range variants {
		if i > 0 && !prevEndedBlank {
			fmt.Println()
		}
		fmt.Printf("=== %s ===\n", variant.title)
		rendered := renderDiamond(variant.renderer, variant.glyph)
		fmt.Print(rendered)
		prevEndedBlank = len(rendered) >= 2 && rendered[len(rendered)-2:] == "\n\n"
	}
}

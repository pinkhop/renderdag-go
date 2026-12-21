// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

// Command colored demonstrates per-edge ANSI styling using
// BuildLineIDAllocatorFromRules and typed NextFragments across all three
// built-in ColorRulePresets.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/pinkhop/renderdag-go"
)

const ansiReset = "\x1b[0m"

var railPalette = []string{
	"\x1b[38;5;75m",  // blue
	"\x1b[38;5;114m", // green
	"\x1b[38;5;215m", // orange
	"\x1b[38;5;176m", // magenta
	"\x1b[38;5;80m",  // cyan
	"\x1b[38;5;203m", // red
}

func renderColoredGraph(preset string) (string, error) {
	allocator, err := renderdag.BuildLineIDAllocatorFromRules[string](preset, len(railPalette))
	if err != nil {
		return "", err
	}
	renderer := renderdag.NewTextRenderer[string]().
		WithLineIDAllocator(allocator).
		Configure(func(opts *renderdag.Options) {
			opts.MinRowHeight = 1
		})

	rows := []struct {
		node    string
		links   []renderdag.Link[string]
		glyph   string
		message string
	}{
		{"release", []renderdag.Link[string]{renderdag.Direct("main"), renderdag.Direct("topic-a"), renderdag.Direct("topic-b")}, "◆", "release  merge v0.2 candidates"},
		{"topic-b", []renderdag.Link[string]{renderdag.Direct("base")}, "●", "topic-b  add CLI flags"},
		{"topic-a", []renderdag.Link[string]{renderdag.Direct("main")}, "●", "topic-a  refine layout spacing"},
		{"main", []renderdag.Link[string]{renderdag.Direct("base")}, "●", "main  update docs"},
		{"base", nil, "○", "base  initial commit"},
	}

	var out strings.Builder
	for _, row := range rows {
		for frag := range renderer.NextFragments(row.node, row.links, row.glyph, row.message) {
			switch frag.Kind {
			case renderdag.FragmentKindGraph:
				if frag.HasLineID {
					color := railPalette[frag.LineID%len(railPalette)]
					out.WriteString(color)
					out.WriteString(frag.Text)
					out.WriteString(ansiReset)
				} else {
					out.WriteString(frag.Text)
				}
			case renderdag.FragmentKindNodeGlyph:
				out.WriteString("\x1b[1;37m")
				out.WriteString(frag.Text)
				out.WriteString(ansiReset)
			case renderdag.FragmentKindPadding, renderdag.FragmentKindMessage, renderdag.FragmentKindNewline, renderdag.FragmentKindUnspecified:
				out.WriteString(frag.Text)
			}
		}
	}
	return out.String(), nil
}

func main() {
	for i, preset := range renderdag.ColorRulePresets {
		output, err := renderColoredGraph(preset)
		if err != nil {
			// Writing diagnostic output before exiting is best-effort; exit 1 follows immediately.
			_, _ = fmt.Fprintf(os.Stderr, "error building allocator for %q: %v\n", preset, err)
			os.Exit(1)
		}
		if i > 0 {
			fmt.Println()
		}
		fmt.Printf("=== ColorRulePresets[%d]: %q ===\n", i, preset)
		fmt.Print(output)
	}
}

// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

// Command vcs-log demonstrates rendering a newest-first commit history with
// multi-line messages, Indirect (elided) links, DashStyleOnce, Anonymous
// omitted targets, column reservation, and bottom link-line placement.
package main

import (
	"fmt"

	"github.com/pinkhop/renderdag-go"
)

func main() {
	renderer := renderdag.NewTextRenderer[string]().Configure(func(opts *renderdag.Options) {
		opts.MinRowHeight = 0
		opts.Style.DashStyle = renderdag.DashStyleOnce
		opts.Style.LinkLinePlacement = renderdag.LinkLinePlacementBottom
	})

	// Reserve a lane on the left for commit "main-0" so the feature branch
	// converges cleanly around it.
	renderer.Reserve("main-0")

	rows := []struct {
		id      string
		links   []renderdag.Link[string]
		glyph   string
		message string
	}{
		{
			id:    "feat-2",
			links: []renderdag.Link[string]{renderdag.Direct("feat-1"), renderdag.Anonymous[string]()},
			glyph: "@",
			message: "feat-2  add dark-mode token overrides\n" +
				"Author: alice@example.com\n" +
				"Status: draft pull request\n" +
				"Tests:  14 passed",
		},
		{
			id:      "feat-1",
			links:   []renderdag.Link[string]{renderdag.Indirect("main-0")},
			glyph:   "○",
			message: "feat-1  extract palette constants\n(3 intermediate commits elided)",
		},
		{
			id:      "hotfix-1",
			links:   []renderdag.Link[string]{renderdag.Direct("main-0")},
			glyph:   "◆",
			message: "hotfix-1  guard nil pointer in header layout",
		},
		{
			id:      "main-0",
			links:   nil,
			glyph:   "◆",
			message: "main-0  v1.4.0 release base",
		},
	}

	for _, row := range rows {
		fmt.Print(renderer.NextText(row.id, row.links, row.glyph, row.message))
	}
}

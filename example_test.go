// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag_test

import (
	"fmt"
	"slices"
	"strings"

	"github.com/pinkhop/renderdag-go"
)

func ExampleTextRenderer() {
	renderer := renderdag.NewTextRenderer[string]()
	fmt.Print(renderer.NextText("C", []renderdag.Link[string]{renderdag.Direct("B")}, "o", "C"))
	fmt.Print(renderer.NextText("B", []renderdag.Link[string]{renderdag.Direct("A")}, "o", "B"))
	fmt.Print(renderer.NextText("A", nil, "o", "A"))
	// Output:
	// o  C
	// │
	// o  B
	// │
	// o  A
}

func ExampleTextRenderer_ticketDependencies() {
	// Blocker-first ordering for a four-ticket branch and diamond join:
	// NP-5gg65a blocks NP-a5jkzt, NP-cqsrp4, and NP-xgxm8k;
	// NP-cqsrp4 also blocks NP-xgxm8k.
	renderer := renderdag.NewTextRenderer[string]()
	fmt.Print(renderer.NextText(
		"NP-5gg65a",
		[]renderdag.Link[string]{
			renderdag.Direct("NP-xgxm8k"),
			renderdag.Direct("NP-cqsrp4"),
			renderdag.Direct("NP-a5jkzt"),
		},
		"●",
		"NP-5gg65a",
	))
	fmt.Print(renderer.NextText("NP-a5jkzt", nil, "●", "NP-a5jkzt"))
	fmt.Print(renderer.NextText(
		"NP-cqsrp4",
		[]renderdag.Link[string]{renderdag.Direct("NP-xgxm8k")},
		"●",
		"NP-cqsrp4",
	))
	fmt.Print(renderer.NextText("NP-xgxm8k", nil, "●", "NP-xgxm8k"))
	// Output:
	// ●      NP-5gg65a
	// ├─┬─╮
	// │ │ ●  NP-a5jkzt
	// │ │
	// │ ●  NP-cqsrp4
	// ├─╯
	// ●  NP-xgxm8k
}

func ExampleTextRenderer_cycleBreaking() {
	// renderdag expects an acyclic row order where every link points to a
	// later row. Callers with potentially cyclic graphs can break back-edges
	// during topological ordering and annotate them on the node row.
	nodes := []string{"A", "B", "C"}
	edges := map[string][]string{
		"A": {"B"},
		"B": {"C"},
		"C": {"A"}, // Back-edge closing a cycle.
	}

	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int, len(nodes))
	acyclic := make(map[string][]string, len(nodes))
	backEdges := make(map[string][]string)
	var postOrder []string

	var visit func(n string)
	visit = func(n string) {
		state[n] = visiting
		for _, target := range edges[n] {
			if state[target] == visiting {
				backEdges[n] = append(backEdges[n], target)
				continue
			}
			acyclic[n] = append(acyclic[n], target)
			if state[target] == unvisited {
				visit(target)
			}
		}
		state[n] = visited
		postOrder = append(postOrder, n)
	}
	for _, n := range nodes {
		if state[n] == unvisited {
			visit(n)
		}
	}
	slices.Reverse(postOrder)

	renderer := renderdag.NewTextRenderer[string]().Configure(func(opts *renderdag.Options) {
		opts.MinRowHeight = 1
	})
	for _, node := range postOrder {
		links := make([]renderdag.Link[string], 0, len(acyclic[node]))
		for _, target := range acyclic[node] {
			links = append(links, renderdag.Direct(target))
		}
		label := node
		if cycle := backEdges[node]; len(cycle) > 0 {
			label = fmt.Sprintf("%s [cycle -> %s]", node, strings.Join(cycle, ", "))
		}
		fmt.Print(renderer.NextText(node, links, "●", label))
	}
	// Output:
	// ●  A
	// ●  B
	// ●  C [cycle -> A]
}

func ExampleTextRenderer_styledFragments() {
	allocator, err := renderdag.BuildLineIDAllocatorFromRules[string](renderdag.ColorRulePresets[0], 4)
	if err != nil {
		panic(err)
	}
	renderer := renderdag.NewTextRenderer[string]().
		WithLineIDAllocator(allocator).
		Configure(func(opts *renderdag.Options) {
			opts.MinRowHeight = 1
		})

	var out strings.Builder
	emit := func(node string, links []renderdag.Link[string], glyph, message string) {
		for frag := range renderer.NextFragments(node, links, glyph, message) {
			switch frag.Kind {
			case renderdag.FragmentKindGraph:
				if frag.HasLineID {
					// Writing to a strings.Builder never returns a non-nil error.
					_, _ = fmt.Fprintf(&out, "<c%d>%s</c%d>", frag.LineID, frag.Text, frag.LineID)
				} else {
					out.WriteString(frag.Text)
				}
			case renderdag.FragmentKindNodeGlyph:
				// Writing to a strings.Builder never returns a non-nil error.
				_, _ = fmt.Fprintf(&out, "[%s]", frag.Text)
			case renderdag.FragmentKindPadding, renderdag.FragmentKindMessage, renderdag.FragmentKindNewline, renderdag.FragmentKindUnspecified:
				out.WriteString(frag.Text)
			}
		}
	}

	emit("H", []renderdag.Link[string]{renderdag.Direct("A"), renderdag.Direct("B")}, "●", "H")
	emit("A", nil, "●", "A")
	emit("B", nil, "●", "B")
	fmt.Print(out.String())
	// Output:
	// [●]    H
	// <c0>├</c0><c1>─╮</c1>
	// [●] <c1>│</c1>  A
	//   [●]  B
}

func ExampleBoxDrawingRenderer_customGlyphs() {
	glyphs := renderdag.CurvedBoxDrawingGlyphs[string]()
	glyphs.Table[renderdag.GlyphDirect] = "┃ "
	renderer := renderdag.NewTextRendererWithPrefixLines(
		renderdag.NewBoxDrawingRendererWithGlyphs(glyphs),
	)
	fmt.Print(renderer.NextText("B", []renderdag.Link[string]{renderdag.Direct("A")}, "●", "B"))
	fmt.Print(renderer.NextText("A", nil, "●", "A"))
	// Output:
	// ●  B
	// ┃
	// ●  A
}

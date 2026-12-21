// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

// Command cycles demonstrates how callers handle graphs that may contain
// cycles: detect and break back-edges during topological sorting, feed the
// resulting acyclic stream into TextRenderer, and annotate broken edges on
// each node row.
package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/pinkhop/renderdag-go"
)

type visitState uint8

const (
	stateUnvisited visitState = iota
	stateVisiting
	stateVisited
)

func topologicalOrderWithoutCycles(nodes []string, edges map[string][]string) (order []string, acyclic map[string][]string, backEdges map[string][]string) {
	state := make(map[string]visitState, len(nodes))
	acyclic = make(map[string][]string, len(nodes))
	backEdges = make(map[string][]string)

	var visit func(node string)
	visit = func(node string) {
		state[node] = stateVisiting
		targets := slices.Clone(edges[node])
		slices.Sort(targets)
		for _, target := range targets {
			if state[target] == stateVisiting {
				backEdges[node] = append(backEdges[node], target)
				continue
			}
			acyclic[node] = append(acyclic[node], target)
			if state[target] == stateUnvisited {
				visit(target)
			}
		}
		state[node] = stateVisited
		order = append(order, node)
	}

	sortedNodes := slices.Clone(nodes)
	slices.Sort(sortedNodes)
	for _, node := range sortedNodes {
		if state[node] == stateUnvisited {
			visit(node)
		}
	}
	slices.Reverse(order)
	return order, acyclic, backEdges
}

func main() {
	nodes := []string{"NP-100", "NP-200", "NP-300", "NP-400"}
	edges := map[string][]string{
		"NP-100": {"NP-200", "NP-400"},
		"NP-200": {"NP-300"},
		"NP-300": {"NP-100", "NP-400"}, // NP-300 -> NP-100 closes a 3-node cycle.
		"NP-400": nil,
	}

	order, acyclic, backEdges := topologicalOrderWithoutCycles(nodes, edges)

	renderer := renderdag.NewTextRenderer[string]().Configure(func(opts *renderdag.Options) {
		opts.MinRowHeight = 1
	})
	for _, node := range order {
		links := make([]renderdag.Link[string], 0, len(acyclic[node]))
		for _, target := range acyclic[node] {
			links = append(links, renderdag.Direct(target))
		}
		label := node
		if broken := backEdges[node]; len(broken) > 0 {
			label = fmt.Sprintf("%s  [cycle -> %s]", node, strings.Join(broken, ", "))
		}
		fmt.Print(renderer.NextText(node, links, "●", label))
	}
}

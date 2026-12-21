// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

type fixtureDef struct {
	edges    map[string][]string
	messages map[string]string
	heads    []string
	reserve  []string
	indirect map[[2]string]bool
	missing  map[string]bool
	order    []string
}

type fixtureRow struct {
	node    string
	links   []Link[string]
	message string
}

func basicFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"C": {"B"},
			"B": {"A"},
			"A": nil,
		},
		heads: []string{"C"},
	}
}

func basicDisconnectedFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"D": {"C"},
			"C": nil,
			"B": nil,
			"A": nil,
		},
		heads: []string{"A", "B", "D"},
	}
}

func branchesAndMergesFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"W": {"V"},
			"V": {"R", "U"},
			"U": {"S", "T"},
			"T": {"E"},
			"S": nil,
			"R": {"Q"},
			"Q": {"K", "P"},
			"P": {"M", "O"},
			"O": {"N"},
			"N": {"F", "J"},
			"M": {"L"},
			"L": {"H"},
			"K": {"J"},
			"J": {"I"},
			"I": {"H"},
			"H": {"G"},
			"G": {"D", "F"},
			"F": {"E"},
			"E": {"B"},
			"D": {"C"},
			"C": {"B"},
			"B": {"A"},
			"A": nil,
		},
		heads: []string{"W"},
	}
}

func octopusBranchAndMergeFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"J": {"F", "H", "I"},
			"I": {"D"},
			"H": {"C", "D", "E", "F", "G"},
			"G": {"B"},
			"E": {"B"},
			"D": {"A", "B"},
			"C": {"B"},
			"F": {"B"},
			"B": {"A"},
			"A": nil,
		},
		heads: []string{"J"},
	}
}

func reservedColumnFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"Z": {"Y"},
			"Y": {"X"},
			"X": {"G"},
			"W": {"G"},
			"G": {"F"},
			"F": {"C", "E"},
			"E": {"D"},
			"D": nil,
			"C": {"B"},
			"B": {"A"},
			"A": nil,
		},
		heads:   []string{"W", "Z"},
		reserve: []string{"G"},
	}
}

func indirectLinksFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"Z": {"Y"},
			"Y": {"F"},
			"F": {"E"},
			"X": {"E"},
			"W": {"E"},
			"E": {"D"},
			"D": {"B", "C"},
			"C": {"A"},
			"B": {"A"},
			"A": nil,
		},
		heads:   []string{"W", "X", "Z"},
		reserve: []string{"F"},
		indirect: map[[2]string]bool{
			{"C", "A"}: true,
			{"D", "C"}: true,
			{"E", "D"}: true,
			{"F", "E"}: true,
		},
	}
}

func splitTargetsFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"E": {"A", "B", "C", "D"},
			"D": {"B", "C"},
			"C": {"A"},
			"B": {"A"},
			"A": nil,
		},
		heads:   []string{"E"},
		reserve: []string{"B", "D", "C"},
		indirect: map[[2]string]bool{
			{"E", "A"}: true,
			{"E", "B"}: true,
		},
	}
}

func terminationsFixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"K": {"I"},
			"J": {"I"},
			"I": {"E", "F", "H"},
			"H": {"D"},
			"E": {"D"},
			"D": {"X"},
			"C": {"B"},
			"B": {"A"},
		},
		heads:   []string{"C", "J", "K"},
		reserve: []string{"E"},
		indirect: map[[2]string]bool{
			{"B", "A"}: true,
		},
		missing: map[string]bool{
			"A": true,
			"F": true,
			"X": true,
		},
	}
}

func longMessagesFixture() fixtureDef {
	const longMessage = "long message 1\nlong message 2\nlong message 3\n\n"
	const veryLongMessage = "very long message 1\nvery long message 2\nvery long message 3\n\n" +
		"very long message 4\nvery long message 5\nvery long message 6\n\n"
	return fixtureDef{
		edges: map[string][]string{
			"F": {"C", "E", "Y"},
			"E": {"D"},
			"D": {"B"},
			"C": {"B"},
			"B": {"A"},
			"A": {"Z"},
		},
		messages: map[string]string{
			"A": longMessage,
			"C": longMessage,
			"F": veryLongMessage,
		},
		heads: []string{"F"},
		missing: map[string]bool{
			"Y": true,
			"Z": true,
		},
	}
}

func orders1Fixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"K": {"F", "J"},
			"J": {"E", "I"},
			"I": {"D", "H"},
			"H": {"C", "G"},
			"G": {"B", "Z"},
			"F": {"A"},
			"E": {"A"},
			"D": {"A"},
			"C": {"A"},
			"B": {"A"},
			"Z": nil,
			"A": nil,
		},
		heads: []string{"K"},
	}
}

func orders2Fixture() fixtureDef {
	return fixtureDef{
		edges: map[string][]string{
			"K": {"F", "J"},
			"J": {"A"},
			"F": {"E", "I"},
			"I": {"A"},
			"E": {"D", "H"},
			"H": {"A"},
			"D": {"C", "G"},
			"G": {"A"},
			"C": {"B", "Z"},
			"Z": nil,
			"B": {"A"},
			"A": nil,
		},
		heads: []string{"K"},
	}
}

func fixtureOrder(fixture fixtureDef) []string {
	if fixture.order != nil {
		return fixture.order
	}
	seen := make(map[string]bool)
	var revToName []string
	var assign func(name string)
	assign = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		targets := slices.Clone(fixture.edges[name])
		slices.Sort(targets)
		for _, target := range targets {
			assign(target)
		}
		revToName = append(revToName, name)
	}
	for _, head := range fixture.heads {
		assign(head)
	}
	slices.Reverse(revToName)
	return revToName
}

func buildFixtureRows(fixture fixtureDef) []fixtureRow {
	order := fixtureOrder(fixture)
	rows := make([]fixtureRow, 0, len(order))
	for _, node := range order {
		if fixture.missing[node] {
			continue
		}
		targets := slices.Clone(fixture.edges[node])
		slices.Sort(targets)
		links := make([]Link[string], 0, len(targets))
		for _, target := range targets {
			switch {
			case fixture.missing[target]:
				links = append(links, Anonymous[string]())
			case fixture.indirect[[2]string{node, target}]:
				links = append(links, Indirect(target))
			default:
				links = append(links, Direct(target))
			}
		}
		msg := node
		if extra, ok := fixture.messages[node]; ok {
			msg = node + "\n" + extra
		}
		rows = append(rows, fixtureRow{
			node:    node,
			links:   links,
			message: msg,
		})
	}
	return rows
}

func renderFixtureWithWidthCheck(t *testing.T, fixture fixtureDef, renderer *TextRenderer[string]) string {
	t.Helper()
	for _, node := range fixture.reserve {
		renderer.Reserve(node)
	}
	var out strings.Builder
	for _, row := range buildFixtureRows(fixture) {
		nodeCopy := row.node
		expectedWidth := renderer.Width(&nodeCopy, row.links)
		rendered := renderer.NextText(row.node, row.links, "o", row.message)
		indent := ""
		found := false
		for line := range strings.SplitSeq(rendered, "\n") {
			if idx := strings.Index(line, row.node); idx >= 0 {
				indent = line[:idx]
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("node %q not found in rendered row:\n%s", row.node, rendered)
		}
		if got := displayWidth(indent); got != expectedWidth {
			t.Errorf("indent %q for node %q has display width %d, want %d\nrow:\n%s", indent, row.node, got, expectedWidth, rendered)
		}
		out.WriteString(rendered)
	}
	return formatComparable(out.String())
}

func formatComparable(out string) string {
	trimmed := strings.TrimRight(out, " \t\r\n")
	if trimmed == "" {
		return ""
	}
	return "\n" + trimmed
}

func dedentExpected(expected string) string {
	expected = strings.TrimPrefix(expected, "\n")
	lines := strings.Split(expected, "\n")
	minTabs := -1
	for _, line := range lines {
		if strings.Trim(line, " \t") == "" {
			continue
		}
		tabs := len(line) - len(strings.TrimLeft(line, "\t"))
		if minTabs < 0 || tabs < minTabs {
			minTabs = tabs
		}
	}
	if minTabs > 0 {
		for i, line := range lines {
			if len(line) >= minTabs && strings.HasPrefix(line, strings.Repeat("\t", minTabs)) {
				lines[i] = line[minTabs:]
			} else if strings.Trim(line, " \t") == "" {
				lines[i] = ""
			}
		}
	}
	return "\n" + strings.Join(lines, "\n")
}

func displayWidth(s string) int {
	noDEC := strings.ReplaceAll(strings.ReplaceAll(s, decEnter, ""), decExit, "")
	return utf8.RuneCountInString(stripSGR(noDEC))
}

func stripSGR(s string) string {
	var out strings.Builder
	rest := s
	for {
		idx := strings.Index(rest, "\x1b[")
		if idx < 0 {
			out.WriteString(rest)
			return out.String()
		}
		out.WriteString(rest[:idx])
		rest = rest[idx+2:]
		end := strings.IndexByte(rest, 'm')
		if end < 0 {
			return out.String()
		}
		rest = rest[end+1:]
	}
}

func assertGraphEqual(t *testing.T, got, want string) {
	t.Helper()
	want = dedentExpected(want)
	if got != want {
		t.Errorf("graph mismatch:\n--- got ---%s\n--- want ---%s\n--- end ---", got, want)
	}
}

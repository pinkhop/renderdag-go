// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

type columnKind uint8

const (
	columnEmpty columnKind = iota
	columnBlocked
	columnReserved
	columnIndirect
	columnDirect
)

type column[N comparable] struct {
	kind columnKind
	node N
}

func (c column[N]) matches(node N) bool {
	switch c.kind {
	case columnReserved, columnIndirect, columnDirect:
		return c.node == node
	case columnEmpty, columnBlocked:
		return false
	default:
		return false
	}
}

func (c *column[N]) merge(other column[N]) {
	if other.kind > c.kind {
		*c = other
	}
}

type columnList[N comparable] []column[N]

func (l columnList[N]) find(node N) (int, bool) {
	for i, col := range l {
		if col.matches(node) {
			return i, true
		}
	}
	return 0, false
}

func (l columnList[N]) findEmpty(preferred int) (int, bool) {
	if preferred >= 0 && preferred < len(l) && l[preferred].kind == columnEmpty {
		return preferred, true
	}
	return l.firstEmpty()
}

func (l columnList[N]) firstEmpty() (int, bool) {
	for i, col := range l {
		if col.kind == columnEmpty {
			return i, true
		}
	}
	return 0, false
}

func (l *columnList[N]) newEmpty() int {
	*l = append(*l, column[N]{kind: columnEmpty})
	return len(*l) - 1
}

func (l columnList[N]) convertIndirectToDirect() {
	for i := range l {
		if l[i].kind == columnIndirect {
			l[i].kind = columnDirect
		}
	}
}

func (l *columnList[N]) reset() {
	s := *l
	for i := range s {
		if s[i].kind == columnBlocked {
			var zero N
			s[i] = column[N]{kind: columnEmpty, node: zero}
		}
	}
	for len(s) > 0 && s[len(s)-1].kind == columnEmpty {
		s = s[:len(s)-1]
	}
	*l = s
}

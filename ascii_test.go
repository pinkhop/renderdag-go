// Copyright (c) 2026 David L Kinney <david@pinkhop.com>
// Copyright (c) Meta Platforms, Inc. and affiliates.
// SPDX-License-Identifier: MIT

package renderdag

import "testing"

func newASCIITestRenderer() *TextRenderer[string] {
	return NewTextRendererWithPrefixLines(NewASCIIRenderer[string]())
}

func newASCIILargeTestRenderer() *TextRenderer[string] {
	return NewTextRendererWithPrefixLines(NewASCIILargeRenderer[string]()).Configure(func(opts *Options) {
		opts.MinRowHeight = 3
	})
}

func TestASCIIRenderer_Basic(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, basicFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		o  C
		|
		o  B
		|
		o  A`)
}

func TestASCIIRenderer_BasicDisconnected(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, basicDisconnectedFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		o  D
		|
		o  C

		o  B

		o  A`)
}

func TestASCIIRenderer_BasicDisconnectedMinRowHeight1(t *testing.T) {
	t.Parallel()
	renderer := newASCIITestRenderer().Configure(func(opts *Options) {
		opts.MinRowHeight = 1
	})
	got := renderFixtureWithWidthCheck(t, basicDisconnectedFixture(), renderer)
	assertGraphEqual(t, got, `
		o  D
		o  C

		o  B

		o  A`)
}

func TestASCIIRenderer_BasicDisconnectedMinRowHeight1Staggered(t *testing.T) {
	t.Parallel()
	renderer := newASCIITestRenderer().Configure(func(opts *Options) {
		opts.MinRowHeight = 1
		opts.StaggerConsecutiveDisconnectedNodes = true
	})
	got := renderFixtureWithWidthCheck(t, basicDisconnectedFixture(), renderer)
	assertGraphEqual(t, got, `
		o  D
		o  C
		  o  B
		o  A`)
}

func TestASCIIRenderer_BranchesAndMerges(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, branchesAndMergesFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		o  W
		|
		o    V
		|\
		| o    U
		| |\
		| | o  T
		| | |
		| o |  S
		|   |
		o   |  R
		|   |
		o   |  Q
		|\  |
		| o |    P
		| +---.
		| | | o  O
		| | | |
		| | | o    N
		| | | |\
		| o | | |  M
		| | | | |
		| o | | |  L
		| | | | |
		o | | | |  K
		+-------'
		o | | |  J
		| | | |
		o | | |  I
		|/  | |
		o   | |  H
		|   | |
		o   | |  G
		+-----+
		|   | o  F
		|   |/
		|   o  E
		|   |
		o   |  D
		|   |
		o   |  C
		+---'
		o  B
		|
		o  A`)
}

func TestASCIIRenderer_OctopusBranchAndMerge(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, octopusBranchAndMergeFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		o      J
		+-+-.
		| | o  I
		| | |
		| o |      H
		+-+-+-+-.
		| | | | o  G
		| | | | |
		| | | o |  E
		| | | |/
		| | o |  D
		| | |\|
		| o | |  C
		| +---'
		o | |  F
		|/  |
		o   |  B
		+---'
		o  A`)
}

func TestASCIIRenderer_ReservedColumn(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, reservedColumnFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		  o  Z
		  |
		  o  Y
		  |
		  o  X
		 /
		| o  W
		|/
		o  G
		|
		o    F
		|\
		| o  E
		| |
		| o  D
		|
		o  C
		|
		o  B
		|
		o  A`)
}

func TestASCIIRenderer_IndirectLinks(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, indirectLinksFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		  o  Z
		  |
		  o  Y
		 /
		o  F
		.
		. o  X
		./
		| o  W
		|/
		o  E
		.
		o    D
		|\
		| .
		| o  C
		| .
		o .  B
		|/
		o  A`)
}

func TestASCIIRenderer_SplitTargets(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, splitTargetsFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		      o  E
		.-+-+-+
		. | | .
		. o | .  D
		./ \| .
		|   | .
		|   o .  C
		|   |/
		o   |  B
		+---'
		o  A`)
}

func TestASCIIRenderer_Terminations(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, terminationsFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		  o  K
		  |
		  | o  J
		  |/
		  o    I
		 /|\
		| | |
		| ~ |
		|   |
		|   o  H
		|   |
		o   |  E
		+---'
		o  D
		|
		~

		o  C
		|
		o  B
		|
		~`)
}

func TestASCIIRenderer_LongMessages(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, longMessagesFixture(), newASCIITestRenderer())
	assertGraphEqual(t, got, `
		o      F
		+-+-.  very long message 1
		| | |  very long message 2
		| | ~  very long message 3
		| |
		| |    very long message 4
		| |    very long message 5
		| |    very long message 6
		| |
		| o  E
		| |
		| o  D
		| |
		o |  C
		|/   long message 1
		|    long message 2
		|    long message 3
		|
		o  B
		|
		o  A
		|  long message 1
		~  long message 2
		   long message 3`)
}

func TestASCIILargeRenderer_Basic(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, basicFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		o  C
		|
		|
		o  B
		|
		|
		o  A`)
}

func TestASCIILargeRenderer_BasicDisconnected(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, basicDisconnectedFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		o  D
		|
		|
		o  C


		o  B


		o  A`)
}

func TestASCIILargeRenderer_BranchesAndMerges(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, branchesAndMergesFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		o  W
		|
		|
		o     V
		|\
		| \
		|  o     U
		|  |\
		|  | \
		|  |  o  T
		|  |  |
		|  |  |
		|  o  |  S
		|     |
		|     |
		o     |  R
		|     |
		|     |
		o     |  Q
		|\    |
		| \   |
		|  o  |     P
		|  |\_|_
		|  |  | \
		|  |  |  o  O
		|  |  |  |
		|  |  |  |
		|  |  |  o     N
		|  |  |  |\
		|  |  |  | \
		|  o  |  |  |  M
		|  |  |  |  |
		|  |  |  |  |
		|  o  |  |  |  L
		|  |  |  |  |
		|  |  |  |  |
		o  |  |  |  |  K
		| _|__|__|_/
		|/ |  |  |
		o  |  |  |  J
		|  |  |  |
		|  |  |  |
		o  |  |  |  I
		| /   |  |
		|/    |  |
		o     |  |  H
		|     |  |
		|     |  |
		o     |  |  G
		|\____|_ |
		|     | \|
		|     |  o  F
		|     | /
		|     |/
		|     o  E
		|     |
		|     |
		o     |  D
		|     |
		|     |
		o     |  C
		| ___/
		|/
		o  B
		|
		|
		o  A`)
}

func TestASCIILargeRenderer_OctopusBranchAndMerge(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, octopusBranchAndMergeFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		o        J
		|\___
		| \  \
		|  |  o  I
		|  |  |
		|  |  |
		|  o  |        H
		| /|\_|____
		|/ | \| \  \
		|  |  |  |  o  G
		|  |  |  |  |
		|  |  |  |  |
		|  |  |  o  |  E
		|  |  |  | /
		|  |  |  |/
		|  |  o  |  D
		|  |  |\ |
		|  |  | \|
		|  o  |  |  C
		|  | _|_/
		|  |/ |
		o  |  |  F
		| /   |
		|/    |
		o     |  B
		| ___/
		|/
		o  A`)
}

func TestASCIILargeRenderer_ReservedColumn(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, reservedColumnFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		   o  Z
		   |
		   |
		   o  Y
		   |
		   |
		   o  X
		  /
		 /
		|  o  W
		| /
		|/
		o  G
		|
		|
		o     F
		|\
		| \
		|  o  E
		|  |
		|  |
		|  o  D
		|
		|
		o  C
		|
		|
		o  B
		|
		|
		o  A`)
}

func TestASCIILargeRenderer_IndirectLinks(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, indirectLinksFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		   o  Z
		   |
		   |
		   o  Y
		  /
		 /
		o  F
		.
		.
		.  o  X
		. /
		./
		|  o  W
		| /
		|/
		o  E
		.
		.
		o     D
		|.
		| .
		|  .
		|  o  C
		|  .
		|  .
		o  .  B
		| .
		|.
		o  A`)
}

func TestASCIILargeRenderer_SplitTargets(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, splitTargetsFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		         o  E
		  ...___/.
		 .  /  / .
		.  |  |  .
		.  o  |  .  D
		. / \ |  .
		./   \|  .
		|     |  .
		|     o  .  C
		|     | .
		|     |.
		o     |  B
		| ___/
		|/
		o  A`)
}

func TestASCIILargeRenderer_Terminations(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, terminationsFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		   o  K
		   |
		   |
		   |  o  J
		   | /
		   |/
		   o     I
		  /|\
		 / | \
		|  |  |
		|  ~  |
		|     |
		|     o  H
		|     |
		|     |
		o     |  E
		| ___/
		|/
		o  D
		|
		~

		o  C
		|
		|
		o  B
		|
		~`)
}

func TestASCIILargeRenderer_LongMessages(t *testing.T) {
	t.Parallel()
	got := renderFixtureWithWidthCheck(t, longMessagesFixture(), newASCIILargeTestRenderer())
	assertGraphEqual(t, got, `
		o        F
		|\___    very long message 1
		| \  \   very long message 2
		|  |  |  very long message 3
		|  |  ~
		|  |     very long message 4
		|  |     very long message 5
		|  |     very long message 6
		|  |
		|  o  E
		|  |
		|  |
		|  o  D
		|  |
		|  |
		o  |  C
		| /   long message 1
		|/    long message 2
		|     long message 3
		|
		o  B
		|
		|
		o  A
		|  long message 1
		~  long message 2
		   long message 3`)
}

// Copyright (c) 2021-2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package unison_test

import (
	"testing"

	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/unison"
)

// TestClearTypeTextGamma pins the conversion from ClearType's settings to the correcting tables' parameters at the
// settings that matter: no correction stays none, the untuned and tuned defaults land where the fit put them, and
// what the tables cannot express is clamped rather than passed on.
func TestClearTypeTextGamma(t *testing.T) {
	c := check.New(t)
	near := func(want, got float32) bool { return got > want-0.005 && got < want+0.005 }

	gamma, contrast := unison.ClearTypeTextGamma(1, 0)
	c.Equal(float32(1), gamma)
	c.Equal(float32(0), contrast)

	// The defaults DirectWrite uses for a display the ClearType tuner has not been run on.
	gamma, contrast = unison.ClearTypeTextGamma(1.8, 0.5)
	c.True(near(1.64, gamma), "gamma %v", gamma)
	c.True(near(0.4, contrast), "contrast %v", contrast)

	// What the tuner typically leaves behind.
	gamma, contrast = unison.ClearTypeTextGamma(2.2, 0.5)
	c.True(near(1.96, gamma), "gamma %v", gamma)
	c.True(near(0.4, contrast), "contrast %v", contrast)

	// More contrast than the tables have.
	_, contrast = unison.ClearTypeTextGamma(1.4, 4)
	c.Equal(float32(1), contrast)
	// No contrast stays none at any gamma.
	_, contrast = unison.ClearTypeTextGamma(2.2, 0)
	c.Equal(float32(0), contrast)
	// Nonsense in is the nearest sense out.
	gamma, contrast = unison.ClearTypeTextGamma(0.2, -3)
	c.Equal(float32(1), gamma)
	c.Equal(float32(0), contrast)
}

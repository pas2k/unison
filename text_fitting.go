// Copyright (c) 2021-2026 by Richard A. Wilkes. All rights reserved.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, version 2.0. If a copy of the MPL was not distributed with
// this file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// This Source Code Form is "Incompatible With Secondary Licenses", as
// defined by the Mozilla Public License, version 2.0.

package unison

import (
	"sync/atomic"

	"github.com/richardwilkes/canvas/font"
)

// textFitting is how glyphs are fitted to the pixel grid.
type textFitting struct {
	hinting font.Hinting
	style   font.HintingStyle
	// wholePixels has glyphs advance by whole pixels rather than as designed.
	wholePixels bool
}

// currentTextFitting is how every Font fits its glyphs. It imitates the platform's own text (nativeTextFitting) and is
// set as the package initializes, then once more on Linux when startup has asked the desktop for its settings. A
// headless session replaces it with unhintedText, so that text has the same size on every host.
var currentTextFitting atomic.Pointer[textFitting]

// unhintedText draws glyphs from their outlines and spaces them as designed.
func unhintedText() *textFitting {
	return &textFitting{hinting: font.HintingNone}
}

// fittedFont is a canvas font set up for a textFitting.
type fittedFont struct {
	fitting *textFitting
	font    *font.Font
}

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
	"os"
	"strings"
	"sync/atomic"

	"github.com/richardwilkes/canvas/font"
)

// TextHintingEnvKey names the environment variable that replaces the platform's way of hinting text: "none" draws
// glyphs from their outlines as designed, as on macOS; "classic" fits them to the pixel grid with the font's own
// instructions as FreeType runs them, as on Linux; and "cleartype" does so as DirectWrite runs them for ClearType, as on
// Windows. Glyphs are spaced as designed with each of them. Case is ignored, as is any other value. It is read as the
// application starts, and a headless session ignores it.
const TextHintingEnvKey = "UNISON_FONT_HINTING"

// textFitting is how glyphs are fitted to the pixel grid.
type textFitting struct {
	hinting font.Hinting
	style   font.HintingStyle
	// wholePixels has glyphs advance by whole pixels rather than as designed.
	wholePixels bool
}

// currentTextFitting is how every Font fits its glyphs. It is defaultTextFitting, set as the
// package initializes, then once more on Linux when startup has asked the desktop for its settings. A
// headless session replaces it with unhintedText, so that text has the same size on every host.
var currentTextFitting atomic.Pointer[textFitting]

// defaultTextFitting imitates the platform's own text (nativeTextFitting), unless TextHintingEnvKey asks for something
// else.
func defaultTextFitting() *textFitting {
	if fitting := textFittingFromEnv(os.Getenv(TextHintingEnvKey)); fitting != nil {
		return fitting
	}
	return nativeTextFitting()
}

// textFittingFromEnv returns the fitting a value of TextHintingEnvKey asks for, or nil if it asks for none.
func textFittingFromEnv(value string) *textFitting {
	value = strings.TrimSpace(value)
	switch {
	case strings.EqualFold(value, "none"):
		return unhintedText()
	case strings.EqualFold(value, "classic"):
		return &textFitting{hinting: font.HintingFull, style: font.HintingStyleClassic}
	case strings.EqualFold(value, "cleartype"):
		return &textFitting{hinting: font.HintingFull, style: font.HintingStyleClearType}
	default:
		return nil
	}
}

// unhintedText draws glyphs from their outlines and spaces them as designed.
func unhintedText() *textFitting {
	return &textFitting{hinting: font.HintingNone}
}

// fittedFont is a canvas font set up for a textFitting.
type fittedFont struct {
	fitting *textFitting
	font    *font.Font
}

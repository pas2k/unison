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
	"testing"

	"github.com/richardwilkes/canvas/font"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/toolbox/v3/xmath"
)

const textFittingSample = "The quick brown fox jumps over the lazy dog"

// TestTextFitting verifies that a Font that already exists follows a change of the text fitting, and that hinting
// leaves the spacing as designed unless whole pixels are asked for.
func TestTextFitting(t *testing.T) {
	c := check.New(t)
	defer currentTextFitting.Store(currentTextFitting.Load())
	f := SystemFont
	glyphs := f.RunesToGlyphs([]rune(textFittingSample))
	currentTextFitting.Store(unhintedText())
	designed := f.GlyphWidths(glyphs)
	width := f.SimpleWidth(textFittingSample)
	c.Equal(font.HintingNone, f.canvasFont().Hinting())

	for _, style := range []font.HintingStyle{font.HintingStyleClassic, font.HintingStyleClearType} {
		currentTextFitting.Store(&textFitting{hinting: font.HintingFull, style: style})
		c.Equal(font.HintingFull, f.canvasFont().Hinting())
		c.Equal(style, f.canvasFont().HintingStyle())
		c.Equal(designed, f.GlyphWidths(glyphs))
		c.Equal(width, f.SimpleWidth(textFittingSample))

		currentTextFitting.Store(&textFitting{hinting: font.HintingFull, style: style, wholePixels: true})
		whole := f.GlyphWidths(glyphs)
		c.NotEqual(designed, whole)
		for i, w := range whole {
			c.Equal(xmath.Round(w), w, "glyph %d", i)
			c.Equal(w, f.GlyphWidth(glyphs[i]), "glyph %d", i)
		}
	}
}

// TestTextHintingEnv verifies the values TextHintingEnvKey takes, and that anything else leaves the platform's fitting in
// place.
func TestTextHintingEnv(t *testing.T) {
	c := check.New(t)
	none := unhintedText()
	classic := &textFitting{hinting: font.HintingFull, style: font.HintingStyleClassic}
	clearType := &textFitting{hinting: font.HintingFull, style: font.HintingStyleClearType}
	for _, one := range []struct {
		want  *textFitting
		value string
	}{
		{value: "NONE", want: none},
		{value: " None ", want: none},
		{value: "classic", want: classic},
		{value: "ClearType", want: clearType},
		{value: ""},
		{value: "full"},
		{value: "slight"},
		{value: "0"},
	} {
		c.Equal(one.want, textFittingFromEnv(one.value), "%q", one.value)
		t.Setenv(TextHintingEnvKey, one.value)
		want := one.want
		if want == nil {
			want = nativeTextFitting()
		}
		c.Equal(want, defaultTextFitting(), "%q", one.value)
	}
}

// TestHeadlessTextFitting verifies that text is measured the same in a headless session however the host fits it, and
// that the host's fitting is back when the session ends.
func TestHeadlessTextFitting(t *testing.T) {
	c := check.New(t)
	defer currentTextFitting.Store(currentTextFitting.Load())
	currentTextFitting.Store(unhintedText())
	want := SystemFont.SimpleWidth(textFittingSample)
	host := &textFitting{hinting: font.HintingFull, wholePixels: true}
	currentTextFitting.Store(host)
	c.NotEqual(want, SystemFont.SimpleWidth(textFittingSample))
	screen := startHeadlessTest(t, HeadlessConfig{Width: 100, Height: 100})
	var got float32
	c.True(screen.Do(func() { got = SystemFont.SimpleWidth(textFittingSample) }))
	c.Equal(want, got)
	c.True(screen.Quit())
	c.Equal(host, currentTextFitting.Load())
}

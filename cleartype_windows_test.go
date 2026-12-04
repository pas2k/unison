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
	"testing"

	"github.com/richardwilkes/canvas/font"
	"github.com/richardwilkes/toolbox/v3/check"
	"github.com/richardwilkes/unison/internal/w32"
)

// w32TestMonitorList collects the handles w32TestMonitorCallback is given. A callback is made once, as the system
// keeps every one for the life of the process.
var (
	w32TestMonitorList     []w32.HMONITOR
	w32TestMonitorCallback = w32.NewEnumDisplayMonitorsCallback(
		func(monitor w32.HMONITOR, _ w32.HDC, _ w32.RECT, _ uintptr) bool {
			w32TestMonitorList = append(w32TestMonitorList, monitor)
			return true
		},
	)
)

// w32Monitors returns the handles of the monitors attached to the desktop.
func w32Monitors() []w32.HMONITOR {
	w32TestMonitorList = nil
	w32.EnumDisplayMonitors(0, nil, w32TestMonitorCallback, 0)
	return w32TestMonitorList
}

// TestW32ClearTypeFromValues verifies the reading of a display's ClearType settings: stored in thousandths and
// hundredths, defaulted to DirectWrite's own defaults when absent, and ignored when out of range, as DirectWrite
// ignores them.
func TestW32ClearTypeFromValues(t *testing.T) {
	c := check.New(t)
	untuned := w32ClearTypeFromValues(nil)
	c.Equal(float32(1.8), untuned.gamma)
	c.Equal(float32(0.5), untuned.contrast)
	c.Equal(-1, untuned.pixelStructure)
	c.Equal(-1, untuned.level)

	tuned := w32ClearTypeFromValues(map[string]uint64{
		w32ClearTypeGammaLevel: 2200, w32ClearTypeEnhancedContrastLevel: 100, w32ClearTypePixelStructure: 2, w32ClearTypeLevel: 100,
	})
	c.Equal(float32(2.2), tuned.gamma)
	c.Equal(float32(1), tuned.contrast)
	c.Equal(2, tuned.pixelStructure)
	c.Equal(100, tuned.level)

	bad := w32ClearTypeFromValues(map[string]uint64{
		w32ClearTypeGammaLevel: 900, w32ClearTypeEnhancedContrastLevel: 100000, w32ClearTypePixelStructure: 7, w32ClearTypeLevel: 500,
	})
	c.Equal(float32(1.8), bad.gamma)
	c.Equal(float32(0.5), bad.contrast)
	c.Equal(-1, bad.pixelStructure)
	c.Equal(-1, bad.level)
}

// TestW32ReadClearType verifies that the primary display can be named and its settings read on a live system,
// whatever they are, and that the text gamma derived from them is the default.
func TestW32ReadClearType(t *testing.T) {
	c := check.New(t)
	name := w32PrimaryDisplayName()
	if name == "" {
		t.Skip("no primary display")
	}
	c.True(strings.HasPrefix(name, "DISPLAY"), name)
	settings := w32ReadClearType(name)
	c.True(settings.gamma >= 1 && settings.gamma <= 2.2)
	c.True(settings.contrast >= 0)
	wantGamma, wantContrast := ClearTypeTextGamma(settings.gamma, settings.contrast)
	want := font.NewTextGamma(wantGamma, wantContrast, 1)
	if _, _, ok := parseTextGamma(os.Getenv(TextGammaEnvKey)); ok {
		t.Skip(TextGammaEnvKey + " has replaced the platform's default")
	}
	gamma, contrast := TextGamma()
	c.Equal(want.Gamma(), gamma)
	c.Equal(want.Contrast(), contrast)
}

// TestW32ReadClearTypeOfNoDisplay verifies that a display with nothing recorded, or no display at all, gets the primary
// display's settings, as DirectWrite gives it.
func TestW32ReadClearTypeOfNoDisplay(t *testing.T) {
	c := check.New(t)
	want := w32ReadClearType(w32PrimaryDisplayName())
	for _, name := range []string{"", "NO_SUCH_DISPLAY"} {
		c.Equal(want, w32ReadClearType(name), "%q", name)
	}
}

// TestW32MonitorTextSettings verifies, on a live system, that each monitor's text settings are those of its own
// display device, read from that device's ClearType record and rotation.
func TestW32MonitorTextSettings(t *testing.T) {
	c := check.New(t)
	monitors := w32Monitors()
	if len(monitors) == 0 {
		t.Skip("no monitors")
	}
	for _, monitor := range monitors {
		device := w32.MonitorDeviceName(monitor)
		c.True(strings.HasPrefix(device, `\\.\DISPLAY`), device)
		want := w32DisplayTextSettings(strings.TrimPrefix(device, `\\.\`), w32.DisplayOrientation(device))
		c.Equal(want, w32MonitorTextSettings(monitor), device)
	}
}

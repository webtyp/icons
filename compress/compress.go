// Package compress is the glyph of «exit full screen»: four corners pointing in, the control that gives the screen
// back.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package compress

import "webtyp.com/svg"

// Ref is the symbol id, for markup: compress.Ref.Render(class), or href="#compress".
const Ref = svg.Icon("compress")

// Package shutter is the shutter glyph every phone camera shows: a ring around a disc, the button that takes the
// photo.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package shutter

import "webtyp.com/svg"

// Ref is the symbol id, for markup: shutter.Ref.Render(class), or href="#shutter".
const Ref = svg.Icon("shutter")

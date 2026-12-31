// Package move is the four-way arrow glyph — drag or reposition actions (move a
// time band in WeekGrid, move a space in a floor plan).
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package move

import "webtyp.com/svg"

// Ref is the symbol id, for markup: move.Ref.Render(class), or href="#move".
const Ref = svg.Icon("move")

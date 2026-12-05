// Package undo is the counter-clockwise arrow glyph — reverse the last move:
// cancel, revert, back out of a mode.
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package undo

import "webtyp.com/svg"

// Ref is the symbol id, for markup: undo.Ref.Render(class), or href="#undo".
const Ref = svg.Icon("undo")

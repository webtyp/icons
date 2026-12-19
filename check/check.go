// Package check is the check-mark glyph — confirm actions: save, accept, done.
// The footer's save button of every record screen draws this glyph; importing this one package keeps them in sync.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package check

import "webtyp.com/svg"

// Ref is the symbol id, for markup: check.Ref.Render(class), or href="#check".
const Ref = svg.Icon("check")

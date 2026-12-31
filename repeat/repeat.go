// Package repeat is the looping-arrows glyph — repeat or copy a schedule band
// across other days of the week.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package repeat

import "webtyp.com/svg"

// Ref is the symbol id, for markup: repeat.Ref.Render(class), or href="#repeat".
const Ref = svg.Icon("repeat")

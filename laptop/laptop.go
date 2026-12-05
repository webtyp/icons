// Package laptop is the laptop glyph — a computer or device registered in the
// system: the devices screen and anything that lists them.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package laptop

import "webtyp.com/svg"

// Ref is the symbol id, for markup: laptop.Ref.Render(class), or href="#laptop".
const Ref = svg.Icon("laptop")

// Package printer is the printer glyph — printing a document directly.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package printer

import "webtyp.com/svg"

// Ref is the symbol id, for markup: printer.Ref.Render(class), or href="#printer".
const Ref = svg.Icon("printer")

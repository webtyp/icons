// Package location is the map-pin glyph — a place or zone: where something is.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package location

import "webtyp.com/svg"

// Ref is the symbol id, for markup: location.Ref.Render(class), or href="#location".
const Ref = svg.Icon("location")

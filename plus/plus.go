// Package plus is the plus glyph — additive actions: new record, add row,
// create.
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package plus

import "webtyp.com/svg"

// Ref is the symbol id, for markup: plus.Ref.Render(class), or href="#plus".
const Ref = svg.Icon("plus")

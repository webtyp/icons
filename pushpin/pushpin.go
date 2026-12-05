// Package pushpin is the pushpin glyph — pinning a panel, rail, or control so
// it stays fixed in place instead of collapsing or expanding on hover.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package pushpin

import "webtyp.com/svg"

// Ref is the symbol id, for markup: pushpin.Ref.Render(class), or href="#pushpin".
const Ref = svg.Icon("pushpin")

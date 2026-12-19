// Package close is the cross glyph — dismiss actions: close a message, a panel or a chip. Drawn as a glyph, not as
// the text character "×", whose position inside a box follows the font's metrics and sits low.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package close

import "webtyp.com/svg"

// Ref is the symbol id, for markup: close.Ref.Render(class), or href="#close".
const Ref = svg.Icon("close")

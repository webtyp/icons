// Package expand is the glyph of «full screen»: four corners pointing out, the control that makes what is shown fill
// the screen.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package expand

import "webtyp.com/svg"

// Ref is the symbol id, for markup: expand.Ref.Render(class), or href="#expand".
const Ref = svg.Icon("expand")

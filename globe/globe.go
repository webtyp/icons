// Package globe is the globe glyph — public website, web presence, online visibility.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package globe

import "webtyp.com/svg"

// Ref is the symbol id, for markup: globe.Ref.Render(class), or href="#globe".
const Ref = svg.Icon("globe")

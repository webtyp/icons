// Package code is the code-brackets glyph (</>) — an API, source code, the API explorer.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package code

import "webtyp.com/svg"

// Ref is the symbol id, for markup: code.Ref.Render(class), or href="#code".
const Ref = svg.Icon("code")

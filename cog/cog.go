// Package cog is the gear glyph — settings and configuration screens.
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package cog

import "webtyp.com/svg"

// Ref is the symbol id, for markup: cog.Ref.Render(class), or href="#cog".
const Ref = svg.Icon("cog")

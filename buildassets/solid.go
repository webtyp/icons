// Package buildassets holds what the glyph packages share at build time: the one helper every glyph's Def() calls.
// It never ships: only a glyph's buildassets/ package imports it, from a sprite producer.
package buildassets

import (
	"webtyp.com/svg"
	"webtyp.com/svg/sprite"
)

// Solid builds a single-path solid glyph definition: one closed <path> whose
// fill is driven by currentColor at the use-site (so a white-text box yields a
// white glyph, a red box a red glyph — the box owns the colour, never the
// path). ref is the symbol id, viewBox its coordinate space, d the path data.
//
// Every glyph buildassets package's Def() is exactly one call to this. A glyph that needs
// more than one path or a stroke is not this family — call sprite.Define
// directly in that package rather than widening this helper.
func Solid(ref svg.Icon, viewBox, d string) sprite.Definition {
	return sprite.Define(ref, viewBox, sprite.Path(d))
}

package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/move"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite.
// Four-way arrows (solid), viewBox 0 0 16 16.
func Def() sprite.Definition {
	return icons.Solid(move.Ref, "0 0 16 16",
		"M8 0l3 3h-2v4h4v-2l3 3-3 3v-2h-4v4h2l-3 3-3-3h2v-4h-4v2l-3-3 3-3v2h4v-4h-2l3-3z")
}

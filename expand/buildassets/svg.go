package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/expand"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite, viewBox 0 0 24 24: four corner brackets, 2 units
// thick, open toward the middle and pointing out.
func Def() sprite.Definition {
	return icons.Solid(expand.Ref, "0 0 24 24",
		"M3 3h7v2H5v5H3zM14 3h7v7h-2V5h-5zM3 14h2v5h5v2H3zM19 14h2v7h-7v-2h5z")
}

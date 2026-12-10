package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/compress"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite, viewBox 0 0 24 24: four corner brackets, 2 units
// thick, pointing in toward the middle.
func Def() sprite.Definition {
	return icons.Solid(compress.Ref, "0 0 24 24",
		"M8 3h2v7H3V8h5zM14 3h2v5h5v2h-7zM3 14h7v7H8v-5H3zM14 14h7v2h-5v5h-2z")
}

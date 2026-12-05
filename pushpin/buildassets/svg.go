package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/pushpin"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite.
// IcoMoon "pushpin" (solid), viewBox 0 0 16 16.
func Def() sprite.Definition {
	return icons.Solid(pushpin.Ref, "0 0 16 16",
		"M8.5 0l-1.5 1.5 1.5 1.5-3.5 4h-3.5l2.75 2.75-4.25 5.635v0.615h0.615l5.635-4.25 2.75 2.75v-3.5l4-3.5 1.5 1.5 1.5-1.5-7.5-7.5zM7 8.5l-1-1 3.5-3.5 1 1-3.5 3.5z")
}

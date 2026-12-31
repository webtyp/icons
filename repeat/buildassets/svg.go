package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/repeat"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite.
// Opposing loop arrows (solid), viewBox 0 0 16 16.
func Def() sprite.Definition {
	return icons.Solid(repeat.Ref, "0 0 16 16",
		"M2 5h10v2.5l3.5-3.5L12 .5V3H1a1 1 0 0 0-1 1v4h2V5zm12 6H4V8.5L.5 12 4 15.5V13h11a1 1 0 0 0 1-1V8h-2v3z")
}

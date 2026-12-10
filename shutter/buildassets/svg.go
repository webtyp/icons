package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/shutter"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite, viewBox 0 0 32 32: an outer ring (radius 15 to 13,
// drawn with opposite windings so its middle stays empty), a clear gap and the disc (radius 11).
func Def() sprite.Definition {
	return icons.Solid(shutter.Ref, "0 0 32 32",
		"M16 1a15 15 0 1 1 0 30a15 15 0 1 1 0-30zM16 3a13 13 0 1 0 0 26a13 13 0 1 0 0-26zM16 5a11 11 0 1 1 0 22a11 11 0 1 1 0-22z")
}

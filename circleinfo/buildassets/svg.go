package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/circleinfo"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite. FontAwesome
// Free 6 "circle-info" (solid), viewBox 0 0 512 512: a filled disc with the
// "i" cut out, the same family and weight as the other header icons.
func Def() sprite.Definition {
	return icons.Solid(circleinfo.Ref, "0 0 512 512",
		"M256 512A256 256 0 1 0 256 0a256 256 0 1 0 0 512zM216 336h24V272H216c-13.3 0-24-10.7-24-24s10.7-24 24-24h48c13.3 0 24 10.7 24 24v88h8c13.3 0 24 10.7 24 24s-10.7 24-24 24H216c-13.3 0-24-10.7-24-24s10.7-24 24-24zm40-208a32 32 0 1 1 0 64 32 32 0 1 1 0-64z")
}

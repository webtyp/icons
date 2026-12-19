package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/check"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite. FontAwesome
// Free 5 "check" (solid), viewBox 0 0 512 512.
func Def() sprite.Definition {
	return icons.Solid(check.Ref, "0 0 512 512",
		"M173.898 439.404l-166.4-166.4c-9.997-9.997-9.997-26.206 0-36.204l36.203-36.204c9.997-9.998 26.207-9.998 36.204 0L192 312.69 432.095 72.596c9.997-9.997 26.207-9.997 36.204 0l36.203 36.204c9.997 9.997 9.997 26.206 0 36.204l-294.4 294.401c-9.998 9.997-26.207 9.997-36.204-.001z")
}

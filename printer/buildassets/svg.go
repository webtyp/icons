package buildassets

import (
	"webtyp.com/icons/printer"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite, viewBox 0 0 16 16.
func Def() sprite.Definition {
	return sprite.Define(printer.Ref, "0 0 16 16",
		sprite.Path("m4 1h8v2h-8v-2z"),
		sprite.Path("m15 4h-14c-0.55 0-1 0.45-1 1v5c0 0.55 0.45 1 1 1h3v4h8v-4h3c0.55 0 1-0.45 1-1v-5c0-0.55-0.45-1-1-1zm-13 3c-0.552 0-1-0.448-1-1s0.448-1 1-1 1 0.448 1 1-0.448 1-1 1zm9 7h-6v-5h6v5z"),
	)
}

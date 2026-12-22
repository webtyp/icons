package buildassets

import (
	icons "webtyp.com/icons/buildassets"
	"webtyp.com/icons/note"
	"webtyp.com/svg/sprite"
)

// Def is the glyph geometry, for a consumer's IconSvg() sprite. Own drawing: four bars of text, the 2nd and 4th
// shorter, viewBox 0 0 448 512.
func Def() sprite.Definition {
	return icons.Solid(note.Ref, "0 0 448 512",
		"M16 32h416a16 16 0 0 1 16 16v32a16 16 0 0 1-16 16H16A16 16 0 0 1 0 80V48a16 16 0 0 1 16-16zM16 160h272a16 16 0 0 1 16 16v32a16 16 0 0 1-16 16H16A16 16 0 0 1 0 208v-32a16 16 0 0 1 16-16zM16 288h416a16 16 0 0 1 16 16v32a16 16 0 0 1-16 16H16A16 16 0 0 1 0 336v-32a16 16 0 0 1 16-16zM16 416h272a16 16 0 0 1 16 16v32a16 16 0 0 1-16 16H16A16 16 0 0 1 0 464v-32a16 16 0 0 1 16-16z")
}

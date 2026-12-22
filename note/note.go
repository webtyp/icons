// Package note is the note glyph — lines of text: a remark, an observation, a comment written about a record.
// It does not suggest editing (that is pencil): it only says "there is text here".
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package note

import "webtyp.com/svg"

// Ref is the symbol id, for markup: note.Ref.Render(class), or href="#note".
const Ref = svg.Icon("note")

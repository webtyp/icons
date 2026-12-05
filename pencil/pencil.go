// Package pencil is the pencil glyph — edit actions: modify, rename, correct.
// The commit button of a bulk edit and the mark a row carries while selected
// for editing draw this same glyph; importing this one package in both places
// keeps them in sync.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package pencil

import "webtyp.com/svg"

// Ref is the symbol id, for markup: pencil.Ref.Render(class), or href="#pencil".
const Ref = svg.Icon("pencil")

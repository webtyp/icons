// Package terminal is the command-prompt glyph — developer tools: the API explorer, a console.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package terminal

import "webtyp.com/svg"

// Ref is the symbol id, for markup: terminal.Ref.Render(class), or href="#terminal".
const Ref = svg.Icon("terminal")

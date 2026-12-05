// Package paperclip is the paper-clip glyph — indicates a record has
// attachments (count rides beside it).
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package paperclip

import "webtyp.com/svg"

// Ref is the symbol id, for markup: paperclip.Ref.Render(class), or href="#paperclip".
const Ref = svg.Icon("paperclip")

// Package pushpin is the pushpin glyph — pinning a panel, rail, or control so
// it stays fixed in place instead of collapsing or expanding on hover.
//
// Ref is WASM-safe (just the symbol id). Def() lives in svg.go behind
// //go:build !wasm.
package pushpin

import "webtyp.com/svg"

// Ref is the symbol id, for markup: pushpin.Ref.Render(class), or href="#pushpin".
const Ref = svg.Icon("pushpin")

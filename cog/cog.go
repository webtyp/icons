// Package cog is the gear glyph — settings and configuration screens.
// Ref is WASM-safe (just the symbol id). Def() lives in svg.go behind //go:build !wasm.
package cog

import "webtyp.com/svg"

// Ref is the symbol id, for markup: cog.Ref.Render(class), or href="#cog".
const Ref = svg.Icon("cog")

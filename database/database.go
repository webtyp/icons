// Package database is the database glyph (a stack of disks) — a database, its tables, its schema diagram.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package database

import "webtyp.com/svg"

// Ref is the symbol id, for markup: database.Ref.Render(class), or href="#database".
const Ref = svg.Icon("database")

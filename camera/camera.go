// Package camera is the camera glyph — taking a photo or opening live capture.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package camera

import "webtyp.com/svg"

// Ref is the symbol id, for markup: camera.Ref.Render(class), or href="#camera".
const Ref = svg.Icon("camera")

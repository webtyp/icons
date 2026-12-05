// Package joystick is the gamepad/joystick glyph — status indicator showing a
// gamepad or endoscope capture trigger is connected.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package joystick

import "webtyp.com/svg"

// Ref is the symbol id, for markup: joystick.Ref.Render(class), or href="#joystick".
const Ref = svg.Icon("joystick")

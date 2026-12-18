// Package calendar is the calendar glyph — actions on dates: move a booking to another day, pick a day.
// The mark a row carries while selected to be moved and the commit button of that action draw this same glyph;
// importing this one package in both places keeps them in sync.
//
// Ref is the symbol id the browser needs; the geometry, Def(), is in buildassets/svg.go and runs only while sitec builds.
package calendar

import "webtyp.com/svg"

// Ref is the symbol id, for markup: calendar.Ref.Render(class), or href="#calendar".
const Ref = svg.Icon("calendar")

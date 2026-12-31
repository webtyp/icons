package icons_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/camera"
	camerasvg "webtyp.com/icons/camera/buildassets"
	"webtyp.com/icons/check"
	checksvg "webtyp.com/icons/check/buildassets"
	"webtyp.com/icons/close"
	closesvg "webtyp.com/icons/close/buildassets"
	"webtyp.com/icons/compress"
	compresssvg "webtyp.com/icons/compress/buildassets"
	"webtyp.com/icons/expand"
	expandsvg "webtyp.com/icons/expand/buildassets"
	"webtyp.com/icons/globe"
	globesvg "webtyp.com/icons/globe/buildassets"
	"webtyp.com/icons/joystick"
	joysticksvg "webtyp.com/icons/joystick/buildassets"
	"webtyp.com/icons/laptop"
	laptopsvg "webtyp.com/icons/laptop/buildassets"
	"webtyp.com/icons/location"
	locationsvg "webtyp.com/icons/location/buildassets"
	"webtyp.com/icons/move"
	movesvg "webtyp.com/icons/move/buildassets"
	"webtyp.com/icons/network"
	networksvg "webtyp.com/icons/network/buildassets"
	"webtyp.com/icons/paperclip"
	paperclipsvg "webtyp.com/icons/paperclip/buildassets"
	"webtyp.com/icons/pencil"
	pencilsvg "webtyp.com/icons/pencil/buildassets"
	"webtyp.com/icons/plus"
	plussvg "webtyp.com/icons/plus/buildassets"
	"webtyp.com/icons/printer"
	printersvg "webtyp.com/icons/printer/buildassets"
	"webtyp.com/icons/repeat"
	repeatsvg "webtyp.com/icons/repeat/buildassets"
	"webtyp.com/icons/selectall"
	selectallsvg "webtyp.com/icons/selectall/buildassets"
	"webtyp.com/icons/shutter"
	shuttersvg "webtyp.com/icons/shutter/buildassets"
	"webtyp.com/icons/terminal"
	terminalsvg "webtyp.com/icons/terminal/buildassets"
	"webtyp.com/icons/trash"
	trashsvg "webtyp.com/icons/trash/buildassets"
	"webtyp.com/icons/undo"
	undosvg "webtyp.com/icons/undo/buildassets"
	"webtyp.com/svg/sprite"
)

// The shape every consumer uses: pull the glyphs a view needs into ONE sprite
// from its IconSvg(), and render each Ref into markup. One <symbol> per glyph,
// each id matching its Ref, every body a currentColor path.
func TestConsumerBuildsSpriteAndMarkup(t *testing.T) {
	glyphs := []struct {
		id  string
		def sprite.Definition
		id2 string // Ref.ID()
		use string // Ref.Render(...) markup
	}{
		{"trash", trashsvg.Def(), trash.Ref.ID(), trash.Ref.Render("m").String()},
		{"check", checksvg.Def(), check.Ref.ID(), check.Ref.Render("m").String()},
		{"close", closesvg.Def(), close.Ref.ID(), close.Ref.Render("m").String()},
		{"pencil", pencilsvg.Def(), pencil.Ref.ID(), pencil.Ref.Render("m").String()},
		{"plus", plussvg.Def(), plus.Ref.ID(), plus.Ref.Render("m").String()},
		{"undo", undosvg.Def(), undo.Ref.ID(), undo.Ref.Render("m").String()},
		{"selectall", selectallsvg.Def(), selectall.Ref.ID(), selectall.Ref.Render("m").String()},
		{"laptop", laptopsvg.Def(), laptop.Ref.ID(), laptop.Ref.Render("m").String()},
		{"location", locationsvg.Def(), location.Ref.ID(), location.Ref.Render("m").String()},
		{"network", networksvg.Def(), network.Ref.ID(), network.Ref.Render("m").String()},
		{"terminal", terminalsvg.Def(), terminal.Ref.ID(), terminal.Ref.Render("m").String()},
		{"camera", camerasvg.Def(), camera.Ref.ID(), camera.Ref.Render("m").String()},
		{"shutter", shuttersvg.Def(), shutter.Ref.ID(), shutter.Ref.Render("m").String()},
		{"expand", expandsvg.Def(), expand.Ref.ID(), expand.Ref.Render("m").String()},
		{"compress", compresssvg.Def(), compress.Ref.ID(), compress.Ref.Render("m").String()},
		{"joystick", joysticksvg.Def(), joystick.Ref.ID(), joystick.Ref.Render("m").String()},
		{"printer", printersvg.Def(), printer.Ref.ID(), printer.Ref.Render("m").String()},
		{"paperclip", paperclipsvg.Def(), paperclip.Ref.ID(), paperclip.Ref.Render("m").String()},
		{"globe", globesvg.Def(), globe.Ref.ID(), globe.Ref.Render("m").String()},
		{"move", movesvg.Def(), move.Ref.ID(), move.Ref.Render("m").String()},
		{"repeat", repeatsvg.Def(), repeat.Ref.ID(), repeat.Ref.Render("m").String()},
	}

	defs := make([]sprite.Definition, len(glyphs))
	for i, g := range glyphs {
		defs[i] = g.def
	}
	sheet := sprite.NewSprite(defs...).String()

	if n := strings.Count(sheet, "<symbol"); n != len(glyphs) {
		t.Fatalf("expected %d symbols, got %d:\n%s", len(glyphs), n, sheet)
	}
	for _, g := range glyphs {
		if g.id2 != g.id {
			t.Errorf("Ref id = %q, want %q", g.id2, g.id)
		}
		if !strings.Contains(sheet, `<symbol id="`+g.id+`"`) {
			t.Errorf("sprite is missing the %q symbol:\n%s", g.id, sheet)
		}
		if !strings.Contains(g.use, `href='#`+g.id+`'`) {
			t.Errorf("%s Ref.Render must emit <use href='#%s'>, got %s", g.id, g.id, g.use)
		}
	}
	if !strings.Contains(sheet, `fill="currentColor"`) {
		t.Errorf("glyph bodies must be currentColor paths:\n%s", sheet)
	}
}

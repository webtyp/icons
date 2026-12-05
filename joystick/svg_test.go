package joystick_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/joystick"
	glyph "webtyp.com/icons/joystick/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if joystick.Ref.ID() != "joystick" {
		t.Fatalf("Ref id = %q, want %q", joystick.Ref.ID(), "joystick")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="joystick"`) {
		t.Errorf("sprite is missing the joystick symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path:\n%s", out)
	}
}

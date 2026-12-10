package shutter_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/shutter"
	glyph "webtyp.com/icons/shutter/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if shutter.Ref.ID() != "shutter" {
		t.Fatalf("Ref id = %q, want %q", shutter.Ref.ID(), "shutter")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="shutter"`) {
		t.Errorf("sprite is missing the shutter symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path:\n%s", out)
	}
}

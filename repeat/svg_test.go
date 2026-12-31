package repeat_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/repeat"
	glyph "webtyp.com/icons/repeat/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if repeat.Ref.ID() != "repeat" {
		t.Fatalf("Ref id = %q, want %q", repeat.Ref.ID(), "repeat")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="repeat"`) {
		t.Errorf("sprite is missing the repeat symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

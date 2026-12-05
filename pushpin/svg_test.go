package pushpin_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/pushpin"
	glyph "webtyp.com/icons/pushpin/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if pushpin.Ref.ID() != "pushpin" {
		t.Fatalf("Ref id = %q, want %q", pushpin.Ref.ID(), "pushpin")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="pushpin"`) {
		t.Errorf("sprite is missing the pushpin symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

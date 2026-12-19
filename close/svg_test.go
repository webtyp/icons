package close_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/close"
	glyph "webtyp.com/icons/close/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if close.Ref.ID() != "close" {
		t.Fatalf("Ref id = %q, want %q", close.Ref.ID(), "close")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="close"`) {
		t.Errorf("sprite is missing the close symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

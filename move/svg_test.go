package move_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/move"
	glyph "webtyp.com/icons/move/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if move.Ref.ID() != "move" {
		t.Fatalf("Ref id = %q, want %q", move.Ref.ID(), "move")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="move"`) {
		t.Errorf("sprite is missing the move symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

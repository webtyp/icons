package check_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/check"
	glyph "webtyp.com/icons/check/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if check.Ref.ID() != "check" {
		t.Fatalf("Ref id = %q, want %q", check.Ref.ID(), "check")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="check"`) {
		t.Errorf("sprite is missing the check symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

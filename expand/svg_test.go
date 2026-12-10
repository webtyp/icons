package expand_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/expand"
	glyph "webtyp.com/icons/expand/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if expand.Ref.ID() != "expand" {
		t.Fatalf("Ref id = %q, want %q", expand.Ref.ID(), "expand")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="expand"`) {
		t.Errorf("sprite is missing the expand symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path:\n%s", out)
	}
}

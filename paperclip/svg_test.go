package paperclip_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/paperclip"
	glyph "webtyp.com/icons/paperclip/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if paperclip.Ref.ID() != "paperclip" {
		t.Fatalf("Ref id = %q, want %q", paperclip.Ref.ID(), "paperclip")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="paperclip"`) {
		t.Errorf("sprite is missing the paperclip symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path:\n%s", out)
	}
}

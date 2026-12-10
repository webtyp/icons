package compress_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/compress"
	glyph "webtyp.com/icons/compress/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if compress.Ref.ID() != "compress" {
		t.Fatalf("Ref id = %q, want %q", compress.Ref.ID(), "compress")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="compress"`) {
		t.Errorf("sprite is missing the compress symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path:\n%s", out)
	}
}

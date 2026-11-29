//go:build !wasm

package cog_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/cog"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if cog.Ref.ID() != "cog" {
		t.Fatalf("Ref id = %q, want %q", cog.Ref.ID(), "cog")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(cog.Def()).String()
	if !strings.Contains(out, `<symbol id="cog"`) {
		t.Errorf("sprite is missing the cog symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

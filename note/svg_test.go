package note_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/note"
	glyph "webtyp.com/icons/note/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if note.Ref.ID() != "note" {
		t.Fatalf("Ref id = %q, want %q", note.Ref.ID(), "note")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="note"`) {
		t.Errorf("sprite is missing the note symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

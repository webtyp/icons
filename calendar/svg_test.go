package calendar_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/calendar"
	glyph "webtyp.com/icons/calendar/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if calendar.Ref.ID() != "calendar" {
		t.Fatalf("Ref id = %q, want %q", calendar.Ref.ID(), "calendar")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="calendar"`) {
		t.Errorf("sprite is missing the calendar symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path (box owns the colour):\n%s", out)
	}
}

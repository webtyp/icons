package printer_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/printer"
	glyph "webtyp.com/icons/printer/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if printer.Ref.ID() != "printer" {
		t.Fatalf("Ref id = %q, want %q", printer.Ref.ID(), "printer")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="printer"`) {
		t.Errorf("sprite is missing the printer symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path:\n%s", out)
	}
}

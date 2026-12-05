package camera_test

import (
	"strings"
	"testing"

	"webtyp.com/icons/camera"
	glyph "webtyp.com/icons/camera/buildassets"
	"webtyp.com/svg/sprite"
)

func TestRefIsPlainID(t *testing.T) {
	if camera.Ref.ID() != "camera" {
		t.Fatalf("Ref id = %q, want %q", camera.Ref.ID(), "camera")
	}
}

func TestDefRendersCurrentColorSymbol(t *testing.T) {
	out := sprite.NewSprite(glyph.Def()).String()
	if !strings.Contains(out, `<symbol id="camera"`) {
		t.Errorf("sprite is missing the camera symbol:\n%s", out)
	}
	if !strings.Contains(out, `fill="currentColor"`) {
		t.Errorf("glyph must be a currentColor path:\n%s", out)
	}
}

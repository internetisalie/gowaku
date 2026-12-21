package theme

import (
	"testing"

	"github.com/bankai-tensei/gowaku/geom"
)

func TestColors_SelectionOr(t *testing.T) {
	fallback := geom.Color{R: 1, G: 0.5, A: 0.25}
	set := geom.Color{R: 0.3, G: 0.67, B: 0.97, A: 0.45}

	c := NewColors(geom.Hex(0x3b82f6), BrightnessDark)
	if got := c.SelectionOr(fallback); got != fallback {
		t.Errorf("unset Selection gave %v, want the fallback %v", got, fallback)
	}
	c.Selection = set
	if got := c.SelectionOr(fallback); got != set {
		t.Errorf("set Selection gave %v, want %v", got, set)
	}
}

func TestNewColors_LeavesSelectionUnset(t *testing.T) {
	for _, b := range []Brightness{BrightnessLight, BrightnessDark} {
		if got := NewColors(geom.Hex(0x3b82f6), b).Selection; got != (geom.Color{}) {
			t.Errorf("%v: Selection is %v, want unset", b, got)
		}
	}
}

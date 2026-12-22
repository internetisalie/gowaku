package overlay_test

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/widgets/control"
	"github.com/bankai-tensei/gowaku/widgets/overlay"
)

func TestDialog_ButtonWithAutofocusTakesTheKeyboard(t *testing.T) {
	for _, auto := range []bool{false, true} {
		var ctx core.BuildContext
		tt := gowakutest.New(t, place{ctx: &ctx}, fonts)
		kept, deleted := 0, 0
		overlay.ShowDialog(ctx, func(func()) core.Widget {
			return overlay.Dialog{Title: "Delete?", Actions: []core.Widget{
				control.Button{Label: "Delete", Style: control.ButtonDanger, OnPress: func() { deleted++ }},
				control.Button{Label: "Keep", Autofocus: auto, OnPress: func() { kept++ }},
			}}
		})
		tt.Settle()
		tt.Key(input.KeyEnter, 0)
		want := 0
		if auto {
			want = 1
		}
		if kept != want || deleted != 0 {
			t.Errorf("Autofocus %v: Enter kept %d and deleted %d times, want %d and 0", auto, kept, deleted, want)
		}
	}
}

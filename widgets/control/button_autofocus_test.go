package control_test

import (
	"testing"

	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/gowakutest"
	"github.com/bankai-tensei/gowaku/input"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
)

func TestButton_AutofocusTakesTheKeyboard(t *testing.T) {
	for _, auto := range []bool{false, true} {
		pressed := 0
		tt := mountButton(t, control.Button{Label: "Keep", Autofocus: auto, OnPress: func() { pressed++ }})
		tt.Key(input.KeyEnter, 0)
		if got := pressed == 1; got != auto {
			t.Errorf("Autofocus %v: Enter pressed the button %d times", auto, pressed)
		}
	}
}

// toggled shows two buttons, of which the second is disabled while off.
type toggled struct {
	core.StatefulBase
	set     *func(on bool)
	on      bool
	pressed *string
}

type toggledState struct {
	core.StateBase
	on bool
}

func (toggled) CreateState() core.State { return &toggledState{} }

func (s *toggledState) InitState() {
	w := s.Widget().(toggled)
	s.on = w.on
	*w.set = func(on bool) { s.SetState(func() { s.on = on }) }
}

func (s *toggledState) Build(core.BuildContext) core.Widget {
	w := s.Widget().(toggled)
	b := control.Button{Label: "Second", Autofocus: true}
	if s.on {
		b.OnPress = func() { *w.pressed = "second" }
	}
	return basic.Column{Size: layout.MainMin, Children: []core.Widget{
		control.Button{Label: "First", OnPress: func() { *w.pressed = "first" }}, b,
	}}
}

func TestButton_AutofocusOnlyWhenItFirstAppears(t *testing.T) {
	for _, on := range []bool{false, true} {
		var set func(bool)
		var pressed string
		tt := gowakutest.New(t, toggled{set: &set, on: on, pressed: &pressed}, gowakutest.Options{})
		if on {
			set(false)
			tt.Settle()
		}
		tt.Tap("First")
		set(true)
		tt.Settle()
		pressed = ""
		tt.Key(input.KeyEnter, 0)
		if pressed != "first" {
			t.Errorf("first enabled %v: Enter pressed %q, want the first button to keep the keyboard", on, pressed)
		}
	}
}

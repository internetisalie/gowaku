package overlay

import (
	"github.com/bankai-tensei/gowaku/core"
	"github.com/bankai-tensei/gowaku/icons"
	"github.com/bankai-tensei/gowaku/layout"
	"github.com/bankai-tensei/gowaku/paint"
	"github.com/bankai-tensei/gowaku/widgets/basic"
	"github.com/bankai-tensei/gowaku/widgets/control"
)

// splitButtonGap keeps the two halves apart enough to read as two buttons.
const splitButtonGap = 1

// SplitButton is a button with a chevron at its right that opens a menu below
// the pair: the button does the usual thing at once, and the menu holds its
// variants or its settings, as Save beside Save As.
//
//	overlay.SplitButton{Label: "Save", OnPress: save, Items: []overlay.MenuItem{
//		{Action: interact.Action{Label: "Save As…", OnInvoke: saveAs}},
//	}}
//
// Label, Icon, HideLabel, Style and Size are those of control.Button, and both
// halves take Style and Size. Each half is a separate stop for Tab. The menu
// behaves as that of ShowMenuBelow; opened with Enter or Space, it puts the
// focus on its first item.
type SplitButton struct {
	core.StatelessBase
	Label string
	Icon  *paint.Path
	// HideLabel draws Icon alone, in a square; Label stays the name for a
	// screen reader. Without an Icon the label shows.
	HideLabel bool
	Style     control.ButtonStyle
	Size      control.ButtonSize
	// OnPress runs when the button is pressed. Nil disables it, not the menu.
	OnPress func()
	// Items is the menu of the chevron. Empty disables the chevron.
	Items []MenuItem
	// MenuLabel names the chevron to a screen reader and in its tooltip. Empty
	// selects Strings.More.
	MenuLabel string
	// Tooltip is the label that shows when the pointer rests on the button.
	// Empty shows none, or Label with HideLabel.
	Tooltip string
}

// Build implements core.StatelessWidget.
func (b SplitButton) Build(ctx core.BuildContext) core.Widget {
	tip := b.Tooltip
	if tip == "" && b.HideLabel && b.Icon != nil {
		tip = b.Label
	}
	var main core.Widget = control.Button{
		Label: b.Label, Icon: b.Icon, HideLabel: b.HideLabel, Style: b.Style, Size: b.Size, OnPress: b.OnPress,
	}
	if tip != "" {
		main = Tooltip{Message: tip, Child: main}
	}
	more := b.MenuLabel
	if more == "" {
		more = basic.StringsOf(ctx).More
	}
	var open func()
	if len(b.Items) > 0 {
		open = func() {
			// ctx is that of the pair, so that the menu lines up with its left.
			ro := ctx.RenderObject()
			v, ok := ro.(interface{ FocusVisible() bool })
			ShowMenuBelow(ctx, ro, b.Items, ok && v.FocusVisible())
		}
	}
	return basic.Row{Size: layout.MainMin, Cross: layout.CrossCenter, Spacing: splitButtonGap, Children: []core.Widget{
		main,
		Tooltip{Message: more, Child: control.Button{
			Label: more, Icon: icons.ChevronDown(), HideLabel: true, Style: b.Style, Size: b.Size, OnPress: open,
		}},
	}}
}

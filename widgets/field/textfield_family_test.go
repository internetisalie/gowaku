package field

import (
	"testing"

	"github.com/bankai-tensei/gowaku/text"
	"github.com/bankai-tensei/gowaku/theme"
	"github.com/bankai-tensei/gowaku/widgets/basic"
)

func TestInput_FontFamily(t *testing.T) {
	const families = "Interface, Alternate, sans-serif"
	for _, tc := range []struct {
		name  string
		style text.Style
		want  string
	}{
		{"default", text.Style{}, families},
		{"custom size", text.Style{Size: 17, LineHeight: 1.4}, families},
		{"explicit family", text.Style{Family: "Editor, monospace"}, "Editor, monospace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th := *theme.Default().Light
			th.Text.Control.Family = families
			r := newFieldRig(t, basic.Theme{Data: &th, Child: Input{
				Autofocus: true, Multiline: true, Bare: true,
				Placeholder: "Message this session…", Style: tc.style,
			}})
			if got := r.editing().field.Style.Family; got != tc.want {
				t.Errorf("empty input family = %q, want %q", got, tc.want)
			}
			r.typeText("Checking…")
			if got := r.editing().field.Style.Family; got != tc.want {
				t.Errorf("editing family = %q, want %q", got, tc.want)
			}
			got := r.editing().field.Style
			if tc.style.Size != 0 && (got.Size != tc.style.Size || got.LineHeight != tc.style.LineHeight) {
				t.Errorf("size and line height = %v, %v; want %v, %v", got.Size, got.LineHeight, tc.style.Size, tc.style.LineHeight)
			}
			if got := r.editing().Text(); got != "Checking…" {
				t.Fatalf("input text = %q", got)
			}
		})
	}
}

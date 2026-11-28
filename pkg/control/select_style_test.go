package control

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func TestSelectStylesMatchFixedCSS(t *testing.T) {
	type metrics struct {
		SourceSHA256                                            string
		Regular, Small, NativeRegular, NativeSmall, Font, Icon  float32
		TriggerRadius, Ring, RingAlpha, PanelWidth, PanelRadius float32
		RowHeight, RowStart, RowRadius, GroupPad, CaptionY      float32
		ArrowHeight                                             float32
		Underline                                               bool
	}
	data, err := os.ReadFile("testdata/shadcn-select/style-metrics.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture map[theme.Style]metrics
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	styles := theme.Styles()
	if len(styles) != len(fixture) {
		t.Fatal("select style inventory differs from fixed CSS")
	}
	for _, style := range styles {
		t.Run(string(style), func(t *testing.T) {
			want, p := fixture[style], selectstyle.Of(style)
			got := metrics{
				SourceSHA256: want.SourceSHA256, Regular: p.Regular, Small: p.Small,
				NativeRegular: p.Regular, NativeSmall: p.Small, Font: p.Font, Icon: p.Icon,
				TriggerRadius: p.Radius, Ring: p.Ring, RingAlpha: p.RingAlpha, PanelWidth: p.MinimumWidth, PanelRadius: p.PanelRadius,
				RowHeight: p.RowHeight, RowStart: p.RowStart, RowRadius: p.RowRadius, GroupPad: p.GroupPad, CaptionY: p.CaptionY,
				ArrowHeight: p.ArrowHeight(), Underline: p.Underline,
			}
			if len(want.SourceSHA256) != 64 || got != want {
				t.Errorf("profile=%+v\nfixed CSS=%+v", got, want)
			}
			tokens := theme.Light()
			tokens.Style = style
			state, small := SelectState{Open: true}, SelectState{}
			nativeValue := ""
			options := selectSourceOptions(20)
			align := false
			var arrow ui.Rect
			r := ui.NewTesterWith(func(c *ui.Context) {
				theme.Scope(c, tokens).Fill().Gap(8).Padding(20).Children(func() {
					SelectRoot(c, &state, SelectRootProps{Options: options}, func(b *SelectScope) {
						b.Trigger(c, SelectTriggerProps{Label: "Styled"}, nil).Width(96)
						b.Content(c, SelectContentProps{MaxHeight: 115, AlignItemWithTrigger: &align}, func() {
							b.List(c, SelectListProps{Label: "Options"}, func() {
								b.Group(c, "", func() { b.Collection(c, nil) })
							})
							b.ScrollDownButton(c).DrawOver(func(_ *ui.Painter, bounds ui.Rect) { arrow = bounds })
						}).Label("Styled popup")
					})
					SelectWith(c, &small, SelectWithProps{Root: SelectRootProps{Options: options}, Trigger: SelectTriggerProps{Label: "Styled small", Size: Small}})
					NativeSelect(c, &nativeValue, SelectProps{Label: "System", Options: options})
					NativeSelect(c, &nativeValue, SelectProps{Label: "System small", Options: options, Size: Small})
				})
			}, 440, 330, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			r.Frame()
			for _, row := range []struct {
				role ui.Role
				name string
				want float32
			}{
				{ui.RoleComboBox, "Styled", want.Regular}, {ui.RoleComboBox, "Styled small", want.Small},
				{ui.RoleMenuButton, "System", want.NativeRegular}, {ui.RoleMenuButton, "System small", want.NativeSmall},
				{ui.RoleOption, "Item 01", want.RowHeight},
			} {
				a, ok := r.AccessByRole(row.role, row.name)
				if !ok || math.Abs(float64(a.Bounds.H-row.want)) > .1 {
					t.Errorf("%s height = %.2f, want %.2f", row.name, a.Bounds.H, row.want)
				}
			}
			panel, panelOK := r.Find("Styled popup")
			if !panelOK || panel.W != want.PanelWidth || arrow.H != want.ArrowHeight {
				t.Errorf("popup=%+v gutter=%+v, want width %.1f gutter %.1f", panel, arrow, want.PanelWidth, want.ArrowHeight)
			}
		})
	}
}

func TestSelectAlignedRestyleKeepsFocusAndValueCenter(t *testing.T) {
	tokens := theme.Light()
	state := SelectState{Value: SelectSelection{"2", true}, Open: true}
	options := selectSourceOptions(5)
	var runtime *selectRuntime
	r := ui.NewTesterWith(func(c *ui.Context) {
		theme.Scope(c, tokens).Fill().Children(func() {
			ui.Box(c).Absolute().Left(150).Top(200).Children(func() {
				SelectRoot(c, &state, SelectRootProps{Options: options}, func(b *SelectScope) {
					runtime = b.f.s
					b.Trigger(c, SelectTriggerProps{Label: "Aligned"}, nil).Width(188)
					b.Content(c, SelectContentProps{}, func() { b.optionList(c, "Choices", nil) })
				})
			})
		})
	}, 600, 500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tokens.Style = theme.StyleSera
	r.Frame()
	active := selectSourceOption(t, r, "Item 02")
	value := runtime.valueBox
	if !runtime.aligned || !active.Focused || !active.Selected || active.Bounds.H != 36 || !state.Open {
		t.Fatalf("restyling lost native focus, selection or aligned placement: %+v", active)
	}
	if delta := active.Bounds.Y + active.Bounds.H/2 - value.Y - value.H/2; math.Abs(float64(delta)) > 1 {
		t.Fatalf("Sera option center moved away from the trigger value: delta %.2f", delta)
	}
	r.Key(0, ui.KeyDown)
	r.Key(0, ui.KeyEnter)
	if state.Open || state.Value != (SelectSelection{"3", true}) || !r.Focused("Aligned") {
		t.Fatalf("restyled list failed to select and restore trigger focus: %+v", state)
	}
}

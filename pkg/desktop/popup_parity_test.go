package desktop

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func openPopupForAppearanceTest(t *testing.T, tokens func() *theme.Tokens, menus theme.MenuOptions, build func(*Host) error, restyle ...func()) (*ui.Tester, *ui.Tester) {
	t.Helper()
	b := &fakeBackend{}
	h := NewHostWithBackend(b)
	options := ui.TesterOptions{ReduceMotion: true}
	parent := ui.NewTesterWith(func() {
		theme.MenuScopeFrom(tokens, func() theme.MenuOptions { return menus }).Style(s.Padding(16)).Children(func() {
			if err := build(h); err != nil {
				t.Fatal(err)
			}
			if len(restyle) != 0 {
				control.Button("Restyle", control.ButtonProps{}).OnClick(restyle[0])
			}
		})
	}, 400, 260, options)
	if err := parent.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if len(b.surfaces) != 1 {
		t.Fatalf("popup count %d", len(b.surfaces))
	}
	return parent, ui.NewTesterWith(b.surfaces[0].view, 200, 180, options)
}

func TestDropdownMenuSharesTypographyWithInWindowMenu(t *testing.T) {
	for _, preset := range theme.Styles() {
		t.Run(string(preset), func(t *testing.T) {
			tokens := theme.Light()
			tokens.Style = preset
			menuItems := []overlay.MenuItem{{Key: "first", Label: "First"}, {Separator: true}, {Key: "second", Label: "Second"}}
			_, desktop := openPopupForAppearanceTest(t, func() *theme.Tokens { return tokens }, theme.MenuOptions{}, func(h *Host) error {
				anchor := control.Button("Open", control.ButtonProps{})
				return DropdownMenu(h, "menu", anchor, ui.NewSignal(false), &MenuState{}, MenuProps{Width: 200, Items: menuItems})
			})
			inWindow := ui.NewTesterWith(func() {
				theme.Scope(tokens).Style(s.Padding(16)).Children(func() {
					overlay.InWindowDropdownMenu(ui.NewSignal(false), overlay.MenuProps{Width: 200, Items: menuItems}, func(trigger ui.Element) {
						control.StyleButton(trigger, "Open", control.ButtonProps{})
					})
				})
			}, 400, 260, ui.TesterOptions{ReduceMotion: true})
			if err := inWindow.Click("Open"); err != nil {
				t.Fatal(err)
			}
			measure := func(tt *ui.Tester) (height, separation float32) {
				first := comboFlowAccess(t, tt, ui.RoleMenuItem, "First").Bounds
				second := comboFlowAccess(t, tt, ui.RoleMenuItem, "Second").Bounds
				return first.H, second.Y - first.Y - first.H
			}
			sceneHeight, sceneSeparation := measure(inWindow)
			desktopHeight, desktopSeparation := measure(desktop)
			if math.Abs(float64(sceneHeight-desktopHeight)) > .05 || math.Abs(float64(sceneSeparation-desktopSeparation)) > .05 {
				t.Fatalf("in-window row height/separation %g/%g, desktop %g/%g", sceneHeight, sceneSeparation, desktopHeight, desktopSeparation)
			}
			if preset == theme.StyleSera && (!inWindow.HasText("FIRST") || !desktop.HasText("FIRST")) {
				t.Fatal("Sera should display uppercase row labels in both menus")
			}
		})
	}
}

func TestSelectAndComboboxShareDesktopMaterial(t *testing.T) {
	tokens := theme.Preset("neutral", false)
	tokens.Style = theme.StyleRhea
	tokens.DisableFocusRings = true
	menu := theme.MenuOptions{Color: theme.MenuDefaultTranslucent}
	options := []control.Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}}
	var selectBackdrop, comboBackdrop theme.MenuBackdrop
	_, selectPopup := openPopupForAppearanceTest(t, func() *theme.Tokens { return tokens }, menu, func(h *Host) error {
		_, err := Select(h, "select", ui.NewSignal("one"), control.SelectProps{Label: "Open", Options: options, ItemContent: func(o control.Option) {
			selectBackdrop = theme.MenuOf().Backdrop()
			ui.Text(o.Label)
		}})
		return err
	})
	_, comboPopup := openPopupForAppearanceTest(t, func() *theme.Tokens { return tokens }, menu, func(h *Host) error {
		state := control.NewComboboxState(control.ComboboxState[control.Option]{})
		_, err := ComboboxWith(h, "combo", state, ComboboxProps{Label: "Open"}, func() control.ComboboxRootProps[control.Option] {
			return control.ComboboxRootProps[control.Option]{Items: options, Adapter: control.ComboboxOptionAdapter()}
		}, ComboboxSlots[control.Option]{Popup: func(b *control.ComboboxScope[control.Option], p control.ComboboxInputProps) control.ComboboxInputParts {
			comboBackdrop = theme.MenuOf().Backdrop()
			input := b.Input(p)
			b.List(control.ComboboxListProps{}, func() { b.Collection(nil) })
			return input
		}})
		return err
	})
	if selectBackdrop != theme.MenuOpaque || comboBackdrop != theme.MenuOpaque {
		t.Fatalf("select backdrop %v, combobox backdrop %v, want opaque fallback", selectBackdrop, comboBackdrop)
	}
	for name, popup := range map[string]*ui.Tester{"select": selectPopup, "combobox": comboPopup} {
		sample := func() uint8 { return popup.Image().RGBAAt(100, 2).A }
		if alpha := sample(); alpha != 255 {
			t.Errorf("%s fallback alpha = %d, want opaque", name, alpha)
		}
		popup.SetVibrancy(true)
		if alpha := sample(); alpha < 177 || alpha > 180 {
			t.Errorf("%s system material alpha = %d, want 70%% tint", name, alpha)
		}
		popup.SetPreferences(ui.Preferences{ReduceTransparency: true})
		if alpha := sample(); alpha != 255 {
			t.Errorf("%s reduced transparency alpha = %d, want opaque", name, alpha)
		}
	}
}

func TestOpenDesktopPopupsUpdateBackgroundWhenThemeChanges(t *testing.T) {
	for _, kind := range []string{"menu", "select", "combo", "popover"} {
		t.Run(kind, func(t *testing.T) {
			before, after := s.RGB(217, 234, 240), s.RGB(76, 104, 162)
			background := ui.NewSignal(before)
			read := func() *theme.Tokens {
				tokens := theme.Light()
				tokens.Popover = background.Get()
				tokens.DisableFocusRings = true
				return tokens
			}
			items := []control.Option{{Value: "choice", Label: "Choice"}}
			parent, child := openPopupForAppearanceTest(t, read, theme.MenuOptions{}, func(h *Host) error {
				switch kind {
				case "menu":
					anchor := control.Button("Open", control.ButtonProps{})
					return DropdownMenu(h, kind, anchor, ui.NewSignal(false), &MenuState{}, MenuProps{Width: 200, Items: []overlay.MenuItem{{Key: "one", Label: "Choice"}}})
				case "select":
					_, err := Select(h, kind, ui.NewSignal("choice"), control.SelectProps{Label: "Open", Options: items})
					return err
				case "combo":
					state := control.NewComboboxState(control.ComboboxState[control.Option]{})
					_, err := Combobox(h, kind, state, ComboboxProps{Label: "Open"}, func() control.ComboboxRootProps[control.Option] {
						return control.ComboboxRootProps[control.Option]{Items: items, Adapter: control.ComboboxOptionAdapter()}
					})
					return err
				default:
					anchor := control.Button("Open", control.ButtonProps{})
					return Popover(h, kind, anchor, ui.NewSignal(false), PopoverProps{Width: 200, Height: 100}, func() { ui.Text("Choice") })
				}
			}, func() { background.Set(after) })
			sample := func() color.RGBA { return child.Image().RGBAAt(100, 2) }
			if got, want := sample(), (color.RGBA{R: before.R, G: before.G, B: before.B, A: 255}); got != want {
				t.Fatalf("initial background = %v, want %v", got, want)
			}
			if err := parent.Click("Restyle"); err != nil {
				t.Fatal(err)
			}
			parent.Frame()
			child.Frame()
			if got, want := sample(), (color.RGBA{R: after.R, G: after.G, B: after.B, A: 255}); got != want {
				t.Fatalf("background after changing the theme = %v, want %v", got, want)
			}
		})
	}
}

func TestSelectUsesMenuSeparatorColor(t *testing.T) {
	tokens := theme.Light()
	tokens.Border = s.RGB(235, 27, 30)
	options := theme.MenuOptions{Color: theme.MenuDefaultTranslucent}
	_, menu := openPopupForAppearanceTest(t, func() *theme.Tokens { return tokens }, options, func(h *Host) error {
		anchor := control.Button("Open", control.ButtonProps{})
		items := []overlay.MenuItem{{Key: "one", Label: "First"}, {Separator: true}, {Key: "two", Label: "Second"}}
		return DropdownMenu(h, "menu", anchor, ui.NewSignal(false), &MenuState{}, MenuProps{Width: 200, Items: items})
	})
	_, selectPopup := openPopupForAppearanceTest(t, func() *theme.Tokens { return tokens }, options, func(h *Host) error {
		items := []control.Option{{Value: "one", Label: "First"}, {Separator: true}, {Value: "two", Label: "Second"}}
		_, err := Select(h, "select", ui.NewSignal("one"), control.SelectProps{Label: "Open", Options: items})
		return err
	})
	sample := func(popup *ui.Tester, role ui.AccessRole) color.RGBA {
		popup.SetVibrancy(true)
		first := comboFlowAccess(t, popup, role, "First").Bounds
		second := comboFlowAccess(t, popup, role, "Second").Bounds
		y := int((first.Y + first.H + second.Y) / 2)
		return popup.Image().RGBAAt(50, y)
	}
	if got, want := sample(selectPopup, ui.RoleListItem), sample(menu, ui.RoleMenuItem); got != want {
		t.Fatalf("select separator = %v, menu separator = %v", got, want)
	}
}

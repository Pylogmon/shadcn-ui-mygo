package desktop

import (
	"image"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func paintedAlpha(img *image.RGBA) uint64 {
	var total uint64
	for i := 3; i < len(img.Pix); i += 4 {
		total += uint64(img.Pix[i])
	}
	return total
}

// Exercise the public entry points: a transparent native window must contain
// only the animated surface, including on its first and final render passes.
func TestFlyoutFamiliesCompositeOnlyTheirVisibleSurface(t *testing.T) {
	for _, family := range []string{"popover", "menu", "dropdown", "context", "menubar", "select", "combobox", "date", "date-range", "tooltip", "hover-card"} {
		t.Run(family, func(t *testing.T) {
			backend := &presenceBackend{}
			host := NewHostWithBackend(backend)
			open := ui.NewSignal(true)
			menu := MenuState{}
			bar := MenubarState{Open: ui.NewSignal[bool](true), Active: ui.NewSignal[string]("file")}
			combo := testSignalValue(control.ComboboxState[string]{Open: true})
			value := ui.NewSignal("one")
			date := ui.NewSignal(desktopCivil(2026, 11, 9))
			dates := ui.NewSignal(display.DateRange{})
			items := []overlay.MenuItem{{Key: "one", Label: "One"}, {Key: "two", Label: "Two"}}
			parent := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Preset("neutral", true).Theme())

				var err error
				switch family {
				case "select":
					_, err = Select(host, "surface", value, control.SelectProps{Label: "Open", Options: []control.Option{{Value: "one", Label: "One"}, {Value: "two", Label: "Two"}}})
				case "combobox":
					_, err = Combobox(host, "surface", combo, ComboboxProps{Label: "Open"}, func() control.ComboboxRootProps[string] {
						return control.ComboboxRootProps[string]{Items: []string{"One", "Two"}, Adapter: control.ComboboxAdapter[string]{Key: func(v string) string { return v }}}
					})
				case "date":
					_, err = DatePicker(host, "surface", date, DatePickerProps{Label: "Open"})
				case "date-range":
					_, err = DateRangePicker(host, "surface", dates, DatePickerProps{Label: "Open"})
				case "menubar":
					_, err = Menubar(host, "surface", &bar, MenubarProps{Items: []overlay.MenubarItem{{Key: "file", Label: "File", Items: items}}})
				default:
					anchor := control.Button("Open", control.ButtonProps{})
					switch family {
					case "popover":
						err = Popover(host, "surface", anchor, open, PopoverProps{}, func() { ui.Text("Content") })
					case "menu":
						err = Menu(host, "surface", anchor, open, &menu, MenuProps{Items: items})
					case "dropdown":
						err = DropdownMenu(host, "surface", anchor, open, &menu, MenuProps{Items: items})
					case "context":
						err = ContextMenu(host, "surface", anchor, open, &menu, MenuProps{Items: items})
					case "tooltip":
						err = Tooltip(host, "surface", anchor, "Content", TooltipProps{})
					case "hover-card":
						err = HoverCard(host, "surface", anchor, HoverCardProps{}, func() { ui.Text("Content") })
					}
				}
				if err != nil {
					t.Fatal(err)
				}
			}, 800, 200)
			switch family {
			case "select", "date", "date-range":
				if err := parent.Click("Open"); err != nil {
					t.Fatal(err)
				}
			case "tooltip", "hover-card":
				parent.Key(0, ui.KeyTab)
			}
			if len(backend.surfaces) != 1 {
				t.Fatalf("opened %d surfaces", len(backend.surfaces))
			}
			surface := backend.surfaces[0]
			options := nativeFlyoutOptions(nil, surface.spec, surface.view)
			if options.Shadow != (runtime.GOOS != "windows") {
				t.Fatal("styled flyout can retain a native outline after its content fades")
			}
			child := ui.NewTester(surface.view, 680, 420)
			if alpha := paintedAlpha(child.Image()); alpha != 0 {
				t.Errorf("invisible entry painted an opaque backing: total alpha=%d", alpha)
			}
			child.Advance(30 * time.Millisecond)
			enter := paintedAlpha(child.Image())
			child.Advance(250 * time.Millisecond)
			shown := paintedAlpha(child.Image())
			if enter == 0 || enter >= shown || child.FrameRequested() {
				t.Errorf("entry did not progress and settle: entering=%d shown=%d pending=%v", enter, shown, child.FrameRequested())
			}
			host.Close("surface")
			child.Frame()
			child.Advance(35 * time.Millisecond)
			leaving := paintedAlpha(child.Image())
			if leaving == 0 || leaving >= shown || surface.closes != 0 {
				t.Errorf("exit did not fade the whole surface: leaving=%d shown=%d closes=%d", leaving, shown, surface.closes)
			}
			child.Advance(150 * time.Millisecond)
			if alpha := paintedAlpha(child.Image()); alpha != 0 || surface.closes != 1 || host.IsPresent("surface") {
				t.Errorf("exit completion flashed pixels: alpha=%d closes=%d", alpha, surface.closes)
			}
			// Native destruction is deferred until after painting. A queued render
			// from an obsolete generation must remain clear during that interval.
			child.Frame()
			if alpha := paintedAlpha(child.Image()); alpha != 0 || child.FrameRequested() {
				t.Errorf("obsolete child flashed or kept rendering: alpha=%d pending=%v", alpha, child.FrameRequested())
			}
		})
	}
}

func TestNativePopoverMaterialHasNoPaintedBacking(t *testing.T) {
	for _, dark := range []bool{false, true} {
		backend := &fakeBackend{}
		host := NewHostWithBackend(backend)
		open := ui.NewSignal(true)
		ui.NewTester(func() {
			theme.Apply()
			anchor := control.Button("Open", control.ButtonProps{})
			if err := NativePopover(host, "native", anchor, open, PopoverProps{}, nil); err != nil {
				t.Fatal(err)
			}
		}, 400, 200)
		child := ui.NewTesterWith(backend.surfaces[0].view, 288, 200, ui.TesterOptions{Dark: dark})
		if alpha := child.Image().RGBAAt(20, 20).A; alpha != 255 {
			t.Fatalf("platform fallback has no background: alpha=%d", alpha)
		}
		child.SetVibrancy(true)
		if alpha := paintedAlpha(child.Image()); alpha != 0 {
			t.Errorf("system material is covered in dark=%v: total alpha=%d", dark, alpha)
		}
	}
}

func TestFlyoutEntryKeepsItsFirstContentTree(t *testing.T) {
	backend := &presenceBackend{}
	host := NewHostWithBackend(backend)
	open := ui.NewSignal(true)
	mounts := 0
	draft := ui.NewSignal("Draft")
	ui.NewTester(func() {
		theme.Apply()
		anchor := control.Button("Open", control.ButtonProps{})
		_ = Popover(host, "editor", anchor, open, PopoverProps{FitContent: true}, func() {
			ui.TextInput(draft).Label("Draft")
			func() bool { mounts++; return true }()
		})
	}, 400, 200)
	child := ui.NewTester(backend.surfaces[0].view, 288, 200)
	child.Advance(300 * time.Millisecond)
	if mounts != 1 {
		t.Fatalf("entry replaced a mounted native editor %d times", mounts-1)
	}
}

func TestNativeFlyoutFamiliesKeepThemeWrappersClear(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, family := range []string{"date", "date-range", "combobox", "hover-card", "tooltip"} {
			t.Run(family+map[bool]string{false: "/light", true: "/dark"}[dark], func(t *testing.T) {
				backend := &presenceBackend{}
				host := NewHostWithBackend(backend)
				date := ui.NewSignal(desktopCivil(2026, 11, 9))
				dates := ui.NewSignal(display.DateRange{})
				combo := testSignalValue(control.ComboboxState[string]{Open: true})
				parent := ui.NewTester(func() {
					theme.Apply()

					var err error
					switch family {
					case "date":
						_, err = NativeDatePicker(host, "native", date, DatePickerProps{Label: "Open"})
					case "date-range":
						_, err = NativeDateRangePicker(host, "native", dates, DatePickerProps{Label: "Open"})
					case "combobox":
						_, err = NativeCombobox(host, "native", combo, ComboboxProps{Label: "Open"}, func() control.ComboboxRootProps[string] {
							return control.ComboboxRootProps[string]{Items: []string{"One", "Two"}, Adapter: control.ComboboxAdapter[string]{Key: func(v string) string { return v }}}
						})
					default:
						anchor := control.Button("Open", control.ButtonProps{})
						if family == "tooltip" {
							err = NativeTooltip(host, "native", anchor, "Content", TooltipProps{})
						} else {
							err = NativeHoverCard(host, "native", anchor, HoverCardProps{}, func() { ui.Text("Content") })
						}
					}
					if err != nil {
						t.Fatal(err)
					}
				}, 800, 200)
				switch family {
				case "date", "date-range":
					if err := parent.Click("Open"); err != nil {
						t.Fatal(err)
					}
				case "hover-card", "tooltip":
					parent.Key(0, ui.KeyTab)
				}
				if len(backend.surfaces) != 1 {
					t.Fatalf("opened %d native surfaces", len(backend.surfaces))
				}
				surface := backend.surfaces[0]
				if !nativeFlyoutOptions(nil, surface.spec, surface.view).Shadow {
					t.Fatal("native flyout lost its platform window decorations")
				}
				child := ui.NewTesterWith(surface.view, 680, 420, ui.TesterOptions{Dark: dark})
				child.SetVibrancy(true)
				x, y := 1, 20
				if family == "date" || family == "date-range" {
					calendar, ok := child.AccessByRole(ui.RoleGroup, "Calendar")
					if !ok {
						t.Fatal("native calendar missing")
					}
					x, y = int(calendar.Bounds.X+calendar.Bounds.W/2), int(calendar.Bounds.Y+6)
				} else if family == "tooltip" {
					x, y = 600, 400
				}
				if alpha := child.Image().RGBAAt(x, y).A; alpha != 0 {
					t.Errorf("native theme wrapper covered system material: alpha=%d", alpha)
				}
				// Backends without a material still need an opaque platform surface.
				child.SetVibrancy(false)
				if family != "tooltip" && child.Image().RGBAAt(x, y).A != 255 {
					t.Error("native platform fallback lost its background")
				}
				host.CloseAll()
				child.Frame()
				if paintedAlpha(child.Image()) != 0 || child.FrameRequested() || surface.closes != 1 {
					t.Error("native child flashed or kept rendering after teardown")
				}
			})
		}
	}
}

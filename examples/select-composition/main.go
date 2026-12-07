// Select source recipes using a shared no-editor listbox runtime.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

var emptyChoice = "none"
var fruits = []control.Option{
	{Value: "none", Label: "Select a fruit"},
	{Value: "apple", Label: "Apple"}, {Value: "banana", Label: "Banana"},
	{Value: "blueberry", Label: "Blueberry"}, {Value: "grapes", Label: "Grapes"},
	{Value: "pineapple", Label: "Pineapple"},
}

type plan struct{ name, description string }

var plans = []plan{{"Starter", "Perfect for individuals getting started."}, {"Professional", "Ideal for growing teams and businesses."}, {"Enterprise", "Advanced features for large organizations."}}

type appState struct {
	host                                                                *desktop.Host
	theme                                                               theme.Controller
	selection, manual, dialogSelection                                  *ui.Signal[control.SelectState]
	planAddOns                                                          *ui.Signal[control.SelectState]
	recipe, side, native, menuColor                                     *ui.Signal[string]
	dark, rtl, small, disabled, invalid, icons, aligned, inline, dialog *ui.Signal[bool]
	submitted                                                           *ui.Signal[string]
}

func newState() *appState {
	return &appState{
		theme:  theme.Controller{Preset: "blue", Mode: theme.LightMode},
		recipe: ui.NewSignal("basic"), side: ui.NewSignal("bottom"), native: ui.NewSignal(""), menuColor: ui.NewSignal("default"),
		dark: ui.NewSignal(false), rtl: ui.NewSignal(false), small: ui.NewSignal(false), disabled: ui.NewSignal(false),
		invalid: ui.NewSignal(false), icons: ui.NewSignal(false), aligned: ui.NewSignal(true), inline: ui.NewSignal(false), dialog: ui.NewSignal(false),
		submitted: ui.NewSignal(""), selection: control.NewSelectState(control.SelectState{}),
		manual:          control.NewSelectState(control.SelectState{Values: []string{"review"}}),
		dialogSelection: control.NewSelectState(control.SelectState{}), planAddOns: control.NewSelectState(control.SelectState{}),
	}
}
func planVisual(p plan) {
	t := theme.TokensOf()
	ui.Column().Style(style.MinWidth(0), style.Gap(2)).Children(func() {
		ui.Text(p.name).Style(style.FontSize(14), style.FontWeight(500))
		ui.Text(p.description).Style(style.FontSize(12), style.TextColor(t.MutedForeground))
	})
}
func (s *appState) options() []control.Option {
	switch s.recipe.Peek() {
	case "groups":
		return []control.Option{{Value: "apple", Label: "Apple", Group: "Fruits"}, {Value: "banana", Label: "Banana", Group: "Fruits"}, {Separator: true}, {Value: "carrot", Label: "Carrot", Group: "Vegetables"}, {Value: "broccoli", Label: "Broccoli", Group: "Vegetables"}}
	case "large":
		items := []control.Option{{Value: emptyChoice, Label: "Select an item"}}
		for i := range 100 {
			items = append(items, control.Option{Value: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)})
		}
		return items
	case "plan":
		items := []control.Option{}
		for _, p := range plans {
			items = append(items, control.Option{Value: p.name, Label: p.name})
		}
		return items
	case "multiple":
		return fruits[1:]
	case "aligned":
		items := append([]control.Option(nil), fruits...)
		items[4].Disabled = true
		return items
	default:
		return fruits
	}
}
func (s *appState) view() {
	type appearance struct {
		dark, rtl bool
		menuColor string
	}
	ui.DynamicOn(func() appearance { return appearance{s.dark.Get(), s.rtl.Get(), s.menuColor.Get()} }, func(settings appearance) {
		s.render(settings.dark, settings.rtl, settings.menuColor)
	})
}

func (s *appState) render(dark, rtl bool, menuColor string) {
	c := ui.Current()
	s.theme.Mode = theme.LightMode
	if dark {
		s.theme.Mode = theme.DarkMode
	}
	s.theme.MenuColor = theme.MenuColor(menuColor)
	s.theme.Apply()
	if rtl {
		c.Root().Direction(ui.RightToLeft)
	} else {
		c.Root().Direction(ui.LeftToRight)
	}
	t := theme.TokensOf()
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(t.Background)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(1100), style.Margin(0, style.AutoMargin, 0, style.AutoMargin), style.Padding(24), style.Gap(18)).Children(func() {
			display.Typography("Select composition", display.H2)
			ui.Text("Choose one or several values, place the list beside its trigger, and use the keyboard through a long collection.").Style(style.TextColor(t.MutedForeground))
			ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
				control.Switch(s.dark, control.SwitchProps{Label: "Dark appearance"})
				control.Switch(s.rtl, control.SwitchProps{Label: "Right to left"})
				control.NativeSelect(s.menuColor, control.SelectProps{Label: "Menu appearance", Options: []control.Option{{Value: "default", Label: "Default"}, {Value: "inverted", Label: "Inverted"}, {Value: "default-translucent", Label: "Translucent"}, {Value: "inverted-translucent", Label: "Inverted translucent"}}}).Style(style.Width(200))
			})
			display.Card(func() {
				ui.Column().Style(style.Gap(14)).Children(func() {
					display.Typography("Recipe workbench", display.H3)
					ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
						control.NativeSelect(s.recipe, control.SelectProps{Label: "Recipe", Options: []control.Option{{Value: "basic", Label: "Basic"}, {Value: "groups", Label: "Groups"}, {Value: "large", Label: "Large list"}, {Value: "multiple", Label: "Multiple"}, {Value: "plan", Label: "Subscription plan"}, {Value: "aligned", Label: "Aligned disabled item"}}}).Style(style.Width(200)).OnChange(func() {
							selection := control.SelectState{}
							switch s.recipe.Peek() {
							case "plan":
								selection.Value = control.SelectSelection{Value: "Starter", Valid: true}
							case "aligned":
								selection.Value = control.SelectSelection{Value: "banana", Valid: true}
								s.aligned.Set(true)
							}
							s.selection.Set(selection)
						})
						control.NativeSelect(s.side, control.SelectProps{Label: "List side", Options: []control.Option{{Value: "top", Label: "Top"}, {Value: "bottom", Label: "Bottom"}, {Value: "left", Label: "Left"}, {Value: "right", Label: "Right"}, {Value: "inline-start", Label: "Inline start"}, {Value: "inline-end", Label: "Inline end"}}}).Style(style.Width(160)).OnChange(func() {
							s.selection.Update(func(value control.SelectState) control.SelectState { value.Open = false; return value })
						})
						control.Switch(s.aligned, control.SwitchProps{Label: "Align item"})
						control.Switch(s.small, control.SwitchProps{Label: "Small trigger"})
					})
					ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
						control.Checkbox(s.inline, "Inline field", control.CheckboxProps{})
						control.Checkbox(s.icons, "Icons", control.CheckboxProps{})
						control.Checkbox(s.disabled, "Disabled", control.CheckboxProps{})
						control.Checkbox(s.invalid, "Invalid", control.CheckboxProps{})
					})
					type settings struct {
						recipe, side                                     string
						aligned, small, icons, disabled, invalid, inline bool
					}
					ui.DynamicOn(func() settings {
						return settings{s.recipe.Get(), s.side.Get(), s.aligned.Get(), s.small.Get(), s.icons.Get(), s.disabled.Get(), s.invalid.Get(), s.inline.Get()}
					}, func(config settings) {
						p := control.SelectWithProps{Root: control.SelectRootProps{Options: s.options(), Multiple: config.recipe == "multiple", Disabled: config.disabled, SkipDisabled: true}, Trigger: control.SelectTriggerProps{Label: "Recipe selection", Invalid: config.invalid}, Content: control.SelectContentProps{Side: control.SelectSide(config.side), AlignItemWithTrigger: &config.aligned}, Placeholder: "Select fruits"}
						if config.small {
							p.Trigger.Size = control.Small
						}
						if config.recipe == "basic" || config.recipe == "large" || config.recipe == "aligned" {
							p.Root.UnselectedValue = &emptyChoice
						}
						if config.recipe == "multiple" {
							p.ValueContent = func(v control.SelectValueView) {
								text := "Select fruits"
								if len(v.Values) == 1 {
									for _, o := range fruits {
										if o.Value == v.Values[0] {
											text = o.Label
										}
									}
								} else if len(v.Values) > 1 {
									text = fmt.Sprintf("%d fruits selected", len(v.Values))
								}
								ui.Text(text)
							}
						}
						if config.recipe == "plan" {
							p.ItemContent = func(o control.Option) {
								for _, p := range plans {
									if p.name == o.Value {
										planVisual(p)
									}
								}
							}
							p.ValueContent = func(v control.SelectValueView) {
								for _, p := range plans {
									if v.Value.Valid && p.name == v.Value.Value {
										planVisual(p)
										return
									}
								}
								ui.Text("Choose a plan")
							}
						} else if config.icons {
							p.ItemContent = func(o control.Option) {
								ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
									ui.Icon(outlined.Favorite()).Style(style.Width(16), style.Height(16)).AccessHidden(true)
									ui.Text(o.Label)
								})
							}
							if config.recipe != "multiple" {
								p.ValueContent = func(v control.SelectValueView) {
									ui.Icon(outlined.Favorite()).Style(style.Width(16), style.Height(16)).AccessHidden(true)
									label := "Select a fruit"
									for _, o := range v.Options {
										if v.Value.Valid && o.Value == v.Value.Value {
											label = o.Label
										}
									}
									ui.Text(label)
								}
							}
						}
						orientation := control.FieldVertical
						if config.inline {
							orientation = control.FieldHorizontal
						}
						control.Field(control.FieldProps{Label: "Your selection", Orientation: orientation, Description: "Use arrows, Home/End, Enter and Escape. Type a label while closed to choose it.", Error: map[bool]string{true: "Choose an available value."}[config.invalid]}, func() ui.Element {
							var trigger ui.Element
							ui.Row().Style(style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
								trigger = control.SelectWith(s.selection, p).Style(style.Width(320))
								control.Button("Submit selection", control.ButtonProps{Variant: control.Outline}).OnClick(s.submit)
							})
							return trigger
						})
					})
					ui.Text(s.submitted).Role(ui.RoleStatus)

				})
			})
			s.compound()
			if s.host != nil {
				s.independent()
			}
			display.Card(func() {
				ui.Column().Style(style.Gap(12)).Children(func() {
					display.Typography("Dialog and system menu", display.H3)
					ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
						control.Button("Choose in dialog", control.ButtonProps{Variant: control.Outline}).OnClick(func() { s.dialog.Set(true) })
						control.NativeSelect(s.native, control.SelectProps{Label: "System fruit", Placeholder: "System menu", Options: fruits[1:]}).Style(style.Width(220))
					})
				})
			})
		})
	})
	overlay.Dialog(s.dialog, overlay.DialogProps{Title: "Choose a fruit", Description: "The list keeps its keyboard boundary inside this dialog.", Width: 440}, func() {
		control.SelectWith(s.dialogSelection, control.SelectWithProps{Root: control.SelectRootProps{Options: fruits, UnselectedValue: &emptyChoice}, Trigger: control.SelectTriggerProps{Label: "Dialog fruit"}}).Style(style.Width(style.Fill))
		control.Button("Done", control.ButtonProps{}).OnClick(func() { s.dialog.Set(false) })
	})
}

func (s *appState) independent() {
	display.Card(func() {
		ui.Column().Style(style.Gap(12)).Children(func() {
			display.Typography("Rich multi-select in a separate window", display.H3)
			trigger, err := desktop.SelectWith(s.host, "plan-add-ons", s.planAddOns, desktop.SelectWithProps{
				Popup: desktop.PopoverProps{Width: 300, MaxHeight: 220}, AlignItemWithTrigger: true,
			}, func() desktop.SelectViewProps {
				return desktop.SelectViewProps{
					Root: control.SelectRootProps{Multiple: true, Options: []control.Option{
						{Value: "support", Label: "Priority support", Description: "A shorter wait for urgent requests.", Group: "Service"},
						{Value: "training", Label: "Team training", Description: "Live onboarding for your team.", Group: "Service"},
						{Separator: true},
						{Value: "audit", Label: "Audit history", Description: "Keep a year of workspace activity.", Group: "Reporting"},
						{Value: "reports", Label: "Scheduled reports", Description: "Send a weekly activity summary.", Group: "Reporting"},
					}},
					Trigger:     control.SelectTriggerProps{Label: "Plan add-ons"},
					Placeholder: "Choose add-ons",
					ItemContent: func(option control.Option) {
						planVisual(plan{option.Label, option.Description})
					},
				}
			})
			trigger.Style(style.Width(300), style.MaxWidth(style.Percent(100)))
			if err != nil {
				ui.Text(err.Error()).Role(ui.RoleAlert)
			}
		})
	})
}
func (s *appState) submit() {
	selection := s.selection.Peek()
	values := selection.Values
	if s.recipe.Peek() != "multiple" {
		values = nil
		if selection.Value.Valid {
			values = []string{selection.Value.Value}
		}
	}
	s.submitted.Set("Submitted: " + strings.Join(values, ", "))
	if len(values) == 0 {
		s.submitted.Set("No values selected")
	}
}

func (s *appState) compound() {
	display.Card(func() {
		ui.Column().Style(style.Gap(12)).Children(func() {
			display.Typography("Independent slots", display.H3)
			ui.Text("A manually registered collection shares the same selection, focus, scrolling and labels.").Style(style.TextColor(theme.TokensOf().MutedForeground))
			control.SelectRoot(s.manual, control.SelectRootProps{Multiple: true}, func(b *control.SelectScope) {
				b.Trigger(control.SelectTriggerProps{Label: "Workflow stages"}, func() {
					b.Value(control.SelectValueProps{}, func(v control.SelectValueView) { ui.Textf("%d stages selected", len(v.Values)) })
				}).Style(style.Width(260))
				b.Content(control.SelectContentProps{}, func() {
					b.List(control.SelectListProps{Label: "Workflow stages"}, func() {
						b.Group("Preparation", func() {
							b.Item("draft", control.SelectItemProps{Label: "Draft"}, nil)
							b.Item("review", control.SelectItemProps{Label: "Review"}, nil)
						})
						b.Separator()
						b.Group("Delivery", func() {
							b.Item("approved", control.SelectItemProps{Label: "Approved"}, nil)
							b.Item("published", control.SelectItemProps{Label: "Published"}, nil)
						})
					})
					b.ScrollUpButton()
					b.ScrollDownButton()
				})
			})
		})
	})
}
func main() {
	snapshot := flag.String("snapshot", "", "write a native PNG instead of opening a window")
	dark := flag.Bool("dark", false, "use dark appearance")
	open := flag.Bool("open", false, "initially show the selection list")
	flag.Parse()
	s := newState()
	s.dark.Set(*dark)
	s.selection.Update(func(value control.SelectState) control.SelectState { value.Open = *open; return value })
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		err = png.Encode(f, ui.Render(func() { c := ui.Current(); c.DisableAnimations(); s.view() }, 1050, 1000, 1))
		closeErr := f.Close()
		if err != nil {
			log.Fatal(err)
		}
		if closeErr != nil {
			log.Fatal(closeErr)
		}
		return
	}
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Select composition", Width: 1050, Height: 1000, Content: ui.View(s.view)})
		s.host = desktop.NewHost(window)
		window.Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

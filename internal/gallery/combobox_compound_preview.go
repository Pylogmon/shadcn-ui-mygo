package gallery

import (
	"fmt"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/selectstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type compoundDestination struct{ Code, Name, Region string }

type comboboxCompoundPreviewState struct {
	initialized                                                                                          bool
	side, align, highlight                                                                               *ui.Signal[string]
	rtl, extraGap, iconAddon, disabled, invalid, readonly, noRemove, multiple, popup, dialog, separators *ui.Signal[bool]
	layout, grid, virtual, modal                                                                         *ui.Signal[control.ComboboxState[string]]
	destination                                                                                          *ui.Signal[control.ComboboxState[compoundDestination]]
	scroll                                                                                               *ui.ScrollState
	destinations                                                                                         []compoundDestination
	large                                                                                                []string
	email                                                                                                *ui.Signal[string]
	submitted                                                                                            *ui.Signal[string]
}

var compoundFrameworks = []string{"Next.js", "SvelteKit", "Nuxt.js", "Remix", "Astro"}

func (p *comboboxCompoundPreviewState) initialize() {
	if p.initialized {
		return
	}
	p.initialized = true
	{
		next0, next1, next2 := "bottom", "start", "input"
		signalField(&p.side).Set(next0)
		signalField(&p.align).Set(next1)
		signalField(&p.highlight).Set(next2)
	}
	{
		next0, next1 := true, true
		signalField(&p.multiple).Set(next0)
		signalField(&p.separators).Set(next1)
	}
	p.destinations = []compoundDestination{{"jp", "Japan", "Asia"}, {"sg", "Singapore", "Asia"}, {"de", "Germany", "Europe"}, {"fr", "France", "Europe"}, {"no", "Norway", "Europe"}}
	p.destination = control.NewComboboxState(control.ComboboxState[compoundDestination]{Values: []compoundDestination{p.destinations[0]}})
	p.layout = control.NewComboboxState(control.ComboboxState[string]{})
	p.modal = control.NewComboboxState(control.ComboboxState[string]{})
	p.grid = control.NewComboboxState(control.ComboboxState[string]{})
	p.virtual = control.NewComboboxState(control.ComboboxState[string]{})
	p.scroll = ui.NewScrollState()
	for i := range 100 {
		p.large = append(p.large, fmt.Sprintf("Item %03d", i+1))
	}
}

// The source's 12 standalone examples and 20 full-collection examples share
// behavior. These three explorers add the independent slots and configurations
// missing from the existing basic/grouped/popup/multiple/state cards.
func (s *State) comboboxCompoundPreview() {

	p := &s.comboboxCompound
	p.initialize()
	display.Card(func() {
		s.cardHeader("Content placement", "Choose a side, alignment and reading direction, then search the framework field.")
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(12)).Children(func() {
			control.Select(signalField(&p.side), control.SelectProps{Label: tr("Content side"), Options: localizedOptions([]control.Option{{Value: "bottom", Label: "Bottom"}, {Value: "top", Label: "Top"}, {Value: "left", Label: "Left"}, {Value: "right", Label: "Right"}, {Value: "inline-start", Label: "Inline start"}, {Value: "inline-end", Label: "Inline end"}})}).Style(mygostyle.Width(150))
			control.Select(signalField(&p.align), control.SelectProps{Label: tr("Content alignment"), Options: localizedOptions([]control.Option{{Value: "start", Label: "Start"}, {Value: "center", Label: "Center"}, {Value: "end", Label: "End"}})}).Style(mygostyle.Width(130))
			control.Select(signalField(&p.highlight), control.SelectProps{Label: tr("Highlight mode"), Options: localizedOptions([]control.Option{{Value: "off", Label: "Manual"}, {Value: "input", Label: "On input"}, {Value: "always", Label: "Always"}})}).Style(mygostyle.Width(150))
		})
		ui.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(16)).Children(func() {
			control.Switch(signalField(&p.rtl), control.SwitchProps{Label: tr("Right to left"), Size: control.Small})
			control.Switch(signalField(&p.extraGap), control.SwitchProps{Label: tr("12 DIP gap"), Size: control.Small})
			control.Switch(signalField(&p.iconAddon), control.SwitchProps{Label: tr("Icon addon"), Size: control.Small})
		})
		type layoutOptions struct {
			direction           ui.Direction
			side, align         string
			extraGap, iconAddon bool
		}
		ui.DynamicOn(func() layoutOptions {
			direction := ui.LeftToRight
			if signalField(&p.rtl).Get() {
				direction = ui.RightToLeft
			}
			return layoutOptions{direction, signalField(&p.side).Get(), signalField(&p.align).Get(),
				signalField(&p.extraGap).Get(), signalField(&p.iconAddon).Get()}
		}, func(options layoutOptions) {
			ui.Box().Style(mygostyle.Width(mygostyle.Fill)).Direction(options.direction).Children(func() {
				control.ComboboxRootFrom(p.layout, func() control.ComboboxRootProps[string] {
					auto := control.ComboboxHighlightOnInput
					switch signalField(&p.highlight).Get() {
					case "off":
						auto = control.ComboboxHighlightOff
					case "always":
						auto = control.ComboboxHighlightAlways
					}
					return control.ComboboxRootProps[string]{Items: compoundFrameworks, Adapter: control.ComboboxStringAdapter(), AutoHighlight: auto}
				}, func(b *control.ComboboxScope[string]) {
					input := control.ComboboxInputProps{Label: tr("Placement framework"), Placeholder: tr("Select a framework"), ShowClear: true}
					content := control.ComboboxContentProps{Side: control.ComboboxSide(options.side), Align: control.ComboboxAlign(options.align)}
					if options.extraGap {
						gap := float32(12)
						content.SideOffset = &gap
					}
					if options.iconAddon {
						input.Addons.InlineStart = func() { material.Icon(outlined.Globe()).Style(mygostyle.Width(16), mygostyle.Height(16)) }
						content.AlignOffset = -28
						content.Width = 240
					}
					b.Input(input)
					b.Content(content, func() { compoundStringList(b, "No frameworks found.") })
				})
			})
		})
	}).Key("combobox-content-explorer").Role(ui.RoleGroup).Label(tr("Combobox content explorer"))
	display.Card(func() {
		s.cardHeader("Destination form", "Combine object values, custom rows and chips with an ordinary form.")
		ui.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(16)).Children(func() {
			control.Switch(signalField(&p.multiple), control.SwitchProps{Label: tr("Multiple destinations"), Size: control.Small})
			control.Switch(signalField(&p.popup), control.SwitchProps{Label: tr("Search in dialog popup"), Size: control.Small})
			control.Switch(signalField(&p.separators), control.SwitchProps{Label: tr("Group separators"), Size: control.Small})
			control.Switch(signalField(&p.noRemove), control.SwitchProps{Label: tr("Hide chip remove buttons"), Size: control.Small})
			control.Switch(signalField(&p.disabled), control.SwitchProps{Label: tr("Disable destination field"), Size: control.Small})
			control.Switch(signalField(&p.readonly), control.SwitchProps{Label: tr("Read only destination"), Size: control.Small})
			control.Switch(signalField(&p.invalid), control.SwitchProps{Label: tr("Show destination error"), Size: control.Small})
		})
		type destinationOptions struct{ multiple, popup, disabled, readonly, invalid bool }
		ui.DynamicOn(func() destinationOptions {
			return destinationOptions{signalField(&p.multiple).Get(), signalField(&p.popup).Get(), signalField(&p.disabled).Get(), signalField(&p.readonly).Get(), signalField(&p.invalid).Get()}
		}, func(options destinationOptions) {
			errorText := ""
			if options.invalid {
				errorText = tr("Choose a destination before continuing.")
			}
			control.Field(control.FieldProps{Label: tr("Trip destinations"), Error: errorText}, p.destinationField)
		})
		control.Input(signalField(&p.email), control.InputProps{Label: tr("Trip contact email"), Placeholder: "you@example.com"})
		control.Button(tr("Submit trip"), control.ButtonProps{}).OnClick(func() {
			p.submitTrip()
		})
		submitted := signalField(&p.submitted)
		ui.Show(func() bool { return submitted.Get() != "" }, func() {
			ui.Text(submitted).Style(mygostyle.FontSize(12), mygostyle.TextColor(theme.TokensOf().MutedForeground))
		})
		control.Button(tr("Choose framework in dialog"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
			signalField(&p.dialog).Set(true)
		})
		overlay.Dialog(signalField(&p.dialog), overlay.DialogProps{Title: tr("Choose a framework"), Description: tr("The suggestions stay within this dialog's focus scope."), Width: 425, Footer: func() {
			control.Button(tr("Confirm framework"), control.ButtonProps{}).OnClick(func() {
				signalField(&p.dialog).Set(false)
			})
		}}, func() {
			control.ComboboxRoot(p.modal, control.ComboboxRootProps[string]{Items: compoundFrameworks, Adapter: control.ComboboxStringAdapter()}, func(b *control.ComboboxScope[string]) {
				b.Input(control.ComboboxInputProps{Label: tr("Dialog framework"), Placeholder: tr("Select a framework")})
				b.Content(control.ComboboxContentProps{}, func() { compoundStringList(b, "No frameworks found.") })
			})
		})
	}).Key("combobox-object-explorer").Role(ui.RoleGroup).Label(tr("Combobox destination form"))
	columns(func() {
		display.Card(func() {
			s.cardHeader("Framework grid", "Use all four arrow keys to navigate the two-column suggestions.")
			control.ComboboxRoot(p.grid, control.ComboboxRootProps[string]{Items: compoundFrameworks, Adapter: control.ComboboxStringAdapter(), Grid: true}, func(b *control.ComboboxScope[string]) {
				b.Input(control.ComboboxInputProps{Label: tr("Grid framework"), Placeholder: tr("Search framework grid")})
				b.Content(control.ComboboxContentProps{}, func() {
					b.Empty("No frameworks found.")
					b.List(control.ComboboxListProps{}, func() {
						ui.Dynamic(func() {
							items := b.FilteredItems()
							for first := 0; first < len(items); first += 2 {
								b.Row(first/2, func() {
									for _, value := range items[first:min(first+2, len(items))] {
										b.Item(value, control.ComboboxItemProps{}, nil)
									}
								})
							}
						})
					})
				})
			})
		}).Key("combobox-grid-explorer").Role(ui.RoleGroup).Label(tr("Combobox grid explorer"))
	}, func() {
		display.Card(func() {
			s.cardHeader("Large collection", "Search 100 items or use the arrow keys to reveal a choice in the scroll window.")
			tokens := theme.TokensReader()
			scale := theme.ControlFontSize(1, 0)
			rowHeight := func() float32 {
				look := selectstyle.Of(tokens().Style)
				return look.OptionHeight(look.Font * scale)
			}
			control.ComboboxRoot(p.virtual, control.ComboboxRootProps[string]{Items: p.large, Adapter: control.ComboboxStringAdapter(), Virtualized: true, Reveal: func(index int) { p.scroll.ScrollTo(0, float32(index)*rowHeight()) }}, func(b *control.ComboboxScope[string]) {
				b.Input(control.ComboboxInputProps{Label: tr("Large collection search"), Placeholder: tr("Search 100 items")})
				b.Content(control.ComboboxContentProps{}, func() {
					b.Empty("No matching items.")
					b.List(control.ComboboxListProps{Scroll: p.scroll}, func() {
						type window struct{ first, end int }
						windowOf := func() window {
							total := len(b.FilteredItems())
							first := min(max(0, int(p.scroll.Y()/rowHeight())-1), max(0, total-12))
							return window{first, min(first+12, total)}
						}
						ui.Box().Style(mygostyle.Height(func() float32 { return float32(windowOf().first) * rowHeight() }))
						ui.For(func() []string {
							at := windowOf()
							return b.FilteredItems()[at.first:at.end]
						}, func(value string) string { return value }, func(value string) {
							b.Item(value, control.ComboboxItemProps{}, nil).Style(mygostyle.Height(rowHeight))
						})
						ui.Box().Style(mygostyle.Height(func() float32 { return float32(len(b.FilteredItems())-windowOf().end) * rowHeight() }))
					})
				})
			})
		}).Key("combobox-virtual-explorer").Role(ui.RoleGroup).Label(tr("Combobox large collection explorer"))
	})
}
func compoundStringList(b *control.ComboboxScope[string], empty string) {
	b.Empty(empty)
	b.List(control.ComboboxListProps{}, func() {
		b.Collection(func(value string, _ int) { b.Item(value, control.ComboboxItemProps{}, nil) })
	})
}
func (p *comboboxCompoundPreviewState) destinationField() ui.Element {
	adapter := control.ComboboxAdapter[compoundDestination]{Key: func(v compoundDestination) string { return v.Code }, Label: func(v compoundDestination) string { return v.Name }, FormValue: func(v compoundDestination) string { return v.Code }, Equal: func(a, b compoundDestination) bool { return a.Code == b.Code }, Disabled: func(v compoundDestination) bool { return v.Code == "no" }}
	groups := []control.ComboboxGroupData[compoundDestination]{{Key: "asia", Label: tr("Asia"), Items: p.destinations[:2]}, {Key: "europe", Label: tr("Europe"), Items: p.destinations[2:]}}
	var root ui.Element
	control.ComboboxRoot(p.destination, control.ComboboxRootProps[compoundDestination]{Groups: groups, Adapter: adapter, Multiple: signalField(&p.multiple).Get(), Disabled: signalField(&p.disabled).Get(), ReadOnly: signalField(&p.readonly).Get(), AutoHighlight: control.ComboboxHighlightOnInput, Filter: func(v compoundDestination, q string) bool {
		return strings.Contains(strings.ToLower(v.Name+" "+v.Region), strings.ToLower(strings.TrimSpace(q)))
	}}, func(b *control.ComboboxScope[compoundDestination]) {
		content := control.ComboboxContentProps{}
		var anchor ui.Element
		if signalField(&p.popup).Get() {
			root = b.Trigger(control.ComboboxTriggerProps{Label: tr("Trip destinations"), Button: control.ButtonProps{Variant: control.Outline, Invalid: signalField(&p.invalid).Get()}}, func() { b.Value(control.ComboboxValueProps{Placeholder: tr("Select destinations")}) }).Style(mygostyle.Width(mygostyle.Fill))
		} else if signalField(&p.multiple).Get() {
			root = b.Chips(control.ComboboxChipsProps{Label: tr("Trip destinations"), Invalid: signalField(&p.invalid).Get()}, func() {
				ui.For(func() []compoundDestination { return p.destination.Get().Values },
					func(value compoundDestination) string { return value.Code },
					func(value compoundDestination) {
						b.Chip(value, control.ComboboxChipProps{HideRemoveSource: signalField(&p.noRemove).Get}, nil)
					})

				b.ChipsInput(control.ComboboxInputProps{Label: tr("Trip destinations"), Placeholder: tr("Add a destination"), OnSubmit: p.submitTrip})
			})
			root.Ref(&anchor)
			content.Anchor = &anchor
		} else {
			parts := b.Input(control.ComboboxInputProps{Label: tr("Trip destinations"), Placeholder: tr("Select a destination"), Invalid: signalField(&p.invalid).Get(), ShowClear: true, OnSubmit: p.submitTrip})
			root = parts.Root
		}
		b.Content(content, func() {
			if signalField(&p.popup).Get() {
				b.Input(control.ComboboxInputProps{Label: tr("Trip destinations"), Placeholder: tr("Search countries or regions"), HideTrigger: true, OnSubmit: p.submitTrip})
			}
			b.Empty("No destinations found.")
			b.List(control.ComboboxListProps{}, func() {
				b.Groups(func(group control.ComboboxGroupData[compoundDestination], index int) {
					if index > 0 {
						ui.Show(signalField(&p.separators).Get, func() { b.Separator() })
					}
					b.Group(group, func() {
						b.Label(tr(group.Label))
						b.Collection(func(value compoundDestination, _ int) {
							b.Item(value, control.ComboboxItemProps{}, func() {
								ui.Column().Style(mygostyle.Gap(2), mygostyle.MinWidth(0)).Children(func() {
									ui.Text(value.Name).Style(mygostyle.FontSize(14), mygostyle.SingleLine(true))
									ui.Text(value.Region+" · "+strings.ToUpper(value.Code)).Style(mygostyle.FontSize(12), mygostyle.TextColor(theme.TokensOf().MutedForeground))
								})
							})
						})
					})
				})
			})
		})
	})
	return root
}
func (p *comboboxCompoundPreviewState) submitTrip() {
	names := []string{}
	if signalField(&p.multiple).Get() {
		for _, value := range p.destination.Get().Values {
			names = append(names, value.Name)
		}
	} else if p.destination.Get().Value.Valid {
		names = append(names, p.destination.Get().Value.Value.Name)
	}
	if len(names) == 0 {
		signalField(&p.submitted).Set("Choose at least one destination.")
		return
	}
	signalField(&p.submitted).Set("Trip saved: " + strings.Join(names, ", "))
}

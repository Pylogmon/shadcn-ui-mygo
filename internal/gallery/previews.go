// Package gallery is the native, executable component showcase.
package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func (s *State) heading(title, description string) {
	ui.Column().Style(style.Gap(10)).Children(func() {
		theme.StyleHeading(display.Typography(tr(title), display.H1).Style(style.FontSize(26)))
		display.Typography(tr(description), display.Muted)
	})
}
func columns(builds ...func()) {
	size := ui.Current().Size()
	stacked := func() bool {
		width := size.Get().Width
		available := width - 48
		if width >= 980 {
			available -= 292
		}
		return available < 720
	}
	root := ui.Row().Style(style.Width(style.Fill), style.Gap(20), style.Align(style.Start),
		style.When(stacked, style.Direction(style.Vertical)))
	root.Children(func() {
		for _, build := range builds {
			ui.Column().Style(style.MinWidth(0), style.Gap(20), style.Dynamic(func() style.Attr {
				if stacked() {
					return style.Of(style.Width(style.Fill), style.NoShrink(true))
				}
				return style.Of(style.Basis(0), style.Grow(1))
			})).Children(build)
		}
	})
}
func (s *State) overview() {
	s.heading("Build something beautiful.", "Thoughtful components for your next native Go app.")
	ui.Row().Style(style.Gap(8)).Children(func() {
		display.Badge(tr("Native"), display.BadgeSecondary)
		display.Badge(tr("Composable"), display.BadgeOutline)
		display.Badge(tr("Themeable"), display.BadgeOutline)
	})
	columns(func() {
		display.Card(func() {
			s.cardHeader("Create an account", "Enter your email below to create your account.")
			control.Button(tr("Continue with GitHub"), control.ButtonProps{Variant: control.Outline}).Style(style.Width(style.Fill))
			ui.Row().Style(style.Gap(12), style.Align(style.Center)).Children(func() {
				display.Separator(false).Style(style.Grow(1))
				display.Typography(tr("OR CONTINUE WITH"), display.Muted).Style(style.FontSize(10))
				display.Separator(false).Style(style.Grow(1))
			})
			control.Field(control.FieldProps{Label: tr("Email")}, func() ui.Element {
				return control.Input(signalField(&s.Email), control.InputProps{Placeholder: "m@example.com"})
			})
			control.Button(tr("Create account"), control.ButtonProps{}).Style(style.Width(style.Fill)).OnClick(func() {
				overlay.Toast(ui.Toast{Title: tr("Welcome aboard"), Description: tr("This demo keeps your data on this device.")})
			})
		})
		display.Card(func() {
			s.cardHeader("Your preferences", "Make yourself at home.")
			control.Switch(signalField(&s.Notifications), control.SwitchProps{Label: tr("Push notifications")})
			control.Checkbox(signalField(&s.Marketing), tr("Send me product updates"), control.CheckboxProps{})
		})
	}, func() {
		display.Card(func() {
			s.cardHeader("Activity", "Your projects are moving forward.")
			display.Chart(localizedChart(display.ChartProps{Labels: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}, Series: []display.ChartSeries{{Name: "Builds", Values: []float64{32, 48, 36, 72, 56, 88}}}, Height: 170, Label: tr("Successful builds this week")}))
			ui.Row().Style(style.Gap(8)).Children(func() {
				display.Badge("+24.8%", display.BadgeSecondary)
				display.Typography(tr("from last week"), display.Muted)
			})
		})
		display.Card(func() {
			s.cardHeader("Team members", "Invite your team to collaborate.")
			for _, person := range []struct{ name, email, initial string }{{"Sofia Davis", "sofia@example.com", "SD"}, {"Jackson Lee", "jackson@example.com", "JL"}} {
				display.Item(display.ItemProps{Title: tr(person.name), Description: tr(person.email), Leading: func() { display.Avatar(display.AvatarProps{Fallback: person.initial, Size: 36}) }, Trailing: func() { display.Badge(tr("Member"), display.BadgeOutline) }})
			}
		})
	})
	s.componentPreview("card", func() { s.cardCompositions.view(s.Popovers, s.Config.NativeMenus) })
}
func (s *State) controls() {
	s.heading("Forms & controls", "Keyboard-ready building blocks with controlled state.")
	display.Card(func() {
		s.cardHeader("Buttons", "Six variants. Consistent sizing and focus treatment.")
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			for i, label := range []string{"Default", "Secondary", "Outline", "Ghost", "Soft", "Link"} {
				control.Button(tr(label), control.ButtonProps{Variant: control.Variant(i)})
			}
			control.Button(tr("Disabled"), control.ButtonProps{Disabled: true})
		})
	})
	s.componentPreview("button", func() { s.buttonCompositions.view(s.Popovers, s.Config.NativeMenus) })
	columns(func() {
		display.Card(func() {
			s.cardHeader("Profile", "Labels, descriptions and inline validation.")
			control.Field(control.FieldProps{Label: tr("Full name"), Required: true}, func() ui.Element { return control.Input(signalField(&s.Name), control.InputProps{}) })
			control.Field(control.FieldProps{Label: tr("Bio"), Description: tr("Tell us a little about yourself.")}, func() ui.Element {
				return control.TextareaWith(signalField(&s.Bio), control.TextareaProps{Placeholder: tr("I build things with Go…")}, control.TextareaResizeProps{State: signalField(&s.bioResize), Label: tr("Resize bio")}).Root
			})
			control.InputGroup(control.InputGroupProps{Prefix: "https://", Suffix: ".dev", Label: tr("Website name")}, func() ui.Element {
				return control.Input(signalField(&s.websiteName), control.InputProps{Placeholder: tr("your-name")})
			})
			s.otpPreview()
		})
	}, func() {
		display.Card(func() {
			s.cardHeader("Make a choice", "Select, search, toggle and adjust.")
			selectProps := control.SelectProps{Label: tr("Framework"), Options: localizedOptions([]control.Option{{Value: "go", Label: "Go / MyGo"}, {Value: "rust", Label: "Rust"}, {Value: "swift", Label: "Swift"}})}
			if s.Config.NativeMenus {
				desktop.NativeSelect(signalField(&s.Framework), selectProps)
			} else {
				if _, err := previewSelect(s.Popovers, "preview-framework", signalField(&s.Framework), selectProps); err != nil {
					s.popupError(err)
				}
			}
			control.RadioGroup(signalField(&s.Plan), control.RadioGroupProps{Label: tr("Plan"), Orientation: ui.Vertical, Description: tr("Choose your workspace plan."), Options: localizedOptions([]control.Option{{Value: "free", Label: "Free", Description: "For personal projects"}, {Value: "pro", Label: "Pro", Description: "For growing teams"}, {Value: "team", Label: "Team", Description: "For your organization"}})})
			control.Switch(signalField(&s.Notifications), control.SwitchProps{Label: tr("Notifications")})
			control.Checkbox(signalField(&s.Checked), tr("Accept terms and conditions"), control.CheckboxProps{})
			control.Slider(signalField(&s.Slider), control.SliderProps{Min: 0, Max: 100, Step: 1, Label: tr("Volume")})
			volume := tr("Volume: %.0f%%")
			ui.Text(func() string { return fmt.Sprintf(volume, signalField(&s.Slider).Get()) }).
				Style(style.FontSize(14), style.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
			control.Toggle(signalField(&s.Bold), tr("Bold"), control.ToggleProps{Outline: true})
		})
	})
	s.choiceVariantsPreview()
	s.recipeChoicesPreview()
	s.componentPreview("switch", func() { s.switchCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("toggle", func() { s.toggleCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("toggle-group", func() { s.toggleGroupCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("checkbox", func() { s.checkboxCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("radio", func() { s.radioCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("textarea", func() {
		s.textareaCompositions.nativeSource = func() bool {
			signalField(&s.appearanceChanged).Get()
			return s.Config.NativeMenus
		}
		s.textareaCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("input", func() {
		s.inputCompositions.nativeSource = func() bool {
			signalField(&s.appearanceChanged).Get()
			return s.Config.NativeMenus
		}
		s.inputCompositions.view(s.Window, s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("input-otp", func() {
		s.otpCompositions.nativeSource = func() bool {
			signalField(&s.appearanceChanged).Get()
			return s.Config.NativeMenus
		}
		s.otpCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("slider", func() { s.sliderCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("color-picker", func() { s.colorPicker.view() })
	s.componentPreview("select", func() { s.selectCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("native-select", func() {
		s.nativeSelectCompositions.nativeSource = s.nativeMenus
		s.nativeSelectCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("label", func() {
		s.labelCompositions.nativeSource = s.nativeMenus
		s.labelCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("booking", func() { s.typedInputs.view(s.Window) })
	s.componentPreview("field", func() {
		s.fieldCompositions.nativeSource = func() bool {
			signalField(&s.appearanceChanged).Get()
			return s.Config.NativeMenus
		}
		s.fieldCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("input-group", func() {
		s.inputGroupCompositions.view(s.Popovers, s.Config.NativeMenus, signalField(&s.loadingStatic).Get)
	})
	s.inputGroups.view(s.Popovers, s.Config.NativeMenus)
	s.componentPreview("button-group", func() { s.controlCompounds.buttonGroups(s.Popovers, s.Config.NativeMenus) })
	s.sliderRangesPreview()
	s.comboboxPreview()
	s.comboboxCompoundPreview()
}
func (s *State) displays() {
	s.heading("Data & display", "Readable information, useful feedback and considered details.")
	columns(func() {
		display.Card(func() {
			s.cardHeader("Calendar", "Browse months and choose a date.")
			s.previewDatePicker()
			s.previewDateRangePicker()
			display.Calendar(signalField(&s.Date))
		})
		display.Card(func() {
			s.cardHeader("Loading states", "")
			display.Progress(.65)
			display.Skeleton(display.SkeletonProps{})
			display.Skeleton(display.SkeletonProps{Width: 180})
			display.Spinner()
		})
	}, func() {
		s.avatarsPreview()
		s.controlCompounds.avatar(s.Popovers, s.Config.NativeMenus)
		display.Card(func() {
			s.cardHeader("Frequently asked", "Composable disclosure patterns.")
			display.Accordion(display.AccordionProps{Single: true, Bordered: true, Items: []display.AccordionItem{{Key: "native", Title: tr("Is this a native app?"), Open: signalField(&s.Accordion), Content: func() {
				display.Typography(tr("Yes. Every component is rendered by MyGo using Go, with native input and accessibility."), display.Paragraph)
			}}, {Key: "themes", Title: tr("How do themes work?"), Open: signalField(&s.AccordionTheme), Content: func() {
				display.Typography(tr("Semantic colors adapt to your palette, appearance and local theme scope."), display.Paragraph)
			}}, {Key: "future", Title: tr("Premium options"), Open: signalField(&s.AccordionDisabled), Disabled: true}}})
			display.CollapsibleWith(signalField(&s.Collapsible), display.CollapsibleProps{Label: tr("More details"), KeepMounted: true, Content: func() {
				display.Typography(tr("Your notes stay here when this section closes."), display.Muted)
				control.Input(signalField(&s.Bio), control.InputProps{Label: tr("Preview notes"), Placeholder: tr("Add a note…")})
			}})
		})
		display.Alert(display.AlertProps{Title: tr("Everything is up to date"), Description: tr("Your workspace is ready for the next idea.")})
		display.CodeBlock(display.CodeBlockProps{Title: "main.go", Language: "go", Code: "func view() {\n    theme.Apply()\n    control.Button(\"Hello, Go\", control.ButtonProps{})\n}", LineNumbers: true, Height: 130})
	})
	s.componentPreview("disclosure", func() { s.disclosureCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("calendar", func() { s.calendarCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("date-picker", func() { s.datePickerCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.recipeProgressPreview()
	s.componentPreview("progress", func() { s.progressCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.recipeAvatarPreview()
	s.componentPreview("avatar", func() { s.avatarCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.recipeSkeletonPreview()
	s.componentPreview("skeleton", func() {
		s.skeletonCompositions.nativeSource = s.nativeMenus
		s.skeletonCompositions.view(s.Popovers, s.Config.NativeMenus, signalField(&s.loadingStatic))
	})
	s.componentPreview("table", func() { s.tableCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.tableCompositionPreview()
	display.Card(func() {
		s.cardHeader("Recent invoices", "Sortable columns and paginated rows.")
		display.DataTable(&s.Table, display.DataTableProps[invoice]{Rows: invoices, Label: tr("Invoices"), Key: func(i invoice) any { return i.ID }, Columns: []display.DataColumn[invoice]{{ID: "id", Title: tr("Invoice"), Value: func(i invoice) string { return i.ID }}, {ID: "status", Title: tr("Status"), Value: func(i invoice) string { return tr(i.Status) }}, {ID: "amount", Title: tr("Amount"), Value: func(i invoice) string { return fmt.Sprintf("$%.2f", i.Amount) }, Compare: func(a, b invoice) int {
			if a.Amount < b.Amount {
				return -1
			}
			if a.Amount > b.Amount {
				return 1
			}
			return 0
		}}}})
	})
	s.componentPreview("data-table", func() { s.dataTableCompositions.view(s.Popovers, s.Config.NativeMenus, &s.payments) })
	s.componentPreview("resizable", func() { s.resizableCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.workspacePreview()
	s.chartCompositionPreview()
	s.chartSourcePreview()
	s.carouselPreview()
}

type invoice struct {
	ID, Status string
	Amount     float64
}

var invoices = []invoice{{"INV001", "Paid", 250}, {"INV002", "Pending", 150}, {"INV003", "Paid", 350}, {"INV004", "Processing", 450}}

func (s *State) overlays() {
	s.heading("Overlays", "Focused interactions, with native dismissal and focus restoration.")
	display.Card(func() {
		s.cardHeader("Open something", "Try Escape, Tab, the arrow keys and an outside click.")
		ui.Row().Style(style.Gap(12), style.Wrap(true)).Children(func() {
			control.Button(tr("Edit profile"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				signalField(&s.Dialog).Set(true)
			})
			control.Button(tr("Open sheet"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				signalField(&s.Sheet).Set(true)
			})
			b := control.Button(tr("Popover"), control.ButtonProps{Variant: control.Outline})
			s.previewPopover(b)
			b = control.Button(tr("Hover for a tip"), control.ButtonProps{Variant: control.Outline})
			s.previewTooltip(b)
			b = control.Button(tr("Preview author"), control.ButtonProps{Variant: control.Outline})
			s.previewHoverCard(b)
			s.previewMenu("preview-dropdown", "Open menu", overlay.MenuProps{Items: []overlay.MenuItem{{Key: "profile", Label: tr("Profile")}, {Key: "settings", Label: tr("Settings")}, {Separator: true}, {Key: "logout", Label: tr("Log out"), Destructive: true}}})
			control.Button(tr("Show toast"), control.ButtonProps{}).OnClick(func() {
				overlay.Toast(ui.Toast{Title: tr("Event created"), Description: tr("Monday, November 9 at 9:00 AM")})
			})
		})
	})
	s.notificationsPreview()
	display.Card(func() {
		s.cardHeader("Command palette", "Search by name. Select with the keyboard.")
		overlay.Command(signalField(&s.commandPreviewQuery), overlay.CommandProps{InputLabel: tr("Example command search"), Items: []overlay.CommandItem{{Value: "calendar", Label: tr("Calendar"), Group: tr("Suggestions")}, {Value: "search", Label: tr("Search"), Group: tr("Suggestions")}, {Value: "settings", Label: tr("Settings"), Group: tr("Workspace")}}})
	})
	s.componentPreview("dialog", func() {
		s.dialogCompositions.nativeSource = s.nativeMenus
		s.dialogCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("alert-dialog", func() {
		s.alertDialogCompositions.nativeSource = s.nativeMenus
		s.alertDialogCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("sheet", func() {
		s.sheetCompositions.nativeSource = s.nativeMenus
		s.sheetCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("drawer", func() {
		s.drawerCompositions.nativeSource = s.nativeMenus
		s.drawerCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.componentPreview("command", func() { s.commandCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("toast", func() { s.baseToastCompositions.view(s, true) })
	s.componentPreview("sonner", func() { s.sonnerCompositions.view(s, false) })
	s.componentPreview("tooltip", func() { s.tooltipCompositions.view(s.Popovers, s.Config.NativeMenus) })
	ui.DynamicOn(s.nativeMenus, func(native bool) {
		popover, hover := s.popupCompositions.view(s.Popovers, native)
		s.revealComponent("popover", popover)
		s.revealComponent("hover-card", hover)
	})
	s.componentPreview("dropdown-menu", func() { s.dropdownCompositions.view(s.Popovers, s.Config.NativeMenus) })
}
func (s *State) themes() {
	s.heading("Colors that work together.", "Your base, accent and chart selections apply to every semantic token.")
	for _, dark := range []bool{false, true} {
		p := s.Config
		if dark {
			p.Appearance = theme.DarkMode
		} else {
			p.Appearance = theme.LightMode
		}
		t := p.Tokens(dark)
		theme.Scope(t).Style(style.Width(style.Fill), style.Padding(24), style.Gap(16), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Background), style.TextColor(t.Foreground)).Children(func() {
			label := "Light"
			if dark {
				label = "Dark"
			}
			theme.StyleHeading(ui.Text(tr(label)).Style(style.FontSize(20), style.FontWeight(600)))
			ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
				control.Button(tr("Primary"), control.ButtonProps{})
				control.Button(tr("Secondary"), control.ButtonProps{Variant: control.Secondary})
				control.Button(tr("Outline"), control.ButtonProps{Variant: control.Outline})
				control.Button(tr("Soft"), control.ButtonProps{Variant: control.Soft})
				control.Button(tr("Success"), control.ButtonProps{Color: &style.Palette.Success})
				control.Button(tr("Warning"), control.ButtonProps{Variant: control.Outline, Color: &style.Palette.Warning})
				control.Button(tr("Destructive"), control.ButtonProps{Variant: control.Soft, Color: &t.Destructive})
				control.Button(tr("Success"), control.ButtonProps{Variant: control.Ghost, Color: &style.Palette.Success})
				control.Button(tr("Warning"), control.ButtonProps{Variant: control.Link, Color: &style.Palette.Warning})
			})
			ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
				display.Badge(tr("Soft"), display.BadgeSoft)
				display.BadgeWith(tr("Success"), display.BadgeProps{Color: &style.Palette.Success})
				display.BadgeWith(tr("Warning"), display.BadgeProps{Variant: display.BadgeOutline, Color: &style.Palette.Warning})
				display.BadgeWith(tr("Destructive"), display.BadgeProps{Variant: display.BadgeSoft, Color: &t.Destructive})
				display.BadgeWith(tr("Success"), display.BadgeProps{Variant: display.BadgeGhost, Color: &style.Palette.Success})
				display.BadgeWith(tr("Warning"), display.BadgeProps{Variant: display.BadgeLink, Color: &style.Palette.Warning})
			})
			ui.Row().Style(style.Gap(10), style.Wrap(true)).Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for _, color := range []struct {
					name  string
					color style.Color
				}{{"background", t.Background}, {"foreground", t.Foreground}, {"primary", t.Primary}, {"muted", t.Muted}, {"accent", t.Accent}, {"border", t.Border}, {"ring", t.Ring}, {"chart-1", t.Chart1}, {"chart-2", t.Chart2}, {"chart-3", t.Chart3}, {"chart-4", t.Chart4}, {"chart-5", t.Chart5}} {
					ui.Column().Style(style.Gap(6)).Children(func() {
						ui.Box().Style(style.Width(56), style.Height(40), style.Radius(5), style.Background(color.color), style.BorderWidth(1), style.BorderColor(t.Border))
						ui.Text(color.name).Style(style.FontSize(10), style.TextColor(t.MutedForeground))
					})
				}
			})
		})
	}
}

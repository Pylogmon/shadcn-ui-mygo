package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type previewState struct {
	saved, enabled, checked, bold, details *ui.Signal[bool]
	dialog, popover, drawer, sheet         *ui.Signal[bool]
	menu, confirm, command                 *ui.Signal[bool]
	name, notes, code, framework, plan     *ui.Signal[string]
	message, suggestion, action, query     *ui.Signal[string]
	volume                                 *ui.Signal[float64]
	page, tab, slide                       *ui.Signal[int]
	panel                                  *ui.Signal[float32]
	date                                   *ui.Signal[time.Time]
	preset                                 *ui.Signal[string]
	color                                  *ui.Signal[style.Color]
}

func newPreview() *previewState {
	return &previewState{
		saved: ui.NewSignal(false), enabled: ui.NewSignal(true), checked: ui.NewSignal(false), bold: ui.NewSignal(false), details: ui.NewSignal(false),
		dialog: ui.NewSignal(false), popover: ui.NewSignal(false), drawer: ui.NewSignal(false), sheet: ui.NewSignal(false),
		menu: ui.NewSignal(false), confirm: ui.NewSignal(false), command: ui.NewSignal(false),
		name: ui.NewSignal(""), notes: ui.NewSignal(""), code: ui.NewSignal(""), framework: ui.NewSignal("Go"), plan: ui.NewSignal("personal"),
		message: ui.NewSignal(""), suggestion: ui.NewSignal(""), action: ui.NewSignal(""), query: ui.NewSignal(""),
		volume: ui.NewSignal(float64(64)), page: ui.NewSignal(1), tab: ui.NewSignal(0), slide: ui.NewSignal(0), panel: ui.NewSignal(float32(80)),
		preset: ui.NewSignal("neutral"), color: ui.NewSignal(style.Hex("#193cb8")), date: ui.NewSignal(time.Now()),
	}
}

var previews = map[string]func(*previewState){
	"home": (*previewState).showcase, "quickstart": (*previewState).buttons,
	"theme": (*previewState).themes, "buttons": (*previewState).buttons,
	"forms": (*previewState).forms, "choices": (*previewState).choices,
	"content": (*previewState).content, "data": (*previewState).data,
	"layout": (*previewState).layout, "navigation": (*previewState).navigation,
	"overlays": (*previewState).overlays, "conversation": (*previewState).conversation,
}

func (s *previewState) view(name string) {
	ui.DynamicOn(s.preset.Get, func(preset string) { s.render(name, preset) })
}

func (s *previewState) render(name, preset string) {
	c := ui.Current()
	appearance := theme.Controller{Preset: preset}
	if name == "home" {
		appearance.Radius = 14
	}
	appearance.Apply()
	padding, maxWidth := float32(20), float32(620)

	t := theme.TokensOf()
	background := t.Background
	if name == "home" {
		padding, maxWidth = 4, 1320
		if t.Dark {
			background = style.Hex("#101010")
		}
	}
	size := c.Size()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(padding),
		style.When(func() bool { return name != "home" && size.Get().Width < 360 }, style.Padding(12)),
		style.Background(background)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MaxWidth(maxWidth), style.AlignSelf(style.Center), style.Gap(12)).Children(func() {
			previews[name](s)
		})
	})
}

func (s *previewState) showcase() {
	size := ui.Current().Size()
	ui.DynamicOn(func() int {
		width := size.Get().Width
		switch {
		case width < 640:
			return 1
		case width < 1080:
			return 2
		default:
			return 4
		}
	}, s.showcaseColumns)
}
func (s *previewState) showcaseColumns(count int) {
	if count == 1 {
		s.projectCard()
		s.activityCard()
		return
	}
	columns := [][]func(){
		{s.projectCard, s.buildCard},
		{s.activityCard, s.chatCard},
	}
	if count == 4 {
		columns = [][]func(){
			{s.editorCard, s.buildCard},
			{s.activityCard, s.codeCard},
			{s.projectCard},
			{s.chatCard},
		}
	}
	ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Align(style.Start)).Children(func() {
		for index, column := range columns {
			ui.Column().Key(index).Style(style.Basis(0), style.Grow(1), style.MinWidth(0), style.Gap(16)).Children(func() {
				for _, show := range column {
					show()
				}
			})
		}
	})
}

func (s *previewState) editorCard() {
	display.CardWith(display.CardProps{Spacing: 18}, display.CardSlots{
		Title: "Editor controls",
		Content: func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
				ui.Row().Style(style.Wrap(true), style.Gap(10), style.Align(style.Center)).Children(func() {
					control.Toggle(s.bold, "Bold", control.ToggleProps{AlignSelf: style.Center, Outline: true})
					control.Checkbox(s.checked, "Auto-save", control.CheckboxProps{AlignSelf: style.Center})
				})
				display.Separator(false)
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween)).Children(func() {
					ui.Text("Zoom")
					ui.Text(func() string { return fmt.Sprintf("%.0f%%", s.volume.Get()) }).Style(style.TextColor(theme.TokensOf().MutedForeground))
				})
				control.Slider(s.volume, control.SliderProps{Min: 50, Max: 150, Step: 5, Label: "Zoom"}).Style(style.Width(style.Fill))
			})
		},
	}).Style(style.Width(style.Fill))
}

func (s *previewState) codeCard() {
	display.CodeBlock(display.CodeBlockProps{
		Title: "main.go", Language: "go", Code: "theme.Apply()\ncontrol.Button(\"Save\",\n    control.ButtonProps{})",
		FitContent: true, Wrap: true, Size: display.CodeBlockSmall,
	}).Style(style.Width(style.Fill))
}

func (s *previewState) chatCard() {
	display.CardWith(display.CardProps{Spacing: 18, HeaderBorder: true}, display.CardSlots{
		Title: "Team chat",
		Content: func() {
			conversation.MessageGroup(func() {
				conversation.Message(conversation.MessageProps{Sender: "Build bot"}, func() {
					conversation.Bubble(conversation.BubbleProps{Variant: conversation.Secondary}, func() {
						ui.Text("The desktop build is ready.")
					})
				})
				reply := func() string {
					if value := s.message.Get(); value != "" {
						return value
					}
					return "I’ll review it now."
				}
				conversation.Bubble(conversation.BubbleProps{Align: conversation.End}, func() {
					ui.Text(reply).Style(style.MaxLines(2))
				})
			})
		},
		Footer: func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(8), style.Align(style.Center)).Children(func() {
				control.Input(s.notes, control.InputProps{Label: "Reply", Placeholder: "Write a reply"}).Style(style.Basis(0), style.Grow(1), style.MinWidth(0))
				control.Button("Send", control.ButtonProps{}).Disabled(func() bool { return strings.TrimSpace(s.notes.Get()) == "" }).OnClick(func() { s.send() })
			})
		},
	}).Style(style.Width(style.Fill))
}

func (s *previewState) send() {
	s.message.Set(strings.TrimSpace(s.notes.Peek()))
	s.notes.Set("")
}

func (s *previewState) projectCard() {
	display.CardWith(display.CardProps{Label: "Workspace settings"}, display.CardSlots{
		Title: "Workspace settings", Description: "Manage your project and preferences.",
		Action: func() { display.Badge("Live", display.BadgeSoft) },
		Content: func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
				control.Input(s.name, control.InputProps{Label: "Project name", Placeholder: "Studio workspace"}).Style(style.Width(style.Fill))
				control.Switch(s.enabled, control.SwitchProps{Label: "Email notifications"})
			})
		},
		Footer: func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				control.Button("Save changes", control.ButtonProps{}).OnClick(func() { s.saved.Set(true) })
				ui.Show(s.saved, func() { ui.Text("Changes saved").Role(ui.RoleStatus) })
			})
		},
	}).Style(style.Width(style.Fill))
}

func (s *previewState) activityCard() {
	display.CardWith(display.CardProps{}, display.CardSlots{
		Title: "Weekly activity", Description: "Deployments by day.",
		Action: func() { display.Badge("6 days", display.BadgeOutline) },
		Content: func() {
			activityChart(126)
		},
	}).Style(style.Width(style.Fill))
}

func (s *previewState) buildCard() {
	display.CardWith(display.CardProps{}, display.CardSlots{
		Title: "Build status",
		Content: func() {
			ui.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
				display.Progress(.68, display.ProgressProps{Label: "Upload artifacts"})
				display.Separator(false)
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
					ui.Text("macOS")
					display.Badge("Ready", display.BadgeSoft)
				})
				ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
					ui.Text("Windows")
					display.Badge("Building", display.BadgeOutline)
				})
			})
		},
	}).Style(style.Width(style.Fill))
}

func (s *previewState) buttons() {
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		control.Button("Save changes", control.ButtonProps{}).OnClick(func() { s.saved.Set(true) })
		control.Button("Reset", control.ButtonProps{Variant: control.Outline}).OnClick(func() { s.saved.Set(false) })
		control.Button("Disabled", control.ButtonProps{Disabled: true})
	})
	control.ButtonGroup(func() {
		control.ButtonGroupItem(control.Button("Day", control.ButtonProps{Variant: control.Outline}))
		control.ButtonGroupItem(control.Button("Week", control.ButtonProps{Variant: control.Outline}))
	})
	label := func() string {
		if s.saved.Get() {
			return "Changes saved."
		}
		return "No changes saved."
	}
	ui.Text(label).Role(ui.RoleStatus).Style(style.TextColor(theme.TokensOf().MutedForeground))
}

func (s *previewState) forms() {
	control.Field(control.FieldProps{Label: "Name", Description: "Shown on your profile."}, func() ui.Element {
		return control.Input(s.name, control.InputProps{Placeholder: "Ada Lovelace"}).Style(style.Width(style.Fill))
	})
	control.Textarea(s.notes, control.TextareaProps{Label: "Notes", Placeholder: "Tell us about your project."}).Style(style.Width(style.Fill))
	control.InputOTP(s.code, control.InputOTPProps{Length: 6, Groups: []int{3, 3}, Label: "Verification code", DigitsOnly: true})
}

func (s *previewState) choices() {
	ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
		control.Checkbox(s.checked, "Send a receipt", control.CheckboxProps{})
		control.Switch(s.enabled, control.SwitchProps{Label: "Notifications"})
		control.Toggle(s.bold, "Bold", control.ToggleProps{})
	})
	control.RadioGroup(s.plan, control.RadioGroupProps{Options: []control.Option{
		{Value: "personal", Label: "Personal"}, {Value: "team", Label: "Team"},
	}})
	control.Select(s.framework, control.SelectProps{Label: "Language", Options: []control.Option{
		{Value: "Go", Label: "Go"}, {Value: "Rust", Label: "Rust"}, {Value: "Swift", Label: "Swift"},
	}})
	control.Slider(s.volume, control.SliderProps{Min: 0, Max: 100, Step: 1, Label: "Volume"}).Style(style.Width(style.Fill))
	ui.Text(func() string { return fmt.Sprintf("Volume: %.0f%%", s.volume.Get()) })
	control.Combobox(s.suggestion, control.ComboboxProps{Label: "Editor", Placeholder: "Find an editor", Options: []control.Option{
		{Value: "VS Code", Label: "VS Code"}, {Value: "Vim", Label: "Vim"}, {Value: "Zed", Label: "Zed"},
	}}).Style(style.Width(style.Fill))
	control.ColorPicker(s.color, control.ColorPickerProps{Label: "Accent color", SwatchSize: 28})
}

func (s *previewState) content() {
	display.CardWith(display.CardProps{Size: display.CardSmall}, display.CardSlots{
		Title: "Release notes", Description: "Your latest workspace update.",
		Action: func() { display.Badge("New", display.BadgeSoft) },
		Content: func() {
			display.Typography("Your team can now share presets.", display.Paragraph)
			display.Collapsible("Read more", s.details, func() {
				ui.Text("Presets are available in workspace settings.")
			})
		},
	}).Style(style.Width(style.Fill))
	display.Alert(display.AlertProps{Title: "Up to date", Description: "All changes are synced."}).Style(style.Width(style.Fill))
	ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		display.Avatar(display.AvatarProps{Fallback: "AL"})
		ui.Text("Ada Lovelace")
		display.Kbd("Esc")
	})
	display.Item(display.ItemProps{Title: "Build artifacts", Description: "2 files", Variant: display.ItemOutline}).Style(style.Width(style.Fill))
	display.CodeBlock(display.CodeBlockProps{Title: "main.go", Language: "go", Code: "theme.Apply()", FitContent: true})
}

func activityChart(height float32) {
	display.Chart(display.ChartProps{
		Kind: display.BarChart, Label: "Deployments", Height: height,
		Labels:                  []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat"},
		Series:                  []display.ChartSeries{{Name: "Deployments", Values: []float64{10, 18, 13, 24, 20, 28}}},
		Cartesian:               display.ChartCartesianProps{HideValueAxis: true},
		TooltipFollowInspection: true,
	})
}

func (s *previewState) data() {
	activityChart(176)
	display.TableWith(display.TableOptions{},
		display.TableHeader(display.TableRow(display.TableRowProps{},
			display.TableHead("Environment"), display.TableHead("Status"))),
		display.TableBody(
			display.TableRow(display.TableRowProps{}, display.TableCell("Production"), display.TableCell("Ready")),
			display.TableRow(display.TableRowProps{}, display.TableCell("Staging"), display.TableCell("Building")),
		),
	)
}

func (s *previewState) layout() {
	display.Calendar(s.date)
	display.Separator(false)
	display.Accordion(display.AccordionProps{Single: true, DefaultOpenKeys: []string{}, Items: []display.AccordionItem{
		{Key: "project", Title: "Project details", Description: "Created for the desktop app."},
	}})
	display.Resizable(s.panel, display.ResizableProps{Min: 45, Max: 260}, func() {
		ui.Text("Files").Style(style.Padding(8))
	}, func() {
		ui.Text("Editor").Style(style.Padding(8))
	}).Style(style.Height(54))
	display.Carousel(s.slide, 3, func(i int) {
		ui.Box().Style(style.Width(style.Fill), style.Height(68), style.Align(style.Center), style.Justify(style.Center), style.Radius(8), style.Background(theme.TokensOf().Muted)).Children(func() {
			ui.Textf("Slide %d", i+1)
		})
	})
}

func (s *previewState) navigation() {
	navigation.Breadcrumb([]navigation.BreadcrumbItem{{Label: "Workspace"}, {Label: "Projects"}})
	navigation.Tabs(s.tab, navigation.TabsProps{Variant: navigation.TabsLine, Items: []navigation.TabItem{
		{Key: "account", Label: "Account"}, {Key: "security", Label: "Security"},
	}}, func(i int) {
		ui.Box().Style(style.Width(style.Fill), style.Padding(12)).Children(func() {
			ui.Text([]string{"Manage profile and preferences.", "Review sign-in settings."}[i])
		})
	})
	navigation.Pagination(s.page, navigation.PaginationProps{Pages: 5, Compact: true})
	ui.Text(func() string { return fmt.Sprintf("Page %d of 5", s.page.Get()) })
}

func (s *previewState) overlays() {
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		control.Button("Open dialog", control.ButtonProps{}).OnClick(func() { s.dialog.Set(true) })
		anchor := control.Button("Popover", control.ButtonProps{Variant: control.Outline})

		overlay.InWindowPopover(anchor, s.popover, overlay.PopoverProps{}, func() {
			ui.Text("Changes are saved locally.").Style(style.Padding(12))
		})
		control.Button("Show toast", control.ButtonProps{Variant: control.Outline}).OnClick(func() { overlay.Toast(ui.Toast{Title: "Project saved"}) })
		tip := control.Button("Tooltip", control.ButtonProps{Variant: control.Ghost})
		overlay.InWindowTooltip(tip, "Workspace shortcuts", overlay.TooltipProps{})
	})
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		control.Button("Drawer", control.ButtonProps{Variant: control.Outline}).OnClick(func() { s.drawer.Set(true) })
		control.Button("Sheet", control.ButtonProps{Variant: control.Outline}).OnClick(func() { s.sheet.Set(true) })
		control.Button("Confirm", control.ButtonProps{Variant: control.Outline}).OnClick(func() { s.confirm.Set(true) })
		control.Button("Command", control.ButtonProps{Variant: control.Outline}).OnClick(func() { s.command.Set(true) })
		overlay.InWindowDropdownMenu(s.menu, overlay.MenuProps{OnChoose: func(chosen string) { s.action.Set("Project " + chosen) }, Items: []overlay.MenuItem{
			{Key: "duplicated", Label: "Duplicate project"}, {Key: "archived", Label: "Archive project"},
		}}, func(trigger ui.Element) {
			control.StyleButton(trigger, "Project menu", control.ButtonProps{Variant: control.Outline})
		})
	})
	ui.Show(func() bool { return s.action.Get() != "" }, func() { ui.Text(s.action).Role(ui.RoleStatus) })
	overlay.Dialog(s.dialog, overlay.DialogProps{Title: "Rename project", Description: "Choose a name for the workspace."}, func() {
		control.Input(s.name, control.InputProps{Label: "Project name"}).Style(style.Width(style.Fill))
		control.Button("Done", control.ButtonProps{}).OnClick(func() { s.dialog.Set(false) })
	})
	overlay.Drawer(s.drawer, overlay.DrawerProps{Title: "Workspace activity", Side: overlay.Bottom, Height: 180, ShowSwipeHandle: true}, func() {
		ui.Text("The workspace is up to date.")
	})
	overlay.Sheet(s.sheet, overlay.SheetProps{Title: "Project details", Side: overlay.Right}, func() {
		ui.Text("Visibility: private")
	})
	overlay.AlertDialog(s.confirm, overlay.AlertDialogProps{Title: "Archive project?", ActionLabel: "Archive", CancelLabel: "Cancel", Small: true,
		OnAction: func() { s.confirm.Set(false); s.action.Set("Project archived") },
	})
	overlay.CommandDialog(s.command, s.query, overlay.CommandProps{Placeholder: "Search project actions", Items: []overlay.CommandItem{
		{Label: "Open settings", Value: "Settings opened"}, {Label: "Show activity", Value: "Activity opened"},
	}, OnSelect: func(item overlay.CommandItem) { s.action.Set(item.Value) }})
	overlay.Toaster()
}

func (s *previewState) conversation() {
	conversation.Marker("Workspace assistant", conversation.MarkerProps{})
	conversation.Message(conversation.MessageProps{}, func() {
		conversation.Bubble(conversation.BubbleProps{}, func() {
			ui.Text("The build is ready for review.")
		})
		conversation.Attachment(conversation.AttachmentProps{Name: "build-report.pdf", SizeBytes: 86_400})
	})
	control.Input(s.notes, control.InputProps{Label: "Reply", Placeholder: "Write a message"}).Style(style.Width(style.Fill))
	control.Button("Send", control.ButtonProps{}).Disabled(func() bool { return strings.TrimSpace(s.notes.Get()) == "" }).OnClick(s.send)
	ui.Show(func() bool { return s.message.Get() != "" }, func() {
		conversation.Bubble(conversation.BubbleProps{}, func() {
			ui.Text(s.message)
		})
	})
}

func (s *previewState) themes() {
	ui.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
		for _, preset := range []string{"blue", "rose", "green"} {
			control.Button(preset, control.ButtonProps{Variant: control.Outline}).Key(preset).OnClick(func() { s.preset.Set(preset) })
		}
	})
	display.CardWith(display.CardProps{}, display.CardSlots{
		Title: "Workspace theme", Description: "Choose a color above.",
		Content: func() {
			display.Badge("Active", display.BadgeSoft)
			control.Button("Primary action", control.ButtonProps{})
			display.Progress(.68, display.ProgressProps{Label: "Setup progress"})
		},
	}).Style(style.Width(style.Fill))
}

package gallery

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Application drafts survive configuration and page changes.
type controlCompoundsPreviewState struct {
	sourceRecipePicker
	ready                                        bool
	voice, following                             *ui.Signal[bool]
	query, message, amount, name, task, currency *ui.Signal[string]
	label, action, avatarAction, error           *ui.Signal[string]
	mediaLevel, additions                        *ui.Signal[int]
	copied                                       string
	copySerial, popupMount                       uint64
	taskKey                                      string
	editors                                      map[string]*ui.TextInputElement
	latestFocus                                  *compoundEditorFocus
}

type compoundEditorFocus struct {
	id         string
	start, end int
}

func (p *controlCompoundsPreviewState) rememberEditorFocus() {
	p.latestFocus = nil
	for id, field := range p.editors {
		if field.Focused() {
			start, end := field.TextSelection()
			p.latestFocus = &compoundEditorFocus{id, start, end}
			return
		}
	}
}

func (p *controlCompoundsPreviewState) input(id string, value *ui.Signal[string], props control.InputProps) ui.Element {
	var editor *ui.TextInputElement
	props.Editor = &editor
	input := control.Input(value, props)
	if p.editors == nil {
		p.editors = make(map[string]*ui.TextInputElement)
	}
	p.editors[id] = editor
	ui.OnCleanup(func() {
		if p.editors[id] == editor {
			delete(p.editors, id)
		}
	})
	if focus := p.latestFocus; focus != nil && focus.id == id {
		p.latestFocus = nil
		editor.SetTextSelection(focus.start, focus.end).Focus()
	}
	return input
}

type controlCompoundMenu struct {
	open  *ui.Signal[bool]
	state desktop.MenuState
}

func (m *controlCompoundMenu) popup(h *desktop.Host, native bool, key string, props desktop.MenuProps, render func(ui.Element)) error {
	if native {
		desktop.NativeMenu(overlay.MenuProps{Items: props.Items, ItemsSource: props.ItemsSource, OnChoose: props.OnChoose}, render)
		return nil
	}
	anchor := ui.ButtonBase().Label(props.Label)
	render(anchor)
	return desktop.Menu(h, key, anchor, signalField(&m.open), &m.state, props)
}

var controlCompoundRecipes = []control.Option{
	{Value: "demo", Label: "Mail actions"},
	{Value: "orientation", Label: "Vertical controls"},
	{Value: "size", Label: "Small, default and large"},
	{Value: "nested", Label: "Nested message input"},
	{Value: "separator", Label: "Copy and paste"},
	{Value: "split", Label: "Split button"},
	{Value: "input", Label: "Search input"},
	{Value: "input-group", Label: "Voice input group"},
	{Value: "dropdown", Label: "Follow with menu"},
	{Value: "select", Label: "Currency and amount"},
	{Value: "popover", Label: "Task popover"},
	{Value: "text", Label: "Text and label"},
	{Value: "rtl", Label: "Translated RTL actions"},
}

func (p *controlCompoundsPreviewState) initialize() {
	if p.ready {
		return
	}
	p.ready = true
	p.label = ui.NewSignal("personal")
	p.currency = ui.NewSignal("$")
	p.amount = ui.NewSignal("10.00")
	p.mediaLevel = ui.NewSignal(50)
}

func (p *controlCompoundsPreviewState) popupKey(name string) string {
	p.popupMount++
	return name + "-" + strconv.FormatUint(p.popupMount, 10)
}

func (p *controlCompoundsPreviewState) choose(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) ui.Element {
	if native {
		return control.NativeSelect(value, props)
	}
	e, err := previewSelect(h, key, value, props)
	if err != nil {
		ui.Current().Post(func() { signalField(&p.error).Set(err.Error()) })
	}
	return e
}

func (p *controlCompoundsPreviewState) menu(h *desktop.Host, native bool, key, label string, items func() []overlay.MenuItem, decorate func(ui.Element), choose func(string)) {
	width := float32(160)
	if key == "compound-follow" {
		width = 176
	} else if key == "compound-avatar" {
		width = 128
	}
	render := func(e ui.Element) {
		decorate(e)
		e.OnClick(func() { signalField(&p.error).Set("") })
	}
	if !native && h == nil && desktop.HostOf() == nil {
		overlay.InWindowDropdownMenu(ui.NewSignal(false), overlay.MenuProps{Width: width, ItemsSource: items, OnChoose: choose}, render)
		return
	}
	mount := &controlCompoundMenu{}
	err := mount.popup(h, native, p.popupKey(key), desktop.MenuProps{
		OnChoose: choose, Label: tr(label), ItemsSource: items, Width: width, Placement: mygo.PlacementBottomEnd, Gap: 6,
	}, render)
	if err != nil {
		ui.Current().Post(func() { signalField(&p.error).Set(err.Error()) })
	}
}

func (p *controlCompoundsPreviewState) iconMenu(h *desktop.Host, native bool, key, label string, icon *ui.SVG, items func() []overlay.MenuItem, choose func(string)) {
	p.menu(h, native, key, label, items, func(e ui.Element) {
		control.StyleButton(e, "", control.ButtonProps{Variant: control.Outline, Size: control.Icon, Label: tr(label), Icon: icon})
	}, choose)
}

func (p *controlCompoundsPreviewState) buttonGroups(h *desktop.Host, native bool) {
	p.initialize()
	display.CardWith(display.CardProps{Label: tr("Button group examples")}, display.CardSlots{
		Title: tr("Button groups"), Description: tr("Joined actions, editors and native popup choices."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "compound", "Button group configuration", "Button group language", controlCompoundRecipes, func() {
				p.renderGroup(h, native)
				compoundStatus(signalField(&p.action), false)
				compoundStatus(signalField(&p.error), true)
			})
		},
	}).Key("control-compound-groups")
}

func compoundStatus(message *ui.Signal[string], failed bool) {
	locale := ui.Current().Locale()
	text := ui.Text(func() string { return messages.Format(locale, message.Get(), nil) }).
		Style(s.FontSize(13)).Hidden(func() bool { return message.Get() == "" }).Role(ui.RoleStatus)
	if failed {
		tokens := theme.TokensReader()
		text.Role(ui.RoleAlert).Style(s.TextColor(func() s.Color { return tokens().Destructive }))
	}
}

func (p *controlCompoundsPreviewState) actionButton(caption, label string, props control.ButtonProps) ui.Element {
	if props.Label == "" {
		props.Label = label
	}
	b := control.Button(tr(caption), props)
	b.OnClick(func() {
		signalField(&p.action).Set(label + " selected locally.")
	})
	return b
}

func (p *controlCompoundsPreviewState) renderGroup(h *desktop.Host, native bool) {
	c := ui.Current()
	switch p.recipe.Peek() {
	case "demo", "rtl":
		p.mailGroup(h, native)
	case "orientation":
		control.ButtonGroup(func() {
			control.Button("", control.ButtonProps{Variant: control.Outline, Size: control.Icon, Icon: outlined.Add(), Label: tr("Increase media level")}).OnClick(func() {
				p.mediaLevel.Update(func(level int) int { return min(100, level+10) })
			})
			control.Button("", control.ButtonProps{Variant: control.Outline, Size: control.Icon, Icon: outlined.Remove(), Label: tr("Decrease media level")}).OnClick(func() {
				p.mediaLevel.Update(func(level int) int { return max(0, level-10) })
			})
		}, control.ButtonGroupProps{Label: tr("Media controls"), Vertical: true})
		message := tr("Media level: %d")
		ui.Text(func() string { return fmt.Sprintf(message, p.mediaLevel.Get()) }).Role(ui.RoleStatus)
	case "size":
		for _, size := range []struct {
			label      string
			text, icon control.Size
		}{{"Small", control.Small, control.IconSmall}, {"Default", control.DefaultSize, control.Icon}, {"Large", control.Large, control.IconLarge}} {
			control.ButtonGroup(func() {
				for _, label := range []string{size.label, "Button", "Group"} {
					p.actionButton(label, size.label+" "+label, control.ButtonProps{Variant: control.Outline, Size: size.text})
				}
				p.addButton(size.icon)
			}, control.ButtonGroupProps{Label: size.label + " button group"}).Key(size.label)
		}
	case "split":
		control.ButtonGroup(func() {
			p.actionButton("Button", "Split primary action", control.ButtonProps{Variant: control.Secondary})
			control.ButtonGroupSeparator()
			p.addButton(control.Icon)
		}, control.ButtonGroupProps{Label: tr("Split button")})
		message := tr("Added locally: %d")
		ui.Text(func() string { return fmt.Sprintf(message, signalField(&p.additions).Get()) }).Role(ui.RoleStatus)
	case "separator":
		control.ButtonGroup(func() {
			control.Button(tr("Copy"), control.ButtonProps{Variant: control.Secondary, Size: control.Small, Label: tr("Copy grouped draft")}).OnClick(func() {
				p.copySerial++
				serial := p.copySerial
				text := signalField(&p.message).Get()
				signalField(&p.action).Set("Copying the grouped draft…")
				c.WriteClipboardThen(text, func(err error) {
					if serial != p.copySerial {
						return
					}
					if err != nil {
						signalField(&p.action).Set("Could not copy the grouped draft.")
						return
					}
					p.copied = text
					signalField(&p.action).Set("Copied the grouped draft.")
				})
			})
			control.ButtonGroupSeparator()
			control.Button(tr("Paste"), control.ButtonProps{Variant: control.Secondary, Size: control.Small, Label: tr("Paste grouped draft")}).OnClick(func() {
				signalField(&p.message).Set(c.Clipboard().Text())
				signalField(&p.action).Set("Pasted into the grouped draft.")
			})
		}, control.ButtonGroupProps{Label: tr("Copy and paste group")})
		prefix, draft := tr("Draft: "), signalField(&p.message)
		ui.Text(func() string { return prefix + draft.Get() }).Style(s.FontSize(13))
	case "input":
		control.ButtonGroup(func() {
			p.input("search", signalField(&p.query), control.InputProps{Label: tr("Grouped search"), Placeholder: tr("Search...")}).Style(s.MinWidth(0), s.Grow(1))
			control.Button("", control.ButtonProps{Variant: control.Outline, Size: control.Icon, Icon: outlined.Search(), Label: tr("Search grouped text")}).OnClick(func() {
				signalField(&p.action).Set("Local search: " + signalField(&p.query).Get())
			})
		}, control.ButtonGroupProps{Label: tr("Search group")}).Style(s.Width(s.Fill), s.MaxWidth(440))
	case "nested", "input-group":
		p.messageGroup(h, native)
	case "dropdown":
		control.ButtonGroup(func() {
			following := signalField(&p.following)
			follow, followed := tr("Follow"), tr("Following")
			control.StyleButton(ui.ButtonBase(), "", control.ButtonProps{Variant: control.Outline, Label: tr("Follow conversation")}).
				Children(func() {
					ui.Text(func() string {
						if following.Get() {
							return followed
						}
						return follow
					}).Style(s.SingleLine(true))
				}).OnClick(func() {
				following.Update(func(on bool) bool { return !on })
				signalField(&p.action).Set("Local follow: " + strconv.FormatBool(following.Peek()))
			})
			items := []overlay.MenuItem{{Key: "mute", Label: tr("Mute Conversation")}, {Key: "read", Label: tr("Mark as Read")}, {Key: "report", Label: tr("Report Conversation")}, {Key: "block", Label: tr("Block User")}, {Key: "share", Label: tr("Share Conversation")}, {Key: "copy", Label: tr("Copy Conversation")}, {Separator: true}, {Key: "delete", Label: tr("Delete Conversation"), Destructive: true}}
			p.iconMenu(h, native, "compound-follow", "Conversation options", outlined.ExpandMore(), func() []overlay.MenuItem { return items }, func(chosen string) {
				signalField(&p.action).Set("Local conversation action: " + chosen)
			})
		}, control.ButtonGroupProps{Label: tr("Follow group")})
	case "select":
		control.ButtonGroup(func() {
			control.ButtonGroup(func() {
				props := control.SelectProps{Label: tr("Grouped currency"), Options: localizedOptions([]control.Option{{Value: "$", Label: "$ US Dollar"}, {Value: "€", Label: "€ Euro"}, {Value: "£", Label: "£ British Pound"}}), TriggerContent: func(o control.Option) { ui.Text(o.Value).Style(s.Font("monospace")) }}
				control.ButtonGroupItem(p.choose(h, native, p.popupKey("compound-currency"), signalField(&p.currency), props).Style(s.MinWidth(72)))
				p.input("amount", signalField(&p.amount), control.InputProps{Label: tr("Grouped amount"), Placeholder: "10.00"}).Style(s.MinWidth(0), s.Width(150))
			}, control.ButtonGroupProps{Label: tr("Currency and amount")})
			control.ButtonGroup(func() {
				control.Button("", control.ButtonProps{Variant: control.Outline, Size: control.Icon, Icon: outlined.ArrowForward(), Label: tr("Preview grouped amount")}).OnClick(func() {
					amount, err := strconv.ParseFloat(strings.TrimSpace(signalField(&p.amount).Get()), 64)
					if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
						signalField(&p.action).Set("Enter a finite amount.")
					} else {
						signalField(&p.action).Set(fmt.Sprintf("Local amount preview: %s%.2f", signalField(&p.currency).Get(), amount))
					}
				})
			}, control.ButtonGroupProps{Label: tr("Amount action")})
		}, control.ButtonGroupProps{Label: tr("Nested amount group")})
	case "popover":
		control.ButtonGroup(func() {
			p.actionButton("Copilot", "Copilot task", control.ButtonProps{Variant: control.Outline, Icon: outlined.SmartToy()})
			anchor := control.Button("", control.ButtonProps{Variant: control.Outline, Size: control.Icon, Icon: outlined.ExpandMore(), Label: tr("Open grouped task")})
			p.taskPopover(h, native, anchor)
		}, control.ButtonGroupProps{Label: tr("Task group")})
	case "text":
		control.ButtonGroup(func() {
			label := tr("Name")
			tag := control.ButtonGroupText(label)
			p.input("name", signalField(&p.name), control.InputProps{Label: label, Placeholder: tr("Type something here...")}).LabelledBy(tag).Style(s.MinWidth(0), s.Grow(1))
		}, control.ButtonGroupProps{Label: tr("Text and input group")}).Style(s.Width(s.Fill), s.MaxWidth(440))
	}
}

func (p *controlCompoundsPreviewState) addButton(size control.Size) {
	variant := control.Outline
	if p.recipe.Peek() == "split" {
		variant = control.Secondary
	}
	control.Button("", control.ButtonProps{Variant: variant, Size: size, Icon: outlined.Add(), Label: tr("Add grouped item")}).OnClick(func() {
		signalField(&p.additions).Update(func(n int) int { return n + 1 })
	})
}

func (p *controlCompoundsPreviewState) messageGroup(h *desktop.Host, native bool) {
	voice := signalField(&p.voice)
	recipe := p.recipe.Peek()
	voiceRecipe := recipe == "input-group"
	audio := func() bool { return voiceRecipe && voice.Get() }
	message, record := tr("Send a message..."), tr("Record and send audio...")
	build := func() {
		control.ButtonGroup(func() {
			control.ButtonGroup(func() { p.addButton(control.Icon) })
			control.ButtonGroup(func() {
				control.InputGroup(control.InputGroupProps{InlineEnd: func() {
					if recipe == "nested" {
						anchor := material.Icon(outlined.GraphicEq(), material.Props{Size: 16})
						p.voiceTooltip(h, native, anchor)
						return
					}
					b := control.Toggle(voice, "", control.ToggleProps{Size: control.IconExtraSmall, Label: tr("Voice Mode"), Icon: outlined.GraphicEq()})
					tokens := theme.TokensReader()
					b.Style(s.Dynamic(func() s.Attr {
						if !voice.Get() {
							return s.Attr{}
						}
						if tokens().Dark {
							return s.Of(s.Background(s.RGB(154, 52, 18)), s.TextColor(s.RGB(255, 237, 213)))
						}
						return s.Of(s.Background(s.RGB(255, 237, 213)), s.TextColor(s.RGB(194, 65, 12)))
					}))
					p.voiceTooltip(h, native, b)
				}}, func() ui.Element {
					return p.input("message", signalField(&p.message), control.InputProps{Label: tr("Grouped message"), DisabledSource: audio,
						PlaceholderSource: func() string {
							if audio() {
								return record
							}
							return message
						}})

				})
			}).Style(s.Grow(1), s.MinWidth(0))
		}, control.ButtonGroupProps{Label: tr("Nested message group")}).Style(s.Width(s.Fill), s.MaxWidth(480))
	}
	if voiceRecipe {
		tokens := theme.TokensReader()
		theme.ScopeFrom(func() *theme.Tokens {
			t := *tokens()
			t.Radius = 999
			return &t
		}).Style(s.Width(s.Fill)).Children(build)
	} else {
		build()
	}
}

func (p *controlCompoundsPreviewState) voiceTooltip(h *desktop.Host, native bool, anchor ui.Element) {
	if h == nil && desktop.HostOf() == nil {
		overlay.InWindowTooltip(anchor, "Voice Mode", overlay.TooltipProps{})
		return
	}
	key := p.popupKey("compound-voice-tip")
	if native {
		_ = desktop.NativeTooltip(h, key, anchor, "Voice Mode", desktop.TooltipProps{})
	} else {
		_ = desktop.Tooltip(h, key, anchor, "Voice Mode", desktop.TooltipProps{})
	}
}

func (p *controlCompoundsPreviewState) taskPopover(h *desktop.Host, native bool, anchor ui.Element) {
	props := desktop.PopoverProps{Label: tr("Grouped task"), Width: 340, Height: 250, FitContent: true, MaxHeight: 320, Placement: mygo.PlacementBottomEnd}
	content := func() {
		ui.Text(tr("Start a new task with Copilot")).Style(s.FontWeight(600))
		ui.Text(tr("Describe your task in natural language."))
		if native {
			ui.TextArea(signalField(&p.task)).Placeholder(tr("I need to...")).Label(tr("Task Description")).Style(s.Width(s.Fill), s.Height(96))
		} else {
			control.Textarea(signalField(&p.task), control.TextareaProps{Label: tr("Task Description"), Placeholder: tr("I need to..."), Rows: 3})
		}
		ui.Text(tr("Your task draft stays in this preview.")).Style(s.FontSize(12))
	}
	open := ui.NewSignal(false)
	if h == nil && desktop.HostOf() == nil {
		overlay.InWindowPopover(anchor, open, overlay.PopoverProps{Width: 340, Align: overlay.PopoverAlignEnd}, content)
		return
	}
	key := p.popupKey("compound-task")
	p.taskKey = key
	var err error
	if native {
		err = desktop.NativePopover(h, key, anchor, open, props, content)
	} else {
		err = desktop.Popover(h, key, anchor, open, props, content)
	}
	if err != nil {
		ui.Current().Post(func() { signalField(&p.error).Set(err.Error()) })
	}
}

// avatar is wired to Data & display by the Gallery owner. The menu follows the
// source's four items; actions deliberately report a local preview selection.
func (p *controlCompoundsPreviewState) avatar(h *desktop.Host, native bool) {

	p.initialize()
	display.CardWith(display.CardProps{Label: tr("Avatar dropdown example"), Size: display.CardSmall}, display.CardSlots{
		Title: tr("Avatar menu"), Description: tr("A circular portrait trigger with a native popup menu."),
		Content: func() {
			items := []overlay.MenuItem{{Key: "profile", Label: tr("Profile")}, {Key: "billing", Label: tr("Billing")}, {Key: "settings", Label: tr("Settings")}, {Separator: true}, {Key: "logout", Label: tr("Log out"), Destructive: true}}
			p.menu(h, native, "compound-avatar", "Open avatar menu", func() []overlay.MenuItem { return items }, func(e ui.Element) {
				control.StyleButton(e, "", control.ButtonProps{Variant: control.Ghost, Size: control.Icon, Label: tr("Open avatar menu")}).Style(s.Radius(999))
				e.Children(func() {
					display.Avatar(display.AvatarProps{Image: avatarPortrait, Fallback: "CN", Decorative: true})
				})
			}, func(chosen string) {
				signalField(&p.avatarAction).Set("Local account preview: " + chosen)
			})
			compoundStatus(signalField(&p.avatarAction), false)
			compoundStatus(signalField(&p.error), true)
		},
	}).Key("control-compound-avatar")
}

func (p *controlCompoundsPreviewState) mailGroup(h *desktop.Host, native bool) {
	c := ui.Current()
	words := compoundMailWords["en"]
	direction := ui.Untrack(c.Direction)
	if signalField(&p.recipe).Peek() == "rtl" {
		words = compoundMailWords[signalField(&p.language).Peek()]
	}
	ui.Box().Style(s.Width(s.Fill)).Direction(direction).Children(func() {
		control.ButtonGroup(func() {
			ui.Show(func() bool { return c.Size().Get().Width >= 640 }, func() {
				control.ButtonGroup(func() {
					backIcon := outlined.ArrowBack()
					if direction == ui.RightToLeft {
						backIcon = outlined.ArrowForward()
					}
					p.actionButton("", "Go Back", control.ButtonProps{Variant: control.Outline, Size: control.Icon, Icon: backIcon})
				})
			})
			control.ButtonGroup(func() {
				p.actionButton(words.archive, "Archive mail", control.ButtonProps{Variant: control.Outline})
				p.actionButton(words.report, "Report mail", control.ButtonProps{Variant: control.Outline})
			})
			control.ButtonGroup(func() {
				p.actionButton(words.snooze, "Snooze mail", control.ButtonProps{Variant: control.Outline})
				locale := c.Locale()
				word := func(key string) string { return messages.Format(locale, key, nil) }
				items := func() []overlay.MenuItem {
					selected := p.label.Get()
					labels := []overlay.MenuItem{{Key: "personal", Label: word(words.personal), Radio: true, Selected: selected == "personal"}, {Key: "work", Label: word(words.work), Radio: true, Selected: selected == "work"}, {Key: "other", Label: word(words.other), Radio: true, Selected: selected == "other"}}
					return []overlay.MenuItem{{Key: "read", Label: word(words.read), Icon: outlined.MarkEmailRead()}, {Key: "archive", Label: word(words.archive), Icon: outlined.Archive()}, {Separator: true}, {Key: "snooze", Label: word(words.snooze), Icon: outlined.Schedule()}, {Key: "calendar", Label: word(words.calendar)}, {Key: "list", Label: word(words.list)}, {Key: "labels", Label: word(words.labels), Icon: outlined.Label(), Children: labels}, {Separator: true}, {Key: "trash", Label: word(words.trash), Destructive: true, Icon: outlined.Delete()}}
				}
				p.iconMenu(h, native, "compound-mail", "Mail options", outlined.MoreHoriz(), items, func(chosen string) {
					if chosen == "personal" || chosen == "work" || chosen == "other" {
						signalField(&p.label).Set(chosen)
					}
					signalField(&p.action).Set("Local mail action: " + chosen)
				})
			})
		}, control.ButtonGroupProps{Label: tr("Mail action groups")})
	})
	caption := tr("Current label: ")
	ui.Text(func() string { return caption + p.label.Get() }).Style(s.FontSize(13)).Role(ui.RoleStatus)
}

type compoundMailText struct{ archive, report, snooze, read, calendar, list, labels, personal, work, other, trash string }

var compoundMailWords = map[string]compoundMailText{
	"en": {"Archive", "Report", "Snooze", "Mark as Read", "Add to Calendar", "Add to List", "Label As...", "Personal", "Work", "Other", "Trash"},
	"ar": {"أرشفة", "تقرير", "تأجيل", "وضع علامة كمقروء", "إضافة إلى التقويم", "إضافة إلى القائمة", "تصنيف كـ...", "شخصي", "عمل", "آخر", "سلة المهملات"},
	"he": {"ארכיון", "דוח", "דחה", "סמן כנקרא", "הוסף ליומן", "הוסף לרשימה", "תייג כ...", "אישי", "עבודה", "אחר", "פח"},
}

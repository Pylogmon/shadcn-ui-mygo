package gallery

import (
	"fmt"
	"strings"
	"unicode/utf8"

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

const inputGroupInitialDraft = "console.log('Hello, world!');"

func inputGroupCaretPosition(text string, caret int) (line, column int) {
	runes := []rune(text)
	before := string(runes[:max(0, min(caret, len(runes)))])
	return strings.Count(before, "\n") + 1, utf8.RuneCountInString(before[strings.LastIndexByte(before, '\n')+1:]) + 1
}

func inputGroupCaretSource(value *ui.Signal[string]) (*ui.Signal[[2]int], func(*ui.TextAreaElement)) {
	window := ui.Current()
	text := value.Peek()
	line, column := inputGroupCaretPosition(text, utf8.RuneCountInString(text))
	position := ui.NewSignal([2]int{line, column})
	var editor *ui.TextAreaElement
	var start, end int
	backward, pending := false, false
	mounted := true
	update := func() {
		if pending {
			return
		}
		pending = true
		window.Post(func() {
			pending = false
			if !mounted || editor == nil || !editor.Valid() {
				return
			}
			low, high := editor.TextSelection()
			// MyGo reports an ordered range. When one end moves, it is the caret.
			if low != start || high != end {
				backward = low < high && low != start && high == end
			}
			start, end = low, high
			index := end
			if backward {
				index = start
			}
			line, column := inputGroupCaretPosition(value.Peek(), index)
			position.Set([2]int{line, column})
		})
	}
	ui.OnCleanup(func() { mounted = false })
	ui.Watch(value.Get, func(_, _ string) { update() })
	return position, func(area *ui.TextAreaElement) {
		editor = area
		editor.OnTextKey(func(ui.TextKey) bool { update(); return false })
		editor.OnPointer(func(ui.PointerEvent) { update() })
		update()
	}
}

// App-owned values survive Gallery page changes; only Handle/MenuState values
// cross frames. Popup builders use their own live child Context, and clipboard
// completion captures only this model plus the requested values.
type inputGroupPreviewState struct {
	ready, native                      bool
	link, site, fileName, query, draft *ui.Signal[string]
	target, preview, feedback          *ui.Signal[string]
	infoOpen, monospace, favorite      *ui.Signal[bool]
	targetOpen, fileOpen               *ui.Signal[bool]
	settingsOpen, detailsOpen          *ui.Signal[bool]
	previewed, searched                *ui.Signal[bool]
	results                            *ui.Signal[[]string]
	popupError                         *ui.Signal[string]
	targetMenu, fileMenu               *desktop.MenuState
	menuMount                          menuPreviewMount
	draftHandle                        *ui.TextAreaElement
	draftSelection                     [2]int
	restoreDraftSelection              bool
	copySerial                         uint64
	copyState                          *ui.Signal[inputGroupCopyState]
}

type inputGroupCopyState struct{ pending, kind, text string }

func (p *inputGroupPreviewState) rememberDraftSelection() {
	if p.draftHandle != nil && p.draftHandle.Valid() {
		p.draftSelection[0], p.draftSelection[1] = p.draftHandle.TextSelection()
		p.restoreDraftSelection = true
	}
}

func (p *inputGroupPreviewState) initialize(native bool) {
	if p.ready {
		return
	}
	p.ready, p.native = true, native
	p.targetMenu, p.fileMenu = new(desktop.MenuState), new(desktop.MenuState)
	p.link, p.site, p.fileName = ui.NewSignal("https://x.com/shadcn"), ui.NewSignal("example.com"), ui.NewSignal("script.js")
	p.target, p.draft, p.monospace = ui.NewSignal("Documentation"), ui.NewSignal(inputGroupInitialDraft), ui.NewSignal(true)
	p.query, p.preview = ui.NewSignal(""), ui.NewSignal("")
	p.favorite, p.settingsOpen, p.detailsOpen = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	p.previewed, p.searched = ui.NewSignal(false), ui.NewSignal(false)
	p.results = newSignalValue([]string(nil))
	p.feedback, p.popupError = ui.NewSignal(""), ui.NewSignal("")
	p.copyState = ui.NewSignal(inputGroupCopyState{})
}
func (p *inputGroupPreviewState) copy(c *ui.Context, text, kind string) {
	p.copySerial++
	serial := p.copySerial
	p.copyState.Set(inputGroupCopyState{pending: kind})
	p.feedback.Set("Copying " + kind + "…")
	c.WriteClipboardThen(text, func(err error) {
		if p.copySerial != serial {
			return
		}
		if err != nil {
			p.copyState.Set(inputGroupCopyState{})
			p.feedback.Set("Could not copy " + kind + ". Try again.")
			return
		}
		p.copyState.Set(inputGroupCopyState{kind: kind, text: text})
		p.feedback.Set("Copied " + kind + ".")
	})
}
func (p *inputGroupPreviewState) copyButton(label, kind string, read func() string) {
	c := ui.Current()
	busy := func() bool { return p.copyState.Get().pending == kind }
	inputGroupAddonButton(label, nil).Busy(busy).Disabled(busy).
		OnClick(func() { p.copy(c, read(), kind) }).Children(func() {
		ui.DynamicOn(busy, func(pending bool) {
			if pending {
				display.Spinner(display.SpinnerProps{Decorative: true}).Style(s.Width(14), s.Height(14))
				return
			}
			ui.Icon(func() *ui.SVG {
				state := p.copyState.Get()
				if state.kind == kind && state.text == read() {
					return outlined.Check()
				}
				return outlined.ContentCopy()
			}).Style(s.Width(14), s.Height(14)).AccessHidden(true)
		})
	})
}

func (p *inputGroupPreviewState) search() {
	catalog := map[string][]string{
		"Documentation": {"Input groups and addons", "Native text selection", "Field labels and errors"},
		"Blog Posts":    {"Building native forms", "Designing useful previews"},
		"Changelog":     {"Native input improvements", "Menu appearance updates"},
	}
	query := strings.ToLower(strings.TrimSpace(p.query.Peek()))
	target := p.target.Peek()
	var results []string
	for _, text := range catalog[target] {
		if query == "" || strings.Contains(strings.ToLower(text), query) {
			results = append(results, text)
		}
	}
	p.results.Set(results)
	p.searched.Set(true)
	p.feedback.Set(fmt.Sprintf("%d result(s) in %s.", len(results), target))
}

func (p *inputGroupPreviewState) menu(h *desktop.Host, native bool, key, label string, caption func() string, icon *ui.SVG, items []overlay.MenuItem, open *ui.Signal[bool], state *desktop.MenuState, choose func(string)) {
	decorate := func(anchor ui.Element) { styleInputGroupMenuAnchor(anchor, label, caption, icon) }
	onChoose := func(item string) {
		p.popupError.Set("")
		choose(item)
	}
	if native {
		desktop.NativeMenu(overlay.MenuProps{OnChoose: onChoose, Items: items}, decorate)
		return
	}
	anchor := ui.ButtonBase()
	decorate(anchor)
	if h == nil && desktop.HostOf() == nil {
		anchor.OnClick(func() {
			p.popupError.Set("Could not open menu. Open this preview in the Gallery window and try again.")
		})
		return
	}
	if err := desktop.DropdownMenu(h, key, anchor, open, state, desktop.MenuProps{OnChoose: onChoose, Label: tr(label), Items: items, Placement: mygo.PlacementBottomEnd, Gap: 8, Width: 210}); err != nil {
		ui.Current().Post(func() { p.popupError.Set("Could not open menu: " + err.Error()) })
	}
}

func (p *inputGroupPreviewState) view(h *desktop.Host, native bool) {
	c := ui.Current()
	p.initialize(native)
	if p.native != native {
		p.native = native
		p.targetOpen, p.fileOpen, p.infoOpen = ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		p.targetMenu, p.fileMenu = new(desktop.MenuState), new(desktop.MenuState)
	}
	t := ui.Untrack(theme.TokensOf)
	display.Card(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(18)).Children(func() {
			display.Typography(tr("Input groups with actions"), display.H3)
			ui.Text(tr("Copy a link, choose where to search, and preview an editable draft.")).Style(s.TextColor(t.MutedForeground))
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(24), s.Align(s.Start)).Children(func() {
				ui.Column().Style(s.Basis(0), s.Grow(1), s.MinWidth(300), s.Gap(18)).Children(func() {
					control.Field(control.FieldProps{Label: tr("Share link")}, func() ui.Element {
						return control.InputGroup(control.InputGroupProps{InlineEnd: func() {
							p.copyButton("Copy link", "link", p.link.Get)
						}}, func() ui.Element { return control.Input(signalField(&p.link), control.InputProps{ReadOnly: true}) }).Key("share-link")
					})
					control.Field(control.FieldProps{Label: tr("Favorite site")}, func() ui.Element {
						return control.InputGroup(control.InputGroupProps{InlineStart: func() {
							anchor := control.InputGroupButton("", control.ButtonProps{Label: tr("Site information"), Icon: outlined.Info(), Variant: control.Secondary, Size: control.IconExtraSmall})
							anchor.OnClick(func() {
								p.popupError.Set("")
							})
							if h == nil {
								infoOpen := signalField(&p.infoOpen)
								ui.Watch(infoOpen.Get, func(open, _ bool) {
									if open {
										infoOpen.Set(false)
									}
								})
								anchor.OnClick(func() {
									p.popupError.Set("Could not open site information. Open this preview in the Gallery window and try again.")
								})
							} else {
								build := desktop.Popover
								if native {
									build = desktop.NativePopover
								}
								if err := build(h, p.menuMount.next("input-group-info"), anchor, signalField(&p.infoOpen), desktop.PopoverProps{Label: tr("Site information"), Width: 280, FitContent: true}, func() {
									ui.Column().Style(s.Gap(8)).Children(func() {
										ui.Text(tr("Example address")).Style(s.FontWeight(600))
										ui.Text(func() string { return "https://" + p.site.Get() })
										ui.Text(tr("Use the star to keep this address in your favorites."))
									})
								}); err != nil {
									c.Post(func() { p.popupError.Set("Could not open site information: " + err.Error()) })
								}
							}
							ui.Text("https://")
						}, InlineEnd: func() {
							inputGroupAddonButton("Favorite site toggle", nil).Checked(p.favorite).OnClick(func() {
								on := !p.favorite.Peek()
								p.favorite.Set(on)
								if on {
									p.feedback.Set("Site added to favorites.")
								} else {
									p.feedback.Set("Site removed from favorites.")
								}
							}).Children(func() {
								ui.Icon(func() *ui.SVG { return outlined.Star(toggleIconFill(p.favorite.Get())) }).
									Style(s.Width(14), s.Height(14)).AccessHidden(true)
							})
						}}, func() ui.Element {
							return control.Input(signalField(&p.site), control.InputProps{Placeholder: "example.com"})
						}).Key("favorite-site")
					})
					control.Field(control.FieldProps{Label: tr("Search query"), Description: tr("Search the small local example collection.")}, func() ui.Element {
						return control.InputGroup(control.InputGroupProps{InlineStart: func() { material.Icon(outlined.Search(), material.Props{Size: 16}) }, InlineEnd: func() {
							items := []overlay.MenuItem{{Key: "Documentation", Label: tr("Documentation")}, {Key: "Blog Posts", Label: tr("Blog Posts")}, {Key: "Changelog", Label: tr("Changelog")}}
							p.menu(h, native, p.menuMount.next("input-group-target"), "Search target", p.target.Get, outlined.ExpandMore(), items, signalField(&p.targetOpen), p.targetMenu, func(target string) {
								p.target.Set(target)
								p.searched.Set(false)
								p.results.Set(nil)
								p.feedback.Set("Search target: " + target + ".")
							})
							control.InputGroupButton("Search", control.ButtonProps{Variant: control.Secondary}).OnClick(func() {
								p.search()
							})
						}}, func() ui.Element {
							return control.Input(signalField(&p.query), control.InputProps{Placeholder: tr("Type to search…"), OnSubmit: func(string) { p.search() }})
						}).Key("target-search")
					})
					ui.Show(p.searched, func() {
						ui.Column().Style(s.Gap(6)).Children(func() {
							format := tr("%s · %d result(s)")
							ui.Text(func() string { return fmt.Sprintf(format, p.target.Get(), len(p.results.Get())) }).Style(s.FontWeight(500))
							ui.For(p.results, func(text string) string { return text }, func(text string) { ui.Text(text) })
							ui.Show(func() bool { return len(p.results.Get()) == 0 }, func() {
								ui.Text(tr("No matching examples.")).Style(s.TextColor(t.MutedForeground))
							})
						})
					})
				})
				ui.Column().Style(s.Basis(0), s.Grow(1), s.MinWidth(340), s.Gap(16)).Children(func() {
					control.Field(control.FieldProps{Label: tr("Draft file name")}, func() ui.Element {
						return control.InputGroup(control.InputGroupProps{InlineEnd: func() {
							p.menu(h, native, p.menuMount.next("input-group-file"), "Draft file actions", nil, outlined.MoreHoriz(), []overlay.MenuItem{{Key: "settings", Label: tr("Settings")}, {Key: "copy", Label: tr("Copy file name")}, {Key: "details", Label: tr("Show file details")}}, signalField(&p.fileOpen), p.fileMenu, func(chosen string) {
								switch chosen {
								case "settings":
									p.settingsOpen.Set(!p.settingsOpen.Peek())
								case "copy":
									p.copy(c, signalField(&p.fileName).Get(), "file name")
								case "details":
									p.detailsOpen.Set(!p.detailsOpen.Peek())
								}
							})
						}}, func() ui.Element {
							return control.Input(signalField(&p.fileName), control.InputProps{Placeholder: tr("Enter file name")})
						}).Key("draft-file-name")
					})
					control.Field(control.FieldProps{Label: tr("Draft text")}, func() ui.Element {
						position, bindEditor := inputGroupCaretSource(p.draft)
						return control.InputGroup(control.InputGroupProps{BlockStart: func() {
							material.Icon(outlined.Code(), material.Props{Size: 16})
							ui.Text(p.fileName).Style(s.Font("monospace"), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
							control.InputGroupButton("", control.ButtonProps{Label: tr("Reset draft"), Icon: outlined.RestartAlt(), Variant: control.Ghost, Size: control.IconExtraSmall}).OnClick(func() {
								signalField(&p.draft).Set(inputGroupInitialDraft)
								p.previewed.Set(false)
								p.feedback.Set("Draft restored.")
							})
							p.copyButton("Copy draft", "draft", p.draft.Get)
						}, BlockEnd: func() {
							format := tr("Line %d, Column %d")
							ui.Text(func() string {
								caret := position.Get()
								return fmt.Sprintf(format, caret[0], caret[1])
							}).Style(s.FontSize(12), s.TextColor(t.MutedForeground), s.Grow(1))
							control.InputGroupButton("Preview draft", control.ButtonProps{Variant: control.Default, Icon: outlined.Preview()}).OnClick(func() {
								p.preview.Set(p.draft.Peek())
								p.previewed.Set(true)
								p.feedback.Set("Draft preview updated.")
							})
						}}, func() ui.Element {
							var editor *ui.TextAreaElement
							field := control.Textarea(p.draft, control.TextareaProps{Placeholder: tr(inputGroupInitialDraft), Rows: 7, Editor: &editor}).Style(s.MinHeight(200))
							p.draftHandle = editor
							ui.OnCleanup(func() {
								if p.draftHandle == editor {
									p.draftHandle = nil
								}
							})
							if p.restoreDraftSelection {
								p.restoreDraftSelection = false
								editor.SetTextSelection(p.draftSelection[0], p.draftSelection[1])
							}
							bindEditor(editor)
							return field
						}).Key("draft-editor")
					})
					ui.Show(p.settingsOpen, func() {
						control.Checkbox(p.monospace, tr("Monospace preview"), control.CheckboxProps{})
					})
					ui.Show(p.detailsOpen, func() {
						format := tr("%s · %d characters · %d lines")
						ui.Text(func() string {
							text := p.draft.Get()
							return fmt.Sprintf(format, p.fileName.Get(), utf8.RuneCountInString(text), strings.Count(text, "\n")+1)
						}).Style(s.TextColor(t.MutedForeground))
					})
					ui.Show(p.previewed, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12), s.BorderWidth(1), s.BorderColor(t.Border), s.Radius(t.RadiusMD())).Children(func() {
							ui.Text(tr("Draft preview")).Style(s.FontWeight(600))
							empty := tr("(Empty draft)")
							ui.Text(func() string {
								if text := p.preview.Get(); text != "" {
									return text
								}
								return empty
							}).Style(s.MinWidth(0), s.When(p.monospace.Get, s.Font("monospace")))
						})
					})
				})
			})
			ui.Show(func() bool { return p.feedback.Get() != "" }, func() {
				ui.Text(p.feedback).Role(ui.RoleStatus)
			})
			ui.Show(func() bool { return p.popupError.Get() != "" }, func() {
				ui.Text(p.popupError).Role(ui.RoleAlert)
			})
		})
	}).Key("input-group-source-examples").Role(ui.RoleGroup).Label(tr("Input group examples"))
}

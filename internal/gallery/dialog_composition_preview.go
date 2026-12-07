package gallery

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	nav "github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Native modal/editor state belongs to the SDK. The application retains only
// drafts, values, public Handles and local snapshots, never a frame or scope.
type dialogCompositionPreviewState struct {
	sourceRecipePicker
	action *ui.Signal[string]
	drafts map[string]*dialogCompositionDraft
}

type dialogCompositionDraft struct {
	open                                   *ui.Signal[bool]
	link, nickname, about                  *ui.Signal[string]
	name, username                         *ui.Signal[string]
	tab                                    *ui.Signal[string]
	chatTheme, accent, spoken, voice       *ui.Signal[string]
	taskPush, taskEmail, custom, twoFactor *ui.Signal[bool]
	trigger, nameTarget                    ui.Element
	saved                                  map[string]string
	changes, saves, actions                int
	guardHint                              *ui.Signal[bool]
	draftSavePending                       bool
}

var dialogCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Edit profile (docs)"},
	{Value: "usage", Label: "Basic dialog (guide)"},
	{Value: "share", Label: "Custom close / share link"},
	{Value: "no-close", Label: "No close button (docs)"},
	{Value: "sticky", Label: "Sticky footer (docs)"},
	{Value: "scrollable", Label: "Scrollable content (docs)"},
	{Value: "rtl", Label: "Translated profile"},
	{Value: "create-form", Label: "Create: With Form"},
	{Value: "create-scrollable", Label: "Create: Scrollable Content"},
	{Value: "create-sticky", Label: "Create: With Sticky Footer"},
	{Value: "create-no-close", Label: "Create: No Close Button"},
	{Value: "create-chat", Label: "Create: Chat Settings"},
	{Value: "guarded", Label: "Protect unsaved draft"},
}

func (p *dialogCompositionPreviewState) draft() *dialogCompositionDraft {
	if d := p.drafts[signalField(&p.recipe).Get()]; d != nil {
		return d
	}
	d := &dialogCompositionDraft{name: ui.NewSignal("Pedro Duarte"), username: ui.NewSignal("@peduarte"), link: ui.NewSignal("https://ui.shadcn.com/docs/installation"), tab: ui.NewSignal("general"), chatTheme: ui.NewSignal("system"), accent: ui.NewSignal("default"), spoken: ui.NewSignal("en"), voice: ui.NewSignal("samantha"), custom: ui.NewSignal(true)}
	p.drafts[p.recipe.Get()] = d
	return d
}

func (p *dialogCompositionPreviewState) choose(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) ui.Element {
	if native {
		return control.NativeSelect(value, props).Style(s.MinWidth(0))
	}
	e, err := previewSelect(h, key, value, props)
	if err != nil {
		p.popupError = err.Error()
	}
	return e.Style(s.MinWidth(0))
}

func (p *dialogCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*dialogCompositionDraft)
	}
	action := signalField(&p.action)
	display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Dialog compositions")}, display.CardSlots{
		Title: tr("Dialog compositions"), Description: tr("Source native modals, profile drafts, fixed actions and complete chat settings."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "source-dialog", "Dialog configuration", "Dialog language", dialogCompositionRecipes, func() {
				draft := p.draft()
				ui.OnCleanup(func() { signalField(&draft.open).Set(false) })
				ui.DynamicOn(func() bool {
					if p.nativeSource != nil {
						return p.nativeSource()
					}
					return native
				}, func(useNative bool) {
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(func() {
						p.draw(h, useNative)
					})
				})
			})
			recipeStatus(action.Get, ui.RoleStatus, s.FontSize(13))
		},
	})
}

type dialogSourceWords struct{ open, title, description, name, username, cancel, save string }

func dialogSourceProfileWords(language string) dialogSourceWords {
	switch language {
	case "ar":
		return dialogSourceWords{"فتح الحوار", "تعديل الملف الشخصي", "قم بإجراء تغييرات على ملفك الشخصي هنا. انقر فوق حفظ عند الانتهاء.", "الاسم", "اسم المستخدم", "إلغاء", "حفظ التغييرات"}
	case "he":
		return dialogSourceWords{"פתח דיאלוג", "ערוך פרופיל", "בצע שינויים בפרופיל שלך כאן. לחץ על שמור כשתסיים.", "שם", "שם משתמש", "בטל", "שמור שינויים"}
	default:
		return dialogSourceWords{"Open Dialog", "Edit profile", "Make changes to your profile here. Click save when you're done.", "Name", "Username", "Cancel", "Save changes"}
	}
}

const dialogSourceLorem = "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum."

func (p *dialogCompositionPreviewState) draw(h *desktop.Host, native bool) {
	c := ui.Current()
	d := p.draft()
	if signalField(&p.recipe).Get() == "guarded" {
		p.guardedDraft(d)
		return
	}
	words := dialogSourceProfileWords("en")
	width := float32(0)
	hideClose, profile, scrollable, sticky := false, false, false, false
	if signalField(&p.recipe).Get() == "rtl" {
		words = dialogSourceProfileWords(signalField(&p.language).Get())
	}
	switch signalField(&p.recipe).Get() {
	case "demo", "rtl":
		width, profile = 384, true
	case "create-form":
		words.open, profile = "Edit Profile", true
		words.description += " Your profile will be updated immediately."
	case "usage":
		words.open, words.title, words.description = "Open", "Are you absolutely sure?", "This action cannot be undone. This will permanently delete your account and remove your data from our servers."
	case "share":
		words.open, words.title, words.description = "Share", "Share link", "Anyone who has this link will be able to view this."
	case "no-close", "create-no-close":
		words.open, words.title, words.description, hideClose = "No Close Button", "No Close Button", "This dialog doesn't have a close button in the top-right corner.", true
	case "scrollable", "create-scrollable":
		words.open, words.title, words.description, scrollable = "Scrollable Content", "Scrollable Content", "This is a dialog with scrollable content.", true
	case "sticky":
		words.open, words.title, words.description, scrollable, sticky = "Sticky Footer", "Sticky Footer", "This dialog has a sticky footer that stays visible while the content scrolls.", true, true
	case "create-sticky":
		words.open, words.title, words.description, scrollable, sticky = "Sticky Footer", "Scrollable Content", "This is a dialog with scrollable content.", true, true
	case "create-chat":
		words.open, words.title, words.description = "Chat Settings", "Chat Settings", "Customize your chat settings: theme, accent color, spoken language, voice, personality, and custom instructions."
	}
	trigger := control.Button(words.open, control.ButtonProps{Variant: control.Outline}).Ref(&d.trigger)
	trigger.OnClick(func() {
		signalField(&d.open).Set(true)
	})
	build := func() {
		props := overlay.DialogProps{Title: tr(words.title), Description: tr(words.description), CloseLabel: tr("Close dialog"), Width: width, HideClose: hideClose, NoScroll: true, ReturnFocus: &d.trigger}
		if profile {
			props.InitialFocus = &d.nameTarget
		}
		if profile || sticky || signalField(&p.recipe).Get() == "share" || signalField(&p.recipe).Get() == "create-no-close" {
			props.Footer = func() {
				windowWidth := c.Size().Get().Width
				fit := func(button ui.Element) ui.Element {
					if windowWidth < 640 {
						button.Style(s.Width(s.Fill))
					}
					return button
				}
				if profile {
					fit(control.Button(words.cancel, control.ButtonProps{Variant: control.Outline})).OnClick(func() {
						signalField(&d.open).Set(false)
					})
					fit(control.Button(words.save, control.ButtonProps{})).OnClick(func() {
						d.saved = map[string]string{"name": signalField(&d.name).Get(), "username": signalField(&d.username).Get()}
						d.saves++
						signalField(&p.action).Set("Local dialog action: Save changes")
					})
				} else {
					closeButton := func() {
						fit(control.Button(tr("Close"), control.ButtonProps{Variant: control.Outline})).OnClick(func() {
							signalField(&d.open).Set(false)
						})
					}
					if signalField(&p.recipe).Get() == "share" {
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.Start)).Children(func() {
							fit(control.Button(tr("Close"), control.ButtonProps{})).OnClick(func() {
								signalField(&d.open).Set(false)
							})
						})
					} else {
						closeButton()
					}
				}
			}
		}
		overlay.Dialog(signalField(&d.open), props, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(24)).Children(func() {
				switch {
				case profile:
					control.FieldGroup(func() {
						for _, field := range []struct {
							label  string
							value  *ui.Signal[string]
							handle *ui.Element
						}{{words.name, signalField(&d.name), &d.nameTarget}, {words.username, signalField(&d.username), nil}} {
							control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
								label := f.Label(control.FieldLabelProps{Text: tr(field.label)}, nil)
								if signalField(&p.recipe).Get() != "create-form" {
									label.Style(s.LineHeight(1))
								}
								f.Control(func() ui.Element {
									return control.Input(field.value, control.InputProps{Label: tr(field.label), Handle: field.handle, OnChange: func(string) { d.changes++ }})
								})
							}).Key(field.label)
						}
					})
				case signalField(&p.recipe).Get() == "share":
					control.Input(signalField(&d.link), control.InputProps{Label: tr("Link"), ReadOnly: true})
				case scrollable:
					height := c.Size().Get().Height
					fraction := float32(.5)
					if strings.HasPrefix(signalField(&p.recipe).Get(), "create-") {
						fraction = .7
					}
					ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1), s.MaxHeight(height*fraction)).Scrollbars(false).Role(ui.RoleRegion).Label(tr("Dialog source scroll")).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
							for i := 0; i < 10; i++ {
								ui.Text(dialogSourceLorem).Key(i).Style(s.Margin(0, 0, 16, 0))
							}
						})
					})
				case signalField(&p.recipe).Get() == "create-chat":
					p.chat(h, native, d)
				}
			})
		})
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if signalField(&p.recipe).Get() == "rtl" {
		ui.Column().Direction(childDirection(signalField(&p.language).Get())).Children(build)
	} else {
		build()
	}
}

func (p *dialogCompositionPreviewState) guardedDraft(d *dialogCompositionDraft) {

	guardHint := signalField(&d.guardHint)
	action := signalField(&p.action)
	control.Button(tr("Edit draft"), control.ButtonProps{Variant: control.Outline}).Ref(&d.trigger).OnClick(func() {
		guardHint.Set(false)
		d.draftSavePending = false
		action.Set("")
		signalField(&d.open).Set(true)
	})
	overlay.Dialog(signalField(&d.open), overlay.DialogProps{
		Title: tr("Edit draft"), InitialFocus: &d.nameTarget, ReturnFocus: &d.trigger,
		OnBeforeDismiss: func(overlay.ModalDismissReason) bool {
			unchanged := signalField(&d.about).Get() == d.saved["draft"]
			if !unchanged {
				guardHint.Set(true)

			}
			return unchanged
		},
		OnOpenChangeComplete: func(open bool) {
			if !open && d.draftSavePending {
				d.draftSavePending = false
				action.Set("Draft saved")
			}
		},
		Footer: func() {
			control.Button(tr("Discard draft"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
				{
					next0, next1 := d.saved["draft"], false
					signalField(&d.about).Set(next0)
					signalField(&d.open).Set(next1)
				}
			})
			control.Button(tr("Save draft"), control.ButtonProps{}).OnClick(func() {
				{
					next0, next1 := map[string]string{"draft": signalField(&d.about).Get()}, false
					d.saved = next0
					signalField(&d.open).Set(next1)
				}
				d.draftSavePending = true
			})
		},
	}, func() {
		control.Input(signalField(&d.about), control.InputProps{Label: tr("Draft"), Handle: &d.nameTarget})
		ui.Show(func() bool { return guardHint.Get() && signalField(&d.about).Get() != d.saved["draft"] }, func() {
			ui.Text(tr("Save or discard your draft before closing.")).Role(ui.RoleStatus)
		})
	})
}

var dialogChatSections = []control.Option{{Value: "general", Label: "General"}, {Value: "notifications", Label: "Notifications"}, {Value: "personalization", Label: "Personalization"}, {Value: "security", Label: "Security"}}
var dialogChatThemes = []control.Option{{Value: "light", Label: "Light"}, {Value: "dark", Label: "Dark"}, {Value: "system", Label: "System"}}
var dialogChatAccents = []control.Option{{Value: "default", Label: "Default"}, {Value: "red", Label: "Red"}, {Value: "blue", Label: "Blue"}, {Value: "green", Label: "Green"}, {Value: "purple", Label: "Purple"}, {Value: "pink", Label: "Pink"}}
var dialogChatLanguages = []control.Option{{Value: "auto", Label: "Auto"}, {Value: "en", Label: "English"}, {Value: "es", Label: "Spanish"}, {Value: "fr", Label: "French"}, {Value: "de", Label: "German"}, {Value: "it", Label: "Italian"}, {Value: "pt", Label: "Portuguese"}, {Value: "ru", Label: "Russian"}, {Value: "zh", Label: "Chinese"}, {Value: "ja", Label: "Japanese"}, {Value: "ko", Label: "Korean"}, {Value: "ar", Label: "Arabic"}, {Value: "hi", Label: "Hindi"}, {Value: "bn", Label: "Bengali"}, {Value: "te", Label: "Telugu"}, {Value: "mr", Label: "Marathi"}, {Value: "kn", Label: "Kannada"}, {Value: "ml", Label: "Malayalam"}}
var dialogChatVoices = []control.Option{{Value: "samantha", Label: "Samantha"}, {Value: "alex", Label: "Alex"}, {Value: "fred", Label: "Fred"}, {Value: "victoria", Label: "Victoria"}, {Value: "tom", Label: "Tom"}, {Value: "karen", Label: "Karen"}, {Value: "sam", Label: "Sam"}, {Value: "daniel", Label: "Daniel"}}

func (p *dialogCompositionPreviewState) chat(h *desktop.Host, native bool, d *dialogCompositionDraft) {
	c := ui.Current()
	narrow := func() bool { return c.Size().Get().Width < 768 }
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(16)).Children(func() {
		ui.Show(narrow, func() {
			control.NativeSelect(signalField(&d.tab), control.SelectProps{Label: tr("Chat settings section"), Options: localizedOptions(dialogChatSections)}).Style(s.Width(s.Fill))
		})
		nav.TabsRoot(signalField(&d.tab), nav.TabsRootProps{Key: "dialog-chat-tabs", Label: tr("Chat settings tabs")}, func() {
			ui.Show(func() bool { return !narrow() }, func() {
				nav.TabsList(nav.TabsListProps{Label: tr("Chat settings tabs")}, func() {
					for _, o := range dialogChatSections {
						nav.TabsTrigger(o.Value, nav.TabsTriggerProps{Label: tr(o.Label)})
					}
				}).Style(s.Width(s.Fill), s.AlignSelf(s.Stretch))
			})
			ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Shrink(1), s.MaxHeight(func() float32 { return c.Size().Get().Height * .7 }), s.BorderWidth(1), s.BorderColor(theme.TokensOf().Border), s.Radius(theme.TokensOf().RadiusLG())).Role(ui.RoleRegion).Label(tr("Chat settings content")).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(550), s.Padding(24)).Children(func() {
					for _, section := range dialogChatSections {
						nav.TabsContent(section.Value, nav.TabsContentProps{}, func() { p.chatPanel(h, native, d, section.Value) })
					}
				})
			})
		}).Style(s.Width(s.Fill), s.MinHeight(0))
	})
}

func (p *dialogCompositionPreviewState) chatSelect(h *desktop.Host, native bool, d *dialogCompositionDraft, key, label, description string, value *ui.Signal[string], options []control.Option, responsive bool) {

	orientation := control.FieldHorizontal
	if responsive {
		orientation = control.FieldResponsive
	}
	control.FieldWith(control.FieldProps{Orientation: orientation, ResponsiveWidth: 400}, func(f *control.FieldScope) {
		if description != "" {
			f.Content(func() {
				f.Label(control.FieldLabelProps{Text: tr(label)}, nil)
				f.Description(tr(description))
			})
		} else {
			f.Label(control.FieldLabelProps{Text: tr(label)}, nil)
		}
		f.Control(func() ui.Element {
			e := p.choose(h, native, "source-dialog-"+key, value, control.SelectProps{Label: tr(label), Options: localizedOptions(options)}).Style(s.MinWidth(125), s.Width(125), s.NoShrink(true))
			e.OnChange(func() {
				d.changes++
			})
			return e
		})
	}).Key(key)
}

func (p *dialogCompositionPreviewState) chatPanel(h *desktop.Host, native bool, d *dialogCompositionDraft, section string) {
	control.FieldGroup(func() {
		sep := func() { control.FieldSeparator("") }
		switch section {
		case "general":
			p.chatSelect(h, native, d, "theme", "Theme", "", signalField(&d.chatTheme), dialogChatThemes, false)
			sep()
			p.chatSelect(h, native, d, "accent", "Accent Color", "", signalField(&d.accent), dialogChatAccents, false)
			sep()
			p.chatSelect(h, native, d, "spoken", "Spoken Language", "For best results, select the language you mainly speak. If it's not listed, it may still be supported via auto-detection.", signalField(&d.spoken), dialogChatLanguages, true)
			sep()
			p.chatSelect(h, native, d, "voice", "Voice", "", signalField(&d.voice), dialogChatVoices, false)
		case "notifications":
			dialogSourceFieldset(func() {
				control.FieldLabel(control.FieldLabelProps{Text: tr("Responses")}, nil)
				control.FieldDescription(tr("Get notified when ChatGPT responds to requests that take time, like research or image generation."))
				checked := ui.NewSignal(true)
				control.Checkbox(checked, tr("Push notifications"), control.CheckboxProps{Disabled: true}).Style(s.FontWeight(400))
			})
			sep()
			dialogSourceFieldset(func() {
				control.FieldLabel(control.FieldLabelProps{Text: tr("Tasks")}, nil)
				owner := ui.Box().Style(s.Width(s.Fill))
				router := new(ui.NewRouter("/dialog-examples"))
				owner.Children(func() {
					(*router).View(func(*ui.Route) {
						control.FieldDescriptionWith("Get notified when tasks you've created have updates. Manage tasks", func() {
							ui.RichText(func() {
								ui.Text(tr("Get notified when tasks you've created have updates. "))
								// TODO(mygo 1.0): this handler changes d.actions, p.action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
								ui.Link(tr("Manage tasks"), "#").Style(s.Underline(true)).OnClick(func() {
									d.actions++
									signalField(&p.action).Set("Local dialog action: Manage tasks")
								})
							}).Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
						})
					})
				})
				ui.Column().Style(s.Gap(12)).Children(func() {
					control.Checkbox(signalField(&d.taskPush), tr("Push notifications"), control.CheckboxProps{}).Style(s.FontWeight(400))
					control.Checkbox(signalField(&d.taskEmail), tr("Email notifications"), control.CheckboxProps{}).Style(s.FontWeight(400))
				})
			})
		case "personalization":
			control.FieldWith(control.FieldProps{Orientation: control.FieldResponsive, ResponsiveWidth: 400}, func(f *control.FieldScope) {
				f.Label(control.FieldLabelProps{Text: tr("Nickname")}, nil)
				f.Control(func() ui.Element {
					return control.InputGroup(control.InputGroupProps{InlineEnd: func() {
						anchor := control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.IconExtraSmall, Label: tr("Nickname help"), Icon: outlined.Info()})
						props := desktop.TooltipProps{Description: tr("Used to identify you in the chat."), MaxWidth: 280}
						content := func() {
							ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
								ui.Text(tr("Used to identify you in the chat."))
								display.KbdWith("N", display.KbdProps{InTooltip: !native})
							})
						}
						var err error
						if native {
							err = desktop.NativeTooltipWith(h, "source-dialog-help", anchor, props, content)
						} else {
							err = desktop.TooltipWith(h, "source-dialog-help", anchor, props, content)
						}
						if err != nil {
							p.popupError = err.Error()
						}
					}}, func() ui.Element {
						return control.Input(signalField(&d.nickname), control.InputProps{Label: tr("Nickname"), Placeholder: "Broski", OnChange: func(string) { d.changes++ }})
					})
				})
			})
			sep()
			control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
				f.Content(func() {
					f.Label(control.FieldLabelProps{Text: tr("More about you")}, nil)
					f.Description(tr("Tell us more about yourself. This will be used to help us personalize your experience."))
				})
				f.Control(func() ui.Element {
					return control.Textarea(signalField(&d.about), control.TextareaProps{Label: tr("More about you"), Placeholder: tr("I'm a software engineer..."), OnChange: func(string) { d.changes++ }}).Style(s.MinHeight(120))
				})
			})
			sep()
			control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
				f.Label(control.FieldLabelProps{Label: tr("Enable customizations"), Choice: true}, func() {
					ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Align(s.Center)).Children(func() {
						f.Content(func() {
							ui.Text(tr("Enable customizations")).Style(s.FontSize(14), s.FontWeight(500))
							f.Description(tr("Enable customizations to make ChatGPT more personalized."))
						})
						f.Control(func() ui.Element {
							return control.Switch(signalField(&d.custom), control.SwitchProps{})
						})
					})
				}).Style(s.BorderWidth(0), s.BorderColor(s.Transparent), s.Padding(0))
			})
		case "security":
			control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(f *control.FieldScope) {
				f.Content(func() {
					f.Label(control.FieldLabelProps{Text: tr("Multi-factor authentication")}, nil)
					f.Description(tr("Enable multi-factor authentication to secure your account. If you do not have a two-factor authentication device, you can use a one-time code sent to your email."))
				})
				f.Control(func() ui.Element {
					return control.Switch(signalField(&d.twoFactor), control.SwitchProps{})
				})
			})
			sep()
			for _, item := range []struct{ title, description, button string }{{"Log out", "Log out of your account on this device.", "Log Out"}, {"Log out of all devices", "This will log you out of all devices, including the current session. It may take up to 30 minutes for the changes to take effect.", "Log Out All"}} {
				ui.Row().Key(item.title).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(12), s.Align(s.Center)).Children(func() {
					control.FieldContent(func() {
						ui.Text(tr(item.title)).Style(s.FontSize(14), s.FontWeight(500))
						control.FieldDescription(tr(item.description))
					})
					control.Button(item.button, control.ButtonProps{Variant: control.Outline, Size: control.Small}).Style(s.NoShrink(true)).OnClick(func() {
						d.actions++
						signalField(&p.action).Set("Local dialog action: " + item.button)
					})
				})
				if item.button == "Log Out" {
					sep()
				}
			}
		}
	})
}

func dialogSourceFieldset(content func()) {
	control.FieldSetWith(control.FieldSetProps{}, control.FieldSetSlots{Content: func() { content() }})
}

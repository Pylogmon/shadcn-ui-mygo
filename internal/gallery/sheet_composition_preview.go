package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type sheetCompositionPreviewState struct {
	sourceRecipePicker
	drafts map[string]*sheetProfileDraft
}

type sheetProfileDraft struct {
	name, username           *ui.Signal[string]
	savedName, savedUsername string
	saved                    bool
	savedSummary             *ui.Signal[string]
}

var sheetCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Profile Sheet (docs)"},
	{Value: "usage", Label: "Sheet usage (docs)"},
	{Value: "side", Label: "Sheet Sides (docs)"},
	{Value: "no-close", Label: "Sheet No Close Button (docs)"},
	{Value: "rtl", Label: "Translated Sheet"},
	{Value: "create-form", Label: "Create: Sheet with Form"},
	{Value: "create-no-close", Label: "Create: Sheet No Close Button"},
	{Value: "create-side", Label: "Create: Sheet Sides"},
}

var sheetSourceSides = [...]struct {
	label string
	side  overlay.Placement
}{
	{"Top", overlay.Top}, {"Right", overlay.Right}, {"Bottom", overlay.Bottom}, {"Left", overlay.Left},
}

type sheetProfileWords struct{ open, title, description, name, username, save, close string }

func sheetSourceProfile(language string) sheetProfileWords {
	switch language {
	case "ar":
		return sheetProfileWords{"فتح", "تعديل الملف الشخصي", "قم بإجراء تغييرات على ملفك الشخصي هنا. انقر حفظ عند الانتهاء.", "الاسم", "اسم المستخدم", "حفظ التغييرات", "إغلاق"}
	case "he":
		return sheetProfileWords{"פתח", "עריכת פרופיל", "בצע שינויים בפרופיל שלך כאן. לחץ שמור כשתסיים.", "שם", "שם משתמש", "שמור שינויים", "סגור"}
	default:
		return sheetProfileWords{"Open", "Edit profile", "Make changes to your profile here. Click save when you're done.", "Name", "Username", "Save changes", "Close"}
	}
}

func (p *sheetCompositionPreviewState) view(host *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*sheetProfileDraft)
	}
	p.sourceRecipePicker.view(host, native, "source-sheet", "Sheet compositions", "Sheet configuration",
		"Sheet language", sheetCompositionRecipes, p.draw)
}

func (p *sheetCompositionPreviewState) draw() {
	c := ui.Current()
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12))
	root.Children(func() {
		recipe := p.recipe.Peek()
		direction := ""
		if recipe == "rtl" {
			direction = p.language.Peek()
		}
		words := sheetSourceProfile(direction)
		if recipe == "side" || recipe == "create-side" {
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Justify(s.Center)).Children(func() {
				for _, option := range sheetSourceSides {
					open := ui.NewSignal(false)
					var opener ui.Element
					control.Button(option.label, control.ButtonProps{Variant: control.Outline}).Key(option.side).Ref(&opener).OnClick(func() { open.Set(true) })
					props := overlay.SheetProps{Side: option.side, ReturnFocus: &opener, Title: tr(words.title), Description: tr(words.description), CloseLabel: tr("Close sheet")}
					props.SizeSource = func() float32 { return sheetPreviewSize(c.Size().Get(), option.side) }
					props.Footer = sheetSourceFooter(words.save, "Cancel", open, nil)
					overlay.Sheet(open, props, func() { sheetSourceParagraphs(recipe == "create-side") })
				}
			})
			return
		}
		open := ui.NewSignal(false)
		var opener ui.Element
		props := overlay.SheetProps{Side: overlay.Right, ReturnFocus: &opener, LogicalSide: recipe == "rtl"}
		var body func()
		switch recipe {
		case "usage":
			words.title, words.description = "Are you absolutely sure?", "This action cannot be undone."
		case "no-close", "create-no-close":
			words.open, words.title = "Open Sheet", "No Close Button"
			words.description = "This sheet doesn't have a close button in the top-right corner. Click outside to close."
			if recipe == "create-no-close" {
				words.open = "No Close Button"
				words.description = "This sheet doesn't have a close button in the top-right corner. You can only close it using the button below."
			}
			props.HideClose = true
		default:
			draft := p.drafts[recipe]
			if draft == nil {
				draft = &sheetProfileDraft{name: ui.NewSignal("Pedro Duarte"), username: ui.NewSignal("@peduarte")}
				p.drafts[recipe] = draft
			}
			props.Footer = sheetSourceFooter(words.save, words.close, open, func() {
				draft.savedName, draft.savedUsername, draft.saved = draft.name.Peek(), draft.username.Peek(), true
				signalField(&draft.savedSummary).Set(trf("Saved profile: %s (%s)", draft.savedName, draft.savedUsername))
			})
			body = func() { sheetSourceFields(draft, words, recipe != "demo") }
		}
		control.Button(words.open, control.ButtonProps{Variant: control.Outline}).Ref(&opener).OnClick(func() { open.Set(true) })
		props.SizeSource = func() float32 { return sheetPreviewSize(c.Size().Get(), overlay.Right) }
		props.Title, props.Description = tr(words.title), tr(words.description)
		props.CloseLabel = tr("Close sheet")
		overlay.Sheet(open, props, body)
		if draft := p.drafts[recipe]; draft != nil {
			summary := signalField(&draft.savedSummary)
			ui.Show(func() bool { return summary.Get() != "" }, func() {
				ui.Text(summary).Label(summary).Style(s.FontSize(13)).Role(ui.RoleStatus)
			})
		}
	})
}

func sheetPreviewSize(window ui.Size, side overlay.Placement) float32 {
	if side == overlay.Top || side == overlay.Bottom {
		return window.Height * .5
	}
	if window.Width >= 640 {
		return min(window.Width*.75, 384)
	}
	return window.Width * .75
}

func sheetSourceFields(draft *sheetProfileDraft, words sheetProfileWords, fieldGroup bool) {
	if fieldGroup {
		control.FieldGroup(func() {
			modalSourceField(words.name, signalField(&draft.name))
			modalSourceField(words.username, signalField(&draft.username))
		})
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, field := range []struct {
			label string
			value *ui.Signal[string]
		}{{words.name, signalField(&draft.name)}, {words.username, signalField(&draft.username)}} {
			ui.Column().Key(field.value).Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				label := control.Label(field.label)
				control.Input(field.value, control.InputProps{Label: field.label}).LabelledBy(label)
			})
		}
	})
}

func sheetSourceParagraphs(create bool) {
	gap, lineHeight := float32(8), float32(1.625)
	if create {
		gap, lineHeight = 16, 1.5
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
		for i := range 10 {
			ui.Text(dialogSourceLorem).Key(i).Style(s.Width(s.Fill), s.LineHeight(lineHeight), s.TextColor(theme.TokensOf().PopoverForeground))
		}
	})
}

func sheetSourceFooter(saveLabel, closeLabel string, open *ui.Signal[bool], save func()) func() {
	return func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			control.Button(saveLabel, control.ButtonProps{}).Style(s.Width(s.Fill)).OnClick(func() {
				if !(save != nil) {
					return
				}

				save()
			})
			control.Button(closeLabel, control.ButtonProps{Variant: control.Outline}).Style(s.Width(s.Fill)).OnClick(func() {
				open.Set(false)
			})
		})
	}
}

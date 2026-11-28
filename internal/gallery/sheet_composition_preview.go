package gallery

import (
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
	name, username, savedName, savedUsername string
	saved                                    bool
}

type sheetSourceMount struct {
	open   bool
	side   int
	opener [4]ui.Handle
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

func (p *sheetCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	if p.drafts == nil {
		p.drafts = make(map[string]*sheetProfileDraft)
	}
	p.sourceRecipePicker.view(c, host, native, "source-sheet", "Sheet compositions", "Sheet configuration",
		"Sheet language", sheetCompositionRecipes, p.draw)
}

func (p *sheetCompositionPreviewState) draw(c *ui.Context) {
	root := ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12)
	mount := ui.Local(root, "sheet-source-state", func() sheetSourceMount { return sheetSourceMount{side: 1} })
	root.Children(func() {
		direction := ""
		if p.recipe == "rtl" {
			direction = p.language
		}
		words := sheetSourceProfile(direction)
		props := overlay.SheetProps{Side: overlay.Right, ReturnFocus: &mount.opener[1], LogicalSide: p.recipe == "rtl"}
		var body func()
		switch p.recipe {
		case "side", "create-side":
			ui.Row(c).Gap(8).Wrap().Justify(ui.Center).Children(func() {
				for i, option := range sheetSourceSides {
					if control.Button(c.Key(option.side), option.label, control.ButtonProps{Variant: control.Outline}).Bind(&mount.opener[i]).Clicked() {
						mount.open, mount.side = true, i
					}
				}
			})
			props.Side = sheetSourceSides[mount.side].side
			props.ReturnFocus = &mount.opener[mount.side]
			props.Footer = sheetSourceFooter(c, words.save, "Cancel", &mount.open, nil)
			body = func() { sheetSourceParagraphs(c, p.recipe == "create-side") }
		case "usage":
			words.title, words.description = "Are you absolutely sure?", "This action cannot be undone."
		case "no-close", "create-no-close":
			words.open, words.title = "Open Sheet", "No Close Button"
			words.description = "This sheet doesn't have a close button in the top-right corner. Click outside to close."
			if p.recipe == "create-no-close" {
				words.open = "No Close Button"
				words.description = "This sheet doesn't have a close button in the top-right corner. You can only close it using the button below."
			}
			props.HideClose = true
		default:
			draft := p.drafts[p.recipe]
			if draft == nil {
				draft = &sheetProfileDraft{name: "Pedro Duarte", username: "@peduarte"}
				p.drafts[p.recipe] = draft
			}
			props.Footer = sheetSourceFooter(c, words.save, words.close, &mount.open, func() {
				draft.savedName, draft.savedUsername, draft.saved = draft.name, draft.username, true
			})
			body = func() { sheetSourceFields(c, draft, words, p.recipe != "demo") }
		}
		if p.recipe != "side" && p.recipe != "create-side" {
			if control.Button(c, words.open, control.ButtonProps{Variant: control.Outline}).Bind(&mount.opener[1]).Clicked() {
				mount.open = true
			}
		}
		width, height := c.Size()
		props.Size = width * .75
		if width >= 640 {
			props.Size = min(props.Size, 384)
		}
		if props.Side == overlay.Top || props.Side == overlay.Bottom {
			props.Size = height * .5
		}
		props.Title, props.Description = tr(c, words.title), tr(c, words.description)
		props.Header = func() { dialogSourceHeader(c, words.title, words.description) }
		overlay.Sheet(c, &mount.open, props, body)
		if draft := p.drafts[p.recipe]; draft != nil && draft.saved {
			ui.Text(c, trf(c, "Saved profile: %s (%s)", draft.savedName, draft.savedUsername)).FontSize(13).Role(ui.RoleStatus)
		}
	})
}

func sheetSourceFields(c *ui.Context, draft *sheetProfileDraft, words sheetProfileWords, fieldGroup bool) {
	if fieldGroup {
		control.FieldGroup(c, func() {
			modalSourceField(c.Key("name"), words.name, &draft.name)
			modalSourceField(c.Key("username"), words.username, &draft.username)
		})
		return
	}
	ui.Column(c).FillWidth().Gap(24).Children(func() {
		for _, field := range []struct {
			label string
			value *string
		}{{words.name, &draft.name}, {words.username, &draft.username}} {
			ui.Column(c.Key(field.value)).FillWidth().Gap(12).Children(func() {
				label := control.Label(c, field.label)
				control.Input(c, field.value, control.InputProps{Label: field.label}).LabelledBy(label)
			})
		}
	})
}

func sheetSourceParagraphs(c *ui.Context, create bool) {
	gap, lineHeight := float32(8), float32(1.625)
	if create {
		gap, lineHeight = 16, 1.5
	}
	ui.Column(c).FillWidth().Gap(gap).Children(func() {
		for i := range 10 {
			ui.Text(c.Key(i), dialogSourceLorem).FillWidth().LineHeight(lineHeight).TextColor(theme.TokensOf(c).PopoverForeground)
		}
	})
}

func sheetSourceFooter(c *ui.Context, saveLabel, closeLabel string, open *bool, save func()) func() {
	return func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if control.Button(c, saveLabel, control.ButtonProps{}).FillWidth().Clicked() && save != nil {
				save()
			}
			if control.Button(c, closeLabel, control.ButtonProps{Variant: control.Outline}).FillWidth().Clicked() {
				*open = false
			}
		})
	}
}

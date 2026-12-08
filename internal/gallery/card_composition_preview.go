package gallery

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"math"
	"net/mail"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Only application data, decoded images and public scroll/focus handles survive
// frames. Every slot is constructed with its current Card child Context.
type cardCompositionPreviewState struct {
	sourceRecipePicker
	action        *ui.Signal[string]
	spacing       *ui.Signal[[]string]
	login         [4]cardLoginDraft
	focusedLogin  *cardLoginFocus
	terms         *ui.ScrollState
	termsDecision string
	transcribed   bool
	landscapes    int
	coverColor    s.Color
	cover         *ui.Bitmap
}

type cardLoginDraft struct {
	email, password *ui.Signal[string]
	error           *ui.Signal[string]
	submitted       bool
	editors         [2]*ui.TextInputElement
}

type cardLoginFocus struct {
	draft      *cardLoginDraft
	field      int
	start, end int
}

func (p *cardCompositionPreviewState) rememberLoginFocus() {
	p.focusedLogin = nil
	for i := range p.login {
		draft := &p.login[i]
		for field, editor := range draft.editors {
			if editor != nil && editor.Focused() {
				start, end := editor.TextSelection()
				p.focusedLogin = &cardLoginFocus{draft, field, start, end}
				return
			}
		}
	}
}

var cardCompositionRecipes = []control.Option{
	{Value: "default", Label: "Default size"},
	{Value: "small", Label: "Small size"},
	{Value: "edge", Label: "Content edge to edge"},
	{Value: "spacing", Label: "Custom spacing"},
	{Value: "header", Label: "Header with border"},
	{Value: "footer", Label: "Footer with border"},
	{Value: "header-small", Label: "Header with border (small)"},
	{Value: "footer-small", Label: "Footer with border (small)"},
	{Value: "image", Label: "With image"},
	{Value: "image-small", Label: "With image (small)"},
	{Value: "login", Label: "Login"},
	{Value: "notes", Label: "Meeting notes"},
	{Value: "docs-login", Label: "Login with header action"},
	{Value: "reports", Label: "Scheduled reports"},
	{Value: "docs-spacing", Label: "Login with custom spacing"},
	{Value: "event", Label: "Featured event"},
	{Value: "rtl", Label: "Translated RTL login"},
}

func (p *cardCompositionPreviewState) initialize() {
	if p.action == nil {
		p.recipe = ui.NewSignal("default")
		p.spacing = newSignalValue([]string{"16"})
		p.action = ui.NewSignal("")
	}
}

func (p *cardCompositionPreviewState) view(host *desktop.Host, native bool) {
	p.initialize()
	display.CardWith(display.CardProps{Label: tr("Card compositions"), Size: display.CardSmall}, display.CardSlots{
		Title: tr("Card compositions"), Description: tr("Source layouts, real editors and independent actions."),
		Content: func() {
			p.sourceRecipePicker.content(host, native, "card-composition", "Card configuration", "Card language", cardCompositionRecipes, func() {
				if recipe := p.recipe.Peek(); recipe == "spacing" || recipe == "docs-spacing" {
					p.spacingControl()
				}
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center)).Children(p.card)
			})
			p.status()
		},
	})
}

func (p *cardCompositionPreviewState) status() {
	window := ui.Current()
	ui.Show(func() bool { return p.action.Get() != "" }, func() {
		label := func() string { return messages.Format(window.Locale(), p.action.Get(), nil) }
		ui.Text(label).Style(s.FontSize(13)).Role(ui.RoleStatus).Label(label)
	})
}

func (p *cardCompositionPreviewState) spacingControl() {
	control.ToggleGroup(p.spacing, control.ToggleGroupProps{Label: tr("Card spacing"), Outline: true, Size: control.Small,
		Items:               localizedOptions([]control.Option{{Value: "16", Label: "16px"}, {Value: "20", Label: "20px"}, {Value: "24", Label: "24px"}, {Value: "32", Label: "32px"}}),
		OnBeforeValueChange: func(v []string) bool { return len(v) > 0 },
	}).Style(s.AlignSelf(s.Center))
}

func (p *cardCompositionPreviewState) card() {
	recipe := p.recipe.Peek()
	small := recipe == "small" || strings.HasSuffix(recipe, "-small") || recipe == "reports"
	size, buttonSize := display.CardDefault, control.Size(0)
	if small {
		size, buttonSize = display.CardSmall, control.Small
	}
	props := display.CardProps{Label: tr("Source card"), Size: size}
	slots := display.CardSlots{}
	maxWidth := float32(384)
	paragraph := func(text string) func() {
		return func() { ui.Text(tr(text)).Style(s.FontSize(14), s.LineHeight(1.5)) }
	}
	action := func(text, label, result string, variant control.Variant) func() {
		return func() {
			control.Button(tr(text), control.ButtonProps{Label: tr(label), Size: buttonSize, Variant: variant}).Style(s.Width(s.Fill)).OnClick(func() {
				p.action.Set(result)
			})
		}
	}
	switch recipe {
	case "default", "small":
		name, description, body := "Default Card", "This card uses the default size variant.", `The card component supports a size prop that defaults to "default" for standard spacing and sizing.`
		if small {
			name, description, body = "Small Card", "This card uses the small size variant.", `The card component supports a size prop that can be set to "sm" for a more compact appearance.`
		}
		slots.Title, slots.Description, slots.Content, slots.Footer = name, description, paragraph(body), action("Action", "Run card action", "Local card action", control.Outline)
	case "header", "header-small":
		props.HeaderBorder = true
		slots.Title, slots.Description = "Header with Border", "This is a card with a header that has a bottom border."
		if small {
			slots.Description = "This is a small card with a header that has a bottom border."
		}
		slots.Content = paragraph("The header has a border-b class applied, creating a visual separation between the header and content sections.")
	case "footer", "footer-small":
		props.FooterBorder = true
		slots.Content = paragraph("The footer has a border-t class applied, creating a visual separation between the content and footer sections.")
		slots.Footer = action("Footer with Border", "Run bordered footer action", "Local bordered footer action", control.Outline)
	case "edge":
		props.ContentBleed = true
		slots.Title, slots.Description = "Terms of Service", "Review the terms before accepting the agreement."
		slots.Content = func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(0)).Children(func() {
				p.termsContent()
				p.termsActions()
			})
		}
	case "spacing":
		props.SpacingSource = p.spacingValue
		slots.Title, slots.Description = "Release Health", "Track readiness across launch signals."
		slots.Content = func() {
			t := theme.TokensOf()
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12), s.Radius(t.RadiusLG()), s.Background(t.Muted.Alpha(.5))).Children(func() {
				for _, row := range [][2]string{{"Checks passed", "24 / 26"}, {"Open blockers", "2"}} {
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
						ui.Text(row[0]).Style(s.TextColor(t.MutedForeground))
						ui.Text(row[1]).Style(s.FontWeight(500))
					})
				}
			})
		}
	case "image", "image-small":
		slots.Title, slots.Description = "Beautiful Landscape", "A stunning view that captures the essence of natural beauty."
		slots.Media = func() { p.landscape() }
		slots.Footer = func() {
			control.Button(tr("Button"), control.ButtonProps{Label: tr("Add landscape"), Size: buttonSize, Icon: outlined.Add()}).Style(s.Width(s.Fill)).OnClick(func() {
				p.landscapes++
				p.action.Set(fmt.Sprintf("Local landscape actions: %d", p.landscapes))
			})
		}
	case "notes":
		slots.Title, slots.Description = "Meeting Notes", "Transcript from the meeting with the client."
		slots.Action = func() {
			control.Button(tr("Transcribe"), control.ButtonProps{Variant: control.Outline, Size: control.Small, Icon: outlined.ClosedCaption()}).OnClick(func() {
				p.transcribed = true
				p.action.Set("Local transcript preview shown")
			})
		}
		slots.Content = func() {
			ui.Text(tr("Client requested dashboard redesign with focus on mobile responsiveness.")).Style(s.FontSize(14), s.LineHeight(1.5))
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.PaddingStart(24)).Style(s.Padding(4, 0, 0)).Role(ui.RoleList).Label(tr("Meeting agenda")).Children(func() {
				for i, text := range []string{"New analytics widgets for daily/weekly metrics", "Simplified navigation menu", "Dark mode support", "Timeline: 6 weeks", "Follow-up meeting scheduled for next Tuesday"} {
					ui.Textf("%d. %s", i+1, text).Style(s.FontSize(14), s.LineHeight(1.5)).Role(ui.RoleListItem).Label(tr(text)).PositionInSet(i+1, 5)
				}
			})
		}
		slots.Footer = func() {
			display.AvatarGroup(display.AvatarGroupProps{Label: tr("Meeting participants"), Max: 3, Total: 11, Items: cardMeetingParticipants()})
		}
	case "login", "docs-login", "docs-spacing", "rtl":
		index := map[string]int{"login": 0, "docs-login": 1, "docs-spacing": 2, "rtl": 3}[recipe]
		if recipe == "docs-spacing" {
			props.SpacingSource = p.spacingValue
		}
		slots = p.loginSlots(&p.login[index], recipe != "login")
	case "reports":
		maxWidth = 320
		slots.Title, slots.Description = "Scheduled reports", "Weekly snapshots. No more manual exports."
		slots.Content = func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8, 0, 8, 0)).Role(ui.RoleList).Label(tr("Scheduled report features")).Children(func() {
				for i, text := range []string{"Choose a schedule (daily, or weekly).", "Send to channels or specific teammates.", "Include charts, tables, and key metrics."} {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Role(ui.RoleListItem).Label(tr(text)).PositionInSet(i+1, 3).Children(func() {
						ui.Column().Style(s.NoShrink(true)).Style(s.Padding(2, 0, 0)).AccessHidden(true).Children(func() {
							material.Icon(outlined.ChevronRight(), material.Props{Size: 16}).Style(s.TextColor(theme.TokensOf().MutedForeground))
						})
						ui.Text(tr(text)).Style(s.MinWidth(0), s.Grow(1), s.FontSize(14), s.LineHeight(1.5)).AccessHidden(true)
					})
				}
			})
		}
		slots.Footer = func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				action("Set up scheduled reports", "Set up scheduled reports", "Local scheduled-report setup", control.Default)()
				action("See what's new", "See what's new", "Local report release notes", control.Outline)()
			})
		}
	case "event":
		slots.Title, slots.Description = "Design systems meetup", "A practical talk on component APIs, accessibility, and shipping faster."
		slots.Action = func() { display.Badge(tr("Featured"), display.BadgeSecondary) }
		slots.Media = func() {
			tokens := theme.TokensReader()
			display.AspectRatio(16.0/9, func() {
				ui.Image(func() ui.ImageSource {
					if tokens().Dark {
						return cardEventDark
					}
					return cardEventLight
				}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).Role(ui.RoleImage).Label(tr("Event cover"))
			})
		}
		slots.Footer = action("View Event", "View Event", "Local event preview: Design systems meetup", control.Default)
	}
	display.CardWith(props, slots).Style(s.MaxWidth(maxWidth))
}

func childDirection(language string) ui.Direction {
	if language == "ar" || language == "he" {
		return ui.RightToLeft
	}
	return ui.LeftToRight
}
func (p *cardCompositionPreviewState) spacingValue() float32 {
	if selected := p.spacing.Get(); len(selected) > 0 {
		v, _ := strconv.Atoi(selected[0])
		if v == 16 || v == 20 || v == 24 || v == 32 {
			return float32(v)
		}
	}
	return 16
}

var cardTerms = []string{
	"These terms govern your use of the workspace, including access to shared documents, project files, and collaboration tools.",
	"You are responsible for the content you upload and for ensuring that your team has the appropriate permissions to view or edit it.",
	"We may update features or limits as the service evolves. When those changes materially affect your workflow, we will notify your workspace administrators.",
	"By continuing, you agree to keep your account credentials secure and to follow your organization's acceptable use policies.",
}

func (p *cardCompositionPreviewState) termsActions() {
	ui.Row().Style(s.Width(s.Fill), s.Padding(0, 24, 0, 24), s.Justify(s.End), s.Gap(8)).Children(func() {
		for _, x := range []struct {
			text    string
			variant control.Variant
		}{{"Decline", control.Outline}, {"Accept", control.Default}} {
			control.Button(tr(x.text), control.ButtonProps{Variant: x.variant}).OnClick(func() {
				p.termsDecision = x.text
				p.action.Set("Local agreement decision: " + x.text)
			})
		}
	})
}

func (p *cardCompositionPreviewState) termsContent() {
	t := theme.TokensOf()
	ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(192), s.Background(t.Muted.Alpha(.5)), s.BorderWidth(1), s.BorderColor(t.Border)).TrackScroll(scrollState(&p.terms)).Scrollbars(true).Style(s.BorderWidth(1, 0, 0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(16, 24), s.Gap(16)).Children(func() {
			for _, text := range cardTerms {
				ui.Text(tr(text)).Style(s.FontSize(14), s.LineHeight(1.625))
			}
		})
	})
}

type cardLoginWords struct{ title, description, signup, email, password, forgot, login, google string }

func (p *cardCompositionPreviewState) loginWords() cardLoginWords {
	if signalField(&p.recipe).Peek() == "rtl" {
		switch signalField(&p.language).Peek() {
		case "ar":
			return cardLoginWords{"تسجيل الدخول إلى حسابك", "أدخل بريدك الإلكتروني أدناه لتسجيل الدخول إلى حسابك", "إنشاء حساب", "البريد الإلكتروني", "كلمة المرور", "نسيت كلمة المرور؟", "تسجيل الدخول", "تسجيل الدخول باستخدام Google"}
		case "he":
			return cardLoginWords{"התחבר לחשבון שלך", "הזן את האימייל שלך למטה כדי להתחבר לחשבון שלך", "הירשם", "אימייל", "סיסמה", "שכחת את הסיסמה?", "התחבר", "התחבר עם Google"}
		}
	}
	return cardLoginWords{"Login to your account", "Enter your email below to login to your account", "Sign Up", "Email", "Password", "Forgot your password?", "Login", "Login with Google"}
}
func (p *cardCompositionPreviewState) loginSlots(d *cardLoginDraft, headerAction bool) display.CardSlots {
	w := p.loginWords()
	window := ui.Current()
	validation := signalField(&d.error)
	invalid := func() bool { return validation.Get() != "" }
	message := func() string { return messages.Format(window.Locale(), validation.Get(), nil) }
	slots := display.CardSlots{Title: w.title, Description: w.description}
	if headerAction {
		slots.Action = func() {
			control.Button(w.signup, control.ButtonProps{Variant: control.Link}).OnClick(func() {
				p.action.Set("Local sign-up preview")
			})
		}
	}
	slots.Content = func() {
		ui.Column().Key("login-fields").Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
			control.Field(control.FieldProps{Label: tr(w.email), Required: true, ErrorSource: message}, func() ui.Element {
				return control.Input(signalField(&d.email), control.InputProps{Placeholder: "m@example.com", Editor: &d.editors[0], InvalidSource: invalid, OnSubmit: func(string) { p.submitLogin(d) }})
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				var password, label ui.Element
				row := ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(8), s.Align(s.Center))
				row.Children(func() {
					label = control.Label(w.password)
					link := ui.Link(w.forgot, "").Style(s.FontSize(14), s.UnderlineOffset(4), s.TextColor(ui.Untrack(theme.TokensOf).Foreground))
					link.Style(s.Hover(s.Underline(true)), s.FocusVisible(s.Underline(true)))
					link.OnClick(func() {
						p.action.Set("Local password-recovery preview")
					})
				})
				password = control.Input(signalField(&d.password), control.InputProps{Label: tr(w.password), Password: true, Editor: &d.editors[1], OnSubmit: func(string) { p.submitLogin(d) }})
				password.LabelledBy(label)
			})
			if focused := p.focusedLogin; focused != nil && focused.draft == d {
				editor := d.editors[focused.field]
				editor.SetTextSelection(focused.start, focused.end).Focus()
				p.focusedLogin = nil
			}
			editors := d.editors
			ui.OnCleanup(func() {
				for i, editor := range editors {
					if d.editors[i] == editor {
						d.editors[i] = nil
					}
				}
			})
		})
	}
	slots.Footer = func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			control.Button(w.login, control.ButtonProps{}).Style(s.Width(s.Fill)).OnClick(func() {
				p.submitLogin(d)
			})
			control.Button(w.google, control.ButtonProps{Variant: control.Outline}).Style(s.Width(s.Fill)).OnClick(func() {
				p.action.Set("Local Google sign-in preview")
			})
			if !headerAction {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(4), s.Wrap(true)).Style(s.Padding(16, 0, 0)).Children(func() {
					ui.Text(tr("Don't have an account?")).Style(s.FontSize(14))
					control.Button(tr("Sign up"), control.ButtonProps{Variant: control.Link, Size: control.Small}).Style(s.Height(20), s.Padding(0)).OnClick(func() {
						p.action.Set("Local sign-up preview")
					})
				})
			}
		})
	}
	return slots
}
func (p *cardCompositionPreviewState) submitLogin(d *cardLoginDraft) {
	address, err := mail.ParseAddress(strings.TrimSpace(signalField(&d.email).Get()))
	if err != nil || address.Address != strings.TrimSpace(signalField(&d.email).Get()) || signalField(&d.password).Get() == "" {
		d.error.Set("Enter an email address and password to preview login.")
		d.submitted = false
		return
	}
	d.error.Set("")
	d.submitted = true
	p.action.Set("Local login preview: " + address.Address)
}

// Original bytes are downloaded from the exact URLs in the fixed examples.
// They are decoded once, with no runtime network request. The source map keeps
// URLs, response types, byte hashes and the photographer attribution.
//
//go:embed card-assets/landscape.jpg
var cardLandscapeBytes []byte

//go:embed card-assets/event.png
var cardEventBytes []byte

//go:embed card-assets/shadcn.jpg
var cardShadcnBytes []byte

//go:embed card-assets/maxleiter.png
var cardMaxleiterBytes []byte

//go:embed card-assets/evilrabbit.png
var cardEvilrabbitBytes []byte

func cardDecodeImage(data []byte) image.Image {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	return img
}
func cardDecodeBitmap(data []byte) *ui.Bitmap { return ui.NewBitmap(cardDecodeImage(data)) }

var cardLandscapeImage = cardDecodeImage(cardLandscapeBytes)
var cardEventImage = cardDecodeImage(cardEventBytes)
var cardEventLight = cardFilteredImage(cardEventImage, .6*.65, nil)
var cardEventDark = cardFilteredImage(cardEventImage, .4*.65, nil)
var cardMeetingImages = []*ui.Bitmap{cardDecodeBitmap(cardShadcnBytes), cardDecodeBitmap(cardMaxleiterBytes), cardDecodeBitmap(cardEvilrabbitBytes)}

func cardMeetingParticipants() []display.AvatarProps {
	return []display.AvatarProps{{Key: "shadcn", Label: "@shadcn", Fallback: "CN", Image: cardMeetingImages[0]}, {Key: "maxleiter", Label: "@maxleiter", Fallback: "LR", Image: cardMeetingImages[1]}, {Key: "evilrabbit", Label: "@evilrabbit", Fallback: "ER", Image: cardMeetingImages[2]}}
}

func (p *cardCompositionPreviewState) landscape() {
	tokens := theme.TokensReader()
	display.AspectRatio(16.0/9, func() {
		ui.Image(func() ui.ImageSource {
			primary := tokens().Primary
			if p.cover == nil || p.coverColor != primary {
				p.cover = cardFilteredImage(cardLandscapeImage, .6, &primary)
				p.coverColor = primary
			}
			return p.cover
		}).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).Role(ui.RoleImage).Label("Photo by mymind on Unsplash")
	})
}

// CSS grayscale + brightness are applied to the actual image pixels. The
// optional overlay implements 50% mix-blend-color using SetLum/ClipColor,
// preserving backdrop luminosity before opacity compositing. A parent's GPU
// filter would not reliably affect its image child on all native renderers.
func cardFilteredImage(source image.Image, brightness float64, overlay *s.Color) *ui.Bitmap {
	out := image.NewNRGBA(source.Bounds())
	for y := out.Rect.Min.Y; y < out.Rect.Max.Y; y++ {
		for x := out.Rect.Min.X; x < out.Rect.Max.X; x++ {
			pixel := color.NRGBAModel.Convert(source.At(x, y)).(color.NRGBA)
			lum := (.2126*float64(pixel.R) + .7152*float64(pixel.G) + .0722*float64(pixel.B)) / 255 * brightness
			rgb := [3]float64{lum, lum, lum}
			if overlay != nil {
				blend := cardSetLum([3]float64{float64(overlay.R) / 255, float64(overlay.G) / 255, float64(overlay.B) / 255}, lum)
				a := .5 * float64(overlay.A) / 255
				for i := range rgb {
					rgb[i] = rgb[i]*(1-a) + blend[i]*a
				}
			}
			out.SetNRGBA(x, y, color.NRGBA{R: cardByte(rgb[0]), G: cardByte(rgb[1]), B: cardByte(rgb[2]), A: pixel.A})
		}
	}
	return ui.NewBitmap(out)
}
func cardByte(v float64) uint8 { return uint8(math.Round(max(0, min(1, v)) * 255)) }
func cardSetLum(rgb [3]float64, lum float64) [3]float64 {
	d := lum - (.3*rgb[0] + .59*rgb[1] + .11*rgb[2])
	for i := range rgb {
		rgb[i] += d
	}
	lo, hi := min(rgb[0], rgb[1], rgb[2]), max(rgb[0], rgb[1], rgb[2])
	if lo < 0 {
		for i := range rgb {
			rgb[i] = lum + (rgb[i]-lum)*lum/(lum-lo)
		}
	}
	if hi > 1 {
		for i := range rgb {
			rgb[i] = lum + (rgb[i]-lum)*(1-lum)/(hi-lum)
		}
	}
	return rgb
}

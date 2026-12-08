package gallery

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Application values and public native state only. All content and callbacks
// are constructed by the current view; no Context or Element survives a frame.
type badgeCompositionPreviewState struct {
	sourceRecipePicker
	action      *ui.Signal[string]
	router      *ui.Router
	longScroll  *ui.ScrollState
	activations int
	lastVariant display.BadgeVariant
}

var badgeCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Demo"},
	{Value: "variants", Label: "Variants (docs)"},
	{Value: "icon", Label: "Verified and Bookmark"},
	{Value: "spinner", Label: "Deleting and Generating"},
	{Value: "link", Label: "Open Link"},
	{Value: "colors", Label: "Custom Colors (docs)"},
	{Value: "rtl", Label: "Translated Badges"},
	{Value: "create-variants", Label: "Create: Six Variants"},
	{Value: "create-icon-left", Label: "Create: Icon Left"},
	{Value: "create-icon-right", Label: "Create: Icon Right"},
	{Value: "create-spinner", Label: "Create: With Spinner"},
	{Value: "create-link", Label: "Create: asChild Links"},
	{Value: "create-long-text", Label: "Create: Long Text"},
	{Value: "create-colors", Label: "Create: Custom Colors"},
}

func (p *badgeCompositionPreviewState) view(h *desktop.Host, native bool) {
	if p.router == nil {
		// Keep the example's hash-only links on their native local route.
		p.router = ui.NewRouter("/badge-examples")
		p.router.Transition = ui.PageNone
	}
	action := signalField(&p.action)
	p.router.View(func(_ *ui.Route) {
		display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Badge compositions")}, display.CardSlots{
			Title: tr("Badge compositions"), Description: tr("Source variants, icons, loading cues and native links."),
			Content: func() {
				p.sourceRecipePicker.content(h, native, "source-badge", "Badge configuration", "Badge language", badgeCompositionRecipes, p.draw)
				label := func() string { return tr(action.Get()) }
				ui.Show(func() bool { return action.Get() != "" }, func() {
					ui.Text(label).Style(s.FontSize(13)).Role(ui.RoleStatus).Label(label)
				})
			},
		})
	})
}

type badgeSourceSpec struct {
	text                     string
	variant                  display.BadgeVariant
	icon, endIcon            *ui.SVG
	spinnerStart, spinnerEnd bool
	url, palette             string
	solid                    bool
}

var badgeSourceVariants = []struct {
	text    string
	variant display.BadgeVariant
}{
	{"Default", display.BadgeDefault}, {"Secondary", display.BadgeSecondary},
	{"Destructive", display.BadgeSoft}, {"Outline", display.BadgeOutline},
	{"Ghost", display.BadgeGhost}, {"Link", display.BadgeLink},
}

func badgeSourceWords(language string) [6]string {
	switch language {
	case "ar":
		return [6]string{"شارة", "ثانوي", "مدمر", "مخطط", "متحقق", "إشارة مرجعية"}
	case "he":
		return [6]string{"תג", "משני", "הרסני", "קווי מתאר", "מאומת", "סימנייה"}
	default:
		return [6]string{"Badge", "Secondary", "Destructive", "Outline", "Verified", "Bookmark"}
	}
}

func (p *badgeCompositionPreviewState) specs() []badgeSourceSpec {
	switch signalField(&p.recipe).Peek() {
	case "demo", "rtl":
		words := badgeSourceWords("en")
		if signalField(&p.recipe).Peek() == "rtl" {
			words = badgeSourceWords(signalField(&p.language).Get())
		}
		result := []badgeSourceSpec{
			{text: words[0]}, {text: words[1], variant: display.BadgeSecondary},
			{text: words[2], variant: display.BadgeSoft}, {text: words[3], variant: display.BadgeOutline},
		}
		if signalField(&p.recipe).Peek() == "rtl" {
			result = append(result, badgeSourceSpec{text: words[4], variant: display.BadgeSecondary, icon: outlined.Verified()}, badgeSourceSpec{text: words[5], variant: display.BadgeOutline, endIcon: outlined.Bookmark()})
		}
		return result
	case "icon":
		return []badgeSourceSpec{{text: "Verified", variant: display.BadgeSecondary, icon: outlined.Verified()}, {text: "Bookmark", variant: display.BadgeOutline, endIcon: outlined.Bookmark()}}
	case "spinner":
		return []badgeSourceSpec{{text: "Deleting", variant: display.BadgeSoft, spinnerStart: true}, {text: "Generating", variant: display.BadgeSecondary, spinnerEnd: true}}
	case "link":
		return []badgeSourceSpec{{text: "Open Link", url: "#link", endIcon: outlined.ArrowOutward()}}
	case "colors", "create-colors":
		result := []badgeSourceSpec{}
		if signalField(&p.recipe).Get() == "create-colors" {
			for i, name := range []string{"blue", "green", "sky", "purple"} {
				result = append(result, badgeSourceSpec{text: []string{"Blue", "Green", "Sky", "Purple"}[i], palette: name, solid: true})
			}
		}
		for i, name := range []string{"blue", "green", "sky", "purple", "red"} {
			result = append(result, badgeSourceSpec{text: []string{"Blue", "Green", "Sky", "Purple", "Red"}[i], palette: name})
		}
		return result
	case "create-link":
		result := []badgeSourceSpec{}
		for _, variant := range []display.BadgeVariant{display.BadgeDefault, display.BadgeSecondary, display.BadgeSoft, display.BadgeGhost} {
			result = append(result, badgeSourceSpec{text: "Link", variant: variant, url: "#", endIcon: outlined.ArrowOutward()})
		}
		return result
	case "create-long-text":
		return []badgeSourceSpec{{text: "A badge with a lot of text to see how it wraps", variant: display.BadgeSecondary}}
	default:
		result := []badgeSourceSpec{}
		for i, variant := range badgeSourceVariants {
			if signalField(&p.recipe).Get() == "variants" && i == 5 {
				break
			}
			spec := badgeSourceSpec{text: variant.text, variant: variant.variant}
			switch signalField(&p.recipe).Get() {
			case "create-icon-left":
				spec.icon = outlined.Verified()
			case "create-icon-right":
				spec.endIcon = outlined.ArrowForward()
			case "create-spinner":
				spec.spinnerStart = true
			}
			result = append(result, spec)
		}
		return result
	}
}

func badgeSourceColors(palette string, solid, dark bool) (s.Color, s.Color) {
	background, foreground := 50, 700
	if solid {
		background, foreground = 600, 50
	} else if dark {
		background, foreground = 950, 300
	}
	bg, _ := theme.Palette(palette, background)
	fg, _ := theme.Palette(palette, foreground)
	return bg, fg
}

func (p *badgeCompositionPreviewState) badge(spec badgeSourceSpec) {
	props := display.BadgeProps{Variant: spec.variant, Icon: spec.icon, EndIcon: spec.endIcon, URL: spec.url, Busy: spec.spinnerStart || spec.spinnerEnd}
	if spec.variant == display.BadgeSoft {
		// Fixed source recipes retain their original Destructive appearance.
		props.Color = &ui.Untrack(theme.TokensOf).Destructive
	}
	spinner := func() { display.Spinner(display.SpinnerProps{Size: 12, Decorative: true}) }
	if spec.spinnerStart {
		props.Leading = spinner
	}
	if spec.spinnerEnd {
		props.Trailing = spinner
	}
	if spec.url != "" {
		props.OnActivate = func() {
			p.action.Set("Local badge action: " + spec.text)
			p.activations++
			p.lastVariant = spec.variant
		}
	}
	b := display.BadgeWith(tr(spec.text), props)
	if spec.palette != "" {
		bg, fg := badgeSourceColors(spec.palette, spec.solid, theme.TokensOf().Dark)
		b.Style(s.Background(bg), s.TextColor(fg))
	}
}

func (p *badgeCompositionPreviewState) draw() {
	if signalField(&p.recipe).Peek() == "create-long-text" {
		// Source Badge is shrink-0/whitespace-nowrap. Keep that complete string
		// reachable in a narrow native parent rather than clipping its label.
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0), s.Height(28)).TrackScroll(scrollState(&p.longScroll)).Role(ui.RoleRegion).Label(tr("Long badge viewport")).Children(func() {
			p.badge(p.specs()[0])
		})
		return
	}
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(8))
	if signalField(&p.recipe).Peek() == "demo" || signalField(&p.recipe).Peek() == "rtl" {
		row.Style(s.Justify(s.Center))
	}
	row.Children(func() {
		for _, spec := range p.specs() {
			p.badge(spec)
		}
	})
}

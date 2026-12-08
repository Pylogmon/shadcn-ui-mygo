package gallery

import (
	"image"
	"image/color"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// These are application-owned values for the small source composition recipes.
// The existing plan, volume, avatar modes and loading preview remain separate.
type recipeCompositionState struct {
	ready      bool
	progress   *ui.Signal[float64]
	plan, size *ui.Signal[string]
	grayscale  *ui.Signal[bool]
}

func (p *recipeCompositionState) initialize() {
	if p.ready {
		return
	}
	p.ready = true
	p.progress = ui.NewSignal(50.0)
	p.plan = ui.NewSignal("plus")
	p.size = ui.NewSignal("medium")
	p.grayscale = ui.NewSignal(true)
}

func (s *State) recipeChoicesPreview() {

	p := &s.recipes
	p.initialize()
	columns(func() {
		display.Card(func() {
			s.cardHeader("Choose a workspace plan", "Select the whole card or use the arrow keys.")
			ui.RadioGroup(func() {
				for _, option := range []control.Option{{Value: "plus", Label: tr("Plus"), Description: tr("For individuals and small teams.")}, {Value: "pro", Label: tr("Pro"), Description: tr("For growing businesses.")}, {Value: "enterprise", Label: tr("Enterprise"), Description: tr("For large teams and enterprises.")}} {
					e := control.RadioWith(signalField(&p.plan), option.Value, tr(option.Label), control.RadioProps{Description: tr(option.Description), Content: func() {
						ui.Column().Style(style.Gap(4)).Children(func() {
							ui.Text(tr(option.Label)).Style(style.FontWeight(500))
							ui.Text(tr(option.Description)).Style(style.FontSize(12), style.TextColor(ui.Untrack(theme.TokensOf).MutedForeground))
						})
					}}).Key(option.Value)
					recipeRadioCard(e, func() bool { return p.plan.Get() == option.Value }).Style(style.Reverse(true), style.Justify(style.SpaceBetween))
				}
			}).Style(style.Width(style.Fill), style.MaxWidth(384), style.Gap(8)).Role(ui.RoleRadioGroup).Label(tr("Workspace plan cards")).FocusGroup(ui.Horizontal | ui.Vertical)
			label := tr("Selected plan: ")
			ui.Text(func() string { return label + recipePlanLabel(p.plan.Get()) }).Style(style.FontSize(12)).Role(ui.RoleStatus)
		})
	}, func() {
		display.Card(func() {
			s.cardHeader("Choose a size", "One radio group, arranged in two columns.")
			ui.RadioGroup(func() {
				for _, option := range []control.Option{{Value: "small", Label: tr("Small")}, {Value: "medium", Label: tr("Medium")}, {Value: "large", Label: tr("Large")}, {Value: "xlarge", Label: tr("X-Large")}} {
					e := control.RadioWith(signalField(&p.size), option.Value, tr(option.Label), control.RadioProps{}).Key(option.Value)
					recipeRadioCard(e, func() bool { return p.size.Get() == option.Value }).Style(style.Padding(14, 12))
				}
			}).Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.MaxWidth(384), style.Gap(8)).Role(ui.RoleRadioGroup).Label(tr("Preview size grid")).FocusGroup(ui.Horizontal | ui.Vertical)
			label := tr("Selected size: ")
			ui.Text(func() string { return label + recipeSizeLabel(p.size.Get()) }).Style(style.FontSize(12)).Role(ui.RoleStatus)
		})
	})
}
func recipeRadioCard(e ui.Element, selected func() bool) ui.Element {
	tokens := ui.Untrack(theme.TokensOf)
	e.Style(style.Width(style.Fill), style.AlignSelf(style.Stretch), style.Align(style.Center), style.Padding(16), style.Radius(tokens.RadiusLG()), style.BorderWidth(1), style.BorderColor(tokens.Border))
	return e.Style(style.When(selected, style.BorderColor(tokens.Primary), style.Background(tokens.Accent.Alpha(.35))),
		style.FocusVisible(style.BorderColor(tokens.Ring)))
}
func recipePlanLabel(value string) string {
	switch value {
	case "plus":
		return "Plus"
	case "pro":
		return "Pro"
	default:
		return "Enterprise"
	}
}
func recipeSizeLabel(value string) string {
	switch value {
	case "small":
		return "Small"
	case "medium":
		return "Medium"
	case "large":
		return "Large"
	default:
		return "X-Large"
	}
}

func (s *State) recipeProgressPreview() {
	p := &s.recipes
	p.initialize()
	display.Card(func() {
		s.cardHeader("Progress, with context", "A label and value remain visible beside the progress bar.")
		recipeLabeledProgress("Upload progress", func() float64 { return .56 })
		display.Separator(false)
		recipeLabeledProgress("Transfer progress", func() float64 { return p.progress.Get() / 100 })
		control.Slider(signalField(&p.progress), control.SliderProps{Min: 0, Max: 100, Step: 1, Label: tr("Adjust transfer progress")}).Style(style.MaxWidth(384))
	})
}
func recipeLabeledProgress(label string, value func() float64) {
	display.ProgressWith(value, display.ProgressProps{Label: tr(label)}, display.ProgressSlots{
		Label: display.ProgressLabel, Value: display.ProgressValue,
	}).Root.Style(style.MaxWidth(384))
}

// Avatar's image is intentionally private to that component, and Grayscale on
// its returned Box does not filter descendants. This recipe supplies a genuinely
// gray decoded image through the public ImageSource field instead. The local
// SVG is decoded at 2x its 80-DIP original; alpha survives image preprocessing.
var recipeGrayPortrait = recipeGrayImage(avatarPortrait)

func recipeGrayImage(source *ui.SVG) *ui.Bitmap {
	original := source.Image(160, 160, nil)
	gray := image.NewNRGBA(original.Bounds())
	for y := gray.Rect.Min.Y; y < gray.Rect.Max.Y; y++ {
		for x := gray.Rect.Min.X; x < gray.Rect.Max.X; x++ {
			pixel := color.NRGBAModel.Convert(original.At(x, y)).(color.NRGBA)
			luma := uint8((2126*uint32(pixel.R) + 7152*uint32(pixel.G) + 722*uint32(pixel.B) + 5000) / 10000)
			gray.SetNRGBA(x, y, color.NRGBA{R: luma, G: luma, B: luma, A: pixel.A})
		}
	}
	return ui.NewBitmap(gray)
}
func (s *State) recipeAvatarPreview() {
	p := &s.recipes
	p.initialize()
	display.Card(func() {
		s.cardHeader("Portrait color", "The same local portrait, in color or grayscale.")
		control.Switch(signalField(&p.grayscale), control.SwitchProps{Label: tr("Grayscale portrait"), Size: control.Small})
		ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
			ui.DynamicOn(p.grayscale.Get, func(gray bool) {
				var portrait ui.ImageSource = avatarPortrait
				caption := "Color portrait"
				if gray {
					portrait = recipeGrayPortrait
					caption = "Grayscale portrait"
				}
				display.Avatar(display.AvatarProps{Image: portrait, Fallback: "SD", Label: tr("Sofia Davis portrait"), Scale: display.AvatarLarge})
				ui.Text(tr(caption)).Style(style.FontSize(14))
			})
		})
	})
}

func (s *State) recipeSkeletonPreview() {
	display.Card(func() {
		s.cardHeader("Loading forms and tables", "Placeholders keep a familiar shape while content loads.")
		control.Switch(signalField(&s.loadingStatic), control.SwitchProps{Label: tr("Pause skeleton animations"), Size: control.Small})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(32), style.Align(style.Start)).Children(func() {
			ui.Column().Style(style.Width(320), style.MaxWidth(style.Percent(100)), style.Gap(16)).Children(func() {
				ui.Text(tr("Form")).Style(style.FontSize(14), style.FontWeight(500))
				skeletonForm(tr("Form loading preview"), s.loadingStatic.Get, 32, 32)
			})
			ui.Column().Style(style.Width(384), style.MaxWidth(style.Percent(100)), style.Gap(16)).Children(func() {
				ui.Text(tr("Table")).Style(style.FontSize(14), style.FontWeight(500))
				skeletonTable(tr("Table loading preview"), s.loadingStatic.Get, 5)
			})
		})
	})
}

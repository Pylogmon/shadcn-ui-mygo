package gallery

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/popupstyle"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Application drafts, open values and public handles only. Every child view
// receives its own current Context and builds its own native relationships.
type popupCompositionPreviewState struct {
	ready                                bool
	popoverRecipe, hoverRecipe, language *ui.Signal[string]
	alignmentDirection                   *ui.Signal[string]
	alignmentOffset                      *ui.Signal[float64]
	inWindowPlacement                    *ui.Signal[bool]
	viewMount, popoverMount, hoverMount  uint64
	dimensions                           [4]*ui.Signal[string]
	form, focusDimensions                [2]*ui.Signal[string]
	appliedDimensions                    *ui.Signal[[2]string]
	opens                                map[string]*ui.Signal[bool]
	popoverDialog, hoverDialog           *ui.Signal[bool]
	popoverReturn, hoverReturn           ui.Element
	initialHeight, resetDimensions       ui.Element
	popupError                           *ui.Signal[string]
}

var popupPopoverRecipes = []control.Option{
	{Value: "dimensions", Label: "Four dimensions"},
	{Value: "basic", Label: "Basic header"},
	{Value: "form", Label: "Dimensions form"},
	{Value: "focus", Label: "Custom focus"},
	{Value: "alignments", Label: "Three alignments"},
	{Value: "sides", Label: "Six sides"},
	{Value: "dialog", Label: "Popover in Dialog"},
	{Value: "rtl", Label: "Translated dimensions"},
}

var popupHoverRecipes = []control.Option{
	{Value: "profile", Label: "Next.js profile"},
	{Value: "sides", Label: "Four physical sides"},
	{Value: "logical", Label: "Six physical and logical sides"},
	{Value: "dialog", Label: "Hover card in Dialog"},
	{Value: "rtl", Label: "Translated product"},
	{Value: "controlled", Label: "Application-controlled preview"},
}

var popupSides = []string{"inline-start", "left", "top", "bottom", "right", "inline-end"}

func (p *popupCompositionPreviewState) initialize() {
	if p.ready {
		return
	}
	p.ready = true
	{
		next0, next1, next2 := "dimensions", "profile", "ar"
		signalField(&p.popoverRecipe).Set(next0)
		signalField(&p.hoverRecipe).Set(next1)
		signalField(&p.language).Set(next2)
	}
	signalField(&p.alignmentDirection).Set("ltr")
	p.dimensions = [4]*ui.Signal[string]{ui.NewSignal("100%"), ui.NewSignal("300px"), ui.NewSignal("25px"), ui.NewSignal("none")}
	p.form = [2]*ui.Signal[string]{ui.NewSignal("100%"), ui.NewSignal("25px")}
	p.focusDimensions = [2]*ui.Signal[string]{ui.NewSignal("100%"), ui.NewSignal("25px")}
	signalField(&p.appliedDimensions).Set([2]string{p.focusDimensions[0].Peek(), p.focusDimensions[1].Peek()})
	p.opens = map[string]*ui.Signal[bool]{}
}

func (p *popupCompositionPreviewState) open(key string) *ui.Signal[bool] {
	if v := p.opens[key]; v != nil {
		return v
	}
	v := false
	signal := ui.NewSignal(v)
	p.opens[key] = signal
	return signal
}

func (p *popupCompositionPreviewState) nativeKey(key string) string {
	mount := p.popoverMount
	if strings.HasPrefix(key, "source-hover:") {
		mount = p.hoverMount
	}
	return key + "-" + strconv.FormatUint(mount, 10)
}

func (p *popupCompositionPreviewState) choose(h *desktop.Host, native bool, key string, value *ui.Signal[string], props control.SelectProps) {
	if native {
		control.NativeSelect(value, props)
	} else if _, err := previewSelect(h, key, value, props); err != nil {
		signalField(&p.popupError).Set(err.Error())
	}
}

func (p *popupCompositionPreviewState) view(h *desktop.Host, native bool) (ui.Element, ui.Element) {
	p.initialize()
	p.viewMount++
	suffix := "-" + strconv.FormatUint(p.viewMount, 10)
	window := ui.Current()
	type recipeState struct {
		recipe, language, locale string
		inWindow                 bool
	}
	readRecipe := func(recipe *ui.Signal[string]) recipeState {
		state := recipeState{recipe: recipe.Get(), locale: window.Locale()}
		if state.recipe == "rtl" {
			state.language = p.language.Get()
		}
		return state
	}
	popover := display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Popover compositions")}, display.CardSlots{
		Title: tr("Popover compositions"), Description: tr("Independent editable windows, alignment and nested dialogs."),
		Content: func() {
			p.choose(h, native, "source-popover-config"+suffix, p.popoverRecipe, control.SelectProps{Label: tr("Popover configuration"), Options: localizedOptions(popupPopoverRecipes)})
			ui.Show(func() bool { return p.popoverRecipe.Get() == "rtl" || p.hoverRecipe.Get() == "rtl" }, func() {
				p.choose(h, native, "source-popup-language"+suffix, p.language, control.SelectProps{Label: tr("Popup language"), Options: localizedOptions(statusLanguages())})
			})
			ui.Show(func() bool {
				switch p.popoverRecipe.Get() {
				case "alignments", "sides", "rtl":
					return true
				}
				return false
			}, func() {
				control.Switch(signalField(&p.inWindowPlacement), control.SwitchProps{Label: tr("In-window popovers")})
			})
			ui.DynamicOn(func() recipeState {
				state := readRecipe(p.popoverRecipe)
				if state.recipe == "alignments" || state.recipe == "sides" || state.recipe == "rtl" {
					state.inWindow = signalField(&p.inWindowPlacement).Get()
				}
				return state
			}, func(recipeState) {
				p.popoverMount++
				signalField(&p.popoverDialog).Set(false)
				p.popoverExamples(h, native)
			})
		},
	})
	hover := display.CardWith(display.CardProps{Size: display.CardSmall, Label: tr("Hover card compositions")}, display.CardSlots{
		Title: tr("Hover card compositions"), Description: tr("Source profiles, delayed previews and directional placement."),
		Content: func() {
			p.choose(h, native, "source-hover-config"+suffix, p.hoverRecipe, control.SelectProps{Label: tr("Hover card configuration"), Options: localizedOptions(popupHoverRecipes)})
			ui.DynamicOn(func() recipeState { return readRecipe(p.hoverRecipe) }, func(recipeState) {
				p.hoverMount++
				signalField(&p.hoverDialog).Set(false)
				p.hoverExamples(h, native)
			})
			ui.Show(func() bool { return signalField(&p.popupError).Get() != "" }, func() {
				ui.Text(p.popupError).Style(mygostyle.FontSize(13), mygostyle.TextColor(theme.TokensOf().Destructive)).Role(ui.RoleAlert)
			})
		},
	})
	return popover, hover
}

func popupPlacement(side string, direction ui.Direction) mygo.Placement {
	switch side {
	case "inline-start":
		if direction == ui.RightToLeft {
			return mygo.PlacementRight
		}
		return mygo.PlacementLeft
	case "inline-end":
		if direction == ui.RightToLeft {
			return mygo.PlacementLeft
		}
		return mygo.PlacementRight
	case "left":
		return mygo.PlacementLeft
	case "right":
		return mygo.PlacementRight
	case "top":
		return mygo.PlacementTop
	case "start":
		if direction == ui.RightToLeft {
			return mygo.PlacementBottomEnd
		}
		return mygo.PlacementBottomStart
	case "end":
		if direction == ui.RightToLeft {
			return mygo.PlacementBottomStart
		}
		return mygo.PlacementBottomEnd
	default:
		return mygo.PlacementBottom
	}
}

func popupSideAlignment(side string) (desktop.PopupSide, desktop.PopupAlign) {
	switch desktop.PopupAlign(side) {
	case desktop.PopupAlignStart, desktop.PopupAlignCenter, desktop.PopupAlignEnd:
		return desktop.PopupBottom, desktop.PopupAlign(side)
	default:
		return desktop.PopupSide(side), desktop.PopupAlignCenter
	}
}

func popupSideLabel(side, language string) string {
	values := map[string][6]string{
		"ar": {"بداية السطر", "يسار", "أعلى", "أسفل", "يمين", "نهاية السطر"},
		"he": {"תחילת השורה", "שמאל", "למעלה", "למטה", "ימין", "סוף השורה"},
		"en": {"Inline Start", "Left", "Top", "Bottom", "Right", "Inline End"},
	}
	v, ok := values[language]
	if !ok {
		v = values["en"]
	}
	for i, s := range popupSides {
		if s == side {
			return v[i]
		}
	}
	return side
}

func popupWords(language string) (string, string) {
	switch language {
	case "ar":
		return "الأبعاد", "تعيين الأبعاد للطبقة."
	case "he":
		return "מימדים", "הגדר את המימדים לשכבה."
	default:
		return "Dimensions", "Set the dimensions for the layer."
	}
}

func popupHeader(native bool, title, description string, role ui.AccessRole, dimensions bool, content func()) {
	c := ui.Current()
	tokens := theme.TokensOf()
	gap := float32(16)
	if !native {
		gap = popupstyle.Of(tokens, popupstyle.Popover).Gap
	}
	group := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Role(role)
	group.Children(func() {
		var header ui.Element
		if native {
			header = ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(c.Theme().Space(1)))
		} else {
			header = desktop.PopoverHeader()
			if dimensions {
				header.Style(mygostyle.Gap(8))
			}
		}
		header.Children(func() {
			level := 2
			if dimensions {
				level = 4
			}
			title, description := tr(title), tr(description)
			var heading, detail ui.Element
			if native {
				heading = ui.Text(title).Style(mygostyle.FontSize(c.Theme().FontSize), mygostyle.FontWeight(500)).Role(ui.RoleHeading)
				detail = ui.Text(description).Style(mygostyle.FontSize(c.Theme().FontSize), mygostyle.TextColor(mygostyle.Palette.TextMuted))
			} else {
				heading, detail = desktop.PopoverTitle(title), desktop.PopoverDescription(description)
				if dimensions {
					heading.Style(mygostyle.LineHeight(1))
				}
			}
			group.LabelledBy(heading.Level(level)).DescribedBy(detail)
		})
		if content != nil {
			content()
		}
	})
}

func (p *popupCompositionPreviewState) popover(h *desktop.Host, native bool, key, label, kind, side, language string) {
	visible, size := label, control.DefaultSize
	if kind == "alignment" {
		size = control.Small
	}
	if kind == "basic" || kind == "form" || kind == "dialog" {
		visible = "Open Popover"
	}
	if kind == "dimensions" {
		visible = "Open popover"
	}
	anchor := control.Button(visible, control.ButtonProps{Label: tr(label), Variant: control.Outline, Size: size})
	width, height := 288, 160
	if kind == "dimensions" {
		width, height = 320, 300
	}
	if kind == "form" || kind == "focus" {
		width, height = 256, 240
	}
	if kind == "side" || kind == "alignment" {
		width, height = 160, 100
	}
	popupSide, align := popupSideAlignment(side)
	props := desktop.PopoverProps{Label: label + " popup", Side: popupSide, Align: align, Width: width, Height: height, FitContent: true, MaxHeight: 480, Gap: 4, ContentRole: ui.RoleNone}
	if kind == "alignment" {
		props.AlignOffset = float32(signalField(&p.alignmentOffset).Get())
	}
	if kind == "focus" {
		props.InitialFocus, props.ReturnFocus = &p.initialHeight, &p.resetDimensions
		props.OnOpenChangeComplete = func(open bool) {
			if !open && signalField(&p.popoverRecipe).Get() == "focus" {
				signalField(&p.appliedDimensions).Set([2]string{p.focusDimensions[0].Peek(), p.focusDimensions[1].Peek()})
			}
		}
	}
	drawContent := func(native bool) {
		if kind == "side" || kind == "alignment" {
			text := "Popover on " + strings.ReplaceAll(side, "-", " ")
			if kind == "alignment" {
				text = "Aligned to " + side
			}
			ui.Text(tr(text)).Style(mygostyle.FontSize(popupFont(native))).Role(ui.RoleDialog).Label(tr(text))
			return
		}
		title, description := popupWords(language)
		if kind == "dialog" {
			title, description = "Popover in Dialog", "This popover appears inside a dialog. Click the button to open it."
		}
		popupHeader(native, title, description, ui.RoleDialog, kind == "dimensions", func() {
			if kind == "dimensions" || kind == "form" || kind == "focus" {
				p.fields(native, kind)
			}
		})
	}
	if signalField(&p.inWindowPlacement).Get() && (kind == "alignment" || kind == "side" || kind == "translated") {
		placements := map[desktop.PopupSide]overlay.Placement{
			desktop.PopupTop: overlay.Top, desktop.PopupBottom: overlay.Bottom,
			desktop.PopupLeft: overlay.Left, desktop.PopupRight: overlay.Right,
			desktop.PopupInlineStart: overlay.InlineStart, desktop.PopupInlineEnd: overlay.InlineEnd,
		}
		alignments := map[desktop.PopupAlign]overlay.PopoverAlign{
			desktop.PopupAlignStart: overlay.PopoverAlignStart, desktop.PopupAlignCenter: overlay.PopoverAlignCenter,
			desktop.PopupAlignEnd: overlay.PopoverAlignEnd,
		}
		overlay.InWindowPopover(anchor, p.open(key), overlay.PopoverProps{
			Placement: placements[popupSide], Align: alignments[align], Width: float32(width), AlignOffset: props.AlignOffset,
			ConfigurePanel: func(panel ui.Element) { panel.Label(tr("Placement preview")) },
		}, func() { drawContent(false) })
		return
	}
	if h == nil {
		anchor.OnClick(func() { signalField(&p.popupError).Set("Opening this popover requires a parent-bound Host.") })
		p.open(key).Set(false)
		return
	}
	draw := desktop.Popover
	if native {
		draw = desktop.NativePopover
	}
	err := draw(h, p.nativeKey(key), anchor, p.open(key), props, func() { drawContent(native) })
	if err != nil {
		signalField(&p.popupError).Set(err.Error())
	}
}

func popupFont(native bool) float32 {
	c := ui.Current()
	if native {
		return c.Theme().FontSize
	}
	style := popupstyle.Of(theme.TokensOf(), popupstyle.Popover)
	return theme.ControlFontSize(style.Font, 0)
}

func (p *popupCompositionPreviewState) fields(native bool, kind string) {
	labels := []string{"Width", "Max. width", "Height", "Max. height"}
	values := p.dimensions[:]
	if kind != "dimensions" {
		dimensions := &p.form
		if kind == "focus" {
			dimensions = &p.focusDimensions
		}
		labels, values = []string{"Width", "Height"}, dimensions[:]
	}
	gap := float32(8)
	if kind != "dimensions" {
		gap = 16
	}
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
		for i, name := range labels {
			row := ui.Row().Key(name).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(12), mygostyle.Align(mygostyle.Center))
			if kind == "dimensions" {
				row.Style(mygostyle.Columns(mygostyle.Repeat(3, mygostyle.Fr(1))), mygostyle.Gap(16))
			}
			row.Children(func() {
				caption := ui.Text(name).Style(mygostyle.FontSize(popupFont(native)), mygostyle.FontWeight(500), mygostyle.MinWidth(0))
				if kind == "form" {
					caption.Style(mygostyle.Width(mygostyle.Percent(50)), mygostyle.NoShrink(true))
				}
				var input ui.Element
				if native {
					input = ui.TextInput(values[i]).Element.Label(name)
				} else {
					input = control.Input(values[i], control.InputProps{Label: tr(name)})
				}
				input.LabelledBy(caption).Style(mygostyle.MinWidth(0))
				if kind == "focus" && i == 1 {
					input.Ref(&p.initialHeight)
				}
				if kind == "dimensions" {
					input.Style(mygostyle.ColumnSpan(2), mygostyle.Width(mygostyle.Fill))
					if !native {
						input.Style(mygostyle.Height(32))
					}
				} else {
					input.Style(mygostyle.Basis(0), mygostyle.Grow(1))
				}
			})
		}
	})
}

func (p *popupCompositionPreviewState) popoverExamples(h *desktop.Host, native bool) {
	switch signalField(&p.popoverRecipe).Get() {
	case "dimensions", "basic", "form":
		label := "Open dimensions popover"
		if signalField(&p.popoverRecipe).Get() == "basic" {
			label = "Open basic popover"
		}
		if signalField(&p.popoverRecipe).Get() == "form" {
			label = "Open dimensions form"
		}
		align := "start"
		if signalField(&p.popoverRecipe).Get() == "dimensions" {
			align = "center"
		}
		p.popover(h, native, "source-popover:"+signalField(&p.popoverRecipe).Get(), label, signalField(&p.popoverRecipe).Get(), align, "en")
	case "focus":
		window := ui.Current()
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(8)).Children(func() {
			p.popover(h, native, "source-popover:focus", tr("Edit preview dimensions"), "focus", "start", "en")
			control.Button(tr("Reset preview dimensions"), control.ButtonProps{Variant: control.Outline}).Ref(&p.resetDimensions).OnClick(func() {
				p.focusDimensions[0].Set("100%")
				p.focusDimensions[1].Set("25px")
				signalField(&p.appliedDimensions).Set([2]string{p.focusDimensions[0].Peek(), p.focusDimensions[1].Peek()})
			})
		})
		ui.Text(func() string {
			value := p.appliedDimensions.Get()
			return fmt.Sprintf(messages.Format(window.Locale(), "Applied dimensions %s × %s", nil), value[0], value[1])
		}).
			Role(ui.RoleStatus).Style(mygostyle.TextColor(theme.TokensOf().MutedForeground))
	case "alignments":
		p.choose(h, native, p.nativeKey("source-popover-alignment-direction"), signalField(&p.alignmentDirection), control.SelectProps{
			Label: tr("Popover alignment direction"), Options: localizedOptions([]control.Option{{Value: "ltr", Label: "Left to right"}, {Value: "rtl", Label: "Right to left"}}),
		})
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12), mygostyle.Align(mygostyle.Center)).Children(func() {
			label := tr("Alignment offset")
			ui.Text(label).Style(mygostyle.FontSize(14)).AccessHidden(true)
			control.Slider(signalField(&p.alignmentOffset), control.SliderProps{Label: label, Min: -24, Max: 24, Step: 4}).Style(mygostyle.Shrink(1), mygostyle.MinWidth(48), mygostyle.MaxWidth(180))
		})
		type alignmentState struct {
			direction string
			offset    float64
		}
		ui.DynamicOn(func() alignmentState {
			return alignmentState{p.alignmentDirection.Get(), p.alignmentOffset.Get()}
		}, func(state alignmentState) {
			p.popoverMount++
			direction := ui.LeftToRight
			if state.direction == "rtl" {
				direction = ui.RightToLeft
			}
			ui.Row().Direction(direction).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(24)).Children(func() {
				for _, align := range []string{"start", "center", "end"} {
					p.popover(h, native, "source-popover:"+align, strings.ToUpper(align[:1])+align[1:], "alignment", align, "en")
				}
			})
		})
	case "sides", "rtl":
		build := func() {
			groups := [][]string{popupSides[:3], popupSides[3:]}
			gap := float32(8)
			if signalField(&p.popoverRecipe).Get() == "rtl" {
				groups = [][]string{{"left", "top", "bottom", "right"}, {"inline-start", "inline-end"}}
				gap = 16
			}
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Children(func() {
				for _, sides := range groups {
					row := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(8))
					if signalField(&p.popoverRecipe).Get() == "rtl" {
						row.Style(mygostyle.Justify(mygostyle.Center))
					}
					row.Children(func() {
						for _, side := range sides {
							kind, language := "side", "en"
							if signalField(&p.popoverRecipe).Get() == "rtl" {
								kind, language = "translated", signalField(&p.language).Get()
							}
							p.popover(h, native, "source-popover:"+side, popupSideLabel(side, language), kind, side, language)
						}
					})
				}
			})
		}
		if signalField(&p.popoverRecipe).Get() == "rtl" {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill)).Direction(childDirection(signalField(&p.language).Get())).Children(build)
		} else {
			build()
		}
	case "dialog":
		anchor := control.Button(tr("Open Dialog"), control.ButtonProps{Label: tr("Open popover dialog"), Variant: control.Outline}).Ref(&p.popoverReturn)
		anchor.OnClick(func() {
			signalField(&p.popoverDialog).Set(true)
		})
		overlay.Dialog(signalField(&p.popoverDialog), overlay.DialogProps{Title: tr("Popover Example"), Description: tr("Click the button below to see the popover."), ReturnFocus: &p.popoverReturn}, func() {
			p.popover(h, native, "source-popover:dialog", "Open popover in dialog", "dialog", "start", "en")
		})
	}
}

func (p *popupCompositionPreviewState) hover(h *desktop.Host, native bool, key, label, kind, side, language string) {
	variant := control.Outline
	if kind == "profile" {
		variant = control.Link
	}
	anchor := control.Button(tr(label), control.ButtonProps{Variant: variant})
	delay := 100 * time.Millisecond
	if kind == "profile" || kind == "product" {
		delay = 10 * time.Millisecond
	}
	description := "This hover card appears on the " + strings.ReplaceAll(side, "-", " ") + " side of the trigger."
	if kind == "profile" {
		description = "The React Framework – created and maintained by @vercel. Joined December 2021"
	}
	if kind == "dialog" {
		description = "This hover card appears inside a dialog. Hover over the button to see it."
	}
	if kind == "product" {
		description = popupProductName(language) + " " + popupProductPrice(language)
	}
	if kind == "controlled" {
		description = "Open this preview from the application or by hovering."
	}
	popupSide, align := popupSideAlignment(side)
	props := desktop.HoverCardProps{Label: tr("Source hover card"), Description: tr(description), Side: popupSide, Align: align, Height: 180, MaxHeight: 480, Gap: 4, OpenDelay: delay, CloseDelay: 100 * time.Millisecond}
	if native {
		props.Width = 256
	}
	if kind == "controlled" {
		props.Open = p.open(key)
	}
	draw := desktop.HoverCard
	if native {
		draw = desktop.NativeHoverCard
	}
	err := draw(h, p.nativeKey(key), anchor, props, func() {
		font := popupFont(native)
		muted := theme.TokensOf().MutedForeground
		if native {
			muted = mygostyle.Palette.TextMuted
		}
		if kind == "profile" {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(2)).Role(ui.RoleGroup).Label(tr("Next.js profile")).Children(func() {
				ui.Text("@nextjs").Style(mygostyle.FontSize(font), mygostyle.FontWeight(600))
				ui.Text(tr("The React Framework – created and maintained by @vercel.")).Style(mygostyle.FontSize(font))
				ui.Text(tr("Joined December 2021")).Style(mygostyle.FontSize(12), mygostyle.TextColor(muted), mygostyle.Margin(4, 0, 0, 0))
			})
		} else if kind == "product" {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(4)).Role(ui.RoleGroup).Label(tr(description)).Children(func() {
				ui.Text(popupProductName(language)).Style(mygostyle.FontSize(font), mygostyle.FontWeight(600))
				ui.Text(popupProductPrice(language)).Style(mygostyle.FontSize(font), mygostyle.TextColor(muted))
			})
		} else {
			gap := float32(8)
			if kind == "docs-side" {
				gap = 4
			}
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(gap)).Role(ui.RoleGroup).Label(tr("Hover Card")).Children(func() {
				ui.Text(tr("Hover Card")).Style(mygostyle.FontSize(font), mygostyle.FontWeight(500))
				ui.Text(tr(description)).Style(mygostyle.FontSize(font))
			})
		}
	})
	if err != nil {
		signalField(&p.popupError).Set(err.Error())
	}
}

func popupProductName(language string) string {
	switch language {
	case "ar":
		return "سماعات لاسلكية"
	case "he":
		return "אוזניות אלחוטיות"
	default:
		return "Wireless Headphones"
	}
}
func popupProductPrice(language string) string {
	switch language {
	case "ar":
		return "٩٩.٩٩ $"
	case "he":
		return "99.99 $"
	default:
		return "$99.99"
	}
}

func (p *popupCompositionPreviewState) hoverExamples(h *desktop.Host, native bool) {
	switch signalField(&p.hoverRecipe).Get() {
	case "profile":
		p.hover(h, native, "source-hover:profile", "Hover Here", "profile", "bottom", "en")
	case "controlled":
		key := "source-hover:controlled"
		open := p.open(key)
		window := ui.Current()
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(8)).Children(func() {
			button := ui.ButtonBase()
			control.StyleButtonSurface(button, button, control.ButtonProps{Variant: control.Outline})
			label := func() string {
				key := "Show preview"
				if open.Get() {
					key = "Hide preview"
				}
				return messages.Format(window.Locale(), key, nil)
			}
			button.Children(func() { ui.Text(label) }).Label(label).OnClick(func() {
				open.Update(func(value bool) bool { return !value })
			})
			p.hover(h, native, key, "Preview target", "controlled", "bottom", "en")
		})
	case "sides", "logical", "rtl":
		build := func() {
			groups := [][]string{popupSides}
			if signalField(&p.hoverRecipe).Get() == "sides" {
				groups = [][]string{{"left", "top", "bottom", "right"}}
			}
			if signalField(&p.hoverRecipe).Get() == "rtl" {
				groups = [][]string{{"left", "top", "bottom", "right"}, {"inline-start", "inline-end"}}
			}
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Gap(16)).Children(func() {
				for _, sides := range groups {
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.Wrap(true), mygostyle.Gap(8), mygostyle.Justify(mygostyle.Center)).Children(func() {
						for _, side := range sides {
							kind, language := "side", "en"
							if signalField(&p.hoverRecipe).Get() == "sides" {
								kind = "docs-side"
							}
							if signalField(&p.hoverRecipe).Get() == "rtl" {
								kind, language = "product", signalField(&p.language).Get()
							}
							p.hover(h, native, "source-hover:"+side, popupSideLabel(side, language), kind, side, language)
						}
					})
				}
			})
		}
		if signalField(&p.hoverRecipe).Get() == "rtl" {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill)).Direction(childDirection(signalField(&p.language).Get())).Children(build)
		} else {
			build()
		}
	case "dialog":
		anchor := control.Button(tr("Open Dialog"), control.ButtonProps{Label: tr("Open hover card dialog"), Variant: control.Outline}).Ref(&p.hoverReturn)
		anchor.OnClick(func() {
			signalField(&p.hoverDialog).Set(true)
		})
		overlay.Dialog(signalField(&p.hoverDialog), overlay.DialogProps{Title: tr("Hover Card Example"), Description: tr("Hover over the button below to see the hover card."), ReturnFocus: &p.hoverReturn}, func() {
			p.hover(h, native, "source-hover:dialog", "Hover me", "dialog", "bottom", "en")
		})
	}
}

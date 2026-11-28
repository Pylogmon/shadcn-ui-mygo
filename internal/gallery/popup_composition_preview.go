package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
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
	ready, native                            bool
	popoverRecipe, hoverRecipe, language     string
	alignmentDirection                       string
	alignmentOffset                          float64
	inWindowPlacement, lastInWindowPlacement bool
	lastPopover, lastHover, lastLanguage     string
	dimensions                               [4]string
	form, focusDimensions, appliedDimensions [2]string
	opens                                    map[string]*bool
	popoverDialog, hoverDialog               bool
	popoverReturn, hoverReturn               ui.Handle
	initialHeight, resetDimensions           ui.Handle
	popupError                               string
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

func (p *popupCompositionPreviewState) initialize(native bool) {
	if p.ready {
		return
	}
	p.ready, p.native = true, native
	p.popoverRecipe, p.hoverRecipe, p.language = "dimensions", "profile", "ar"
	p.alignmentDirection = "ltr"
	p.lastPopover, p.lastHover, p.lastLanguage = p.popoverRecipe, p.hoverRecipe, p.language
	p.dimensions = [4]string{"100%", "300px", "25px", "none"}
	p.form = [2]string{"100%", "25px"}
	p.focusDimensions = p.form
	p.appliedDimensions = p.focusDimensions
	p.opens = map[string]*bool{}
}

func (p *popupCompositionPreviewState) open(key string) *bool {
	if v := p.opens[key]; v != nil {
		return v
	}
	v := false
	p.opens[key] = &v
	return &v
}

func (p *popupCompositionPreviewState) close(h *desktop.Host, prefix string) {
	for key, value := range p.opens {
		if strings.HasPrefix(key, prefix) {
			*value = false
		}
	}
	if h != nil {
		for _, suffix := range []string{"dimensions", "basic", "form", "focus", "dialog", "profile", "left", "top", "bottom", "right", "inline-start", "inline-end", "start", "center", "end", "controlled"} {
			h.Close(prefix + suffix)
		}
	}
}

func (p *popupCompositionPreviewState) sync(h *desktop.Host, native bool) {
	popoverChanged := p.lastPopover != p.popoverRecipe || p.lastInWindowPlacement != p.inWindowPlacement
	if p.native != native || popoverChanged || p.lastHover != p.hoverRecipe || p.lastLanguage != p.language {
		p.popupError = ""
	}
	if p.native != native || popoverChanged || p.lastLanguage != p.language {
		p.close(h, "source-popover:")
		p.popoverDialog = false
	}
	if p.native != native || p.lastHover != p.hoverRecipe || p.lastLanguage != p.language {
		p.close(h, "source-hover:")
		p.hoverDialog = false
	}
	if p.native != native && h != nil {
		h.Close("source-popover-config")
		h.Close("source-hover-config")
		h.Close("source-popup-language")
		h.Close("source-popover-alignment-direction")
	}
	p.native, p.lastPopover, p.lastHover, p.lastLanguage = native, p.popoverRecipe, p.hoverRecipe, p.language
	p.lastInWindowPlacement = p.inWindowPlacement
}

func (p *popupCompositionPreviewState) choose(c *ui.Context, h *desktop.Host, native bool, key string, value *string, props control.SelectProps) {
	if native {
		control.NativeSelect(c, value, props)
	} else if _, err := desktop.Select(c, h, key, value, props); err != nil {
		p.popupError = err.Error()
	}
}

func (p *popupCompositionPreviewState) view(c *ui.Context, h *desktop.Host, native bool) (ui.Element, ui.Element) {
	p.initialize(native)
	p.sync(h, native)
	popover := display.CardWith(c, display.CardProps{Size: display.CardSmall, Label: tr(c, "Popover compositions")}, display.CardSlots{
		Title: tr(c, "Popover compositions"), Description: tr(c, "Independent editable windows, alignment and nested dialogs."),
		Content: func(child *ui.Context) {
			p.choose(child, h, native, "source-popover-config", &p.popoverRecipe, control.SelectProps{Label: tr(child, "Popover configuration"), Options: localizedOptions(child, popupPopoverRecipes)})
			if p.popoverRecipe == "rtl" || p.hoverRecipe == "rtl" {
				p.choose(child, h, native, "source-popup-language", &p.language, control.SelectProps{Label: tr(child, "Popup language"), Options: localizedOptions(child, statusLanguages())})
			}
			p.sync(h, native)
			p.popoverExamples(child, h, native)
		},
	})
	hover := display.CardWith(c, display.CardProps{Size: display.CardSmall, Label: tr(c, "Hover card compositions")}, display.CardSlots{
		Title: tr(c, "Hover card compositions"), Description: tr(c, "Source profiles, delayed previews and directional placement."),
		Content: func(child *ui.Context) {
			p.choose(child, h, native, "source-hover-config", &p.hoverRecipe, control.SelectProps{Label: tr(child, "Hover card configuration"), Options: localizedOptions(child, popupHoverRecipes)})
			p.sync(h, native)
			p.hoverExamples(child, h, native)
			if p.popupError != "" {
				ui.Text(child, p.popupError).FontSize(13).TextColor(theme.TokensOf(child).Destructive).Role(ui.RoleAlert)
			}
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

func popupHeader(c *ui.Context, native bool, title, description string, role ui.Role, dimensions bool, content func(*ui.Context)) {
	tokens := theme.TokensOf(c)
	gap := float32(16)
	if !native {
		gap = popupstyle.Of(tokens, popupstyle.Popover).Gap
	}
	group := ui.Column(c).FillWidth().MinWidth(0).Gap(gap).Role(role)
	group.Children(func() {
		var header ui.Element
		if native {
			header = ui.Column(c).FillWidth().MinWidth(0).Gap(c.Theme().Space(1))
		} else {
			header = desktop.PopoverHeader(c)
			if dimensions {
				header.Gap(8)
			}
		}
		header.Children(func() {
			level := 2
			if dimensions {
				level = 4
			}
			title, description := tr(c, title), tr(c, description)
			var heading, detail ui.Element
			if native {
				heading = ui.Text(c, title).FontSize(c.Theme().FontSize).FontWeight(500).Role(ui.RoleHeading)
				detail = ui.Text(c, description).FontSize(c.Theme().FontSize).TextColor(c.Theme().TextMuted)
			} else {
				heading, detail = desktop.PopoverTitle(c, title), desktop.PopoverDescription(c, description)
				if dimensions {
					heading.LineHeight(1)
				}
			}
			group.LabelledBy(heading.Level(level)).DescribedBy(detail)
		})
		if content != nil {
			content(c)
		}
	})
}

func (p *popupCompositionPreviewState) popover(c *ui.Context, h *desktop.Host, native bool, key, label, kind, side, language string) {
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
	anchor := control.Button(c, visible, control.ButtonProps{Label: tr(c, label), Variant: control.Outline, Size: size})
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
		props.AlignOffset = float32(p.alignmentOffset)
	}
	if kind == "focus" {
		props.InitialFocus, props.ReturnFocus = &p.initialHeight, &p.resetDimensions
		props.OnOpenChangeComplete = func(open bool) {
			if !open && p.popoverRecipe == "focus" {
				p.appliedDimensions = p.focusDimensions
			}
		}
	}
	drawContent := func(child *ui.Context, native bool) {
		if kind == "side" || kind == "alignment" {
			text := "Popover on " + strings.ReplaceAll(side, "-", " ")
			if kind == "alignment" {
				text = "Aligned to " + side
			}
			ui.Text(child, tr(child, text)).FontSize(popupFont(child, native)).Role(ui.RoleDialog).Label(tr(child, text))
			return
		}
		title, description := popupWords(language)
		if kind == "dialog" {
			title, description = "Popover in Dialog", "This popover appears inside a dialog. Click the button to open it."
		}
		popupHeader(child, native, title, description, ui.RoleDialog, kind == "dimensions", func(current *ui.Context) {
			if kind == "dimensions" || kind == "form" || kind == "focus" {
				p.fields(current, native, kind)
			}
		})
	}
	if p.inWindowPlacement && (kind == "alignment" || kind == "side" || kind == "translated") {
		placements := map[desktop.PopupSide]overlay.Placement{
			desktop.PopupTop: overlay.Top, desktop.PopupBottom: overlay.Bottom,
			desktop.PopupLeft: overlay.Left, desktop.PopupRight: overlay.Right,
			desktop.PopupInlineStart: overlay.InlineStart, desktop.PopupInlineEnd: overlay.InlineEnd,
		}
		alignments := map[desktop.PopupAlign]overlay.PopoverAlign{
			desktop.PopupAlignStart: overlay.PopoverAlignStart, desktop.PopupAlignCenter: overlay.PopoverAlignCenter,
			desktop.PopupAlignEnd: overlay.PopoverAlignEnd,
		}
		overlay.InWindowPopover(c, anchor, p.open(key), overlay.PopoverProps{
			Placement: placements[popupSide], Align: alignments[align], Width: float32(width), AlignOffset: props.AlignOffset,
		}, func() { drawContent(c, false) }).Label(tr(c, "Placement preview"))
		return
	}
	if h == nil {
		if anchor.Clicked() || *p.open(key) {
			p.popupError = "Opening this popover requires a parent-bound Host."
		}
		*p.open(key) = false
		return
	}
	draw := desktop.Popover
	if native {
		draw = desktop.NativePopover
	}
	err := draw(c, h, key, anchor, p.open(key), props, func(child *ui.Context) { drawContent(child, native) })
	if err != nil {
		p.popupError = err.Error()
	}
}

func popupFont(c *ui.Context, native bool) float32 {
	if native {
		return c.Theme().FontSize
	}
	style := popupstyle.Of(theme.TokensOf(c), popupstyle.Popover)
	return theme.ControlFontSize(c, style.Font, 0)
}

func (p *popupCompositionPreviewState) fields(c *ui.Context, native bool, kind string) {
	labels := []string{"Width", "Max. width", "Height", "Max. height"}
	values := []*string{&p.dimensions[0], &p.dimensions[1], &p.dimensions[2], &p.dimensions[3]}
	if kind != "dimensions" {
		dimensions := &p.form
		if kind == "focus" {
			dimensions = &p.focusDimensions
		}
		labels, values = []string{"Width", "Height"}, []*string{&dimensions[0], &dimensions[1]}
	}
	gap := float32(8)
	if kind != "dimensions" {
		gap = 16
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(gap).Children(func() {
		for i, name := range labels {
			row := ui.Row(c.Key(name)).FillWidth().MinWidth(0).Gap(12).AlignItems(ui.Center)
			if kind == "dimensions" {
				row.Grid().Columns(3).Gap(16)
			}
			row.Children(func() {
				caption := ui.Text(c, name).FontSize(popupFont(c, native)).FontWeight(500).MinWidth(0)
				if kind == "form" {
					caption.WidthPercent(50).Shrink(0)
				}
				var input ui.Element
				if native {
					input = ui.TextInput(c, values[i]).Label(name)
				} else {
					input = control.Input(c, values[i], control.InputProps{Label: tr(c, name)})
				}
				input.LabelledBy(caption).MinWidth(0)
				if kind == "focus" && i == 1 {
					input.Bind(&p.initialHeight)
				}
				if kind == "dimensions" {
					input.ColumnSpan(2).FillWidth()
					if !native {
						input.Height(32)
					}
				} else {
					input.Basis(0).Grow(1)
				}
			})
		}
	})
}

func (p *popupCompositionPreviewState) popoverExamples(c *ui.Context, h *desktop.Host, native bool) {
	switch p.popoverRecipe {
	case "alignments", "sides", "rtl":
		control.Switch(c, &p.inWindowPlacement, control.SwitchProps{Label: tr(c, "In-window popovers")})
	}
	switch p.popoverRecipe {
	case "dimensions", "basic", "form":
		label := "Open dimensions popover"
		if p.popoverRecipe == "basic" {
			label = "Open basic popover"
		}
		if p.popoverRecipe == "form" {
			label = "Open dimensions form"
		}
		align := "start"
		if p.popoverRecipe == "dimensions" {
			align = "center"
		}
		p.popover(c, h, native, "source-popover:"+p.popoverRecipe, label, p.popoverRecipe, align, "en")
	case "focus":
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			p.popover(c, h, native, "source-popover:focus", tr(c, "Edit preview dimensions"), "focus", "start", "en")
			if control.Button(c, tr(c, "Reset preview dimensions"), control.ButtonProps{Variant: control.Outline}).Bind(&p.resetDimensions).Clicked() {
				p.focusDimensions = [2]string{"100%", "25px"}
				p.appliedDimensions = p.focusDimensions
			}
		})
		ui.Text(c, fmt.Sprintf(tr(c, "Applied dimensions %s × %s"), p.appliedDimensions[0], p.appliedDimensions[1])).
			Role(ui.RoleStatus).TextColor(theme.TokensOf(c).MutedForeground)
	case "alignments":
		p.choose(c, h, native, "source-popover-alignment-direction", &p.alignmentDirection, control.SelectProps{
			Label: tr(c, "Popover alignment direction"), Options: localizedOptions(c, []control.Option{{Value: "ltr", Label: "Left to right"}, {Value: "rtl", Label: "Right to left"}}),
		})
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			label := tr(c, "Alignment offset")
			ui.Text(c, label).FontSize(14).AccessHidden(true)
			control.Slider(c, &p.alignmentOffset, control.SliderProps{Label: label, Min: -24, Max: 24, Step: 4}).Shrink(1).MinWidth(48).MaxWidth(180)
		})
		direction := ui.LeftToRight
		if p.alignmentDirection == "rtl" {
			direction = ui.RightToLeft
		}
		ui.Row(c).Direction(direction).FillWidth().MinWidth(0).Wrap().Gap(24).Children(func() {
			for _, align := range []string{"start", "center", "end"} {
				p.popover(c, h, native, "source-popover:"+align, strings.ToUpper(align[:1])+align[1:], "alignment", align, "en")
			}
		})
	case "sides", "rtl":
		build := func() {
			groups := [][]string{popupSides[:3], popupSides[3:]}
			gap := float32(8)
			if p.popoverRecipe == "rtl" {
				groups = [][]string{{"left", "top", "bottom", "right"}, {"inline-start", "inline-end"}}
				gap = 16
			}
			ui.Column(c).FillWidth().MinWidth(0).Gap(gap).Children(func() {
				for _, sides := range groups {
					row := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8)
					if p.popoverRecipe == "rtl" {
						row.Justify(ui.Center)
					}
					row.Children(func() {
						for _, side := range sides {
							kind, language := "side", "en"
							if p.popoverRecipe == "rtl" {
								kind, language = "translated", p.language
							}
							p.popover(c, h, native, "source-popover:"+side, popupSideLabel(side, language), kind, side, language)
						}
					})
				}
			})
		}
		if p.popoverRecipe == "rtl" {
			ui.Column(c).FillWidth().Direction(childDirection(p.language)).Children(build)
		} else {
			build()
		}
	case "dialog":
		anchor := control.Button(c, tr(c, "Open Dialog"), control.ButtonProps{Label: tr(c, "Open popover dialog"), Variant: control.Outline}).Bind(&p.popoverReturn)
		if anchor.Clicked() {
			p.popoverDialog = true
		}
		overlay.Dialog(c, &p.popoverDialog, overlay.DialogProps{Title: tr(c, "Popover Example"), Description: tr(c, "Click the button below to see the popover."), ReturnFocus: &p.popoverReturn}, func() {
			p.popover(c, h, native, "source-popover:dialog", "Open popover in dialog", "dialog", "start", "en")
		})
	}
}

func (p *popupCompositionPreviewState) hover(c *ui.Context, h *desktop.Host, native bool, key, label, kind, side, language string) {
	variant := control.Outline
	if kind == "profile" {
		variant = control.Link
	}
	anchor := control.Button(c, tr(c, label), control.ButtonProps{Variant: variant})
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
	props := desktop.HoverCardProps{Label: tr(c, "Source hover card"), Description: tr(c, description), Side: popupSide, Align: align, Height: 180, MaxHeight: 480, Gap: 4, OpenDelay: delay, CloseDelay: 100 * time.Millisecond}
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
	err := draw(c, h, key, anchor, props, func(child *ui.Context) {
		font := popupFont(child, native)
		muted := theme.TokensOf(child).MutedForeground
		if native {
			muted = child.Theme().TextMuted
		}
		if kind == "profile" {
			ui.Column(child).FillWidth().MinWidth(0).Gap(2).Role(ui.RoleGroup).Label(tr(child, "Next.js profile")).Children(func() {
				ui.Text(child, "@nextjs").FontSize(font).FontWeight(600)
				ui.Text(child, tr(child, "The React Framework – created and maintained by @vercel.")).FontSize(font)
				ui.Text(child, tr(child, "Joined December 2021")).FontSize(12).TextColor(muted).Margin(4, 0, 0, 0)
			})
		} else if kind == "product" {
			ui.Column(child).FillWidth().MinWidth(0).Gap(4).Role(ui.RoleGroup).Label(tr(child, description)).Children(func() {
				ui.Text(child, popupProductName(language)).FontSize(font).FontWeight(600)
				ui.Text(child, popupProductPrice(language)).FontSize(font).TextColor(muted)
			})
		} else {
			gap := float32(8)
			if kind == "docs-side" {
				gap = 4
			}
			ui.Column(child).FillWidth().MinWidth(0).Gap(gap).Role(ui.RoleGroup).Label(tr(child, "Hover Card")).Children(func() {
				ui.Text(child, tr(child, "Hover Card")).FontSize(font).FontWeight(500)
				ui.Text(child, tr(child, description)).FontSize(font)
			})
		}
	})
	if err != nil {
		p.popupError = err.Error()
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

func (p *popupCompositionPreviewState) hoverExamples(c *ui.Context, h *desktop.Host, native bool) {
	switch p.hoverRecipe {
	case "profile":
		p.hover(c, h, native, "source-hover:profile", "Hover Here", "profile", "bottom", "en")
	case "controlled":
		key := "source-hover:controlled"
		open := p.open(key)
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			label := "Show preview"
			if *open {
				label = "Hide preview"
			}
			if control.Button(c, tr(c, label), control.ButtonProps{Variant: control.Outline}).Clicked() {
				*open = !*open
			}
			p.hover(c, h, native, key, "Preview target", "controlled", "bottom", "en")
		})
	case "sides", "logical", "rtl":
		build := func() {
			groups := [][]string{popupSides}
			if p.hoverRecipe == "sides" {
				groups = [][]string{{"left", "top", "bottom", "right"}}
			}
			if p.hoverRecipe == "rtl" {
				groups = [][]string{{"left", "top", "bottom", "right"}, {"inline-start", "inline-end"}}
			}
			ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
				for _, sides := range groups {
					ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).Justify(ui.Center).Children(func() {
						for _, side := range sides {
							kind, language := "side", "en"
							if p.hoverRecipe == "sides" {
								kind = "docs-side"
							}
							if p.hoverRecipe == "rtl" {
								kind, language = "product", p.language
							}
							p.hover(c, h, native, "source-hover:"+side, popupSideLabel(side, language), kind, side, language)
						}
					})
				}
			})
		}
		if p.hoverRecipe == "rtl" {
			ui.Column(c).FillWidth().Direction(childDirection(p.language)).Children(build)
		} else {
			build()
		}
	case "dialog":
		anchor := control.Button(c, tr(c, "Open Dialog"), control.ButtonProps{Label: tr(c, "Open hover card dialog"), Variant: control.Outline}).Bind(&p.hoverReturn)
		if anchor.Clicked() {
			p.hoverDialog = true
		}
		overlay.Dialog(c, &p.hoverDialog, overlay.DialogProps{Title: tr(c, "Hover Card Example"), Description: tr(c, "Hover over the button below to see the hover card."), ReturnFocus: &p.hoverReturn}, func() {
			p.hover(c, h, native, "source-hover:dialog", "Hover me", "dialog", "bottom", "en")
		})
	}
}

package gallery

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type drawerCompositionPreviewState struct {
	sourceRecipePicker
	delivery                  *ui.Signal[string]
	email, username           *ui.Signal[string]
	savedEmail, savedUsername string
	saved                     bool
	savedSummary              *ui.Signal[string]
	trapDraft                 *ui.Signal[string]
	trapBackground            *ui.Signal[bool]
}

type drawerSourceMount struct {
	open         [4]*ui.Signal[bool]
	opener       [5]ui.Element
	child        [3]ui.Element
	active       *ui.Signal[int]
	snap         *ui.Signal[int]
	projectSnaps *ui.Signal[bool]
	holdOpenSnap *ui.Signal[bool]
}

var drawerCompositionRecipes = []control.Option{
	{Value: "demo", Label: "Delivery Drawer (docs)"},
	{Value: "usage", Label: "Drawer usage (docs)"},
	{Value: "sides", Label: "Left Drawer (docs)"},
	{Value: "handle", Label: "Swipe Handle (docs)"},
	{Value: "nested", Label: "Nested Drawers (docs)"},
	{Value: "non-modal", Label: "Non Modal Drawer (docs)"},
	{Value: "snap", Label: "Drawer Snap Points (docs)"},
	{Value: "responsive", Label: "Responsive Drawer and Dialog (docs)"},
	{Value: "create-demo", Label: "Create: Drawer Demo"},
	{Value: "create-handle", Label: "Create: Drawer Swipe Handle"},
	{Value: "create-position", Label: "Create: Drawer Position"},
	{Value: "create-size", Label: "Create: Drawer Sizes"},
	{Value: "create-scroll", Label: "Create: Scrollable Drawer"},
	{Value: "create-snap", Label: "Create: Drawer Snap Points"},
	{Value: "create-nested", Label: "Create: Nested Drawers"},
	{Value: "create-non-modal", Label: "Create: Non Modal Drawer"},
	{Value: "focus-trap", Label: "Drawer Focus Trap"},
	{Value: "sequential-snaps", Label: "Drawer Sequential Snaps"},
	{Value: "swipe-open", Label: "Drawer Swipe to Open"},
	{Value: "indent-effect", Label: "Drawer Indent Effect"},
}

var drawerSourceSides = [...]struct {
	label string
	side  overlay.Placement
}{
	{"Up", overlay.Top}, {"Right", overlay.Right}, {"Down", overlay.Bottom}, {"Left", overlay.Left},
}

func (p *drawerCompositionPreviewState) view(host *desktop.Host, native bool) {
	if p.delivery == nil {
		p.delivery = ui.NewSignal("asap")
		p.email = ui.NewSignal("shadcn@example.com")
		p.username = ui.NewSignal("@shadcn")
	}
	p.sourceRecipePicker.view(host, native, "source-drawer", "Drawer compositions", "Drawer configuration",
		"", drawerCompositionRecipes, p.draw)
}

func (p *drawerCompositionPreviewState) draw() {
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12))
	mount := new(drawerSourceMount{})
	recipe := p.recipe.Peek()
	root.Children(func() {
		switch recipe {
		case "demo":
			p.deliveryDrawer(mount)
		case "responsive":
			p.responsive(mount)
		case "snap", "create-snap":
			p.snapPoints(mount)
		case "nested", "create-nested":
			p.nested(mount)
		case "focus-trap":
			p.focusTrap(mount)
		case "sequential-snaps":
			p.sequentialSnaps(mount)
		case "swipe-open":
			p.swipeOpen(mount)
		case "indent-effect":
			p.indentEffect(mount)
		default:
			p.variants(mount)
		}
		if recipe == "responsive" {
			summary := signalField(&p.savedSummary)
			ui.Show(func() bool { return summary.Get() != "" }, func() {
				ui.Text(summary).Label(summary).Role(ui.RoleStatus).Style(s.FontSize(13))
			})
		}
	})
}

func (p *drawerCompositionPreviewState) focusTrap(mount *drawerSourceMount) {
	open, opener := signalField(&mount.open[0]), &mount.opener[0]
	ui.Row().Style(s.Gap(12), s.Wrap(true), s.Align(s.Center)).Children(func() {
		control.Button(tr("Open focus-trap drawer"), control.ButtonProps{Variant: control.Outline}).Ref(opener).OnClick(func() {
			open.Set(true)
		})
		control.Switch(signalField(&p.trapBackground), control.SwitchProps{Label: tr("Background option")})
	})
	props := drawerSourceProps(overlay.Bottom, tr("Focus-trap drawer"), "", 0)
	props.TrapFocus, props.PreventOutsideDismiss, props.ReturnFocus = true, true, opener
	props.Footer = func() {
		control.Button(tr("Close"), control.ButtonProps{Variant: control.Outline}).OnClick(func() {
			open.Set(false)
		})
	}
	overlay.Drawer(open, props, func() {
		control.Field(control.FieldProps{Label: tr("Drawer note")}, func() ui.Element {
			return control.Input(signalField(&p.trapDraft), control.InputProps{})
		})
	})
}

const (
	drawerSourceProfile = "Make changes to your profile here. Click save when you're done."
	drawerSourceGoal    = "Set your daily activity goal."
	drawerSourceHandle  = "Drawer with a swipe handle."
)

// The catalog uses natural vertical sizing and the source's explicit overrides.
func drawerSourceProps(side overlay.Placement, title, description string, size float32) overlay.DrawerProps {
	c := ui.Current()
	horizontal := side == overlay.Left || side == overlay.Right
	props := overlay.DrawerProps{
		Title: title, Description: description, Side: side, Size: size, FitContent: size == 0 && !horizontal,
		HideClose: true, HideHeader: title == "",
	}
	if horizontal {
		props.MaxSizeSource = func() float32 { return max(1, c.Size().Get().Width-16) }
		if size == 0 {
			props.SizeSource = func() float32 {
				width := c.Size().Get().Width
				if width >= 640 {
					return min(width*.75, 384)
				}
				return width * .75
			}
		}
	} else if size > 0 {
		props.MaxSizeSource = func() float32 { return max(1, c.Size().Get().Height-96) }
	}
	return props
}

func drawerResponsiveSide(mobile bool) overlay.Placement {
	if mobile {
		return overlay.Bottom
	}
	return overlay.Right
}

func drawerSourceTrigger(label string, variant control.Variant, opener *ui.Element, open *ui.Signal[bool]) {
	control.Button(label, control.ButtonProps{Variant: variant}).Ref(opener).OnClick(func() {
		open.Set(true)
	})
}

func drawerSourceFooter(submit, close string, closeVariant control.Variant, confirm func()) func() {
	if submit == "" && close == "" {
		return nil
	}
	return func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			if submit != "" {
				control.Button(submit, control.ButtonProps{}).Style(s.Width(s.Fill)).OnClick(confirm)
			}
			if close != "" {
				overlay.DrawerClose(control.Button(close, control.ButtonProps{Variant: closeVariant}).Style(s.Width(s.Fill)))
			}
		})
	}
}

func drawerSourceBlock(rounded, blue bool, height float32) ui.Element {
	color := theme.TokensOf().Muted
	if blue {
		color, _ = theme.Palette("blue", 200)
	}
	block := ui.Box().Style(s.Width(s.Fill), s.MinHeight(0), s.Background(color)).AccessHidden(true)
	if height > 0 {
		block.Style(s.Height(height), s.NoShrink(true))
	} else {
		block.Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	if rounded {
		block.Style(s.Radius(16))
	}
	return block
}

type drawerSourceVariant struct {
	trigger, title, description string
	side                        overlay.Placement
	size                        float32
	sizeSource                  func() float32
	variant                     control.Variant
	close, submit               string
	primaryClose, handle        bool
	block, rounded, edge        bool
	paragraphs                  int
	nonModal                    bool
}

func (p *drawerCompositionPreviewState) variants(mount *drawerSourceMount) {
	samples := p.variantCases()
	active, open := signalField(&mount.active), signalField(&mount.open[0])
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Justify(s.Center)).Children(func() {
		for i, sample := range samples {
			control.Button(sample.trigger, control.ButtonProps{Variant: sample.variant}).Key(i).Ref(&mount.opener[i]).OnClick(func() {
				active.Set(i)
				open.Set(true)
			})
		}
	})
	ui.DynamicOn(active.Get, func(index int) {
		drawerVariant(open, &mount.opener[index], samples[index])
	})
}

func drawerVariant(open *ui.Signal[bool], opener *ui.Element, sample drawerSourceVariant) {
	props := drawerSourceProps(sample.side, sample.title, sample.description, sample.size)
	if sample.sizeSource != nil {
		window := ui.Current()
		props.FitContent = false
		props.SizeSource = sample.sizeSource
		props.MaxSizeSource = func() float32 { return max(1, window.Size().Get().Height-96) }
	}
	if props.Title == "" {
		props.Title = sample.trigger
	}
	props.ReturnFocus = opener
	props.ShowSwipeHandle = sample.handle
	props.NonModal, props.PreventOutsideDismiss = sample.nonModal, sample.nonModal
	closeVariant := control.Outline
	if sample.primaryClose {
		closeVariant = control.Default
	}
	props.Footer = drawerSourceFooter(sample.submit, sample.close, closeVariant, nil)
	if sample.edge {
		padding := float32(0)
		props.ContentPadding = &padding
	}
	var body func()
	if sample.paragraphs > 0 {
		body = func() { drawerSourceParagraphList(sample.paragraphs) }
	} else if sample.block {
		props.NoScroll = true
		height := float32(0)
		if props.FitContent {
			height = 320
		}
		body = func() { drawerSourceBlock(sample.rounded, sample.edge, height) }
	}
	overlay.Drawer(open, props, body)
}

func (p *drawerCompositionPreviewState) variantCases() []drawerSourceVariant {
	c := ui.Current()
	recipe := p.recipe.Peek()
	switch recipe {
	case "usage":
		return []drawerSourceVariant{{trigger: "Open", title: "Are you absolutely sure?", description: "This action cannot be undone.",
			variant: control.Outline, close: "Cancel", submit: "Submit"}}
	case "sides":
		return []drawerSourceVariant{{trigger: "Open Left Drawer", side: overlay.Left, title: "Move Goal", description: drawerSourceGoal,
			variant: control.Secondary, close: "Close", primaryClose: true, block: true, rounded: true}}
	case "handle":
		return []drawerSourceVariant{{trigger: "Open Drawer", title: "Drawer", description: drawerSourceHandle,
			variant: control.Secondary, close: "Close", primaryClose: true, block: true, rounded: true, handle: true}}
	case "non-modal", "create-non-modal":
		docs := recipe == "non-modal"
		return []drawerSourceVariant{{trigger: "Non Modal", title: "Non Modal Drawer", side: overlay.Right, variant: control.Outline,
			close: "Close", primaryClose: docs, block: true, rounded: docs, nonModal: true}}
	case "create-demo":
		return []drawerSourceVariant{
			{trigger: "Open Drawer", variant: control.Outline, block: true},
			{trigger: "Header", title: "Edit profile", description: drawerSourceProfile, variant: control.Outline, block: true},
			{trigger: "Footer", variant: control.Outline, block: true, close: "Cancel", submit: "Submit"},
			{trigger: "Header and Footer", title: "Edit profile", description: drawerSourceProfile, variant: control.Outline, block: true, close: "Cancel", submit: "Submit"},
			{trigger: "Edge to Edge", variant: control.Outline, block: true, edge: true},
		}
	}
	samples := make([]drawerSourceVariant, 0, len(drawerSourceSides))
	for _, direction := range drawerSourceSides {
		sample := drawerSourceVariant{trigger: direction.label, side: direction.side, variant: control.Outline, block: true,
			title: "Move Goal", description: drawerSourceGoal, close: "Cancel", submit: "Submit"}
		switch recipe {
		case "create-handle":
			sample.title, sample.description = "Drawer", drawerSourceHandle
			sample.handle, sample.close, sample.submit = true, "", ""
		case "create-size":
			sample.title, sample.close, sample.submit, sample.paragraphs = direction.label+" drawer", "Close", "", 10
			sample.description = "Drawer with a custom height."
			switch direction.side {
			case overlay.Top:
				sample.sizeSource = func() float32 { return c.Size().Get().Height * .5 }
			case overlay.Bottom:
				sample.size = 256
			case overlay.Left:
				sample.size, sample.description = 576, "Drawer with a custom width."
			case overlay.Right:
				sample.size, sample.description = 320, "Drawer with a custom width."
			}
		case "create-scroll":
			sample.paragraphs = 20
		}
		samples = append(samples, sample)
	}
	return samples
}

func drawerSourceParagraphList(count int) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
		for i := range count {
			ui.Text(drawerSourceParagraphs[i%len(drawerSourceParagraphs)]).Key(i).Style(s.Width(s.Fill), s.LineHeight(1.5))
		}
	})
}

func (p *drawerCompositionPreviewState) snapPoints(mount *drawerSourceMount) {
	c := ui.Current()
	open := signalField(&mount.open[0])
	drawerSourceTrigger("Open Snap Drawer", control.Outline, &mount.opener[0], open)
	props := drawerSourceProps(overlay.Bottom, "Snap points", "Drag the drawer to snap between a compact peek and a near full-height view.", 0)
	props.SnapPointsSource = func() []overlay.DrawerSnapPoint {
		full := max(float32(1), c.Size().Get().Height-16)
		peek := float32(496)
		if peek >= full {
			peek = full * .8
		}
		return []overlay.DrawerSnapPoint{{Size: peek}, {Fraction: 1}}
	}
	props.ActiveSnap = signalField(&mount.snap)
	props.ReturnFocus, props.ShowSwipeHandle = &mount.opener[0], true
	if p.recipe.Peek() == "snap" {
		props.NoScroll = true
		props.Footer = drawerSourceFooter("", "Close", control.Default, nil)
		overlay.Drawer(open, props, func() { drawerSourceBlock(true, false, 0) })
		return
	}
	overlay.Drawer(open, props, func() {
		for i := range 16 {
			ui.Box().Key(i).Style(s.Width(s.Fill), s.Height(48), s.NoShrink(true), s.Background(theme.TokensOf().Muted)).AccessHidden(true)
		}
	})
}

func (p *drawerCompositionPreviewState) sequentialSnaps(mount *drawerSourceMount) {
	open, opener := signalField(&mount.open[0]), &mount.opener[0]
	control.Button(tr("Open sequential drawer"), control.ButtonProps{Variant: control.Outline}).Ref(opener).OnClick(func() {
		open.Set(true)
	})
	props := drawerSourceProps(overlay.Bottom, tr("Sequential snaps"), "", 0)
	props.SnapPoints = []overlay.DrawerSnapPoint{{Fraction: .32}, {Fraction: .57}, {Fraction: .86}}
	props.ActiveSnap, props.ReturnFocus, props.HandleOnly = signalField(&mount.snap), opener, true
	project := signalField(&mount.projectSnaps)
	props.SequentialSource = func() bool { return !project.Get() }
	props.NoScroll = true
	props.OnBeforeSnapChange = func(index int, _ overlay.DrawerSnapChangeReason) bool {
		return !signalField(&mount.holdOpenSnap).Get() || index > 0
	}
	overlay.Drawer(open, props, func() {
		control.Switch(signalField(&mount.projectSnaps), control.SwitchProps{Label: tr("Momentum projection")})
		control.Switch(signalField(&mount.holdOpenSnap), control.SwitchProps{Label: tr("Block compact stop")})
		overlay.DrawerClose(control.Button(tr("Close"), control.ButtonProps{Variant: control.Outline}))
	})
}

func (p *drawerCompositionPreviewState) swipeOpen(mount *drawerSourceMount) {
	open, opener := signalField(&mount.open[0]), &mount.opener[0]
	t := theme.TokensOf()
	ui.Column().Style(s.Width(380), s.MaxWidth(s.Percent(100)), s.Height(152), s.Padding(16, 100, 16, 16), s.Justify(s.Center), s.Align(s.Start), s.Gap(12), s.Radius(t.RadiusLG()), s.Background(t.Muted), s.Overflow(s.Clip)).Children(func() {
		ui.Text(tr("Drag inward from the marked edge.")).Style(s.FontSize(13))
		control.Button(tr("Open edge drawer"), control.ButtonProps{Variant: control.Outline}).Ref(opener).OnClick(func() {
			open.Set(true)
		})
		overlay.DrawerSwipeArea(open, overlay.DrawerSwipeAreaProps{Side: overlay.Right, Thickness: 82}).
			Style(s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Background(t.Accent)).Children(func() {
			ui.Text(tr("Swipe here")).Style(s.FontSize(12), s.TextColor(t.AccentForeground)).PassThrough(true)
		})
	})
	props := drawerSourceProps(overlay.Right, tr("Edge drawer"), "", 250)
	props.NonModal, props.ReturnFocus = true, opener
	props.Footer = drawerSourceFooter("", tr("Close"), control.Outline, nil)
	overlay.Drawer(open, props, nil)
}

func (p *drawerCompositionPreviewState) indentEffect(mount *drawerSourceMount) {
	open, opener := signalField(&mount.open[0]), &mount.opener[0]
	t := theme.TokensOf()
	ui.Column().Style(s.Width(420), s.MaxWidth(s.Percent(100)), s.Height(152), s.Radius(t.RadiusLG()), s.Overflow(s.Clip)).Children(func() {
		overlay.DrawerProvider(func() {
			overlay.DrawerIndentBackground().Style(s.Background(t.Muted))
			overlay.DrawerIndent(overlay.DrawerIndentProps{}, func() {
				control.Button(tr("Open notifications drawer"), control.ButtonProps{Variant: control.Outline}).Ref(opener).OnClick(func() {
					open.Set(true)
				})
			}).Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Background(t.Card)).Role(ui.RoleGroup).Label(tr("Drawer preview page"))
			props := drawerSourceProps(overlay.Bottom, tr("Notifications"), tr("You're all caught up."), 0)
			props.NonModal, props.ShowSwipeHandle, props.ReturnFocus = true, true, opener
			props.Footer = drawerSourceFooter("", tr("Close"), control.Outline, nil)
			overlay.Drawer(open, props, nil)
		})
	})
}

func (p *drawerCompositionPreviewState) nested(mount *drawerSourceMount) {
	c := ui.Current()
	if p.recipe.Peek() == "create-nested" {
		active, open := signalField(&mount.active), signalField(&mount.open[0])
		ui.Row().Style(s.Gap(8), s.Wrap(true), s.Justify(s.Center)).Children(func() {
			for i, option := range drawerSourceSides {
				control.Button(option.label, control.ButtonProps{Variant: control.Outline}).Key(i).Ref(&mount.opener[i]).OnClick(func() {
					active.Set(i)
					open.Set(true)
				})
			}
		})
		ui.DynamicOn(active.Get, func(index int) {
			p.drawerLevel(mount, drawerSourceSides[index].side, c.Size().Peek().Width < 768, 0, &mount.opener[index])
		})
		return
	}
	drawerSourceTrigger("Open Drawer", control.Secondary, &mount.opener[0], signalField(&mount.open[0]))
	ui.DynamicOn(func() bool { return c.Size().Get().Width < 768 }, func(mobile bool) {
		side := drawerResponsiveSide(mobile)
		p.drawerLevel(mount, side, mobile, 0, &mount.opener[0])
	})
}

func (p *drawerCompositionPreviewState) drawerLevel(mount *drawerSourceMount, side overlay.Placement, mobile bool, level int, returnFocus *ui.Element) {
	c := ui.Current()
	create := p.recipe.Peek() == "create-nested"
	titles := [...]string{"Drawer", "Nested Drawer", "Third Drawer", "Fourth Drawer"}
	descriptions := [...]string{"Open another drawer from the same direction.", "The parent drawer stays mounted behind this one.",
		"Two drawers are stacked behind this one.", "This is the frontmost drawer in the stack."}
	opener := [...]string{"", "Open Nested Drawer", "Open Third Drawer", "Open Fourth Drawer"}
	last := 3
	bodyHeight := float32(0)
	if create {
		last = 2
		titles[0] = drawerSourceSides[signalField(&mount.active).Peek()].label + " drawer"
		titles[1], titles[2] = "Nested drawer", "Third drawer"
		opener[1], opener[2] = "Open nested drawer", "Open third drawer"
		descriptions[2] = descriptions[3]
		if side == overlay.Top || side == overlay.Bottom {
			bodyHeight = 320
		}
	}
	props := drawerSourceProps(side, titles[level], descriptions[level], 0)
	open := signalField(&mount.open[level])
	props.NoScroll, props.ReturnFocus = true, returnFocus
	props.ShowSwipeHandle = mobile && !create || create && level == 0
	props.Footer = func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			if level < last {
				variant := control.Outline
				if create {
					variant = control.Default
				}
				next := &mount.child[level]
				control.Button(opener[level+1], control.ButtonProps{Variant: variant}).Style(s.Width(s.Fill)).Ref(next).OnClick(func() {
					signalField(&mount.open[level+1]).Set(true)
				})
				p.drawerLevel(mount, side, mobile, level+1, next)
			}
			control.Button("Close", control.ButtonProps{Variant: control.Outline}).Style(s.Width(s.Fill)).OnClick(func() {
				open.Set(false)
			})
		})
	}
	overlay.Drawer(open, props, func() {
		block := drawerSourceBlock(false, false, bodyHeight)
		if mobile && bodyHeight == 0 {
			block.Style(s.Height(func() float32 { return max(1, (c.Size().Get().Width-32)*9/16) }), s.NoShrink(true))
		}
	})
}

var drawerSourceDeliveries = [...]struct{ key, label, detail string }{
	{"asap", "Standard delivery", "25–35 min · Driver assigned now"},
	{"5-00", "5:00 PM – 5:15 PM", "Prep starts at 4:45 PM"},
	{"5-30", "5:30 PM – 5:45 PM", "Good if you're heading home"},
	{"6-00", "6:00 PM – 6:15 PM", "Most popular · High demand"},
	{"6-30", "6:30 PM – 6:45 PM", "Last slot before kitchen closes"},
}

func (p *drawerCompositionPreviewState) deliveryDrawer(mount *drawerSourceMount) {

	open := signalField(&mount.open[0])
	drawerSourceTrigger("Open Drawer", control.Secondary, &mount.opener[0], open)
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Size().Get().Width < 768 }, func(mobile bool) {
		side := drawerResponsiveSide(mobile)
		props := drawerSourceProps(side, "Pick a delivery time", "We'll prepare your order as soon as possible.", 0)
		props.ReturnFocus, props.ShowSwipeHandle = &mount.opener[0], mobile
		props.Footer = drawerSourceFooter("Confirm Delivery Time", "Cancel", control.Outline, func() {
			for _, slot := range drawerSourceDeliveries {
				if signalField(&p.delivery).Get() == slot.key {
					open.Set(false)
					overlay.Toast(ui.Toast{Title: "Delivery time confirmed", Description: slot.label})
					break
				}
			}
		})
		overlay.Drawer(open, props, func() {
			ui.RadioGroup(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for _, slot := range drawerSourceDeliveries {
					control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(field *control.FieldScope) {
						field.Label(control.FieldLabelProps{Label: slot.label, Choice: true, SelectedSource: func() bool { return p.delivery.Get() == slot.key }}, func() {
							ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12)).Children(func() {
								field.Content(func() {
									ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
										control.FieldTitle(slot.label)
										if slot.key == "asap" {
											display.Badge("Fastest", display.BadgeSecondary)
										}
									})
									field.Description(slot.detail)
								}).Style(s.Grow(1))
								field.Control(func() ui.Element {
									return control.RadioWith(signalField(&p.delivery), slot.key, "", control.RadioProps{})
								})
							})
						})
					}).Key(slot.key)
				}
			}).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).Role(ui.RoleRadioGroup).Label("Delivery times").FocusGroup(ui.Vertical)
		})
	})
}

func (p *drawerCompositionPreviewState) responsive(mount *drawerSourceMount) {

	open, opener := signalField(&mount.open[0]), &mount.opener[0]
	drawerSourceTrigger("Edit Profile", control.Outline, opener, open)
	name, description := "Edit profile", drawerSourceProfile
	form := func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
			modalSourceField("Email", signalField(&p.email))
			modalSourceField("Username", signalField(&p.username))
			control.Button("Save changes", control.ButtonProps{}).Style(s.Width(s.Fill)).OnClick(func() {
				p.savedEmail, p.savedUsername = strings.TrimSpace(signalField(&p.email).Get()), signalField(&p.username).Get()
				p.saved = true
				signalField(&p.savedSummary).Set(trf("Saved profile: %s (%s)", p.savedEmail, p.savedUsername))
				open.Set(false)
			})
		})
	}
	c := ui.Current()
	ui.DynamicOn(func() bool { return c.Size().Get().Width < 768 }, func(mobile bool) {
		if mobile {
			props := drawerSourceProps(overlay.Bottom, name, description, 0)
			props.ReturnFocus = opener
			overlay.Drawer(open, props, form)
		} else {
			overlay.Dialog(open, overlay.DialogProps{Title: name, Description: description, Width: 425, ReturnFocus: opener}, form)
		}
	})
}

var drawerSourceParagraphs = [...]string{
	"Your changes are saved automatically as you type.",
	"Delivery usually takes three to five business days, depending on your location and the shipping method you selected at checkout.",
	"We use your email address for account notifications and order updates. You can change this anytime from your profile settings.",
	"Two-factor authentication adds an extra layer of security to your account. When enabled, you'll need to enter a code from your authenticator app in addition to your password. We recommend enabling it if you store payment methods or sensitive information.",
	"By continuing, you agree to our Terms of Service and Privacy Policy. We collect usage data to improve the product, personalize your experience, and troubleshoot issues. You can export or delete your data at any time from the account settings page. Third-party integrations may have their own policies, and you should review them before connecting external services.",
	"Refunds are processed within five to ten business days after we receive your return. Items must be unused and in their original packaging to qualify. Shipping costs are non-refundable unless the return is due to our error or a defective product. Once approved, the refund is issued to your original payment method; credit card refunds may take an additional billing cycle to appear on your statement. If you paid with store credit, the balance is restored to your account immediately. Contact support if you haven't received your refund after two weeks.",
	"Last updated March 12, 2026.",
	"Upgrade to Pro for unlimited projects, priority support, and advanced analytics. Cancel anytime from billing settings.",
	"You haven't verified your email yet. Check your inbox for a confirmation link—we sent it when you signed up. The link expires after 24 hours, but you can request a new one below.",
	"API requests are rate-limited to 1,000 calls per hour on the free plan. Exceeding the limit returns a 429 response with a Retry-After header. Upgrade to a paid plan for higher limits and dedicated support. Webhook deliveries are retried up to three times with exponential backoff if your endpoint returns a non-2xx status.",
	"No payment method on file.",
	"Our design team rebuilt the checkout flow last quarter after interviews with forty-two customers. The biggest friction point was surprise fees at the final step, so we moved shipping and tax estimates earlier in the process. Early tests show a twelve percent drop in cart abandonment. We're still rolling out the update region by region, and you may see the old flow until your account is migrated.",
}

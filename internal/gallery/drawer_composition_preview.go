package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type drawerCompositionPreviewState struct {
	sourceRecipePicker
	delivery, email, username, savedEmail, savedUsername string
	saved                                                bool
	trapDraft                                            string
	trapBackground                                       bool
}

type drawerSourceMount struct {
	open         [4]bool
	opener       [5]ui.Handle
	child        [3]ui.Handle
	active       int
	snap         int
	projectSnaps bool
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

func (p *drawerCompositionPreviewState) view(c *ui.Context, host *desktop.Host, native bool) {
	if p.delivery == "" {
		p.delivery, p.email, p.username = "asap", "shadcn@example.com", "@shadcn"
	}
	p.sourceRecipePicker.view(c, host, native, "source-drawer", "Drawer compositions", "Drawer configuration",
		"", drawerCompositionRecipes, p.draw)
}

func (p *drawerCompositionPreviewState) draw(c *ui.Context) {
	root := ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12)
	mount := ui.Local(root, "drawer-source-mount", func() drawerSourceMount { return drawerSourceMount{} })
	root.Children(func() {
		switch p.recipe {
		case "demo":
			p.deliveryDrawer(c, mount)
		case "responsive":
			p.responsive(c, mount)
		case "snap", "create-snap":
			p.snapPoints(c, mount)
		case "nested", "create-nested":
			p.nested(c, mount)
		case "focus-trap":
			p.focusTrap(c, mount)
		case "sequential-snaps":
			p.sequentialSnaps(c, mount)
		case "swipe-open":
			p.swipeOpen(c, mount)
		case "indent-effect":
			p.indentEffect(c, mount)
		default:
			p.variants(c, mount)
		}
		if p.recipe == "responsive" && p.saved {
			ui.Text(c, trf(c, "Saved profile: %s (%s)", p.savedEmail, p.savedUsername)).Role(ui.RoleStatus).FontSize(13)
		}
	})
}

func (p *drawerCompositionPreviewState) focusTrap(c *ui.Context, mount *drawerSourceMount) {
	open, opener := &mount.open[0], &mount.opener[0]
	ui.Row(c).Gap(12).Wrap().AlignItems(ui.Center).Children(func() {
		if control.Button(c, tr(c, "Open focus-trap drawer"), control.ButtonProps{Variant: control.Outline}).Bind(opener).Clicked() {
			*open = true
		}
		control.Switch(c, &p.trapBackground, control.SwitchProps{Label: tr(c, "Background option")})
	})
	props := drawerSourceProps(c, overlay.Bottom, tr(c, "Focus-trap drawer"), "", 0)
	props.TrapFocus, props.PreventOutsideDismiss, props.ReturnFocus = true, true, opener
	props.Footer = func() {
		if control.Button(c, tr(c, "Close"), control.ButtonProps{Variant: control.Outline}).Clicked() {
			*open = false
		}
	}
	overlay.Drawer(c, open, props, func() {
		control.Field(c, control.FieldProps{Label: tr(c, "Drawer note")}, func() ui.Element {
			return control.Input(c, &p.trapDraft, control.InputProps{})
		})
	})
}

const (
	drawerSourceProfile = "Make changes to your profile here. Click save when you're done."
	drawerSourceGoal    = "Set your daily activity goal."
	drawerSourceHandle  = "Drawer with a swipe handle."
)

// The catalog uses natural vertical sizing and the source's explicit overrides.
func drawerSourceProps(c *ui.Context, side overlay.Placement, title, description string, size float32) overlay.DrawerProps {
	width, height := c.Size()
	maximum := max(float32(1), height-96)
	if side == overlay.Left || side == overlay.Right {
		maximum = max(1, width-16)
		if size == 0 {
			size = width * .75
			if width >= 640 {
				size = min(size, 384)
			}
		}
	} else if size == 0 {
		maximum = 0 // The fitted vertical drawer applies its own source cap.
	}
	return overlay.DrawerProps{
		Title: title, Description: description, Side: side, Size: size, MaxSize: maximum, FitContent: size == 0,
		HideClose: true, HideHeader: title == "",
		Header: func() {
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(6).Children(func() {
				theme.StyleHeading(c, ui.Text(c, title).FontSize(14).FontWeight(500).Role(ui.RoleHeading).Level(2))
				if description != "" {
					ui.Text(c, description).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
				}
			})
		},
	}
}

func drawerResponsiveSide(c *ui.Context) (overlay.Placement, bool) {
	width, _ := c.Size()
	if width < 768 {
		return overlay.Bottom, true
	}
	return overlay.Right, false
}

func drawerSourceTrigger(c *ui.Context, label string, variant control.Variant, opener *ui.Handle, open *bool) {
	if control.Button(c, label, control.ButtonProps{Variant: variant}).Bind(opener).Clicked() {
		*open = true
	}
}

func drawerSourceFooter(c *ui.Context, open *bool, submit, close string, closeVariant control.Variant, confirm func()) func() {
	if submit == "" && close == "" {
		return nil
	}
	return func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if submit != "" && control.Button(c, submit, control.ButtonProps{}).FillWidth().Clicked() && confirm != nil {
				confirm()
			}
			if close != "" && control.Button(c, close, control.ButtonProps{Variant: closeVariant}).FillWidth().Clicked() {
				*open = false
			}
		})
	}
}

func drawerSourceBlock(c *ui.Context, rounded, blue bool, height float32) {
	color := theme.TokensOf(c).Muted
	if blue {
		color, _ = theme.Palette("blue", 200)
	}
	block := ui.Box(c).FillWidth().MinHeight(0).Background(color).AccessHidden(true)
	if height > 0 {
		block.Height(height).Shrink(0)
	} else {
		block.Fill()
	}
	if rounded {
		block.Radius(16)
	}
}

type drawerSourceVariant struct {
	trigger, title, description string
	side                        overlay.Placement
	size                        float32
	variant                     control.Variant
	close, submit               string
	primaryClose, handle        bool
	block, rounded, edge        bool
	paragraphs                  int
	nonModal                    bool
}

func (p *drawerCompositionPreviewState) variants(c *ui.Context, mount *drawerSourceMount) {
	samples := p.variantCases(c)
	ui.Row(c).Gap(8).Wrap().Justify(ui.Center).Children(func() {
		for i, sample := range samples {
			if control.Button(c.Key(i), sample.trigger, control.ButtonProps{Variant: sample.variant}).Bind(&mount.opener[i]).Clicked() {
				mount.open[0], mount.active = true, i
			}
		}
	})
	sample := samples[mount.active]
	props := drawerSourceProps(c, sample.side, sample.title, sample.description, sample.size)
	if props.Title == "" {
		props.Title = sample.trigger
	}
	props.ReturnFocus = &mount.opener[mount.active]
	props.ShowSwipeHandle = sample.handle
	props.NonModal, props.PreventOutsideDismiss = sample.nonModal, sample.nonModal
	closeVariant := control.Outline
	if sample.primaryClose {
		closeVariant = control.Default
	}
	props.Footer = drawerSourceFooter(c, &mount.open[0], sample.submit, sample.close, closeVariant, nil)
	if sample.edge {
		padding := float32(0)
		props.ContentPadding = &padding
	}
	var body func()
	if sample.paragraphs > 0 {
		body = func() { drawerSourceParagraphList(c, sample.paragraphs) }
	} else if sample.block {
		props.NoScroll = true
		height := float32(0)
		if props.FitContent {
			height = 320
		}
		body = func() { drawerSourceBlock(c, sample.rounded, sample.edge, height) }
	}
	overlay.Drawer(c, &mount.open[0], props, body)
}

func (p *drawerCompositionPreviewState) variantCases(c *ui.Context) []drawerSourceVariant {
	switch p.recipe {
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
		docs := p.recipe == "non-modal"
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
	_, height := c.Size()
	samples := make([]drawerSourceVariant, 0, len(drawerSourceSides))
	for _, direction := range drawerSourceSides {
		sample := drawerSourceVariant{trigger: direction.label, side: direction.side, variant: control.Outline, block: true,
			title: "Move Goal", description: drawerSourceGoal, close: "Cancel", submit: "Submit"}
		switch p.recipe {
		case "create-handle":
			sample.title, sample.description = "Drawer", drawerSourceHandle
			sample.handle, sample.close, sample.submit = true, "", ""
		case "create-size":
			sample.title, sample.close, sample.submit, sample.paragraphs = direction.label+" drawer", "Close", "", 10
			sample.description = "Drawer with a custom height."
			switch direction.side {
			case overlay.Top:
				sample.size = height * .5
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

func drawerSourceParagraphList(c *ui.Context, count int) {
	ui.Column(c).FillWidth().Gap(16).Children(func() {
		for i := range count {
			ui.Text(c.Key(i), drawerSourceParagraphs[i%len(drawerSourceParagraphs)]).FillWidth().LineHeight(1.5)
		}
	})
}

func (p *drawerCompositionPreviewState) snapPoints(c *ui.Context, mount *drawerSourceMount) {
	open := &mount.open[0]
	drawerSourceTrigger(c, "Open Snap Drawer", control.Outline, &mount.opener[0], open)
	props := drawerSourceProps(c, overlay.Bottom, "Snap points", "Drag the drawer to snap between a compact peek and a near full-height view.", 0)
	_, height := c.Size()
	full := max(float32(1), height-16)
	peek := float32(496)
	if peek >= full {
		peek = full * .8
	}
	props.MaxSize = full
	props.SnapPoints = []overlay.DrawerSnapPoint{{Size: peek}, {Fraction: 1}}
	props.ActiveSnap = &mount.snap
	props.ReturnFocus, props.ShowSwipeHandle = &mount.opener[0], true
	if p.recipe == "snap" {
		props.NoScroll = true
		props.Footer = drawerSourceFooter(c, open, "", "Close", control.Default, nil)
		overlay.Drawer(c, open, props, func() { drawerSourceBlock(c, true, false, 0) })
		return
	}
	overlay.Drawer(c, open, props, func() {
		for i := range 16 {
			ui.Box(c.Key(i)).FillWidth().Height(48).Shrink(0).Background(theme.TokensOf(c).Muted).AccessHidden(true)
		}
	})
}

func (p *drawerCompositionPreviewState) sequentialSnaps(c *ui.Context, mount *drawerSourceMount) {
	open, opener := &mount.open[0], &mount.opener[0]
	if control.Button(c, tr(c, "Open sequential drawer"), control.ButtonProps{Variant: control.Outline}).Bind(opener).Clicked() {
		*open = true
	}
	props := drawerSourceProps(c, overlay.Bottom, tr(c, "Sequential snaps"), "", 0)
	props.SnapPoints = []overlay.DrawerSnapPoint{{Fraction: .32}, {Fraction: .57}, {Fraction: .86}}
	props.ActiveSnap, props.ReturnFocus, props.HandleOnly = &mount.snap, opener, true
	props.SnapToSequentialPoints = !mount.projectSnaps
	heading := props.Header
	props.Header = func() {
		heading()
		control.Switch(c, &mount.projectSnaps, control.SwitchProps{Label: tr(c, "Momentum projection")})
		if control.Button(c, tr(c, "Close"), control.ButtonProps{Variant: control.Outline}).Clicked() {
			*open = false
		}
	}
	overlay.Drawer(c, open, props, nil)
}

func (p *drawerCompositionPreviewState) swipeOpen(c *ui.Context, mount *drawerSourceMount) {
	open, opener := &mount.open[0], &mount.opener[0]
	t := theme.TokensOf(c)
	ui.Column(c).Width(380).MaxWidthPercent(100).Height(152).Padding(16, 100, 16, 16).
		Justify(ui.Center).AlignItems(ui.Start).Gap(12).Radius(t.RadiusLG()).Background(t.Muted).Clip().Children(func() {
		ui.Text(c, tr(c, "Drag inward from the marked edge.")).FontSize(13).Wrap()
		if control.Button(c, tr(c, "Open edge drawer"), control.ButtonProps{Variant: control.Outline}).Bind(opener).Clicked() {
			*open = true
		}
		overlay.DrawerSwipeArea(c, open, overlay.DrawerSwipeAreaProps{Side: overlay.Right, Thickness: 82}).
			Column().Center().Background(t.Accent).Children(func() {
			ui.Text(c, tr(c, "Swipe here")).FontSize(12).TextColor(t.AccentForeground).PassThrough()
		})
	})
	props := drawerSourceProps(c, overlay.Right, tr(c, "Edge drawer"), "", 250)
	props.NonModal, props.ReturnFocus = true, opener
	props.Footer = drawerSourceFooter(c, open, "", tr(c, "Close"), control.Outline, nil)
	overlay.Drawer(c, open, props, nil)
}

func (p *drawerCompositionPreviewState) indentEffect(c *ui.Context, mount *drawerSourceMount) {
	open, opener := &mount.open[0], &mount.opener[0]
	t := theme.TokensOf(c)
	ui.Column(c).Width(420).MaxWidthPercent(100).Height(152).Radius(t.RadiusLG()).Clip().Children(func() {
		overlay.DrawerProvider(c, func() {
			overlay.DrawerIndentBackground(c).Background(t.Muted)
			overlay.DrawerIndent(c, overlay.DrawerIndentProps{}, func() {
				if control.Button(c, tr(c, "Open notifications drawer"), control.ButtonProps{Variant: control.Outline}).Bind(opener).Clicked() {
					*open = true
				}
			}).Fill().Center().Background(t.Card).Role(ui.RoleGroup).Label(tr(c, "Drawer preview page"))
			props := drawerSourceProps(c, overlay.Bottom, tr(c, "Notifications"), tr(c, "You're all caught up."), 0)
			props.NonModal, props.ShowSwipeHandle, props.ReturnFocus = true, true, opener
			props.Footer = drawerSourceFooter(c, open, "", tr(c, "Close"), control.Outline, nil)
			overlay.Drawer(c, open, props, nil)
		})
	})
}

func (p *drawerCompositionPreviewState) nested(c *ui.Context, mount *drawerSourceMount) {
	side, mobile := drawerResponsiveSide(c)
	if p.recipe == "create-nested" {
		ui.Row(c).Gap(8).Wrap().Justify(ui.Center).Children(func() {
			for i, option := range drawerSourceSides {
				if control.Button(c.Key(i), option.label, control.ButtonProps{Variant: control.Outline}).Bind(&mount.opener[i]).Clicked() {
					mount.open[0], mount.active = true, i
				}
			}
		})
		side = drawerSourceSides[mount.active].side
	} else {
		drawerSourceTrigger(c, "Open Drawer", control.Secondary, &mount.opener[0], &mount.open[0])
	}
	p.drawerLevel(c, mount, side, mobile, 0, &mount.opener[mount.active])
}

func (p *drawerCompositionPreviewState) drawerLevel(c *ui.Context, mount *drawerSourceMount, side overlay.Placement, mobile bool, level int, returnFocus *ui.Handle) {
	create := p.recipe == "create-nested"
	titles := [...]string{"Drawer", "Nested Drawer", "Third Drawer", "Fourth Drawer"}
	descriptions := [...]string{"Open another drawer from the same direction.", "The parent drawer stays mounted behind this one.",
		"Two drawers are stacked behind this one.", "This is the frontmost drawer in the stack."}
	opener := [...]string{"", "Open Nested Drawer", "Open Third Drawer", "Open Fourth Drawer"}
	last := 3
	bodyHeight := float32(0)
	if mobile {
		width, _ := c.Size()
		bodyHeight = max(1, (width-32)*9/16)
	}
	if create {
		last = 2
		titles[0] = drawerSourceSides[mount.active].label + " drawer"
		titles[1], titles[2] = "Nested drawer", "Third drawer"
		opener[1], opener[2] = "Open nested drawer", "Open third drawer"
		descriptions[2] = descriptions[3]
		if side == overlay.Top || side == overlay.Bottom {
			bodyHeight = 320
		}
	}
	props := drawerSourceProps(c, side, titles[level], descriptions[level], 0)
	open := &mount.open[level]
	props.NoScroll, props.ReturnFocus = true, returnFocus
	props.ShowSwipeHandle = mobile && !create || create && level == 0
	props.Footer = func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if level < last {
				variant := control.Outline
				if create {
					variant = control.Default
				}
				next := &mount.child[level]
				if control.Button(c, opener[level+1], control.ButtonProps{Variant: variant}).FillWidth().Bind(next).Clicked() {
					mount.open[level+1] = true
				}
				p.drawerLevel(c.Key(level+1), mount, side, mobile, level+1, next)
			}
			if control.Button(c, "Close", control.ButtonProps{Variant: control.Outline}).FillWidth().Clicked() {
				*open = false
			}
		})
	}
	overlay.Drawer(c, open, props, func() { drawerSourceBlock(c, false, false, bodyHeight) })
}

var drawerSourceDeliveries = [...]struct{ key, label, detail string }{
	{"asap", "Standard delivery", "25–35 min · Driver assigned now"},
	{"5-00", "5:00 PM – 5:15 PM", "Prep starts at 4:45 PM"},
	{"5-30", "5:30 PM – 5:45 PM", "Good if you're heading home"},
	{"6-00", "6:00 PM – 6:15 PM", "Most popular · High demand"},
	{"6-30", "6:30 PM – 6:45 PM", "Last slot before kitchen closes"},
}

func (p *drawerCompositionPreviewState) deliveryDrawer(c *ui.Context, mount *drawerSourceMount) {
	open := &mount.open[0]
	drawerSourceTrigger(c, "Open Drawer", control.Secondary, &mount.opener[0], open)
	side, mobile := drawerResponsiveSide(c)
	props := drawerSourceProps(c, side, "Pick a delivery time", "We'll prepare your order as soon as possible.", 0)
	props.ReturnFocus, props.ShowSwipeHandle = &mount.opener[0], mobile
	props.Footer = drawerSourceFooter(c, open, "Confirm Delivery Time", "Cancel", control.Outline, func() {
		for _, slot := range drawerSourceDeliveries {
			if p.delivery == slot.key {
				*open = false
				overlay.Toast(c, ui.Toast{Title: "Delivery time confirmed", Description: slot.label})
				break
			}
		}
	})
	overlay.Drawer(c, open, props, func() {
		ui.RadioGroup(c, func() {
			for _, slot := range drawerSourceDeliveries {
				control.FieldWith(c.Key(slot.key), control.FieldProps{Orientation: control.FieldHorizontal}, func(field *control.FieldScope) {
					field.Label(c, control.FieldLabelProps{Label: slot.label, Choice: true, Selected: p.delivery == slot.key}, func() {
						ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(12).Children(func() {
							field.Content(c, func() {
								ui.Row(c).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
									control.FieldTitle(c, slot.label)
									if slot.key == "asap" {
										display.Badge(c, "Fastest", display.BadgeSecondary)
									}
								})
								field.Description(c, slot.detail)
							}).Grow(1)
							field.Control(c, func() ui.Element {
								return control.RadioWith(c, &p.delivery, slot.key, "", control.RadioProps{})
							})
						})
					})
				})
			}
		}).FillWidth().MinWidth(0).Gap(8).Role(ui.RoleRadioGroup).Label("Delivery times").FocusGroup(ui.Vertical)
	})
}

func (p *drawerCompositionPreviewState) responsive(c *ui.Context, mount *drawerSourceMount) {
	open, opener := &mount.open[0], &mount.opener[0]
	drawerSourceTrigger(c, "Edit Profile", control.Outline, opener, open)
	name, description := "Edit profile", drawerSourceProfile
	form := func() {
		ui.Column(c).FillWidth().Gap(24).Children(func() {
			modalSourceField(c.Key("email"), "Email", &p.email)
			modalSourceField(c.Key("username"), "Username", &p.username)
			if control.Button(c, "Save changes", control.ButtonProps{}).FillWidth().Clicked() {
				p.savedEmail, p.savedUsername = strings.TrimSpace(p.email), p.username
				p.saved = true
				*open = false
			}
		})
	}
	if _, mobile := drawerResponsiveSide(c); mobile {
		props := drawerSourceProps(c, overlay.Bottom, name, description, 0)
		props.ReturnFocus = opener
		overlay.Drawer(c.Key("compact"), open, props, form)
	} else {
		overlay.Dialog(c.Key("wide"), open, overlay.DialogProps{Title: name, Description: description, Width: 425, ReturnFocus: opener}, form)
	}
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

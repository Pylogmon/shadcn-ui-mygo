package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/icons/material/outlined"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// Only application values survive configuration/page changes. All native
// elements, disclosure scopes and builders belong to the current frame.
type disclosureCompositionPreviewState struct {
	sourceRecipePicker
	action                             *ui.Signal[string]
	accordionRecipe, collapsibleRecipe string
	opens                              map[string]*ui.Signal[bool]
	accordionKeys                      map[string]*ui.Signal[[]string]
	radius                             [4]*ui.Signal[string]
	radiusEditors                      [4]*ui.TextInputElement
	treeTab                            *ui.Signal[string]
	selectedFile                       string
}

var disclosureCompositionRecipes = []control.Option{
	{Value: "settings", Label: "Radius settings"},
	{Value: "tree", Label: "File tree"},
	{Value: "order", Label: "Order details"},
	{Value: "product", Label: "Product details"},
	{Value: "collapsible-rtl", Label: "Translated order"},
	{Value: "accordion-demo", Label: "Shipping questions"},
	{Value: "accordion-basic", Label: "Account questions"},
	{Value: "accordion-borders", Label: "Joined billing questions"},
	{Value: "accordion-multiple", Label: "Preference questions"},
	{Value: "accordion-disabled", Label: "Disabled account question"},
	{Value: "accordion-card", Label: "Subscription card"},
	{Value: "accordion-rtl", Label: "Translated account questions"},
	{Value: "create-basic", Label: "Create: Basic accordion"},
	{Value: "create-multiple", Label: "Create: Long multiple accordion"},
	{Value: "create-borders", Label: "Create: Separate borders"},
	{Value: "create-card", Label: "Create: Subscription card"},
	{Value: "create-disabled", Label: "Create: Disabled accordion"},
}

func (p *disclosureCompositionPreviewState) initialize() {
	if p.opens != nil {
		return
	}
	p.recipe, p.language, p.treeTab, p.action = ui.NewSignal("settings"), ui.NewSignal("ar"), ui.NewSignal("explorer"), ui.NewSignal("")
	p.translated = func(recipe string) bool { return strings.HasSuffix(recipe, "-rtl") }
	p.accordionRecipe, p.collapsibleRecipe = "accordion-demo", "settings"
	p.opens = map[string]*ui.Signal[bool]{}
	p.accordionKeys = map[string]*ui.Signal[[]string]{}
	for i := range p.radius {
		p.radius[i] = ui.NewSignal("0")
	}
}

func (p *disclosureCompositionPreviewState) showFamily(accordion bool) {
	p.initialize()
	if accordion {
		p.recipe.Set(p.accordionRecipe)
	} else {
		p.recipe.Set(p.collapsibleRecipe)
	}
}

func (p *disclosureCompositionPreviewState) open(key string, initial bool) *ui.Signal[bool] {
	if v := p.opens[key]; v != nil {
		return v
	}
	v := initial
	signal := ui.NewSignal(v)
	p.opens[key] = signal
	return signal
}

func (p *disclosureCompositionPreviewState) view(h *desktop.Host, native bool) {
	p.initialize()
	ui.Watch(p.recipe.Get, func(recipe, _ string) {
		if strings.HasPrefix(recipe, "accordion-") || strings.HasPrefix(recipe, "create-") {
			p.accordionRecipe = recipe
		} else {
			p.collapsibleRecipe = recipe
		}
	})
	display.CardWith(display.CardProps{Label: tr("Disclosure compositions"), Size: display.CardSmall}, display.CardSlots{
		Title: tr("Disclosure compositions"), Description: tr("Independent triggers, persistent drafts and source question groups."),
		Content: func() {
			p.sourceRecipePicker.content(h, native, "disclosure-composition", "Disclosure configuration", "Disclosure language", disclosureCompositionRecipes, func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(p.draw)
			})
			label := func() string { return tr(p.action.Get()) }
			ui.Show(func() bool { return p.action.Get() != "" }, func() {
				ui.Text(label).Style(style.FontSize(13)).Role(ui.RoleStatus).Label(label)
			})
		},
	})
}

func (p *disclosureCompositionPreviewState) draw() {
	switch signalField(&p.recipe).Peek() {
	case "settings":
		p.settings()
	case "tree":
		p.fileTree()
	case "order", "collapsible-rtl":
		p.order()
	case "product":
		p.product()
	default:
		p.accordion()
	}
}

func disclosureIcon(icon *ui.SVG, size float32) ui.Element {
	return material.Icon(icon, material.Props{Size: size}).Style(style.NoShrink(true)).AccessHidden(true).IgnoreInput(true)
}

func (p *disclosureCompositionPreviewState) settings() {
	open := p.open("settings", false)
	display.CardWith(display.CardProps{Label: tr("Radius settings card"), Size: display.CardSmall}, display.CardSlots{
		Title: tr("Radius"), Description: tr("Set the corner radius of the element."),
		Content: func() {

			display.CollapsibleRoot(open, display.CollapsibleRootProps{Label: tr("Radius settings")}, func(s *display.CollapsibleScope) {
				ui.Column().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Grow(1), style.MinWidth(0), style.Gap(8)).Children(func() {
					for i, label := range []string{"Radius X", "Radius Y"} {
						control.Input(signalField(&p.radius[i]), control.InputProps{Label: tr(label), Placeholder: "0", Editor: &p.radiusEditors[i]}).Key(label).Style(style.Width(style.Fill), style.MinWidth(0))
					}
					// This panel is declared before the independent trigger. It shares
					// the two-column input grid without turning an editor into a button.
					parts := s.Content(display.CollapsibleContentProps{Label: tr("Additional radius values"), MountClosed: true}, func() {

						for i, label := range []string{"Expanded Radius X", "Expanded Radius Y"} {
							control.Input(signalField(&p.radius[i+2]), control.InputProps{Label: tr(label), Placeholder: "0", Editor: &p.radiusEditors[i+2]}).Key(label).Style(style.Width(style.Fill), style.MinWidth(0))
						}
					})
					parts.Root.Style(style.ColumnSpan(2))
					parts.Content.Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Gap(8))
				})
				s.Trigger(display.CollapsibleTriggerProps{Label: tr("Expand radius settings"), Style: func(tr ui.Element) {
					control.StyleButton(tr, "", control.ButtonProps{Variant: control.Outline, Size: control.Icon})
				}}, func() {
					ui.DynamicOn(s.Open, func(expanded bool) {
						icon := outlined.OpenInFull()
						if expanded {
							icon = outlined.CloseFullscreen()
						}
						disclosureIcon(icon, 16)
					})
				})
			}).Style(style.Direction(style.Horizontal), style.Align(style.Start), style.Gap(8))
		},
	}).Style(style.MaxWidth(320))
}

func (p *disclosureCompositionPreviewState) product() {
	open := p.open("product", false)
	display.CardWith(display.CardProps{Label: tr("Product details card")}, display.CardSlots{Content: func() {
		t := theme.TokensOf()
		root := display.CollapsibleRoot(open, display.CollapsibleRootProps{Label: tr("Product details")}, func(s *display.CollapsibleScope) {
			s.Trigger(display.CollapsibleTriggerProps{Label: tr("Product details"), Style: func(tr ui.Element) {
				control.StyleButton(tr, "", control.ButtonProps{Variant: control.Ghost}).Style(style.Width(style.Fill), style.Justify(style.Start))
			}}, func() {
				ui.Text(tr("Product details")).Style(style.Grow(1))
				disclosureIcon(outlined.KeyboardArrowDown(), 16).Style(style.Rotate(func() float64 { return float64(180 * s.Progress()) }))
			})
			parts := s.Content(display.CollapsibleContentProps{}, func() {
				ui.Text(tr("This panel can be expanded or collapsed to reveal additional content.")).Style(style.FontSize(14), style.LineHeight(1.5))
				control.Button(tr("Learn More"), control.ButtonProps{Size: control.ExtraSmall}).OnClick(func() {
					p.action.Set("Local product details preview")
				})
			})
			parts.Content.Style(style.Padding(0, 10, 10, 10), style.Gap(8), style.Align(style.Start))
		})
		root.Style(style.Radius(t.RadiusMD()), style.When(open, style.Background(t.Muted)))
	}}).Style(style.MaxWidth(384))
}

type disclosureOrderWords struct{ order, status, shipped, shipping, address, items, description string }

func (p *disclosureCompositionPreviewState) order() {
	c := ui.Current()
	w := disclosureOrderWords{"Order #4189", "Status", "Shipped", "Shipping address", "100 Market St, San Francisco", "Items", "2x Studio Headphones"}
	direction := c.Direction()
	if signalField(&p.recipe).Peek() == "collapsible-rtl" {
		direction = childDirection(signalField(&p.language).Peek())
		if signalField(&p.language).Peek() == "ar" {
			w = disclosureOrderWords{"الطلب #4189", "الحالة", "تم الشحن", "عنوان الشحن", "100 Market St, San Francisco", "العناصر", "2x سماعات الاستوديو"}
		} else if signalField(&p.language).Peek() == "he" {
			w = disclosureOrderWords{"הזמנה #4189", "סטטוס", "נשלח", "כתובת משלוח", "100 Market St, San Francisco", "פריטים", "2x אוזניות סטודיו"}
		}
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(350)).Direction(direction).Children(func() {
		t := theme.TokensOf()
		display.CollapsibleRoot(p.open(signalField(&p.recipe).Peek(), false), display.CollapsibleRootProps{Label: tr(w.order)}, func(s *display.CollapsibleScope) {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Gap(16), style.Padding(0, 16, 0, 16), style.Align(style.Center)).Children(func() {
				ui.Text(w.order).Style(style.FontSize(14), style.FontWeight(600))
				s.Trigger(display.CollapsibleTriggerProps{Label: tr("Toggle order details"), Style: func(tr ui.Element) {
					control.StyleButton(tr, "", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall})
				}}, func() { disclosureIcon(outlined.UnfoldMore(), 16) })
			})
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Gap(8), style.Radius(t.RadiusMD()), style.BorderWidth(1), style.BorderColor(t.Border), style.Padding(8, 16)).Children(func() {
				ui.Text(tr(w.status)).Style(style.FontSize(14), style.TextColor(t.MutedForeground))
				ui.Text(w.shipped).Style(style.FontSize(14), style.FontWeight(500))
			})
			parts := s.Content(display.CollapsibleContentProps{Label: tr("Order detail content")}, func() {
				for _, row := range [][2]string{{w.shipping, w.address}, {w.items, w.description}} {
					ui.Column().Style(style.Width(style.Fill), style.Radius(t.RadiusMD()), style.BorderWidth(1), style.BorderColor(t.Border), style.Padding(8, 16)).Children(func() {
						ui.Text(row[0]).Style(style.FontSize(14), style.FontWeight(500))
						ui.Text(row[1]).Style(style.FontSize(14), style.TextColor(t.MutedForeground))
					})
				}
			})
			parts.Content.Style(style.Gap(8))
		}).Style(style.Gap(8))
	})
}

type disclosureTreeNode struct {
	name     string
	children []disclosureTreeNode
}

var disclosureFiles = []disclosureTreeNode{
	{"components", []disclosureTreeNode{{"ui", []disclosureTreeNode{{name: "button.tsx"}, {name: "card.tsx"}, {name: "dialog.tsx"}, {name: "input.tsx"}, {name: "select.tsx"}, {name: "table.tsx"}}}, {name: "login-form.tsx"}, {name: "register-form.tsx"}}},
	{"lib", []disclosureTreeNode{{name: "utils.ts"}, {name: "cn.ts"}, {name: "api.ts"}}},
	{"hooks", []disclosureTreeNode{{name: "use-media-query.ts"}, {name: "use-debounce.ts"}, {name: "use-local-storage.ts"}}},
	{"types", []disclosureTreeNode{{name: "index.d.ts"}, {name: "api.d.ts"}}},
	{"public", []disclosureTreeNode{{name: "favicon.ico"}, {name: "logo.svg"}, {name: "images"}}},
	{name: "app.tsx"}, {name: "layout.tsx"}, {name: "globals.css"}, {name: "package.json"}, {name: "tsconfig.json"}, {name: "README.md"}, {name: ".gitignore"},
}

func (p *disclosureCompositionPreviewState) fileTree() {
	display.CardWith(display.CardProps{Label: tr("Source file explorer"), Size: display.CardSmall, Spacing: 16}, display.CardSlots{
		Header: func() {
			navigation.TabsRoot(signalField(&p.treeTab), navigation.TabsRootProps{Label: tr("Explorer view")}, func() {
				navigation.TabsList(navigation.TabsListProps{}, func() {
					navigation.TabsTrigger("explorer", navigation.TabsTriggerProps{Label: tr("Explorer")}).Style(style.Grow(1))
					navigation.TabsTrigger("settings", navigation.TabsTriggerProps{Label: tr("Outline")}).Style(style.Grow(1))
				}).Style(style.Width(style.Fill))
			}).Style(style.Width(style.Fill))
		},
		Content: func() { p.tree("", disclosureFiles) },
	}).Style(style.MaxWidth(256), style.Gap(8))
}

func (p *disclosureCompositionPreviewState) tree(parent string, nodes []disclosureTreeNode) {

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
		for _, node := range nodes {
			path := node.name
			if parent != "" {
				path = parent + "/" + node.name
			}
			if node.children == nil {
				control.Button(node.name, control.ButtonProps{Label: tr("Open ") + path, Variant: control.Link, Size: control.Small, Icon: outlined.Description()}).Key(path).Style(style.Width(style.Fill), style.Justify(style.Start), style.Gap(8), style.TextColor(theme.TokensOf().Foreground)).OnClick(func() {
					p.selectedFile = path
					p.action.Set("Local file preview: " + path)
				})
				continue
			}
			display.CollapsibleRoot(p.open("tree:"+path, false), display.CollapsibleRootProps{Label: tr("Folder ") + path}, func(s *display.CollapsibleScope) {
				s.Trigger(display.CollapsibleTriggerProps{Label: tr("Folder ") + path, Style: func(tr ui.Element) {
					control.StyleButton(tr, "", control.ButtonProps{Variant: control.Ghost, Size: control.Small}).Style(style.Width(style.Fill), style.Justify(style.Start), style.Gap(8))
				}}, func() {
					current := ui.Current()
					icon := disclosureIcon(outlined.ChevronRight(), 16)
					if current.Direction() == ui.RightToLeft {
						icon.Style(style.Rotate(func() float64 { return float64(180 - 90*s.Progress()) }))
					} else {
						icon.Style(style.Rotate(func() float64 { return float64(90 * s.Progress()) }))
					}
					disclosureIcon(outlined.Folder(), 16)
					ui.Text(node.name).Style(style.MinWidth(0))
				})
				parts := s.Content(display.CollapsibleContentProps{}, func() { p.tree(path, node.children) })
				parts.Root.Style(style.Margin(4, 0, 0, 0), style.PaddingStart(20))
			}).Key(path)
		}
	})
}

type disclosureQuestion struct {
	key, title                        string
	paragraphs                        []string
	disabled, annualLink, plansButton bool
}

func (p *disclosureCompositionPreviewState) accordion() {
	c := ui.Current()
	recipe := signalField(&p.recipe).Peek()
	questions := disclosureQuestions[recipe]
	direction := c.Direction()
	if recipe == "accordion-rtl" {
		questions = disclosureTranslations[signalField(&p.language).Peek()]
		direction = childDirection(signalField(&p.language).Peek())
	}
	openKeys := p.accordionKeys[recipe]
	if openKeys == nil {
		initial := map[string]string{"accordion-demo": "shipping", "accordion-basic": "item-1", "accordion-borders": "billing", "accordion-multiple": "notifications", "accordion-card": "plans", "accordion-rtl": "item-1", "create-card": "plans"}[recipe]
		var keys []string
		if initial != "" {
			keys = []string{initial}
		}
		openKeys = newSignalValue(keys)
		p.accordionKeys[recipe] = openKeys
	}
	width := float32(512)
	if recipe == "accordion-card" {
		width = 384
	} else if recipe == "accordion-rtl" {
		width = 448
	}
	build := func() {

		t := theme.TokensOf()
		props := display.AccordionProps{OpenKeys: openKeys, Single: recipe != "accordion-multiple" && recipe != "create-multiple" && recipe != "create-card", Bordered: recipe == "create-borders", TabOnly: true}
		for _, question := range questions {
			props.Items = append(props.Items, display.AccordionItem{Key: question.key, Title: tr(question.title), Disabled: question.disabled, Content: func() {
				ui.Column().Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
					for index, paragraph := range question.paragraphs {
						if question.annualLink && index == 1 {
							ui.RichText(func() {
								ui.Link(tr("Annual billing is available"), "").
									Style(style.TextColor(t.Foreground), style.Underline(true), style.UnderlineOffset(3)).
									OnClick(func() { p.action.Set("Local annual-billing information") })
								ui.Text(strings.TrimPrefix(paragraph, "Annual billing is available"))
							}).Style(style.Width(style.Fill))
						} else {
							ui.Text(paragraph)
						}
					}
					if question.plansButton {
						control.Button(tr("View plans"), control.ButtonProps{Size: control.Small, Icon: outlined.NorthEast()}).Style(style.AlignSelf(style.Start)).OnClick(func() {
							p.action.Set("Local subscription-plan preview")
						})
					}
				})
			}})
		}
		if recipe == "accordion-borders" || recipe == "create-disabled" {
			props.StyleItem = func(parts display.AccordionItemParts) {
				parts.Trigger.Style(style.Padding(0, 16, 0, 16))
				if parts.Content.Valid() {
					parts.Content.Style(style.Padding(0, 16, 0, 16))
				}
				if recipe == "create-disabled" {
					parts.Root.Style(style.Padding(4))
					parts.Root.Style(style.When(parts.Open, style.Background(t.Muted.Alpha(.5))))
				}
			}
		}
		root := display.Accordion(props).Key(recipe).Style(style.Width(style.Fill), style.MinWidth(0))
		if recipe == "accordion-borders" || recipe == "create-disabled" {
			root.Style(style.BorderWidth(1), style.BorderColor(t.Border), style.Radius(t.RadiusLG()), style.Overflow(style.Clip))
		}
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(width)).Direction(direction).Children(func() {
		if recipe == "accordion-card" || recipe == "create-card" {
			description := "Common questions about your account, plans, payments and cancellations."
			if recipe == "create-card" {
				description = "Common questions about your account, plans, and payments"
			}
			card := display.CardWith(display.CardProps{Label: tr("Subscription & Billing")}, display.CardSlots{Title: tr("Subscription & Billing"), Description: tr(description), Content: build})
			if recipe == "create-card" {
				card.Style(style.Gap(16))
			}
		} else {
			build()
		}
	})
}

// Example questions adapted from shadcn/ui.
var disclosureQuestions = map[string][]disclosureQuestion{
	"accordion-basic": {
		{key: "item-1", title: "How do I reset my password?", paragraphs: []string{"Click on 'Forgot Password' on the login page, enter your email address, and we'll send you a link to reset your password. The link will expire in 24 hours."}},
		{key: "item-2", title: "Can I change my subscription plan?", paragraphs: []string{"Yes, you can upgrade or downgrade your plan at any time from your account settings. Changes will be reflected in your next billing cycle."}},
		{key: "item-3", title: "What payment methods do you accept?", paragraphs: []string{"We accept all major credit cards, PayPal, and bank transfers. All payments are processed securely through our payment partners."}},
	},
	"accordion-borders": {
		{key: "billing", title: "How does billing work?", paragraphs: []string{"We offer monthly and annual subscription plans. Billing is charged at the beginning of each cycle, and you can cancel anytime. All plans include automatic backups, 24/7 support, and unlimited team members."}},
		{key: "security", title: "Is my data secure?", paragraphs: []string{"Yes. We use end-to-end encryption, SOC 2 Type II compliance, and regular third-party security audits. All data is encrypted at rest and in transit using industry-standard protocols."}},
		{key: "integration", title: "What integrations do you support?", paragraphs: []string{"We integrate with 500+ popular tools including Slack, Zapier, Salesforce, HubSpot, and more. You can also build custom integrations using our REST API and webhooks."}},
	},
	"accordion-multiple": {
		{key: "notifications", title: "Notification Settings", paragraphs: []string{"Manage how you receive notifications. You can enable email alerts for updates or push notifications for mobile devices."}},
		{key: "privacy", title: "Privacy & Security", paragraphs: []string{"Control your privacy settings and security preferences. Enable two-factor authentication, manage connected devices, review active sessions, and configure data sharing preferences. You can also download your data or delete your account."}},
		{key: "billing", title: "Billing & Subscription", paragraphs: []string{"View your current plan, payment history, and upcoming invoices. Update your payment method, change your subscription tier, or cancel your subscription."}},
	},
	"accordion-card": {
		{key: "plans", title: "What subscription plans do you offer?", paragraphs: []string{"We offer three subscription tiers: Starter ($9/month), Professional ($29/month), and Enterprise ($99/month). Each plan includes increasing storage limits, API access, priority support, and team collaboration features."}},
		{key: "billing", title: "How does billing work?", paragraphs: []string{"Billing occurs automatically at the start of each billing cycle. We accept all major credit cards, PayPal, and ACH transfers for enterprise customers. You'll receive an invoice via email after each payment."}},
		{key: "cancel", title: "How do I cancel my subscription?", paragraphs: []string{"You can cancel your subscription anytime from your account settings. There are no cancellation fees or penalties. Your access will continue until the end of your current billing period."}},
	},
	"create-basic": {
		{key: "item-1", title: "Is it accessible?", paragraphs: []string{"Yes. It adheres to the WAI-ARIA design pattern."}},
		{key: "item-2", title: "Is it styled?", paragraphs: []string{"Yes. It comes with default styles that matches the other components' aesthetic."}},
		{key: "item-3", title: "Is it animated?", paragraphs: []string{"Yes. It's animated by default, but you can disable it if you prefer."}},
	},
	"create-multiple": {
		{key: "item-1", title: "What are the key considerations when implementing a comprehensive enterprise-level authentication system?", paragraphs: []string{"Implementing a robust enterprise authentication system requires careful consideration of multiple factors. This includes secure password hashing and storage, multi-factor authentication (MFA) implementation, session management, OAuth2 and SSO integration, regular security audits, rate limiting to prevent brute force attacks, and maintaining detailed audit logs. Additionally, you'll need to consider scalability, performance impact, and compliance with relevant data protection regulations such as GDPR or HIPAA."}},
		{key: "item-2", title: "How does modern distributed system architecture handle eventual consistency and data synchronization across multiple regions?", paragraphs: []string{"Modern distributed systems employ various strategies to maintain data consistency across regions. This often involves using techniques like CRDT (Conflict-Free Replicated Data Types), vector clocks, and gossip protocols. Systems might implement event sourcing patterns, utilize message queues for asynchronous updates, and employ sophisticated conflict resolution strategies. Popular solutions like Amazon's DynamoDB and Google's Spanner demonstrate different approaches to solving these challenges, balancing between consistency, availability, and partition tolerance as described in the CAP theorem."}},
	},
	"create-borders": {
		{key: "billing", title: "How does billing work?", paragraphs: []string{"We offer monthly and annual subscription plans. Billing is charged at the beginning of each cycle, and you can cancel anytime. All plans include automatic backups, 24/7 support, and unlimited team members. There are no hidden fees or setup costs."}},
		{key: "security", title: "Is my data secure?", paragraphs: []string{"Yes. We use end-to-end encryption, SOC 2 Type II compliance, and regular third-party security audits. All data is encrypted at rest and in transit using industry-standard protocols. We also offer optional two-factor authentication and single sign-on for enterprise customers."}},
		{key: "integration", title: "What integrations do you support?", paragraphs: []string{"We integrate with 500+ popular tools including Slack, Zapier, Salesforce, HubSpot, and more. You can also build custom integrations using our REST API and webhooks.", "Our API documentation includes code examples in 10+ programming languages."}},
	},
	"create-card": {
		{key: "plans", title: "What subscription plans do you offer?", paragraphs: []string{"We offer three subscription tiers: Starter ($9/month), Professional ($29/month), and Enterprise ($99/month). Each plan includes increasing storage limits, API access, priority support, and team collaboration features.", "Annual billing is available with a 20% discount. All plans include a 14-day free trial with no credit card required."}, annualLink: true, plansButton: true},
		{key: "billing", title: "How does billing work?", paragraphs: []string{"Billing occurs automatically at the start of each billing cycle. We accept all major credit cards, PayPal, and ACH transfers for enterprise customers.", "You'll receive an invoice via email after each payment. You can update your payment method or billing information anytime in your account settings. Failed payments will trigger automated retry attempts and email notifications."}},
		{key: "upgrade", title: "Can I upgrade or downgrade my plan?", paragraphs: []string{"Yes, you can change your plan at any time. When upgrading, you'll be charged a prorated amount for the remainder of your billing cycle and immediately gain access to new features.", "When downgrading, the change takes effect at the end of your current billing period, and you'll retain access to premium features until then. No refunds are provided for downgrades."}},
		{key: "cancel", title: "How do I cancel my subscription?", paragraphs: []string{"You can cancel your subscription anytime from your account settings. There are no cancellation fees or penalties. Your access will continue until the end of your current billing period.", "After cancellation, your data is retained for 30 days in case you want to reactivate. You can export all your data before or after canceling. We'd love to hear your feedback about why you're leaving."}},
		{key: "refund", title: "What is your refund policy?", paragraphs: []string{"We offer a 30-day money-back guarantee for new subscriptions. If you're not satisfied within the first 30 days, contact our support team for a full refund.", "After 30 days, we don't provide refunds for partial billing periods, but you can cancel anytime to avoid future charges. Enterprise customers have custom refund terms outlined in their contracts."}},
	},
	"create-disabled": {
		{key: "item-1", title: "Can I access my account history?", paragraphs: []string{"Yes, you can view your complete account history including all transactions, plan changes, and support tickets in the Account History section of your dashboard."}},
		{key: "item-2", title: "Premium feature information", paragraphs: []string{"This section contains information about premium features. Upgrade your plan to access this content."}, disabled: true},
		{key: "item-3", title: "How do I update my email address?", paragraphs: []string{"You can update your email address in your account settings. You'll receive a verification email at your new address to confirm the change."}},
	},
	"accordion-demo": {
		{key: "shipping", title: "What are your shipping options?", paragraphs: []string{"We offer standard (5-7 days), express (2-3 days), and overnight shipping. Free shipping on international orders."}},
		{key: "returns", title: "What is your return policy?", paragraphs: []string{"Returns accepted within 30 days. Items must be unused and in original packaging. Refunds processed within 5-7 business days."}},
		{key: "support", title: "How can I contact customer support?", paragraphs: []string{"Reach us via email, live chat, or phone. We respond within 24 hours during business days."}},
	},
	"accordion-disabled": {
		{key: "item-1", title: "Can I access my account history?", paragraphs: []string{"Yes, you can view your complete account history including all transactions, plan changes, and support tickets in the Account History section of your dashboard."}},
		{key: "item-2", title: "Premium feature information", paragraphs: []string{"This section contains information about premium features. Upgrade your plan to access this content."}, disabled: true},
		{key: "item-3", title: "How do I update my email address?", paragraphs: []string{"You can update your email address in your account settings. You'll receive a verification email at your new address to confirm the change."}},
	},
}

var disclosureTranslations = map[string][]disclosureQuestion{
	"en": {
		{key: "item-1", title: "How do I reset my password?", paragraphs: []string{"Click on 'Forgot Password' on the login page, enter your email address, and we'll send you a link to reset your password."}},
		{key: "item-2", title: "Can I change my subscription plan?", paragraphs: []string{"Yes, you can upgrade or downgrade your plan at any time from your account settings. Changes will be reflected in your next billing cycle."}},
		{key: "item-3", title: "What payment methods do you accept?", paragraphs: []string{"We accept all major credit cards, PayPal, and bank transfers. All payments are processed securely through our payment partners."}},
	},
	"ar": {
		{key: "item-1", title: "كيف يمكنني إعادة تعيين كلمة المرور؟", paragraphs: []string{"انقر على 'نسيت كلمة المرور' في صفحة تسجيل الدخول، أدخل عنوان بريدك الإلكتروني، وسنرسل لك رابطًا لإعادة تعيين كلمة المرور. سينتهي صلاحية الرابط خلال 24 ساعة."}},
		{key: "item-2", title: "هل يمكنني تغيير خطة الاشتراك الخاصة بي؟", paragraphs: []string{"نعم، يمكنك ترقية أو تخفيض خطتك في أي وقت من إعدادات حسابك. ستظهر التغييرات في دورة الفوترة التالية."}},
		{key: "item-3", title: "ما هي طرق الدفع التي تقبلونها؟", paragraphs: []string{"نقبل جميع بطاقات الائتمان الرئيسية و PayPal والتحويلات المصرفية. تتم معالجة جميع المدفوعات بأمان من خلال شركاء الدفع لدينا."}},
	},
	"he": {
		{key: "item-1", title: "איך אני מאפס את הסיסמה שלי?", paragraphs: []string{"לחץ על 'שכחתי סיסמה' בעמוד ההתחברות, הזן את כתובת האימייל שלך, ונשלח לך קישור לאיפוס הסיסמה. הקישור יפוג תוך 24 שעות."}},
		{key: "item-2", title: "האם אני יכול לשנות את תוכנית המנוי שלי?", paragraphs: []string{"כן, אתה יכול לשדרג או להוריד את התוכנית שלך בכל עת מההגדרות של החשבון שלך. השינויים יבואו לידי ביטוי במחזור החיוב הבא."}},
		{key: "item-3", title: "אילו אמצעי תשלום אתם מקבלים?", paragraphs: []string{"אנו מקבלים כרטיסי אשראי, PayPal והעברות בנקאיות."}},
	},
}

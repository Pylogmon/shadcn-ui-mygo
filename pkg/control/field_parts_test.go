package control_test

import (
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

// The same live native workflow changes composition rather than mounting a
// matrix of synthetic fields. Every target remains a genuine editor/choice.
func TestFieldPartsComposeOrderedDescriptionsAndNativeChoiceCards(t *testing.T) {
	phase, width := ui.NewSignal("profile"), ui.NewSignal(float32(600))
	name, password, environment, cardNumber := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("kubernetes"), ui.NewSignal("")
	errors := ui.NewSignalFunc([]string{"Use eight characters", "Use a number", "Use eight characters"}, slices.Equal)
	disabled, switched, legendOnly, invalidOnly := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	sliderValue := ui.NewSignal(float64(30))
	var editor *ui.TextInputElement
	var expired *control.FieldScope
	var labelNode, descriptionNode, inputNode, cardNode, legendNode ui.Element

	r := ui.NewTester(func() {
		c := ui.Current()
		c.DisableAnimations()
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(20)).Children(func() {
			ui.DynamicOn(phase.Get, func(scene string) {
				switch scene {
				case "profile":
					control.FieldGroup(func() {
						control.FieldWith(control.FieldProps{Orientation: control.FieldResponsive, Required: true}, func(f *control.FieldScope) {
							expired = f
							f.Content(func() {
								labelNode = f.Label(control.FieldLabelProps{Text: "Name"}, nil)
								descriptionNode = f.Description("Provide your full name for identification")
							})
							inputNode = f.Control(func() ui.Element {
								return control.Input(name, control.InputProps{Editor: &editor}).Style(s.Grow(1))
							})
						})
					}).Style(s.Width(width.Get))
				case "password":
					control.FieldWith(control.FieldProps{ErrorsSource: func() control.FieldErrorProps { return control.FieldErrorProps{Errors: errors.Get()} }, DisabledSource: disabled.Get, InvalidSource: invalidOnly.Get}, func(f *control.FieldScope) {
						f.Label(control.FieldLabelProps{Label: "Password"}, func() {
							control.FieldTitle("Password")
							display.Badge("Recommended", display.BadgeSecondary)
						})
						descriptionNode = f.Description("Must be at least 8 characters long.")
						inputNode = f.Control(func() ui.Element {
							return control.InputGroup(control.InputGroupProps{Prefix: "#"}, func() ui.Element {
								return control.Input(password, control.InputProps{Password: true, Editor: &editor})
							})
						})
						f.Error()
						f.DescriptionWith("Review account security", func() {
							ui.Link("Review account security", "https://example.com/security")
						})
					})
				case "choice":
					ui.RadioGroup(func() {
						for _, option := range []struct{ value, title, description string }{
							{"kubernetes", "Kubernetes", "Run GPU workloads on a K8s cluster."},
							{"vm", "Virtual Machine", "Access a cluster to run GPU workloads."},
						} {
							control.FieldWith(control.FieldProps{DisabledSource: disabled.Get}, func(f *control.FieldScope) {
								card := f.Label(control.FieldLabelProps{Label: option.title, Choice: true, SelectedSource: func() bool { return environment.Get() == option.value }}, func() {
									ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
										f.Content(func() {
											control.FieldTitle(option.title)
											f.Description(option.description)
										})
										f.Control(func() ui.Element { return control.Radio(environment, option.value, "", false) })
									})
								})
								if option.value == "vm" {
									cardNode = card
								}
							})
						}
					}).Label("Compute Environment").Style(s.Gap(12)).FocusGroup(ui.Vertical)
					control.FieldWith(control.FieldProps{Orientation: control.FieldHorizontal}, func(f *control.FieldScope) {
						f.Content(func() {
							f.Label(control.FieldLabelProps{Text: "Multi-factor authentication"}, nil)
							f.Description("Verify your identity with another method")
						})
						f.Control(func() ui.Element { return control.Switch(switched, control.SwitchProps{}) })
					})
				case "slider":
					control.FieldWith(control.FieldProps{InvalidSource: invalidOnly.Get}, func(f *control.FieldScope) {
						f.Label(control.FieldLabelProps{Text: "Volume"}, nil)
						f.Control(func() ui.Element {
							return control.Slider(sliderValue, control.SliderProps{Label: "Volume", Min: 0, Max: 100, Step: 1})
						})
					})
				case "payment":
					control.FieldSetWith(control.FieldSetProps{DescriptionSource: func() string {
						if legendOnly.Get() {
							return ""
						}
						return "All transactions are secure and encrypted"
					}}, control.FieldSetSlots{
						Legend: func() ui.Element {
							e := control.FieldLegend("Payment Method", control.FieldLegendLabel)
							legendNode = e
							return e
						},
						Content: func() {
							control.FieldWith(control.FieldProps{}, func(f *control.FieldScope) {
								f.Label(control.FieldLabelProps{Text: "Card number"}, nil)
								inputNode = f.Control(func() ui.Element {
									return control.Input(cardNumber, control.InputProps{})
								})
							})
							control.FieldSeparator("Or continue with")
							control.Button("Pay locally", control.ButtonProps{})
						},
					})
				}
			})
		})
	}, 760, 520)
	r.Frame()
	labelBounds, descriptionBounds, inputBounds := labelNode.LayoutBounds(), descriptionNode.LayoutBounds(), inputNode.LayoutBounds()
	if inputBounds.X <= labelBounds.X+labelBounds.W || descriptionBounds.Y <= labelBounds.Y || descriptionBounds.X != labelBounds.X {
		t.Fatalf("wide responsive content did not group its label/description beside the editor: label=%+v description=%+v editor=%+v", labelBounds, descriptionBounds, inputBounds)
	}
	if err := r.Click("Name *"); err != nil {
		t.Fatal(err)
	}
	r.Type("Evil Rabbit")
	r.Key(0, ui.KeyLeft)
	width.Set(320)
	r.Frame()
	r.Frame()
	labelBounds, descriptionBounds, inputBounds = labelNode.LayoutBounds(), descriptionNode.LayoutBounds(), inputNode.LayoutBounds()
	anchor, caret := editor.TextSelection()
	if inputBounds.Y <= descriptionBounds.Y || inputBounds.X != labelBounds.X || !editor.Focused() || name.Get() != "Evil Rabbit" || anchor != 10 || caret != 10 {
		t.Fatalf("responsive stacking lost editor: label=%+v description=%+v input=%+v focused=%v name=%q selection=%d/%d", labelBounds, descriptionBounds, inputBounds, editor.Focused(), name.Get(), anchor, caret)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expired FieldScope remained usable")
			}
		}()
		expired.Description("Invalid")
	}()
	phase.Set("password")
	r.Frame()
	r.Frame()
	descriptionBounds, inputBounds = descriptionNode.LayoutBounds(), inputNode.LayoutBounds()
	a := errorAccess(t, r, ui.RoleTextField, "Password")
	if !a.Password || !a.Invalid || !slices.Contains(a.DescribedBy, "Must be at least 8 characters long.") || !slices.Contains(a.DescribedBy, "Review account security") || !slices.Equal(a.ErrorMessage, []string{"Use eight characters\nUse a number"}) || descriptionBounds.Y >= inputBounds.Y {
		t.Fatalf("rich label/pre-control description/errors did not reach the real password editor: %+v", a)
	}
	if err := r.Click("Password"); err != nil {
		t.Fatal(err)
	}
	r.Type("secret1")
	disabled.Set(true)
	r.Frame()
	if !errorAccess(t, r, ui.RoleTextField, "Password").Disabled {
		t.Fatal("field disabled state missed the editor inside InputGroup")
	}
	disabled.Set(false)
	errors.Set(nil)
	r.Frame()
	if errorAccess(t, r, ui.RoleTextField, "Password").Invalid || password.Get() != "secret1" {
		t.Fatal("clearing errors retained stale invalid metadata or replaced the password")
	}
	invalidOnly.Set(true)
	r.Frame()
	if !errorAccess(t, r, ui.RoleTextField, "Password").Invalid {
		t.Fatal("validation-only Invalid failed to reach the editor")
	}
	if _, ok := r.AccessByRole(ui.RoleAlert, ""); ok {
		t.Fatal("validation-only Invalid manufactured error text")
	}
	invalidOnly.Set(false)
	phase.Set("choice")
	r.Frame()
	r.Frame()
	cardBounds := cardNode.LayoutBounds()
	// Activate padding far below the small radio; the whole label is the hit
	// target, and native label forwarding must activate exactly one real radio.
	r.ClickAt(ui.Point{X: cardBounds.X + 24, Y: cardBounds.Y + cardBounds.H - 6})
	if environment.Get() != "vm" || !errorAccess(t, r, ui.RoleRadio, "Virtual Machine").Checked {
		t.Fatal("choice-card padding failed to activate its actual native radio")
	}
	r.Key(0, ui.KeyUp)
	if environment.Get() != "kubernetes" {
		t.Fatal("choice labels intercepted native radio-group keyboard navigation")
	}
	if err := r.Click("Multi-factor authentication"); err != nil {
		t.Fatal(err)
	}
	if !switched.Get() || !errorAccess(t, r, ui.RoleSwitch, "Multi-factor authentication").Checked {
		t.Fatal("horizontal Content label did not activate the real switch")
	}
	for _, node := range r.AccessAll() {
		if (node.Name == "Virtual Machine" || node.Name == "Kubernetes") && node.Focusable && node.Role != ui.RoleRadio {
			t.Fatal("choice label introduced another semantic choice or tab stop")
		}
	}
	disabled.Set(true)
	r.Frame()
	r.ClickAt(ui.Point{X: cardBounds.X + 24, Y: cardBounds.Y + cardBounds.H - 6})
	if environment.Get() != "kubernetes" {
		t.Fatal("disabled choice-card label activated its radio")
	}
	phase.Set("payment")
	disabled.Set(false)
	r.Frame()
	r.Frame()
	set := errorAccess(t, r, ui.RoleGroup, "Payment Method")
	if !slices.Contains(set.DescribedBy, "All transactions are secure and encrypted") || !r.HasText("Or continue with") {
		t.Fatal("composed fieldset lost its actual legend/description or separator text")
	}
	legendOnly.Set(true)
	r.Frame()
	r.Frame()
	legendBounds := legendNode.LayoutBounds()
	label, ok := r.Find("Card number")
	if !ok || math.Abs(float64(label.Y-(legendBounds.Y+legendBounds.H)-12)) > .5 {
		t.Fatalf("lone legend accumulated a fieldset flex gap: legend=%+v next=%+v", legendBounds, label)
	}
	if err := r.Click("Card number"); err != nil {
		t.Fatal(err)
	}
	r.Type("4242")
	if cardNumber.Get() != "4242" {
		t.Fatal("composed payment label did not focus its real editor")
	}
	invalidOnly.Set(true)
	phase.Set("slider")
	r.Frame()
	a = errorAccess(t, r, ui.RoleSlider, "Volume")
	if !a.Invalid || a.Disabled {
		t.Fatal("Field Invalid did not reach the real slider thumb independently of numeric constraints")
	}
	if err := r.Click("Volume"); err != nil {
		t.Fatal(err)
	}
	before := sliderValue.Get()
	r.Key(0, ui.KeyRight)
	if sliderValue.Get() <= before {
		t.Fatal("application validation incorrectly disabled a valid slider domain")
	}
	invalidOnly.Set(false)
	r.Frame()
	if errorAccess(t, r, ui.RoleSlider, "Volume").Invalid {
		t.Fatal("cleared Field Invalid retained stale thumb metadata")
	}
}

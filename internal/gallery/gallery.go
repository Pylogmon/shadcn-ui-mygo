// Package gallery is a native design-system creator and live component preview.
package gallery

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/chartcatalog"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/desktop"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/navigation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func newSignalValue[T any](value T) *ui.Signal[T] {
	return ui.NewSignalFunc(value, func(a, b T) bool { return reflect.DeepEqual(a, b) })
}

func signalField[T any](value **ui.Signal[T]) *ui.Signal[T] {
	if *value == nil {
		var zero T
		*value = newSignalValue(zero)
	}
	return *value
}

func scrollState(state **ui.ScrollState) *ui.ScrollState {
	if *state == nil {
		*state = ui.NewScrollState()
	}
	return *state
}

// timedPreview updates a demo's output when its next scripted step is due.
func timedPreview(draw func(schedule func(time.Duration))) {
	c := ui.Current()
	revision := ui.NewSignal(uint64(0))
	ui.DynamicOn(revision.Get, func(uint64) {
		var cancel func()
		var due time.Time
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		draw(func(delay time.Duration) {
			next := c.Now().Add(delay)
			if cancel != nil && !next.Before(due) {
				return
			}
			if cancel != nil {
				cancel()
			}
			due = next
			cancel = c.After(max(time.Duration(0), delay), func() {
				cancel = nil
				revision.Update(func(value uint64) uint64 { return value + 1 })
			})
		})
	})
}

type State struct {
	// OnLocaleChange lets an embedding host apply language changes. By default,
	// the Gallery uses MyGo's application language, including its persistence.
	OnLocaleChange func(string)
	// OnPresetChange receives the current design after an edit or a storage retry.
	OnPresetChange func(Preset)
	// PresetWarning is a display message for a design storage failure.
	PresetWarning       string
	lastSolidMenuAccent theme.MenuAccent
	// Theme.Mode remains supported for command-line appearance selection.
	// The creator's Config controls the scoped live preview independently of chrome.
	Theme                                                                    theme.Controller
	Config                                                                   Preset
	Window                                                                   *mygo.Window
	Popovers                                                                 *desktop.Host
	Page                                                                     string
	pendingPreview                                                           string
	previewSections                                                          map[string]ui.Element
	Name, Email, Bio, Framework, Plan, OTP, Query                            *ui.Signal[string]
	Notifications, Marketing, Checked, Bold, Dialog, Sheet, Popover, Command *ui.Signal[bool]
	Menu                                                                     bool
	Accordion, Collapsible                                                   *ui.Signal[bool]
	AccordionTheme, AccordionDisabled                                        *ui.Signal[bool]
	Slider                                                                   *ui.Signal[float64]
	SliderRange                                                              [2]*ui.Signal[float64]
	SliderBands                                                              *ui.Signal[[]float64]
	VerticalLevel                                                            *ui.Signal[float64]
	WorkspaceLayout, EditorLayout                                            *ui.Signal[display.ResizableLayout]
	Menubar                                                                  desktop.MenubarState
	Sidebar                                                                  navigation.SidebarState
	PageNumber                                                               *ui.Signal[int]
	Tab, Slide                                                               int
	Date                                                                     *ui.Signal[time.Time]
	DateRange                                                                *ui.Signal[display.DateRange]
	Table                                                                    display.DataTableState
	tablePreview                                                             tablePreviewState
	tableCompositions                                                        tableCompositionPreviewState
	nativeSelectCompositions                                                 nativeSelectCompositionPreviewState
	payments                                                                 paymentsPreviewState
	dataTableCompositions                                                    dataTableCompositionPreviewState
	recipes                                                                  recipeCompositionState
	typedInputs                                                              typedInputPreviewState
	colorPicker                                                              colorPickerPreviewState
	inputGroups                                                              inputGroupPreviewState
	inputGroupCompositions                                                   inputGroupCompositionPreviewState
	controlCompounds                                                         controlCompoundsPreviewState
	cardCompositions                                                         cardCompositionPreviewState
	directionCompositions                                                    directionCompositionPreviewState
	fieldCompositions                                                        fieldCompositionPreviewState
	statusCompositions                                                       statusCompositionPreviewState
	disclosureCompositions                                                   disclosureCompositionPreviewState
	itemCompositions                                                         itemCompositionPreviewState
	popupCompositions                                                        popupCompositionPreviewState
	dropdownCompositions                                                     dropdownCompositionPreviewState
	contextMenuCompositions                                                  contextMenuCompositionPreviewState
	menubarCompositions                                                      menubarCompositionPreviewState
	navigationMenuCompositions                                               navigationMenuCompositionPreviewState
	breadcrumbCompositions                                                   breadcrumbCompositionPreviewState
	paginationCompositions                                                   paginationCompositionPreviewState
	spinnerCompositions                                                      spinnerCompositionPreviewState
	skeletonCompositions                                                     skeletonCompositionPreviewState
	progressCompositions                                                     progressCompositionPreviewState
	resizableCompositions                                                    resizableCompositionPreviewState
	avatarCompositions                                                       avatarCompositionPreviewState
	tooltipCompositions                                                      tooltipCompositionPreviewState
	calendarCompositions                                                     calendarCompositionPreviewState
	datePickerCompositions                                                   datePickerCompositionPreviewState
	separatorCompositions                                                    separatorCompositionPreviewState
	scrollAreaCompositions                                                   scrollAreaCompositionPreviewState
	aspectRatioCompositions                                                  aspectRatioCompositionPreviewState
	badgeCompositions                                                        badgeCompositionPreviewState
	buttonCompositions                                                       buttonCompositionPreviewState
	switchCompositions                                                       switchCompositionPreviewState
	toggleCompositions                                                       toggleCompositionPreviewState
	toggleGroupCompositions                                                  toggleGroupCompositionPreviewState
	checkboxCompositions                                                     checkboxCompositionPreviewState
	radioCompositions                                                        radioCompositionPreviewState
	textareaCompositions                                                     textareaCompositionPreviewState
	inputCompositions                                                        inputCompositionPreviewState
	otpCompositions                                                          otpCompositionPreviewState
	sliderCompositions                                                       sliderCompositionPreviewState
	selectCompositions                                                       selectCompositionPreviewState
	tabsCompositions                                                         tabsCompositionPreviewState
	dialogCompositions                                                       dialogCompositionPreviewState
	alertDialogCompositions                                                  alertDialogCompositionPreviewState
	sheetCompositions                                                        sheetCompositionPreviewState
	drawerCompositions                                                       drawerCompositionPreviewState
	commandCompositions                                                      commandCompositionPreviewState
	baseToastCompositions, sonnerCompositions                                toastCompositionPreviewState
	kbdCompositions                                                          kbdCompositionPreviewState
	typographyCompositions                                                   typographyCompositionPreviewState
	labelCompositions                                                        labelCompositionPreviewState
	chartPreview                                                             chartPreviewState
	chartCatalogue                                                           chartcatalog.State
	comboboxCompound                                                         comboboxCompoundPreviewState
	comboboxes                                                               comboboxPreviewState
	carousels                                                                carouselPreviewState
	conversationPreview                                                      conversationPreviewState
	ConversationComposition                                                  conversationCompositionState
	Questionnaire                                                            conversation.QuestionnaireState
	QuestionnairePreview                                                     questionnairePreviewState
	questionnaireRecipes                                                     questionnaireRecipesState
	questionnaireCompositions                                                questionnaireCompositionPreviewState
	Trace                                                                    conversation.TraceState
	undo, redo                                                               []Preset
	lastThemeMode                                                            theme.Mode
	previewIndex                                                             *ui.Signal[int]
	lastPreviewPage                                                          string
	lastPreviewWidth                                                         float32
	randomSequence                                                           uint64
	designRevision                                                           uint64
	appearanceChanged                                                        *ui.Signal[uint64]
	systemDark                                                               *ui.Signal[bool]
	importOpen, tokenOpen                                                    *ui.Signal[bool]
	importText                                                               *ui.Signal[string]
	importError, status                                                      *ui.Signal[string]
	fontError                                                                string
	nativeMenuOpen                                                           bool
	manualTab                                                                *ui.Signal[int]
	lineTab                                                                  int
	navRoute                                                                 *ui.Signal[string]
	navigationMenuAction                                                     *ui.Signal[string]
	sidebarRoute                                                             *ui.Signal[string]
	sidebarCompositions                                                      sidebarCompositionPreviewState
	contentProject                                                           *ui.Signal[string]
	contentAction                                                            *ui.Signal[string]
	contentPinned                                                            *ui.Signal[bool]
	contentDismissed                                                         *ui.Signal[bool]
	inviteCode                                                               *ui.Signal[string]
	formStatus, breadcrumbSelection                                          *ui.Signal[string]
	websiteName, commandPreviewQuery                                         *ui.Signal[string]
	formatting                                                               *ui.Signal[[]string]
	readAccess, writeAccess, quietNotifications                              *ui.Signal[bool]
	bioResize                                                                *ui.Signal[control.TextareaResizeState]
	loadingStatic, codeWrap, codeCompact                                     *ui.Signal[bool]
	codeDiff                                                                 *ui.Signal[bool]
	articleDetails                                                           *ui.Signal[bool]
	codeLanguage, layoutDraft                                                *ui.Signal[string]
	codeCopied                                                               *ui.Signal[string]
	codeExample                                                              display.CodeBlockState
	codeBlockCompositions                                                    codeBlockCompositionPreviewState
	traceCompositions                                                        traceCompositionPreviewState
	markerCompositions                                                       markerCompositionPreviewState
	attachmentCompositions                                                   attachmentCompositionPreviewState
	bubbleCompositions                                                       bubbleCompositionPreviewState
	messageCompositions                                                      messageCompositionPreviewState
	scrollerCompositions                                                     scrollerCompositionPreviewState
	articleScroll                                                            *ui.ScrollState
	toastPreview                                                             overlay.ToasterState
	toastKind, toastPosition                                                 *ui.Signal[string]
	toastUploadID, toastResult                                               *ui.Signal[string]
	toastRich, toastClose, toastExpand, toastKeepOpen                        *ui.Signal[bool]
	toastShow, toastStack, toastStart, toastComplete                         ui.Element
	toastPageReturn                                                          ui.Element
	toastReturnFocus                                                         *ui.Element
	menuStates                                                               map[string]*creatorMenu
	pendingMenuAction                                                        string
}

func New() *State {
	p := DefaultPreset()
	return &State{Config: p, Theme: theme.Controller{Mode: p.Appearance, Preset: p.Accent, Radius: p.Radius}, lastThemeMode: p.Appearance, Page: "overview", toastKind: ui.NewSignal("normal"), toastPosition: ui.NewSignal(string(overlay.ToastBottomRight)), Name: ui.NewSignal("Sofia Davis"), Email: ui.NewSignal("sofia@example.com"), Framework: ui.NewSignal("go"), Plan: ui.NewSignal("pro"), Slider: ui.NewSignal(float64(65)), SliderRange: [2]*ui.Signal[float64]{ui.NewSignal(float64(25)), ui.NewSignal(float64(75))}, SliderBands: newSignalValue([]float64{20, 50, 80}), VerticalLevel: ui.NewSignal(float64(60)), Notifications: ui.NewSignal(true), readAccess: ui.NewSignal(true), formatting: newSignalValue([]string{"bold"}), Accordion: ui.NewSignal(true), PageNumber: ui.NewSignal(1), Date: ui.NewSignal(time.Date(2026, 11, 9, 0, 0, 0, 0, time.Local))}
}

type creatorPage struct {
	Key, Label string
	Keywords   []string
}

var pages = []creatorPage{
	{Key: "overview", Label: "Cards", Keywords: []string{"Card", "CardSpacing", "Card compositions", "Meeting Notes"}},
	{Key: "controls", Label: "Forms & controls", Keywords: []string{"Button", "Combobox", "MultiCombobox", "Autocomplete", "ButtonGroup", "RadioGroup", "Radio", "Field", "FieldComposition", "FieldSet", "FieldGroup", "Input", "InputGroup", "Input Group compositions", "NumberInput", "DateInput", "TimeInput", "FileInput", "ColorPicker", "Color Picker", "颜色选择", "DatePickerInput", "Booking", "Jalali", "Persian", "Slider", "Switch", "Toggle", "Toggle Group", "Checkbox", "Textarea", "InputOTP", "Select", "Native Select", "Label"}},
	{Key: "display", Label: "Data & display", Keywords: []string{"Table", "DataTable", "Data Table compositions", "Payments", "Payment", "Calendar", "Calendar compositions", "Date Picker", "DatePicker", "Date Picker compositions", "日期选择器", "Avatar", "Avatar compositions", "AvatarGroup", "AvatarDropdown", "Accordion", "Collapsible", "Disclosure", "RadiusSettings", "FileTree", "Chart", "BarChart", "LineChart", "AreaChart", "PieChart", "DonutChart", "RadarChart", "RadialChart", "Carousel", "Slides", "Slideshow", "Progress", "Skeleton", "Resizable", "ResizablePanelGroup", "Resizable compositions"}},
	{Key: "content", Label: "Content & feedback", Keywords: []string{"Alert", "AlertColors", "Empty", "EmptySearch", "Item", "Badge"}},
	{Key: "text-layout", Label: "Text & layout", Keywords: []string{"Typography", "Typography compositions", "Kbd", "Keyboard", "CodeBlock", "Code Block", "Code Block compositions", "Code", "Spinner", "Skeleton", "Scroll Area", "Aspect Ratio", "Direction", "DirectionProvider", "Separator"}},
	{Key: "overlays", Label: "Overlays", Keywords: []string{"AlertDialog", "Alert Dialog", "Dialog", "Sheet", "Drawer", "Popover", "Tooltip", "Tooltip compositions", "HoverCard", "DropdownMenu", "Toast", "Sonner", "Command", "Command Palette"}},
	{Key: "conversation", Label: "Messages & questions", Keywords: []string{"Bubble", "Bubble compositions", "Attachment", "Attachment compositions", "Trace", "Trace compositions", "Message", "Message compositions", "Marker", "Marker compositions", "MessageScroller", "Message Scroller compositions", "Questionnaire", "Questionnaire compositions", "Questionnaire workflows", "Migration", "Conditional"}},
	{Key: "navigation", Label: "Navigation", Keywords: []string{"Tabs", "ContextMenu", "Menubar", "Navigation Menu", "Breadcrumb", "Sidebar", "Sidebar compositions", "Pagination"}},
	{Key: "themes", Label: "Colors & themes"},
}

func (s *State) View() {
	c := ui.Current()
	// A command-line mode is an initial application preference, not an undo step.
	if s.Theme.Mode != s.lastThemeMode {
		mode := s.Theme.Mode
		if mode == "" {
			mode = theme.System
		}
		s.Config.Appearance = mode
		s.lastThemeMode = mode
		s.Theme.Mode = mode
		s.designRevision++
	}
	if s.previewIndex == nil {
		s.previewIndex = ui.NewSignal(previewPageIndex(s.Page))
	}
	s.systemDark = ui.NewSignal(ui.Untrack(c.Theme).Dark)
	ui.Watch(func() bool { return c.Theme().Dark }, func(dark, _ bool) {
		s.systemDark.Set(dark)
	})
	s.mountCreator()
	theme.ScopeFrom(s.previewTokens).Children(func() {
		overlay.ToastProvider(&s.toastPreview, overlay.ToastProviderProps{}, s.notificationViewport)
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyZ, func() { s.Redo() })
	ui.Shortcut(ui.Cmd, ui.KeyZ, func() { s.Undo() })
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { signalField(&s.Command).Set(true) })
}

func previewPageIndex(key string) int {
	for i, page := range pages {
		if page.Key == key {
			return i
		}
	}
	return 0
}

func (s *State) selectPreview(key string) {
	index := previewPageIndex(key)
	if s.previewIndex == nil {
		s.previewIndex = ui.NewSignal(index)
	} else {
		s.previewIndex.Set(index)
	}
}

func (s *State) currentPreset() Preset {
	signalField(&s.appearanceChanged).Get()
	return s.Config
}

func (s *State) nativeMenus() bool { return s.currentPreset().NativeMenus }

func (s *State) previewTokens() *theme.Tokens {
	return s.currentPreset().Tokens(signalField(&s.systemDark).Get())
}

func (s *State) mountCreator() {
	size := ui.Current().Size()
	compact := func() bool { return size.Get().Width < 980 }
	if s.Config.ReduceMotion {
		ui.Current().DisableAnimations()
	}
	chrome := chromeTokens()
	theme.ScopeFrom(func() *theme.Tokens {
		current := *chrome
		current.ReduceMotion = s.currentPreset().ReduceMotion
		return &current
	}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.Background(chrome.Background), mygostyle.TextColor(chrome.Foreground), mygostyle.FontSize(13)).Children(func() {
		s.header()
		body := ui.Row().Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Width(mygostyle.Fill), mygostyle.Padding(20), mygostyle.Gap(20), mygostyle.Align(mygostyle.Stretch))
		body.Style(mygostyle.When(compact, mygostyle.Direction(mygostyle.Vertical), mygostyle.Padding(12), mygostyle.Gap(12)))
		body.Children(func() {
			s.customizer(compact)
			s.preview()
		})
		s.creatorDialogs()
	})
}

func (s *State) header() {
	c := ui.Current()
	t := ui.Untrack(theme.TokensOf)
	size := c.Size()
	wide := func() bool { return size.Get().Width >= 640 }
	row := ui.Row().Style(mygostyle.Height(58), mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, 24, 0, 24), mygostyle.Gap(10), mygostyle.Align(mygostyle.Center), mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: -1, Blur: 0, Spread: 0, Color: t.Border, Inset: true}))
	row.Style(mygostyle.When(func() bool { return !wide() }, mygostyle.Padding(0, 12, 0, 12)))
	row.Children(func() {
		ui.Text("◩").Style(mygostyle.FontSize(25), mygostyle.FontWeight(700))
		ui.Text("shadcn/ui").Style(mygostyle.FontSize(16), mygostyle.FontWeight(600))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		ui.Show(wide, func() {
			ui.Text("/").Style(mygostyle.TextColor(t.MutedForeground), mygostyle.Margin(0, 6))
			ui.Text(tr("Create")).Style(mygostyle.FontSize(14), mygostyle.FontWeight(500))
			display.Badge(tr("Native Go"), display.BadgeOutline).Style(mygostyle.AlignSelf(mygostyle.Center))
		})
		ui.Box().Style(mygostyle.Grow(1))
		s.languageSwitch()
		control.Button(tr("Search"), control.ButtonProps{Variant: control.Ghost, Size: control.Small, Label: tr("Search components")}).OnClick(func() {
			signalField(&s.Command).Set(true)
		})
		control.Button("◐", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall, Label: tr("Toggle theme")}).OnClick(func() {
			p := s.Config
			if s.previewTokens().Dark {
				p.Appearance = theme.LightMode
			} else {
				p.Appearance = theme.DarkMode
			}
			_ = s.ApplyPreset(p)
		})
	})
}

func (s *State) customizer(compact func() bool) {
	c := ui.Current()
	t := ui.Untrack(theme.TokensOf)
	card := ui.Column().Style(mygostyle.Width(232), mygostyle.MinHeight(0), mygostyle.Radius(14), mygostyle.BorderWidth(1), mygostyle.BorderColor(t.Border), mygostyle.Background(t.Card), mygostyle.Overflow(mygostyle.Clip))
	card.Style(mygostyle.When(compact, mygostyle.Width(mygostyle.Fill), mygostyle.Height(252)))
	card.Children(func() {
		ui.Row().Style(mygostyle.Height(48), mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, 14, 0, 14), mygostyle.Gap(6), mygostyle.Align(mygostyle.Center), mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: -1, Blur: 0, Spread: 0, Color: t.Border, Inset: true})).Children(func() {
			ui.Text(tr("Design system")).Style(mygostyle.FontSize(13), mygostyle.FontWeight(600), mygostyle.Grow(1))
			control.Button("↶", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall, DisabledSource: func() bool {
				s.currentPreset()
				return !s.CanUndo()
			}, Label: tr("Undo design change")}).OnClick(func() {
				s.Undo()
			})
			control.Button("↷", control.ButtonProps{Variant: control.Ghost, Size: control.IconSmall, DisabledSource: func() bool {
				s.currentPreset()
				return !s.CanRedo()
			}, Label: tr("Redo design change")}).OnClick(func() {
				s.Redo()
			})
		})
		ui.ScrollView().Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Width(mygostyle.Fill)).Children(func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(14), mygostyle.Gap(14)).Children(func() {
				styles := theme.Styles()
				styleChoices := make([]string, len(styles))
				for i, style := range styles {
					styleChoices[i] = string(style)
				}
				s.choice("Button and input style", func(p Preset) string { return string(p.effectiveStyle().Normalized()) }, styleChoices, nil, func(v string) {
					p := s.Config
					p.Style, p.ButtonStyle = theme.Style(v), ""
					_ = s.ApplyPreset(p)
				})
				s.choice("Base color", func(p Preset) string { return p.Base }, baseColors, nil, func(v string) { p := s.Config; p.Base = v; _ = s.ApplyPreset(p) })
				s.choice("Theme", func(p Preset) string { return p.Accent }, theme.Presets(), nil, func(v string) { p := s.Config; p.Accent = v; _ = s.ApplyPreset(p) })
				s.choice("Chart color", func(p Preset) string { return p.Chart }, theme.Presets(), nil, func(v string) { p := s.Config; p.Chart = v; _ = s.ApplyPreset(p) })
				display.Separator(false)
				s.choice("Heading", func(p Preset) string { return p.HeadingFont }, headingFonts, nil, func(v string) { s.setFont(true, v) })
				s.choice("Font", func(p Preset) string { return p.BodyFont }, bodyFonts, nil, func(v string) { s.setFont(false, v) })
				display.Separator(false)
				radii := make([]string, len(radiusValues))
				for i, r := range radiusValues {
					radii[i] = strconv.FormatFloat(float64(r), 'f', -1, 32)
				}
				radiusValue := func(p Preset) string { return strconv.FormatFloat(float64(p.Radius), 'f', -1, 32) }
				radiusOptions := func(p Preset) []string {
					current := radiusValue(p)
					for _, radius := range radii {
						if current == radius {
							return radii
						}
					}
					return append(append([]string(nil), radii...), current)
				}
				s.choice("Radius", radiusValue, nil, radiusOptions, func(v string) {
					r, _ := strconv.ParseFloat(v, 32)
					p := s.Config
					p.Radius = float32(r)
					_ = s.ApplyPreset(p)
				})
				s.choice("Appearance", func(p Preset) string { return string(p.Appearance) }, []string{"system", "light", "dark"}, nil, func(v string) { p := s.Config; p.Appearance = theme.Mode(v); _ = s.ApplyPreset(p) })
				display.Separator(false)
				presentation := func(p Preset) string {
					if p.NativeMenus {
						return "native"
					}
					return "flyout"
				}
				s.choice("Menu style", presentation, []string{"flyout", "native"}, nil, func(value string) { p := s.Config; p.NativeMenus = value == "native"; _ = s.ApplyPreset(p) })
				s.choice("Menu color", func(p Preset) string { return string(p.MenuColor) }, []string{"default", "inverted", "default-translucent", "inverted-translucent"}, nil, func(value string) { s.setMenuColor(theme.MenuColor(value)) })
				accentOptions := func(p Preset) []string {
					if (theme.MenuOptions{Color: p.MenuColor}).ColorIsTranslucent() {
						return []string{"subtle"}
					}
					return []string{"subtle", "bold"}
				}
				s.choice("Menu accent", func(p Preset) string { return string(p.MenuAccent) }, nil, accentOptions, func(value string) { p := s.Config; p.MenuAccent = theme.MenuAccent(value); _ = s.ApplyPreset(p) })
				s.choiceSwitch("Reduce motion", func(p Preset) bool { return p.ReduceMotion }, func(value bool) { p := s.Config; p.ReduceMotion = value; _ = s.ApplyPreset(p) })
			})
		})
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(12), mygostyle.Gap(8), mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: t.Border, Inset: true})).Children(func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6)).Children(func() {
				control.Button(tr("Copy preset"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).Style(mygostyle.Grow(1)).OnClick(func() {
					c.WriteClipboardThen(s.ExportPreset(), func(err error) {
						if err != nil {
							signalField(&s.status).Set("Could not copy preset.")
							return
						}
						signalField(&s.status).Set("Preset copied")
					})
				})
				control.Button(tr("Open"), control.ButtonProps{Variant: control.Outline, Size: control.Small, Label: tr("Open preset")}).OnClick(func() {
					signalField(&s.importOpen).Set(true)
					signalField(&s.importError).Set("")
				})
			})
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6)).Children(func() {
				control.Button(tr("Shuffle"), control.ButtonProps{Variant: control.Outline, Size: control.Small, Label: tr("Randomize design")}).Style(mygostyle.Grow(1)).OnClick(func() {
					s.randomSequence++
					s.Randomize(uint64(c.Now().UnixNano()) ^ s.randomSequence)
				})
				control.Button(tr("Reset"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).OnClick(func() {
					s.Reset()
				})
			})
			anchor := control.Button(tr("Inspect theme"), control.ButtonProps{Variant: control.Ghost, Size: control.Small}).Style(mygostyle.Width(mygostyle.Fill))
			s.inspector(anchor)
			status := signalField(&s.status)
			ui.Show(func() bool { return status.Get() != "" }, func() {
				ui.Text(func() string { return messages.Format(c.Locale(), status.Get(), nil) }).
					Style(mygostyle.FontSize(11), mygostyle.TextColor(t.MutedForeground)).Role(ui.RoleStatus)
			})
			warning := func() string {
				s.currentPreset()
				return messages.Format(c.Locale(), s.PresetWarning, nil)
			}
			ui.Show(func() bool { return warning() != "" }, func() {
				ui.Text(warning).Style(mygostyle.FontSize(11), mygostyle.TextColor(t.Destructive)).Role(ui.RoleAlert)
			})
		})
	})
}

func choiceLabel(value string) string {
	switch value {
	case "system":
		return "System"
	case "flyout":
		return "Shadcn Flyout"
	case "native":
		return "System native"
	case "default-translucent":
		return "Default translucent"
	case "inverted-translucent":
		return "Inverted translucent"
	case "same":
		return "Same as body"
	case theme.FontInherit:
		return "Inherit"
	case "serif":
		return "Serif"
	case "mono":
		return "Monospace"
	}
	for _, font := range galleryFonts {
		if value == font.ID {
			return font.Name
		}
	}
	if len(value) > 0 {
		return strings.ToUpper(value[:1]) + value[1:]
	}
	return value
}
func (s *State) choice(label string, getValue func(Preset) string, values []string, getOptions func(Preset) []string, changed func(string)) {
	c := ui.Current()
	t := ui.Untrack(theme.TokensOf)
	root := ui.Column().Key(label).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6))
	value := ui.NewSignal(getValue(s.Config))
	ui.Watch(func() string { return getValue(s.currentPreset()) }, func(next, _ string) { value.Set(next) })
	root.Children(func() {
		ui.Text(tr(label)).Style(mygostyle.FontSize(11), mygostyle.FontWeight(500), mygostyle.TextColor(t.MutedForeground))
		options := ui.NewMemoFunc(func() []control.Option {
			choices := values
			if getOptions != nil {
				choices = getOptions(s.currentPreset())
			}
			options := make([]control.Option, len(choices))
			for i, v := range choices {
				options[i] = control.Option{Value: v, Label: messages.Format(c.Locale(), choiceLabel(v), nil)}
			}
			return options
		}, func(a, b []control.Option) bool { return reflect.DeepEqual(a, b) })
		ui.DynamicOn(s.nativeMenus, func(native bool) {
			props := control.SelectProps{Label: tr(label), OptionsSource: options.Get, Size: control.Small}
			var field ui.Element
			if native {
				field = desktop.NativeSelect(value, props)
			} else {
				var err error
				field, err = previewSelect(s.Popovers, "creator-choice:"+label, value, props)
				if err != nil {
					s.popupError(err)
				}
			}
			field.Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(32), mygostyle.Height(32), mygostyle.FontSize(12))
			field.OnChange(func() { changed(value.Peek()) })
		})
	})
}

func (s *State) choiceSwitch(label string, getValue func(Preset) bool, changed func(bool)) {
	value := ui.NewSignal(getValue(s.Config))
	ui.Watch(func() bool { return getValue(s.currentPreset()) }, func(next, _ bool) { value.Set(next) })
	ui.Column().Key(label).Children(func() {
		control.Switch(value, control.SwitchProps{Label: tr(label)}).OnChange(func() { changed(value.Peek()) })
	})
}

func (s *State) preview() {
	fonts := ui.NewMemo(func() theme.FontRoles {
		s.currentPreset()
		return s.previewFonts()
	})
	options := func() theme.MenuOptions { return s.currentPreset().MenuOptions() }
	tokens := ui.NewMemo(func() theme.Tokens { return *s.previewTokens() })
	theme.MenuFontScopeFrom(func() *theme.Tokens {
		t := tokens.Get()
		return &t
	}, options, fonts.Get).Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.MinWidth(0), mygostyle.Radius(14), mygostyle.BorderWidth(1), mygostyle.Overflow(mygostyle.Clip),
		mygostyle.BorderColor(func() mygostyle.Color { return tokens.Get().Border }),
		mygostyle.Background(func() mygostyle.Color { return tokens.Get().Background }),
		mygostyle.TextColor(func() mygostyle.Color { return tokens.Get().Foreground }),
	).Children(func() {
		fontError := func() string {
			fonts.Get()
			return s.fontError
		}
		ui.Show(func() bool { return fontError() != "" }, func() {
			ui.Text(fontError).Role(ui.RoleAlert).Style(mygostyle.TextColor(func() mygostyle.Color { return tokens.Get().Destructive }), mygostyle.Padding(12))
		})
		triggers := make([]ui.Element, len(pages))
		ui.Row().Style(mygostyle.Height(48), mygostyle.Width(mygostyle.Fill),
			mygostyle.Dynamic(func() mygostyle.Attr {
				return mygostyle.Shadow(mygostyle.BoxShadow{Y: -1, Color: tokens.Get().Border, Inset: true})
			}),
			mygostyle.Background(func() mygostyle.Color { return tokens.Get().Card }),
		).Children(func() {
			ui.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX), mygostyle.Grow(1), mygostyle.MinWidth(0)).Children(func() {
				parts := ui.TabsBase(signalField(&s.previewIndex))
				parts.List.Label(tr("Component previews")).Style(mygostyle.Gap(2), mygostyle.Padding(0, 12, 0, 12), mygostyle.Height(48)).Children(func() {
					for i, page := range pages {
						b := parts.Tab().Key(page.Key).Style(mygostyle.Height(48), mygostyle.Padding(0, 11, 0, 11), mygostyle.FontSize(12),
							mygostyle.Dynamic(func() mygostyle.Attr {
								t := tokens.Get()
								if s.previewIndex.Get() == i {
									return mygostyle.Of(mygostyle.TextColor(t.Foreground), mygostyle.Shadow(mygostyle.BoxShadow{Y: -2, Color: t.Primary, Inset: true}))
								}
								return mygostyle.TextColor(t.MutedForeground)
							}))
						triggers[i] = b
						b.Children(func() { ui.Text(tr(page.Label)).Style(mygostyle.SingleLine(true)) })
					}
				})
			})
		})
		ui.DynamicOn(signalField(&s.previewIndex).Get, func(index int) {
			index = max(0, min(index, len(pages)-1))
			page := pages[index]
			s.Page = page.Key
			trigger := triggers[index]
			s.toastPageReturn = trigger
			trigger.ScrollIntoView(ui.ScrollIntoViewOptions{})
			panel := ui.ScrollView().Key(page.Key).Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Width(mygostyle.Fill)).Role(ui.RoleRegion).Label(tr(page.Label))
			trigger.Controls(panel)
			panel.Children(func() {
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(24), mygostyle.Gap(20)).Children(func() {
					switch page.Key {
					case "controls":
						s.controls()
					case "display":
						s.displays()
					case "content":
						s.contents()
					case "text-layout":
						s.textLayout()
					case "overlays":
						s.overlays()
					case "conversation":
						s.conversation()
					case "navigation":
						s.navigationPreview()
					case "themes":
						s.themes()
					default:
						s.overview()
					}
				})
			})
		})
		s.previewDialogs()
	})
}

// Each component name is an alternative way to find its page. Scoring a long
// concatenation lets unrelated names jointly outrank an actual page title.
func creatorPageScore(item overlay.CommandItem, query string) float64 {
	if componentSearchTarget(item.Value, query) != "" {
		// A registered component should outrank fuzzy matches on other pages.
		return 2
	}
	score := max(overlay.CommandScore(item.Label, query), overlay.CommandScore(item.Value, query))
	for _, keyword := range item.Keywords {
		score = max(score, overlay.CommandScore(keyword, query))
	}
	return score
}

func (s *State) creatorDialogs() {
	c := ui.Current()
	commands := make([]overlay.CommandItem, len(pages))
	for i, page := range pages {
		keywords := []string{page.Label, messages.Format(LocaleChinese, page.Label, nil)}
		for _, keyword := range page.Keywords {
			keywords = append(keywords, keyword, messages.Format(LocaleChinese, keyword, nil))
		}
		commands[i] = overlay.CommandItem{Key: page.Key, Value: page.Key, Label: tr(page.Label), Keywords: keywords}
	}
	overlay.CommandDialog(signalField(&s.Command), signalField(&s.Query), overlay.CommandProps{
		Items: commands, Filter: creatorPageScore, Label: tr("Commands"), InputLabel: tr("Search commands"),
		ListLabel: tr("Command results"), EmptyText: tr("No results found."), Placeholder: tr("Find a preview…"),
		OnSelect: func(item overlay.CommandItem) {
			target := componentSearchTarget(item.Value, signalField(&s.Query).Peek())
			switch target {
			case "accordion", "collapsible":
				s.disclosureCompositions.showFamily(target == "accordion")
				target = "disclosure"
			}
			s.pendingPreview = target
			if item.Value == s.Page {
				s.scrollToPendingPreview(target, s.previewSections[target])
			}
			s.selectPreview(item.Value)
		},
	})
	overlay.Dialog(signalField(&s.importOpen), overlay.DialogProps{Title: tr("Open preset"), Description: tr("Paste a Native Go design preset. Changes apply only after validation.")}, func() {
		validation := signalField(&s.importError)
		invalid := func() bool { return validation.Get() != "" }
		color := theme.TokensOf().Destructive
		control.Textarea(signalField(&s.importText), control.TextareaProps{
			Label: tr("Preset JSON"), Placeholder: DefaultPreset().JSON(), MinRows: 8, MaxRows: 12, NoWrap: true,
		}).Invalid(invalid).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Font("monospace"),
			mygostyle.When(invalid, mygostyle.BorderColor(color)))
		ui.Show(invalid, func() {
			ui.Text(validation).Style(mygostyle.TextColor(color), mygostyle.FontSize(12)).Role(ui.RoleAlert)
		})
		ui.Row().Style(mygostyle.Gap(8), mygostyle.Justify(mygostyle.End)).Children(func() {
			control.Button(tr("Paste clipboard"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).OnClick(func() {
				if text := c.Clipboard().Text(); strings.TrimSpace(text) != "" {
					signalField(&s.importText).Set(text)
					signalField(&s.importError).Set("")
				}
			})
			control.Button(tr("Apply preset"), control.ButtonProps{Size: control.Small}).OnClick(func() {
				if err := s.ImportPreset(signalField(&s.importText).Get()); err != nil {
					signalField(&s.importError).Set(err.Error())
				} else {
					signalField(&s.importOpen).Set(false)
					signalField(&s.importError).Set("")
					signalField(&s.status).Set("Preset applied")
				}
			})
		})
	})
}
func (s *State) showMenuAction(key string) {
	s.pendingMenuAction = key
	label := menuActionLabel(key)
	signalField(&s.navigationMenuAction).Set(label)
	s.toastPreview.Show(ui.Toast{Title: tr("Menu action"), Description: tr(label)})
}

func (s *State) previewDialogs() {

	overlay.Dialog(signalField(&s.Dialog), overlay.DialogProps{Title: tr("Edit profile"), Description: tr("Make changes to your profile. Save when you are done.")}, func() {
		control.Field(control.FieldProps{Label: tr("Name")}, func() ui.Element { return control.Input(signalField(&s.Name), control.InputProps{AutoFocus: true}) })
		control.Field(control.FieldProps{Label: tr("Email")}, func() ui.Element { return control.Input(signalField(&s.Email), control.InputProps{}) })
		control.Button(tr("Save changes"), control.ButtonProps{}).Style(mygostyle.AlignSelf(mygostyle.End)).OnClick(func() {
			signalField(&s.Dialog).Set(false)
			overlay.Toast(ui.Toast{Title: tr("Profile updated"), Description: tr("Your changes have been saved.")})
		})
	})
	overlay.Sheet(signalField(&s.Sheet), overlay.SheetProps{Title: tr("Settings"), Description: tr("Your workspace preferences"), Side: overlay.Right}, func() { control.Switch(signalField(&s.Notifications), control.SwitchProps{Label: tr("Notifications")}) })
}

func (s *State) inspector(anchor ui.Element) {
	if s.Popovers == nil {
		anchor.OnClick(func() {
			s.popupError(fmt.Errorf("this preview has no desktop window"))
		})
		return
	}
	native, tokens := s.nativeMenus, s.previewTokens
	p := desktop.PopoverProps{
		Label: tr("Theme tokens"), Placement: mygo.PlacementRightStart,
		Width: 360, Height: 420, FitContent: true, SystemStyleSource: native,
	}
	err := desktop.Popover(s.Popovers, "theme-inspector", anchor, signalField(&s.tokenOpen), p, func() {
		s.inspectorContent(tokens, ui.Untrack(native))
	})
	if err != nil {
		open := signalField(&s.tokenOpen)
		ui.Current().Post(func() {
			if anchor.Valid() {
				open.Set(false)
				s.popupError(err)
			}
		})
	}
}

func (s *State) popupError(err error) {
	overlay.Toast(ui.Toast{Title: tr("Could not open popup"), Description: tr(err.Error()), Type: "error"})
}

func (s *State) inspectorContent(tokens func() *theme.Tokens, native bool) {
	c := ui.Current()
	copyPreset := func() { c.WriteClipboard(s.ExportPreset()) }
	rows := func() {
		for _, item := range []struct {
			name  string
			color func(*theme.Tokens) mygostyle.Color
		}{
			{"Background", func(t *theme.Tokens) mygostyle.Color { return t.Background }},
			{"Foreground", func(t *theme.Tokens) mygostyle.Color { return t.Foreground }},
			{"Primary", func(t *theme.Tokens) mygostyle.Color { return t.Primary }},
			{"Muted", func(t *theme.Tokens) mygostyle.Color { return t.Muted }},
			{"Border", func(t *theme.Tokens) mygostyle.Color { return t.Border }},
			{"Chart 1", func(t *theme.Tokens) mygostyle.Color { return t.Chart1 }},
		} {
			ui.Row().Style(mygostyle.Gap(10), mygostyle.Align(mygostyle.Center)).Children(func() {
				color := func() mygostyle.Color { return item.color(tokens()) }
				swatch := ui.Box().Style(mygostyle.Width(24), mygostyle.Height(24), mygostyle.Radius(5), mygostyle.Background(color))
				name := ui.Text(tr(item.name)).Style(mygostyle.Grow(1))
				value := ui.Text(func() string {
					current := color()
					return fmt.Sprintf("#%02x%02x%02x", current.R, current.G, current.B)
				}).Style(mygostyle.Font("monospace"), mygostyle.FontSize(11))
				if !native {
					swatch.Style(mygostyle.BorderWidth(1), mygostyle.BorderColor(func() mygostyle.Color { return tokens().Border }))
					name.Style(mygostyle.FontSize(12))
					value.Style(mygostyle.TextColor(func() mygostyle.Color { return tokens().MutedForeground }))
				}
			})
		}
	}
	if native {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12)).Children(func() {
			ui.Text(tr("Theme tokens")).Style(mygostyle.FontSize(16), mygostyle.FontWeight(600))
			rows()
			ui.Button(tr("Copy preset")).OnClick(copyPreset)
		})
		return
	}
	theme.MenuFontScopeFrom(tokens, func() theme.MenuOptions { return s.currentPreset().MenuOptions() }, func() theme.FontRoles {
		s.currentPreset()
		return s.previewFonts()
	}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(16), mygostyle.Gap(12),
		mygostyle.Background(func() mygostyle.Color { return tokens().Background }),
		mygostyle.TextColor(func() mygostyle.Color { return tokens().Foreground })).Children(func() {
		s.cardHeader("Theme tokens", "Your current preview colors.")
		rows()
		control.Button(tr("Copy preset"), control.ButtonProps{Variant: control.Outline, Size: control.Small}).
			Style(mygostyle.Width(mygostyle.Fill)).OnClick(copyPreset)
	})
}

package conversation

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type QuestionnaireProgressProps struct {
	Label   string
	Content func(QuestionnaireSnapshot)
}
type QuestionnaireActionProps struct {
	Label          string
	LabelSource    func() string
	Disabled       bool
	DisabledSource func() bool
	// Nil keeps the source default (outline for Previous/Skip/Reset).
	Variant *control.Variant
	Size    control.Size
	OnClick func(*QuestionnaireResetEvent)
}
type QuestionnaireChoiceEvent struct {
	Value     string
	Checked   bool
	prevented bool
}

func (e *QuestionnaireChoiceEvent) PreventDefault() { e.prevented = true }

type QuestionnaireChoiceProps struct {
	Label, Description   string
	Disabled             bool
	Checked              *ui.Signal[bool]
	DefaultChecked       bool
	DefaultCheckedSource func() bool
	OrderSource          func() int
	Handle               *ui.Element
	Content              func(bool)
	OnChange             func(*QuestionnaireChoiceEvent)
}
type QuestionnaireInputEvent struct {
	Value     string
	prevented bool
}

func (e *QuestionnaireInputEvent) PreventDefault() { e.prevented = true }

type QuestionnaireInputProps struct {
	// Key preserves this input's identity across reordering/insertion. Empty
	// keys use declaration order; the first unnamed slot also uses Answer.Text.
	// Explicit keys must be unique within the item and cannot contain NUL.
	Key                                  string
	Label, Placeholder                   string
	Disabled, ReadOnly, Password, Search bool
	DisabledSource                       func() bool
	Value                                *ui.Signal[string]
	DefaultValue                         string
	DefaultValueSource                   func() string
	OrderSource                          func() int
	Handle                               *ui.Element
	Validate                             func(string) string
	OnChange                             func(string)
	// OnInput may prevent selection/filled-state changes. An uncontrolled native
	// editor keeps its edited text, matching a prevented DOM change; Value is
	// authoritative for controlled editors. OnChange receives accepted edits.
	OnInput func(*QuestionnaireInputEvent)
	// Editor replaces the real native text control. Return its actual native
	// focusable Element; the string is a persistent native model. Disabled,
	// ReadOnly, Password, Search and Invalid still apply to that actual control.
	// Native multiline caret/IME behavior takes priority over form shortcuts.
	Editor func(*ui.Signal[string]) ui.Element
	// EditorWithProps configures behavior on a custom native editor.
	EditorWithProps func(*ui.Signal[string], control.InputProps) ui.Element
}

// Parts are valid only inside this build. Durable state contains models and
// public Handles, never these Elements or the Context.
type QuestionnaireParts struct {
	Root            ui.Element
	c               *ui.Context
	model           *QuestionnaireState
	props           QuestionnaireProps
	style           func() questionnaireStyle
	tokens          func() *theme.Tokens
	fontScale       func() float32
	mounted         bool
	focusCancel     func()
	choiceHandlers  map[string]func(bool)
	inputValidators map[string][]questionnaireInputValidator
}

type questionnaireInputValidator struct {
	key      string
	validate func() string
}

// QuestionnaireItemParts is build scoped. Active lets custom compositions gate
// imperative focus/entry animation while inactive controls remain mounted/inert.
type QuestionnaireItemParts struct {
	Root       ui.Element
	Active     func() bool
	Status     func() QuestionnaireItemStatus
	Invalid    func() bool
	Disabled   bool
	Question   Question
	c          *ui.Context
	root       *QuestionnaireParts
	runtime    *questionnaireRuntime
	id         string
	controls   []ui.Element
	errorCount int
	inputCount int
}

type questionnaireSlot uint8

const (
	qProgressSlot questionnaireSlot = iota
	qActionsSlot
	qInputSlot
	qChoicesSlot
	qIndicatorSlot
	qLabelSlot
	qShortcutSlot
	qErrorSlot
)

type questionnaireItemKey string
type questionnaireChoiceKey string

func (i *QuestionnaireItemParts) position() int {
	i.root.model.track()
	return i.root.position(i.id)
}

func (i *QuestionnaireItemParts) definition() Question {
	if index := i.position(); index >= 0 {
		return i.root.props.Questions[index]
	}
	return Question{ID: i.id, Disabled: true}
}

func (i *QuestionnaireItemParts) shortcut(value string) string {
	n := 0
	q := i.definition()
	if q.Choices == nil {
		for _, answer := range i.runtime.order {
			if answer.input || answer.disabled {
				continue
			}
			if answer.value == value {
				return questionnaireShortcut(i.root.props.shortcuts(), n)
			}
			n++
		}
		return ""
	}
	for _, o := range q.Choices {
		if o.Disabled {
			continue
		}
		key := questionnaireShortcut(i.root.props.shortcuts(), n)
		if o.Value == value {
			return key
		}
		n++
	}
	return ""
}
func questionnaireShortcut(mode QuestionnaireShortcutMode, index int) string {
	if mode == QuestionnaireLetters && index < 26 {
		return string(rune('A' + index))
	}
	if mode == QuestionnaireNumbers && index < 9 {
		return string(rune('1' + index))
	}
	return ""
}
func questionnaireKey(value string) ui.Key {
	if len(value) != 1 {
		return ui.KeyUnknown
	}
	if value[0] >= 'A' && value[0] <= 'Z' {
		return ui.Key(int(ui.KeyA) + int(value[0]-'A'))
	}
	if value[0] >= '1' && value[0] <= '9' {
		return ui.Key(int(ui.Key1) + int(value[0]-'1'))
	}
	return ui.KeyUnknown
}
func (p *QuestionnaireParts) invalid(q Question, index int) bool {
	p.model.track()
	return !q.disabled() && !(p.model.Status(q, index) == QuestionnaireSkipped && !q.Required) && (q.Invalid || p.model.Errors[questionID(q, index)] != "")
}

func QuestionnaireWith(state *QuestionnaireState, p QuestionnaireProps, build func(*QuestionnaireParts)) ui.Element {
	if state == nil {
		panic("conversation: QuestionnaireWith requires caller-owned state")
	}
	c := ui.Current()
	initial := ui.Untrack(p.snapshot)
	state.prepare(initial)
	tokens := theme.TokensReader()
	look := func() questionnaireStyle { return questionnaireStyleOf(tokens().Style) }
	baseFontScale := ui.Untrack(func() float32 { return theme.ControlFontSize(1, 0) / theme.TextScale() })
	fontScale := func() float32 {
		scale := c.Preferences().TextScale
		if scale <= 0 || math.IsNaN(float64(scale)) || math.IsInf(float64(scale), 0) {
			return baseFontScale
		}
		return baseFontScale * scale
	}
	parts := &QuestionnaireParts{c: c, model: state, props: initial, style: look, tokens: tokens, fontScale: fontScale, mounted: true,
		choiceHandlers: make(map[string]func(bool)), inputValidators: make(map[string][]questionnaireInputValidator)}
	if p.QuestionsSource != nil || p.DisabledSource != nil || p.DefaultItemSource != nil ||
		slices.ContainsFunc(p.Questions, func(q Question) bool { return q.DisabledSource != nil }) {
		ui.WatchFunc(p.snapshot, func(next, _ QuestionnaireProps) {
			parts.props = next
			state.prepare(next)
			state.notify()
		}, nil)
	}
	root := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(func() float32 { return look().rootGap })).
		Role(ui.RoleForm).Label("Questionnaire").Disabled(parts.disabled).DimDisabled(false)
	parts.Root = root
	root.Children(func() {
		if build != nil {
			build(parts)
			return
		}
		parts.Progress()
		ui.For(parts.questionIDs, func(id string) string { return id }, func(id string) {
			parts.Item(id, func(item *QuestionnaireItemParts) {
				item.Header(func() {
					item.title(func() string { return item.definition().Title })
					described := func() string { return item.definition().Description }
					ui.Show(func() bool { return described() != "" }, func() { item.description(described) })
				})
				item.Choices(func() {
					ui.For(func() []control.Option { return item.definition().Choices }, func(opt control.Option) string { return opt.Value }, func(opt control.Option) {
						item.Choice(opt.Value, QuestionnaireChoiceProps{OrderSource: func() int {
							return slices.IndexFunc(item.definition().Choices, func(o control.Option) bool { return o.Value == opt.Value })
						}})
					})
					ui.Show(func() bool { return item.definition().Freeform }, func() {
						item.Input(QuestionnaireInputProps{OrderSource: func() int { return len(item.definition().Choices) }})
					})
				})
				item.Error()
			})
		})
		parts.Actions(func() { parts.Previous(); parts.Skip(); parts.Next(); parts.Submit() })
	})
	root.OnKey(parts.keyboard)
	ui.Watch(state.revision.Get, func(_, _ uint64) { parts.finish() })
	if p.Item != nil {
		ui.Watch(p.Item.Get, func(_, _ string) {
			state.prepare(parts.props)
			state.notify()
		})
	}
	ui.OnCleanup(func() {
		parts.mounted = false
		if parts.focusCancel != nil {
			parts.focusCancel()
		}
		state.pending = nil
		state.pendingName = ""
		state.pendingInvalid = false
		state.focusAttempts = 0
		for _, r := range state.runtime {
			r.item = ui.Element{}
			r.order = nil
			r.composing = false
			for _, control := range r.controls {
				control.handle = ui.Element{}
				control.composing = false
			}
		}
	})
	return root
}

func (p *QuestionnaireParts) disabled() bool {
	p.model.track()
	return p.props.Disabled
}

func (p *QuestionnaireParts) questionIDs() []string {
	p.model.track()
	ids := make([]string, len(p.props.Questions))
	for index, q := range p.props.Questions {
		ids[index] = questionID(q, index)
	}
	return ids
}

func (p *QuestionnaireParts) position(id string) int {
	for index, q := range p.props.Questions {
		if questionID(q, index) == id {
			return index
		}
	}
	return -1
}

func (p *QuestionnaireParts) State() QuestionnaireSnapshot {
	p.model.track()
	return p.model.snapshot(p.props)
}

func (p *QuestionnaireParts) Progress(options ...QuestionnaireProgressProps) ui.Element {
	o := QuestionnaireProgressProps{}
	if len(options) > 0 {
		o = options[0]
	}
	if o.Label == "" {
		o.Label = "Questionnaire progress"
	}
	e := ui.Row().Key(qProgressSlot).Role(ui.RoleProgress).Label(o.Label).
		Style(s.AlignSelf(s.Start), s.FontFeatures("tnum"), s.Dynamic(func() s.Attr {
			progress := p.style().progress
			scale := p.fontScale()
			size := progress.font * scale
			return s.Of(progress.attrs(scale), s.MinHeight(size*progress.line), s.TextColor(p.tokens().MutedForeground))
		}))
	format := func(s QuestionnaireSnapshot) string {
		if s.Total == 0 {
			return ""
		}
		return fmt.Sprintf("Question %d of %d", s.Current, s.Total)
	}
	e.Value(func() string { return format(p.State()) })
	ui.Watch(p.State, func(next, previous QuestionnaireSnapshot) {
		if next.Total > 0 {
			e.Range(1, float64(next.Total), float64(next.Current))
			if previous.Total > 0 && previous.Current != next.Current {
				p.c.Announce(format(next))
			}
		}
	})
	return e.Children(func() {
		if o.Content != nil {
			ui.DynamicOn(p.State, o.Content)
		} else {
			ui.Text(func() string { return format(p.State()) })
		}
	})
}

func (p *QuestionnaireParts) Item(id string, build func(*QuestionnaireItemParts)) ui.Element {
	index := p.position(id)
	if index < 0 {
		return ui.Element{}
	}
	q, r := p.props.Questions[index], p.model.runtime[id]
	r.order = nil
	item := &QuestionnaireItemParts{Question: q, Disabled: p.props.Disabled || q.Disabled, c: p.c, root: p, runtime: r, id: id}
	item.Active = func() bool {
		index := item.position()
		return index >= 0 && index == p.model.Index && !item.definition().Disabled
	}
	item.Status = func() QuestionnaireItemStatus { return p.model.Status(item.definition(), item.position()) }
	item.Invalid = func() bool { return p.invalid(item.definition(), item.position()) }
	inactive := func() bool { return !item.Active() }
	root := ui.Column().Key(questionnaireItemKey(id)).Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(func() float32 { return p.style().itemGap })).
		Role(ui.RoleGroup).Label(func() string { return item.definition().Title }).Focusable().TabStop(false).Ref(&r.item).
		Hidden(inactive).AccessHidden(inactive).IgnoreInput(inactive).
		Disabled(func() bool { return p.disabled() || inactive() }).DimDisabled(false).Invalid(item.Invalid)
	item.Root = root
	root.KeyShortcuts(ui.Super, ui.KeyEnter).KeyShortcuts(ui.Ctrl, ui.KeyEnter)
	root.Children(func() {
		if build != nil {
			build(item)
		}
	})
	return root
}

func (i *QuestionnaireItemParts) Title(text string) ui.Element {
	return i.title(func() string { return text })
}
func (i *QuestionnaireItemParts) title(text func() string) ui.Element {
	display := func() string {
		if i.root.style().uppercase {
			return cases.Upper(language.Make(i.c.Locale())).String(text())
		}
		return text()
	}
	e := theme.StyleHeading(ui.Text(display).Label(text).Style(s.Pretty(true), s.Dynamic(func() s.Attr {
		look := i.root.style()
		caption := look.title.attrs(i.root.fontScale())
		if look.uppercase {
			return s.Of(caption, s.LetterSpacing(look.title.font*i.root.fontScale()*.025))
		}
		return caption
	})))
	i.Root.LabelledBy(e)
	return e
}
func (i *QuestionnaireItemParts) Description(text string) ui.Element {
	return i.description(func() string { return text })
}
func (i *QuestionnaireItemParts) description(text func() string) ui.Element {
	e := ui.Text(text).Style(s.Pretty(true), s.Dynamic(func() s.Attr {
		return s.Of(i.root.style().description.attrs(i.root.fontScale()), s.TextColor(i.root.tokens().MutedForeground))
	}))
	i.Root.DescribedBy(e)
	return e
}
func (i *QuestionnaireItemParts) Choices(content func()) ui.Element {
	return ui.Column().Key(qChoicesSlot).Style(s.Width(s.Fill), s.MinWidth(0),
		s.Gap(func() float32 { return i.root.style().choicesGap })).Children(content)
}
func (i *QuestionnaireItemParts) control(key string, input bool, position func() int) *questionnaireAnswerControl {
	if slices.ContainsFunc(i.runtime.order, func(control *questionnaireAnswerControl) bool { return control.value == key }) {
		panic("conversation: duplicate questionnaire answer " + key)
	}
	control := i.runtime.controls[key]
	if control == nil {
		control = &questionnaireAnswerControl{value: key, input: input}
		i.runtime.controls[key] = control
	}
	control.position = len(i.runtime.order)
	i.runtime.order = append(i.runtime.order, control)
	if position != nil {
		ui.Watch(position, func(index, _ int) {
			control.position = index
			slices.SortStableFunc(i.runtime.order, func(a, b *questionnaireAnswerControl) int { return cmp.Compare(a.position, b.position) })
			i.root.model.notify()
		})
	}
	ui.OnCleanup(func() {
		control.handle = ui.Element{}
		control.composing = false
		i.runtime.order = slices.DeleteFunc(i.runtime.order, func(item *questionnaireAnswerControl) bool { return item == control })
		i.c.Post(func() {
			model := i.root.model
			if !i.root.mounted || model.runtime[i.id] != i.runtime || control.handle.Valid() {
				return
			}
			delete(i.runtime.controls, key)
			delete(i.root.choiceHandlers, i.id+"\x00"+key)
			i.root.inputValidators[i.id] = slices.DeleteFunc(i.root.inputValidators[i.id], func(v questionnaireInputValidator) bool { return v.key == key })
			a := copyQuestionnaireAnswer(model.Answers[i.id])
			if control.input {
				questionnaireRemoveInput(&a, control.inputKey)
			} else {
				a.Values = slices.DeleteFunc(a.Values, func(value string) bool { return value == key })
				questionnaireInputMode(&a, questionnaireInputSelected(i.definition(), a))
			}
			model.Answers[i.id] = a
			model.notify()
		})
	})
	return control
}
func (i *QuestionnaireItemParts) Choice(value string, options ...QuestionnaireChoiceProps) ui.Element {
	p := QuestionnaireChoiceProps{}
	if len(options) > 0 {
		p = options[0]
	}
	option := func() control.Option {
		for _, n := range i.definition().Choices {
			if n.Value == value {
				return n
			}
		}
		return control.Option{}
	}
	label := func() string {
		if p.Label != "" {
			return p.Label
		}
		if name := option().Label; name != "" {
			return name
		}
		return value
	}
	description := func() string {
		if p.Description != "" {
			return p.Description
		}
		return option().Description
	}
	model, q := i.root.model, ui.Untrack(i.definition)
	r := i.control(value, false, p.OrderSource)
	disabled := func() bool {
		q := i.definition()
		return i.root.disabled() || q.Disabled || p.Disabled || slices.ContainsFunc(q.Choices, func(opt control.Option) bool { return opt.Value == value && opt.Disabled })
	}
	ui.Watch(disabled, func(disabled, _ bool) { r.disabled = disabled; model.notify() })
	r.defaultChecked = p.DefaultChecked
	if p.DefaultCheckedSource != nil {
		ui.Watch(p.DefaultCheckedSource, func(v, _ bool) { r.defaultChecked = v })
	}
	current := model.Answers[i.id]
	if r.defaultChecked {
		if !r.initialized && !i.runtime.hadAnswer && (q.Multiple || len(current.Values) == 0 && !questionnaireInputSelected(q, current)) {
			index := i.root.position(i.id)
			model.sourceSelect(model.effectiveQuestion(q, index), index, value)
		}
	}
	r.initialized = true
	set := func(on bool) {
		q := i.definition()
		answer := model.Answers[i.id]
		inputSelected := questionnaireInputSelected(q, answer)
		if on {
			if q.Multiple {
				if !slices.Contains(answer.Values, value) {
					answer.Values = append(slices.Clone(answer.Values), value)
				}
			} else {
				answer.Values = []string{value}
				questionnaireDeselectInputs(&answer)
				inputSelected = false
			}
			answer.Skipped = false
		} else if slices.Contains(answer.Values, value) {
			answer.Values = slices.DeleteFunc(slices.Clone(answer.Values), func(v string) bool { return v == value })
		}
		questionnaireInputMode(&answer, inputSelected)
		model.Answers[i.id] = answer
		model.notify()
	}
	if p.Checked != nil {
		ui.Watch(func() [2]uint64 {
			model.track()
			checked := uint64(0)
			if p.Checked.Get() {
				checked = 1
			}
			return [2]uint64{checked, model.resetVersion}
		}, func(v, _ [2]uint64) { set(v[0] == 1) })
	}
	checked := func() bool {
		model.track()
		answer := model.Answers[i.id]
		return !answer.Skipped && slices.Contains(answer.Values, value)
	}
	change := func(next bool) {
		event := QuestionnaireChoiceEvent{Value: value, Checked: next}
		if p.OnChange != nil {
			p.OnChange(&event)
		}
		if event.prevented {
			return
		}
		if p.Checked != nil {
			next = p.Checked.Peek()
		}
		set(next)
	}
	i.root.choiceHandlers[i.id+"\x00"+value] = change
	look, tokens := i.root.style, i.root.tokens
	button := ui.ButtonBase().Key(questionnaireChoiceKey(value)).Ref(&r.handle).Role(ui.RoleRadio).Checked(checked).
		Label(label).Description(description).Disabled(func() bool { return disabled() || !i.Active() }).Invalid(i.Invalid).
		DimDisabled(false).FocusRing(false).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(44), s.Align(s.Start), s.Dynamic(func() s.Attr {
		l, t := look(), tokens()
		return s.Of(s.Padding(l.choiceY, l.choiceX), s.Gap(l.choiceGap), s.Radius(t.Radius*l.choiceRadius),
			l.choice.attrs(i.root.fontScale()), l.choiceFace(t, checked(), i.Invalid()))
	})).OnClick(func() { change(!i.definition().Multiple || !checked()) })
	ui.Watch(func() bool { return i.definition().Multiple }, func(multiple, _ bool) {
		role := ui.RoleRadio
		if multiple {
			role = ui.RoleCheckBox
		}
		button.Role(role)
	})
	button.Style(s.When(disabled, s.Opacity(.5)))
	questionnaireTransition(button)
	if p.Handle != nil {
		button.Ref(p.Handle)
	}
	if i.root.props.ShortcutsSource != nil || i.root.props.QuestionsSource != nil {
		button.Description(func() string {
			shortcut := i.shortcut(value)
			if shortcut == "" {
				return p.Description
			}
			return strings.TrimSpace(description() + " " + ui.ShortcutText(0, questionnaireKey(shortcut)))
		})
	} else {
		shortcut := ui.Untrack(func() string { return i.shortcut(value) })
		if shortcut != "" {
			button.KeyShortcuts(0, questionnaireKey(shortcut))
		}
	}
	button.Children(func() {
		offset := func() float32 {
			if description() != "" {
				return 2
			}
			return 1.8
		}
		multiple := func() bool { return i.definition().Multiple }
		ui.Box().Key(qIndicatorSlot).Style(s.NoShrink(true), s.Y(offset), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				face, _, _ := look().indicator(tokens(), multiple(), checked())
				return face
			})).IgnoreInput(true).AccessHidden(true).Children(func() {
			ui.Show(checked, func() {
				ink := func() s.Color {
					_, ink, _ := look().indicator(tokens(), multiple(), true)
					return ink
				}
				ui.DynamicOn(multiple, func(multi bool) {
					if multi {
						ui.Icon(attachmentDefaultIcon("check")).Style(s.Width(14), s.Height(14), s.TextColor(ink))
						return
					}
					ui.Box().Style(s.Dynamic(func() s.Attr {
						_, color, size := look().indicator(tokens(), false, true)
						return s.Of(s.Width(size), s.Height(size), s.Radius(size/2), s.Background(color))
					}))
				})
			})
		})
		ui.Column().Key(qLabelSlot).Style(s.Grow(1), s.MinWidth(0),
			s.Gap(func() float32 { return look().labelGap }), s.LineHeight(1.375)).Children(func() {
			if p.Content != nil {
				ui.DynamicOn(checked, p.Content)
				return
			}
			ui.Text(label)
			ui.Show(func() bool { return description() != "" }, func() {
				ui.Text(description).Style(s.TextColor(func() s.Color { return tokens().MutedForeground }))
			})
		})
		shortcut := func() string { return i.shortcut(value) }
		ui.Show(func() bool { return shortcut() != "" }, func() {
			ui.Box().Key(qShortcutSlot).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
				s.Font("monospace"), s.FontWeight(500), s.LineHeight(1), s.Y(offset),
				s.Dynamic(func() s.Attr { return look().shortcut(i.root.fontScale(), tokens()) })).
				IgnoreInput(true).AccessHidden(true).Children(func() { ui.Text(shortcut) })
		})
	})
	ui.Watch(checked, func(selected, _ bool) { r.selected = selected })
	ui.Watch(func() bool {
		if !i.Active() || disabled() {
			return false
		}
		if i.definition().Multiple || checked() {
			return true
		}
		var first *questionnaireAnswerControl
		for _, candidate := range i.runtime.order {
			if candidate.input || candidate.disabled {
				continue
			}
			if first == nil {
				first = candidate
			}
			if slices.Contains(model.Answers[i.id].Values, candidate.value) {
				return false
			}
		}
		return first == r
	}, func(tab, _ bool) { button.TabStop(tab) })
	i.controls = append(i.controls, button)
	return button
}

func QuestionnaireChoiceDescription(text string) ui.Element {
	tokens := theme.TokensReader()
	return ui.Text(text).Style(s.TextColor(func() s.Color { return tokens().MutedForeground }))
}

func (i *QuestionnaireItemParts) Input(options ...QuestionnaireInputProps) ui.Element {
	p := QuestionnaireInputProps{}
	if len(options) > 0 {
		p = options[0]
	}
	label := func() string {
		if p.Label != "" {
			return p.Label
		}
		if text := i.definition().InputLabel; text != "" {
			return text
		}
		return "Your answer"
	}
	placeholder := func() string {
		if p.Placeholder != "" {
			return p.Placeholder
		}
		return i.definition().Placeholder
	}
	key := p.Key
	if strings.ContainsRune(key, '\x00') {
		panic("conversation: Questionnaire Input Key cannot contain NUL")
	}
	if key == "" {
		i.inputCount++
		if i.inputCount > 1 {
			key = fmt.Sprintf("\x00input:%d", i.inputCount)
		}
	}
	model, q := i.root.model, ui.Untrack(i.definition)
	r := i.control("\x00input"+key, true, p.OrderSource)
	r.inputKey = key
	disabled := func() bool {
		return i.root.disabled() || i.definition().Disabled || p.Disabled || p.DisabledSource != nil && p.DisabledSource()
	}
	ui.Watch(disabled, func(v, _ bool) { r.disabled = v; model.notify() })
	a := model.Answers[i.id]
	if key != "" {
		questionnaireManageInputs(q, &a)
	}
	r.defaultValue = p.DefaultValue
	if p.DefaultValueSource != nil {
		ui.Watch(p.DefaultValueSource, func(v, _ string) { r.defaultValue = v })
	}
	if !r.initialized && !i.runtime.hadAnswer && r.defaultValue != "" {
		questionnaireSetInput(q, &a, key, r.defaultValue, q.Multiple || len(a.Values) == 0 && !questionnaireInputSelected(q, a))
	}
	r.initialized = true
	model.Answers[i.id] = a
	text, selected := questionnaireInputValue(q, a, key)
	r.text, r.selected = text, selected
	value := ui.NewSignal(text)
	if p.Value != nil {
		ui.Watch(func() struct {
			value string
			reset uint64
		} {
			model.track()
			return struct {
				value string
				reset uint64
			}{p.Value.Get(), model.resetVersion}
		}, func(v, _ struct {
			value string
			reset uint64
		}) {
			r.controlledText = v.value
			model.setInputText(i.definition(), i.position(), key, v.value)
			model.notify()
		})
	}
	props := control.InputProps{Label: ui.Untrack(label), Placeholder: ui.Untrack(placeholder), PlaceholderSource: placeholder, ReadOnly: p.ReadOnly,
		Password: p.Password, Search: p.Search, InvalidSource: i.Invalid}
	var editor ui.Element
	switch {
	case p.EditorWithProps != nil:
		editor = p.EditorWithProps(value, props)
		questionnaireTransition(editor)
	case p.Editor != nil:
		editor = p.Editor(value)
		questionnaireTransition(editor)
	default:
		editor = control.Input(value, props)
	}
	editor.Key(struct {
		Slot questionnaireSlot
		Key  string
	}{qInputSlot, key}).Ref(&r.handle).Label(label).
		ReadOnly(p.ReadOnly).Disabled(func() bool { return disabled() || !i.Active() }).DimDisabled(false).Invalid(i.Invalid).
		Style(s.MinWidth(0), s.Width(s.Fill), s.When(func() bool { return i.c.Size().Get().Width < 640 }, s.MinHeight(44)))
	if p.Handle != nil {
		editor.Ref(p.Handle)
	}
	editor.ObserveInput(func(event ui.InputEvent) {
		if !editor.Focused() {
			return
		}
		switch event.Kind {
		case ui.InputCompose:
			r.composing = event.Text != ""
		case ui.InputText:
			r.composing = false
		}
		i.runtime.composing = r.composing
	}).OnFocusLeave(func() {
		r.composing = false
		i.runtime.composing = false
	})
	editor.OnChange(func() {
		q := i.definition()
		if p.ReadOnly {
			value.Set(r.text)
			return
		}
		if r.composing {
			return
		}
		text := value.Peek()
		previous := r.controlledText
		event := QuestionnaireInputEvent{Value: text}
		if p.OnInput != nil {
			p.OnInput(&event)
		}
		if p.Value != nil && event.prevented {
			value.Set(p.Value.Peek())
			return
		}
		if event.prevented {
			answer := model.Answers[i.id]
			questionnaireSetInput(q, &answer, key, text, r.selected)
			model.Answers[i.id] = answer
		} else {
			if p.OnChange != nil {
				p.OnChange(text)
			}
			if p.Value != nil {
				text = p.Value.Peek()
				if text == previous {
					value.Set(text)
					return
				}
			}
			model.setInputText(i.definition(), i.position(), key, text)
		}
		model.notify()
	})
	ui.Watch(func() QuestionnaireInputValue {
		model.track()
		text, selected := questionnaireInputValue(i.definition(), model.Answers[i.id], key)
		return QuestionnaireInputValue{Key: key, Text: text, Selected: selected}
	}, func(v, _ QuestionnaireInputValue) { r.text, r.selected = v.Text, v.Selected; value.Set(v.Text) })
	if p.Validate != nil {
		i.root.inputValidators[i.id] = append(i.root.inputValidators[i.id], questionnaireInputValidator{r.value, func() string {
			text, selected := questionnaireInputValue(i.definition(), model.Answers[i.id], key)
			if selected && !r.disabled && strings.TrimSpace(text) != "" {
				return p.Validate(text)
			}
			return ""
		}})
	}
	i.controls = append(i.controls, editor)
	return editor
}

func (i *QuestionnaireItemParts) Error(text ...string) ui.Element {
	i.errorCount++
	message := func() string {
		i.root.model.track()
		if len(text) > 0 && text[0] != "" {
			return text[0]
		}
		if err := i.root.model.Errors[i.id]; err != "" {
			return err
		}
		q := i.definition()
		if q.Error != "" {
			return q.Error
		}
		if q.Invalid {
			return "This answer is invalid."
		}
		if q.Required {
			return "Choose an answer to continue."
		}
		return "Choose an answer or skip this question."
	}
	hidden := func() bool { return !i.Invalid() }
	e := ui.Text(message).Key(struct {
		Slot  questionnaireSlot
		Index int
	}{qErrorSlot, i.errorCount}).
		Role(ui.RoleAlert).Hidden(hidden).AccessHidden(hidden).
		Style(s.Dynamic(func() s.Attr {
			look := i.root.style()
			return s.Of(look.errorText.attrs(i.root.fontScale()), s.Margin(look.errorTop, 0, 0, 0), s.TextColor(i.root.tokens().Destructive))
		}))
	i.Root.ErrorMessage(e)
	for _, control := range i.controls {
		control.ErrorMessage(e)
	}
	return e
}

func (p *QuestionnaireParts) Actions(content func()) ui.Element {
	return ui.Box().Key(qActionsSlot).Style(s.Columns(s.Tracks(s.Fr(1), s.FitContent(), s.FitContent())), s.Width(s.Fill),
		s.MinWidth(0), s.MinHeight(func() float32 {
			if p.c.Size().Get().Width < 640 {
				return 44
			}
			return p.style().actionsHeight
		}), s.Gap(func() float32 { return p.style().actionsGap }), s.Align(s.Center)).Children(content)
}
func (p *QuestionnaireParts) Previous(opts ...QuestionnaireActionProps) ui.Element {
	return p.action(qPrevious, func() bool { v := p.State(); return v.Total > 1 && !v.First }, "Previous", control.Outline, opts)
}
func (p *QuestionnaireParts) Skip(opts ...QuestionnaireActionProps) ui.Element {
	return p.action(qSkip, func() bool { return p.State().Current > 0 && !p.props.Questions[p.model.Index].Required }, "Skip", control.Outline, opts)
}
func (p *QuestionnaireParts) Next(opts ...QuestionnaireActionProps) ui.Element {
	return p.action(qNext, func() bool { v := p.State(); return v.Total > 1 && !v.Last }, "Next", control.Default, opts)
}
func (p *QuestionnaireParts) Submit(opts ...QuestionnaireActionProps) ui.Element {
	return p.action(qSubmit, func() bool { v := p.State(); return v.Total > 0 && v.Last }, "Submit", control.Default, opts)
}
func (p *QuestionnaireParts) Reset(opts ...QuestionnaireActionProps) ui.Element {
	return p.action(qReset, func() bool { return true }, "Reset", control.Outline, opts)
}
func (p *QuestionnaireParts) action(kind questionnaireActionKind, visible func() bool, label string, variant control.Variant, opts []QuestionnaireActionProps) ui.Element {
	o := QuestionnaireActionProps{}
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Label != "" {
		label = o.Label
	}
	if o.LabelSource != nil {
		label = ""
	}
	if o.Variant != nil {
		variant = *o.Variant
	}
	hidden := func() bool { return !visible() }
	disabled := func() bool {
		return p.disabled() || o.Disabled || o.DisabledSource != nil && o.DisabledSource() || hidden()
	}
	button := control.Button(label, control.ButtonProps{Variant: variant, Size: o.Size, DisabledSource: disabled}).
		Key(kind).Hidden(hidden).AccessHidden(hidden).IgnoreInput(hidden).
		Style(s.When(func() bool { return p.c.Size().Get().Width < 640 }, s.MinHeight(44))).
		OnClick(func() {
			e := QuestionnaireResetEvent{}
			if o.OnClick != nil {
				o.OnClick(&e)
			}
			if !e.prevented {
				p.model.pending = append(p.model.pending, questionnaireAction{kind: kind})
				p.model.notify()
			}
		})
	if o.LabelSource != nil {
		button.Label(o.LabelSource).Children(func() { ui.Text(o.LabelSource).Style(s.SingleLine(true)) })
	}
	column := 1
	if kind == qSkip {
		column = 2
	}
	if kind == qNext || kind == qSubmit {
		column = 3
	}
	if kind != qReset {
		button.Style(s.ColumnStart(int16(column)), s.RowStart(1))
	}
	if column > 1 {
		button.Style(s.JustifySelf(s.End))
	} else {
		button.Style(s.JustifySelf(s.Start))
	}
	return button
}
func (i *QuestionnaireItemParts) Header(content func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(content)
}
func questionnaireTransition(e ui.Element) {
	e.Style(motion.Feedback(ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.4, 0, .2, 1)}, Colors: true}))
}

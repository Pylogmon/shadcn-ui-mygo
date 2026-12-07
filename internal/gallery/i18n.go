package gallery

import (
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

const (
	LocaleEnglish = "en"
	LocaleChinese = "zh-Hans"
)

// English source messages are also their keys. Untranslated technical names,
// code samples and user-entered text keep their original spelling.
//
//go:embed locales/*.json
var localeFiles embed.FS

var messages = func() *i18n.Catalog {
	files, err := fs.Sub(localeFiles, "locales")
	if err != nil {
		panic(err)
	}
	catalog, err := i18n.NewCatalog(files, LocaleEnglish)
	if err != nil {
		panic(err)
	}
	i18n.Register(catalog)
	return catalog
}()

func tr(source string) string {
	c := ui.Current()
	return messages.Format(c.Locale(), source, nil)
}

func trf(source string, args ...any) string {
	return fmt.Sprintf(tr(source), args...)
}

func localizedOptions(options []control.Option) []control.Option {
	return optionsInLocale(options, ui.Current().Locale())
}

func optionsInLocale(options []control.Option, locale string) []control.Option {
	if !strings.HasPrefix(locale, "zh") {
		return options
	}
	options = slices.Clone(options)
	for i := range options {
		options[i].Label = messages.Format(locale, options[i].Label, nil)
		options[i].Description = messages.Format(locale, options[i].Description, nil)
		options[i].Group = messages.Format(locale, options[i].Group, nil)
	}
	return options
}

func localizedChart(props display.ChartProps) display.ChartProps {
	return localizeChart(ui.Current(), props)
}

func localizeChart(c *ui.Context, props display.ChartProps) display.ChartProps {
	locale := c.Locale()
	props.Labels = slices.Clone(props.Labels)
	for i := range props.Labels {
		props.Labels[i] = messages.Format(locale, props.Labels[i], nil)
	}
	props.Series = slices.Clone(props.Series)
	for i := range props.Series {
		props.Series[i].Name = messages.Format(locale, props.Series[i].Name, nil)
	}
	return props
}

func localizedMenuItems(items []overlay.MenuItem) []overlay.MenuItem {
	items = slices.Clone(items)
	for i := range items {
		items[i].Label = tr(items[i].Label)
		items[i].Group = tr(items[i].Group)
		items[i].Children = localizedMenuItems(items[i].Children)
	}
	return items
}

func localizedMenubarItems(items []overlay.MenubarItem) []overlay.MenubarItem {
	items = slices.Clone(items)
	for i := range items {
		items[i].Label = tr(items[i].Label)
		items[i].Items = localizedMenuItems(items[i].Items)
	}
	return items
}

func localizedQuestions(questions []conversation.Question) []conversation.Question {
	questions = slices.Clone(questions)
	for i := range questions {
		questions[i].Title = tr(questions[i].Title)
		questions[i].Description = tr(questions[i].Description)
		questions[i].InputLabel = tr(questions[i].InputLabel)
		questions[i].Placeholder = tr(questions[i].Placeholder)
		questions[i].Choices = localizedOptions(questions[i].Choices)
	}
	return questions
}

func localizedQuestionnaireProgress(parts *conversation.QuestionnaireParts, label string) {
	window := ui.Current()
	format := func(state conversation.QuestionnaireSnapshot) string {
		if state.Total == 0 {
			return ""
		}
		message := messages.Format(window.Locale(), "Question %d of %d", nil)
		return fmt.Sprintf(message, state.Current, state.Total)
	}
	progress := parts.Progress(conversation.QuestionnaireProgressProps{
		Label: tr(label),
		Content: func(state conversation.QuestionnaireSnapshot) {
			if state.Total > 0 {
				ui.Text(format(state))
			}
		},
	})
	progress.Value(func() string { return format(parts.State()) })
}

func (s *State) languageSwitch() {
	c := ui.Current()
	locale, text, label := LocaleChinese, "中文", "Switch to Chinese"
	if strings.HasPrefix(c.Locale(), "zh") {
		locale, text, label = LocaleEnglish, "English", "Switch to English"
	}
	control.Button(text, control.ButtonProps{Variant: control.Ghost, Size: control.Small, Label: tr(label)}).Key("gallery-language").OnClick(func() {
		if s.OnLocaleChange != nil {
			s.OnLocaleChange(locale)
		} else {
			mygo.App.SetLocale(locale)
		}
	})
}

package main

import (
	"flag"

	"fmt"
	"image/png"
	"log"
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type appState struct {
	appearance theme.Controller
	form       conversation.QuestionnaireState
	saved      *ui.Signal[string]
	dark       *ui.Signal[bool]
}

func (a *appState) view() {
	ui.DynamicOn(a.dark.Get, a.render)
}

func (a *appState) render(dark bool) {
	a.appearance.Mode = theme.LightMode
	if dark {
		a.appearance.Mode = theme.DarkMode
	}
	a.appearance.Apply()
	t := theme.TokensOf()
	questions := []conversation.Question{{
		ID: "destinations", Title: "Where should the report go?", Required: true, Multiple: true, Freeform: true,
		Choices: []control.Option{{Value: "team", Label: "Team channel"}},
		DefaultAnswer: conversation.Answer{
			Values: []string{"team"}, Mode: conversation.QuestionnaireCombinedAnswer,
			Inputs: []conversation.QuestionnaireInputValue{{Key: "primary", Text: "team", Selected: true}, {Key: "secondary", Text: "review", Selected: true}},
		},
	}}
	values := ui.NewSignal(fmt.Sprintf("Current values: %q", a.form.FormValues(questions)["destinations"]))
	refresh := func() {
		a.saved.Set("")
		values.Set(fmt.Sprintf("Current values: %q", a.form.FormValues(questions)["destinations"]))
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(t.Background), s.TextColor(t.Foreground)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(28), s.Gap(18)).Children(func() {
			display.Typography("Delivery destinations", display.H2)
			ui.Text("Choose a channel and edit two independent destination labels.").Style(s.TextColor(t.MutedForeground))
			control.Switch(a.dark, control.SwitchProps{Label: "Dark appearance"})
			display.Card(func() {
				conversation.QuestionnaireWith(&a.form, conversation.QuestionnaireProps{
					Questions:      questions,
					OnAnswerChange: func(string, conversation.Answer) { refresh() },
					OnReset:        func(*conversation.QuestionnaireResetEvent) { refresh() },
					OnSubmit: func(map[string]conversation.Answer) {
						a.saved.Set(fmt.Sprintf("Saved destinations: %q", a.form.FormValues(questions)["destinations"]))
					},
				}, func(parts *conversation.QuestionnaireParts) {
					parts.Item("destinations", func(item *conversation.QuestionnaireItemParts) {
						item.Header(func() { item.Title(questions[0].Title) })
						item.Choices(func() {
							primary := control.Label("Primary destination")
							item.Input(conversation.QuestionnaireInputProps{Key: "primary", Label: "Primary destination"}).LabelledBy(primary)
							item.Choice("team")
							secondary := control.Label("Secondary destination")
							item.Input(conversation.QuestionnaireInputProps{Key: "secondary", Label: "Secondary destination", Validate: func(value string) string {
								if strings.ContainsRune(value, '!') {
									return "Remove ! from the secondary destination."
								}
								return ""
							}}).LabelledBy(secondary)
						})
						item.Error()
					})
					parts.Actions(func() {
						parts.Reset()
						parts.Submit(conversation.QuestionnaireActionProps{Label: "Save destinations"})
					})
				})
			})
			ui.Text(values).Style(s.FontSize(13))
			ui.Show(func() bool { return a.saved.Get() != "" }, func() { ui.Text(a.saved).Role(ui.RoleStatus) })
		})
	})
}

func main() {
	snapshot := flag.String("snapshot", "", "write a native PNG instead of opening a window")
	dark := flag.Bool("dark", false, "use dark appearance")
	flag.Parse()
	a := &appState{appearance: theme.Controller{Preset: "blue"}, dark: ui.NewSignal(*dark), saved: ui.NewSignal("")}
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		err = png.Encode(f, ui.Render(func() { c := ui.Current(); c.DisableAnimations(); a.view() }, 600, 680, 1))
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			log.Fatal(err, closeErr)
		}
		return
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Questionnaire inputs", Width: 600, Height: 680, Content: ui.View(a.view)}).Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

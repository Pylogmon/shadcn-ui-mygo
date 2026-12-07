package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type appState struct {
	code, result          *ui.Signal[string]
	checked, custom, dark *ui.Signal[bool]
}

func projectIssues(code string) []string {
	var issues []string
	if utf8.RuneCountInString(code) < 4 {
		issues = append(issues, "Use at least four characters.")
	}
	if strings.IndexFunc(code, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) >= 0 {
		issues = append(issues, "Use only letters and digits.")
	}
	return issues
}

func (a *appState) view() {
	ui.DynamicOn(a.dark.Get, a.render)
}

func (a *appState) render(dark bool) {
	mode := theme.LightMode
	if dark {
		mode = theme.DarkMode
	}
	appearance := theme.Controller{Mode: mode, Preset: "blue"}
	appearance.Apply()
	t := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(28), s.Gap(18), s.Background(t.Background), s.TextColor(t.Foreground)).Children(func() {
		display.Typography("Name your project", display.H2)
		ui.Text("Choose a code for this local project.").Style(s.TextColor(t.MutedForeground))
		control.Switch(a.dark, control.SwitchProps{Label: "Dark appearance"})
		control.Switch(a.custom, control.SwitchProps{Label: "Custom error content"})
		control.Button("Check project", control.ButtonProps{}).OnClick(func() {
			a.checked.Set(true)
			code := a.code.Peek()
			if len(projectIssues(code)) == 0 {
				a.result.Set("Project code ready: " + code)
			}
		})
		issues := ui.NewMemoFunc(func() []string {
			if !a.checked.Get() {
				return nil
			}
			return projectIssues(a.code.Get())
		}, slices.Equal)
		invalid := func() bool { return len(issues.Get()) != 0 }
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Role(ui.RoleGroup).Children(func() {
			label := control.Label("Project code").Style(s.When(invalid, s.TextColor(t.Destructive)))
			var input ui.Element
			control.InputGroup(control.InputGroupProps{Prefix: "project/"}, func() ui.Element {
				input = control.Input(a.code, control.InputProps{OnChange: func(string) { a.result.Set("") }})
				return input
			})
			input.LabelledBy(label).Invalid(invalid).DescribedBy(control.FieldDescription("A short identifier for your project."))
			ui.Dynamic(func() {
				messages := issues.Get()
				props := control.FieldErrorProps{Errors: messages}
				if len(messages) > 0 && a.custom.Get() {
					props.Label = strings.Join(messages, "\n")
					props.Content = func() {
						ui.Text("Project code requirements").Style(s.FontWeight(500))
						for _, issue := range messages {
							ui.Text(issue)
						}
					}
				}
				input.ErrorMessage(control.FieldError(props))
			})
		})
		ui.Show(func() bool { return a.result.Get() != "" }, func() { ui.Text(a.result).Role(ui.RoleStatus) })

	})
}

func main() {
	snapshot := flag.String("snapshot", "", "write a native PNG instead of opening a window")
	dark := flag.Bool("dark", false, "use dark appearance")
	custom := flag.Bool("custom", false, "use custom error content")
	flag.Parse()
	a := &appState{code: ui.NewSignal("ab!"), result: ui.NewSignal(""), checked: ui.NewSignal(true), dark: ui.NewSignal(*dark), custom: ui.NewSignal(*custom)}
	if *snapshot != "" {
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		err = png.Encode(f, ui.Render(func() { c := ui.Current(); c.DisableAnimations(); a.view() }, 600, 520, 1))
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			log.Fatal(err, closeErr)
		}
		return
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Field errors", Width: 600, Height: 520, Content: ui.View(a.view)}).Show()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

const previewCode = "package main\n\nfunc main() {\n    println(\"Hello, native Go\")\n}\n"

func (s *State) textLayout() {
	s.heading("Words, code and space.", "Readable documents, native code editing and considered loading states.")
	columns(func() { s.typographyPreview() }, func() { s.codePreview() })
	s.componentPreview("code-block", func() {
		s.codeBlockCompositions.nativeSource = func() bool {
			signalField(&s.appearanceChanged).Get()
			return s.Config.NativeMenus
		}
		s.codeBlockCompositions.view(s.Popovers, s.Window, s.Config.NativeMenus)
	})
	s.componentPreview("typography", func() {
		s.typographyCompositions.nativeSource = s.nativeMenus
		s.typographyCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
	s.loadingPreview()
	s.componentPreview("spinner", func() {
		s.spinnerCompositions.nativeSource = s.nativeMenus
		s.spinnerCompositions.view(s.Popovers, s.Config.NativeMenus, signalField(&s.loadingStatic))
	})
	s.componentPreview("separator", func() { s.separatorCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.scrollPreview()
	s.componentPreview("scroll-area", func() { s.scrollAreaCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("aspect-ratio", func() { s.aspectRatioCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("direction", func() { s.directionCompositions.view(s.Popovers, s.Config.NativeMenus) })
	s.componentPreview("kbd", func() {
		s.kbdCompositions.nativeSource = s.nativeMenus
		s.kbdCompositions.view(s.Popovers, s.Config.NativeMenus)
	})
}

func (s *State) typographyPreview() {
	c := ui.Current()
	details := signalField(&s.articleDetails)
	display.Card(func() {
		s.cardHeader("A readable article", "Semantic text with inline links, code and lists.")
		display.TypographyProse(func() {
			display.Typography(tr("Made for your desktop"), display.H2)
			display.TypographyRich(display.Paragraph, func() {
				ui.Text(tr("Compose with "))
				ui.Spans([]ui.Span{display.TypographyCodeSpan("ui.Context")})
				ui.Text(tr(" and explore the "))
				display.TypographyLink(tr("Typography guide"), "https://ui.shadcn.com/docs/components/typography")
				ui.Text(".")
			})
			display.Typography(tr("Clear content leaves room for your next idea."), display.Blockquote)
			display.TypographyList([]display.TypographyListItem{
				{Key: "state", Text: tr("Keep state in your application.")},
				{Key: "theme", Text: tr("Use semantic colors across your interface.")},
			}, display.TypographyListProps{Label: tr("Writing principles")})
			ui.Show(details.Get, func() {
				display.Typography(tr("A simple structure"), display.H3)
				display.TypographyTable(display.TypographyTableProps{Label: tr("Document structure"), Columns: []display.TypographyTableColumn{{Key: "block", Title: tr("Block")}, {Key: "purpose", Title: tr("Purpose")}}, Rows: []display.TypographyTableRow{{Key: "heading", Cells: []string{"Heading", "Introduce a section"}}, {Key: "body", Cells: []string{"Paragraph", "Explain an idea"}}}})
			})
		}).Label(tr("Preview article"))
		label := func() string {
			source := "Show article details"
			if details.Get() {
				source = "Hide article details"
			}
			return messages.Format(c.Locale(), source, nil)
		}
		control.StyleButton(ui.ButtonBase(), "", control.ButtonProps{Variant: control.Outline, Size: control.Small}).Label(label).Children(func() {
			ui.Text(label).IgnoreInput(true)
		}).OnClick(func() {
			details.Update(func(open bool) bool { return !open })
		})
		button := control.StyleButton(ui.ButtonBase(), "", control.ButtonProps{Variant: control.Ghost, Size: control.Small, Label: tr("Search with shortcut")})
		button.Children(func() {
			ui.Text(tr("Search components"))
			display.KbdShortcut(ui.Cmd, "K").Style(style.AlignSelf(style.Center))
		})
		button.OnClick(func() {
			signalField(&s.Command).Set(true)
		})
	})
}

func (s *State) codePreview() {
	if s.codeLanguage == nil || s.codeLanguage.Peek() == "" {
		s.codeLanguage = ui.NewSignal("go")
	}
	language := s.codeLanguage
	copyStatus := signalField(&s.codeCopied)
	display.Card(func() {
		s.cardHeader("A native code surface", "Select, copy and wrap the same read-only buffer.")
		control.RadioGroup(language, control.RadioGroupProps{Label: tr("Code highlighting"), Orientation: ui.Horizontal, Horizontal: true, Options: localizedOptions([]control.Option{{Value: "go", Label: "Go syntax"}, {Value: "text", Label: "Plain text"}})})
		ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
			control.Switch(signalField(&s.codeWrap), control.SwitchProps{Label: tr("Wrap code"), Size: control.Small})
			control.Switch(signalField(&s.codeCompact), control.SwitchProps{Label: tr("Compact code"), Size: control.Small})
			control.Checkbox(signalField(&s.codeDiff), tr("Highlight changes"), control.CheckboxProps{})
		})
		size := func() display.CodeBlockSize {
			if s.codeCompact.Get() {
				return display.CodeBlockSmall
			}
			return display.CodeBlockDefaultSize
		}
		lines := func() []display.CodeBlockLine {
			if s.codeDiff.Get() {
				return []display.CodeBlockLine{{Index: 2, Variant: display.CodeLineHighlighted}, {Index: 3, Variant: display.CodeLineAdded}}
			}
			return nil
		}
		display.CodeBlockWith(display.CodeBlockProps{Title: "hello.go", Label: tr("Source preview"), LanguageSource: language, Code: previewCode, WrapSource: s.codeWrap.Get, LineNumbers: true, StartLine: 10, Height: 168, SizeSource: size, LinesSource: lines, State: &s.codeExample}, display.CodeBlockSlots{
			Actions: func() {
				display.CodeBlockCopyButton(previewCode, display.CodeBlockCopyProps{Label: tr("Copy example"), OnCopy: func(string) { copyStatus.Set("Example copied") }, OnError: func(error) { copyStatus.Set("Could not copy example") }})
			},
			Footer: func() {
				ui.Text(tr("Read-only · numbers and change markers stay out of the clipboard.")).Style(style.FontSize(12))
			},
		})
		recipeStatus(copyStatus.Get, ui.RoleStatus, style.FontSize(14))
	})
}

func (s *State) loadingPreview() {
	static := signalField(&s.loadingStatic)
	display.Card(func() {
		s.cardHeader("Loading, with context", "A shared indicator follows the color of its surrounding content.")
		control.Switch(static, control.SwitchProps{Label: tr("Pause loading animations"), Size: control.Small})
		ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
			display.Spinner(display.SpinnerProps{StaticSource: static.Get, Label: tr("Preview loading indicator"), Description: tr("Refreshing your workspace")})
			display.Spinner(display.SpinnerProps{StaticSource: static.Get, Size: 24, Decorative: true})
			display.BadgeWith(tr("Syncing"), display.BadgeProps{Variant: display.BadgeSecondary, Leading: func() {
				display.Spinner(display.SpinnerProps{StaticSource: static.Get, Size: 12, Decorative: true})
			}})
			control.Button(tr("Sync workspace"), control.ButtonProps{LoadingSource: func() bool { return !static.Get() }, Variant: control.Outline})
		})
		control.Field(control.FieldProps{Label: tr("Workspace lookup")}, func() ui.Element {
			return control.InputGroup(control.InputGroupProps{InlineStart: func() {
				display.Spinner(display.SpinnerProps{StaticSource: static.Get, Decorative: true})
			}}, func() ui.Element {
				return control.Input(signalField(&s.layoutDraft), control.InputProps{Placeholder: tr("Search your workspace…")})
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Align(style.Center)).Children(func() {
			display.Skeleton(display.SkeletonProps{Circle: true, Height: 40, StaticSource: static.Get})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(8)).Children(func() {
				display.Skeleton(display.SkeletonProps{StaticSource: static.Get})
				display.Skeleton(display.SkeletonProps{StaticSource: static.Get}).Style(style.Width(style.Percent(75)))
			})
		})
	})
}

func (s *State) scrollPreview() {
	display.Card(func() {
		s.cardHeader("A window onto your content", "Native wheel and keyboard scrolling with MyGo scrollbars.")
		ui.Row().Style(style.Gap(8)).Children(func() {
			control.Button(tr("Start"), control.ButtonProps{Variant: control.Outline, Size: control.Small, Label: tr("Scroll to start")}).OnClick(func() {
				s.articleScroll.ScrollTo(0, 0)
			})
			control.Button(tr("End"), control.ButtonProps{Variant: control.Outline, Size: control.Small, Label: tr("Scroll to end")}).OnClick(func() {
				s.articleScroll.ScrollTo(s.articleScroll.MaxX(), s.articleScroll.MaxY())
			})
		})
		columns(func() {
			t := ui.Untrack(theme.TokensOf)
			display.ScrollAreaWith(display.ScrollAreaProps{State: scrollState(&s.articleScroll), Label: tr("Preview notes")}, func() {
				ui.Column().Style(style.Width(style.Fill), style.Padding(16), style.Gap(12)).Children(func() {
					for i := 1; i <= 20; i++ {
						ui.Textf(tr("Note %02d · Make room for your next idea."), i).Style(style.FontSize(14))
						display.Separator(false)
					}
				})
			}).Root.Style(style.Height(180), style.BorderWidth(1), style.BorderColor(t.Border), style.Radius(t.RadiusMD()))
		}, func() {
			display.AspectRatioWith(display.AspectRatioProps{Ratio: 16.0 / 9.0, Clip: true, Label: tr("Artwork preview")}, func() {
				ui.Image(avatarPortrait).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill)).Label(tr("Portrait illustration"))
			}).Style(style.Radius(ui.Untrack(theme.TokensOf).RadiusMD()))
		})
	})
}

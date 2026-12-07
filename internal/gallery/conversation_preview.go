package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/conversation"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/overlay"
)

type conversationPreviewState struct {
	ready                                bool
	helpful                              *ui.Signal[bool]
	reply, reviewNote                    *ui.Signal[string]
	fileState, fileSize, fileOrientation *ui.Signal[string]
	fileProgress                         *ui.Signal[float64]
	reportRemoved                        *ui.Signal[bool]
	files                                *ui.ScrollState
	trace                                conversation.TraceState
	traceStatus                          *ui.Signal[conversation.TraceStatus]
	result                               *ui.Signal[string]
	previewOpen, notesOpen               *ui.Signal[bool]
	notesTrigger                         ui.Element
	notesReturn, reportReturn            ui.Element
}

func (p *conversationPreviewState) initialize() {
	if p.ready {
		return
	}
	p.ready = true
	signalField(&p.fileState).Set(conversation.AttachmentUploading)
	signalField(&p.fileSize).Set("default")
	signalField(&p.fileOrientation).Set("horizontal")
	signalField(&p.fileProgress).Set(.64)
	signalField(&p.traceStatus).Set(conversation.Running)
	signalField(&p.reviewNote).Set("Check focus visibility in both appearances.")
	signalField(&p.result).Set("Ready for a review.")
}
func (p *conversationPreviewState) size() conversation.AttachmentSize {
	switch signalField(&p.fileSize).Get() {
	case "small":
		return conversation.AttachmentSmall
	case "xs":
		return conversation.AttachmentExtraSmall
	}
	return conversation.AttachmentDefault
}
func (p *conversationPreviewState) orientation() ui.Orientation {
	if signalField(&p.fileOrientation).Get() == "vertical" {
		return ui.Vertical
	}
	return ui.Horizontal
}

func (s *State) discussionPreview() {
	p := &s.conversationPreview
	p.initialize()
	display.Card(func() {
		s.cardHeader("Project discussion", "A message can hold a native action, editable text and pressed reactions.")
		conversation.Marker("Today", conversation.MarkerProps{Variant: conversation.Separator})
		conversation.Message(conversation.MessageProps{Sender: "Sofia", Avatar: func() { display.Avatar(display.AvatarProps{Fallback: "SD", Size: 32}) }}, func() {
			conversation.BubbleWith(conversation.BubbleProps{Key: "proposal", Variant: conversation.Secondary}, conversation.BubbleSlots{
				Content: func(face conversation.BubbleContentProps) {
					face.Trigger = &conversation.BubbleTrigger{Label: tr("Open review notes"), Handle: &p.notesTrigger, OnActivate: func() { p.notesReturn = p.notesTrigger; signalField(&p.notesOpen).Set(true) }}
					conversation.BubbleContent(face, func() { ui.Text(tr("I checked the focus states. Would you review the notes before we publish?")) })
				},
				Reactions: func() {
					conversation.BubbleReactions(conversation.BubbleReactionsProps{Interactive: true, Label: tr("Message reactions")}, func() {
						helpful := signalField(&p.helpful)
						count := func() int {
							if helpful.Get() {
								return 4
							}
							return 3
						}
						conversation.BubbleReaction(conversation.Reaction{Key: "helpful", Label: tr("Helpful"),
							CountSource: count, SelectedSource: helpful.Get, OnSelectedChange: func(on bool) {
								helpful.Set(on)
								signalField(&p.result).Set("Message reaction updated.")
							}})
					})
				},
			}).Style(style.Margin(0, 0, 18, 0))
		})
		conversation.Message(conversation.MessageProps{Sender: "You", Align: conversation.End}, func() {
			conversation.Bubble(conversation.BubbleProps{Key: "reply", Variant: conversation.Tinted}, func() { ui.Text(tr("Yes. I'll review keyboard navigation and check the report.")) })
		})
		control.Input(signalField(&p.reply), control.InputProps{Label: tr("Conversation reply"), Placeholder: tr("Write a reply…")})
		reply := signalField(&p.reply)
		ui.Show(func() bool { return reply.Get() != "" }, func() {
			conversation.Bubble(conversation.BubbleProps{Key: "draft", Variant: conversation.Ghost}, func() { ui.Text(reply) })
		})
	})
}
func (s *State) conversationFilesPreview() {
	p := &s.conversationPreview
	p.initialize()
	display.Card(func() {
		s.cardHeader("Review files", "Choose a presentation and try the transfer controls.")
		control.RadioGroup(signalField(&p.fileState), control.RadioGroupProps{Label: tr("Attachment state"), Horizontal: true, Options: localizedOptions([]control.Option{
			{Value: conversation.AttachmentIdle, Label: "Idle"}, {Value: conversation.AttachmentUploading, Label: "Uploading"}, {Value: conversation.AttachmentProcessing, Label: "Processing"}, {Value: conversation.AttachmentError, Label: "Failed"}, {Value: conversation.AttachmentDone, Label: "Done"},
		})}).Style(style.Wrap(true))
		control.RadioGroup(signalField(&p.fileSize), control.RadioGroupProps{Label: tr("Attachment size"), Horizontal: true, Options: localizedOptions([]control.Option{{Value: "default", Label: "Default size"}, {Value: "small", Label: "Small size"}, {Value: "xs", Label: "Extra small size"}})}).Style(style.Wrap(true))
		control.RadioGroup(signalField(&p.fileOrientation), control.RadioGroupProps{Label: tr("Attachment orientation"), Horizontal: true, Options: localizedOptions([]control.Option{{Value: "horizontal", Label: "Horizontal files"}, {Value: "vertical", Label: "Vertical files"}})}).Style(style.Wrap(true))
		state, progress := signalField(&p.fileState), signalField(&p.fileProgress)
		removed, result := signalField(&p.reportRemoved), signalField(&p.result)
		preview := func() { signalField(&p.previewOpen).Set(true) }
		type presentation struct {
			size     conversation.AttachmentSize
			vertical bool
			removed  bool
		}
		ui.DynamicOn(func() presentation {
			return presentation{p.size(), p.orientation() == ui.Vertical, removed.Get()}
		}, func(view presentation) {
			group := conversation.AttachmentGroupWith(conversation.AttachmentGroupProps{State: scrollState(&p.files), Label: tr("Review attachments")}, func() {
				orientation := ui.Horizontal
				if view.vertical {
					orientation = ui.Vertical
				}
				if !view.removed {
					props := conversation.AttachmentProps{ID: "report", Name: "audit-report.pdf", MediaType: "application/pdf", SizeBytes: 284000,
						StateSource: state.Get, ProgressSource: progress.Get, Size: view.size, Orientation: orientation,
						OpenLabel: tr("Preview report"), OpenHandle: &p.reportReturn, OnOpen: preview, OnCancel: func() {
							state.Set(conversation.AttachmentError)
							result.Set("Transfer canceled. You can retry the report.")
						}, OnRetry: func() {
							state.Set(conversation.AttachmentUploading)
							progress.Set(.25)
							result.Set("Report transfer restarted.")
						}, OnRemove: func() { removed.Set(true); result.Set("Report removed from this review.") }}
					if view.vertical {
						props.OnOpen = nil
					}
					card := conversation.Attachment(props)
					if !view.vertical {
						card.Style(style.Width(300))
					}
				}
				for _, file := range []struct {
					id, name, kind, state string
					bytes                 int64
				}{{"tokens", "design-tokens.json", "application/json", conversation.AttachmentIdle, 2480}, {"archive", "screenshots.zip", "application/zip", conversation.AttachmentError, 942000}, {"approved", "review-notes.md", "text/markdown", conversation.AttachmentDone, 1840}} {
					card := conversation.Attachment(conversation.AttachmentProps{ID: file.id, Name: file.name, MediaType: file.kind,
						SizeBytes: file.bytes, State: file.state, Size: view.size, Orientation: orientation})
					if !view.vertical {
						card.Style(style.Width(230))
					}
				}
			}).Style(style.Width(style.Fill))
			if view.vertical {
				group.Style(style.Height(190))
			} else {
				group.Style(style.Height(84))
			}
		})
		ui.Show(func() bool { return !removed.Get() && state.Get() == conversation.AttachmentUploading }, func() {
			control.Slider(progress, control.SliderProps{Min: 0, Max: 1, Step: .05, Label: tr("Report progress"), FormatValue: func(_ int, value float64) string { return fmt.Sprintf("%.0f%%", value*100) }})
		})
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			ui.Show(func() bool { return p.orientation() == ui.Vertical && !removed.Get() }, func() {
				control.Button(tr("Preview report"), control.ButtonProps{Size: control.Small, Variant: control.Outline}).
					Ref(&p.reportReturn).OnClick(preview)
			})
			control.Button(tr("Complete transfer"), control.ButtonProps{Size: control.Small, DisabledSource: func() bool {
				current := state.Get()
				return removed.Get() || current != conversation.AttachmentUploading && current != conversation.AttachmentProcessing
			}}).OnClick(func() {
				state.Set(conversation.AttachmentDone)
				progress.Set(1)
				result.Set("Report transfer complete.")
			})
			ui.Show(removed, func() {
				control.Button(tr("Restore report"), control.ButtonProps{Size: control.Small, Variant: control.Outline}).OnClick(func() {
					removed.Set(false)
					state.Set(conversation.AttachmentIdle)
					result.Set("Report restored to this review.")
				})
			})
		})
		ui.Text(result).Style(style.FontSize(13)).Role(ui.RoleStatus)
	})
}
func (s *State) conversationTracePreview() {
	p := &s.conversationPreview
	p.initialize()
	display.Card(func() {
		s.cardHeader("Review progress", "Expand a step to edit the notes used by this review.")
		status := signalField(&p.traceStatus)
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			control.Button(tr("Finish review"), control.ButtonProps{Size: control.Small, DisabledSource: func() bool { return status.Get() == conversation.Complete }}).OnClick(func() {
				status.Set(conversation.Complete)
			})
			control.Button(tr("Report a problem"), control.ButtonProps{Size: control.Small, Variant: control.Outline}).OnClick(func() {
				status.Set(conversation.Error)
			})
			control.Button(tr("Resume review"), control.ButtonProps{Size: control.Small, Variant: control.Ghost}).OnClick(func() {
				status.Set(conversation.Running)
			})
		})
		conversation.Trace(&p.trace, []conversation.TraceStep{
			{ID: "tokens", Title: tr("Loaded design tokens"), Status: conversation.Complete, Detail: "Semantic colors, type scale and corner radii are ready."},
			{ID: "accessibility", Title: tr("Review accessibility"), StatusSource: status.Get, Detail: "Try the actual editor below, then open the notes sheet.", KeepMounted: true, Content: func() {
				control.Input(signalField(&p.reviewNote), control.InputProps{Label: tr("Review note"), Placeholder: tr("Add a review note…")})
				opener := control.Button(tr("Open notes sheet"), control.ButtonProps{Size: control.Small, Variant: control.Outline})
				opener.OnClick(func() {
					p.notesReturn = opener
					signalField(&p.notesOpen).Set(true)
				})
			}},
			{ID: "reference", Title: tr("Open shadcn reference"), Status: conversation.Complete, URL: "https://ui.shadcn.com/create"},
		})
	})
}

type conversationPreviewOwnerKey struct{}
type conversationPreviewOwner struct{ state *conversationPreviewState }

func (o *conversationPreviewOwner) Close() error {
	p := o.state
	signalField(&p.previewOpen).Set(false)
	signalField(&p.notesOpen).Set(false)
	p.notesReturn, p.reportReturn = ui.Element{}, ui.Element{}

	return nil
}

func (s *State) conversationPreviewDialogs() {
	p := &s.conversationPreview
	_ = ui.Box().Key(conversationPreviewOwnerKey{}).Style(style.Position(style.Absolute), style.Width(0), style.Height(0)).AccessHidden(true).IgnoreInput(true)
	owner := new(conversationPreviewOwner{p})
	ui.OnCleanup(func() { owner.Close() })
	overlay.Dialog(signalField(&p.previewOpen), overlay.DialogProps{Title: tr("Report preview"), Description: tr("A local preview of the review report."), Width: 540, ReturnFocus: &p.reportReturn}, func() {
		display.CodeBlock(display.CodeBlockProps{Title: "audit-report.json", Language: "json", Code: "{\n  \"review\": \"keyboard and focus\",\n  \"status\": \"ready\"\n}", Height: 150, HideCopy: false})
		control.Button(tr("Close report preview"), control.ButtonProps{Size: control.Small}).OnClick(func() {
			signalField(&p.previewOpen).Set(false)
		})
	})
	overlay.Sheet(signalField(&p.notesOpen), overlay.SheetProps{Title: tr("Review notes"), Description: tr("Your notes stay with this conversation."), Side: overlay.Right, Size: 400, ReturnFocus: &p.notesReturn}, func() {
		control.Textarea(signalField(&p.reviewNote), control.TextareaProps{Label: tr("Review notes editor"), Placeholder: tr("Write a review note…")}).Style(style.MinHeight(160))
		control.Button(tr("Save review notes"), control.ButtonProps{}).OnClick(func() {
			signalField(&p.notesOpen).Set(false)
			signalField(&p.result).Set("Review notes saved.")
		})
	})
}

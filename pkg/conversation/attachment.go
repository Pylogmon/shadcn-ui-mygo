package conversation

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/internal/indicator"
	"github.com/pylogmon/shadcn-ui-mygo/internal/shimmer"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

type AttachmentSize uint8

const (
	AttachmentDefault AttachmentSize = iota
	AttachmentSmall
	AttachmentExtraSmall
)
const (
	AttachmentIdle       = "idle"
	AttachmentUploading  = "uploading"
	AttachmentProcessing = "processing"
	AttachmentError      = "error"
	AttachmentDone       = "done"
)

type AttachmentMediaVariant uint8

const (
	AttachmentIconMedia AttachmentMediaVariant = iota
	AttachmentImageMedia
)

type AttachmentProps struct {
	// AlignSelf positions the whole attachment across its parent's axis; zero is Start.
	AlignSelf       s.Alignment
	Name, MediaType string
	SizeBytes       int64
	// ID supplies stable identity when attachments move within a group.
	ID string
	// Empty and the legacy "ready" state mean done. Progress is 0..1;
	// it is display data and never starts an upload or changes itself.
	State          string
	StateSource    func() string
	Progress       float64
	ProgressSource func() float64
	Size           AttachmentSize
	Orientation    ui.Orientation
	Disabled       bool
	DisabledSource func() bool
	Description    string
	Icon           *ui.SVG
	Image          ui.ImageSource
	ImageAlt       string
	HideMedia      bool
	// Preview is the compatible custom media slot. It runs during this build.
	Preview func()
	// OnOpen retains the compatible separate Open action. Use the compound
	// Trigger for a whole-card action while child controls keep their input.
	OpenLabel                     string
	OpenHandle                    *ui.Element
	OnOpen, OnRemove              func()
	OnCancel, OnRetry, OnDownload func()
	// Native file drops are an opt-in composition extension. The application
	// receives paths and owns validation, transport and durable state.
	OnDropFiles func([]string)
}

func FileSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", max(0, bytes))
	}
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	}
	if bytes < 1024*1024*1024 {
		return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB", float64(bytes)/(1024*1024*1024))
}

type attachmentIdentity struct{ id string }
type attachmentTriggerKey struct{}

// AttachmentParts contains only this build's slots. Keep durable editor,
// transfer and dialog state in the application, rather than retaining parts.
type AttachmentParts struct {
	Root, MediaRoot, ContentRoot, ActionsRoot, TriggerRoot ui.Element
	props                                                  AttachmentProps
	style                                                  func() attachmentStyle
	state                                                  func() string
	hasMedia, hasContent, triggered                        bool
}

func attachmentState(value string) (string, bool) {
	switch value {
	case "", "ready", AttachmentDone:
		return AttachmentDone, true
	case AttachmentIdle, AttachmentUploading, AttachmentProcessing, AttachmentError:
		return value, true
	default:
		return AttachmentDone, false
	}
}

// AttachmentWith builds the source's compound slots without implicit media,
// content or actions. Trigger makes the surface a real native button while
// child controls keep their own hit testing, keys and accessibility identities.
func AttachmentWith(p AttachmentProps, build func(*AttachmentParts)) AttachmentParts {
	if !attachmentSnapScope() {
		return attachmentWith(p, build, true)
	}
	// Expand the native snap area without changing the card's painted box
	// or its space in the strip. Focus reveal uses this same snap ancestor.
	const inset = attachmentSnapInset
	stop := ui.Row().Style(s.MinWidth(0), s.NoShrink(true), s.AlignSelf(max(s.Start, p.AlignSelf)), s.MarginStart(-inset), s.MarginEnd(-inset), s.PaddingStart(inset), s.PaddingEnd(inset), s.SnapAlignX(s.Start))
	if p.ID != "" {
		stop.Key(attachmentIdentity{p.ID})
	}
	var parts AttachmentParts
	stop.Children(func() {
		withAttachmentSnap(false, func() { parts = attachmentWith(p, build, false) })
	})
	return parts
}

func attachmentWith(p AttachmentProps, build func(*AttachmentParts), snap bool) AttachmentParts {
	readState := func() string {
		if p.StateSource != nil {
			return p.StateSource()
		}
		return p.State
	}
	state := func() string {
		value, _ := attachmentState(readState())
		return value
	}
	busy := func() bool { return state() == AttachmentUploading || state() == AttachmentProcessing }
	disabled := func() bool { return p.Disabled || p.DisabledSource != nil && p.DisabledSource() }
	valid := true
	if p.Size > AttachmentExtraSmall {
		p.Size, valid = AttachmentDefault, false
	}
	if p.Orientation != 0 && p.Orientation != ui.Horizontal && p.Orientation != ui.Vertical {
		p.Orientation, valid = ui.Horizontal, false
	}
	c, tokens := ui.Current(), theme.TokensReader()
	style := func() attachmentStyle { return attachmentStyleOf(tokens().Style, p.Size) }
	root := ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.NoShrink(true),
		s.AlignSelf(max(s.Start, p.AlignSelf)), s.Wrap(true), s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			t, look := tokens(), style()
			border := t.Border
			edge := s.BorderStyle(s.Solid)
			switch state() {
			case AttachmentIdle:
				edge = s.BorderStyle(s.Dashed)
			case AttachmentError:
				border = t.Destructive.Alpha(.3)
			}
			return s.Of(s.Gap(look.gap), s.Radius(t.Radius*look.cardRadius), s.BorderColor(border), edge,
				s.Background(t.Card), s.TextColor(t.CardForeground), s.FontSize(theme.ControlFontSizeIn(c, look.font, 0)), s.LineHeight(look.line),
				s.FocusWithin(s.Shadow(s.BoxShadow{Spread: 1, Color: t.FocusRingColor().Alpha(look.focusAlpha)})))
		})).Role(ui.RoleGroup).Label(p.Name).Disabled(disabled).DimDisabled(false).
		Invalid(func() bool {
			_, validState := attachmentState(readState())
			progress := attachmentProgress(p)
			return !valid || !validState || math.IsNaN(progress) || math.IsInf(progress, 0)
		}).FocusRing(false).Busy(busy)
	if snap {
		root.Style(s.SnapAlignX(s.Start))
	}
	if p.ID != "" {
		root.Key(attachmentIdentity{p.ID})
	}
	if p.Orientation == ui.Vertical {
		root.Style(s.Direction(s.Vertical), s.Width(96))
	} else {
		root.Style(s.MinWidth(160), s.Align(s.Center))
	}
	a := AttachmentParts{Root: root, props: p, state: state, style: style}
	root.Children(func() {
		if build != nil {
			build(&a)
		}
	})
	if a.triggered {
		root.Style(s.Dynamic(func() s.Attr {
			if disabled() {
				return s.Of()
			}
			return s.Hover(s.Background(tokens().Muted.Alpha(.5)))
		}))
	}
	if p.OnDropFiles != nil {
		root.OnFileDrop(func(paths []string) { p.OnDropFiles(slices.Clone(paths)) })
	}
	motion.ApplyTransition(root)
	return a
}
func (a *AttachmentParts) padding() {
	if a.hasMedia {
		a.Root.Style(s.Dynamic(func() s.Attr { return s.Padding(a.style().mediaPad) }))
	} else if a.hasContent {
		a.Root.Style(s.Dynamic(func() s.Attr {
			look := a.style()
			return s.Padding(look.contentY, look.contentX)
		}))
	}
	if a.props.Orientation == ui.Vertical && a.hasContent {
		a.Root.Style(s.Width(120))
	}
}
func (a *AttachmentParts) Media(variant AttachmentMediaVariant, content func()) ui.Element {
	tokens := theme.TokensReader()
	media := ui.Box().Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip))
	if a.props.Orientation == ui.Vertical {
		media.Style(s.Width(s.Percent(100)), s.AspectRatio(1))
	} else {
		size := func() float32 { return a.style().media }
		media.Style(s.Width(size), s.Height(size))
	}
	media.Style(s.Dynamic(func() s.Attr {
		t, state := tokens(), a.state()
		background, foreground := t.Muted, t.Foreground
		if state == AttachmentError {
			background, foreground = t.Destructive.Alpha(.1), t.Destructive
		}
		opacity := float32(1)
		if variant == AttachmentImageMedia && state != AttachmentIdle && state != AttachmentDone {
			opacity = .6
		}
		return s.Of(s.Radius(t.Radius*a.style().mediaRadius), s.Background(background), s.TextColor(foreground), s.Opacity(opacity))
	}))
	a.hasMedia, a.MediaRoot = true, media
	a.padding()
	return media.Children(func() {
		if content != nil {
			content()
		}
	})
}
func (a *AttachmentParts) Content(content func()) ui.Element {
	box := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.LineHeight(1.25))
	if a.props.Orientation == ui.Vertical {
		box.Style(s.Width(s.Fill), s.Padding(0, 4, 0, 4))
	} else {
		box.Style(s.Basis(0))
	}
	a.hasContent, a.ContentRoot = true, box
	a.padding()
	return box.Children(func() {
		if content != nil {
			content()
		}
	})
}
func (a *AttachmentParts) Title(text string) ui.Element {
	tokens := theme.TokensReader()
	size := ui.Untrack(func() float32 { return theme.ControlFontSize(a.style().font, 0) })
	measure := ui.Font{Family: ui.Untrack(ui.Current().Theme).Font, Size: size, Weight: 500}
	return shimmer.Text(text, shimmer.Props{
		ActiveWhen:  func() bool { return a.state() == AttachmentUploading || a.state() == AttachmentProcessing },
		BaseSource:  func() s.Color { return tokens().CardForeground },
		Font:        ui.Font{Weight: 500},
		MeasureFont: &measure,
	}).Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.SingleLine(true), s.Ellipsis("…"))
}
func (a *AttachmentParts) Description(text string) ui.Element {
	return a.description(func() string { return text })
}

func (a *AttachmentParts) description(text func() string) ui.Element {
	c, tokens := ui.Current(), theme.TokensReader()
	fg := func() s.Color {
		t := tokens()
		if a.state() == AttachmentError {
			return t.Destructive.Alpha(.8)
		}
		return t.MutedForeground
	}
	return ui.Text(text).Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Margin(2, 0, 0, 0), s.FontSize(func() float32 { return theme.ControlFontSizeIn(c, 12, 0) }), s.LineHeight(4.0/3), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(fg))
}
func (a *AttachmentParts) Actions(content func()) ui.Element {
	box := ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.ZIndex(20))
	if a.props.Orientation == ui.Vertical {
		box.Style(s.Position(s.Absolute), s.Top(12), s.Right(12), s.Gap(4))
	}
	a.ActionsRoot = box
	return box.Children(func() {
		if content != nil {
			content()
		}
	})
}

// Action returns an icon-sized ghost Button. The caller may replace its
// children or attach an OnClick callback.
func (a *AttachmentParts) Action(label string, icon *ui.SVG) ui.Element {
	return control.Button("", control.ButtonProps{Variant: control.Ghost, Size: control.IconExtraSmall, Icon: icon, Label: label})
}
func (a *AttachmentParts) Trigger(label string) ui.Element {
	a.triggered, a.TriggerRoot = true, a.Root
	a.Root.Role(ui.RoleButton).Label(label).Focusable().Style(s.Cursor(s.CursorPointer))
	return a.Root
}

// ButtonTrigger is a native button over the card's media and content. Actions
// remain sibling controls. Use Trigger for compositions with an interactive
// body, such as an editor.
func (a *AttachmentParts) ButtonTrigger(label string) ui.Element {
	return a.overlayTrigger(ui.ButtonBase().Key(attachmentTriggerKey{}), label)
}

// LinkTrigger uses the same layering as ButtonTrigger and opens a native URL
// or Router destination. Actions remain independently clickable and focusable.
func (a *AttachmentParts) LinkTrigger(label, url string) ui.Element {
	if label == "" && a.props.Name == "" {
		label = url
	}
	return a.overlayTrigger(ui.Link("", url).Key(attachmentTriggerKey{}), label)
}

func (a *AttachmentParts) overlayTrigger(target ui.Element, label string) ui.Element {
	if label == "" {
		label = a.props.Name
	}
	a.triggered = true
	a.TriggerRoot = target.Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.ZIndex(10)).Label(label).FocusRing(false).DimDisabled(false)
	return a.TriggerRoot
}

// Attachment is the compatible ready-made file card. The compound form also
// permits content-only cards, custom editors and whole-card triggers.
func Attachment(p AttachmentProps) ui.Element {
	a := AttachmentWith(p, func(a *AttachmentParts) {
		if !p.HideMedia {
			variant := AttachmentIconMedia
			if p.Image != nil || p.Preview != nil {
				variant = AttachmentImageMedia
			}
			a.Media(variant, func() {
				if p.Image != nil {
					image := ui.Image(func() ui.ImageSource { return p.Image }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).IgnoreInput(true)
					if p.ImageAlt != "" {
						image.Label(p.ImageAlt)
					} else {
						image.AccessHidden(true)
					}
				} else if p.Preview != nil {
					p.Preview()
				} else {
					ui.DynamicOn(a.state, func(value string) {
						if value == AttachmentUploading {
							indicator.Spinner(indicator.Props{Size: a.iconSize(), Decorative: true})
							return
						}
						icon := p.Icon
						if icon == nil {
							kind := attachmentFileIcon(p.Name, p.MediaType)
							switch value {
							case AttachmentIdle:
								kind = "clock"
							case AttachmentError:
								kind = "file-warning"
							case AttachmentDone:
								kind = "check"
							}
							icon = attachmentDefaultIcon(kind)
						}
						ui.Icon(icon).Style(s.Width(a.iconSize()), s.Height(a.iconSize())).IgnoreInput(true).AccessHidden(true)
					})
				}
			})
		}
		a.Content(func() {
			a.Title(p.Name)
			a.description(func() string { return attachmentDescription(p, a.state()) }).Role(ui.RoleStatus)
		})
		if p.OnOpen != nil || p.OnRemove != nil || p.OnCancel != nil || p.OnRetry != nil || p.OnDownload != nil {
			a.Actions(func() {
				if p.OnOpen != nil {
					label := p.OpenLabel
					if label == "" {
						label = "Open"
					}
					button := control.Button(label, control.ButtonProps{Variant: control.Ghost, Size: control.ExtraSmall,
						DisabledSource: func() bool { return a.state() == AttachmentUploading }}).OnClick(p.OnOpen)
					if p.OpenHandle != nil {
						button.Ref(p.OpenHandle)
					}
				}
				if p.OnDownload != nil {
					a.Action("Download "+p.Name, attachmentDefaultIcon("download")).OnClick(p.OnDownload)
				}
				if p.OnRetry != nil {
					ui.Show(func() bool { return a.state() == AttachmentError }, func() {
						a.Action("Retry "+p.Name, attachmentDefaultIcon("refresh-cw")).OnClick(p.OnRetry)
					})
				}
				if p.OnCancel != nil {
					ui.Show(func() bool { return a.state() == AttachmentUploading || a.state() == AttachmentProcessing }, func() {
						a.Action("Cancel "+p.Name, attachmentDefaultIcon("x")).OnClick(p.OnCancel)
					})
				}
				if p.OnRemove != nil {
					a.Action("Remove "+p.Name, attachmentDefaultIcon("x")).OnClick(p.OnRemove)
				}
			})
		}
	})
	return a.Root
}
func (a *AttachmentParts) iconSize() float32 {
	if a.props.Orientation == ui.Vertical {
		return 24
	}
	if a.props.Size == AttachmentExtraSmall {
		return 14
	}
	return 16
}

func attachmentFileIcon(name, mediaType string) string {
	extension, mediaType := strings.ToLower(filepath.Ext(name)), strings.ToLower(mediaType)
	switch extension {
	case ".csv", ".tsv", ".xls", ".xlsx":
		return "table"
	case ".zip", ".tar", ".gz", ".bz2", ".7z", ".rar":
		return "file-archive"
	case ".ppt", ".pptx", ".key":
		return "presentation"
	case ".go", ".rs", ".py", ".js", ".jsx", ".ts", ".tsx", ".json", ".html", ".css", ".yaml", ".yml", ".toml":
		return "file-code"
	}
	if strings.Contains(mediaType, "spreadsheet") || strings.Contains(mediaType, "csv") {
		return "table"
	}
	if strings.Contains(mediaType, "json") || strings.Contains(mediaType, "javascript") {
		return "file-code"
	}
	return "file-text"
}
func attachmentProgress(p AttachmentProps) float64 {
	if p.ProgressSource != nil {
		return p.ProgressSource()
	}
	return p.Progress
}

func attachmentDescription(p AttachmentProps, state string) string {
	if p.Description != "" {
		return p.Description
	}
	switch state {
	case AttachmentIdle:
		return "Ready to upload"
	case AttachmentUploading:
		progress := attachmentProgress(p)
		if math.IsNaN(progress) || math.IsInf(progress, 0) {
			progress = 0
		}
		return fmt.Sprintf("Uploading · %.0f%%", max(0, min(1, progress))*100)
	case AttachmentProcessing:
		return "Processing document"
	case AttachmentError:
		return "Upload failed. Try again."
	default:
		if p.MediaType != "" {
			return p.MediaType + " · " + FileSize(p.SizeBytes)
		}
		return FileSize(p.SizeBytes)
	}
}

package gallery

import (
	"errors"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/control"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/display"
)

var avatarPortrait = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 80"><path fill="#bfdbfe" d="M0 0h80v80H0z"/><circle fill="#f5d0a9" cx="40" cy="31" r="16"/><path fill="#1e3a8a" d="M10 80c0-20 12-30 30-30s30 10 30 30"/><path fill="#713f12" d="M24 30c-5-20 28-27 32 0-10-2-17-7-20-12-2 8-7 12-12 12"/></svg>`))
var avatarCheck = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 8 3 3 7-7"/></svg>`))

func (s *State) avatarsPreview() {
	owner := ui.Column().Style(style.Width(style.Fill))
	mode := ui.NewSignal(0)
	owner.Children(func() {
		display.CardWith(display.CardProps{Label: tr("Profile portraits"), Size: display.CardSmall}, display.CardSlots{
			Title: tr("Avatars"), Description: tr("Portraits, initials, status and a few more people."),
			Content: func() {

				ui.Row().Style(style.Gap(16), style.Align(style.Center)).Children(func() {
					ui.DynamicOn(mode.Get, func(mode int) {
						for _, scale := range []display.AvatarSize{display.AvatarSmall, display.AvatarDefault, display.AvatarLarge} {
							p := display.AvatarProps{Key: string(rune('a' + scale)), Image: avatarPortrait, Fallback: "SD", Label: "Sofia Davis", Scale: scale,
								Badge: &display.AvatarBadgeProps{Label: tr("Online"), Icon: avatarCheck}}
							switch mode {
							case 1:
								p.Image = nil
							case 2:
								p.Image, p.Loading = nil, true
							case 3:
								p.Image, p.Error = nil, errors.New("preview image unavailable")
							}
							display.Avatar(p)
						}
					})
				})
				ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
					for i, label := range []string{"Image", "Initials", "Loading", "Unavailable"} {
						selected := ui.NewSignal(mode.Peek() == i)
						ui.Watch(mode.Get, func(active, _ int) { selected.Set(active == i) })
						control.Toggle(selected, tr(label), control.ToggleProps{}).Key(i).Style(style.Height(28), style.Padding(0, 8, 0, 8), style.FontSize(12)).OnChange(func() {
							mode.Set(i)
							selected.Set(true)
							// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)

						})
					}
				})
				ui.Text(func() string {
					return []string{"Image ready", "Showing initials", "Loading image…", "Image unavailable — showing initials"}[mode.Get()]
				}).Style(style.FontSize(12)).Role(ui.RoleStatus)
			},
			Footer: func() {
				display.AvatarGroup(display.AvatarGroupProps{Label: tr("Project team"), Max: 3, Total: 6, Items: []display.AvatarProps{
					{Key: "sofia", Label: "Sofia Davis", Image: avatarPortrait},
					{Key: "jackson", Label: "Jackson Lee", Fallback: "JL"},
					{Key: "olivia", Label: "Olivia Martin", Fallback: "OM"},
				}})
			},
		})
	})
}

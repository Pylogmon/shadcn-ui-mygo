// Package navigation provides native shadcn navigation components.
package navigation

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/theme"
)

func navButton(b ui.Element, label string) ui.Element {
	t := theme.TokensOf()
	motion.ApplyTransition(b.Style(s.Height(36), s.Padding(0, 12, 0, 12), s.Radius(t.Radius), s.Gap(8), s.FontSize(14), s.FontWeight(500), s.TextColor(t.Foreground)))
	b.Style(s.Hover(s.Background(t.Accent), s.TextColor(t.AccentForeground)))
	b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	return b
}

// NavItem is a route entry. Key is reported on activation; applications decide
// whether that changes an in-app route or opens an external URL.
type NavItem struct {
	Key, Label, Description, Group string
	Icon                           *ui.SVG
	Disabled                       bool
	Children                       []NavItem
	// KeepOpen activates this link without dismissing a styled NavigationMenuWith panel.
	// System menus retain their platform dismissal behavior.
	KeepOpen bool
}

package conversation

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/pylogmon/shadcn-ui-mygo/pkg/motion"
)

type MessageScrollerProps struct {
	// Key returns the stable identity of a message at the given index.
	Key       func(int) any
	Label     string
	FollowEnd bool
}

// MessageScroller creates a virtual transcript. The returned list supplies
// HoldPlace, ScrollTo and ScrollToEnd for navigation and streaming updates.
func MessageScroller(count func() int, p MessageScrollerProps, row func(int)) *ui.ListElement[int, any] {
	if p.Key == nil {
		panic("conversation: MessageScroller requires stable message keys")
	}
	label := p.Label
	if label == "" {
		label = "Conversation"
	}
	list := ui.List(func() []int {
		indexes := make([]int, max(0, count()))
		for i := range indexes {
			indexes[i] = i
		}
		return indexes
	}, p.Key, func(index int, _ ui.ListRow) {
		ui.Column().Style(s.Padding(6, 0)).Children(func() {
			if row != nil {
				row(index)
			}
		})
	}).Label(label).Role(ui.RoleLog)
	if p.FollowEnd {
		list.FollowEnd()
		if !motion.Reduced() {
			list.FollowAnimation(ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut})
		}
	}
	return list
}

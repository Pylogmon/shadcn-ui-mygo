package desktop

import (
	"strconv"
	"sync"

	"github.com/egoist/mygo/ui"
	controltooltip "github.com/pylogmon/shadcn-ui-mygo/internal/tooltip"
)

var windowHosts sync.Map // map[*ui.Context]*Host

// BindHost associates the native host with the mounted window view.
func BindHost(host *Host) {
	c := ui.Current()
	if host == nil {
		windowHosts.Delete(c)
		controltooltip.Bind(nil)
		return
	}
	windowHosts.Store(c, host)
	ui.OnCleanup(func() { windowHosts.CompareAndDelete(c, host) })
	controltooltip.Bind(func(anchor ui.Element, text string) error {
		return Tooltip(host, "control-tooltip-"+strconv.FormatUint(anchor.ID(), 10), anchor, text, TooltipProps{})
	})
}

// HostOf returns the host associated with the current window.
func HostOf() *Host {
	host, _ := windowHosts.Load(ui.Current())
	value, _ := host.(*Host)
	return value
}

func resolveHost(explicit *Host) *Host {
	if explicit != nil {
		return explicit
	}
	return HostOf()
}

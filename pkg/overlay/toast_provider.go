package overlay

import (
	"time"

	"github.com/egoist/mygo/ui"
)

const baseToastDefaultTimeout = 5 * time.Second

// ToastProviderProps configures default Base notification timing. A nil
// Timeout uses five seconds. Zero keeps notifications open until dismissed.
type ToastProviderProps struct {
	Timeout *time.Duration
}

type toastProviderKey struct{}

type toastProviderScope struct{ current *toastProviderFrame }

type toastProviderFrame struct {
	parent      *toastProviderFrame
	state       *ToasterState
	timeout     time.Duration
	hasViewport bool
}

func toastProviderOf(c *ui.Context) *toastProviderScope {
	return ui.Local(c.Root(), toastProviderKey{}, func() toastProviderScope { return toastProviderScope{} })
}

// ToastProvider runs the Base timers for state in the current window, including
// builds where content omits ToasterWith. Build it outside conditional viewport
// content to keep notifications running across navigation. ToasterWith inside
// content can omit State to use this provider's queue and timeout.
func ToastProvider(c *ui.Context, state *ToasterState, props ToastProviderProps, content func(*ui.Context)) {
	if state == nil {
		panic("overlay: ToastProvider requires caller-owned state")
	}
	timeout := baseToastDefaultTimeout
	if props.Timeout != nil {
		timeout = *props.Timeout
	}
	frame := toastProviderFrame{state: state, timeout: timeout}
	scope := toastProviderOf(c)
	frame.parent, scope.current = scope.current, &frame
	defer func() { scope.current = frame.parent }()
	if content != nil {
		content(c)
	}
	if !frame.hasViewport {
		state.expanded, state.focusInside = false, false
		state.alerts = nil
		state.advance(c, ToasterProps{BaseTimeout: &frame.timeout}, false, c.WindowHidden(), false)
	}
}

func toastViewportProvider(c *ui.Context, state *ToasterState) *toastProviderFrame {
	for provider := toastProviderOf(c).current; provider != nil; provider = provider.parent {
		if state == nil || state == provider.state {
			return provider
		}
	}
	return nil
}

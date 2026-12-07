package overlay

import (
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

const baseToastDefaultTimeout = 5 * time.Second

type ToastProviderProps struct {
	Timeout       *time.Duration
	TimeoutSource func() time.Duration
}

type toastProviderFrame struct {
	parent        *toastProviderFrame
	state         *ToasterState
	window        *ui.Context
	timeout       *time.Duration
	timeoutSource func() time.Duration
}

var toastProviders sync.Map // map[*ui.Context]*toastProviderFrame

// ToastProvider keeps Base notification timers active while the viewport is
// absent, and supplies the default queue and timeout to a nested Toaster.
func ToastProvider(state *ToasterState, props ToastProviderProps, content func()) {
	if state == nil {
		panic("overlay: ToastProvider requires caller-owned state")
	}
	c := ui.Current()
	previous, _ := toastProviders.Load(c)
	frame := &toastProviderFrame{state: state, window: c, timeout: props.Timeout, timeoutSource: props.TimeoutSource}
	previousOwner := state.provider
	state.provider = frame
	ui.OnCleanup(func() {
		if state.provider == frame {
			state.provider = previousOwner
		}
	})
	if previous != nil {
		frame.parent = previous.(*toastProviderFrame)
	}
	toastProviders.Store(c, frame)
	defer func() {
		if frame.parent == nil {
			toastProviders.Delete(c)
		} else {
			toastProviders.Store(c, frame.parent)
		}
	}()
	if content != nil {
		content()
	}
	state.schedule(ToasterProps{BaseTimeout: props.Timeout, BaseTimeoutSource: props.TimeoutSource})
}

func toastViewportProvider(state *ToasterState) *toastProviderFrame {
	c := ui.Current()
	if state != nil && state.provider != nil && state.provider.window == c {
		return state.provider
	}
	if scope, ok := toastProviders.Load(c); ok {
		for provider := scope.(*toastProviderFrame); provider != nil; provider = provider.parent {
			if state == nil || state == provider.state {
				return provider
			}
		}
	}
	return nil
}

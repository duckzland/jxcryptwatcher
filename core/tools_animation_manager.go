package core

import (
	"sync"
	"sync/atomic"
)

type PausableAnim interface {
	SetPaused(paused bool)
	Destroy()
}

type animationManager struct {
	registry sync.Map
	slots    atomic.Pointer[chan struct{}]
	state    *stateManager
}

var animManager *animationManager = nil

func RegisterAnimationManager() *animationManager {
	if animManager == nil {
		animManager = &animationManager{}
	}
	return animManager
}

func UseAnimations() *animationManager {
	return animManager
}

func (a *animationManager) Init(max int) {
	if max < 1 {
		max = 1
	}
	if a.state == nil {
		a.state = NewStateManager(STATE_RUNNING)
	} else {
		a.state.Change(STATE_RUNNING)
	}
	ch := make(chan struct{}, max)
	a.slots.Store(&ch)
	Logln("Animations initialized")
}

func (a *animationManager) Register(item PausableAnim) {
	if a == nil || a.state == nil || a.state.Is(STATE_DESTROYED) || IsShuttingDown() {
		if item != nil {
			item.Destroy()
		}
		return
	}

	a.registry.Store(item, struct{}{})

	if a.state.Is(STATE_PAUSED) {
		item.SetPaused(true)
	}
}

func (a *animationManager) Unregister(item PausableAnim) {
	if a == nil || item == nil {
		return
	}
	a.registry.Delete(item)
}

func (a *animationManager) Pause() {
	if a == nil || a.state == nil || !a.state.CompareAndChange(STATE_RUNNING, STATE_PAUSED) {
		return
	}

	Logln("Pausing animations")
	a.registry.Range(func(k, _ any) bool {
		if item, ok := k.(PausableAnim); ok {
			item.SetPaused(true)
		}
		return true
	})
}

func (a *animationManager) Resume() {
	if a == nil || a.state == nil || IsShuttingDown() || !a.state.CompareAndChange(STATE_PAUSED, STATE_RUNNING) {
		return
	}

	Logln("Resuming animations")
	a.registry.Range(func(k, _ any) bool {
		if item, ok := k.(PausableAnim); ok {
			item.SetPaused(false)
		}
		return true
	})
}

func (a *animationManager) TryAcquireSlot() bool {
	if a == nil || a.state == nil || !a.state.Is(STATE_RUNNING) || IsShuttingDown() {
		return false
	}
	ptr := a.slots.Load()
	if ptr == nil {
		return true
	}
	ch := *ptr

	select {
	case <-ShutdownCtx.Done():
		a.Destroy()
		return false
	case ch <- struct{}{}:
		return true
	default:
		return false
	}
}

func (a *animationManager) ReleaseSlot() {
	if a == nil {
		return
	}
	ptr := a.slots.Load()
	if ptr == nil {
		return
	}
	ch := *ptr

	select {
	case <-ShutdownCtx.Done():
		a.Destroy()
	case <-ch:
	default:
	}
}

func (a *animationManager) Destroy() {
	if a == nil || a.state == nil {
		return
	}
	if !a.state.CompareAndChange(STATE_RUNNING, STATE_DESTROYED) &&
		!a.state.CompareAndChange(STATE_PAUSED, STATE_DESTROYED) {
		return
	}

	var items []PausableAnim
	a.registry.Range(func(k, _ any) bool {
		if item, ok := k.(PausableAnim); ok {
			items = append(items, item)
		}
		a.registry.Delete(k)
		return true
	})

	Logln("Destroying animations...")
	for _, item := range items {
		item.Destroy()
	}
	Logln("Animations destroyed cleanly")
}

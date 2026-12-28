package core

import (
	"fmt"
	"sync"
	"sync/atomic"
)

const defaultAnimQueueSize = 30

type PausableAnim interface {
	SetPaused(paused bool)
	Destroy()
}

type animationManager struct {
	registry   sync.Map
	state      *stateManager
	workerKeys []string
	cursor     atomic.Uint64
}

var animManager *animationManager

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

	a.workerKeys = make([]string, max)
	for i := 0; i < max; i++ {
		a.workerKeys[i] = fmt.Sprintf("anim_slot_%d", i)
	}

	if a.state == nil {
		a.state = NewStateManager(STATE_RUNNING)
	} else {
		a.state.Change(STATE_RUNNING)
	}

	wm := UseWorker()
	for i := 0; i < max; i++ {
		wm.Register(a.workerKeys[i], defaultAnimQueueSize, nil, nil, a.processTask, nil)
	}

	Logln("Animations initialized via WorkerManager")
}

func (a *animationManager) Enqueue(anim PausableAnim, run func()) {
	if a == nil || a.state == nil || !a.state.Is(STATE_RUNNING) || IsShuttingDown() {
		if anim != nil {
			anim.Destroy()
		}
		return
	}
	if run == nil || len(a.workerKeys) == 0 {
		return
	}

	idx := int(a.cursor.Add(1)-1) % len(a.workerKeys)
	UseWorker().Push(a.workerKeys[idx], run)
}

func (a *animationManager) processTask(payload any) bool {
	run, ok := payload.(func())
	if !ok || run == nil {
		return false
	}
	if a.state == nil || !a.state.Is(STATE_RUNNING) || IsShuttingDown() {
		return false
	}
	run()
	return true
}

func (a *animationManager) Register(item PausableAnim) {
	if a == nil || item == nil || a.state == nil || a.state.Is(STATE_DESTROYED) || IsShuttingDown() {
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
	if a != nil && item != nil {
		a.registry.Delete(item)
	}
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

	if wm := UseWorker(); wm != nil {
		for _, key := range a.workerKeys {
			wm.Flush(key)
			wm.Deregister(key)
		}
	}

	Logln("Animations destroyed cleanly")
}

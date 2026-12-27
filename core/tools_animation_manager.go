package core

import (
	"fmt"
	"sync"
	"sync/atomic"
)

const defaultAnimQueueSize = 64

type PausableAnim interface {
	SetPaused(paused bool)
	Destroy()
}

type animTask struct {
	anim PausableAnim
	run  func()
}

type animationManager struct {
	registry sync.Map
	state    *stateManager
	max      int
	cursor   atomic.Uint64

	pauseMu sync.RWMutex
	pauseCh chan struct{}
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

func (a *animationManager) workerKey(index int) string {
	return fmt.Sprintf("anim_slot_%d", index)
}

func (a *animationManager) Init(max int) {
	if max < 1 {
		max = 1
	}

	a.max = max
	if a.state == nil {
		a.state = NewStateManager(STATE_RUNNING)
	} else {
		a.state.Change(STATE_RUNNING)
	}

	a.pauseMu.Lock()
	a.pauseCh = make(chan struct{})
	close(a.pauseCh) // Closed = running (non-blocking)
	a.pauseMu.Unlock()

	wm := UseWorker()
	for i := 0; i < max; i++ {
		wm.Register(
			a.workerKey(i),
			defaultAnimQueueSize,
			nil,
			nil,
			a.processTask,
			nil,
		)
	}

	Logln("Animations initialized via WorkerManager")
}

// Enqueue always pushes to the worker queue (even while paused) unless destroyed.
func (a *animationManager) Enqueue(anim PausableAnim, run func()) {
	if a == nil || a.state == nil || a.state.Is(STATE_DESTROYED) || IsShuttingDown() {
		if anim != nil {
			anim.Destroy()
		}
		return
	}

	idx := int(a.cursor.Add(1)-1) % a.max
	UseWorker().Push(a.workerKey(idx), animTask{
		anim: anim,
		run:  run,
	})
}

func (a *animationManager) waitIfPaused() bool {
	a.pauseMu.RLock()
	ch := a.pauseCh
	a.pauseMu.RUnlock()

	select {
	case <-ShutdownCtx.Done():
		return false
	case <-ch:
		return a.state != nil && !a.state.Is(STATE_DESTROYED)
	}
}

func (a *animationManager) processTask(payload any) bool {
	task, ok := payload.(animTask)
	if !ok {
		return false
	}

	// Block here while paused without dropping the task or stopping the workerUnit
	if !a.waitIfPaused() {
		if task.anim != nil {
			task.anim.Destroy()
		}
		return false
	}

	if task.anim != nil {
		a.Register(task.anim)
		defer func() {
			a.Unregister(task.anim)
			task.anim.Destroy()
		}()
	}

	if task.run != nil {
		task.run()
	}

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
	if a == nil || item == nil {
		return
	}
	a.registry.Delete(item)
}

func (a *animationManager) Pause() {
	if a == nil || a.state == nil {
		return
	}

	a.pauseMu.Lock()
	if !a.state.CompareAndChange(STATE_RUNNING, STATE_PAUSED) {
		a.pauseMu.Unlock()
		return
	}
	a.pauseCh = make(chan struct{}) // Open channel = workers block in waitIfPaused
	a.pauseMu.Unlock()

	Logln("Pausing animations")
	a.registry.Range(func(k, _ any) bool {
		if item, ok := k.(PausableAnim); ok {
			item.SetPaused(true)
		}
		return true
	})
}

func (a *animationManager) Resume() {
	if a == nil || a.state == nil || IsShuttingDown() {
		return
	}

	a.pauseMu.Lock()
	if !a.state.CompareAndChange(STATE_PAUSED, STATE_RUNNING) {
		a.pauseMu.Unlock()
		return
	}
	close(a.pauseCh) // Closing unblocks all waiting workers
	a.pauseMu.Unlock()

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

	a.pauseMu.Lock()
	if !a.state.CompareAndChange(STATE_RUNNING, STATE_DESTROYED) &&
		!a.state.CompareAndChange(STATE_PAUSED, STATE_DESTROYED) {
		a.pauseMu.Unlock()
		return
	}
	// Unblock any worker waiting in waitIfPaused
	select {
	case <-a.pauseCh:
	default:
		close(a.pauseCh)
	}
	a.pauseMu.Unlock()

	if wm := UseWorker(); wm != nil {
		for i := 0; i < a.max; i++ {
			wm.Deregister(a.workerKey(i))
		}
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

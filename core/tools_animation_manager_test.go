package core

import (
	"sync"
	"sync/atomic"
	"testing"
)

type mockAnim struct {
	paused    atomic.Bool
	destroyed atomic.Bool
	id        int
}

func (m *mockAnim) SetPaused(p bool) { m.paused.Store(p) }
func (m *mockAnim) Destroy() {
	m.destroyed.Store(true)
	UseAnimations().Unregister(m)
}

func countAnimRegistry(am *animationManager) int {
	count := 0
	am.registry.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

func TestControllerThrottleAndLifecycle(t *testing.T) {
	am := RegisterAnimationManager()
	am.Init(2)

	// Concurrency cap: only 2 slots can be acquired simultaneously
	if !am.TryAcquireSlot() {
		t.Fatal("expected slot 1 to succeed")
	}
	if !am.TryAcquireSlot() {
		t.Fatal("expected slot 2 to succeed")
	}
	if am.TryAcquireSlot() {
		t.Fatal("expected slot 3 to be throttled")
	}

	am.ReleaseSlot()
	if !am.TryAcquireSlot() {
		t.Fatal("expected slot to be available after release")
	}
	am.ReleaseSlot()
	am.ReleaseSlot()

	// Extra releases must never block or panic
	am.ReleaseSlot()

	// Registry + Pause / Resume / Destroy
	a1 := &mockAnim{id: 1}
	a2 := &mockAnim{id: 2}
	am.Register(a1)
	am.Register(a2)

	am.Pause()
	if !a1.paused.Load() || !a2.paused.Load() {
		t.Fatal("expected all registered animations to be paused")
	}
	if am.TryAcquireSlot() {
		t.Fatal("expected TryAcquireSlot to return false while paused")
	}

	// Registering while already paused must immediately pause the new item
	a3 := &mockAnim{id: 3}
	am.Register(a3)
	if !a3.paused.Load() {
		t.Fatal("expected newly registered anim to inherit paused state")
	}

	am.Resume()
	if a1.paused.Load() || a2.paused.Load() || a3.paused.Load() {
		t.Fatal("expected all animations to resume")
	}

	am.Destroy()
	if !a1.destroyed.Load() || !a2.destroyed.Load() || !a3.destroyed.Load() {
		t.Fatal("expected all registered animations to be destroyed")
	}
	if remaining := countAnimRegistry(am); remaining != 0 {
		t.Fatalf("expected empty registry after Destroy, got %d", remaining)
	}

	// Resume must remain blocked after Destroy
	am.Resume()
	if am.TryAcquireSlot() {
		t.Fatal("expected TryAcquireSlot to return false after Destroy")
	}

	// Registering after Destroy must immediately destroy the new item
	a4 := &mockAnim{id: 4}
	am.Register(a4)
	if !a4.destroyed.Load() {
		t.Fatal("expected item registered after Destroy to be destroyed immediately")
	}
}

func TestControllerConcurrentHammer(t *testing.T) {
	am := RegisterAnimationManager()
	am.Init(4)

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			m := &mockAnim{id: id}
			am.Register(m)
			if am.TryAcquireSlot() {
				am.ReleaseSlot()
			}
			if id%2 == 0 {
				am.Pause()
				am.Resume()
			}
			am.Unregister(m)
		}(i)
	}
	wg.Wait()

	if remaining := countAnimRegistry(am); remaining != 0 {
		t.Fatalf("leaked %d registry items under concurrency", remaining)
	}
}

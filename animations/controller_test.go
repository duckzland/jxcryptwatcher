package animations

import (
	"sync"
	"sync/atomic"
	"testing"
)

type mockAnim struct {
	paused atomic.Bool
	id     int
}

func (m *mockAnim) SetPaused(p bool) { m.paused.Store(p) }
func (m *mockAnim) Destroy()         { UnregisterAnim(m) }

func TestControllerThrottleAndLifecycle(t *testing.T) {
	InitAnimations(2)

	// Concurrency cap: only 2 slots can be acquired simultaneously
	if !TryAcquireAnimSlot() {
		t.Fatal("expected slot 1 to succeed")
	}
	if !TryAcquireAnimSlot() {
		t.Fatal("expected slot 2 to succeed")
	}
	if TryAcquireAnimSlot() {
		t.Fatal("expected slot 3 to be throttled")
	}

	ReleaseAnimSlot()
	if !TryAcquireAnimSlot() {
		t.Fatal("expected slot to be available after release")
	}
	ReleaseAnimSlot()
	ReleaseAnimSlot()

	// Extra releases must never block or panic
	ReleaseAnimSlot()

	// Registry + Pause / Resume / Destroy
	a1 := &mockAnim{id: 1}
	a2 := &mockAnim{id: 2}
	RegisterAnim(a1)
	RegisterAnim(a2)

	PauseAnimations()
	if !a1.paused.Load() || !a2.paused.Load() {
		t.Fatal("expected all registered animations to be paused")
	}
	if TryAcquireAnimSlot() {
		t.Fatal("expected TryAcquireAnimSlot to return false while paused")
	}

	// Registering while already paused must immediately pause the new item
	a3 := &mockAnim{id: 3}
	RegisterAnim(a3)
	if !a3.paused.Load() {
		t.Fatal("expected newly registered anim to inherit paused state")
	}

	ResumeAnimations()
	if a1.paused.Load() || a2.paused.Load() || a3.paused.Load() {
		t.Fatal("expected all animations to resume")
	}

	DestroyAnimations()
	mu.Lock()
	remaining := len(registry)
	mu.Unlock()
	if remaining != 0 {
		t.Fatalf("expected empty registry after DestroyAnimations, got %d", remaining)
	}

	// Reset paused state for other tests
	ResumeAnimations()
}

func TestControllerConcurrentHammer(t *testing.T) {
	InitAnimations(4)
	ResumeAnimations()

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			m := &mockAnim{id: id}
			RegisterAnim(m)
			if TryAcquireAnimSlot() {
				ReleaseAnimSlot()
			}
			if id%2 == 0 {
				PauseAnimations()
				ResumeAnimations()
			}
			UnregisterAnim(m)
		}(i)
	}
	wg.Wait()

	mu.Lock()
	remaining := len(registry)
	mu.Unlock()
	if remaining != 0 {
		t.Fatalf("leaked %d registry items under concurrency", remaining)
	}
}

package core

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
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

func TestControllerQueueAndLifecycle(t *testing.T) {
	wm := RegisterWorkerManager()
	wm.Init()
	defer wm.Destroy()

	am := RegisterAnimationManager()
	am.Init(2)

	// Concurrency cap + FIFO queue: max 2 run simultaneously, remaining 2 queue up and finish
	var active atomic.Int32
	var maxSeen atomic.Int32
	var completed atomic.Int32
	gate := make(chan struct{})
	var allDone sync.WaitGroup

	for i := 0; i < 4; i++ {
		allDone.Add(1)
		anim := &mockAnim{id: i}
		am.Enqueue(anim, func() {
			defer allDone.Done()
			cur := active.Add(1)
			for {
				prev := maxSeen.Load()
				if cur <= prev || maxSeen.CompareAndSwap(prev, cur) {
					break
				}
			}
			<-gate
			active.Add(-1)
			completed.Add(1)
		})
	}

	// Wait until 2 workers are actively running
	deadline := time.Now().Add(time.Second)
	for active.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if active.Load() != 2 {
		t.Fatalf("expected 2 active animations, got %d", active.Load())
	}

	// Release all tasks and verify all 4 complete without exceeding max concurrency of 2
	close(gate)
	allDone.Wait()

	if completed.Load() != 4 {
		t.Fatalf("expected all 4 queued animations to complete, got %d", completed.Load())
	}
	if maxSeen.Load() > 2 {
		t.Fatalf("expected max concurrency <= 2, saw %d", maxSeen.Load())
	}

	// Registry + Pause / Resume / Destroy
	a1 := &mockAnim{id: 1}
	a2 := &mockAnim{id: 2}
	am.Register(a1)
	am.Register(a2)

	am.Pause()
	if !a1.paused.Load() || !a2.paused.Load() {
		t.Fatal("expected all registered animations to be paused")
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

	// Enqueueing after Destroy must immediately destroy the animation and not run
	a4 := &mockAnim{id: 4}
	ranAfterDestroy := atomic.Bool{}
	am.Enqueue(a4, func() {
		ranAfterDestroy.Store(true)
	})
	if !a4.destroyed.Load() {
		t.Fatal("expected anim enqueued after Destroy to be destroyed immediately")
	}
	if ranAfterDestroy.Load() {
		t.Fatal("expected task enqueued after Destroy not to run")
	}

	// Registering after Destroy must immediately destroy the new item
	a5 := &mockAnim{id: 5}
	am.Register(a5)
	if !a5.destroyed.Load() {
		t.Fatal("expected item registered after Destroy to be destroyed immediately")
	}
}

func TestControllerConcurrentHammer(t *testing.T) {
	wm := RegisterWorkerManager()
	wm.Init()
	defer wm.Destroy()

	am := RegisterAnimationManager()
	am.Init(4)
	defer am.Destroy()

	var wg sync.WaitGroup
	var ran atomic.Int32

	for i := range 50 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			m := &mockAnim{id: id}
			am.Register(m)
			am.Enqueue(m, func() {
				ran.Add(1)
				time.Sleep(time.Millisecond)
			})
			if id%2 == 0 {
				am.Pause()
				am.Resume()
			}
		}(i)
	}

	wg.Wait()

	// Verify Pause/Resume left the manager in a healthy RUNNING state and subsequent tasks execute
	done := make(chan struct{})
	am.Enqueue(&mockAnim{id: 999}, func() {
		close(done)
	})

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker slots stalled after concurrent Pause/Resume hammer")
	}

	am.Destroy()
	if remaining := countAnimRegistry(am); remaining != 0 {
		t.Fatalf("leaked %d registry items after Destroy", remaining)
	}
}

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

type blockingAnim struct {
	mockAnim
	started chan struct{}
	exited  chan struct{}
	once    sync.Once
}

func newBlockingAnim(id int) *blockingAnim {
	return &blockingAnim{
		mockAnim: mockAnim{id: id},
		started:  make(chan struct{}),
		exited:   make(chan struct{}),
	}
}

func (b *blockingAnim) signalStarted() {
	b.once.Do(func() { close(b.started) })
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

	deadline := time.Now().Add(time.Second)
	for active.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if active.Load() != 2 {
		t.Fatalf("expected 2 active animations, got %d", active.Load())
	}

	close(gate)
	allDone.Wait()

	if completed.Load() != 4 {
		t.Fatalf("expected all 4 queued animations to complete, got %d", completed.Load())
	}
	if maxSeen.Load() > 2 {
		t.Fatalf("expected max concurrency <= 2, saw %d", maxSeen.Load())
	}

	a1 := &mockAnim{id: 1}
	a2 := &mockAnim{id: 2}
	am.Register(a1)
	am.Register(a2)

	am.Pause()
	if !a1.paused.Load() || !a2.paused.Load() {
		t.Fatal("expected all registered animations to be paused")
	}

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

func TestDestroyAbortsInFlightAnimationsAndFlushesBacklog(t *testing.T) {
	wm := RegisterWorkerManager()
	wm.Init()
	defer wm.Destroy()

	am := RegisterAnimationManager()
	am.Init(2)

	activeAnims := []*blockingAnim{newBlockingAnim(0), newBlockingAnim(1)}
	for _, anim := range activeAnims {
		a := anim
		am.Register(a)
		am.Enqueue(a, func() {
			defer close(a.exited)
			a.signalStarted()

			ticker := time.NewTicker(5 * time.Millisecond)
			defer ticker.Stop()
			deadline := time.Now().Add(10 * time.Second)

			for range ticker.C {
				if a.destroyed.Load() || time.Now().After(deadline) {
					return
				}
			}
		})
	}

	for _, a := range activeAnims {
		select {
		case <-a.started:
		case <-time.After(time.Second):
			t.Fatalf("animation %d failed to start", a.id)
		}
	}

	var queuedRan atomic.Int32
	for i := 2; i < 6; i++ {
		q := &mockAnim{id: i}
		am.Register(q)
		am.Enqueue(q, func() {
			queuedRan.Add(1)
		})
	}

	destroyDone := make(chan struct{})
	go func() {
		am.Destroy()
		close(destroyDone)
	}()

	select {
	case <-destroyDone:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("am.Destroy() hung while animations were actively running")
	}

	for _, a := range activeAnims {
		select {
		case <-a.exited:
		case <-time.After(200 * time.Millisecond):
			t.Fatalf("in-flight animation %d refused to exit after Destroy()", a.id)
		}
	}

	if n := queuedRan.Load(); n != 0 {
		t.Fatalf("expected 0 queued tasks to run after flush/destroy, got %d", n)
	}
	if remaining := countAnimRegistry(am); remaining != 0 {
		t.Fatalf("expected 0 leaked registry entries, got %d", remaining)
	}
}

func TestDestroyDoesNotHangOnRogueRefusingAnimation(t *testing.T) {
	wm := RegisterWorkerManager()
	wm.Init()

	am := RegisterAnimationManager()
	am.Init(2)

	started := make(chan struct{})
	releaseRogue := make(chan struct{})
	rogue := &mockAnim{id: 99}
	am.Register(rogue)

	am.Enqueue(rogue, func() {
		close(started)
		<-releaseRogue
	})

	<-started

	shutdownDone := make(chan struct{})
	go func() {
		am.Destroy()
		wm.Destroy()
		close(shutdownDone)
	}()

	select {
	case <-shutdownDone:
	case <-time.After(300 * time.Millisecond):
		close(releaseRogue)
		t.Fatal("shutdown hung on a rogue animation that refused to quit")
	}

	close(releaseRogue)
}

func TestDestroyRaceWithActiveHammer(t *testing.T) {
	wm := RegisterWorkerManager()
	wm.Init()
	defer wm.Destroy()

	am := RegisterAnimationManager()
	am.Init(4)

	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			m := &mockAnim{id: id}
			am.Register(m)
			am.Enqueue(m, func() {
				for j := 0; j < 20 && !m.destroyed.Load(); j++ {
					time.Sleep(time.Millisecond)
				}
			})
			if id == 15 {
				am.Destroy()
			}
		}(i)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("concurrent Enqueue/Register/Destroy deadlocked")
	}

	if remaining := countAnimRegistry(am); remaining != 0 {
		t.Fatalf("expected 0 registry items after concurrent Destroy, got %d", remaining)
	}
}

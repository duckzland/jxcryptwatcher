package core

import (
	"sync/atomic"
	"testing"
	"time"
)

func stopWorker(w *worker, key string, delayMs int64) {
	time.Sleep(time.Duration(delayMs) * time.Millisecond)
	if unitAny, ok := w.units.Load(key); ok {
		unit := unitAny.(*workerUnit)
		unit.Stop()
	}
}

func TestWorkerInit(t *testing.T) {
	w := &worker{}
	w.Init()
	if w.state.Is(STATE_DESTROYED) {
		t.Error("Expected worker not destroyed after Init")
	}
}

func TestWorkerSingleton(t *testing.T) {
	w1 := RegisterWorkerManager()
	w2 := UseWorker()
	if w1 != w2 {
		t.Error("Expected singleton instance")
	}
}

func TestWorkerCallImmediate(t *testing.T) {
	done := make(chan struct{})
	w := &worker{}
	w.Init()
	w.Register("call_immediate", 1,
		func() int64 { return 10 },
		nil,
		func(payload any) bool {
			close(done)
			return true
		},
		func() bool { return true },
	)
	w.Call("call_immediate", CallImmediate)

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Error("Expected function to be called immediately")
	}

	stopWorker(w, "call_immediate", 20)
}

func TestWorkerCallDebounced(t *testing.T) {
	var callCount atomic.Int32
	RegisterDebouncer().Init()
	w := &worker{}
	w.Init()
	w.Register("debounced", 1,
		nil,
		func() int64 { return 50 },
		func(payload any) bool {
			callCount.Add(1)
			return true
		},
		func() bool { return true },
	)
	w.Call("debounced", CallDebounced)
	w.Call("debounced", CallDebounced)
	w.Call("debounced", CallDebounced)
	time.Sleep(60 * time.Millisecond)
	if c := callCount.Load(); c != 1 {
		t.Errorf("Expected debounced call once, got %d", c)
	}
	stopWorker(w, "debounced", 100)
}

func TestWorkerPushFlushReset(t *testing.T) {
	var called atomic.Bool
	w := &worker{}
	w.Init()
	w.Register("reset", 1,
		func() int64 { return 10 },
		nil,
		func(payload any) bool {
			called.Store(true)
			return true
		},
		func() bool { return true },
	)
	w.Push("reset", "payload")
	w.Flush("reset")
	w.Reset("reset")
	w.Push("reset", "payload")
	time.Sleep(15 * time.Millisecond)
	if !called.Load() {
		t.Error("Expected function to be called after reset and push")
	}
	stopWorker(w, "reset", 30)
}

func TestWorkerPauseResumeReload(t *testing.T) {
	var called atomic.Bool
	w := &worker{}
	w.Init()
	w.Register("reload", 1,
		func() int64 { return 10 },
		nil,
		func(payload any) bool {
			called.Store(true)
			return true
		},
		func() bool { return true },
	)
	w.Pause()
	w.Resume()
	w.Push("reload", "payload")
	time.Sleep(15 * time.Millisecond)
	if !called.Load() {
		t.Error("Expected function to be called after resume")
	}
	called.Store(false)
	w.Reload()
	w.Push("reload", "payload")
	time.Sleep(15 * time.Millisecond)
	if !called.Load() {
		t.Error("Expected function to be called after reload")
	}
	stopWorker(w, "reload", 50)
}

func TestWorkerLastUpdate(t *testing.T) {
	w := &worker{}
	w.Init()
	w.Register("last_update", 1,
		nil,
		func() int64 { return 10 },
		func(payload any) bool {
			return true
		},
		func() bool { return true },
	)
	w.Call("last_update", CallImmediate)
	before := time.Now().Add(-1 * time.Second)
	after := w.GetLastUpdate("last_update")
	if after.Before(before) {
		t.Errorf("Expected last update to be recent, got %v", after)
	}
	stopWorker(w, "last_update", 20)
}

func TestWorkerDestroy(t *testing.T) {
	w := &worker{}
	w.Init()

	done := make(chan bool, 1)

	w.Register("destroy_test", 1,
		func() int64 { return 10 },
		nil,
		func(payload any) bool {
			done <- true
			return true
		},
		func() bool { return true },
	)

	w.Push("destroy_test", "payload")

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Error("Expected function to be called")
	}

	w.Destroy()

	if !w.state.Is(STATE_DESTROYED) {
		t.Error("Expected worker destroyed flag to be true")
	}

	var found bool
	w.units.Range(func(_, _ any) bool { found = true; return false })
	if found {
		t.Error("Expected registry to be empty after destroy")
	}
	w.conditions.Range(func(_, _ any) bool { found = true; return false })
	if found {
		t.Error("Expected conditions to be empty after destroy")
	}
	w.lastRun.Range(func(_, _ any) bool { found = true; return false })
	if found {
		t.Error("Expected lastRun to be empty after destroy")
	}
}

package animations

import "sync"

type PausableAnim interface {
	SetPaused(paused bool)
	Destroy()
}

var (
	mu       sync.Mutex
	paused   bool
	slots    chan struct{}
	registry = make(map[PausableAnim]struct{})
)

func InitAnimations(max int) {
	mu.Lock()
	defer mu.Unlock()
	if max < 1 {
		max = 1
	}
	slots = make(chan struct{}, max)
}

func PauseAnimations() {
	mu.Lock()
	paused = true
	items := make([]PausableAnim, 0, len(registry))
	for item := range registry {
		items = append(items, item)
	}
	mu.Unlock()

	for _, item := range items {
		item.SetPaused(true)
	}
}

func ResumeAnimations() {
	mu.Lock()
	paused = false
	items := make([]PausableAnim, 0, len(registry))
	for item := range registry {
		items = append(items, item)
	}
	mu.Unlock()

	for _, item := range items {
		item.SetPaused(false)
	}
}

func DestroyAnimations() {
	mu.Lock()
	paused = true
	items := make([]PausableAnim, 0, len(registry))
	for item := range registry {
		items = append(items, item)
	}
	registry = make(map[PausableAnim]struct{})
	mu.Unlock()

	for _, item := range items {
		item.SetPaused(true)
	}
}

func RegisterAnim(item PausableAnim) {
	mu.Lock()
	registry[item] = struct{}{}
	paused := paused
	mu.Unlock()

	if paused {
		item.SetPaused(true)
	}
}

func UnregisterAnim(item PausableAnim) {
	mu.Lock()
	delete(registry, item)
	mu.Unlock()
}

func TryAcquireAnimSlot() bool {
	mu.Lock()
	ch := slots
	paused := paused
	mu.Unlock()

	if paused {
		return false
	}
	if ch == nil {
		return true
	}

	select {
	case ch <- struct{}{}:
		return true
	default:
		return false
	}
}

func ReleaseAnimSlot() {
	mu.Lock()
	ch := slots
	mu.Unlock()

	if ch == nil {
		return
	}

	select {
	case <-ch:
	default:
	}
}

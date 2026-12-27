package animations

import "sync"

type PausableAnim interface {
	SetPaused(paused bool)
	Destroy()
}

var (
	animMu       sync.Mutex
	animPaused   bool
	animSlots    chan struct{}
	animRegistry = make(map[PausableAnim]struct{})
)

func InitAnimations(maxConcurrent int) {
	animMu.Lock()
	defer animMu.Unlock()
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	animSlots = make(chan struct{}, maxConcurrent)
}

func PauseAnimations() {
	animMu.Lock()
	animPaused = true
	items := make([]PausableAnim, 0, len(animRegistry))
	for item := range animRegistry {
		items = append(items, item)
	}
	animMu.Unlock()

	for _, item := range items {
		item.SetPaused(true)
	}
}

func ResumeAnimations() {
	animMu.Lock()
	animPaused = false
	items := make([]PausableAnim, 0, len(animRegistry))
	for item := range animRegistry {
		items = append(items, item)
	}
	animMu.Unlock()

	for _, item := range items {
		item.SetPaused(false)
	}
}

func DestroyAnimations() {
	animMu.Lock()
	animPaused = true
	items := make([]PausableAnim, 0, len(animRegistry))
	for item := range animRegistry {
		items = append(items, item)
	}
	animRegistry = make(map[PausableAnim]struct{})
	animMu.Unlock()

	for _, item := range items {
		item.SetPaused(true)
	}
}

func RegisterAnim(item PausableAnim) {
	animMu.Lock()
	animRegistry[item] = struct{}{}
	paused := animPaused
	animMu.Unlock()

	if paused {
		item.SetPaused(true)
	}
}

func UnregisterAnim(item PausableAnim) {
	animMu.Lock()
	delete(animRegistry, item)
	animMu.Unlock()
}

func TryAcquireAnimSlot() bool {
	animMu.Lock()
	ch := animSlots
	paused := animPaused
	animMu.Unlock()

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
	animMu.Lock()
	ch := animSlots
	animMu.Unlock()

	if ch == nil {
		return
	}

	select {
	case <-ch:
	default:
	}
}

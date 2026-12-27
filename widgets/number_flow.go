package widgets

import (
	"context"
	"image/color"
	"math"
	"strconv"
	"sync"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

type FlowTarget interface {
	fyne.CanvasObject
	SetText(t string)
	GetText() string
	SetTextSize(size float32)
	SetColor(col color.Color)
	SetAlpha(a uint8)
}

type NumbersFlow struct {
	widget.BaseWidget
	mu        sync.Mutex
	refreshMu sync.Mutex
	target    FlowTarget
	prev      string
	current   string
	prefix    string
	suffix    string
	duration  time.Duration
	paused    bool
	running   bool
	destroyed bool
	cancel    context.CancelFunc
}

func NewNumbersFlow(target FlowTarget) *NumbersFlow {
	nf := &NumbersFlow{
		target:   target,
		duration: 800 * time.Millisecond,
	}
	nf.ExtendBaseWidget(nf)
	JC.UseAnimations().Register(nf)
	return nf
}

func (nf *NumbersFlow) SetPaused(paused bool) {
	nf.mu.Lock()
	if nf.paused == paused || nf.destroyed || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}
	nf.paused = paused

	if paused {
		if nf.cancel != nil {
			nf.cancel()
			nf.cancel = nil
		}
		nf.mu.Unlock()
		return
	}

	shouldRestart := nf.target != nil && nf.prev != "" && nf.prev != nf.current && nf.BaseWidget.Visible()
	begin := nf.prev
	end := nf.current
	prefix := nf.prefix
	suffix := nf.suffix
	target := nf.target
	nf.mu.Unlock()

	if shouldRestart {
		nf.startFlow(begin, end)
	} else if target != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			nf.refreshMu.Lock()
			defer nf.refreshMu.Unlock()

			nf.mu.Lock()
			destroyed := nf.destroyed
			nf.mu.Unlock()
			if destroyed {
				return
			}
			if end == "" {
				target.SetText("")
			} else {
				target.SetText(prefix + end + suffix)
			}
			nf.Resize(target.MinSize())
			nf.Refresh()
		})
	}
}

func (nf *NumbersFlow) SetDuration(d time.Duration) {
	nf.mu.Lock()
	nf.duration = d
	nf.mu.Unlock()
}

func (nf *NumbersFlow) SetPrefixSuffix(prefix, suffix string) {
	nf.mu.Lock()
	nf.prefix = prefix
	nf.suffix = suffix
	cur := nf.current
	nf.mu.Unlock()

	if cur != "" {
		nf.SetText(cur)
	}
}

func (nf *NumbersFlow) SetTextSize(size float32) {
	nf.mu.Lock()
	target := nf.target
	nf.mu.Unlock()
	if target != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			nf.refreshMu.Lock()
			defer nf.refreshMu.Unlock()

			nf.mu.Lock()
			destroyed := nf.destroyed
			nf.mu.Unlock()
			if destroyed {
				return
			}
			target.SetTextSize(size)
			nf.Resize(target.MinSize())
		})
	}
}

func (nf *NumbersFlow) SetColor(col color.Color) {
	nf.mu.Lock()
	target := nf.target
	nf.mu.Unlock()
	if target != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			nf.refreshMu.Lock()
			defer nf.refreshMu.Unlock()

			nf.mu.Lock()
			destroyed := nf.destroyed
			nf.mu.Unlock()
			if !destroyed {
				target.SetColor(col)
			}
		})
	}
}

func (nf *NumbersFlow) SetAlpha(a uint8) {
	nf.mu.Lock()
	target := nf.target
	nf.mu.Unlock()
	if target != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			nf.refreshMu.Lock()
			defer nf.refreshMu.Unlock()

			nf.mu.Lock()
			destroyed := nf.destroyed
			nf.mu.Unlock()
			if !destroyed {
				target.SetAlpha(a)
			}
		})
	}
}

func (nf *NumbersFlow) GetText() string {
	nf.mu.Lock()
	target := nf.target
	nf.mu.Unlock()
	if target == nil {
		return ""
	}
	return target.GetText()
}

func (nf *NumbersFlow) MinSize() fyne.Size {
	nf.mu.Lock()
	target := nf.target
	nf.mu.Unlock()
	if target == nil {
		return fyne.Size{}
	}
	return target.MinSize()
}

func (nf *NumbersFlow) Visible() bool {
	nf.mu.Lock()
	target := nf.target
	nf.mu.Unlock()
	return nf.BaseWidget.Visible() && target != nil && target.Visible()
}

func (nf *NumbersFlow) SetText(t string) {
	nf.mu.Lock()
	if nf.destroyed || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}
	nf.prev = t
	nf.current = t
	prefix := nf.prefix
	suffix := nf.suffix
	target := nf.target
	nf.mu.Unlock()

	if target != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			nf.refreshMu.Lock()
			defer nf.refreshMu.Unlock()

			nf.mu.Lock()
			destroyed := nf.destroyed
			nf.mu.Unlock()
			if destroyed {
				return
			}
			if t == "" {
				target.SetText("")
			} else {
				target.SetText(prefix + t + suffix)
			}
			nf.Resize(target.MinSize())
		})
	}
}

func (nf *NumbersFlow) SetValue(nextValue string) {
	nf.mu.Lock()
	if nf.destroyed || nf.target == nil || nf.current == nextValue || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}

	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}

	startValue := nf.current
	nf.prev = startValue
	nf.current = nextValue

	if nextValue == "" || startValue == "" || !nf.BaseWidget.Visible() || nf.paused {
		nf.mu.Unlock()
		nf.SetText(nextValue)
		return
	}
	nf.mu.Unlock()

	nf.startFlow(startValue, nextValue)
}

func (nf *NumbersFlow) startFlow(begin, end string) {
	nf.mu.Lock()
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}

	if nf.destroyed || nf.target == nil || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}

	if !JC.UseAnimations().TryAcquireSlot() {
		nf.mu.Unlock()
		nf.SetText(end)
		return
	}

	prefix := nf.prefix
	suffix := nf.suffix
	dur := nf.duration

	ctx, cancel := context.WithCancel(JC.ShutdownCtx)
	nf.cancel = cancel
	nf.running = true
	nf.mu.Unlock()

	go func() {
		defer JC.UseAnimations().ReleaseSlot()
		defer func() {
			nf.mu.Lock()
			nf.running = false
			nf.mu.Unlock()
		}()

		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()

		startTime := time.Now()
		lastRendered := begin

		for {
			select {
			case <-JC.ShutdownCtx.Done():
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				if JC.IsShuttingDown() {
					return
				}

				rawT := float64(time.Since(startTime)) / float64(dur)
				if rawT >= 1.0 {
					nf.mu.Lock()
					nf.prev = end
					nf.mu.Unlock()

					if !JC.IsShuttingDown() && ctx.Err() == nil {
						fyne.Do(func() {
							if JC.IsShuttingDown() || ctx.Err() != nil {
								return
							}
							nf.refreshMu.Lock()
							defer nf.refreshMu.Unlock()

							nf.mu.Lock()
							target := nf.target
							destroyed := nf.destroyed
							nf.mu.Unlock()
							if target != nil && !destroyed {
								target.SetText(prefix + end + suffix)
								nf.Resize(target.MinSize())
							}
						})
					}
					return
				}

				easedT := rawT * rawT * (3.0 - 2.0*rawT)
				stepStr := lerpNumberFlow(begin, end, easedT)

				if stepStr != lastRendered {
					lastRendered = stepStr
					rendered := stepStr
					if !JC.IsShuttingDown() && ctx.Err() == nil {
						fyne.Do(func() {
							if JC.IsShuttingDown() || ctx.Err() != nil {
								return
							}
							nf.refreshMu.Lock()
							defer nf.refreshMu.Unlock()

							nf.mu.Lock()
							target := nf.target
							destroyed := nf.destroyed
							nf.mu.Unlock()
							if target != nil && !destroyed {
								target.SetText(prefix + rendered + suffix)
								nf.Resize(target.MinSize())
							}
						})
					}
				}
			}
		}
	}()
}

func (nf *NumbersFlow) CreateRenderer() fyne.WidgetRenderer {
	return &numbersFlowRenderer{nf: nf}
}

func (nf *NumbersFlow) Hide() {
	nf.mu.Lock()
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}
	nf.mu.Unlock()

	if !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			nf.refreshMu.Lock()
			defer nf.refreshMu.Unlock()

			nf.mu.Lock()
			destroyed := nf.destroyed
			nf.mu.Unlock()
			if !destroyed {
				nf.BaseWidget.Hide()
			}
		})
	}
}

func (nf *NumbersFlow) Destroy() {
	nf.refreshMu.Lock()
	nf.mu.Lock()
	if nf.destroyed {
		nf.mu.Unlock()
		nf.refreshMu.Unlock()
		return
	}
	nf.destroyed = true
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}
	nf.target = nil
	nf.prev = ""
	nf.current = ""
	nf.prefix = ""
	nf.suffix = ""
	nf.mu.Unlock()
	nf.refreshMu.Unlock()

	JC.UseAnimations().Unregister(nf)
	// JC.Logln("NumbersFlow destroyed cleanly")
}

type numbersFlowRenderer struct {
	nf *NumbersFlow
}

func (r *numbersFlowRenderer) Layout(size fyne.Size) {
	r.nf.mu.Lock()
	target := r.nf.target
	r.nf.mu.Unlock()
	if target != nil {
		target.Resize(size)
	}
}

func (r *numbersFlowRenderer) MinSize() fyne.Size {
	return r.nf.MinSize()
}

func (r *numbersFlowRenderer) Refresh() {
	r.nf.mu.Lock()
	target := r.nf.target
	r.nf.mu.Unlock()
	if target != nil {
		target.Refresh()
	}
}

func (r *numbersFlowRenderer) Objects() []fyne.CanvasObject {
	r.nf.mu.Lock()
	target := r.nf.target
	r.nf.mu.Unlock()
	if target == nil {
		return nil
	}
	return []fyne.CanvasObject{target}
}

func (r *numbersFlowRenderer) Destroy() {
	r.nf.mu.Lock()
	if r.nf.cancel != nil {
		r.nf.cancel()
		r.nf.cancel = nil
	}
	r.nf.mu.Unlock()
}

func lerpNumberFlow(startValue, targetValue string, t float64) string {
	if t <= 0.0 {
		return startValue
	}
	if t >= 1.0 {
		return targetValue
	}
	if startValue == "" && targetValue == "" {
		return ""
	}

	startRunes := []rune(startValue)
	targetRunes := []rune(targetValue)
	var digitPositions []int

	for i, r := range targetRunes {
		if unicode.IsDigit(r) {
			digitPositions = append(digitPositions, i)
		}
	}

	if len(digitPositions) == 0 {
		return targetValue
	}

	firstChangingOrder := -1
	for order, pos := range digitPositions {
		startRune := '0'
		if len(startRunes) > pos {
			startRune = startRunes[pos]
		}
		targetRune := targetRunes[pos]

		if startRune != targetRune && unicode.IsDigit(startRune) && unicode.IsDigit(targetRune) {
			firstChangingOrder = order
			break
		}
	}

	if firstChangingOrder == -1 {
		return targetValue
	}

	slotWeights := make([]float64, len(digitPositions))
	totalStepsSum := 0.0

	for order, pos := range digitPositions {
		if order < firstChangingOrder {
			continue
		}

		startRune := '0'
		if len(startRunes) > pos {
			startRune = startRunes[pos]
		}
		targetRune := targetRunes[pos]

		sDigit := 0
		if unicode.IsDigit(startRune) {
			sDigit = int(startRune - '0')
		}
		tDigit := 0
		if unicode.IsDigit(targetRune) {
			tDigit = int(targetRune - '0')
		}

		if startRune == targetRune {
			sDigit = 0
		}

		distance := math.Abs(float64(tDigit - sDigit))
		weight := math.Max(2.0, distance)

		slotWeights[order] = weight
		totalStepsSum += weight
	}

	accumulatedWeights := make([]float64, len(digitPositions))
	rightToLeftAcc := 0.0
	for order := len(digitPositions) - 1; order >= firstChangingOrder; order-- {
		accumulatedWeights[order] = rightToLeftAcc
		rightToLeftAcc += slotWeights[order]
	}

	const staggerFactor = 0.4
	resultRunes := make([]rune, len(targetRunes))
	copy(resultRunes, targetRunes)

	for order, pos := range digitPositions {
		startRune := '0'
		if len(startRunes) > pos {
			startRune = startRunes[pos]
		}
		targetRune := targetRunes[pos]

		if !unicode.IsDigit(startRune) || !unicode.IsDigit(targetRune) {
			resultRunes[pos] = targetRune
			continue
		}

		if order < firstChangingOrder {
			resultRunes[pos] = targetRune
			continue
		}

		currentSlotWeight := slotWeights[order]
		slotStart := (accumulatedWeights[order] * staggerFactor) / totalStepsSum
		slotEnd := math.Min(1.0, math.Max(0.0, slotStart+(currentSlotWeight/totalStepsSum)))

		slotProgress := 0.0
		if t > slotStart && slotEnd > slotStart {
			slotProgress = math.Min(1.0, math.Max(0.0, (t-slotStart)/(slotEnd-slotStart)))
		}

		startDigit := int(startRune - '0')
		targetDigit := int(targetRune - '0')
		if startRune == targetRune {
			startDigit = 0
		}

		stepped := stepDigit(startDigit, targetDigit, slotProgress)
		resultRunes[pos] = rune(strconv.Itoa(stepped)[0])
	}

	return string(resultRunes)
}

func stepDigit(start, target int, progress float64) int {
	if progress <= 0.0 {
		return start
	}
	if progress >= 1.0 {
		return target
	}
	val := int(math.Round(float64(start) + float64(target-start)*progress))
	if val < 0 {
		return 0
	}
	if val > 9 {
		return 9
	}
	return val
}

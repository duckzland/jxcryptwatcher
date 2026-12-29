package widgets

import (
	"image/color"
	"math"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

type NumberFlowTarget interface {
	fyne.CanvasObject
	SetText(t string)
	GetText() string
	SetTextSize(size float32)
	SetColor(col color.Color)
	SetAlpha(a uint8)
}

type NumbersFlow struct {
	widget.BaseWidget
	target    NumberFlowTarget
	current   string
	prefix    string
	suffix    string
	duration  time.Duration
	paused    bool
	animating bool
	destroyed atomic.Bool
	runID     atomic.Uint64
}

func NewNumbersFlow(target NumberFlowTarget) *NumbersFlow {
	nf := &NumbersFlow{
		target:   target,
		duration: 800 * time.Millisecond,
	}
	nf.ExtendBaseWidget(nf)
	JC.UseAnimations().Register(nf)
	return nf
}

func (nf *NumbersFlow) wrapUI(val string) string {
	if val == "" {
		return ""
	}
	if nf.prefix == "" && nf.suffix == "" {
		return val
	}
	return nf.prefix + val + nf.suffix
}

func (nf *NumbersFlow) renderFullTextUI(full string, resize bool) {
	if nf.target == nil || nf.destroyed.Load() {
		return
	}
	nf.target.SetText(full)
	if resize {
		nf.Resize(nf.target.MinSize())
	}
}

func (nf *NumbersFlow) SetPaused(paused bool) {
	nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() {
			return
		}
		nf.paused = paused
		nf.animating = false
		nf.renderFullTextUI(nf.wrapUI(nf.current), true)
	})
}

func (nf *NumbersFlow) SetDuration(d time.Duration) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if !nf.destroyed.Load() {
			nf.duration = d
		}
	})
}

func (nf *NumbersFlow) SetPrefixSuffix(prefix, suffix string) {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.runID.Load() != id {
			return
		}
		nf.prefix, nf.suffix = prefix, suffix
		nf.animating = false
		if full := nf.wrapUI(nf.current); full != "" {
			nf.renderFullTextUI(full, true)
		}
	})
}

func (nf *NumbersFlow) SetTextSize(size float32) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.target != nil && !nf.destroyed.Load() {
			nf.target.SetTextSize(size)
			nf.Resize(nf.target.MinSize())
		}
	})
}

func (nf *NumbersFlow) SetColor(col color.Color) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.target != nil && !nf.destroyed.Load() {
			nf.target.SetColor(col)
		}
	})
}

func (nf *NumbersFlow) SetAlpha(a uint8) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.target != nil && !nf.destroyed.Load() {
			nf.target.SetAlpha(a)
		}
	})
}

func (nf *NumbersFlow) GetText() string {
	if nf.target == nil {
		return ""
	}
	return nf.target.GetText()
}

func (nf *NumbersFlow) MinSize() fyne.Size {
	if nf.target == nil {
		return fyne.Size{}
	}
	return nf.target.MinSize()
}

func (nf *NumbersFlow) Visible() bool {
	return nf.BaseWidget.Visible() && nf.target != nil && nf.target.Visible()
}

func (nf *NumbersFlow) SetText(val string) {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.runID.Load() != id {
			return
		}
		nf.animating = false
		nf.current = val
		nf.renderFullTextUI(nf.wrapUI(val), true)
	})
}

func (nf *NumbersFlow) SetValue(next string) {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.target == nil || nf.runID.Load() != id || nf.current == next {
			return
		}

		begin := nf.current
		wasAnimating := nf.animating
		nf.current = next
		fullNext := nf.wrapUI(next)

		if wasAnimating || next == "" || begin == "" || !nf.BaseWidget.Visible() || nf.paused {
			nf.animating = false
			nf.renderFullTextUI(fullNext, true)
			return
		}

		plan := (*numberFlowPlan)(nil).acquire(begin, next, nf.prefix, nf.suffix)
		if !plan.valid {
			plan.release()
			nf.animating = false
			nf.renderFullTextUI(fullNext, true)
			return
		}

		nf.animating = true
		dur := nf.duration
		fullBegin := plan.fullStart

		nf.target.SetText(fullNext)
		nf.Resize(nf.target.MinSize())
		nf.target.SetText(fullBegin)

		JC.UseAnimations().Enqueue(nil, func() {
			defer plan.release()

			ticker := time.NewTicker(75 * time.Millisecond)
			defer ticker.Stop()

			start := time.Now()

			for range ticker.C {
				if nf.destroyed.Load() || nf.runID.Load() != id {
					return
				}

				if time.Since(start) >= dur {
					fyne.Do(func() {
						if !nf.destroyed.Load() && nf.runID.Load() == id {
							nf.animating = false
							nf.renderFullTextUI(fullNext, true)
						}
					})
					return
				}

				rawT := float64(time.Since(start)) / float64(dur)
				easeT := 4 * rawT * rawT * rawT

				if rawT > 0.5 {
					easeT = 1 - math.Pow(-2*rawT+2, 3)/2
				}

				if step, ok := plan.step(easeT); ok {
					fyne.Do(func() {
						if !nf.destroyed.Load() && !nf.paused && nf.animating && nf.runID.Load() == id {
							nf.renderFullTextUI(step, false)
						}
					})
				}
			}
		})
	})
}

func (nf *NumbersFlow) Hide() {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.runID.Load() != id {
			return
		}
		nf.animating = false
		nf.renderFullTextUI(nf.wrapUI(nf.current), true)
		nf.BaseWidget.Hide()
	})
}

func (nf *NumbersFlow) Destroy() {
	if !nf.destroyed.CompareAndSwap(false, true) {
		return
	}
	nf.runID.Add(1)
	JC.UseAnimations().Unregister(nf)

	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		nf.animating = false
		nf.target = nil
	})
}

func (nf *NumbersFlow) CreateRenderer() fyne.WidgetRenderer {
	return &numbersFlowRenderer{nf: nf}
}

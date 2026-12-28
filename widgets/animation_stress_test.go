package widgets

import (
	"fmt"
	"image/color"
	"math/rand"
	"runtime"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

type stressFlowTarget struct {
	widget.BaseWidget
	mu   sync.Mutex
	text string
}

// serializedUIDriver wraps Fyne's headless test.Driver so DoFromGoroutine executes
// on a single serialized UI thread, matching real Desktop/Android Fyne behavior.
type serializedUIDriver struct {
	fyne.Driver
	uiMu sync.Mutex
}

func (d *serializedUIDriver) DoFromGoroutine(fn func(), wait bool) {
	d.uiMu.Lock()
	defer d.uiMu.Unlock()
	d.Driver.DoFromGoroutine(fn, wait)
}

type serializedUIApp struct {
	fyne.App
	drv *serializedUIDriver
}

func (a *serializedUIApp) Driver() fyne.Driver {
	return a.drv
}

func newSerializedTestApp() fyne.App {
	base := test.NewApp()
	wrapped := &serializedUIApp{
		App: base,
		drv: &serializedUIDriver{Driver: base.Driver()},
	}
	fyne.SetCurrentApp(wrapped)
	return wrapped
}

func newStressFlowTarget() *stressFlowTarget {
	m := &stressFlowTarget{}
	m.ExtendBaseWidget(m)
	return m
}

func (m *stressFlowTarget) SetText(t string) {
	m.mu.Lock()
	m.text = t
	m.mu.Unlock()
}

func (m *stressFlowTarget) GetText() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.text
}

func (m *stressFlowTarget) SetTextSize(float32)  {}
func (m *stressFlowTarget) SetColor(color.Color) {}
func (m *stressFlowTarget) SetAlpha(uint8)       {}
func (m *stressFlowTarget) Visible() bool        { return true }
func (m *stressFlowTarget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func TestHardcoreAnimationSoakAndChurn(t *testing.T) {
	app := newSerializedTestApp()
	defer app.Quit()

	w := test.NewWindow(nil)
	defer w.Close()

	for range 3 {
		runtime.GC()
		time.Sleep(30 * time.Millisecond)
	}
	baseGoroutines := runtime.NumGoroutine()

	JC.RegisterWorkerManager().Init()
	JC.RegisterAnimationManager().Init(4)
	JC.UseAnimations().Resume()

	palette := []color.Color{
		color.RGBA{R: 15, G: 79, B: 52, A: 255},
		color.RGBA{R: 100, G: 29, B: 29, A: 255},
		color.RGBA{R: 44, G: 94, B: 169, A: 255},
		color.RGBA{R: 145, G: 80, B: 39, A: 255},
	}

	runCycle := func() {
		const panelCount = 40
		flows := make([]*NumbersFlow, panelCount)
		bgs := make([]*PixelatedBackground, panelCount)
		for i := range panelCount {
			flows[i] = NewNumbersFlow(newStressFlowTarget())
			flows[i].SetDuration(40 * time.Millisecond)
			flows[i].SetText("1000.00")

			bgs[i] = NewPixelatedBackground(palette[0], 6)
			bgs[i].duration = 40 * time.Millisecond
		}

		var wg sync.WaitGroup
		for g := range 10 {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				rng := rand.New(rand.NewSource(int64(workerID + 1)))
				for step := 0; step < 200; step++ {
					idx := rng.Intn(panelCount)
					flows[idx].SetValue(fmt.Sprintf("%.4f", rng.Float64()*99999))
					bgs[idx].SetColor(palette[rng.Intn(len(palette))])

					if step%25 == 0 {
						JC.UseAnimations().Pause()
						JC.UseAnimations().Resume()
					}
					if step%10 == 0 {
						time.Sleep(2 * time.Millisecond)
					}
				}
			}(g)
		}
		wg.Wait()

		for range 150 {
			nf := NewNumbersFlow(newStressFlowTarget())
			nf.SetDuration(200 * time.Millisecond)
			nf.SetText("10.00")
			nf.SetValue("99.99")

			bg := NewPixelatedBackground(palette[0], 6)
			bg.duration = 200 * time.Millisecond
			bg.SetColor(palette[1])

			nf.Destroy()
			bg.Destroy()
		}

		for i := range panelCount {
			flows[i].Destroy()
			bgs[i].Destroy()
		}
		JC.UseAnimations().Destroy()
		JC.RegisterAnimationManager().Init(4)
	}

	gcAndSettle := func() {
		for range 4 {
			runtime.GC()
			time.Sleep(50 * time.Millisecond)
		}
	}

	runCycle()
	gcAndSettle()
	var afterRound1 runtime.MemStats
	runtime.ReadMemStats(&afterRound1)

	runCycle()
	gcAndSettle()
	var afterRound2 runtime.MemStats
	runtime.ReadMemStats(&afterRound2)

	// Tear down the 4 animation workers and workerManager before measuring final goroutines
	JC.UseAnimations().Destroy()
	JC.UseWorker().Destroy()
	gcAndSettle()

	endGoroutines := runtime.NumGoroutine()
	steadyDeltaKB := (int64(afterRound2.HeapAlloc) - int64(afterRound1.HeapAlloc)) / 1024
	t.Logf("Goroutines: base=%d end=%d | Round1=%dKB Round2=%dKB (steadyDelta=%+dKB)", baseGoroutines, endGoroutines, afterRound1.HeapAlloc/1024, afterRound2.HeapAlloc/1024, steadyDeltaKB)

	if endGoroutines > baseGoroutines+2 {
		t.Fatalf("GOROUTINE LEAK: base=%d, end=%d", baseGoroutines, endGoroutines)
	}
	if steadyDeltaKB > 512 {
		t.Fatalf("STEADY-STATE MEMORY LEAK: Round 2 grew by %d KB over Round 1", steadyDeltaKB)
	}
}

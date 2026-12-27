package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
	"jxwatcher/widgets"
)

// flowTextTarget implements widgets.FlowTarget using canvas.Text with Monospace enabled
// so digits never jitter horizontally while rolling.
type flowTextTarget struct {
	widget.BaseWidget
	text *canvas.Text
}

func newFlowTextTarget(initial string, size float32) *flowTextTarget {
	t := canvas.NewText(initial, color.White)
	t.TextSize = size
	t.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}

	ft := &flowTextTarget{text: t}
	ft.ExtendBaseWidget(ft)
	return ft
}

func (f *flowTextTarget) SetText(s string) {
	f.text.Text = s
	f.text.Refresh()
}

func (f *flowTextTarget) GetText() string        { return f.text.Text }
func (f *flowTextTarget) SetTextSize(s float32)  { f.text.TextSize = s; f.text.Refresh() }
func (f *flowTextTarget) SetColor(c color.Color) { f.text.Color = c; f.text.Refresh() }
func (f *flowTextTarget) SetAlpha(a uint8) {
	r, g, b, _ := f.text.Color.RGBA()
	f.text.Color = color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: a}
	f.text.Refresh()
}
func (f *flowTextTarget) MinSize() fyne.Size { return f.text.MinSize() }
func (f *flowTextTarget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(f.text)
}

func main() {
	a := app.New()
	w := a.NewWindow("NumbersFlow Preview")
	w.Resize(fyne.NewSize(380, 240))

	JC.RegisterWorkerManager().Init()
	JC.RegisterAnimationManager().Init(4)
	defer func() {
		JC.UseAnimations().Destroy()
		JC.UseWorker().Destroy()
	}()

	target := newFlowTextTarget("98.50", 34)
	flow := widgets.NewNumbersFlow(target)
	flow.SetPrefixSuffix("$", " USD")
	flow.SetDuration(600 * time.Millisecond)
	flow.SetText("98.50")

	// Sample prices including digit-count jumps (2 digits <-> 3 digits <-> 5 digits)
	samples := []string{
		"98.50",
		"104.25",
		"99.80",
		"1,250.75",
		"84,920.10",
		"9,840.00",
	}

	idx := 0
	nextSample := func() {
		idx = (idx + 1) % len(samples)
		flow.SetValue(samples[idx])
	}

	randomTick := func() {
		val := rand.Float64() * 12000
		flow.SetValue(fmt.Sprintf("%.2f", val))
	}

	controls := container.NewHBox(
		widget.NewButton("Next Sample", nextSample),
		widget.NewButton("Random Jump", randomTick),
	)

	content := container.NewPadded(container.NewBorder(
		widget.NewLabel("Live NumbersFlow Preview (600ms)"),
		controls,
		nil,
		nil,
		container.NewCenter(flow),
	))

	w.SetContent(content)

	// Auto-advance every 1.1s so you can watch transitions hands-free
	go func() {
		ticker := time.NewTicker(1100 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			nextSample()
		}
	}()

	_ = layout.NewSpacer()
	w.ShowAndRun()
}

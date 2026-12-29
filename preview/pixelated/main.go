package main

import (
	"fmt"
	"image/color"
	"runtime"
	"runtime/debug"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
	"jxwatcher/panels"
	"jxwatcher/widgets"
)

type sizedBoxLayout struct {
	size fyne.Size
}

func (l *sizedBoxLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return l.size
}

func (l *sizedBoxLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	}
}

func makePreviewCard(label, prefix, initialPrice, suffix string, fontSize float32, size fyne.Size, initial color.Color) (*widgets.PixelatedBackground, *widgets.NumbersFlow, fyne.CanvasObject) {
	bg := widgets.NewPixelatedBackground(initial, 8)
	title := panels.NewPanelText(label, color.White, fontSize*0.8, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	priceTarget := panels.NewPanelText("", color.White, fontSize, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	priceFlow := widgets.NewNumbersFlow(priceTarget)
	priceFlow.SetPrefixSuffix(prefix, suffix)
	priceFlow.SetText(initialPrice)

	card := container.NewStack(
		bg,
		container.NewPadded(container.NewVBox(title, layout.NewSpacer(), priceFlow)),
	)

	return bg, priceFlow, container.New(&sizedBoxLayout{size: size}, card)
}

func main() {
	a := app.New()
	w := a.NewWindow("Pixelated & NumbersFlow S / M / L Preview")
	w.Resize(fyne.NewSize(520, 480))

	JC.RegisterWorkerManager().Init()
	JC.RegisterAnimationManager().Init(4)
	defer func() {
		JC.UseAnimations().Destroy()
		JC.UseWorker().Destroy()
	}()

	memLabel := widget.NewLabel("Heap: -- MB | Sys: -- MB | Goroutines: --")

	green := color.RGBA{R: 15, G: 110, B: 68, A: 255}
	red := color.RGBA{R: 145, G: 32, B: 32, A: 255}
	blue := color.RGBA{R: 35, G: 85, B: 165, A: 255}
	palette := []color.Color{green, red, blue}

	bgS, flowS, cardS := makePreviewCard("S (110x64)", "+", "4.20", "%", 13, fyne.NewSize(110, 64), green)
	bgTicker, flowTicker, cardTicker := makePreviewCard("Short (220x38)", "$", "98,420", "", 13, fyne.NewSize(220, 38), green)
	bgM, flowM, cardM := makePreviewCard("M (260x110)", "$", "3,412.80", "", 16, fyne.NewSize(260, 110), green)
	bgL, flowL, cardL := makePreviewCard("L (460x150)", "$", "98,420.50", "", 22, fyne.NewSize(460, 150), green)

	bgs := []*widgets.PixelatedBackground{bgS, bgTicker, bgM, bgL}
	pricesS := []string{"4.20", "1.85", "9.64"}
	pricesTicker := []string{"98,420", "97,890", "99,105"}
	pricesM := []string{"3,412.80", "3,298.45", "3,510.12"}
	pricesL := []string{"98,420.50", "97,890.15", "99,105.80"}

	idx := 0
	trigger := func() {
		idx = (idx + 1) % len(palette)
		next := palette[idx]
		for _, bg := range bgs {
			bg.SetColor(next)
		}
		flowS.SetValue(pricesS[idx])
		flowTicker.SetValue(pricesTicker[idx])
		flowM.SetValue(pricesM[idx])
		flowL.SetValue(pricesL[idx])
	}

	forceGC := func() {
		runtime.GC()
		debug.FreeOSMemory()
	}

	controls := container.NewHBox(
		widget.NewButton("Trigger Flash Now", trigger),
		widget.NewButton("Force GC", forceGC),
	)

	header := container.NewVBox(
		widget.NewLabel("Live PixelatedBackground + NumbersFlow S / Short / M / L"),
		memLabel,
	)

	grid := container.NewVBox(
		container.NewHBox(cardS, cardTicker),
		cardM,
		cardL,
	)

	w.SetContent(container.NewPadded(container.NewBorder(header, controls, nil, nil, grid)))

	go func() {
		var m runtime.MemStats
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			runtime.ReadMemStats(&m)
			info := fmt.Sprintf("Heap: %.2f MB | Sys: %.2f MB | Goroutines: %d | GC: %d",
				float64(m.HeapAlloc)/1024/1024,
				float64(m.Sys)/1024/1024,
				runtime.NumGoroutine(),
				m.NumGC,
			)
			fyne.Do(func() {
				memLabel.SetText(info)
			})
		}
	}()

	go func() {
		ticker := time.NewTicker(1200 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			trigger()
		}
	}()

	w.ShowAndRun()
}

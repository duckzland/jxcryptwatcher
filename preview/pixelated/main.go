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
	"jxwatcher/widgets"
)

func main() {
	a := app.New()
	w := a.NewWindow("Pixelated & NumbersFlow Preview")
	w.Resize(fyne.NewSize(420, 280))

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

	bg := widgets.NewPixelatedBackground(green, 10)
	title := widget.NewLabelWithStyle("BTC / USDT", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	price := widget.NewLabelWithStyle("$98,420.50", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})

	card := container.NewStack(
		bg,
		container.NewPadded(container.NewVBox(title, layout.NewSpacer(), price)),
	)

	idx := 0
	trigger := func() {
		idx = (idx + 1) % len(palette)
		bg.SetColor(palette[idx])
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
		widget.NewLabel("Live PixelatedBackground Preview (600ms)"),
		memLabel,
	)

	w.SetContent(container.NewPadded(container.NewBorder(header, controls, nil, nil, card)))

	// Update UX memory label every 1s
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

	// Auto-trigger every 1.2s so you can watch transitions hands-free
	go func() {
		ticker := time.NewTicker(1200 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			trigger()
		}
	}()

	w.ShowAndRun()
}

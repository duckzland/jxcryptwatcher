package main

import (
	"image/color"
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
	w.Resize(fyne.NewSize(380, 260))

	JC.RegisterWorkerManager().Init()
	JC.RegisterAnimationManager().Init(4)
	defer func() {
		JC.UseAnimations().Destroy()
		JC.UseWorker().Destroy()
	}()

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

	btn := widget.NewButton("Trigger Flash Now", trigger)
	w.SetContent(container.NewPadded(container.NewBorder(nil, btn, nil, nil, card)))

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

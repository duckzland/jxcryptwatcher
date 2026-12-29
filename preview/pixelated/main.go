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

func makePreviewCard(label, priceText string, size fyne.Size, initial color.Color) (*widgets.PixelatedBackground, fyne.CanvasObject) {
	bg := widgets.NewPixelatedBackground(initial, 8)
	title := widget.NewLabelWithStyle(label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	price := widget.NewLabelWithStyle(priceText, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})

	card := container.NewStack(
		bg,
		container.NewPadded(container.NewVBox(title, layout.NewSpacer(), price)),
	)

	return bg, container.New(&sizedBoxLayout{size: size}, card)
}

func main() {
	a := app.New()
	w := a.NewWindow("Pixelated S / M / L Preview")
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

	bgS, cardS := makePreviewCard("S (110x64)", "+4.2%", fyne.NewSize(110, 64), green)
	bgTicker, cardTicker := makePreviewCard("Short (220x38)", "$98,420", fyne.NewSize(220, 38), green)
	bgM, cardM := makePreviewCard("M (260x110)", "$3,412.80", fyne.NewSize(260, 110), green)
	bgL, cardL := makePreviewCard("L (460x150)", "$98,420.50", fyne.NewSize(460, 150), green)

	bgs := []*widgets.PixelatedBackground{bgS, bgTicker, bgM, bgL}

	idx := 0
	trigger := func() {
		idx = (idx + 1) % len(palette)
		next := palette[idx]
		for _, bg := range bgs {
			bg.SetColor(next)
		}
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
		widget.NewLabel("Live PixelatedBackground S / Short / M / L (600ms)"),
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

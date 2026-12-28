package main

import (
	_ "embed"
	"fmt"
	"image/color"
	"math/rand"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
	"jxwatcher/panels"
	"jxwatcher/widgets"
)

func main() {
	JC.App = app.New()
	JC.Window = JC.App.NewWindow("NumbersFlow + PanelText Preview")
	JC.Window.Resize(fyne.NewSize(420, 260))

	JC.RegisterThemeManager().Init()

	JC.App.Settings().SetTheme(JC.UseTheme())

	regularFont, err := os.ReadFile("fonts/Inter-Medium-Subset.ttf")
	if err != nil {
		panic(err)
	}
	boldFont, err := os.ReadFile("fonts/Inter-Bold-Subset.ttf")
	if err != nil {
		panic(err)
	}
	JC.UseTheme().SetFonts(fyne.TextStyle{Bold: false}, fyne.NewStaticResource("Inter-Medium-Subset.ttf", regularFont))
	JC.UseTheme().SetFonts(fyne.TextStyle{Bold: true}, fyne.NewStaticResource("Inter-Bold-Subset.ttf", boldFont))

	JC.RegisterWorkerManager().Init()
	JC.RegisterAnimationManager().Init(4)
	defer func() {
		JC.UseAnimations().Destroy()
		JC.UseWorker().Destroy()
	}()

	memLabel := widget.NewLabel("Heap: -- MB | Sys: -- MB | Goroutines: --")

	// Must match registered font style (Bold: true, Monospace: false)
	target := panels.NewPanelText(
		"98.50",
		color.White,
		34,
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	flow := widgets.NewNumbersFlow(target)
	flow.SetPrefixSuffix("$", " USD")
	flow.SetDuration(600 * time.Millisecond)
	flow.SetText("98.50")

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

	forceGC := func() {
		runtime.GC()
		debug.FreeOSMemory()
	}

	controls := container.NewHBox(
		widget.NewButton("Next Sample", nextSample),
		widget.NewButton("Random Jump", randomTick),
		widget.NewButton("Force GC", forceGC),
	)

	header := container.NewVBox(
		widget.NewLabel("Live NumbersFlow + PanelText (600ms)"),
		memLabel,
	)

	content := container.NewPadded(container.NewBorder(
		header,
		controls,
		nil,
		nil,
		container.NewCenter(flow),
	))

	JC.Window.SetContent(content)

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

	// Auto-advance every 1.1s
	go func() {
		ticker := time.NewTicker(1100 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			nextSample()
		}
	}()

	JC.Window.ShowAndRun()
}

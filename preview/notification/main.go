package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
	"jxwatcher/widgets"
)

func main() {
	JC.App = app.New()
	JC.Window = JC.App.NewWindow("Notification Preview")
	JC.Window.Resize(fyne.NewSize(460, 260))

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

	widgets.NotificationInit()
	notify := widgets.UseNotification()
	notify.Resize(fyne.NewSize(420, 36))

	memLabel := widget.NewLabel("Heap: -- MB | Sys: -- MB | Goroutines: --")

	messages := []string{
		JC.NotifyApplicationIsStarting,
		JC.NotifyFetchingTheLatestExchangeRates,
		JC.NotifyExchangeFetchCompleted,
		JC.NotifyFetchingTheLatestTickerData,
		JC.NotifyTickerFetchCompleted,
		JC.NotifyConfigurationSavedSuccessfully,
		JC.NotifyNewPanelCreated,
		JC.NotifyPanelSettingsSaved,
		JC.NotifyPleaseCheckYourNetworkConnection,
	}

	idx := 0
	nextMessage := func() {
		msg := messages[idx]
		idx = (idx + 1) % len(messages)
		notify.SetText(msg)
	}

	fadeOut := func() {
		notify.ClearText()
	}

	forceGC := func() {
		runtime.GC()
		debug.FreeOSMemory()
	}

	controls := container.NewHBox(
		widget.NewButton("Next Message", nextMessage),
		widget.NewButton("Fade Out", fadeOut),
		widget.NewButton("Force GC", forceGC),
	)

	header := container.NewVBox(
		widget.NewLabel("Live Cached NotificationDisplay Preview"),
		memLabel,
	)
	content := container.NewPadded(container.NewBorder(
		header,
		controls,
		nil,
		nil,
		container.NewVBox(notify),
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

	// Auto-cycle: show message, then fade out after 1.2s
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			nextMessage()
			time.AfterFunc(1200*time.Millisecond, fadeOut)
		}
	}()

	nextMessage()
	JC.Window.ShowAndRun()
}

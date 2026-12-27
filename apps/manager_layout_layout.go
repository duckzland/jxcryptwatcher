package apps

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	JC "jxwatcher/core"
)

type mainLayout struct {
	padding     float32
	parent      *layoutManager
	topBar      *fyne.Container
	tickers     *fyne.Container
	overlay     *fyne.Container
	content     *container.Scroll
	placeholder *dragPlaceholder
	background  *canvas.Rectangle
	cSize       fyne.Size
}

func (a *mainLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	if size.Width <= 0 || size.Height <= 0 || a.topBar == nil || a.content == nil {
		return
	}

	const splitThreshold = 1900.0
	const minTickerWidth = 1200.0

	padding := a.padding

	var topSize fyne.Size
	var tickerHeight fyne.Size
	var contentY float32 = padding

	// BugFix: Fyne 2.7 allows 0 width and height on resize, limit them!
	if size.Width < 320 {
		size.Width = 320
	}
	if size.Height < 560 {
		size.Height = 560
	}

	if a.background != nil {
		if a.background.Size() != size {
			a.background.Resize(size)
			a.background.Move(fyne.NewPos(0, 0))
		}

		a.background.SetMinSize(fyne.NewSize(320, 560))
	}

	if size.Width >= splitThreshold {

		topBarWidth := size.Width - 2*padding
		topBarHeight := a.topBar.MinSize().Height
		topBarY := float32(0)
		topBarSize := fyne.NewSize(topBarWidth, topBarHeight)
		topBarPos := fyne.NewPos(padding, contentY)
		topHeight := fyne.NewSize(topBarWidth, topBarHeight)

		if a.tickers.Size().Height > 0 {
			tickerWidth := size.Width * 0.4
			if tickerWidth < minTickerWidth {
				tickerWidth = minTickerWidth
			}

			topBarWidth = size.Width - tickerWidth - 3*padding
			topHeight = fyne.NewSize(topBarWidth, fyne.Max(a.topBar.MinSize().Height, a.tickers.MinSize().Height))

			tickerSize := fyne.NewSize(tickerWidth+10, topHeight.Height)
			tickerPos := fyne.NewPos(padding, contentY)

			if a.tickers.Size() != tickerSize {
				a.tickers.Resize(tickerSize)
			}

			if a.tickers.Position() != tickerPos {
				a.tickers.Move(tickerPos)
			}

			topBarY = (topHeight.Height - topBarHeight) / 2
			topBarSize = fyne.NewSize(topBarWidth, topHeight.Height)
			topBarPos = fyne.NewPos(tickerWidth+2*padding, contentY+topBarY)
		}

		if a.topBar.Size() != topBarSize {
			a.topBar.Resize(topBarSize)
		}

		if a.topBar.Position() != topBarPos {
			a.topBar.Move(topBarPos)
		}

		contentY += topHeight.Height + padding

	} else {
		topSize = a.topBar.MinSize()
		topBarSize := fyne.NewSize(size.Width-2*padding, topSize.Height)
		topBarPos := fyne.NewPos(padding, contentY)

		if a.topBar.Size() != topBarSize {
			a.topBar.Resize(topBarSize)
		}

		if a.topBar.Position() != topBarPos {
			a.topBar.Move(topBarPos)
		}

		contentY += topSize.Height + padding

		if a.tickers != nil && len(a.tickers.Objects) > 0 {
			tickerHeight = a.tickers.MinSize()
			tickerSize := fyne.NewSize(size.Width-padding-2, tickerHeight.Height)
			tickerPos := fyne.NewPos(padding, contentY)

			if a.tickers.Size() != tickerSize {
				a.tickers.Resize(tickerSize)
			}

			if a.tickers.Position() != tickerPos {
				a.tickers.Move(tickerPos)
			}
			contentY += tickerHeight.Height + padding
		}
	}

	contentSize := fyne.NewSize(size.Width-padding-2, size.Height-contentY-padding)
	contentPos := fyne.NewPos(padding, contentY)

	if a.content.Position() != contentPos {
		a.content.Move(contentPos)
	}

	if a.content.Size() != contentSize {
		a.content.Resize(contentSize)

		// BugFix: container vscroll height change doesnt trigger refresh or container width change not refreshing as well
		a.content.Refresh()
	}

	if a.placeholder != nil {
		a.placeholder.Move(fyne.NewPos(0, -JC.UseTheme().Size(JC.SizePanelHeight)))
	}

	if a.overlay != nil {
		a.overlay.Resize(size)
	}
}

func (a *mainLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	if a.cSize.Height == 0 {
		var top fyne.Size
		if a.topBar != nil {
			top = a.topBar.MinSize()
		}

		var content fyne.Size
		if a.content != nil {
			content = a.content.MinSize()
		}

		width := fyne.Max(top.Width, content.Width) + 2*a.padding
		height := top.Height + content.Height + 3*a.padding

		if a.tickers != nil && len(a.tickers.Objects) > 0 {
			height += a.tickers.MinSize().Height
		}

		if height < 560 {
			height = 560
		}

		if width < 320 {
			width = 320
		}

		a.cSize = fyne.NewSize(width, height)
	}

	return a.cSize
}

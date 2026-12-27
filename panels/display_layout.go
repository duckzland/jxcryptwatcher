package panels

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	JC "jxwatcher/core"
	JW "jxwatcher/widgets"
)

var panelDisplayLayoutCachedSize fyne.Size

type panelDisplayLayout struct {
	background  *JW.PixelatedBackground
	title       *panelText
	content     *JW.NumbersFlow
	subtitle    *panelText
	bottomText  *panelText
	watcherSign *canvas.Image
	action      *panelAction
}

func (pl *panelDisplayLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if size.Width <= 0 && size.Height <= 0 {
		return
	}

	if len(objects) == 0 {
		return
	}

	spacer := float32(0)

	if pl.background != nil {
		if pl.background.Size() != size {
			pl.background.Resize(size)
		}

		if pl.background.Position() != fyne.NewPos(0, 0) {
			pl.background.Move(fyne.NewPos(0, 0))
		}
	}

	centerItems := []fyne.CanvasObject{}
	sizes := []fyne.Size{}
	totalHeight := float32(0)
	ob := []fyne.CanvasObject{}

	if pl.title != nil {
		ob = append(ob, pl.title)
	}
	if pl.content != nil {
		ob = append(ob, pl.content)
	}
	if pl.subtitle != nil {
		ob = append(ob, pl.subtitle)
	}
	if pl.bottomText != nil {
		ob = append(ob, pl.bottomText)
	}

	for _, obj := range ob {
		if obj.Visible() {
			sz := obj.MinSize()
			if sz.Width > 0 && sz.Height > 0 {
				centerItems = append(centerItems, obj)
				sizes = append(sizes, sz)
				totalHeight += sz.Height
			}
		}
	}

	totalHeight += spacer * float32(len(centerItems)-1)

	startY := (size.Height - totalHeight) / 2
	currentY := startY

	for i, obj := range centerItems {
		objSize := sizes[i]
		pos := fyne.NewPos(
			(size.Width-objSize.Width)/2,
			currentY,
		)

		if obj.Position() != pos {
			obj.Move(pos)
		}

		currentY += objSize.Height + spacer
	}

	if pl.action != nil {
		actionSize := pl.action.MinSize()
		actionPos := fyne.NewPos(size.Width-actionSize.Width, 0)

		if pl.action.Position() != actionPos {
			pl.action.Move(actionPos)
		}

		if pl.action.Size() != actionSize {
			pl.action.Resize(actionSize)
		}
	}

	if pl.watcherSign != nil {
		watcherSize := pl.watcherSign.MinSize()
		watcherPos := fyne.NewPos(8, 8)
		if pl.watcherSign.Position() != watcherPos {
			pl.watcherSign.Move(watcherPos)
		}

		if pl.watcherSign.Size() != watcherSize {
			pl.watcherSign.Resize(watcherSize)
		}
	}
}

func (pl *panelDisplayLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if panelDisplayLayoutCachedSize.Height == 0 {
		panelDisplayLayoutCachedSize = fyne.NewSize(JC.UseTheme().Size(JC.SizePanelWidth), JC.UseTheme().Size(JC.SizePanelHeight))
	}

	return panelDisplayLayoutCachedSize
}

func (pl *panelDisplayLayout) RemoveAll() {
	pl.SetContent(nil, nil, nil, nil, nil, nil, nil)
}

func (pl *panelDisplayLayout) SetContent(background *JW.PixelatedBackground, title *panelText, subtitle *panelText, content *JW.NumbersFlow, bottomText *panelText, watcherSign *canvas.Image, action *panelAction) {
	pl.background = background
	pl.title = title
	pl.subtitle = subtitle
	pl.content = content
	pl.bottomText = bottomText
	pl.watcherSign = watcherSign
	pl.action = action
}

package tickers

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

type tickerContainerLayout struct {
	container  *tickerContainer
	scroll     *container.Scroll
	dispatcher fyne.CanvasObject
}

func (r *tickerContainerLayout) Layout(size fyne.Size) {
	full := r.container.layout.MinSize(r.container.Objects)
	r.container.layout.Layout(r.container.Objects, fyne.NewSize(size.Width, max(size.Height, full.Height)))
	r.scroll.Resize(size)

	if r.dispatcher != nil {
		r.dispatcher.Resize(fyne.NewSize(size.Width-10, size.Height))
	}
}

func (r *tickerContainerLayout) MinSize() fyne.Size {
	s := r.container.layout.MinSize(r.container.Objects)
	vPad := r.container.layout.innerPadding[0] + r.container.layout.innerPadding[2]
	maxHeight := r.container.layout.minCellSize.Height*2 + vPad
	s.Height = min(s.Height, maxHeight)
	return s
}

func (r *tickerContainerLayout) Refresh() {
	if inner, ok := r.scroll.Content.(*fyne.Container); ok {
		inner.Objects = r.container.Objects
	}
	r.scroll.Refresh()
}

func (r *tickerContainerLayout) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.scroll, r.dispatcher}
}

func (r *tickerContainerLayout) Destroy() {
}

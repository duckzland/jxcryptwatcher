package tickers

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	JT "jxwatcher/types"
	"jxwatcher/widgets"
)

type tickerContainer struct {
	widget.BaseWidget
	Objects []fyne.CanvasObject
	layout  *tickerGridLayout
}

func (c *tickerContainer) Add(obj fyne.CanvasObject) {
	c.Objects = append(c.Objects, obj)
}

func (c *tickerContainer) Remove(obj fyne.CanvasObject) {
	for i, o := range c.Objects {
		if o == obj {
			c.Objects = append(c.Objects[:i], c.Objects[i+1:]...)
			break
		}
	}
}

func (c *tickerContainer) CreateRenderer() fyne.WidgetRenderer {
	inner := container.New(c.layout, c.Objects...)
	scroll := container.NewVScroll(inner)

	dispatcher := widgets.NewScrollDispatcher()
	dispatcher.SetScroller(scroll)

	return &tickerContainerLayout{
		container:  c,
		scroll:     scroll,
		dispatcher: dispatcher,
	}
}

func (c *tickerContainer) UpdateTickersContent(shouldUpdate func(pdt JT.TickerData) bool) {
	for _, obj := range c.Objects {
		if ticker, ok := obj.(*tickerDisplay); ok {

			pdt := JT.UseTickerMaps().GetDataByID(ticker.GetTag())

			if shouldUpdate != nil && !shouldUpdate(pdt) {
				continue
			}

			ticker.updateContent()
		}
	}
}

func NewTickerContainer(
	layout *tickerGridLayout,
	Objects []fyne.CanvasObject,
) *tickerContainer {
	c := &tickerContainer{
		Objects: Objects,
		layout:  layout,
	}

	c.ExtendBaseWidget(c)

	return c
}

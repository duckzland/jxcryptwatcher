package widgets

import (
	"image"
	"image/color"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

var notificationContainer *notificationDisplay

var fadeAlphas = [...]uint8{255, 160, 80, 0}

type notificationDisplay struct {
	widget.BaseWidget

	text      string
	textSize  float32
	padding   float32
	textStyle fyne.TextStyle
	cSize     fyne.Size
	pSize     fyne.Size
	img       *canvas.Image
	color     color.Color
	paused    bool

	destroyed atomic.Bool
	fadeID    atomic.Uint64
}

func (w *notificationDisplay) CreateRenderer() fyne.WidgetRenderer {
	return &notificationDisplayLayout{
		padding:   w.padding,
		text:      w.img,
		container: w,
	}
}

func (w *notificationDisplay) MinSize() fyne.Size {
	if w.cSize != (fyne.Size{}) {
		return w.cSize
	}
	width := JC.MeasureText(w.text, w.textSize, w.textStyle)
	height := w.textSize * 1.35
	w.cSize = fyne.NewSize(width, height)
	return w.cSize
}

func (w *notificationDisplay) Visible() bool {
	return w.BaseWidget.Visible() && w.text != JC.STRING_EMPTY
}

func (w *notificationDisplay) SetPaused(paused bool) {
	w.fadeID.Add(1)
	if w.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if w.destroyed.Load() {
			return
		}
		w.paused = paused
		if paused && w.text != JC.STRING_EMPTY {
			w.setTextUI(JC.STRING_EMPTY)
		}
	})
}

func (w *notificationDisplay) SetText(msg string) {
	id := w.fadeID.Add(1)
	if w.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if w.destroyed.Load() || w.fadeID.Load() != id {
			return
		}
		w.setTextUI(msg)
	})
}

func (w *notificationDisplay) setTextUI(msg string) {
	if w.destroyed.Load() {
		return
	}
	txt := JC.TruncateText(msg, w.pSize.Width, w.textSize, w.textStyle)
	if txt == w.text {
		w.SetAlpha(255)
		return
	}

	w.text = txt
	w.cSize = fyne.Size{}

	if w.text == JC.STRING_EMPTY {
		w.Hide()
		return
	}

	w.Show()
	w.MinSize()
	w.rasterize()
	w.SetAlpha(255)
	w.Refresh()
}

func (w *notificationDisplay) GetText() string {
	return w.text
}

func (w *notificationDisplay) ClearText() {
	id := w.fadeID.Add(1)
	if w.destroyed.Load() {
		return
	}

	JC.UseAnimations().Enqueue(nil, func() {
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()

		for _, alpha := range fadeAlphas {
			<-ticker.C
			if w.destroyed.Load() || w.fadeID.Load() != id {
				return
			}
			a := alpha
			fyne.Do(func() {
				if !w.destroyed.Load() && !w.paused && w.fadeID.Load() == id && w.Visible() {
					w.SetAlpha(a)
				}
			})
		}

		if !w.destroyed.Load() && w.fadeID.Load() == id {
			fyne.Do(func() {
				if !w.destroyed.Load() && w.fadeID.Load() == id {
					w.setTextUI(JC.STRING_EMPTY)
				}
			})
		}
	})
}

func (w *notificationDisplay) SetAlpha(a uint8) {
	if w.destroyed.Load() || w.img == nil {
		return
	}
	if nrgba, ok := w.img.Image.(*image.NRGBA); ok && nrgba != nil {
		JC.SetImageAlpha(nrgba, a)
		w.img.Refresh()
	}
}

func (w *notificationDisplay) SetColor(col color.Color) {
	if w.destroyed.Load() || w.img == nil {
		return
	}
	if nrgba, ok := w.img.Image.(*image.NRGBA); ok && nrgba != nil {
		JC.SetImageColor(nrgba, col)
		w.img.Refresh()
	}
}

func (w *notificationDisplay) rasterize() {
	if w.destroyed.Load() || w.img == nil {
		return
	}

	current, _ := w.img.Image.(*image.NRGBA)
	dst := JC.RasterizeText(current, w.text, w.textStyle, w.textSize, fyne.TextAlignCenter, w.color)
	if dst == nil {
		return
	}

	size := fyne.NewSize(float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy()))
	w.img.Image = dst
	w.cSize = size
	w.img.SetMinSize(size)
	w.img.Resize(size)
	w.img.Refresh()
}

func (w *notificationDisplay) Destroy() {
	if !w.destroyed.CompareAndSwap(false, true) {
		return
	}
	w.fadeID.Add(1)
	JC.UseAnimations().Unregister(w)

	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		w.img = nil
	})
}

func UseNotification() *notificationDisplay {
	return notificationContainer
}

func NotificationInit() {
	notificationContainer = NewNotificationDisplay()
}

func NewNotificationDisplay() *notificationDisplay {
	c := JC.UseTheme().GetColor(theme.ColorNameForeground)
	w := &notificationDisplay{
		text:      JC.STRING_EMPTY,
		color:     c,
		textSize:  JC.UseTheme().Size(JC.SizeNotificationText),
		textStyle: fyne.TextStyle{Bold: false},
		padding:   10,
		img:       canvas.NewImageFromImage(image.NewNRGBA(image.Rect(0, 0, 200, 18))),
	}

	w.img.FillMode = canvas.ImageFillOriginal
	w.img.ScaleMode = canvas.ImageScaleSmooth

	w.ExtendBaseWidget(w)
	JC.UseAnimations().Register(w)

	return w
}

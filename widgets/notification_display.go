package widgets

import (
	"context"
	"image"
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

var notificationContainer *notificationDisplay

type notificationDisplay struct {
	widget.BaseWidget
	mu        sync.Mutex
	text      string
	textSize  float32
	padding   float32
	textStyle fyne.TextStyle
	cSize     fyne.Size
	pSize     fyne.Size
	img       *canvas.Image
	color     color.Color
	cancel    context.CancelFunc
}

func (w *notificationDisplay) CreateRenderer() fyne.WidgetRenderer {
	return &notificationDisplayLayout{
		padding:   w.padding,
		text:      w.img,
		container: w,
	}
}

func (w *notificationDisplay) MinSize() fyne.Size {
	if w.cSize != fyne.NewSize(0, 0) {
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

func (w *notificationDisplay) SetText(msg string) {
	w.stopFade()

	maxWidth := w.pSize.Width
	txt := JC.TruncateText(msg, maxWidth, w.textSize, w.textStyle)

	if txt == w.text {
		return
	}

	w.text = txt
	w.cSize = fyne.NewSize(0, 0)

	if w.text == JC.STRING_EMPTY {
		w.Hide()
	} else {
		w.Show()
	}

	w.MinSize()
	w.rasterize()
	w.Refresh()
}

func (w *notificationDisplay) GetText() string {
	return w.text
}

func (w *notificationDisplay) ClearText() {
	w.stopFade()

	if !w.Visible() {
		return
	}

	w.mu.Lock()
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.mu.Unlock()

	go func() {
		alphas := []uint8{255, 160, 80, 0}
		ticker := time.NewTicker(80 * time.Millisecond)
		defer ticker.Stop()

		for _, alpha := range alphas {
			select {
			case <-JC.ShutdownCtx.Done():
				return
			case <-ctx.Done():
				fyne.Do(func() {
					w.SetAlpha(255)
				})
				return
			case <-ticker.C:
				if !w.Visible() {
					return
				}
				a := alpha
				fyne.Do(func() {
					if ctx.Err() == nil {
						w.SetAlpha(a)
					}
				})
			}
		}

		if ctx.Err() == nil {
			fyne.Do(func() {
				if ctx.Err() == nil {
					w.SetText(JC.STRING_EMPTY)
				}
			})
		}
	}()
}

func (w *notificationDisplay) stopFade() {
	w.mu.Lock()
	if w.cancel != nil {
		w.cancel()
		w.cancel = nil
	}
	w.mu.Unlock()
}

func (w *notificationDisplay) SetAlpha(a uint8) {
	if w.img == nil {
		return
	}
	JC.SetImageAlpha(w.img.Image.(*image.NRGBA), a)
	w.img.Refresh()
}

func (w *notificationDisplay) SetColor(col color.Color) {
	if w.img == nil {
		return
	}
	JC.SetImageColor(w.img.Image.(*image.NRGBA), col)
	w.img.Refresh()
}

func (w *notificationDisplay) rasterize() {

	if w.img == nil {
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

	return w
}

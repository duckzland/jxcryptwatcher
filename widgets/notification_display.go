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

var fadeAlphas = [...]uint8{160, 80, 0}

type notificationDisplay struct {
	widget.BaseWidget

	text      string
	textSize  float32
	padding   float32
	textStyle fyne.TextStyle
	cSize     fyne.Size
	pSize     fyne.Size
	img       *canvas.Image
	activeTpl *image.NRGBA
	fadeImg   *image.NRGBA
	cache     map[string]*image.NRGBA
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
	height := w.textSize * 1.35
	if w.text == JC.STRING_EMPTY {
		w.cSize = fyne.NewSize(0, height)
		return w.cSize
	}
	width := JC.MeasureText(w.text, w.textSize, w.textStyle)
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
		w.activeTpl = nil
		w.Hide()
		return
	}

	w.Show()
	w.rasterizeUI()
	w.img.Refresh()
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

		<-ticker.C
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
	if w.destroyed.Load() || w.img == nil || w.activeTpl == nil {
		return
	}
	if a == 255 {
		w.img.Image = w.activeTpl
		w.img.Refresh()
		return
	}

	bounds := w.activeTpl.Bounds()
	needW, needH := bounds.Dx(), bounds.Dy()
	if w.fadeImg == nil || w.fadeImg.Bounds().Dx() < needW || w.fadeImg.Bounds().Dy() < needH {
		maxW := needW
		maxH := needH
		if w.fadeImg != nil {
			maxW = max(maxW, w.fadeImg.Bounds().Dx())
			maxH = max(maxH, w.fadeImg.Bounds().Dy())
		}
		w.fadeImg = image.NewNRGBA(image.Rect(0, 0, maxW, maxH))
	}

	sub := w.fadeImg.SubImage(bounds).(*image.NRGBA)
	rowBytes := needW * 4
	for y := 0; y < needH; y++ {
		srcOff := y * w.activeTpl.Stride
		dstOff := y * sub.Stride
		copy(sub.Pix[dstOff:dstOff+rowBytes], w.activeTpl.Pix[srcOff:srcOff+rowBytes])
	}

	JC.SetImageAlpha(sub, a)
	w.img.Image = sub
	w.img.Refresh()
}

func (w *notificationDisplay) SetColor(col color.Color) {
	if w.destroyed.Load() || w.img == nil {
		return
	}
	w.color = col
	clear(w.cache)
	if w.text != JC.STRING_EMPTY {
		w.rasterizeUI()
		w.img.Refresh()
	}
}

func (w *notificationDisplay) rasterizeUI() {
	if w.destroyed.Load() || w.img == nil {
		return
	}

	tpl, ok := w.cache[w.text]
	if !ok || tpl == nil {
		tpl = JC.RasterizeText(nil, w.text, w.textStyle, w.textSize, fyne.TextAlignCenter, w.color)
		if tpl == nil {
			return
		}
		w.cache[w.text] = tpl
	}

	w.activeTpl = tpl
	size := fyne.NewSize(float32(tpl.Bounds().Dx()), float32(tpl.Bounds().Dy()))
	w.img.Image = tpl
	w.cSize = size
	w.img.SetMinSize(size)
	w.img.Resize(size)
}

func (w *notificationDisplay) Hide() {
	w.fadeID.Add(1)
	w.BaseWidget.Hide()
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
		w.activeTpl = nil
		w.fadeImg = nil
		clear(w.cache)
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
	initBuf := image.NewNRGBA(image.Rect(0, 0, 260, 24))
	w := &notificationDisplay{
		text:      JC.STRING_EMPTY,
		color:     c,
		textSize:  JC.UseTheme().Size(JC.SizeNotificationText),
		textStyle: fyne.TextStyle{Bold: false},
		padding:   10,
		fadeImg:   initBuf,
		cache:     make(map[string]*image.NRGBA, 32),
		img:       canvas.NewImageFromImage(initBuf),
	}

	w.img.FillMode = canvas.ImageFillOriginal
	w.img.ScaleMode = canvas.ImageScaleSmooth

	w.ExtendBaseWidget(w)
	JC.UseAnimations().Register(w)

	return w
}

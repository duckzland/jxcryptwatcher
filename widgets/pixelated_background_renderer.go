package widgets

import (
	"fyne.io/fyne/v2"

	JC "jxwatcher/core"
)

type pixelatedBgRenderer struct{ bg *PixelatedBackground }

func (r *pixelatedBgRenderer) Layout(size fyne.Size) {
	r.bg.size = size
	if r.bg.rect != nil {
		r.bg.rect.Resize(size)
	}
	if r.bg.shader != nil {
		r.bg.shader.Resize(size)
		scale := float32(1.0)
		if app := fyne.CurrentApp(); app != nil {
			if s := app.Settings().Scale(); s > 0 {
				scale = s
			}
		}
		if r.bg.shader.Uniforms != nil {
			r.bg.shader.Uniforms["u_scale"] = scale
			r.bg.shader.Uniforms["u_radius"] = r.bg.radius * scale
		}
	}
}

func (r *pixelatedBgRenderer) MinSize() fyne.Size {
	if r.bg.rect == nil {
		return fyne.Size{}
	}
	return r.bg.rect.MinSize()
}

func (r *pixelatedBgRenderer) Refresh() {
	if r.bg.rect != nil {
		r.bg.rect.Refresh()
	}
	if r.bg.shader != nil {
		r.bg.shader.Refresh()
	}
}

func (r *pixelatedBgRenderer) Objects() []fyne.CanvasObject {
	if !JC.IsMobile {
		if r.bg.shader != nil {
			return []fyne.CanvasObject{r.bg.shader}
		}
		return nil
	}
	if r.bg.animating && r.bg.shader != nil && r.bg.rect != nil {
		return []fyne.CanvasObject{r.bg.rect, r.bg.shader}
	}
	if r.bg.rect != nil {
		return []fyne.CanvasObject{r.bg.rect}
	}
	return nil
}

func (r *pixelatedBgRenderer) Destroy() {
	r.bg.runID.Add(1)
	r.bg.animating = false
	r.bg.detachShaderUI()
}

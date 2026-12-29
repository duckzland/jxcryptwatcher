package widgets

import "fyne.io/fyne/v2"

type pixelatedBgRenderer struct {
	bg      *PixelatedBackground
	objects []fyne.CanvasObject
}

func (r *pixelatedBgRenderer) Layout(size fyne.Size) {
	sh := r.bg.shader
	if sh == nil {
		return
	}
	sh.Resize(size)
	scale := r.bg.currentScale()
	if sh.Uniforms != nil {
		sh.Uniforms["u_scale"] = scale
		sh.Uniforms["u_radius"] = r.bg.radius * scale
	}
}

func (r *pixelatedBgRenderer) MinSize() fyne.Size {
	return fyne.Size{}
}

func (r *pixelatedBgRenderer) Refresh() {
	if r.bg.shader != nil {
		r.bg.shader.Refresh()
	}
}

func (r *pixelatedBgRenderer) Objects() []fyne.CanvasObject {
	sh := r.bg.shader
	if sh == nil {
		return nil
	}
	if len(r.objects) == 0 {
		r.objects = []fyne.CanvasObject{sh}
	} else {
		r.objects[0] = sh
	}
	return r.objects
}

func (r *pixelatedBgRenderer) Destroy() {
	r.bg.runID.Add(1)
	r.bg.animating = false
	r.bg.shader = nil
	r.objects = nil
}

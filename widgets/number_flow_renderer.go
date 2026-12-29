package widgets

import "fyne.io/fyne/v2"

type numbersFlowRenderer struct{ nf *NumbersFlow }

func (r *numbersFlowRenderer) Layout(size fyne.Size) {
	if r.nf.target != nil {
		r.nf.target.Resize(size)
	}
}

func (r *numbersFlowRenderer) MinSize() fyne.Size { return r.nf.MinSize() }

func (r *numbersFlowRenderer) Refresh() {
	if r.nf.target != nil {
		r.nf.target.Refresh()
	}
}

func (r *numbersFlowRenderer) Objects() []fyne.CanvasObject {
	if r.nf.target == nil {
		return nil
	}
	return []fyne.CanvasObject{r.nf.target}
}

func (r *numbersFlowRenderer) Destroy() {
	r.nf.runID.Add(1)
	r.nf.animating = false
}

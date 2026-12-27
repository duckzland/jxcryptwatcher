package widgets

import (
	"context"
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

const pixelatedFragBody = `
uniform vec2 frame;
uniform vec4 bounds;
uniform float u_scale;
uniform float u_radius;
uniform float u_progress;
uniform float u_prevR;
uniform float u_prevG;
uniform float u_prevB;
uniform float u_prevA;
uniform float u_nextR;
uniform float u_nextG;
uniform float u_nextB;
uniform float u_nextA;

float hash12(vec2 p) {
    vec2 q = mod(p, 64.0) + vec2(13.0, 29.0);
    return fract(sin(dot(q, vec2(12.9898, 78.233))) * 437.5453);
}

// Flutter Curves.fastEaseInToSlowEaseOut (snaps tiles crisply from prevColor to nextColor)
float fastEase(float t) {
    float x = clamp(t, 0.0, 1.0);
    float inv = 1.0 - x;
    return clamp(1.0 - (inv * inv * inv) * sqrt(inv) * (1.0 - 0.65 * x), 0.0, 1.0);
}

void main() {
    vec2 localPx = vec2(gl_FragCoord.x, frame.y - gl_FragCoord.y) - bounds.xy;
    vec2 halfSize = bounds.zw * 0.5;
    float dist = length(max(abs(localPx - halfSize) - halfSize + u_radius, 0.0)) - u_radius;
    float mask = 1.0 - smoothstep(-1.0, 1.0, dist);
    if (mask <= 0.0) discard;

    vec4 prevColor = vec4(u_prevR, u_prevG, u_prevB, u_prevA);
    vec4 nextColor = vec4(u_nextR, u_nextG, u_nextB, u_nextA);

    if (u_progress >= 1.0) {
        gl_FragColor = vec4(nextColor.rgb, nextColor.a * mask);
        return;
    }

	vec2 cell = floor(localPx / (22.0 * max(u_scale, 1.0)));
    float r1 = hash12(cell);
    float r2 = hash12(cell + vec2(17.0, 31.0));

    float startTime = r1 * 0.65;
    float tileT = clamp((u_progress - startTime) / (1.0 - startTime), 0.0, 1.0);
    float eased = fastEase(tileT);
    float variation = (r2 * 2.0 - 1.0) * 0.18 * sin(3.14159265 * eased);
    float mixT = clamp(eased + variation, 0.0, 1.0);

    vec4 col = mix(prevColor, nextColor, mixT);
    gl_FragColor = vec4(col.rgb, col.a * mask);
}
`

const (
	pixelatedFragDesktop = "#version 120\n" + pixelatedFragBody
	pixelatedFragGLES    = "#version 100\nprecision mediump float;\n" + pixelatedFragBody
)

type PixelatedBackground struct {
	widget.BaseWidget

	// mu ONLY protects pure Go state below (never hold mu across any Fyne call!)
	mu        sync.Mutex
	prevColor color.Color
	currColor color.Color
	paused    bool
	destroyed bool
	cancel    context.CancelFunc

	// UI-thread-only fields (accessed strictly inside fyne.Do / renderer callbacks)
	rect      *canvas.Rectangle
	shader    *canvas.Shader
	radius    float32
	duration  time.Duration
	animating bool
}

func NewPixelatedBackground(initial color.Color, radius float32) *PixelatedBackground {
	rect := canvas.NewRectangle(initial)
	rect.CornerRadius = radius

	b := &PixelatedBackground{
		rect:      rect,
		prevColor: initial,
		currColor: initial,
		radius:    radius,
		duration:  600 * time.Millisecond,
	}
	b.ExtendBaseWidget(b)
	JC.UseAnimations().Register(b)
	return b
}

func (b *PixelatedBackground) SetPaused(paused bool) {
	b.mu.Lock()
	if b.paused == paused || b.destroyed || JC.IsShuttingDown() {
		b.mu.Unlock()
		return
	}
	b.paused = paused
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	cur := b.currColor
	b.mu.Unlock()

	if paused {
		b.finishOnUI(cur)
	}
}

func (b *PixelatedBackground) SnapColor(next color.Color) {
	b.mu.Lock()
	if b.destroyed || JC.IsShuttingDown() {
		b.mu.Unlock()
		return
	}
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	b.prevColor = next
	b.currColor = next
	b.mu.Unlock()

	b.finishOnUI(next)
}

func (b *PixelatedBackground) SetColor(next color.Color) {
	b.mu.Lock()
	if b.destroyed || JC.IsShuttingDown() || colorsEqual(b.currColor, next) {
		b.mu.Unlock()
		return
	}
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	prev := b.currColor
	b.prevColor = prev
	b.currColor = next

	if b.paused {
		b.mu.Unlock()
		b.finishOnUI(next)
		return
	}

	ctx, cancel := context.WithCancel(JC.ShutdownCtx)
	b.cancel = cancel
	dur := b.duration
	b.mu.Unlock()

	JC.UseAnimations().Enqueue(nil, func() {
		if JC.IsShuttingDown() || ctx.Err() != nil {
			return
		}

		// Initialize shader on UI thread
		started := false
		fyne.DoAndWait(func() {
			b.mu.Lock()
			dead := b.destroyed || b.paused || ctx.Err() != nil || JC.IsShuttingDown()
			b.mu.Unlock()
			if dead || b.rect == nil || !b.BaseWidget.Visible() {
				return
			}

			if b.shader == nil {
				b.shader = canvas.NewShader("pixelated-bg", []byte(pixelatedFragDesktop), []byte(pixelatedFragGLES))
				b.shader.Uniforms = make(map[string]float32, 11)
			}

			scale := float32(1.0)
			if app := fyne.CurrentApp(); app != nil {
				if s := app.Settings().Scale(); s > 0 {
					scale = s
				}
			}

			pr, pg, pb, pa := colorToFloats(prev)
			nr, ng, nb, na := colorToFloats(next)

			b.shader.Resize(b.rect.Size())
			b.shader.Move(b.rect.Position())
			b.shader.Uniforms["u_scale"] = scale
			b.shader.Uniforms["u_radius"] = b.radius * scale
			b.shader.Uniforms["u_prevR"] = pr
			b.shader.Uniforms["u_prevG"] = pg
			b.shader.Uniforms["u_prevB"] = pb
			b.shader.Uniforms["u_prevA"] = pa
			b.shader.Uniforms["u_nextR"] = nr
			b.shader.Uniforms["u_nextG"] = ng
			b.shader.Uniforms["u_nextB"] = nb
			b.shader.Uniforms["u_nextA"] = na
			b.shader.Uniforms["u_progress"] = 0.0

			b.animating = true
			b.BaseWidget.Refresh()
			started = true
		})

		if !started {
			b.finishOnUI(next)
			return
		}

		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()
		start := time.Now()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if JC.IsShuttingDown() || ctx.Err() != nil {
					return
				}

				t := float32(time.Since(start)) / float32(dur)
				if t >= 1.0 {
					b.finishOnUI(next)
					return
				}

				fyne.DoAndWait(func() {
					b.mu.Lock()
					dead := b.destroyed || ctx.Err() != nil || JC.IsShuttingDown()
					b.mu.Unlock()
					if dead || b.shader == nil {
						return
					}
					b.shader.Uniforms["u_progress"] = t
					b.shader.Refresh()
				})
			}
		}
	})
}

func (b *PixelatedBackground) finishOnUI(col color.Color) {
	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		b.mu.Lock()
		dead := b.destroyed || JC.IsShuttingDown()
		b.mu.Unlock()
		if dead || b.rect == nil {
			return
		}
		b.animating = false
		b.rect.FillColor = col
		b.rect.Refresh()
		b.BaseWidget.Refresh()
	})
}

func (b *PixelatedBackground) Hide() {
	b.mu.Lock()
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	cur := b.currColor
	b.mu.Unlock()

	if !JC.IsShuttingDown() {
		fyne.Do(func() {
			b.mu.Lock()
			dead := b.destroyed || JC.IsShuttingDown()
			b.mu.Unlock()
			if dead {
				return
			}
			b.animating = false
			if b.rect != nil {
				b.rect.FillColor = cur
			}
			b.BaseWidget.Hide()
		})
	}
}

func (b *PixelatedBackground) Destroy() {
	b.mu.Lock()
	if b.destroyed {
		b.mu.Unlock()
		return
	}
	b.destroyed = true
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	b.mu.Unlock()

	JC.UseAnimations().Unregister(b)
}

func (b *PixelatedBackground) CreateRenderer() fyne.WidgetRenderer {
	return &pixelatedBgRenderer{bg: b}
}

// All renderer methods run strictly on Fyne's UI thread — zero locks needed!
type pixelatedBgRenderer struct{ bg *PixelatedBackground }

func (r *pixelatedBgRenderer) Layout(size fyne.Size) {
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
	if r.bg.shader != nil && r.bg.animating {
		r.bg.shader.Refresh()
	}
}

func (r *pixelatedBgRenderer) Objects() []fyne.CanvasObject {
	if r.bg.animating && r.bg.shader != nil && r.bg.rect != nil {
		return []fyne.CanvasObject{r.bg.rect, r.bg.shader}
	}
	if r.bg.rect != nil {
		return []fyne.CanvasObject{r.bg.rect}
	}
	return nil
}

func (r *pixelatedBgRenderer) Destroy() {}

func colorToFloats(c color.Color) (float32, float32, float32, float32) {
	if c == nil {
		return 0, 0, 0, 0
	}
	nrgba := color.NRGBAModel.Convert(c).(color.NRGBA)
	return float32(nrgba.R) / 255, float32(nrgba.G) / 255, float32(nrgba.B) / 255, float32(nrgba.A) / 255
}

func colorsEqual(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == b
	}
	r1, g1, b1, a1 := a.RGBA()
	r2, g2, b2, a2 := b.RGBA()
	return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
}

package widgets

import (
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

const pixelatedFragDesktop = `
#version 120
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
    vec3 p3 = fract(vec3(p.xyx) * 0.1031);
    p3 += dot(p3, p3.yzx + 33.33);
    return fract((p3.x + p3.y) * p3.z);
}

float roundedBoxSDF(vec2 centerPos, vec2 size, float radius) {
    return length(max(abs(centerPos) - size + radius, 0.0)) - radius;
}

void main() {
    vec2 localPx = vec2(gl_FragCoord.x, frame.y - gl_FragCoord.y) - bounds.xy;
    vec2 halfSize = (bounds.zw - bounds.xy) * 0.5;
    float dist = roundedBoxSDF(localPx - halfSize, halfSize, u_radius);
    float mask = 1.0 - smoothstep(-1.0, 1.0, dist);
    if (mask <= 0.0) discard;

    vec4 prevColor = vec4(u_prevR, u_prevG, u_prevB, u_prevA);
    vec4 nextColor = vec4(u_nextR, u_nextG, u_nextB, u_nextA);

    if (u_progress >= 1.0) {
        gl_FragColor = vec4(nextColor.rgb, nextColor.a * mask);
        return;
    }

    float pixelSize = 16.0 * u_scale;
    vec2 cell = floor(localPx / pixelSize);
    float r1 = hash12(cell);
    float r2 = hash12(cell + vec2(17.0, 31.0));

    float startTime = r1 * 0.55;
    float tileProgress = clamp((u_progress - startTime) / (1.0 - startTime), 0.0, 1.0);
    float eased = tileProgress * tileProgress * (3.0 - 2.0 * tileProgress);
    float variation = (r2 * 2.0 - 1.0) * 0.18 * sin(3.14159265 * eased);
    float colorProgress = clamp(eased + variation, 0.0, 1.0);

    vec4 col = mix(prevColor, nextColor, colorProgress);
    gl_FragColor = vec4(col.rgb, col.a * mask);
}
`

const pixelatedFragGLES = `
#version 100
precision mediump float;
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
    vec3 p3 = fract(vec3(p.xyx) * 0.1031);
    p3 += dot(p3, p3.yzx + 33.33);
    return fract((p3.x + p3.y) * p3.z);
}

float roundedBoxSDF(vec2 centerPos, vec2 size, float radius) {
    return length(max(abs(centerPos) - size + radius, 0.0)) - radius;
}

void main() {
    vec2 localPx = vec2(gl_FragCoord.x, frame.y - gl_FragCoord.y) - bounds.xy;
    vec2 halfSize = (bounds.zw - bounds.xy) * 0.5;
    float dist = roundedBoxSDF(localPx - halfSize, halfSize, u_radius);
    float mask = 1.0 - smoothstep(-1.0, 1.0, dist);
    if (mask <= 0.0) discard;

    vec4 prevColor = vec4(u_prevR, u_prevG, u_prevB, u_prevA);
    vec4 nextColor = vec4(u_nextR, u_nextG, u_nextB, u_nextA);

    if (u_progress >= 1.0) {
        gl_FragColor = vec4(nextColor.rgb, nextColor.a * mask);
        return;
    }

    float pixelSize = 16.0 * u_scale;
    vec2 cell = floor(localPx / pixelSize);
    float r1 = hash12(cell);
    float r2 = hash12(cell + vec2(17.0, 31.0));

    float startTime = r1 * 0.55;
    float tileProgress = clamp((u_progress - startTime) / (1.0 - startTime), 0.0, 1.0);
    float eased = tileProgress * tileProgress * (3.0 - 2.0 * tileProgress);
    float variation = (r2 * 2.0 - 1.0) * 0.18 * sin(3.14159265 * eased);
    float colorProgress = clamp(eased + variation, 0.0, 1.0);

    vec4 col = mix(prevColor, nextColor, colorProgress);
    gl_FragColor = vec4(col.rgb, col.a * mask);
}
`

type PixelatedBackground struct {
	widget.BaseWidget
	mu           sync.Mutex
	refreshMu    sync.Mutex
	rect         *canvas.Rectangle
	shader       *canvas.Shader
	prevColor    color.Color
	currentColor color.Color
	radius       float32
	duration     time.Duration
	progress     float32
	paused       bool
	destroyed    bool
	hasSlot      bool
	anim         *fyne.Animation
}

func NewPixelatedBackground(initial color.Color, radius float32) *PixelatedBackground {
	rect := canvas.NewRectangle(initial)
	rect.CornerRadius = radius

	b := &PixelatedBackground{
		rect:         rect,
		prevColor:    initial,
		currentColor: initial,
		radius:       radius,
		duration:     1100 * time.Millisecond,
		progress:     1.0,
	}

	b.ExtendBaseWidget(b)
	JC.UseAnimations().Register(b)
	return b
}

func (b *PixelatedBackground) safeRefresh() {
	if JC.IsShuttingDown() {
		return
	}
	b.refreshMu.Lock()
	defer b.refreshMu.Unlock()

	b.mu.Lock()
	destroyed := b.destroyed
	b.mu.Unlock()
	if destroyed {
		return
	}
	b.BaseWidget.Refresh()
}

func (b *PixelatedBackground) SetPaused(paused bool) {
	b.mu.Lock()
	if b.paused == paused || b.destroyed || JC.IsShuttingDown() {
		b.mu.Unlock()
		return
	}
	b.paused = paused

	if paused {
		b.stopLocked()
		b.releaseShaderLocked()
		rect := b.rect
		cur := b.currentColor
		if rect != nil {
			rect.FillColor = cur
		}
		b.mu.Unlock()

		if rect != nil && !JC.IsShuttingDown() {
			fyne.Do(func() {
				if JC.IsShuttingDown() {
					return
				}
				b.refreshMu.Lock()
				defer b.refreshMu.Unlock()

				b.mu.Lock()
				if b.destroyed || b.rect != rect {
					b.mu.Unlock()
					return
				}
				rect.FillColor = cur
				b.mu.Unlock()
				rect.Refresh()
			})
		}
		return
	}

	shouldRestart := b.progress < 1.0 && b.BaseWidget.Visible()
	if b.rect != nil {
		b.rect.FillColor = b.currentColor
	}
	b.mu.Unlock()

	if shouldRestart {
		b.startAnim()
	} else {
		b.safeRefresh()
	}
}

func (b *PixelatedBackground) SnapColor(next color.Color) {
	b.mu.Lock()
	b.stopLocked()
	b.releaseShaderLocked()
	b.prevColor = next
	b.currentColor = next
	b.progress = 1.0
	rect := b.rect
	if rect != nil {
		rect.FillColor = next
	}
	b.mu.Unlock()

	if rect != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			b.refreshMu.Lock()
			defer b.refreshMu.Unlock()

			b.mu.Lock()
			if b.destroyed || b.rect != rect {
				b.mu.Unlock()
				return
			}
			rect.FillColor = next
			b.mu.Unlock()
			rect.Refresh()
		})
	}
}

func (b *PixelatedBackground) SetColor(next color.Color) {
	b.mu.Lock()
	if b.destroyed || JC.IsShuttingDown() || colorsEqual(b.currentColor, next) {
		b.mu.Unlock()
		return
	}
	b.stopLocked()
	b.prevColor = b.currentColor
	b.currentColor = next
	b.progress = 0.0

	if !b.BaseWidget.Visible() || b.paused {
		b.mu.Unlock()
		b.SnapColor(next)
		return
	}
	b.mu.Unlock()

	b.startAnim()
}

func (b *PixelatedBackground) startAnim() {
	b.mu.Lock()
	b.stopLocked()

	if b.destroyed || b.rect == nil || JC.IsShuttingDown() {
		b.mu.Unlock()
		return
	}

	if !JC.UseAnimations().TryAcquireSlot() {
		next := b.currentColor
		b.mu.Unlock()
		b.SnapColor(next)
		return
	}
	b.hasSlot = true

	if b.shader == nil {
		b.shader = canvas.NewShader("pixelated-bg", []byte(pixelatedFragDesktop), []byte(pixelatedFragGLES))
		b.shader.Uniforms = make(map[string]float32, 12)
	}

	size := b.rect.Size()
	pos := b.rect.Position()
	b.shader.Resize(size)
	b.shader.Move(pos)

	b.updateScaleLocked()
	pr, pg, pb, pa := colorToFloats(b.prevColor)
	nr, ng, nb, na := colorToFloats(b.currentColor)
	b.setPrevColorUniformsLocked(pr, pg, pb, pa)
	b.setNextColorUniformsLocked(nr, ng, nb, na)
	b.shader.Uniforms["u_progress"] = 0.0

	dur := b.duration
	shader := b.shader

	anim := fyne.NewAnimation(dur, func(t float32) {
		if JC.IsShuttingDown() {
			b.mu.Lock()
			b.stopLocked()
			b.releaseShaderLocked()
			b.mu.Unlock()
			return
		}

		b.mu.Lock()
		if b.destroyed || b.shader == nil {
			b.stopLocked()
			b.releaseShaderLocked()
			b.mu.Unlock()
			return
		}
		b.progress = t

		if t >= 1.0 {
			b.stopLocked()
			b.releaseShaderLocked()
			next := b.currentColor
			r := b.rect
			b.mu.Unlock()

			if r != nil && !JC.IsShuttingDown() {
				b.refreshMu.Lock()
				b.mu.Lock()
				valid := !b.destroyed && b.rect == r
				if valid {
					r.FillColor = next
				}
				b.mu.Unlock()
				if valid {
					r.Refresh()
				}
				b.refreshMu.Unlock()
			}
			b.safeRefresh()
			return
		}

		b.shader.Uniforms["u_progress"] = t
		s := b.shader
		b.mu.Unlock()

		b.refreshMu.Lock()
		s.Refresh()
		b.refreshMu.Unlock()
	})
	anim.Curve = fyne.AnimationEaseInOut
	b.anim = anim
	b.mu.Unlock()

	if shader != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			b.safeRefresh()
			b.mu.Lock()
			a := b.anim
			destroyed := b.destroyed
			b.mu.Unlock()
			if a != nil && !destroyed {
				a.Start()
			}
		})
	}
}

func (b *PixelatedBackground) stopLocked() {
	if b.anim != nil {
		if !JC.IsShuttingDown() {
			b.anim.Stop()
		}
		b.anim = nil
	}
	if b.hasSlot {
		JC.UseAnimations().ReleaseSlot()
		b.hasSlot = false
	}
}

func (b *PixelatedBackground) releaseShaderLocked() {
	if b.shader != nil {
		b.shader.Uniforms = nil
		b.shader = nil
	}
}

func (b *PixelatedBackground) updateScale() {
	b.mu.Lock()
	b.updateScaleLocked()
	b.mu.Unlock()
}

func (b *PixelatedBackground) updateScaleLocked() {
	if b.shader == nil || b.rect == nil || JC.IsShuttingDown() {
		return
	}
	if app := fyne.CurrentApp(); app != nil && app.Driver() != nil {
		if c := app.Driver().CanvasForObject(b.rect); c != nil {
			scale := c.Scale()
			b.shader.Uniforms["u_scale"] = scale
			b.shader.Uniforms["u_radius"] = b.radius * scale
		}
	}
}

func (b *PixelatedBackground) setPrevColorUniformsLocked(r, g, bl, a float32) {
	b.shader.Uniforms["u_prevR"] = r
	b.shader.Uniforms["u_prevG"] = g
	b.shader.Uniforms["u_prevB"] = bl
	b.shader.Uniforms["u_prevA"] = a
}

func (b *PixelatedBackground) setNextColorUniformsLocked(r, g, bl, a float32) {
	b.shader.Uniforms["u_nextR"] = r
	b.shader.Uniforms["u_nextG"] = g
	b.shader.Uniforms["u_nextB"] = bl
	b.shader.Uniforms["u_nextA"] = a
}

func (b *PixelatedBackground) CreateRenderer() fyne.WidgetRenderer {
	b.mu.Lock()
	if b.rect != nil {
		b.rect.FillColor = b.currentColor
		b.rect.CornerRadius = b.radius
	}
	b.mu.Unlock()
	return &pixelatedBgRenderer{bg: b}
}

func (b *PixelatedBackground) Hide() {
	b.mu.Lock()
	b.stopLocked()
	b.releaseShaderLocked()
	rect := b.rect
	cur := b.currentColor
	if rect != nil {
		rect.FillColor = cur
	}
	b.mu.Unlock()

	if rect != nil && !JC.IsShuttingDown() {
		fyne.Do(func() {
			if JC.IsShuttingDown() {
				return
			}
			b.refreshMu.Lock()
			defer b.refreshMu.Unlock()

			b.mu.Lock()
			if b.destroyed || b.rect != rect {
				b.mu.Unlock()
				return
			}
			rect.FillColor = cur
			b.mu.Unlock()
		})
	}
	if !JC.IsShuttingDown() {
		b.BaseWidget.Hide()
	}
}

func (b *PixelatedBackground) Destroy() {
	b.refreshMu.Lock()
	b.mu.Lock()
	if b.destroyed {
		b.mu.Unlock()
		b.refreshMu.Unlock()
		return
	}
	b.destroyed = true
	b.stopLocked()
	b.releaseShaderLocked()
	b.rect = nil
	b.mu.Unlock()
	b.refreshMu.Unlock()

	JC.UseAnimations().Unregister(b)
	// JC.Logln("PixelatedBackground destroyed cleanly")
}

type pixelatedBgRenderer struct{ bg *PixelatedBackground }

func (r *pixelatedBgRenderer) Layout(size fyne.Size) {
	r.bg.updateScale()
	r.bg.mu.Lock()
	rect := r.bg.rect
	s := r.bg.shader
	r.bg.mu.Unlock()

	if rect != nil {
		rect.Resize(size)
	}
	if s != nil {
		s.Resize(size)
	}
}

func (r *pixelatedBgRenderer) MinSize() fyne.Size {
	r.bg.mu.Lock()
	rect := r.bg.rect
	r.bg.mu.Unlock()
	if rect == nil {
		return fyne.Size{}
	}
	return rect.MinSize()
}

func (r *pixelatedBgRenderer) Refresh() {
	if JC.IsShuttingDown() {
		return
	}
	r.bg.updateScale()
	r.bg.mu.Lock()
	rect := r.bg.rect
	s := r.bg.shader
	r.bg.mu.Unlock()

	if rect != nil {
		rect.Refresh()
	}
	if s != nil {
		s.Refresh()
	}
}

func (r *pixelatedBgRenderer) Objects() []fyne.CanvasObject {
	r.bg.mu.Lock()
	rect := r.bg.rect
	s := r.bg.shader
	r.bg.mu.Unlock()

	if s != nil {
		if rect != nil {
			return []fyne.CanvasObject{rect, s}
		}
		return []fyne.CanvasObject{s}
	}
	if rect != nil {
		return []fyne.CanvasObject{rect}
	}
	return nil
}

func (r *pixelatedBgRenderer) Destroy() {
	r.bg.mu.Lock()
	r.bg.stopLocked()
	r.bg.releaseShaderLocked()
	if r.bg.rect != nil {
		r.bg.rect.FillColor = r.bg.currentColor
	}
	r.bg.mu.Unlock()
}

func colorToFloats(c color.Color) (float32, float32, float32, float32) {
	if c == nil {
		return 0, 0, 0, 0
	}
	r, g, b, a := c.RGBA()
	return float32(r) / 65535, float32(g) / 65535, float32(b) / 65535, float32(a) / 65535
}

func colorsEqual(a, b color.Color) bool {
	if a == nil || b == nil {
		return a == b
	}
	r1, g1, b1, a1 := a.RGBA()
	r2, g2, b2, a2 := b.RGBA()
	return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
}

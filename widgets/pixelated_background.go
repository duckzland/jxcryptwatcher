package widgets

import (
	"image/color"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	JX "jxwatcher/animations"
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
	shader       *canvas.Shader
	prevColor    color.Color
	currentColor color.Color
	radius       float32
	duration     time.Duration
	progress     float32
	paused       bool
	hasSlot      bool
	anim         *fyne.Animation
}

func NewPixelatedBackground(initial color.Color, radius float32) *PixelatedBackground {
	b := &PixelatedBackground{
		prevColor:    initial,
		currentColor: initial,
		radius:       radius,
		duration:     1100 * time.Millisecond,
		progress:     1.0,
	}
	b.shader = canvas.NewShader("pixelated-bg", []byte(pixelatedFragDesktop), []byte(pixelatedFragGLES))
	b.shader.Uniforms = make(map[string]float32)

	r, g, bl, a := colorToFloats(initial)
	b.setPrevColorUniforms(r, g, bl, a)
	b.setNextColorUniforms(r, g, bl, a)
	b.shader.Uniforms["u_progress"] = 1.0
	b.shader.Uniforms["u_scale"] = 1.0
	b.shader.Uniforms["u_radius"] = radius

	b.ExtendBaseWidget(b)
	JX.RegisterAnim(b)
	return b
}

func (b *PixelatedBackground) SetPaused(paused bool) {
	b.mu.Lock()
	if b.paused == paused {
		b.mu.Unlock()
		return
	}
	b.paused = paused

	if paused {
		b.stopLocked()
		b.mu.Unlock()
		return
	}

	shouldRestart := b.progress < 1.0 && b.BaseWidget.Visible()
	b.mu.Unlock()

	if shouldRestart {
		b.startAnim()
	}
}

func (b *PixelatedBackground) SnapColor(next color.Color) {
	b.mu.Lock()
	b.stopLocked()
	b.prevColor = next
	b.currentColor = next
	b.progress = 1.0
	b.mu.Unlock()

	b.updateScale()

	r, g, bl, a := colorToFloats(next)
	b.setPrevColorUniforms(r, g, bl, a)
	b.setNextColorUniforms(r, g, bl, a)
	b.shader.Uniforms["u_progress"] = 1.0
	b.shader.Refresh()
}

func (b *PixelatedBackground) SetColor(next color.Color) {
	b.mu.Lock()
	if colorsEqual(b.currentColor, next) {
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

	if !JX.TryAcquireAnimSlot() {
		next := b.currentColor
		b.mu.Unlock()
		b.SnapColor(next)
		return
	}
	b.hasSlot = true

	prev := b.prevColor
	next := b.currentColor
	dur := b.duration
	b.mu.Unlock()

	b.updateScale()

	pr, pg, pb, pa := colorToFloats(prev)
	nr, ng, nb, na := colorToFloats(next)
	b.setPrevColorUniforms(pr, pg, pb, pa)
	b.setNextColorUniforms(nr, ng, nb, na)
	b.shader.Uniforms["u_progress"] = 0.0

	b.anim = fyne.NewAnimation(dur, func(t float32) {
		b.mu.Lock()
		b.progress = t
		if t >= 1.0 && b.hasSlot {
			JX.ReleaseAnimSlot()
			b.hasSlot = false
		}
		b.mu.Unlock()

		b.shader.Uniforms["u_progress"] = t
		b.shader.Refresh()
	})
	b.anim.Curve = fyne.AnimationEaseInOut
	b.anim.Start()
}

func (b *PixelatedBackground) stopLocked() {
	if b.anim != nil {
		b.anim.Stop()
		b.anim = nil
	}
	if b.hasSlot {
		JX.ReleaseAnimSlot()
		b.hasSlot = false
	}
}

func (b *PixelatedBackground) updateScale() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(b.shader); c != nil {
		scale := c.Scale()
		b.shader.Uniforms["u_scale"] = scale
		b.shader.Uniforms["u_radius"] = b.radius * scale
	}
}

func (b *PixelatedBackground) setPrevColorUniforms(r, g, bl, a float32) {
	b.shader.Uniforms["u_prevR"] = r
	b.shader.Uniforms["u_prevG"] = g
	b.shader.Uniforms["u_prevB"] = bl
	b.shader.Uniforms["u_prevA"] = a
}

func (b *PixelatedBackground) setNextColorUniforms(r, g, bl, a float32) {
	b.shader.Uniforms["u_nextR"] = r
	b.shader.Uniforms["u_nextG"] = g
	b.shader.Uniforms["u_nextB"] = bl
	b.shader.Uniforms["u_nextA"] = a
}

func (b *PixelatedBackground) CreateRenderer() fyne.WidgetRenderer {
	return &pixelatedBgRenderer{bg: b}
}

func (b *PixelatedBackground) Hide() {
	b.mu.Lock()
	b.stopLocked()
	b.mu.Unlock()
	b.BaseWidget.Hide()
}

func (b *PixelatedBackground) Destroy() {
	b.Hide()
	JX.UnregisterAnim(b)
}

type pixelatedBgRenderer struct{ bg *PixelatedBackground }

func (r *pixelatedBgRenderer) Layout(size fyne.Size) {
	r.bg.updateScale()
	r.bg.shader.Resize(size)
}
func (r *pixelatedBgRenderer) MinSize() fyne.Size { return r.bg.shader.MinSize() }
func (r *pixelatedBgRenderer) Refresh()           { r.bg.updateScale(); r.bg.shader.Refresh() }
func (r *pixelatedBgRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg.shader}
}
func (r *pixelatedBgRenderer) Destroy() {
	r.bg.Destroy()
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

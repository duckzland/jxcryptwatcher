package widgets

import (
	"image/color"
	"sync"
	"sync/atomic"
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

const float MIN_COLS = 4.0;
const float MAX_COLS = 18.0;
const float GLOW = 0.85;
const vec4 CELL_COLOR = vec4(1.0, 0.95, 0.7, 1.0);

float hash21(vec2 p) {
    p = mod(p, 64.0);
    vec3 p3 = fract(vec3(p.xyx) * vec3(0.1031, 0.1030, 0.0973));
    p3 += dot(p3, p3.yzx + 33.33);
    return fract((p3.x + p3.y) * p3.z);
}

void main() {
    vec2 panelSize = max(bounds.zw - bounds.xy, vec2(1.0));
    vec2 localPx = vec2(gl_FragCoord.x, frame.y - gl_FragCoord.y) - bounds.xy;

    float autoScale = max(u_scale, 1.0);
    float radiusPx = u_radius;

    vec2 halfSize = panelSize * 0.5;
    float dist = length(max(abs(localPx - halfSize) - halfSize + radiusPx, 0.0)) - radiusPx;
    float mask = 1.0 - smoothstep(-1.0, 1.0, dist);
    if (mask <= 0.0) discard;

    vec4 prevColor = vec4(u_prevR, u_prevG, u_prevB, u_prevA);
    vec4 nextColor = vec4(u_nextR, u_nextG, u_nextB, u_nextA);

    if (u_progress >= 1.0 || panelSize.x <= 1.0 || panelSize.y <= 1.0) {
        gl_FragColor = vec4(nextColor.rgb, nextColor.a * mask);
        return;
    }

    vec2 uv = clamp(localPx / panelSize, 0.0, 1.0);
    float progress = u_progress;

    float cols = clamp(floor(panelSize.x / (24.0 * autoScale) + 0.5), MIN_COLS, MAX_COLS);
    float cellSize = panelSize.x / cols;
    float rows = max(floor(panelSize.y / cellSize + 0.5), 2.0);

    vec2 cellSizePx = panelSize / vec2(cols, rows);
    vec2 cell = vec2(
        min(floor(uv.x * cols), cols - 1.0),
        min(floor(uv.y * rows), rows - 1.0)
    );
    vec2 f = fract(uv * vec2(cols, rows));

    // Bounded, trig-free hash spread evenly across [0.05, 0.85]
    float born = 0.05 + hash21(cell + vec2(7.0, 13.0)) * 0.80;
    float flashDur = 0.10;

    float live = step(born, progress) * (1.0 - step(born + flashDur, progress));
    float env = smoothstep(0.0, 0.04, progress) * (1.0 - smoothstep(0.94, 1.0, progress));

    vec4 col = born <= progress ? nextColor : prevColor;

    float age = clamp((progress - born) / 0.25, 0.0, 1.0);
    col.rgb *= 1.0 + 0.35 * (1.0 - age) * step(born, progress) * env;

    float borderPx = max(min(cellSizePx.x, cellSizePx.y) * 0.04, 1.0);
    vec2 e = min(f, 1.0 - f) * cellSizePx;
    float edge = clamp(borderPx - min(e.x, e.y), 0.0, 1.0);
    col.rgb *= 1.0 - 0.25 * env * edge;

    vec2 inner = abs(f - 0.5) * cellSizePx;
    float minSide = min(cellSizePx.x, cellSizePx.y);
    float sq = clamp(0.5 * minSide * 0.86 - max(inner.x, inner.y), 0.0, 1.0);
    col.rgb = mix(col.rgb, mix(CELL_COLOR.rgb, col.rgb * 1.8, 0.25), GLOW * live * sq * env);

    gl_FragColor = vec4(col.rgb, col.a * mask);
}
`

var (
	pixelatedFragDesktopBytes = []byte("#version 120\n" + pixelatedFragBody)
	// pixelatedFragGLESBytes    = []byte("#version 100\nprecision mediump float;\n" + pixelatedFragBody)
	pixelatedFragGLESBytes = []byte("#version 100\n#ifdef GL_FRAGMENT_PRECISION_HIGH\nprecision highp float;\n#else\nprecision mediump float;\n#endif\n" + pixelatedFragBody)

	pixelShaderPool = sync.Pool{
		New: func() any {
			return newPixelShader()
		},
	}
)

func newPixelShader() *canvas.Shader {
	sh := canvas.NewShader("pixelated-bg", pixelatedFragDesktopBytes, pixelatedFragGLESBytes)
	sh.Uniforms = make(map[string]float32, 11)
	return sh
}

type PixelatedBackground struct {
	widget.BaseWidget
	currColor color.Color
	paused    bool
	animating bool
	destroyed bool
	rect      *canvas.Rectangle
	shader    *canvas.Shader
	radius    float32
	duration  time.Duration
	runID     atomic.Uint64
}

func NewPixelatedBackground(initial color.Color, radius float32) *PixelatedBackground {
	rect := canvas.NewRectangle(initial)
	rect.CornerRadius = radius

	b := &PixelatedBackground{
		rect:      rect,
		currColor: initial,
		radius:    radius,
		duration:  600 * time.Millisecond,
	}
	b.ExtendBaseWidget(b)
	JC.UseAnimations().Register(b)

	return b
}

func (b *PixelatedBackground) acquireShaderUI() *canvas.Shader {
	if b.shader != nil {
		return b.shader
	}
	if JC.IsMobile {
		return newPixelShader()
	}
	return pixelShaderPool.Get().(*canvas.Shader)
}

func (b *PixelatedBackground) detachShaderUI() {
	if b.shader == nil {
		return
	}
	sh := b.shader
	b.shader = nil
	if !JC.IsMobile && !b.destroyed && !b.paused {
		pixelShaderPool.Put(sh)
	}
}

func (b *PixelatedBackground) paintSolidUI(col color.Color) {
	b.animating = false
	b.detachShaderUI()
	if b.destroyed || b.rect == nil {
		return
	}
	b.rect.FillColor = col
	b.rect.CornerRadius = b.radius
	b.rect.Show()
	b.rect.Refresh()
	b.BaseWidget.Refresh()
}

func (b *PixelatedBackground) SetPaused(paused bool) {
	b.runID.Add(1)
	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		if b.destroyed {
			return
		}

		b.paused = paused
		b.paintSolidUI(b.currColor)
	})
}

func (b *PixelatedBackground) SnapColor(next color.Color) {
	id := b.runID.Add(1)
	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		if b.destroyed || b.runID.Load() != id {
			return
		}
		b.currColor = next
		b.paintSolidUI(next)
	})
}

func (b *PixelatedBackground) SetColor(next color.Color) {
	id := b.runID.Add(1)
	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		if b.destroyed || b.runID.Load() != id || colorsEqual(b.currColor, next) {
			return
		}

		prev := b.currColor
		wasAnimating := b.animating
		b.currColor = next

		if wasAnimating || b.paused || !b.BaseWidget.Visible() || b.rect == nil || JC.IsShuttingDown() {
			b.paintSolidUI(next)
			return
		}

		sh := b.acquireShaderUI()

		scale := float32(1.0)
		if app := fyne.CurrentApp(); app != nil {
			if s := app.Settings().Scale(); s > 0 {
				scale = s
			}
		}

		pr, pg, pb, pa := colorToFloats(prev)
		nr, ng, nb, na := colorToFloats(next)

		sh.Resize(b.rect.Size())
		sh.Move(b.rect.Position())
		u := sh.Uniforms
		u["u_scale"] = scale
		u["u_radius"] = b.radius * scale
		u["u_prevR"] = pr
		u["u_prevG"] = pg
		u["u_prevB"] = pb
		u["u_prevA"] = pa
		u["u_nextR"] = nr
		u["u_nextG"] = ng
		u["u_nextB"] = nb
		u["u_nextA"] = na
		u["u_progress"] = 0.0
		u["u_scale"] = scale
		u["u_radius"] = b.radius * scale
		u["u_width"] = b.rect.Size().Width * scale
		u["u_height"] = b.rect.Size().Height * scale

		b.shader = sh
		b.animating = true
		dur := b.duration
		b.BaseWidget.Refresh()

		JC.UseAnimations().Enqueue(nil, func() {
			ticker := time.NewTicker(16 * time.Millisecond)
			defer ticker.Stop()

			var start time.Time
			started := false

			for range ticker.C {
				if JC.IsShuttingDown() || b.runID.Load() != id {
					return
				}

				if !started {
					start = time.Now()
					started = true
				}

				t := float32(time.Since(start)) / float32(dur)
				if t >= 0.99 {
					fyne.Do(func() {
						if !JC.IsShuttingDown() && b.runID.Load() == id {
							b.paintSolidUI(next)
						}
					})
					return
				}

				fyne.Do(func() {
					if JC.IsShuttingDown() || b.destroyed || b.paused || !b.animating || b.runID.Load() != id || b.shader == nil {
						return
					}
					b.shader.Uniforms["u_progress"] = t
					b.shader.Refresh()
					b.BaseWidget.Refresh()
				})
			}
		})

	})
}

func (b *PixelatedBackground) Hide() {
	id := b.runID.Add(1)
	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		if b.destroyed || b.runID.Load() != id {
			return
		}
		b.paintSolidUI(b.currColor)
		b.BaseWidget.Hide()
	})
}

func (b *PixelatedBackground) Destroy() {
	b.runID.Add(1)
	JC.UseAnimations().Unregister(b)

	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {

		if b.destroyed {
			return
		}
		b.destroyed = true
		b.animating = false
		b.detachShaderUI()
		b.rect = nil
	})
}

func (b *PixelatedBackground) CreateRenderer() fyne.WidgetRenderer {
	return &pixelatedBgRenderer{bg: b}
}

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
			r.bg.shader.Uniforms["u_width"] = size.Width * scale
			r.bg.shader.Uniforms["u_height"] = size.Height * scale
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

func (r *pixelatedBgRenderer) Destroy() {
	r.bg.runID.Add(1)
	r.bg.animating = false
	r.bg.detachShaderUI()
}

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

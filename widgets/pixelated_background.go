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

const float GLOW = 0.35;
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

    vec4 nextColor = vec4(u_nextR, u_nextG, u_nextB, u_nextA);

    if (u_progress >= 1.0 || panelSize.x <= 1.0 || panelSize.y <= 1.0) {
        gl_FragColor = vec4(nextColor.rgb, nextColor.a * mask);
        return;
    }

    vec4 prevColor = vec4(u_prevR, u_prevG, u_prevB, u_prevA);
    vec2 logicalSize = panelSize / autoScale;
    vec2 uv = clamp(localPx / panelSize, 0.0, 1.0);
    float progress = u_progress;

    float baseCell = 24.0;
    float minCols = 8.0;
    float maxCols = 24.0;

    if (logicalSize.x < 140.0) {
        baseCell = 10.0;
        minCols = 5.0;
        maxCols = 16.0;
    } else if (logicalSize.x < 360.0) {
        baseCell = 15.0;
        minCols = 6.0;
        maxCols = 24.0;
    }

    float maxCellByHeight = max(panelSize.y / 3.0, 6.0 * autoScale);
    float targetCellPx = min(baseCell * autoScale, maxCellByHeight);

    float cols = clamp(floor(panelSize.x / targetCellPx + 0.5), minCols, maxCols);
    float cellSize = panelSize.x / cols;
    float rows = max(floor(panelSize.y / cellSize + 0.5), 2.0);

    vec2 cellSizePx = panelSize / vec2(cols, rows);
    vec2 cell = vec2(
        min(floor(uv.x * cols), cols - 1.0),
        min(floor(uv.y * rows), rows - 1.0)
    );
    vec2 f = fract(uv * vec2(cols, rows));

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
	pixelatedFragGLESBytes    = []byte("#version 100\n#ifdef GL_FRAGMENT_PRECISION_HIGH\nprecision highp float;\n#else\nprecision mediump float;\n#endif\n" + pixelatedFragBody)

	pixelShaderPool = sync.Pool{
		New: func() any {
			sh := canvas.NewShader("pixelated-bg", pixelatedFragDesktopBytes, pixelatedFragGLESBytes)
			sh.Uniforms = make(map[string]float32, 11)
			return sh
		},
	}
)

type PixelatedBackground struct {
	widget.BaseWidget
	currColor color.Color
	paused    bool
	animating bool
	destroyed atomic.Bool
	rect      *canvas.Rectangle
	shader    *canvas.Shader
	size      fyne.Size
	radius    float32
	duration  time.Duration
	runID     atomic.Uint64
}

func NewPixelatedBackground(initial color.Color, radius float32) *PixelatedBackground {
	b := &PixelatedBackground{
		currColor: initial,
		radius:    radius,
		duration:  600 * time.Millisecond,
	}
	if JC.IsMobile {
		rect := canvas.NewRectangle(initial)
		rect.CornerRadius = radius
		b.rect = rect
	} else {
		b.shader = b.acquireShaderUI()
		b.syncShaderSolidUI(initial)
	}
	b.ExtendBaseWidget(b)
	JC.UseAnimations().Register(b)

	return b
}

func (b *PixelatedBackground) newShader() *canvas.Shader {
	sh := canvas.NewShader("pixelated-bg", pixelatedFragDesktopBytes, pixelatedFragGLESBytes)
	sh.Uniforms = make(map[string]float32, 11)
	return sh
}

func (b *PixelatedBackground) acquireShaderUI() *canvas.Shader {
	if b.shader != nil {
		return b.shader
	}
	if JC.IsMobile {
		return b.newShader()
	}
	return pixelShaderPool.Get().(*canvas.Shader)
}

func (b *PixelatedBackground) detachShaderUI() {
	if b.shader == nil {
		return
	}
	sh := b.shader
	b.shader = nil
	if !JC.IsMobile && !b.destroyed.Load() && !b.paused {
		pixelShaderPool.Put(sh)
	}
}

func (b *PixelatedBackground) syncShaderSolidUI(col color.Color) {
	if b.shader == nil {
		return
	}
	scale := float32(1.0)
	if app := fyne.CurrentApp(); app != nil {
		if s := app.Settings().Scale(); s > 0 {
			scale = s
		}
	}
	nr, ng, nb, na := b.colorToFloats(col)
	b.shader.Resize(b.size)
	u := b.shader.Uniforms
	u["u_scale"] = scale
	u["u_radius"] = b.radius * scale
	u["u_prevR"] = nr
	u["u_prevG"] = ng
	u["u_prevB"] = nb
	u["u_prevA"] = na
	u["u_nextR"] = nr
	u["u_nextG"] = ng
	u["u_nextB"] = nb
	u["u_nextA"] = na
	u["u_progress"] = 1.0
}

func (b *PixelatedBackground) paintSolidUI(col color.Color) {
	b.animating = false
	if !JC.IsMobile {
		if b.destroyed.Load() {
			return
		}
		if b.shader == nil {
			b.shader = b.acquireShaderUI()
		}
		b.syncShaderSolidUI(col)
		b.shader.Refresh()
		b.BaseWidget.Refresh()
		return
	}

	b.detachShaderUI()
	if b.destroyed.Load() || b.rect == nil {
		return
	}
	b.rect.FillColor = col
	b.rect.CornerRadius = b.radius
	b.rect.Show()
	b.rect.Refresh()
	b.BaseWidget.Refresh()
}

func (b *PixelatedBackground) colorToFloats(c color.Color) (float32, float32, float32, float32) {
	if c == nil {
		return 0, 0, 0, 0
	}
	switch v := c.(type) {
	case color.NRGBA:
		return float32(v.R) / 255, float32(v.G) / 255, float32(v.B) / 255, float32(v.A) / 255
	case color.RGBA:
		if v.A == 255 {
			return float32(v.R) / 255, float32(v.G) / 255, float32(v.B) / 255, 1
		}
	}
	r, g, b1, a := c.RGBA()
	if a == 0 {
		return 0, 0, 0, 0
	}
	fa := float32(a) / 65535
	return (float32(r) / 65535) / fa, (float32(g) / 65535) / fa, (float32(b1) / 65535) / fa, fa
}

func (b *PixelatedBackground) colorsEqual(a, c color.Color) bool {
	if a == nil || c == nil {
		return a == c
	}
	r1, g1, b1, a1 := a.RGBA()
	r2, g2, b2, a2 := c.RGBA()
	return r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2
}

func (b *PixelatedBackground) SetPaused(paused bool) {
	b.runID.Add(1)
	if b.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if b.destroyed.Load() {
			return
		}
		b.paused = paused
		b.paintSolidUI(b.currColor)
	})
}

func (b *PixelatedBackground) SnapColor(next color.Color) {
	id := b.runID.Add(1)
	if b.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if b.destroyed.Load() || b.runID.Load() != id {
			return
		}
		b.currColor = next
		b.paintSolidUI(next)
	})
}

func (b *PixelatedBackground) SetColor(next color.Color) {
	id := b.runID.Add(1)
	if b.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if b.destroyed.Load() || b.runID.Load() != id || b.colorsEqual(b.currColor, next) {
			return
		}

		prev := b.currColor
		wasAnimating := b.animating
		b.currColor = next

		if wasAnimating || b.paused || !b.BaseWidget.Visible() || (JC.IsMobile && b.rect == nil) {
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

		pr, pg, pb, pa := b.colorToFloats(prev)
		nr, ng, nb, na := b.colorToFloats(next)

		if b.rect != nil {
			sh.Resize(b.rect.Size())
			sh.Move(b.rect.Position())
		} else {
			sh.Resize(b.size)
		}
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
				if b.destroyed.Load() || b.runID.Load() != id {
					return
				}

				if !started {
					start = time.Now()
					started = true
				}

				t := float32(time.Since(start)) / float32(dur)
				if t >= 0.99 {
					fyne.Do(func() {
						if !b.destroyed.Load() && b.runID.Load() == id {
							b.paintSolidUI(next)
						}
					})
					return
				}

				fyne.Do(func() {
					if b.destroyed.Load() || b.paused || !b.animating || b.runID.Load() != id || b.shader == nil {
						return
					}
					b.shader.Uniforms["u_progress"] = t
					b.BaseWidget.Refresh()
				})
			}
		})
	})
}

func (b *PixelatedBackground) Hide() {
	id := b.runID.Add(1)
	if b.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if b.destroyed.Load() || b.runID.Load() != id {
			return
		}
		b.paintSolidUI(b.currColor)
		b.BaseWidget.Hide()
	})
}

func (b *PixelatedBackground) Destroy() {
	if !b.destroyed.CompareAndSwap(false, true) {
		return
	}
	b.runID.Add(1)
	JC.UseAnimations().Unregister(b)

	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		b.animating = false
		b.detachShaderUI()
		b.rect = nil
	})
}

func (b *PixelatedBackground) CreateRenderer() fyne.WidgetRenderer {
	return &pixelatedBgRenderer{bg: b}
}

package widgets

import (
	"context"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	JC "jxwatcher/core"
)

type FlowTarget interface {
	fyne.CanvasObject
	SetText(t string)
	GetText() string
	SetTextSize(size float32)
	SetColor(col color.Color)
	SetAlpha(a uint8)
}

type NumbersFlow struct {
	widget.BaseWidget
	mu        sync.Mutex
	target    FlowTarget
	prev      string
	current   string
	displayed string
	prefix    string
	suffix    string
	duration  time.Duration
	paused    bool
	destroyed bool
	cancel    context.CancelFunc
}

func NewNumbersFlow(target FlowTarget) *NumbersFlow {
	nf := &NumbersFlow{
		target:   target,
		duration: 800 * time.Millisecond,
	}
	nf.ExtendBaseWidget(nf)
	JC.UseAnimations().Register(nf)
	return nf
}

func (nf *NumbersFlow) renderUI(fn func(t FlowTarget)) {
	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		if JC.IsShuttingDown() {
			return
		}
		nf.mu.Lock()
		t := nf.target
		dead := nf.destroyed
		nf.mu.Unlock()
		if t != nil && !dead {
			fn(t)
		}
	})
}

func (nf *NumbersFlow) applyText(val string, resize bool) {
	nf.renderUI(func(t FlowTarget) {
		nf.mu.Lock()
		prefix, suffix := nf.prefix, nf.suffix
		nf.displayed = val
		nf.mu.Unlock()

		if val == "" {
			t.SetText("")
		} else {
			t.SetText(prefix + val + suffix)
		}
		if resize {
			nf.Resize(t.MinSize())
		}
	})
}

func (nf *NumbersFlow) SetPaused(paused bool) {
	nf.mu.Lock()
	if nf.paused == paused || nf.destroyed || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}
	nf.paused = paused
	if paused {
		if nf.cancel != nil {
			nf.cancel()
			nf.cancel = nil
		}
		nf.mu.Unlock()
		return
	}

	begin := nf.displayed
	if begin == "" {
		begin = nf.prev
	}
	end := nf.current
	restart := nf.target != nil && begin != "" && begin != end && nf.BaseWidget.Visible()
	nf.mu.Unlock()

	if restart {
		nf.startFlow(begin, end)
	} else {
		nf.applyText(end, true)
		nf.Refresh()
	}
}

func (nf *NumbersFlow) SetDuration(d time.Duration) {
	nf.mu.Lock()
	nf.duration = d
	nf.mu.Unlock()
}

func (nf *NumbersFlow) SetPrefixSuffix(prefix, suffix string) {
	nf.mu.Lock()
	nf.prefix, nf.suffix = prefix, suffix
	cur := nf.current
	nf.mu.Unlock()
	if cur != "" {
		nf.SetText(cur)
	}
}

func (nf *NumbersFlow) SetTextSize(size float32) {
	nf.renderUI(func(t FlowTarget) {
		t.SetTextSize(size)
		nf.Resize(t.MinSize())
	})
}

func (nf *NumbersFlow) SetColor(col color.Color) {
	nf.renderUI(func(t FlowTarget) { t.SetColor(col) })
}

func (nf *NumbersFlow) SetAlpha(a uint8) {
	nf.renderUI(func(t FlowTarget) { t.SetAlpha(a) })
}

func (nf *NumbersFlow) GetText() string {
	nf.mu.Lock()
	t := nf.target
	nf.mu.Unlock()
	if t == nil {
		return ""
	}
	return t.GetText()
}

func (nf *NumbersFlow) MinSize() fyne.Size {
	nf.mu.Lock()
	t := nf.target
	nf.mu.Unlock()
	if t == nil {
		return fyne.Size{}
	}
	return t.MinSize()
}

func (nf *NumbersFlow) Visible() bool {
	nf.mu.Lock()
	t := nf.target
	nf.mu.Unlock()
	return nf.BaseWidget.Visible() && t != nil && t.Visible()
}

func (nf *NumbersFlow) SetText(val string) {
	nf.mu.Lock()
	if nf.destroyed || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}
	nf.prev, nf.current, nf.displayed = val, val, val
	nf.mu.Unlock()

	nf.applyText(val, true)
}

func (nf *NumbersFlow) SetValue(next string) {
	nf.mu.Lock()
	if nf.destroyed || nf.target == nil || nf.current == next || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}

	begin := nf.displayed
	if begin == "" {
		begin = nf.current
	}
	nf.prev, nf.current = begin, next

	if next == "" || begin == "" || !nf.BaseWidget.Visible() || nf.paused {
		nf.mu.Unlock()
		nf.SetText(next)
		return
	}
	nf.mu.Unlock()

	nf.startFlow(begin, next)
}

func (nf *NumbersFlow) startFlow(begin, end string) {
	nf.mu.Lock()
	if nf.cancel != nil {
		nf.cancel()
	}
	if nf.destroyed || nf.target == nil || JC.IsShuttingDown() {
		nf.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(JC.ShutdownCtx)
	nf.cancel = cancel
	dur := nf.duration
	nf.mu.Unlock()

	// Pre-resize once to the final target width so intermediate frames skip layout recalculations
	nf.renderUI(func(t FlowTarget) {
		nf.mu.Lock()
		p, s := nf.prefix, nf.suffix
		nf.mu.Unlock()
		cur := t.GetText()
		t.SetText(p + end + s)
		nf.Resize(t.MinSize())
		t.SetText(cur)
	})

	JC.UseAnimations().Enqueue(nil, func() {
		if JC.IsShuttingDown() || ctx.Err() != nil {
			return
		}

		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()

		start := time.Now()
		last := begin

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if JC.IsShuttingDown() || ctx.Err() != nil {
					return
				}

				rawT := float64(time.Since(start)) / float64(dur)
				if rawT >= 1.0 {
					nf.mu.Lock()
					nf.prev, nf.displayed = end, end
					nf.mu.Unlock()
					nf.applyText(end, true)
					return
				}

				if step := lerpNumberFlow(begin, end, easeInOutCubic(rawT)); step != last && ctx.Err() == nil {
					last = step
					nf.applyText(step, false)
				}
			}
		}
	})
}

func (nf *NumbersFlow) Hide() {
	nf.mu.Lock()
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}
	nf.mu.Unlock()

	nf.renderUI(func(FlowTarget) { nf.BaseWidget.Hide() })
}

func (nf *NumbersFlow) Destroy() {
	nf.mu.Lock()
	if nf.destroyed {
		nf.mu.Unlock()
		return
	}
	nf.destroyed = true
	if nf.cancel != nil {
		nf.cancel()
		nf.cancel = nil
	}
	nf.target = nil
	nf.mu.Unlock()

	JC.UseAnimations().Unregister(nf)
}

func (nf *NumbersFlow) CreateRenderer() fyne.WidgetRenderer {
	return &numbersFlowRenderer{nf: nf}
}

type numbersFlowRenderer struct{ nf *NumbersFlow }

func (r *numbersFlowRenderer) Layout(size fyne.Size) {
	r.nf.mu.Lock()
	t := r.nf.target
	r.nf.mu.Unlock()
	if t != nil {
		t.Resize(size)
	}
}

func (r *numbersFlowRenderer) MinSize() fyne.Size { return r.nf.MinSize() }

func (r *numbersFlowRenderer) Refresh() {
	r.nf.mu.Lock()
	t := r.nf.target
	r.nf.mu.Unlock()
	if t != nil {
		t.Refresh()
	}
}

func (r *numbersFlowRenderer) Objects() []fyne.CanvasObject {
	r.nf.mu.Lock()
	t := r.nf.target
	r.nf.mu.Unlock()
	if t == nil {
		return nil
	}
	return []fyne.CanvasObject{t}
}

func (r *numbersFlowRenderer) Destroy() {
	r.nf.mu.Lock()
	if r.nf.cancel != nil {
		r.nf.cancel()
		r.nf.cancel = nil
	}
	r.nf.mu.Unlock()
}

func easeInOutCubic(t float64) float64 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(-2*t+2, 3)/2
}

func alignNumberStrings(a, b string) ([]rune, []rune, bool) {
	commas := strings.ContainsRune(a, ',') || strings.ContainsRune(b, ',')
	ra := []rune(strings.ReplaceAll(a, ",", ""))
	rb := []rune(strings.ReplaceAll(b, ",", ""))

	da, db := strings.IndexRune(string(ra), '.'), strings.IndexRune(string(rb), '.')
	if da == -1 && db == -1 {
		n := max(len(ra), len(rb))
		oa, ob := make([]rune, n), make([]rune, n)
		for i := range n {
			oa[i] = runeAtOr(ra, i-(n-len(ra)), '0')
			ob[i] = runeAtOr(rb, i-(n-len(rb)), '0')
		}
		return oa, ob, commas
	}

	if da == -1 {
		da = len(ra)
	}
	if db == -1 {
		db = len(rb)
	}
	maxInt := max(da, db)
	total := maxInt + max(len(ra)-da, len(rb)-db)
	oa, ob := make([]rune, total), make([]rune, total)
	for i := range total {
		off := i - maxInt
		pad := ' '
		if off < 0 {
			pad = '0'
		}
		oa[i] = runeAtOr(ra, da+off, pad)
		ob[i] = runeAtOr(rb, db+off, pad)
	}
	return oa, ob, commas
}

func runeAtOr(r []rune, idx int, fallback rune) rune {
	if idx >= 0 && idx < len(r) {
		return r[idx]
	}
	return fallback
}

func formatRolledNumber(s string, commas bool) string {
	s = strings.TrimRight(s, " ")
	runes := []rune(s)
	i := 0
	for i < len(runes) && !unicode.IsDigit(runes[i]) && runes[i] != '.' {
		i++
	}
	prefix, rest := string(runes[:i]), runes[i:]

	j := 0
	for j < len(rest)-1 && rest[j] == '0' && unicode.IsDigit(rest[j+1]) {
		j++
	}
	num := string(rest[j:])
	if !commas {
		return prefix + num
	}

	intPart, fracPart, hasDot := strings.Cut(num, ".")
	if len(intPart) > 3 {
		var b strings.Builder
		rem := len(intPart) % 3
		if rem > 0 {
			b.WriteString(intPart[:rem])
		}
		for k := rem; k < len(intPart); k += 3 {
			if b.Len() > 0 {
				b.WriteByte(',')
			}
			b.WriteString(intPart[k : k+3])
		}
		intPart = b.String()
	}
	if hasDot {
		return prefix + intPart + "." + fracPart
	}
	return prefix + intPart
}

func lerpNumberFlow(startVal, endVal string, t float64) string {
	if t <= 0 {
		return startVal
	}
	if t >= 1 {
		return endVal
	}

	ra, rb, commas := alignNumberStrings(startVal, endVal)
	var digits []int
	for i, r := range rb {
		if unicode.IsDigit(r) {
			digits = append(digits, i)
		}
	}
	if len(digits) == 0 {
		return endVal
	}

	first := -1
	for ord, pos := range digits {
		if ra[pos] != rb[pos] && unicode.IsDigit(ra[pos]) && unicode.IsDigit(rb[pos]) {
			first = ord
			break
		}
	}
	if first == -1 {
		return endVal
	}

	weights := make([]float64, len(digits))
	total := 0.0
	for ord := first; ord < len(digits); ord++ {
		pos := digits[ord]
		sd, td := int(ra[pos]-'0'), int(rb[pos]-'0')
		if ra[pos] == rb[pos] {
			sd = 0
		}
		weights[ord] = math.Max(2.0, math.Abs(float64(td-sd)))
		total += weights[ord]
	}

	acc := make([]float64, len(digits))
	running := 0.0
	for ord := len(digits) - 1; ord >= first; ord-- {
		acc[ord] = running
		running += weights[ord]
	}

	out := append([]rune(nil), rb...)
	for ord := first; ord < len(digits); ord++ {
		pos := digits[ord]
		if !unicode.IsDigit(ra[pos]) || !unicode.IsDigit(rb[pos]) {
			continue
		}
		slotStart := acc[ord] / total
		slotEnd := min(1.0, slotStart+weights[ord]/total)
		p := 0.0
		if t > slotStart && slotEnd > slotStart {
			p = max(0.0, min(1.0, (t-slotStart)/(slotEnd-slotStart)))
		}
		sd, td := int(ra[pos]-'0'), int(rb[pos]-'0')
		if ra[pos] == rb[pos] {
			sd = 0
		}
		stepped := int(math.Round(float64(sd) + float64(td-sd)*p))
		out[pos] = rune('0' + max(0, min(9, stepped)))
	}

	return formatRolledNumber(string(out), commas)
}

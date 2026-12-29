package widgets

import (
	"bytes"
	"image/color"
	"math"
	"strings"
	"sync"
	"sync/atomic"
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
	target    FlowTarget
	current   string
	prefix    string
	suffix    string
	duration  time.Duration
	paused    bool
	animating bool
	destroyed atomic.Bool
	runID     atomic.Uint64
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

func (nf *NumbersFlow) wrapUI(val string) string {
	if val == "" {
		return ""
	}
	if nf.prefix == "" && nf.suffix == "" {
		return val
	}
	return nf.prefix + val + nf.suffix
}

func (nf *NumbersFlow) renderFullTextUI(full string, resize bool) {
	if nf.target == nil || nf.destroyed.Load() {
		return
	}
	nf.target.SetText(full)
	if resize {
		nf.Resize(nf.target.MinSize())
	}
}

func (nf *NumbersFlow) SetPaused(paused bool) {
	nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() {
			return
		}
		nf.paused = paused
		nf.animating = false
		nf.renderFullTextUI(nf.wrapUI(nf.current), true)
	})
}

func (nf *NumbersFlow) SetDuration(d time.Duration) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if !nf.destroyed.Load() {
			nf.duration = d
		}
	})
}

func (nf *NumbersFlow) SetPrefixSuffix(prefix, suffix string) {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.runID.Load() != id {
			return
		}
		nf.prefix, nf.suffix = prefix, suffix
		nf.animating = false
		if full := nf.wrapUI(nf.current); full != "" {
			nf.renderFullTextUI(full, true)
		}
	})
}

func (nf *NumbersFlow) SetTextSize(size float32) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.target != nil && !nf.destroyed.Load() {
			nf.target.SetTextSize(size)
			nf.Resize(nf.target.MinSize())
		}
	})
}

func (nf *NumbersFlow) SetColor(col color.Color) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.target != nil && !nf.destroyed.Load() {
			nf.target.SetColor(col)
		}
	})
}

func (nf *NumbersFlow) SetAlpha(a uint8) {
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.target != nil && !nf.destroyed.Load() {
			nf.target.SetAlpha(a)
		}
	})
}

func (nf *NumbersFlow) GetText() string {
	if nf.target == nil {
		return ""
	}
	return nf.target.GetText()
}

func (nf *NumbersFlow) MinSize() fyne.Size {
	if nf.target == nil {
		return fyne.Size{}
	}
	return nf.target.MinSize()
}

func (nf *NumbersFlow) Visible() bool {
	return nf.BaseWidget.Visible() && nf.target != nil && nf.target.Visible()
}

func (nf *NumbersFlow) SetText(val string) {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.runID.Load() != id {
			return
		}
		nf.animating = false
		nf.current = val
		nf.renderFullTextUI(nf.wrapUI(val), true)
	})
}

func (nf *NumbersFlow) SetValue(next string) {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.target == nil || nf.runID.Load() != id || nf.current == next {
			return
		}

		begin := nf.current
		wasAnimating := nf.animating
		nf.current = next
		fullNext := nf.wrapUI(next)

		if wasAnimating || next == "" || begin == "" || !nf.BaseWidget.Visible() || nf.paused {
			nf.animating = false
			nf.renderFullTextUI(fullNext, true)
			return
		}

		plan := acquireFlowPlan(begin, next, nf.prefix, nf.suffix)
		if !plan.valid {
			releaseFlowPlan(plan)
			nf.animating = false
			nf.renderFullTextUI(fullNext, true)
			return
		}

		nf.animating = true
		dur := nf.duration
		fullBegin := plan.fullStart

		nf.target.SetText(fullNext)
		nf.Resize(nf.target.MinSize())
		nf.target.SetText(fullBegin)

		JC.UseAnimations().Enqueue(nil, func() {
			defer releaseFlowPlan(plan)

			ticker := time.NewTicker(50 * time.Millisecond)
			defer ticker.Stop()

			start := time.Now()

			for range ticker.C {
				if nf.destroyed.Load() || nf.runID.Load() != id {
					return
				}

				if time.Since(start) >= dur {
					fyne.Do(func() {
						if !nf.destroyed.Load() && nf.runID.Load() == id {
							nf.animating = false
							nf.renderFullTextUI(fullNext, true)
						}
					})
					return
				}

				rawT := float64(time.Since(start)) / float64(dur)
				if step, ok := plan.step(easeInOutCubic(rawT)); ok {
					fyne.Do(func() {
						if !nf.destroyed.Load() && !nf.paused && nf.animating && nf.runID.Load() == id {
							nf.renderFullTextUI(step, false)
						}
					})
				}
			}
		})
	})
}

func (nf *NumbersFlow) Hide() {
	id := nf.runID.Add(1)
	if nf.destroyed.Load() {
		return
	}
	fyne.Do(func() {
		if nf.destroyed.Load() || nf.runID.Load() != id {
			return
		}
		nf.animating = false
		nf.renderFullTextUI(nf.wrapUI(nf.current), true)
		nf.BaseWidget.Hide()
	})
}

func (nf *NumbersFlow) Destroy() {
	if !nf.destroyed.CompareAndSwap(false, true) {
		return
	}
	nf.runID.Add(1)
	JC.UseAnimations().Unregister(nf)

	if JC.IsShuttingDown() {
		return
	}
	fyne.Do(func() {
		nf.animating = false
		nf.target = nil
	})
}

func (nf *NumbersFlow) CreateRenderer() fyne.WidgetRenderer {
	return &numbersFlowRenderer{nf: nf}
}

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

func easeInOutCubic(t float64) float64 {
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(-2*t+2, 3)/2
}

func fixedRuneAt(r []rune, idx int, fallback rune) rune {
	if idx >= 0 && idx < len(r) {
		return r[idx]
	}
	return fallback
}

type flowPlan struct {
	valid       bool
	fullStart   string
	fullEnd     string
	outerPrefix string
	outerSuffix string
	commas      bool
	length      int
	first       int
	numDigits   int
	ra          [32]rune
	rb          [32]rune
	out         [32]rune
	digits      [32]int
	weights     [32]float64
	acc         [32]float64
	total       float64
	buf         [96]byte
	lastBuf     [96]byte
	lastLen     int
}

func newFlowPlan(startVal, endVal, outerPrefix, outerSuffix string) flowPlan {
	p := flowPlan{
		fullStart:   outerPrefix + startVal + outerSuffix,
		fullEnd:     outerPrefix + endVal + outerSuffix,
		outerPrefix: outerPrefix,
		outerSuffix: outerSuffix,
		first:       -1,
	}

	p.commas = strings.ContainsRune(startVal, ',') || strings.ContainsRune(endVal, ',')

	var raBuf, rbBuf [32]rune
	lenA, lenB := 0, 0
	for _, r := range startVal {
		if r != ',' && lenA < 32 {
			raBuf[lenA] = r
			lenA++
		}
	}
	for _, r := range endVal {
		if r != ',' && lenB < 32 {
			rbBuf[lenB] = r
			lenB++
		}
	}

	da, db := -1, -1
	for i := 0; i < lenA; i++ {
		if raBuf[i] == '.' {
			da = i
			break
		}
	}
	for i := 0; i < lenB; i++ {
		if rbBuf[i] == '.' {
			db = i
			break
		}
	}

	if da == -1 && db == -1 {
		n := max(lenA, lenB)
		if n > 32 {
			return p
		}
		p.length = n
		for i := 0; i < n; i++ {
			p.ra[i] = fixedRuneAt(raBuf[:lenA], i-(n-lenA), '0')
			p.rb[i] = fixedRuneAt(rbBuf[:lenB], i-(n-lenB), '0')
		}
	} else {
		if da == -1 {
			da = lenA
		}
		if db == -1 {
			db = lenB
		}
		maxInt := max(da, db)
		total := maxInt + max(lenA-da, lenB-db)
		if total > 32 {
			return p
		}
		p.length = total
		for i := 0; i < total; i++ {
			off := i - maxInt
			pad := ' '
			if off < 0 {
				pad = '0'
			}
			p.ra[i] = fixedRuneAt(raBuf[:lenA], da+off, pad)
			p.rb[i] = fixedRuneAt(rbBuf[:lenB], db+off, pad)
		}
	}

	for i := 0; i < p.length; i++ {
		if unicode.IsDigit(p.rb[i]) {
			p.digits[p.numDigits] = i
			p.numDigits++
		}
	}
	if p.numDigits == 0 {
		return p
	}

	for ord := 0; ord < p.numDigits; ord++ {
		pos := p.digits[ord]
		if p.ra[pos] != p.rb[pos] && unicode.IsDigit(p.ra[pos]) && unicode.IsDigit(p.rb[pos]) {
			p.first = ord
			break
		}
	}
	if p.first == -1 {
		return p
	}

	for ord := p.first; ord < p.numDigits; ord++ {
		pos := p.digits[ord]
		sd, td := int(p.ra[pos]-'0'), int(p.rb[pos]-'0')
		if p.ra[pos] == p.rb[pos] {
			sd = 0
		}
		p.weights[ord] = math.Max(2.0, math.Abs(float64(td-sd)))
		p.total += p.weights[ord]
	}

	running := 0.0
	for ord := p.numDigits - 1; ord >= p.first; ord-- {
		p.acc[ord] = running
		running += p.weights[ord]
	}

	p.valid = true
	return p
}

func buildFlowPlan(p *flowPlan, startVal, endVal string) {
	p.commas = strings.ContainsRune(startVal, ',') || strings.ContainsRune(endVal, ',')

	var raBuf, rbBuf [32]rune
	lenA, lenB := 0, 0
	for _, r := range startVal {
		if r != ',' && lenA < 32 {
			raBuf[lenA] = r
			lenA++
		}
	}
	for _, r := range endVal {
		if r != ',' && lenB < 32 {
			rbBuf[lenB] = r
			lenB++
		}
	}

	da, db := -1, -1
	for i := 0; i < lenA; i++ {
		if raBuf[i] == '.' {
			da = i
			break
		}
	}
	for i := 0; i < lenB; i++ {
		if rbBuf[i] == '.' {
			db = i
			break
		}
	}

	if da == -1 && db == -1 {
		n := max(lenA, lenB)
		if n > 32 {
			return
		}
		p.length = n
		for i := 0; i < n; i++ {
			p.ra[i] = fixedRuneAt(raBuf[:lenA], i-(n-lenA), '0')
			p.rb[i] = fixedRuneAt(rbBuf[:lenB], i-(n-lenB), '0')
		}
	} else {
		if da == -1 {
			da = lenA
		}
		if db == -1 {
			db = lenB
		}
		maxInt := max(da, db)
		total := maxInt + max(lenA-da, lenB-db)
		if total > 32 {
			return
		}
		p.length = total
		for i := 0; i < total; i++ {
			off := i - maxInt
			pad := ' '
			if off < 0 {
				pad = '0'
			}
			p.ra[i] = fixedRuneAt(raBuf[:lenA], da+off, pad)
			p.rb[i] = fixedRuneAt(rbBuf[:lenB], db+off, pad)
		}
	}

	for i := 0; i < p.length; i++ {
		if unicode.IsDigit(p.rb[i]) {
			p.digits[p.numDigits] = i
			p.numDigits++
		}
	}
	if p.numDigits == 0 {
		return
	}

	for ord := 0; ord < p.numDigits; ord++ {
		pos := p.digits[ord]
		if p.ra[pos] != p.rb[pos] && unicode.IsDigit(p.ra[pos]) && unicode.IsDigit(p.rb[pos]) {
			p.first = ord
			break
		}
	}
	if p.first == -1 {
		return
	}

	for ord := p.first; ord < p.numDigits; ord++ {
		pos := p.digits[ord]
		sd, td := int(p.ra[pos]-'0'), int(p.rb[pos]-'0')
		if p.ra[pos] == p.rb[pos] {
			sd = 0
		}
		p.weights[ord] = math.Max(2.0, math.Abs(float64(td-sd)))
		p.total += p.weights[ord]
	}

	running := 0.0
	for ord := p.numDigits - 1; ord >= p.first; ord-- {
		p.acc[ord] = running
		running += p.weights[ord]
	}

	p.valid = true
}

func (p *flowPlan) step(t float64) (string, bool) {
	if !p.valid || t >= 1 {
		if p.lastLen == len(p.fullEnd) && string(p.lastBuf[:p.lastLen]) == p.fullEnd {
			return "", false
		}
		p.lastLen = copy(p.lastBuf[:], p.fullEnd)
		return p.fullEnd, true
	}
	if t <= 0 {
		return "", false
	}

	copy(p.out[:p.length], p.rb[:p.length])

	for ord := p.first; ord < p.numDigits; ord++ {
		pos := p.digits[ord]
		if !unicode.IsDigit(p.ra[pos]) || !unicode.IsDigit(p.rb[pos]) {
			continue
		}
		slotStart := p.acc[ord] / p.total
		slotEnd := min(1.0, slotStart+p.weights[ord]/p.total)
		pVal := 0.0
		if t > slotStart && slotEnd > slotStart {
			pVal = max(0.0, min(1.0, (t-slotStart)/(slotEnd-slotStart)))
		}
		sd, td := int(p.ra[pos]-'0'), int(p.rb[pos]-'0')
		if p.ra[pos] == p.rb[pos] {
			sd = 0
		}
		stepped := int(math.Round(float64(sd) + float64(td-sd)*pVal))
		p.out[pos] = rune('0' + max(0, min(9, stepped)))
	}

	n, fallback := formatRolledBytes(p.buf[:], p.out[:p.length], p.commas, p.outerPrefix, p.outerSuffix)
	if fallback != "" {
		if p.lastLen == len(fallback) && bytes.Equal(p.lastBuf[:p.lastLen], []byte(fallback)) {
			return "", false
		}
		p.lastLen = copy(p.lastBuf[:], fallback)
		return fallback, true
	}

	if n == p.lastLen && bytes.Equal(p.buf[:n], p.lastBuf[:p.lastLen]) {
		return "", false
	}
	p.lastLen = copy(p.lastBuf[:], p.buf[:n])
	return string(p.buf[:n]), true
}

func formatRolledBytes(dst []byte, runes []rune, commas bool, outerPrefix, outerSuffix string) (int, string) {
	end := len(runes)
	for end > 0 && runes[end-1] == ' ' {
		end--
	}
	runes = runes[:end]

	i := 0
	for i < len(runes) && !unicode.IsDigit(runes[i]) && runes[i] != '.' {
		i++
	}
	innerPrefix := runes[:i]
	rest := runes[i:]

	j := 0
	for j < len(rest)-1 && rest[j] == '0' && unicode.IsDigit(rest[j+1]) {
		j++
	}
	num := rest[j:]

	dotIdx := -1
	for k, r := range num {
		if r == '.' {
			dotIdx = k
			break
		}
	}
	intLen := len(num)
	if dotIdx != -1 {
		intLen = dotIdx
	}

	n := 0
	appendStr := func(s string) bool {
		if n+len(s) > len(dst) {
			return false
		}
		n += copy(dst[n:], s)
		return true
	}
	appendRunes := func(rs []rune) bool {
		for _, r := range rs {
			if r < 128 {
				if n+1 > len(dst) {
					return false
				}
				dst[n] = byte(r)
				n++
			} else {
				if !appendStr(string(r)) {
					return false
				}
			}
		}
		return true
	}

	if appendStr(outerPrefix) && appendRunes(innerPrefix) {
		if !commas || intLen <= 3 {
			if appendRunes(num) && appendStr(outerSuffix) {
				return n, ""
			}
		} else {
			rem := intLen % 3
			ok := true
			if rem > 0 {
				ok = appendRunes(num[:rem])
			}
			for k := rem; ok && k < intLen; k += 3 {
				if k > 0 {
					if n+1 > len(dst) {
						ok = false
						break
					}
					dst[n] = ','
					n++
				}
				ok = appendRunes(num[k : k+3])
			}
			if ok && dotIdx != -1 {
				ok = appendRunes(num[dotIdx:])
			}
			if ok && appendStr(outerSuffix) {
				return n, ""
			}
		}
	}

	return 0, outerPrefix + string(innerPrefix) + string(num) + outerSuffix
}

var flowPlanPool = sync.Pool{
	New: func() any {
		return &flowPlan{}
	},
}

func acquireFlowPlan(startVal, endVal, outerPrefix, outerSuffix string) *flowPlan {
	p := flowPlanPool.Get().(*flowPlan)
	p.valid = false
	p.fullStart = outerPrefix + startVal + outerSuffix
	p.fullEnd = outerPrefix + endVal + outerSuffix
	p.outerPrefix = outerPrefix
	p.outerSuffix = outerSuffix
	p.commas = false
	p.length = 0
	p.first = -1
	p.numDigits = 0
	p.total = 0
	p.lastLen = copy(p.lastBuf[:], p.fullStart)

	buildFlowPlan(p, startVal, endVal)
	return p
}

func releaseFlowPlan(p *flowPlan) {
	if p == nil {
		return
	}
	p.fullStart = ""
	p.fullEnd = ""
	p.outerPrefix = ""
	p.outerSuffix = ""
	flowPlanPool.Put(p)
}

package widgets

import (
	"bytes"
	"math"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

var numberFlowPlanPool = sync.Pool{
	New: func() any {
		return &numberFlowPlan{}
	},
}

type numberFlowPlan struct {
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
	bufs        [2][96]byte
	bufFlip     int
	lastBuf     [96]byte
	lastLen     int
}

func (p *numberFlowPlan) acquire(startVal, endVal, outerPrefix, outerSuffix string) *numberFlowPlan {
	if p == nil {
		p = numberFlowPlanPool.Get().(*numberFlowPlan)
	}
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
	p.bufFlip = 0
	p.lastLen = copy(p.lastBuf[:], p.fullStart)

	p.build(startVal, endVal)
	return p
}

func (p *numberFlowPlan) release() {
	if p == nil {
		return
	}
	p.fullStart = ""
	p.fullEnd = ""
	p.outerPrefix = ""
	p.outerSuffix = ""
	numberFlowPlanPool.Put(p)
}

func (p *numberFlowPlan) fixedRuneAt(r []rune, idx int, fallback rune) rune {
	if idx >= 0 && idx < len(r) {
		return r[idx]
	}
	return fallback
}

func (p *numberFlowPlan) build(startVal, endVal string) {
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
			p.ra[i] = p.fixedRuneAt(raBuf[:lenA], i-(n-lenA), '0')
			p.rb[i] = p.fixedRuneAt(rbBuf[:lenB], i-(n-lenB), '0')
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
			p.ra[i] = p.fixedRuneAt(raBuf[:lenA], da+off, pad)
			p.rb[i] = p.fixedRuneAt(rbBuf[:lenB], db+off, pad)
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

func (p *numberFlowPlan) lastString() string {
	if p.lastLen == 0 {
		return ""
	}
	return unsafe.String(&p.lastBuf[0], p.lastLen)
}

func (p *numberFlowPlan) step(t float64) (string, bool) {
	if !p.valid || t >= 1 {
		if p.lastLen == len(p.fullEnd) && p.lastString() == p.fullEnd {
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

	dst := p.bufs[p.bufFlip][:]
	n, fallback := p.formatRolledBytes(dst)
	if fallback != "" {
		if p.lastLen == len(fallback) && p.lastString() == fallback {
			return "", false
		}
		p.lastLen = copy(p.lastBuf[:], fallback)
		return fallback, true
	}

	if n == p.lastLen && bytes.Equal(dst[:n], p.lastBuf[:p.lastLen]) {
		return "", false
	}

	p.lastLen = copy(p.lastBuf[:], dst[:n])
	p.bufFlip ^= 1
	if n == 0 {
		return "", true
	}
	return unsafe.String(&dst[0], n), true
}

func appendStrBuf(dst []byte, n int, s string) (int, bool) {
	if n+len(s) > len(dst) {
		return n, false
	}
	return n + copy(dst[n:], s), true
}

func appendRunesBuf(dst []byte, n int, rs []rune) (int, bool) {
	for _, r := range rs {
		if r < utf8.RuneSelf {
			if n+1 > len(dst) {
				return n, false
			}
			dst[n] = byte(r)
			n++
		} else {
			var enc [utf8.UTFMax]byte
			w := utf8.EncodeRune(enc[:], r)
			if n+w > len(dst) {
				return n, false
			}
			n += copy(dst[n:], enc[:w])
		}
	}
	return n, true
}

func (p *numberFlowPlan) formatRolledBytes(dst []byte) (int, string) {
	runes := p.out[:p.length]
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
	var ok bool
	if n, ok = appendStrBuf(dst, n, p.outerPrefix); !ok {
		return 0, p.outerPrefix + string(innerPrefix) + string(num) + p.outerSuffix
	}
	if n, ok = appendRunesBuf(dst, n, innerPrefix); !ok {
		return 0, p.outerPrefix + string(innerPrefix) + string(num) + p.outerSuffix
	}

	if !p.commas || intLen <= 3 {
		if n, ok = appendRunesBuf(dst, n, num); ok {
			if n, ok = appendStrBuf(dst, n, p.outerSuffix); ok {
				return n, ""
			}
		}
	} else {
		rem := intLen % 3
		ok = true
		if rem > 0 {
			n, ok = appendRunesBuf(dst, n, num[:rem])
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
			n, ok = appendRunesBuf(dst, n, num[k:k+3])
		}
		if ok && dotIdx != -1 {
			n, ok = appendRunesBuf(dst, n, num[dotIdx:])
		}
		if ok {
			if n, ok = appendStrBuf(dst, n, p.outerSuffix); ok {
				return n, ""
			}
		}
	}

	return 0, p.outerPrefix + string(innerPrefix) + string(num) + p.outerSuffix
}

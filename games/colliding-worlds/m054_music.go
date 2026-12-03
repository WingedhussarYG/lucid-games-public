package main

import "math"

type instK int

const (
	iRecorder instK = iota
	iShawm
	iFiddle
	iLute
	iHarp
	iOud
	iSitar
	iGuqin
	iDizi
	iErhu
	iKora
	iPan
	iBell
	iBalafon
	iDrone
	iTanpura
	iReed
	iMorin
	iSynth
	iPad
	iBrass

	dDum
	dTek
	dTamb
	dTaiko
	dTablaGe
	dTablaNa
	dDjBass
	dDjSlap
	dShaker
	dGong
)

func isPluck(k instK) bool {
	switch k {
	case iLute, iHarp, iOud, iSitar, iGuqin, iKora, iTanpura:
		return true
	}
	return false
}

type mvoice struct {
	k          instK
	f, amp     float64
	pan        float64
	t, dur     float64
	glide      float64
	ph, ph2    float64
	ks         []float64
	ksi        int
	decay      float64
	rel        float64
	bq, bq2    biquad
	lp         onepole
	nz         *srng
	done       bool
	sendRev    float64
	partials   [4]float64
	partPh     [4]float64
	partDecay  [4]float64
	rc, rs     [4]float64
	rx, ry     [4]float64
	rd         [4]float64
	inited     bool
	prevSample float64
	deep       bool
}

type mstyle struct {
	scale  []float64
	root   float64
	bpm    [2]float64
	lead   []instK
	acc    instK
	drone  instK
	perc   int
	orn    int
	progs  [][]int
	accPat int
}

var (
	scDorian     = []float64{0, 2, 3, 5, 7, 9, 10}
	scAeolian    = []float64{0, 2, 3, 5, 7, 8, 10}
	scMixolydian = []float64{0, 2, 4, 5, 7, 9, 10}
	scPhrygDom   = []float64{0, 1, 4, 5, 7, 8, 10}
	scBayati     = []float64{0, 1.5, 3, 5, 7, 8, 10}
	scPentaMaj   = []float64{0, 2, 4, 7, 9}
	scPentaMin   = []float64{0, 3, 5, 7, 10}
	scSlendro    = []float64{0, 2.4, 4.8, 7.2, 9.6}
	scBhairav    = []float64{0, 1, 4, 5, 7, 8, 11}
	scKafi       = []float64{0, 2, 3, 5, 7, 9, 10}
)

var musicStyles = map[string]*mstyle{
	"menu":      {scAeolian, 220.0, [2]float64{70, 80}, []instK{iBrass, iSynth}, iPad, iPad, 1, 0, [][]int{{0, 0, 5, 5, 3, 3, 4, 0}, {0, 5, 0, 4, 3, 5, 4, 0}}, 0},
	"west":      {scDorian, 293.66, [2]float64{84, 100}, []instK{iRecorder, iShawm, iFiddle}, iLute, iDrone, 1, 0, [][]int{{0, 6, 0, 4, 0, 6, 4, 0}, {0, 3, 6, 0, 0, 3, 4, 0}}, 0},
	"central":   {scAeolian, 261.63, [2]float64{80, 96}, []instK{iShawm, iRecorder, iFiddle}, iLute, iDrone, 1, 0, [][]int{{0, 6, 5, 4, 0, 6, 4, 0}, {0, 3, 0, 6, 5, 3, 4, 0}}, 0},
	"nordic":    {scAeolian, 246.94, [2]float64{68, 82}, []instK{iFiddle, iRecorder}, iHarp, iDrone, 9, 0, [][]int{{0, 0, 5, 6, 0, 0, 5, 4}, {0, 6, 5, 0, 3, 6, 4, 0}}, 1},
	"easteu":    {scPhrygDom, 293.66, [2]float64{90, 110}, []instK{iFiddle, iRecorder, iShawm}, iHarp, iDrone, 1, 0, [][]int{{0, 1, 0, 6, 0, 1, 6, 0}, {0, 3, 1, 0, 5, 3, 1, 0}}, 0},
	"med":       {scMixolydian, 293.66, [2]float64{92, 112}, []instK{iShawm, iRecorder}, iLute, -1, 2, 0, [][]int{{0, 6, 0, 3, 0, 6, 4, 0}, {0, 3, 6, 0, 3, 6, 4, 0}}, 0},
	"roman":     {scDorian, 261.63, [2]float64{70, 84}, []instK{iShawm, iRecorder}, iHarp, -1, 1, 0, [][]int{{0, 3, 0, 4, 0, 3, 4, 0}, {0, 6, 3, 0, 0, 6, 4, 0}}, 1},
	"caucasus":  {scAeolian, 233.08, [2]float64{66, 80}, []instK{iReed, iFiddle}, iOud, iDrone, 2, 2, [][]int{{0, 0, 6, 0, 3, 3, 4, 0}, {0, 6, 5, 4, 0, 6, 4, 0}}, 1},
	"mideast":   {scPhrygDom, 293.66, [2]float64{80, 100}, []instK{iPan, iShawm, iReed}, iOud, -1, 2, 2, [][]int{{0, 1, 0, 6, 0, 1, 0, 0}, {0, 0, 3, 1, 0, 6, 1, 0}}, 0},
	"bayati":    {scBayati, 293.66, [2]float64{76, 92}, []instK{iPan, iReed}, iOud, -1, 2, 2, [][]int{{0, 1, 0, 3, 0, 1, 1, 0}, {0, 3, 4, 3, 1, 0, 1, 0}}, 0},
	"steppe":    {scPentaMin, 246.94, [2]float64{96, 116}, []instK{iMorin, iDizi}, iOud, iDrone, 8, 1, [][]int{{0, 0, 3, 0, 2, 0, 3, 0}, {0, 3, 2, 0, 0, 3, 1, 0}}, 1},
	"eastasia":  {scPentaMaj, 293.66, [2]float64{64, 82}, []instK{iDizi, iErhu}, iGuqin, -1, 3, 1, [][]int{{0, 0, 3, 3, 4, 4, 1, 0}, {0, 2, 3, 0, 4, 2, 1, 0}}, 1},
	"seasia":    {scSlendro, 277.18, [2]float64{76, 92}, []instK{iPan, iBell}, iBell, -1, 6, 1, [][]int{{0, 0, 2, 2, 3, 3, 1, 0}, {0, 3, 2, 0, 0, 3, 1, 0}}, 2},
	"southasia": {scBhairav, 277.18, [2]float64{70, 90}, []instK{iDizi, iSitar}, iSitar, iTanpura, 4, 2, [][]int{{0, 0, 3, 0, 4, 3, 1, 0}, {0, 3, 4, 3, 0, 1, 0, 0}}, 1},
	"kafi":      {scKafi, 277.18, [2]float64{74, 92}, []instK{iDizi, iSitar}, iSitar, iTanpura, 4, 2, [][]int{{0, 0, 3, 0, 4, 3, 6, 0}, {0, 6, 4, 3, 0, 3, 4, 0}}, 1},
	"africa":    {scPentaMaj, 261.63, [2]float64{98, 118}, []instK{iKora, iPan}, iBalafon, -1, 5, 0, [][]int{{0, 3, 0, 4, 0, 3, 4, 0}, {0, 0, 3, 3, 4, 4, 3, 0}}, 2},
	"meso":      {scPentaMin, 261.63, [2]float64{84, 100}, []instK{iPan, iRecorder}, iBalafon, -1, 7, 0, [][]int{{0, 3, 0, 2, 0, 3, 1, 0}, {0, 0, 2, 3, 0, 2, 1, 0}}, 1},

	"sf_sw":   {scAeolian, 220.0, [2]float64{88, 104}, []instK{iBrass, iFiddle}, iHarp, iPad, 1, 0, [][]int{{0, 5, 3, 4, 0, 5, 6, 0}, {0, 3, 5, 4, 0, 6, 4, 0}}, 0},
	"sf_bdac": {scPhrygDom, 164.81, [2]float64{100, 120}, []instK{iSynth, iBrass}, iSynth, iPad, 5, 1, [][]int{{0, 1, 0, 6, 0, 1, 4, 0}, {0, 0, 1, 1, 6, 6, 4, 0}}, 1},
	"sf_ryp":  {scBayati, 196.0, [2]float64{70, 86}, []instK{iReed, iSynth}, iOud, iPad, 2, 2, [][]int{{0, 1, 0, 3, 0, 1, 1, 0}, {0, 3, 4, 3, 1, 0, 1, 0}}, 1},
	"sf_sc":   {scAeolian, 174.61, [2]float64{90, 110}, []instK{iSynth, iBrass}, iPad, iPad, 1, 1, [][]int{{0, 5, 6, 4, 0, 5, 3, 4}, {0, 3, 6, 5, 0, 3, 4, 0}}, 0},
	"sf_wh":   {scPhrygDom, 146.83, [2]float64{66, 80}, []instK{iBrass, iFiddle}, iPad, iDrone, 3, 0, [][]int{{0, 1, 0, 6, 0, 1, 6, 0}, {0, 3, 1, 0, 5, 3, 1, 0}}, 1},
	"andes":   {scPentaMin, 293.66, [2]float64{88, 104}, []instK{iPan, iRecorder}, iHarp, -1, 7, 0, [][]int{{0, 2, 3, 0, 0, 2, 4, 0}, {0, 3, 2, 0, 3, 2, 1, 0}}, 0},
}

func styleForArt(art, civ string) string {
	if c := GD.CivByKey[civ]; c != nil && c.SF != nil {
		return "sf_" + c.SF.Franchise
	}
	switch art {
	case "west", "central", "nordic", "easteu", "med", "roman", "caucasus", "steppe", "eastasia", "seasia", "africa", "meso", "andes":
		if civ == "Ethiopians" {
			return "bayati"
		}
		return art
	case "mideast":
		if civ == "Persians" || civ == "Turks" {
			return "bayati"
		}
		return "mideast"
	case "southasia":
		if civ == "Dravidians" || civ == "Bengalis" {
			return "kafi"
		}
		return "southasia"

	case "egypt", "mesopotamia", "levant_anc", "anatolia_anc":
		return "mideast"
	case "persia_anc":
		return "bayati"
	case "hellenic", "minoan", "thrace":
		return "roman"
	case "eastasia_anc", "sopuvi":
		return "eastasia"
	case "dongson":
		return "seasia"
	case "india_anc":
		return "southasia"
	}
	return "west"
}

type mnote struct {
	tick, dur int
	deg       int
	grace     bool
}

type msection struct {
	bars   int
	lead   int
	inst   int
	acc    bool
	drone  bool
	perc   bool
	orn    bool
	octave int
}

type song struct {
	st      *mstyle
	root    float64
	bpm     float64
	themes  [2][]mnote
	prog    []int
	secs    []msection
	secI    int
	bar     int
	tick    int
	tickLen float64
	acc     float64
	lastF   float64
	ended   bool
}

func (s *song) freq(deg int, oct int) float64 {
	n := len(s.st.scale)
	o := int(math.Floor(float64(deg) / float64(n)))
	i := deg - o*n
	semi := s.st.scale[i] + 12*float64(o+oct)
	return s.root * math.Pow(2, semi/12)
}

var barRhythms = [][]int{
	{4, 4, 4, 4}, {6, 2, 4, 4}, {4, 2, 2, 4, 4}, {2, 2, 4, 8}, {8, 4, 4}, {4, 4, 8}, {3, 1, 4, 4, 4}, {2, 2, 2, 2, 4, 4}, {6, 2, 8},
}

func genTheme(r *srng, st *mstyle, prog []int) []mnote {
	n := len(st.scale)
	chordTone := func(bar int, d int) int {
		c := prog[bar%len(prog)]
		best, bd := c, 99
		for _, t := range []int{c, c + 2, c + 4, c - n, c + 2 - n, c + n} {
			if dd := absi(t - d); dd < bd {
				best, bd = t, dd
			}
		}
		return best
	}
	walk := func(bars int, start int, bar0 int) []mnote {
		var out []mnote
		d := start
		for b := 0; b < bars; b++ {
			rh := barRhythms[r.u()%uint32(len(barRhythms))]
			tk := 0
			for _, l := range rh {
				if tk%8 == 0 {
					d = chordTone(bar0+b, d+int(r.u()%3)-1)
				} else {
					x := r.f()
					switch {
					case x < 0.62:
						if r.f() < 0.5 {
							d++
						} else {
							d--
						}
					case x < 0.85:
						d += []int{-2, 2}[r.u()%2]
					case x < 0.95:
						d += []int{-3, 3, 4}[r.u()%3]
					}
				}
				d = clampi(d, -2, n+4)
				out = append(out, mnote{tick: b*16 + tk, dur: l, deg: d})
				tk += l
			}
		}
		return out
	}
	motif := walk(2, chordTone(0, 2+int(r.u()%3)), 0)
	var th []mnote
	add := func(src []mnote, barOff, shift int) {
		for _, m := range src {
			m.tick += barOff * 16
			m.deg += shift
			th = append(th, m)
		}
	}
	add(motif, 0, 0)
	shift := prog[2%len(prog)] - prog[0]
	if absi(shift) > 3 {
		shift = 0
	}
	v := walk(2, motif[len(motif)-1].deg+shift, 2)

	if len(v) > 0 {
		v[len(v)-1].deg = []int{4, 1, 4}[r.u()%3]
		if n == 5 {
			v[len(v)-1].deg = 3
		}
	}
	add(v, 0, 0)
	add(motif, 4, 0)
	end := walk(2, motif[len(motif)-1].deg, 6)

	k := 0
	for i, m := range end {
		if m.tick >= 7*16 {
			k = i
			break
		}
		k = i + 1
	}
	end = end[:k]
	end = append(end, mnote{tick: 7 * 16, dur: 16, deg: 0})
	add(end, 0, 0)
	return th
}

func newSong(st *mstyle, seed int) *song {
	r := newSrng(seed)
	s := &song{st: st}
	s.root = st.root * math.Pow(2, []float64{-2, 0, 0, 2, 3, -3}[r.u()%6]/12)
	s.bpm = r.rng(st.bpm[0], st.bpm[1])
	s.tickLen = sndRate * 60 / s.bpm / 4
	s.prog = st.progs[r.u()%uint32(len(st.progs))]
	s.themes[0] = genTheme(r, st, s.prog)
	s.themes[1] = genTheme(r, st, s.prog)
	nl := len(st.lead)
	alt := 1 % nl
	s.secs = []msection{
		{bars: 4, lead: -1, acc: true, drone: true},
		{bars: 8, lead: 0, inst: 0, acc: true, drone: true},
		{bars: 8, lead: 0, inst: alt, acc: true, drone: true, perc: true},
		{bars: 8, lead: 1, inst: 0, acc: true, perc: true},
		{bars: 4, lead: -1, acc: true, perc: true},
		{bars: 8, lead: 1, inst: alt, acc: true, drone: true, perc: true, orn: true},
		{bars: 8, lead: 0, inst: 0, acc: true, drone: true, perc: true, orn: true},
		{bars: 8, lead: 0, inst: alt, acc: true, drone: true, octave: 1},
		{bars: 2, lead: -1, drone: true},
	}
	if r.f() < 0.4 {

		for i := range s.secs {
			if i%2 == 1 {
				s.secs[i].perc = false
			}
		}
	}
	return s
}

type reverb struct {
	cb  [8][]float64
	ci  [8]int
	clp [8]float64
	ab  [4][]float64
	ai  [4]int
}

func newReverb() *reverb {
	r := &reverb{}
	ds := []int{1557, 1617, 1491, 1422, 1580, 1640, 1514, 1445}
	for i, d := range ds {
		r.cb[i] = make([]float64, d)
	}
	for i, d := range []int{225, 556, 248, 579} {
		r.ab[i] = make([]float64, d)
	}
	return r
}

func (r *reverb) do(x float64) (float64, float64) {
	var o [2]float64
	for c := 0; c < 2; c++ {
		s := 0.0
		for k := 0; k < 4; k++ {
			i := c*4 + k
			b := r.cb[i]
			y := b[r.ci[i]]
			r.clp[i] += 0.45 * (y - r.clp[i])
			b[r.ci[i]] = x + r.clp[i]*0.8
			r.ci[i]++
			if r.ci[i] >= len(b) {
				r.ci[i] = 0
			}
			s += y
		}
		for k := 0; k < 2; k++ {
			i := c*2 + k
			b := r.ab[i]
			bv := b[r.ai[i]]
			y := -s + bv
			b[r.ai[i]] = s + bv*0.5
			r.ai[i]++
			if r.ai[i] >= len(b) {
				r.ai[i] = 0
			}
			s = y
		}
		o[c] = s * 0.12
	}
	return o[0], o[1]
}

type Music struct {
	want, cur string
	song      *song
	voices    []*mvoice
	rev       *reverb
	gain      float64
	rest      float64
	seed      int
	r         *srng
	drone     []*mvoice
}

func newMusic() *Music {
	return &Music{rev: newReverb(), r: newSrng(int(nowSeed())), gain: 1, seed: int(nowSeed() % 100000)}
}

func (m *Music) start() {
	st := musicStyles[m.cur]
	if st == nil {
		st = musicStyles["west"]
	}
	m.seed++
	m.song = newSong(st, m.seed*7919+len(m.cur))
	m.gain = 1
}

func (m *Music) render(L, R []float32, vol float64) {
	n := len(L)
	for i := 0; i < n; i++ {

		if m.want != m.cur {
			m.gain -= 1 / (1.5 * sndRate)
			if m.gain <= 0 || m.song == nil {
				m.cur = m.want
				m.voices = m.voices[:0]
				m.drone = nil
				m.song = nil
				m.rest = 0.5 * sndRate
				m.gain = 1
			}
		}
		if m.song == nil {
			if m.rest > 0 {
				m.rest--
			} else if m.cur != "" {
				m.start()
			}
		} else {
			m.step()
		}
		l, r, send := 0.0, 0.0, 0.0
		k := 0
		for _, v := range m.voices {
			y := v.next()
			if v.done {
				continue
			}
			m.voices[k] = v
			k++
			pl, pr := math.Sqrt(0.5*(1-v.pan)), math.Sqrt(0.5*(1+v.pan))
			l += y * pl
			r += y * pr
			send += y * v.sendRev
		}
		for j := k; j < len(m.voices); j++ {
			m.voices[j] = nil
		}
		m.voices = m.voices[:k]
		rl, rr := m.rev.do(send)
		g := m.gain * vol * 0.5
		L[i] += float32((l + rl) * g)
		R[i] += float32((r + rr) * g)
	}
}

func (m *Music) step() {
	s := m.song
	s.acc++
	if s.acc < s.tickLen {
		return
	}
	s.acc -= s.tickLen
	if s.ended {
		m.song = nil
		m.drone = nil
		m.rest = m.r.rng(8, 20) * sndRate
		return
	}
	m.onTick(s)
	s.tick++
	if s.tick >= 16 {
		s.tick = 0
		s.bar++
		if s.bar >= s.secs[s.secI].bars {
			s.bar = 0
			s.secI++
			if s.secI >= len(s.secs) {
				s.ended = true
				for _, d := range m.drone {
					d.dur = d.t + 1.5
				}
			}
		}
	}
}

func (m *Music) play(k instK, f, dur, amp, pan float64) *mvoice {
	if len(m.voices) >= 28 {
		return nil
	}
	v := newVoice(k, f, dur, amp, pan, m.r)
	m.voices = append(m.voices, v)
	return v
}

func (m *Music) onTick(s *song) {
	if s.ended {
		return
	}
	sec := s.secs[s.secI]
	st := s.st
	beat := s.tickLen / sndRate
	n := len(st.scale)
	gbar := 0
	for i := 0; i < s.secI; i++ {
		gbar += s.secs[i].bars
	}
	gbar += s.bar
	chord := s.prog[(s.bar)%len(s.prog)]

	if s.bar == 0 && s.tick == 0 {
		for _, d := range m.drone {
			d.dur = d.t + 0.8
		}
		m.drone = nil
		if sec.drone && st.drone >= 0 {
			length := float64(sec.bars*16)*beat + 0.5
			if st.drone == iTanpura {

			} else {
				if d := m.play(st.drone, s.freq(0, -2), length, 0.12, -0.3); d != nil {
					m.drone = append(m.drone, d)
				}
				if d := m.play(st.drone, s.freq(4%n, -2)*ternF(n == 5, 1, 1), length, 0.07, 0.3); d != nil {
					if n == 5 {
						d.f = s.freq(3, -2)
					}
					m.drone = append(m.drone, d)
				}
			}
		}
	}
	if sec.drone && st.drone == iTanpura && s.tick%4 == 0 {

		degs := []int{4, 0, 0, 0}
		if n == 5 {
			degs[0] = 3
		}
		dg := degs[(s.tick/4)%4]
		o := -1
		if s.tick/4 == 3 {
			o = -2
		}
		m.play(iTanpura, s.freq(dg, o), 4*beat*3, 0.12, -0.2)
	}

	if sec.lead >= 0 {
		th := s.themes[sec.lead]
		pos := s.bar*16 + s.tick
		for _, nt := range th {
			if nt.tick != pos {
				continue
			}
			k := st.lead[sec.inst%len(st.lead)]
			f := s.freq(nt.deg, sec.octave)
			if k == iBell || k == iSitar || k == iKora {
				f = s.freq(nt.deg, sec.octave)
			}
			d := float64(nt.dur) * beat * 0.95
			amp := 0.22
			if nt.tick%16 == 0 {
				amp = 0.26
			}
			v := m.play(k, f, d, amp, 0.1)
			if v != nil && s.lastF > 0 && st.orn == 1 && !isPluck(k) && r01(m.r) < 0.45 {
				v.glide = s.lastF / f
			}
			if v != nil && st.orn == 2 {
				v.deep = true
			}
			if sec.orn && st.orn == 0 && nt.dur >= 4 && r01(m.r) < 0.35 && v != nil {

				g := m.play(k, s.freq(nt.deg+1, sec.octave), beat*0.5, amp*0.7, 0.1)
				if g != nil {
					v.t = -beat * 0.5
				}
			}
			s.lastF = f
		}
	}

	if sec.acc {
		switch st.accPat {
		case 0:
			if s.tick%2 == 0 {
				seq := []int{0, 4, 2, 4, 0 + n, 4, 2, 4}
				dg := chord + seq[(s.tick/2)%8]
				if n == 5 {
					dg = chord + []int{0, 3, 2, 3, 5, 3, 2, 3}[(s.tick/2)%8]
				}
				amp := 0.09
				if s.tick%8 == 0 {
					amp = 0.12
				}
				m.play(st.acc, s.freq(dg, -1), beat*6, amp, -0.35)
			}
		case 1:
			if s.tick%4 == 0 {
				dg := chord
				if s.tick%8 == 4 {
					dg = chord + ternI(n == 5, 3, 4)
				}
				m.play(st.acc, s.freq(dg, -1), beat*10, 0.13, -0.35)
				if s.tick == 0 {
					m.play(st.acc, s.freq(chord, -2), beat*16, 0.1, -0.2)
				}
			}
		case 2:
			if s.tick%2 == 0 {
				pat := []int{0, 2, 1, 2, 0, 3, 1, 2}
				dg := chord + pat[(s.tick/2)%8]
				m.play(st.acc, s.freq(dg, 0), beat*3, 0.06, -0.4)
			}
		}
	}

	if sec.perc && st.perc > 0 {
		last := s.bar == sec.bars-1
		for _, h := range percPattern(st.perc, s.tick, gbar, last) {
			m.play(h.k, 0, 0.5, h.v, h.pan)
		}
	}
}

func r01(r *srng) float64 { return r.f() }

type hit struct {
	k   instK
	v   float64
	pan float64
}

func percPattern(p, tick, bar int, fill bool) []hit {
	var out []hit
	add := func(k instK, v, pan float64) { out = append(out, hit{k, v, pan}) }
	switch p {
	case 1:
		switch tick {
		case 0:
			add(dDum, 0.5, 0.2)
		case 6, 12:
			add(dTek, 0.25, 0.2)
		case 8:
			add(dDum, 0.35, 0.2)
		case 14:
			if bar%2 == 1 {
				add(dTek, 0.2, 0.2)
			}
		}
		if bar%4 == 3 && tick%4 == 2 {
			add(dTamb, 0.12, 0.4)
		}
	case 2:
		switch tick {
		case 0, 8:
			add(dDum, 0.5, 0.25)
		case 2, 6, 12:
			add(dTek, 0.3, 0.25)
		case 14:
			add(dTek, 0.15, 0.25)
		}
		if tick%4 == 2 {
			add(dTamb, 0.07, -0.3)
		}
	case 3:
		switch tick {
		case 0:
			if bar%2 == 0 {
				add(dTaiko, 0.45, 0)
			}
		case 12:
			add(dTaiko, 0.2, 0)
		}
		if tick == 8 && bar%4 == 3 {
			add(dGong, 0.12, 0.3)
		}
	case 4:
		switch tick {
		case 0, 8:
			add(dTablaGe, 0.45, 0.2)
		case 2, 4, 6, 10, 14:
			add(dTablaNa, 0.25, 0.2)
		case 12:
			add(dTablaGe, 0.25, 0.2)
			add(dTablaNa, 0.2, 0.2)
		}
	case 5:
		switch tick {
		case 0, 8:
			add(dDjBass, 0.5, 0)
		case 3, 10, 14:
			add(dTek, 0.25, 0.2)
		case 6, 12:
			add(dDjSlap, 0.3, -0.2)
		}
		if tick%2 == 1 {
			add(dShaker, 0.06, 0.4)
		}
	case 6:
		if tick == 0 && bar%4 == 0 {
			add(dGong, 0.4, 0)
		}
		if tick == 8 && bar%2 == 1 {
			add(dGong, 0.15, 0.2)
		}
		if tick%8 == 4 {
			add(dDum, 0.15, 0.1)
		}
	case 7:
		switch tick {
		case 0:
			add(dDum, 0.45, 0)
		case 6, 8:
			add(dDum, 0.3, 0)
		}
		if tick%2 == 0 {
			add(dShaker, 0.07, 0.4)
		}
	case 8:
		switch tick {
		case 0, 4, 8, 12:
			add(dDum, 0.4, 0)
		case 3, 7, 11, 15:
			add(dTek, 0.18, 0.2)
		}
	case 9:
		switch tick {
		case 0:
			add(dTaiko, 0.4, 0)
		case 8:
			add(dDum, 0.3, 0)
		}
	}
	if fill && tick >= 12 && p != 6 {
		add(dTek, 0.15+0.04*float64(tick-12), 0.2)
	}
	return out
}

func newVoice(k instK, f, dur, amp, pan float64, r *srng) *mvoice {
	v := &mvoice{k: k, f: f, dur: dur, amp: amp, pan: pan, glide: 1, nz: newSrng(int(r.u())), sendRev: 0.35}
	switch k {
	case iLute, iHarp, iOud, iSitar, iGuqin, iKora, iTanpura:
		n := int(sndRate / f)
		if n < 2 {
			n = 2
		}
		v.ks = make([]float64, n)
		bright := map[instK]float64{iLute: 0.45, iHarp: 0.7, iOud: 0.35, iSitar: 0.8, iGuqin: 0.3, iKora: 0.65, iTanpura: 0.55}[k]
		lp := 0.0
		for i := range v.ks {
			lp += bright * (v.nz.n() - lp)
			v.ks[i] = lp
		}
		v.decay = map[instK]float64{iLute: 0.996, iHarp: 0.998, iOud: 0.995, iSitar: 0.9985, iGuqin: 0.9992, iKora: 0.997, iTanpura: 0.9995}[k]
	case iSynth, iPad, iBrass:
		v.bq = newBQ('l', map[instK]float64{iSynth: 2600, iPad: 1300, iBrass: 900}[k], 0.8)
		v.sendRev = map[instK]float64{iSynth: 0.35, iPad: 0.55, iBrass: 0.4}[k]
	case iShawm, iReed:
		fc := 2600.0
		if k == iReed {
			fc = 1300
		}
		v.bq = newBQ('l', fc, 0.8)
		v.bq2 = newBQ('b', ternF(k == iReed, 700, 1300), 0.8)
	case iFiddle, iErhu, iMorin, iDrone:
		v.bq = newBQ('l', map[instK]float64{iFiddle: 3200, iErhu: 2600, iMorin: 1800, iDrone: 1400}[k], 0.7)
		v.bq2 = newBQ('b', map[instK]float64{iFiddle: 1000, iErhu: 1500, iMorin: 700, iDrone: 900}[k], 0.9)
	case iRecorder, iDizi, iPan:
		v.bq = newBQ('b', f*2, 2)
	case iBell:
		v.partials = [4]float64{1, 2.0, 3.0, 4.1}
		v.partDecay = [4]float64{1.4, 0.8, 0.5, 0.3}
		v.sendRev = 0.5
	case iBalafon:
		v.partials = [4]float64{1, 3.9, 9.2, 0}
		v.partDecay = [4]float64{0.35, 0.08, 0.03, 0}
	case dGong:
		v.partials = [4]float64{1, 1.48, 2.1, 2.7}
		v.partDecay = [4]float64{2.4, 1.6, 1, 0.6}
		v.f = 110
		v.dur = 3
		v.sendRev = 0.4
	case dDum, dTek, dTamb, dTaiko, dTablaGe, dTablaNa, dDjBass, dDjSlap, dShaker:
		v.dur = map[instK]float64{dDum: 0.4, dTek: 0.12, dTamb: 0.15, dTaiko: 1, dTablaGe: 0.5, dTablaNa: 0.4, dDjBass: 0.35, dDjSlap: 0.1, dShaker: 0.08}[k]
		v.bq = newBQ('b', map[instK]float64{dDum: 300, dTek: 2200, dTamb: 7000, dTaiko: 200, dTablaGe: 400, dTablaNa: 1800, dDjBass: 250, dDjSlap: 3500, dShaker: 8000}[k], 1.2)
		v.sendRev = 0.15
	}
	if k == iDrone {
		v.sendRev = 0.25
	}
	return v
}

func (v *mvoice) next() float64 {
	t := v.t
	v.t += 1 / sndRate
	if t < 0 {
		return 0
	}
	y := 0.0
	switch v.k {
	case iLute, iHarp, iOud, iSitar, iGuqin, iKora, iTanpura:
		n := len(v.ks)
		j := v.ksi
		nx := j + 1
		if nx >= n {
			nx = 0
		}
		y = v.ks[j]
		v.ks[j] = (v.ks[j] + v.ks[nx]) * 0.5 * v.decay
		v.ksi = nx
		if v.k == iSitar || v.k == iTanpura {
			y += 0.5 * y * math.Abs(y)
		}
		if t > v.dur {
			v.rel += 1
			y *= math.Exp(-v.rel / (0.08 * sndRate))
			if v.rel > 0.5*sndRate {
				v.done = true
			}
		}
		if t > 6 {
			v.done = true
		}
		return y * v.amp * 1.6
	case iRecorder, iDizi, iPan:
		f := v.pitch(t)
		v.ph += f / sndRate
		v.ph -= math.Floor(v.ph)
		p := 2 * math.Pi * v.ph
		switch v.k {
		case iRecorder:
			y = math.Sin(p) + 0.2*math.Sin(2*p) + 0.08*math.Sin(3*p)
		case iDizi:
			y = math.Sin(p) + 0.3*math.Sin(2*p) + 0.15*math.Sin(3*p)*(1+0.5*v.nz.n())
		default:
			y = math.Sin(p) + 0.06*math.Sin(2*p)
		}
		br := map[instK]float64{iRecorder: 0.08, iDizi: 0.12, iPan: 0.3}[v.k]
		y += v.bq.do(v.nz.n()) * br * 4
		y *= v.env(t, 0.04, 0.09)
	case iSynth, iPad, iBrass:
		f := v.pitch(t)
		det := map[instK]float64{iSynth: 1.007, iPad: 1.004, iBrass: 1.002}[v.k]
		v.ph += f / sndRate
		v.ph -= math.Floor(v.ph)
		v.ph2 += f * det / sndRate
		v.ph2 -= math.Floor(v.ph2)
		saw := v.ph*2 - 1 - polyBlep(v.ph, f/sndRate)
		saw2 := v.ph2*2 - 1 - polyBlep(v.ph2, f*det/sndRate)
		switch v.k {
		case iBrass:
			v.bq.set('l', 700+2600*math.Min(1, t/0.09)*math.Exp(-t*1.5)+500, 0.8)
			y = v.bq.do(saw*0.8+saw2*0.4) * v.env(t, 0.05, 0.12)
		case iPad:
			y = v.bq.do(saw*0.5+saw2*0.5) * v.env(t, 0.5, 0.35) * (1 + 0.1*math.Sin(t*2*math.Pi*0.5))
		default:
			y = v.bq.do(saw*0.6+saw2*0.6) * v.env(t, 0.02, 0.15)
		}
		y *= 0.75
	case iShawm, iReed:
		f := v.pitch(t)
		v.ph += f / sndRate
		v.ph -= math.Floor(v.ph)
		saw := v.ph*2 - 1 - polyBlep(v.ph, f/sndRate)
		y = v.bq.do(saw)*0.7 + v.bq2.do(saw)*0.6
		y *= v.env(t, 0.05, 0.08) * 0.8
	case iFiddle, iErhu, iMorin, iDrone:
		f := v.pitch(t)
		v.ph += f / sndRate
		v.ph -= math.Floor(v.ph)
		saw := v.ph*2 - 1 - polyBlep(v.ph, f/sndRate)
		y = v.bq.do(saw)*0.6 + v.bq2.do(saw)*0.5
		a := 0.09
		if v.k == iDrone {
			a = 0.8
			y *= 1 + 0.08*math.Sin(t*2*math.Pi*0.3)
		}
		y *= v.env(t, a, 0.15) * 0.8
	case iBell, iBalafon, dGong:
		if !v.inited {
			v.inited = true
			for i, pr := range v.partials {
				w := 2 * math.Pi * v.f * pr / sndRate
				if pr == 0 || w > math.Pi*0.9 {
					v.partials[i] = 0
					continue
				}
				v.rc[i], v.rs[i] = math.Cos(w), math.Sin(w)
				v.rx[i], v.ry[i] = 0, 1/(1+float64(i))
				v.rd[i] = math.Exp(-1 / (v.partDecay[i] * sndRate))
			}
		}
		for i, pr := range v.partials {
			if pr == 0 {
				continue
			}
			x, yy := v.rx[i], v.ry[i]
			d := v.rd[i]
			v.rx[i] = (x*v.rc[i] - yy*v.rs[i]) * d
			v.ry[i] = (x*v.rs[i] + yy*v.rc[i]) * d
			y += v.rx[i]
		}
		if v.k == iBalafon && t < 0.004 {
			y += v.nz.n() * 0.3
		}
		if v.k == dGong {
			y *= 1 + 0.15*math.Sin(t*2*math.Pi*3)
		}
		lim := v.partDecay[0] * 5
		if v.k == iBell && t > v.dur+0.2 {
			lim = math.Min(lim, v.dur+1.5)
		}
		if t > lim {
			v.done = true
		}
		return y * v.amp
	default:
		if t > v.dur {
			v.done = true
			return 0
		}
		switch v.k {
		case dDum, dTaiko, dDjBass:
			f0 := map[instK]float64{dDum: 95, dTaiko: 62, dDjBass: 80}[v.k]
			f := f0 * (1 + 0.6*math.Exp(-t/0.02))
			v.ph += f / sndRate
			y = math.Sin(2*math.Pi*v.ph)*math.Exp(-t/(v.dur*0.3)) + v.bq.do(v.nz.n())*0.4*math.Exp(-t/0.02)
		case dTablaGe:

			f := 85 * (1 + 0.5*math.Min(1, t/0.25))
			v.ph += f / sndRate
			y = math.Sin(2*math.Pi*v.ph) * math.Exp(-t/0.18)
		case dTablaNa:
			v.ph += 520 / sndRate
			v.ph2 += 1040 / sndRate
			y = (math.Sin(2*math.Pi*v.ph)+0.5*math.Sin(2*math.Pi*v.ph2))*math.Exp(-t/0.1) + v.bq.do(v.nz.n())*0.3*math.Exp(-t/0.01)
		default:
			y = v.bq.do(v.nz.n()) * math.Exp(-t/(v.dur*0.25)) * 1.6
		}
		return y * v.amp
	}
	if t > v.dur+0.4 {
		v.done = true
	}
	return y * v.amp
}

func (v *mvoice) pitch(t float64) float64 {
	f := v.f
	if v.glide != 1 {
		g := math.Min(1, t/0.07)
		f *= v.glide + (1-v.glide)*g
	}
	depth := 0.005
	if v.deep {
		depth = 0.011
	}
	if v.k == iDrone {
		return f
	}
	vib := math.Min(1, math.Max(0, (t-0.18)/0.3))
	return f * (1 + depth*vib*math.Sin(2*math.Pi*5.3*t))
}

func (v *mvoice) env(t, a, r float64) float64 {
	e := math.Min(1, t/a)
	if t > v.dur {
		e *= math.Max(0, 1-(t-v.dur)/r)
	}
	return e
}

func polyBlep(t, dt float64) float64 {
	if t < dt {
		t /= dt
		return t + t - t*t - 1
	}
	if t > 1-dt {
		t = (t - 1) / dt
		return t*t + t + t + 1
	}
	return 0
}

func absi(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

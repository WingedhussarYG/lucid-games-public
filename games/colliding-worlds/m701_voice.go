package main

import (
	"math"
	"strings"
	"sync"
)

type phon struct {
	f        [3]float64
	av, an   float64
	fa, ff   float64
	fq       float64
	dur      float64
	vowel    bool
	nasal    bool
	burstF   float64
	burstA   float64
	stressed bool
}

var vowelF = map[rune][3]float64{
	'a': {760, 1250, 2500}, 'A': {700, 1050, 2450}, 'e': {470, 1850, 2550}, 'E': {600, 1750, 2500},
	'i': {290, 2250, 2950}, 'I': {330, 1650, 2500}, 'o': {450, 850, 2450}, 'O': {580, 900, 2400},
	'u': {320, 820, 2250}, 'U': {400, 1050, 2350}, '@': {520, 1450, 2500}, 'Y': {290, 1750, 2200},
	'Q': {420, 1550, 2300}, 'W': {340, 1350, 2400},
}

type consDef struct {
	f              [3]float64
	av, an, fa, ff float64
	fq, dur        float64
	nasal          bool
	plos           bool
	voiced         bool
	burst          float64
}

var consF = map[rune]consDef{
	'm': {f: [3]float64{260, 1100, 2300}, av: 0.45, dur: 0.07, nasal: true},
	'n': {f: [3]float64{260, 1650, 2600}, av: 0.45, dur: 0.065, nasal: true},
	'N': {f: [3]float64{260, 2050, 2700}, av: 0.4, dur: 0.07, nasal: true},
	'l': {f: [3]float64{360, 1250, 2750}, av: 0.65, dur: 0.06},
	'r': {f: [3]float64{430, 1350, 1850}, av: 0.4, dur: 0.035},
	'R': {f: [3]float64{500, 1200, 2300}, av: 0.35, fa: 0.12, ff: 1100, fq: 1.5, dur: 0.06},
	'w': {f: [3]float64{300, 700, 2200}, av: 0.7, dur: 0.055},
	'j': {f: [3]float64{280, 2250, 2950}, av: 0.7, dur: 0.055},
	's': {f: [3]float64{400, 1700, 2600}, fa: 0.32, ff: 6200, fq: 2, dur: 0.11},
	'z': {f: [3]float64{300, 1700, 2600}, av: 0.3, fa: 0.2, ff: 6000, fq: 2, dur: 0.09},
	'S': {f: [3]float64{400, 1900, 2500}, fa: 0.38, ff: 3000, fq: 1.6, dur: 0.11},
	'Z': {f: [3]float64{300, 1900, 2500}, av: 0.3, fa: 0.25, ff: 3000, fq: 1.6, dur: 0.09},
	'f': {f: [3]float64{400, 1300, 2400}, fa: 0.12, ff: 5000, fq: 0.7, dur: 0.1},
	'v': {f: [3]float64{300, 1300, 2400}, av: 0.35, fa: 0.07, ff: 4500, fq: 0.7, dur: 0.07},
	'x': {f: [3]float64{450, 1500, 2500}, fa: 0.3, ff: 1700, fq: 1.4, dur: 0.1},
	'G': {f: [3]float64{350, 1500, 2500}, av: 0.3, fa: 0.15, ff: 1600, fq: 1.4, dur: 0.07},
	'h': {an: 0.45, dur: 0.07},
	'p': {f: [3]float64{300, 900, 2300}, dur: 0.06, plos: true, burst: 900},
	'b': {f: [3]float64{250, 900, 2300}, dur: 0.05, plos: true, voiced: true, burst: 900},
	't': {f: [3]float64{350, 1800, 2700}, dur: 0.055, plos: true, burst: 4200},
	'd': {f: [3]float64{280, 1800, 2700}, dur: 0.045, plos: true, voiced: true, burst: 3800},
	'k': {f: [3]float64{350, 2100, 2600}, dur: 0.06, plos: true, burst: 2300},
	'g': {f: [3]float64{280, 2100, 2600}, dur: 0.05, plos: true, voiced: true, burst: 2100},
	'q': {dur: 0.05, plos: true},
}

type speaker struct {
	f0, fs  float64
	breath  float64
	rate    float64
	effort0 float64
}

func parsePhon(s string) (out []phon, end byte) {
	end = '.'
	stress := false
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		switch c {
		case '\'':
			stress = true
			continue
		case ' ':
			continue
		case ',':
			out = append(out, phon{dur: 0.12})
			continue
		case '?', '!', '.':
			end = byte(c)
			continue
		case ':':
			if len(out) > 0 {
				out[len(out)-1].dur *= 1.6
			}
			continue
		}
		if f, ok := vowelF[c]; ok {
			d := 0.1
			if stress {
				d = 0.14
			}
			out = append(out, phon{f: f, av: 1, dur: d, vowel: true, stressed: stress})
			stress = false
			continue
		}
		if cd, ok := consF[c]; ok {
			if cd.plos {

				cl := phon{f: cd.f, dur: cd.dur, av: 0}
				if cd.voiced {
					cl.av = 0.12
					cl.f = [3]float64{200, cd.f[1], cd.f[2]}
				}
				if cd.f[0] == 0 {
					cl.f = [3]float64{500, 1500, 2500}
				}
				out = append(out, cl)
				if cd.burst > 0 {
					rel := phon{f: cd.f, dur: 0.02, burstF: cd.burst, burstA: 0.5}
					if !cd.voiced {
						rel.dur, rel.an = 0.045, 0.35
					} else {
						rel.av = 0.5
						rel.burstA = 0.3
					}
					out = append(out, rel)
				}
				continue
			}
			p := phon{f: cd.f, av: cd.av, an: cd.an, fa: cd.fa, ff: cd.ff, fq: cd.fq, dur: cd.dur, nasal: cd.nasal}
			out = append(out, p)
		}
	}

	for i := range out {
		if out[i].f[0] == 0 {
			for j := i + 1; j < len(out); j++ {
				if out[j].vowel {
					out[i].f = out[j].f
					break
				}
			}
			if out[i].f[0] == 0 {
				out[i].f = [3]float64{500, 1500, 2500}
			}
		}
	}
	return
}

func synthVoice(r *srng, text string, sp speaker, effort float64) *Smp {
	ph, end := parsePhon(text)
	if len(ph) == 0 {
		return &Smp{d: []float32{0}, rate: sndRate}
	}
	if end == '!' {
		effort = math.Max(effort, 0.8)
	}
	rate := sp.rate
	if rate == 0 {
		rate = 1
	}
	total := 0.0
	for i := range ph {
		ph[i].dur /= rate
		if end == '!' && ph[i].vowel {
			ph[i].dur *= 1.15
		}
		total += ph[i].dur
	}

	for i := len(ph) - 1; i >= 0; i-- {
		if ph[i].vowel {
			ph[i].dur *= 1.35
			total += ph[i].dur * 0.35 / 1.35
			break
		}
	}
	contour := func(x float64) float64 {
		switch end {
		case '?':
			if x > 0.6 {
				return 0.95 + 0.4*(x-0.6)/0.4
			}
			return 1.02 - 0.1*x
		case '!':
			return 1.25 + 0.15*math.Sin(math.Pi*math.Min(1, x*1.6)) - 0.25*x
		}
		return 1.08 - 0.25*x
	}
	n := int((total + 0.08) * sndRate)
	b := make([]float64, n)
	var r1, r2, r3, r4 reson
	fric := newBQ('b', 4000, 1.5)
	burst := newBQ('b', 2000, 1.5)
	cf := [3]float64{ph[0].f[0], ph[0].f[1], ph[0].f[2]}
	av, an, fa := 0.0, 0.0, 0.0
	kF := 1 - math.Exp(-1/(0.012*sndRate))
	kA := 1 - math.Exp(-1/(0.006*sndRate))
	seg, segT := 0, 0.0
	phase, gprev := 0.0, 0.0
	jit, shim := 0.0, 0.0
	oq := 0.6 - 0.2*effort
	fsc := sp.fs * (1 + 0.08*effort)
	burstLeft := 0
	t := 0.0
	for i := 0; i < n; i++ {
		t = float64(i) / sndRate

		for seg < len(ph) && segT >= ph[seg].dur {
			segT -= ph[seg].dur
			seg++
			if seg < len(ph) && ph[seg].burstF > 0 {
				burst.set('b', ph[seg].burstF*sp.fs, 1.2)
				burstLeft = 529
			}
		}
		var p phon
		if seg < len(ph) {
			p = ph[seg]
		} else {
			p = phon{f: cf}
		}
		segT += 1 / sndRate
		for k := 0; k < 3; k++ {
			tf := p.f[k] * fsc
			if k == 0 && effort > 0 && p.vowel {
				tf *= 1 + 0.18*effort
			}
			cf[k] += kF * (tf - cf[k])
		}
		av += kA * (p.av - av)
		an += kA * (p.an + sp.breath*p.av*0.15 - an)
		fa += kA * (p.fa - fa)
		if p.fa > 0 {
			fric.set('b', p.ff*math.Sqrt(sp.fs), p.fq)
		}

		x := math.Min(1, t/total)
		f0 := sp.f0 * contour(x)
		if p.stressed {
			f0 *= 1.1
		}
		jit += 0.002 * (r.n() - jit)
		f0 *= 1 + jit*3 + 0.004*math.Sin(t*2*math.Pi*5.5)
		phase += f0 / sndRate
		if phase >= 1 {
			phase -= 1
			shim = r.n() * 0.06
		}

		tp, tn := 0.65*oq, 0.35*oq
		g := 0.0
		switch {
		case phase < tp:
			g = 0.5 * (1 - math.Cos(math.Pi*phase/tp))
		case phase < tp+tn:
			g = math.Cos(math.Pi * (phase - tp) / (2 * tn))
		}
		src := (g - gprev) * sndRate / (f0 * 6) * (1 + shim)
		gprev = g
		src = src*av + r.n()*an*0.6
		y := r1.do(src, cf[0], 70*(1+0.4*effort), sndRate)
		y = r2.do(y, cf[1], 95, sndRate)
		y = r3.do(y, cf[2], 140, sndRate)
		y = r4.do(y, 3500*fsc, 250, sndRate)
		if p.nasal {
			y *= 0.55
		}
		y += fric.do(r.n()) * fa
		if burstLeft > 0 {
			y += burst.do(r.n()) * p.burstA * float64(burstLeft) / (0.012 * sndRate)
			burstLeft--
		}
		b[i] = y
	}

	return finish(b, 0.55+0.25*effort)
}

func voiceScream(r *srng, vow string, f0, dur float64) *Smp {
	n := int(dur * sndRate)
	b := make([]float64, n)
	f := vowelF[[]rune(vow)[0]]
	var r1, r2, r3, r4 reson
	phase, gprev := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / sndRate
		x := t / dur

		pf := f0 * (1 + 0.35*math.Min(1, x*8) - 0.55*x*x)
		pf *= 1 + 0.03*math.Sin(t*2*math.Pi*9) + r.n()*0.02
		phase += pf / sndRate
		sub := 1.0
		if phase >= 1 {
			phase -= 1
		}
		if int(t*pf)%2 == 0 {
			sub = 0.85
		}
		oq := 0.42
		tp, tn := 0.65*oq, 0.35*oq
		g := 0.0
		switch {
		case phase < tp:
			g = 0.5 * (1 - math.Cos(math.Pi*phase/tp))
		case phase < tp+tn:
			g = math.Cos(math.Pi * (phase - tp) / (2 * tn))
		}
		src := (g-gprev)*sndRate/(pf*6)*sub + r.n()*0.12
		gprev = g
		e := math.Min(1, t/0.03) * (1 - x*x)
		y := r1.do(src, f[0]*1.2, 110, sndRate)
		y = r2.do(y, f[1]*1.05, 130, sndRate)
		y = r3.do(y, f[2], 180, sndRate)
		y = r4.do(y, 3600, 300, sndRate)
		b[i] = y * e
	}
	return finish(b, 0.7)
}

func voiceChoir(r *srng, notes []float64, dur float64, bright bool) *Smp {
	n := int(dur * sndRate)
	b := make([]float64, n)
	for vi, f0 := range notes {
		var r1, r2, r3 reson
		phase, gprev := r.f(), 0.0
		vr := r.rng(4.5, 5.5)
		for i := 0; i < n; i++ {
			t := float64(i) / sndRate
			x := t / dur
			pf := f0 * (1 + 0.006*math.Sin(2*math.Pi*vr*t+float64(vi)))
			phase += pf / sndRate
			if phase >= 1 {
				phase -= 1
			}
			tp, tn := 0.39, 0.21
			g := 0.0
			switch {
			case phase < tp:
				g = 0.5 * (1 - math.Cos(math.Pi*phase/tp))
			case phase < tp+tn:
				g = math.Cos(math.Pi * (phase - tp) / (2 * tn))
			}
			src := (g - gprev) * sndRate / (pf * 6)
			gprev = g

			f1 := 760 - 300*x
			f2 := 1250 - 400*x
			if bright {
				f1, f2 = 700, 1300+300*x
			}
			y := r1.do(src, f1, 90, sndRate)
			y = r2.do(y, f2, 110, sndRate)
			y = r3.do(y, 2600, 160, sndRate)
			e := math.Min(1, t/0.35) * math.Min(1, (dur-t)/0.4)
			b[i] += y * e
		}
	}
	return finish(reverbTail(b, 0.6, 0.7), 0.4)
}

type lines struct{ sel, mov, atk []string }

var langLines = map[string]lines{
	"ko": {[]string{"baN'wi hwa'gin.", "jOn'lak dE'gi."}, []string{"ko'gEro i'doN.", "kaN@l kOn'nOnda."}, []string{"tS@k'mjOn Om'ho.", "ko'dZi hwak'po."}},
	"en": {[]string{"'sek tor 'fri:.", "'li:s niN ni:r."}, []string{"'tek Ð@ 'nar o: pa:T.", "'ko:rs iz 'set."}, []string{"'ho:ld Ð@ 'kros iN.", "'mark Ð@ 'ridZ."}},
	"de": {[]string{"'pOst@n 'b@rait.", "'vax@ 'mEld@t."}, []string{"'vEk izt 'frai.", "'tsu:m 'pas."}, []string{"'halt@n di: 'li:ni@.", "'sIx@rt dEn 'VEk."}},
	"es": {[]string{"'pu:Esto 'listo.", "'mi:ro El pa'sa:xE."}, []string{"'si:go la 'ruta.", "'po:r El 'paso."}, []string{"ku'brir El 'flu:Nko.", "mar'kar la 'loma."}},
	"fr": {[]string{"'pOst la'ku:t.", "'zy:n de'ga:Ze."}, []string{"'pas pa:r la 'krEt.", "'rut va'li:de."}, []string{"'gar de l@ 'pas.", "ku'vri:r la 'ri:v."}},
	"ja": {[]string{"'koko o 'miru.", "'junbi ga 'dekita."}, []string{"'saka o 'noboru.", "'mitSi o 'erabu."}, []string{"'hasi o 'mamoru.", "'mine o 'osaeru."}},
	"zh": {[]string{"'kHan 'tS@ li.", "'i tSin 'tSwEn pei."}, []string{"'jEn 'lu tSien tSin.", "'tS@ pien 'ke i."}, []string{"'Sou 'tSu lu kHou.", "'piao tSi 'San ji:."}},
}
var speakers = []speaker{
	{f0: 112, fs: 1, breath: 0.05, rate: 1},
	{f0: 128, fs: 1.03, breath: 0.08, rate: 1.05},
	{f0: 100, fs: 0.96, breath: 0.04, rate: 0.95},
	{f0: 138, fs: 1.05, breath: 0.12, rate: 1.05},
	{f0: 95, fs: 0.95, breath: 0.03, rate: 0.85},
	{f0: 104, fs: 0.98, breath: 0.15, rate: 0.8},
}

type voiceKey struct {
	lang      string
	line, idx int
	spk       int
}

var voiceCache = struct {
	sync.Mutex
	m map[voiceKey]*Smp
}{m: map[voiceKey]*Smp{}}

func voiceLine(civ string, line, pick, spk int) *Smp {
	if c := GD.CivByKey[civ]; c != nil && c.SF != nil {
		return sfVoiceLine(c.SF, line, pick, spk)
	}
	lang := curLang
	if _, ok := langLines[lang]; !ok {
		lang = "en"
	}
	ls := langLines[lang]
	list := [][]string{ls.sel, ls.mov, ls.atk}[line]
	if len(list) == 0 {
		return nil
	}
	k := voiceKey{lang, line, pick % len(list), spk}
	voiceCache.Lock()
	s := voiceCache.m[k]
	voiceCache.Unlock()
	if s != nil {
		return s
	}
	sp := speakers[spk%len(speakers)]
	text := list[k.idx]
	if line == 2 && !strings.HasSuffix(text, "!") {
		text += "!"
	}
	s = synthVoice(newSrng(len(text)*31+spk*7+line), text, sp, ternF(line == 2, 0.8, 0.15))
	voiceCache.Lock()
	voiceCache.m[k] = s
	voiceCache.Unlock()
	return s
}

func prewarmVoices(civ string) {
	if orchVoices(orchLang(civ)) {
		return // 녹음된 대사가 있으면 미리 합성하지 않는다
	}
	if c := GD.CivByKey[civ]; c != nil && c.SF != nil {
		for spk := range speakers {
			for line := 0; line < 3; line++ {
				for i := 0; i < 3; i++ {
					sfVoiceLine(c.SF, line, i, spk)
				}
			}
		}
		return
	}
	lang := curLang
	ls := langLines[lang]
	for spk := range speakers {
		for line, list := range [][]string{ls.sel, ls.mov, ls.atk} {
			for i := range list {
				voiceLine(civ, line, i, spk)
			}
		}
	}
}

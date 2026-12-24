package main

import (
	"math"
	"strings"
	"sync"
)

// 음성 합성: 성대 떨림(로젠버그 펄스) + 포먼트 공명기 넷으로 사람 목소리를 흉내 낸다.
// 문명마다 그 시대·지역 말로 "예?", "알겠습니다", "공격!" 같은 짧은 말을 한다(녹음 없이 합성).
//
// 발음 기호(로마자 근사): 모음 a A e E i I o O u U @ Y(ü) Q(ø) W(ㅡ)
// 자음 p b t d k g q(성문 닫힘) f v s z S(sh) Z(zh) x(kh) G h m n N(ng) l r R w j
// ' 다음 모음에 강세, : 긴 모음, , 쉼, 끝의 ? 올림 ! 외침

type phon struct {
	f        [3]float64
	av, an   float64 // 유성음 세기, 기식 잡음
	fa, ff   float64 // 마찰음 세기·중심 주파수
	fq       float64
	dur      float64
	vowel    bool
	nasal    bool
	burstF   float64 // 파열 주파수(0이면 없음)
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
	f0, fs  float64 // 기본 높이, 포먼트 배율(여자 목소리일수록 크다)
	breath  float64
	rate    float64 // 말 빠르기(1 보통)
	effort0 float64
}

// parsePhon: 발음 문자열을 소리 단위로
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
				// 닫힘(유성이면 낮은 떨림) + 파열·기식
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
	// h·파열 기식은 뒤 모음의 포먼트를 쓴다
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

// synthVoice: 발음 문자열을 목소리로. contour는 말 전체 위치(0~1)에 따른 높이 배율.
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
	// 끝 모음은 조금 길게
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
		// 지금 소리 단위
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
		// 높이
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
		// 로젠버그 펄스의 미분(성문 흐름 변화)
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
	// 음량 올림(외침일수록 크게)
	return finish(b, 0.55+0.25*effort)
}

// voiceScream: 쓰러지며 지르는 외마디
func voiceScream(r *srng, vow string, f0, dur float64) *Smp {
	n := int(dur * sndRate)
	b := make([]float64, n)
	f := vowelF[[]rune(vow)[0]]
	var r1, r2, r3, r4 reson
	phase, gprev := 0.0, 0.0
	for i := 0; i < n; i++ {
		t := float64(i) / sndRate
		x := t / dur
		// 확 올라갔다가 힘이 빠지며 떨어진다
		pf := f0 * (1 + 0.35*math.Min(1, x*8) - 0.55*x*x)
		pf *= 1 + 0.03*math.Sin(t*2*math.Pi*9) + r.n()*0.02
		phase += pf / sndRate
		sub := 1.0
		if phase >= 1 {
			phase -= 1
		}
		if int(t*pf)%2 == 0 {
			sub = 0.85 // 거친 목소리(반 배음)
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

// voiceChoir: 여러 사람이 함께 부르는 '아-오'(성직자)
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
			// '아'에서 '오'로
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

// ---- 문명별 말 ----

type lines struct{ sel, mov, atk []string }

// 각 말은 그 지역 말의 흔한 대답·구령을 로마자로 옮긴 것
var langLines = map[string]lines{
	"en":  {[]string{"'jEs?", "mi 'lOrd?", "'a:i?"}, []string{"'a:i.", "a'nOn.", "'a:i, 'sEr."}, []string{"tu 'armz!", "'tSardZ!"}},
	"ang": {[]string{"ge'a:?", "'hwet?", "'hla:ford?"}, []string{"ge'a:.", "'sva:.", "ic 'fare."}, []string{"'feohtaT!", "'ut!"}},
	"ga":  {[]string{"'Sax?", "'ha:?"}, []string{"'ha:.", "'Sax, 'Sax."}, []string{"a'bu:!", "'tiugi!"}},
	"fr":  {[]string{"'wi?", "mO'sir?", "sir'e?"}, []string{"'wi.", "da'kOr.", "a'lOns."}, []string{"mOn'Zwa!", "a la'tak!"}},
	"frm": {[]string{"'wE?", "mO'sir?"}, []string{"'wE, sir.", "a'lOns."}, []string{"bur'gOnj!", "mOn'Zwa!"}},
	"de":  {[]string{"'ja:?", "'hEr?"}, []string{"ja'vo:l.", "'gu:t."}, []string{"'aNgrif!", "'fOrvErts!"}},
	"got": {[]string{"'ja?", "'frauja?"}, []string{"'ja.", "'sva."}, []string{"'framis!", "'vigan!"}},
	"non": {[]string{"'ja:?", "'hvat?"}, []string{"'ja:.", "'gOt."}, []string{"'o:Dinn!", "'fram!"}},
	"es":  {[]string{"'si?", "se'NjOr?"}, []string{"'si.", "ba'mOs."}, []string{"san'tjago!", "a'take!"}},
	"pt":  {[]string{"'sim?", "se'NjOr?"}, []string{"'sim.", "va'mus."}, []string{"sau 'ZOrZe!", "a'taki!"}},
	"it":  {[]string{"'si?", "si'NjOre?"}, []string{"'si.", "an'djamo."}, []string{"a'vanti!", "al'lattakko!"}},
	"scn": {[]string{"'si?", "'sinja?"}, []string{"'si.", "'jamu."}, []string{"a'vanti!", "'avanti 'tutti!"}},
	"gr":  {[]string{"'ne?", "'kirje?"}, []string{"'ne.", "'malista."}, []string{"'nika!", "e'brOs!"}},
	"la":  {[]string{"'ita?", "'domine?"}, []string{"'ita.", "'fiat."}, []string{"ad 'arma!", "pro 'ro:ma!"}},
	"tr":  {[]string{"e'vEt?", "e'fEndim?"}, []string{"ta'mam.", "pE'ki."}, []string{"hy'dZum!", "'allah 'allah!"}},
	"ar":  {[]string{"'naQam?", "'sajjidi:?"}, []string{"'naQam.", "'hasanan."}, []string{"i'la l a'ma:m!", "hu'dZu:m!"}},
	"ber": {[]string{"'ih?", "'amGar?"}, []string{"'ih.", "'waxxa."}, []string{"'zdat!", "hu'dZu:m!"}},
	"fa":  {[]string{"'bale?", "'qorbAn?"}, []string{"'tSaSm.", "'bale."}, []string{"'hamle!", "be 'piS!"}},
	"mn":  {[]string{"'za?", "'tijm?"}, []string{"'za.", "'tijm, 'tijm."}, []string{"u'ragS!", "'hurai!"}},
	"hun": {[]string{"'aj?", "'ja?"}, []string{"'ja.", "'tSu."}, []string{"'hura!", "'alGa!"}},
	"cum": {[]string{"'ija?", "'xan?"}, []string{"'ija.", "'jaxSi."}, []string{"'alGa!", "'hura!"}},
	"tt":  {[]string{"'ejE?", "'xan?"}, []string{"'jarar.", "'ejE."}, []string{"'alGa!", "'hurra!"}},
	"zh":  {[]string{"'Si?", "'tsai?"}, []string{"'xau.", "'dZun 'miN."}, []string{"'Sa!", "'tSoN a!"}},
	// 금(여진): 복원 만주어(문어 만주어 발음: e=ə, j=tʃ, h=x, t=tʰ). ai 무엇, ejen 주인, hese 명령, bi ubade bi 여기 있습니다 /
	// je 예(분부대로), inu 그렇습니다, uthai genembi 곧 갑니다, ombi 좋습니다 / afa 쳐라, gida 무찔러라, ibe 나아가라, wa 베어라
	"jur": {[]string{"'ai?", "'@tS@n?", "'x@s@?", "'bi 'ubad@ 'bi."}, []string{"'tS@.", "'inu.", "'uthai 'g@n@mbi.", "'Ombi."}, []string{"'afa!", "'gida!", "'ib@!", "'wa!"}},
	// 요(거란): 현대 할하 몽골어. Юу вэ? 무엇입니까, Ноёноо? 나리, Тушаал уу? 명령입니까, Би байна 여기 있습니다 /
	// За 네, Ойлголоо 알았습니다, Явлаа 갑니다, Тэгье 그리하지요 / Урагшаа! 앞으로, Дайр! 쳐라, Хурай! 만세, Цохи! 때려라
	"kh":  {[]string{"'jU: w@?", "nO'jOnO:?", "'tUSa:l U:?", "'bi 'bE:n."}, []string{"'tsa.", "'OjlGOlO:.", "'jawla:.", "'tegj@."}, []string{"'UragSa:!", "'dE:r!", "'xUrE:!", "'tsOxi!"}},
	"ja":  {[]string{"'hai?", "go'jo:?"}, []string{"'hai.", "So:'tSi."}, []string{"ka'kare!", "'tOtsugeki!"}},
	"ko":  {[]string{"'ne?", "'je?"}, []string{"'je.", "'al'gEs'sWmnida."}, []string{"tol'gjEk!", "koN'gjEk!"}},
	"vi":  {[]string{"'vAN?", "'zA?"}, []string{"'vAN.", "'tuan 'lEN."}, []string{"'suN 'foN!", "'tiEn 'lEn!"}},
	"km":  {[]string{"'ba:t?", "'lO:k?"}, []string{"'ba:t.", "'jOl."}, []string{"'vaj!", "'tiw 'muk!"}},
	"my":  {[]string{"'ho?", "'xinbja?"}, []string{"'ho'ke.", "'kauN'bi."}, []string{"'tai!", "'Se 'tou!"}},
	"ms":  {[]string{"'ja?", "'tuan?"}, []string{"'baik.", "'ja, 'tuan."}, []string{"'se'raN!", "a'muk!"}},
	"hi":  {[]string{"'dZi?", "hu'kum?"}, []string{"'dZi 'ha:N.", "'tSalo."}, []string{"'hamla!", "'ma:ro!"}},
	"bn":  {[]string{"'ha:?", "'hudZur?"}, []string{"'atSa.", "'tSOlo."}, []string{"a'kromon!", "'ma:ro!"}},
	"ta":  {[]string{"'a:ma?", "'sari?"}, []string{"'sari.", "'po:la:m."}, []string{"'ta:kku!", "mun'ne:ru!"}},
	"gu":  {[]string{"'ha:?", "'dZi?"}, []string{"'bhale.", "'tSalo."}, []string{"'humlo!", "'a:gal!"}},
	"am":  {[]string{"'awo?", "'geta?"}, []string{"'iSi.", "'awo."}, []string{"'tIkat!", "'wede 'fit!"}},
	"bm":  {[]string{"'awO?", "'mansa?"}, []string{"'ajiwa.", "'awO."}, []string{"'kElE!", "'bOli!"}},
	"nah": {[]string{"'kE:mah?", "tla'to:ka?"}, []string{"'kE:mah.", "'ma: ti'jauh."}, []string{"'ja:o!", "'ma: ti'jao!"}},
	"myn": {[]string{"'haqa?", "'jum?"}, []string{"'be:joq.", "'haqa."}, []string{"ba'tel!", "'koOx!"}},
	"qu":  {[]string{"'ari?", "'apu?"}, []string{"'ari.", "'haku."}, []string{"'maqaj!", "'haku!"}},
	"arn": {[]string{"'maj?", "'lONko?"}, []string{"'maj.", "a'mutui."}, []string{"'weitSan!", "'marri!"}},
	"chb": {[]string{"'ja?", "'zipa?"}, []string{"'ja.", "'tSa."}, []string{"'hu:!", "'zipa!"}},
	"tpw": {[]string{"'pa?", "tu'baba?"}, []string{"'pa.", "ja'sO."}, []string{"jaZu'ka!", "'eju!"}},
	"hu":  {[]string{"i'gEn?", "u'ram?"}, []string{"i'gEn.", "'rEndbEn."}, []string{"'hajra:!", "ro'hamra!"}},
	"ru":  {[]string{"'da?", "'kna:Ze?"}, []string{"'da.", "'sluSajus."}, []string{"u'ra!", "fpe'rjOt!"}},
	"bg":  {[]string{"'da?", "gOspo'darju?"}, []string{"'da.", "'dobre."}, []string{"na'pred!", "u'ra!"}},
	"pl":  {[]string{"'tak?", "'panje?"}, []string{"'tak.", "'dObZe."}, []string{"na'pSut!", "'bij!"}},
	"cs":  {[]string{"'ano?", "'pane?"}, []string{"'ano.", "'dObZe."}, []string{"'bijte je!", "'fpZet!"}},
	"lt":  {[]string{"'taip?", "kuni'gaikSti?"}, []string{"'taip.", "ge'rai."}, []string{"pir'mIn!", "'pulti!"}},
	"hy":  {[]string{"'ajo?", "'ter?"}, []string{"'lav.", "'ajo."}, []string{"a'radZ!", "har'dzak!"}},
	"ka":  {[]string{"'diax?", "'batono?"}, []string{"'kargi.", "'diax."}, []string{"'tsin!", "Se'utiet!"}},
	// 고대어(복원 발음 근사)
	"grc": {[]string{"'nai?", "o: 'despota?"}, []string{"'nai.", "'eu."}, []string{"ala'lai!", "'embale!"}},
	"peo": {[]string{"'a:m?", "xSa:'jasija?"}, []string{"'a:m.", "'naibam."}, []string{"'hamaranam!", "'frasam!"}},
	"egy": {[]string{"'ija?", "'nebi?"}, []string{"'nefer.", "'ija."}, []string{"'aha!", "'imen!"}},
	"akk": {[]string{"'anna?", "'be:li:?"}, []string{"'anna.", "'damqu."}, []string{"'qablu!", "'alik!"}},
	"sux": {[]string{"'he:?", "lu'gal?"}, []string{"'he:.", "'sa:."}, []string{"'me!", "'gin!"}},
	"hit": {[]string{"'a:?", "iS'ha:mi?"}, []string{"'a:Su.", "'a:."}, []string{"'zahhija!", "'pa:i!"}},
	"phn": {[]string{"'ken?", "a'doni?"}, []string{"'ken.", "'to:b."}, []string{"'milxama!", "'ba:al!"}},
	"arc": {[]string{"'en?", "'ma:ri?"}, []string{"'en.", "'ta:b."}, []string{"'qra:b!", "'zil!"}},
	"sa":  {[]string{"'a:m?", "'deva?"}, []string{"'tatha:stu.", "'a:m."}, []string{"'jaja!", "pra'harata!"}},
	// 현대 태국어의 짧은 명령 응답. 합성 발음은 성조를 완전히 재현하지 못한다.
	"th": {[]string{"khrap?", "wa: 'ngai?"}, []string{"dai 'khrap.", "kamlang 'pai."}, []string{"buk!", "'co:mti:!"}},
}

var civLang = map[string]string{
	"england": "en", "heptarchy": "ang", "gaels": "ga", "francia": "fr", "burgundy": "frm", "reich": "de",
	"gothia": "got", "norse": "non", "denmark": "non", "rusnorse": "non", "castile": "es", "portugal": "pt",
	"comuni": "it", "sicily": "scn", "eastrome": "gr", "roma": "la", "osman": "tr", "caliphate": "ar",
	"maghreb": "ber", "eranshahr": "fa", "ulus": "mn", "hunnic": "hun", "kipchaks": "cum", "timurid": "tt",
	"zhongyuan": "zh", "shuhan": "zh", "caowei": "zh", "dongwu": "zh", "jurchen_jin": "jur", "khitan_liao": "kh", "nihon": "ja",
	"haedong": "ko", "daiviet": "vi", "angkor_realm": "km", "irrawaddy": "my", "nusantara": "ms", "hindsultan": "hi",
	"bengal": "bn", "tamil": "ta", "rajput": "gu", "abyssinia": "am", "manden": "bm", "mexica": "nah",
	"maya_cities": "myn", "tawantin": "qu", "arauco": "arn", "zipa": "chb", "tupinamba": "tpw", "hungary": "hu",
	"slavia": "ru", "bulgaria": "bg", "poland": "pl", "bohemia": "cs", "lithuania": "lt", "armenia": "hy",
	"georgia": "ka", "siam_realm": "th",
	// 고대 문명
	"athens": "grc", "lakedaimon": "grc", "makedon": "grc", "hellas": "grc", "knossos": "grc", "thracia": "grc",
	"achaemenid": "peo", "AncPersians": "peo", "kemet": "egy", "ashur": "akk", "babylon": "akk",
	"sumer": "sux", "hatti": "hit", "carthage": "phn", "phoenicia": "phn", "palmyra": "arc",
	"paurava": "sa", "yinshang": "zh", "gojoseon": "ko", "yamato_court": "ja", "aulac": "vi",
}

// 목소리 종류: 0~2 병사, 3 주민, 4 왕·지휘관, 5 성직자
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

// voiceLine: 문명·말 종류(0 고르기 1 이동 2 공격)·목소리로 대사 하나를 만든다(한 번 만들면 기억).
func voiceLine(civ string, line, pick, spk int) *Smp {
	lang := civLang[civ]
	if lang == "" {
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
	if lang == "th" {
		s = thaiVoice52(line, k.idx)
	}
	if s == nil {
		s = synthVoice(newSrng(len(text)*31+spk*7+line), text, sp, ternF(line == 2, 0.8, 0.15))
	}
	voiceCache.Lock()
	voiceCache.m[k] = s
	voiceCache.Unlock()
	return s
}

// prewarmVoices: 내 문명의 대사를 미리 만든다(처음 고를 때 끊기지 않게).
func prewarmVoices(civ string) {
	if orchVoices(orchLang(civ)) {
		return // 녹음된 대사가 있으면 미리 합성하지 않는다
	}
	lang := civLang[civ]
	ls := langLines[lang]
	for spk := range speakers {
		for line, list := range [][]string{ls.sel, ls.mov, ls.atk} {
			for i := range list {
				voiceLine(civ, line, i, spk)
			}
		}
	}
}

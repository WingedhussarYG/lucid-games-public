package main

import "math"

// 소리 합성: 효과음·음성·음악을 모두 실행할 때 수식으로 만든다(소리 파일이 없어 용량을 거의 차지하지 않는다).
// 효과음은 처음 한 번 만들어 메모리에 두고, 재생할 때 높낮이를 조금씩 흔들어 같은 소리가 반복돼도 덜 어색하게 한다.

const sndRate = 44100.0

// ---- 난수(소리 전용, 게임 진행과 무관) ----

type srng struct{ s uint32 }

func newSrng(seed int) *srng { return &srng{uint32(seed)*2654435761 + 12345} }

func (r *srng) u() uint32 {
	r.s ^= r.s << 13
	r.s ^= r.s >> 17
	r.s ^= r.s << 5
	return r.s
}

// f: [0,1)
func (r *srng) f() float64 { return float64(r.u()>>8) / (1 << 24) }

// n: [-1,1)
func (r *srng) n() float64 { return r.f()*2 - 1 }

func (r *srng) rng(a, b float64) float64 { return a + (b-a)*r.f() }

// ---- 필터 ----

// biquad: RBJ 쿡북 필터(전치 직접형 II)
type biquad struct{ b0, b1, b2, a1, a2, z1, z2 float64 }

func newBQ(kind byte, f, q float64) biquad {
	var b biquad
	b.set(kind, f, q)
	return b
}

func (b *biquad) set(kind byte, f, q float64) {
	f = math.Max(10, math.Min(f, sndRate*0.45))
	w := 2 * math.Pi * f / sndRate
	cw, sw := math.Cos(w), math.Sin(w)
	al := sw / (2 * q)
	var b0, b1, b2 float64
	switch kind {
	case 'l':
		b0, b1, b2 = (1-cw)/2, 1-cw, (1-cw)/2
	case 'h':
		b0, b1, b2 = (1+cw)/2, -(1 + cw), (1+cw)/2
	default: // 'b' 띠 통과(최고점 0dB)
		b0, b1, b2 = al, 0, -al
	}
	a0 := 1 + al
	b.b0, b.b1, b.b2, b.a1, b.a2 = b0/a0, b1/a0, b2/a0, -2*cw/a0, (1-al)/a0
}

func (b *biquad) do(x float64) float64 {
	y := b.b0*x + b.z1
	b.z1 = b.b1*x - b.a1*y + b.z2
	b.z2 = b.b2*x - b.a2*y
	return y
}

// onepole: 한 극 저역 통과
type onepole struct{ a, y float64 }

func lp1(f float64) onepole { return onepole{a: 1 - math.Exp(-2*math.Pi*f/sndRate)} }

func (o *onepole) do(x float64) float64 {
	o.y += o.a * (x - o.y)
	return o.y
}

// reson: 포먼트용 두 극 공명기(주파수를 매 표본 바꿀 수 있다)
type reson struct{ y1, y2 float64 }

func (r *reson) do(x, f, bw, rate float64) float64 {
	c := -math.Exp(-2 * math.Pi * bw / rate)
	b := 2 * math.Exp(-math.Pi*bw/rate) * math.Cos(2*math.Pi*f/rate)
	a := 1 - b - c
	y := a*x + b*r.y1 + c*r.y2
	r.y2, r.y1 = r.y1, y
	return y
}

// ---- 소리 조각 ----

type Smp struct {
	d    []float32
	rate float64 // 표본률(재생할 때 맞춘다)
}

func mkbuf(sec float64) []float64 { return make([]float64, int(sec*sndRate)) }

// finish: 최고 음량을 peak로 맞추고 끝을 부드럽게 줄인다.
func finish(b []float64, peak float64) *Smp {
	mx := 1e-9
	for _, v := range b {
		mx = math.Max(mx, math.Abs(v))
	}
	n := len(b)
	fade := min(n/4, int(0.01*sndRate))
	out := make([]float32, n)
	for i, v := range b {
		g := peak / mx
		if i > n-fade {
			g *= float64(n-i) / float64(fade)
		}
		out[i] = float32(v * g)
	}
	return &Smp{d: out, rate: sndRate}
}

func expd(t, tau float64) float64 { return math.Exp(-t / tau) }

// att: 짧은 올림 뒤 지수 감쇠
func att(t, a, tau float64) float64 {
	if t < a {
		return t / a
	}
	return math.Exp(-(t - a) / tau)
}

// addNoiseBurst: 띠 통과 잡음 한 덩이
func addNoiseBurst(b []float64, r *srng, t0, dur, f, q, amp, tau float64) {
	bq := newBQ('b', f, q)
	s := int(t0 * sndRate)
	n := int(dur * sndRate)
	for i := 0; i < n && s+i < len(b); i++ {
		t := float64(i) / sndRate
		b[s+i] += bq.do(r.n()) * amp * att(t, 0.002, tau)
	}
}

// addTone: 감쇠하는 사인(주파수가 f0에서 f1로 미끄러진다)
func addTone(b []float64, t0, dur, f0, f1, amp, tau float64) {
	s := int(t0 * sndRate)
	n := int(dur * sndRate)
	ph := 0.0
	for i := 0; i < n && s+i < len(b); i++ {
		t := float64(i) / sndRate
		f := f0 + (f1-f0)*math.Min(1, t/dur)
		ph += 2 * math.Pi * f / sndRate
		b[s+i] += math.Sin(ph) * amp * att(t, 0.001, tau)
	}
}

// addPartials: 쇠붙이처럼 어긋난 배음들
func addPartials(b []float64, r *srng, t0, base float64, ratios []float64, amp, tau float64) {
	s := int(t0 * sndRate)
	for k, ra := range ratios {
		f := base * ra * (1 + r.n()*0.01)
		if f > sndRate*0.45 {
			continue
		}
		a := amp / (1 + float64(k)*0.6)
		tk := tau / (1 + float64(k)*0.35)
		ph := r.f() * 6.28
		n := int(tk * 6 * sndRate)
		for i := 0; i < n && s+i < len(b); i++ {
			t := float64(i) / sndRate
			b[s+i] += math.Sin(ph+2*math.Pi*f*t) * a * att(t, 0.0008, tk)
		}
	}
}

// addGrains: 부스러기·자갈 소리(짧은 딸깍임 여러 개)
func addGrains(b []float64, r *srng, t0, t1 float64, n int, f0, f1, amp float64) {
	for i := 0; i < n; i++ {
		t := t0 + (t1-t0)*math.Pow(r.f(), 1.6)
		f := r.rng(f0, f1)
		k := amp * r.rng(0.3, 1) * (1 - 0.6*(t-t0)/(t1-t0+1e-9))
		addNoiseBurst(b, r, t, 0.03, f, 3, k, 0.006)
	}
}

// ks: 카플러스-스트롱 뜯는 줄
func ksPluck(b []float64, r *srng, t0, f, amp, decay, bright, dur float64) {
	n := int(sndRate / f)
	if n < 2 {
		return
	}
	buf := make([]float64, n)
	lp := 0.0
	for i := range buf {
		lp += bright * (r.n() - lp)
		buf[i] = lp
	}
	s := int(t0 * sndRate)
	m := int(dur * sndRate)
	j := 0
	for i := 0; i < m && s+i < len(b); i++ {
		nx := (j + 1) % n
		v := buf[j]
		buf[j] = (buf[j] + buf[nx]) * 0.5 * decay
		b[s+i] += v * amp
		j = nx
	}
}

// reverbTail: 짧은 울림(빗질 필터 넷)
func reverbTail(b []float64, mix, fb float64) []float64 {
	ds := []int{1116, 1188, 1277, 1356}
	out := make([]float64, len(b)+int(0.6*sndRate))
	copy(out, b)
	for _, d := range ds {
		buf := make([]float64, d)
		lp := 0.0
		for i := range out {
			x := 0.0
			if i < len(b) {
				x = b[i]
			}
			y := buf[i%d]
			lp += 0.4 * (y - lp)
			buf[i%d] = x + lp*fb
			out[i] += y * mix / 4
		}
	}
	return out
}

// ---- 효과음 종류 ----

type SndK uint8

const (
	sNone SndK = iota
	sSword
	sBlunt
	sStab
	sBow
	sXbow
	sArrowHit
	sArrowWood
	sGun
	sCannon
	sCatapult
	sRocket
	sScorpion
	sImpact
	sExplode
	sBldHit
	sCollapse
	sScream
	sHorseDie
	sCamelDie
	sElephant
	sShipSink
	sSiegeBreak
	sHammer
	sChop
	sMine
	sFarm
	sForage
	sSplash
	sSheep
	sCoins
	sBell
	sHorn
	sFanfare
	sChime
	sTrain
	sBuilt
	sClick
	sChant
	sConvert
	sFire
	sVictory
	sDefeat
	sRelic
	sError
	sAnvil
	sSnort
	sGull
	sCreak
	sDoor
	sMillCreak
	sWolf
	sLaser // 광선총(1편 치트 우주병·로봇)
	sVoice // 유닛 대사(값은 따로)
	numSndK
)

// 효과음 묶음: 종류마다 변형 몇 개
type sfxBank struct{ v [numSndK][]*Smp }

var sfx *sfxBank

func buildSfx() *sfxBank {
	bk := &sfxBank{}
	gen := func(k SndK, n int, f func(r *srng, i int) *Smp) {
		for i := 0; i < n; i++ {
			bk.v[k] = append(bk.v[k], f(newSrng(int(k)*131+i*17+7), i))
		}
	}
	gen(sSword, 4, genSword)
	gen(sBlunt, 3, genBlunt)
	gen(sStab, 3, genStab)
	gen(sBow, 3, genBow)
	gen(sXbow, 2, genXbow)
	gen(sArrowHit, 3, genArrowHit)
	gen(sArrowWood, 3, genArrowWood)
	gen(sGun, 2, func(r *srng, i int) *Smp { return genBoom(r, 0.55, 140, 0.8) })
	gen(sCannon, 2, func(r *srng, i int) *Smp { return genBoom(r, 1.4, 70, 1) })
	gen(sExplode, 2, func(r *srng, i int) *Smp { return genBoom(r, 1.8, 50, 1) })
	gen(sCatapult, 2, genCatapult)
	gen(sRocket, 3, genRocket)
	gen(sLaser, 2, genLaser)
	gen(sScorpion, 2, genScorpion)
	gen(sImpact, 3, genImpact)
	gen(sBldHit, 3, genBldHit)
	gen(sCollapse, 2, genCollapse)
	gen(sScream, 6, genScream)
	gen(sHorseDie, 2, genHorse)
	gen(sCamelDie, 2, genCamel)
	gen(sElephant, 2, genElephant)
	gen(sShipSink, 2, genShipSink)
	gen(sSiegeBreak, 2, genSiegeBreak)
	gen(sHammer, 3, genHammer)
	gen(sChop, 3, genChop)
	gen(sMine, 3, genMine)
	gen(sFarm, 2, genFarm)
	gen(sForage, 2, genForage)
	gen(sSplash, 3, genSplash)
	gen(sSheep, 2, genSheep)
	gen(sCoins, 2, genCoins)
	gen(sBell, 1, genBell)
	gen(sHorn, 1, genHorn)
	gen(sFanfare, 1, genFanfare)
	gen(sChime, 1, genChime)
	gen(sTrain, 1, genTrain)
	gen(sBuilt, 1, genBuilt)
	gen(sClick, 1, genClick)
	gen(sChant, 1, genChant)
	gen(sConvert, 1, genConvert)
	gen(sFire, 2, genFire)
	gen(sVictory, 1, genVictory)
	gen(sDefeat, 1, genDefeat)
	gen(sRelic, 1, genRelic)
	gen(sError, 1, genError)
	gen(sAnvil, 2, genAnvil)
	gen(sSnort, 2, genSnort)
	gen(sGull, 2, genGull)
	gen(sCreak, 2, genCreak)
	gen(sDoor, 1, genDoor)
	gen(sMillCreak, 1, genMillCreak)
	gen(sWolf, 1, genWolf)
	return bk
}

// ---- 전투 ----

func genSword(r *srng, i int) *Smp {
	b := mkbuf(0.5)
	base := r.rng(1500, 2600)
	addPartials(b, r, 0, base, []float64{1, 1.47, 2.09, 2.56, 3.41, 4.13}, 0.6, 0.09)
	addNoiseBurst(b, r, 0, 0.05, 4500, 0.8, 0.9, 0.012)
	addTone(b, 0, 0.1, 260, 180, 0.35, 0.03)
	if i%2 == 1 { // 두 번 부딪힘
		addPartials(b, r, 0.07, base*1.13, []float64{1, 1.52, 2.3, 3.1}, 0.35, 0.06)
	}
	return finish(b, 0.8)
}

func genBlunt(r *srng, i int) *Smp {
	b := mkbuf(0.3)
	addTone(b, 0, 0.2, r.rng(130, 180), 70, 1, 0.05)
	addNoiseBurst(b, r, 0, 0.1, r.rng(500, 900), 1, 0.8, 0.025)
	addNoiseBurst(b, r, 0.003, 0.03, 2500, 1.5, 0.3, 0.005)
	return finish(b, 0.8)
}

func genStab(r *srng, i int) *Smp {
	b := mkbuf(0.32)
	// 휙 + 둔탁
	bq := newBQ('b', 1200, 0.9)
	for j := 0; j < int(0.12*sndRate); j++ {
		t := float64(j) / sndRate
		bq.set('b', 900+t*9000, 1.2)
		b[j] += bq.do(r.n()) * 0.4 * math.Sin(math.Pi*t/0.12)
	}
	addTone(b, 0.1, 0.15, 170, 90, 0.9, 0.04)
	addNoiseBurst(b, r, 0.1, 0.08, 700, 1, 0.6, 0.02)
	if i == 2 {
		addPartials(b, r, 0.1, 2400, []float64{1, 1.6, 2.4}, 0.2, 0.04)
	}
	return finish(b, 0.75)
}

func genBow(r *srng, i int) *Smp {
	b := mkbuf(0.42)
	// 시위 퉁김: 짧은 줄 + 낮아지는 음
	ksPluck(b, r, 0, r.rng(150, 200), 0.6, 0.985, 0.6, 0.18)
	addTone(b, 0, 0.12, 320, 160, 0.4, 0.04)
	// 화살이 날아가는 바람 소리
	bq := newBQ('b', 2000, 1.5)
	s := int(0.02 * sndRate)
	n := int(0.36 * sndRate)
	for j := 0; j < n && s+j < len(b); j++ {
		t := float64(j) / sndRate
		bq.set('b', 3200-t*4000, 2)
		b[s+j] += bq.do(r.n()) * 0.35 * math.Sin(math.Pi*t/0.36)
	}
	return finish(b, 0.55)
}

func genXbow(r *srng, i int) *Smp {
	b := mkbuf(0.4)
	addNoiseBurst(b, r, 0, 0.01, 5000, 2, 1, 0.002) // 방아쇠 딸깍
	ksPluck(b, r, 0.01, r.rng(110, 140), 0.7, 0.98, 0.7, 0.15)
	addTone(b, 0.01, 0.1, 220, 120, 0.6, 0.03)
	addNoiseBurst(b, r, 0.02, 0.3, 2200, 1.2, 0.25, 0.1)
	return finish(b, 0.6)
}

func genArrowHit(r *srng, i int) *Smp {
	b := mkbuf(0.2)
	addNoiseBurst(b, r, 0, 0.05, r.rng(1200, 1800), 1.2, 0.8, 0.012)
	addTone(b, 0, 0.1, r.rng(180, 240), 120, 0.7, 0.02)
	return finish(b, 0.5)
}

func genArrowWood(r *srng, i int) *Smp {
	b := mkbuf(0.25)
	addPartials(b, r, 0, r.rng(550, 800), []float64{1, 2.3, 3.9}, 0.8, 0.03)
	addNoiseBurst(b, r, 0, 0.012, 4000, 1.5, 0.6, 0.003)
	return finish(b, 0.5)
}

// genBoom: 화약 폭발(길이, 저음 주파수, 세기)
func genBoom(r *srng, dur, lowF, k float64) *Smp {
	b := mkbuf(dur)
	lp := newBQ('l', 900, 0.7)
	lp2 := newBQ('l', 300, 0.7)
	for j := range b {
		t := float64(j) / sndRate
		n := r.n()
		b[j] += lp.do(n)*att(t, 0.002, 0.06)*1.0 + lp2.do(n)*att(t, 0.004, dur*0.3)*1.6
	}
	addTone(b, 0, dur*0.7, lowF*1.6, lowF*0.6, 1.2*k, dur*0.18)
	addGrains(b, r, 0.03, dur*0.6, int(12*dur), 1500, 5000, 0.25)
	return finish(reverbTail(b, 0.5, 0.5), 0.95)
}

func genCatapult(r *srng, i int) *Smp {
	b := mkbuf(0.9)
	// 나무가 삐걱이며 팔이 튕긴다
	saw := 0.0
	bq := newBQ('b', 700, 3)
	for j := 0; j < int(0.25*sndRate); j++ {
		t := float64(j) / sndRate
		f := 90 + 40*math.Sin(t*30) + r.n()*20
		saw += f / sndRate
		saw -= math.Floor(saw)
		b[j] += bq.do(saw-0.5) * 0.6 * math.Sin(math.Pi*t/0.25)
	}
	addTone(b, 0.24, 0.3, 110, 55, 1, 0.08)
	addNoiseBurst(b, r, 0.24, 0.1, 400, 0.8, 0.8, 0.03)
	bq2 := newBQ('b', 600, 1)
	s := int(0.3 * sndRate)
	n := int(0.55 * sndRate)
	for j := 0; j < n && s+j < len(b); j++ {
		t := float64(j) / sndRate
		bq2.set('b', 500+t*900, 1.5)
		b[s+j] += bq2.do(r.n()) * 0.45 * math.Sin(math.Pi*t/0.55)
	}
	return finish(b, 0.8)
}

func genRocket(r *srng, i int) *Smp {
	b := mkbuf(0.8)
	bq := newBQ('b', 2000, 1)
	for j := range b {
		t := float64(j) / sndRate
		bq.set('b', 1800+t*3000, 1.4)
		crack := 0.0
		if r.f() < 0.004 {
			crack = r.n() * 3
		}
		b[j] += (bq.do(r.n()) + crack*0.3) * att(t, 0.02, 0.35)
	}
	addNoiseBurst(b, r, 0, 0.06, 600, 0.8, 0.8, 0.02)
	return finish(b, 0.5)
}

// genLaser: 높은 음에서 뚝 떨어지는 '피웅' 소리 + 얇은 지직임
func genLaser(r *srng, i int) *Smp {
	b := mkbuf(0.32)
	f0 := 2400 + float64(i)*300
	addTone(b, 0, 0.28, f0, 260, 0.7, 0.09)
	addTone(b, 0, 0.18, f0*1.5, 420, 0.25, 0.05)
	addNoiseBurst(b, r, 0, 0.03, 5000, 2, 0.25, 0.01)
	return finish(b, 0.45)
}

func genScorpion(r *srng, i int) *Smp {
	b := mkbuf(0.6)
	addNoiseBurst(b, r, 0, 0.012, 3500, 2, 0.8, 0.003)
	ksPluck(b, r, 0.01, r.rng(80, 100), 0.9, 0.985, 0.7, 0.3)
	addTone(b, 0.01, 0.2, 150, 80, 0.8, 0.05)
	addNoiseBurst(b, r, 0.04, 0.5, 1500, 1, 0.3, 0.15)
	return finish(b, 0.7)
}

func genImpact(r *srng, i int) *Smp {
	b := mkbuf(1.1)
	lp := newBQ('l', 500, 0.7)
	for j := range b {
		t := float64(j) / sndRate
		b[j] += lp.do(r.n()) * att(t, 0.003, 0.18) * 1.4
	}
	addTone(b, 0, 0.4, 120, 50, 1, 0.1)
	addGrains(b, r, 0.02, 0.9, 40, 800, 4500, 0.35)
	return finish(b, 0.9)
}

func genBldHit(r *srng, i int) *Smp {
	b := mkbuf(0.4)
	addTone(b, 0, 0.3, r.rng(90, 120), 60, 1, 0.07)
	addPartials(b, r, 0, r.rng(300, 420), []float64{1, 2.2, 3.6}, 0.6, 0.04)
	addNoiseBurst(b, r, 0, 0.08, 1200, 1, 0.5, 0.02)
	addGrains(b, r, 0.03, 0.3, 6, 1500, 4000, 0.15)
	return finish(b, 0.85)
}

func genCollapse(r *srng, i int) *Smp {
	b := mkbuf(2.6)
	lp := newBQ('l', 260, 0.7)
	lp2 := newBQ('b', 900, 0.8)
	for j := range b {
		t := float64(j) / sndRate
		e := att(t, 0.05, 0.7) * (0.8 + 0.2*math.Sin(t*23))
		n := r.n()
		b[j] += lp.do(n)*e*2 + lp2.do(n)*e*0.5
	}
	// 나무 기둥이 부러지는 소리
	for k := 0; k < 5; k++ {
		t := r.rng(0, 1.2)
		addPartials(b, r, t, r.rng(200, 450), []float64{1, 2.1, 3.3}, 0.5, 0.05)
		addNoiseBurst(b, r, t, 0.05, 2500, 1, 0.6, 0.01)
	}
	addGrains(b, r, 0.1, 2.3, 120, 600, 5000, 0.3)
	return finish(reverbTail(b, 0.35, 0.5), 0.95)
}

// ---- 비명·짐승 ----

func genScream(r *srng, i int) *Smp {
	// 음성 합성기로 '아', '으', '오' 같은 외마디를 지른다
	vow := []string{"a", "A", "o", "@", "E", "u"}[i%6]
	f0 := r.rng(150, 230)
	if i == 5 {
		f0 = r.rng(250, 330) // 높은 비명
	}
	d := r.rng(0.45, 0.8)
	return voiceScream(r, vow, f0, d)
}

func genHorse(r *srng, i int) *Smp {
	b := mkbuf(1.2)
	var r1, r2, r3 reson
	ph := 0.0
	for j := range b {
		t := float64(j) / sndRate
		f := (900 - 500*t/1.2) * (1 + 0.08*math.Sin(2*math.Pi*9*t))
		ph += f / sndRate
		ph -= math.Floor(ph)
		src := (ph - 0.5) + r.n()*0.25
		y := r1.do(src, 900, 160, sndRate) + r2.do(src, 1700, 200, sndRate)*0.6 + r3.do(src, 2800, 300, sndRate)*0.3
		b[j] = y * att(t, 0.05, 0.4)
	}
	addNoiseBurst(b, r, 0.8, 0.3, 700, 0.8, 0.3, 0.1) // 콧김
	return finish(b, 0.6)
}

func genCamel(r *srng, i int) *Smp {
	b := mkbuf(1)
	var r1, r2 reson
	ph := 0.0
	for j := range b {
		t := float64(j) / sndRate
		f := 90 + 30*math.Sin(t*5) + r.n()*15
		ph += f / sndRate
		ph -= math.Floor(ph)
		src := (ph - 0.5) + r.n()*0.5
		y := r1.do(src, 500, 200, sndRate) + r2.do(src, 1100, 250, sndRate)*0.5
		b[j] = y * att(t, 0.08, 0.35) * (0.7 + 0.3*math.Sin(t*31))
	}
	return finish(b, 0.6)
}

func genElephant(r *srng, i int) *Smp {
	b := mkbuf(1.4)
	var r1, r2, r3 reson
	ph := 0.0
	for j := range b {
		t := float64(j) / sndRate
		f := (430 + 160*math.Sin(math.Pi*t/1.4)) * (1 + 0.02*math.Sin(2*math.Pi*6*t))
		ph += f / sndRate
		ph -= math.Floor(ph)
		src := (ph - 0.5) + r.n()*0.35
		y := r1.do(src, f*2, 300, sndRate) + r2.do(src, 1500, 400, sndRate)*0.7 + r3.do(src, 2600, 500, sndRate)*0.4
		b[j] = y * att(t, 0.08, 0.45)
	}
	return finish(b, 0.65)
}

func genShipSink(r *srng, i int) *Smp {
	b := mkbuf(2.2)
	lp := newBQ('l', 600, 0.7)
	for j := range b {
		t := float64(j) / sndRate
		b[j] += lp.do(r.n()) * att(t, 0.25, 0.7) * 0.9
	}
	for k := 0; k < 4; k++ {
		t := r.rng(0, 0.8)
		addPartials(b, r, t, r.rng(150, 300), []float64{1, 2.3, 3.7}, 0.6, 0.08)
	}
	for k := 0; k < 18; k++ { // 거품
		t := r.rng(0.5, 2)
		addTone(b, t, 0.05, r.rng(500, 900), r.rng(1200, 1800), 0.15, 0.015)
	}
	return finish(b, 0.8)
}

func genSiegeBreak(r *srng, i int) *Smp {
	b := mkbuf(1)
	for k := 0; k < 4; k++ {
		t := r.rng(0, 0.3)
		addPartials(b, r, t, r.rng(200, 500), []float64{1, 2.2, 3.5}, 0.7, 0.05)
		addNoiseBurst(b, r, t, 0.06, 2000, 1, 0.6, 0.012)
	}
	addTone(b, 0.05, 0.4, 100, 50, 0.8, 0.1)
	addGrains(b, r, 0.1, 0.9, 25, 800, 3500, 0.3)
	return finish(b, 0.8)
}

func genSheep(r *srng, i int) *Smp {
	b := mkbuf(0.7)
	var r1, r2, r3 reson
	ph := 0.0
	for j := range b {
		t := float64(j) / sndRate
		f := r.rng(0, 0) + 280*(1+0.06*math.Sin(2*math.Pi*7*t)) + float64(i)*30
		ph += f / sndRate
		ph -= math.Floor(ph)
		src := ph - 0.5
		y := r1.do(src, 700, 120, sndRate) + r2.do(src, 1400, 150, sndRate)*0.5 + r3.do(src, 2600, 200, sndRate)*0.3
		b[j] = y * att(t, 0.04, 0.25)
	}
	return finish(b, 0.4)
}

func genWolf(r *srng, i int) *Smp {
	b := mkbuf(1.8)
	var r1, r2 reson
	ph := 0.0
	for j := range b {
		t := float64(j) / sndRate
		f := 380 + 200*math.Sin(math.Pi*t/1.8) + 4*math.Sin(t*30)
		ph += f / sndRate
		ph -= math.Floor(ph)
		src := math.Sin(2*math.Pi*ph) + 0.2*(ph-0.5)
		y := r1.do(src, 800, 150, sndRate) + r2.do(src, 1200, 200, sndRate)*0.4
		b[j] = y * math.Sin(math.Pi*t/1.8)
	}
	return finish(reverbTail(b, 0.4, 0.55), 0.35)
}

func genSnort(r *srng, i int) *Smp {
	b := mkbuf(0.5)
	var r1, r2 reson
	for j := range b {
		t := float64(j) / sndRate
		src := r.n() * (1 + 0.6*math.Sin(t*2*math.Pi*25))
		y := r1.do(src, 600, 250, sndRate) + r2.do(src, 1500, 350, sndRate)*0.5
		b[j] = y * att(t, 0.03, 0.12)
	}
	addTone(b, 0.02, 0.2, 140, 110, 0.4, 0.06)
	return finish(b, 0.45)
}

func genGull(r *srng, i int) *Smp {
	b := mkbuf(0.8)
	for k := 0; k < 3; k++ {
		t0 := float64(k) * 0.22
		addTone(b, t0, 0.18, 1900, 1300, 0.3, 0.08)
		addTone(b, t0, 0.18, 3800, 2600, 0.1, 0.06)
	}
	return finish(b, 0.25)
}

func genCreak(r *srng, i int) *Smp {
	b := mkbuf(0.7)
	bq := newBQ('b', 900, 4)
	bq2 := newBQ('b', 2100, 4)
	ph := 0.0
	for j := range b {
		t := float64(j) / sndRate
		f := 35 + 25*math.Sin(t*6) + r.n()*8
		ph += f / sndRate
		pulse := 0.0
		if ph >= 1 {
			ph -= 1
			pulse = 1
		}
		b[j] += (bq.do(pulse) + bq2.do(pulse)*0.5) * math.Sin(math.Pi*t/0.7)
	}
	return finish(b, 0.35)
}

func genMillCreak(r *srng, i int) *Smp {
	b := mkbuf(1.2)
	bq := newBQ('b', 500, 5)
	ph := 0.0
	for j := range b {
		t := float64(j) / sndRate
		f := 20 + 10*math.Sin(t*3)
		ph += f / sndRate
		pulse := 0.0
		if ph >= 1 {
			ph -= 1
			pulse = 1
		}
		b[j] += bq.do(pulse) * math.Sin(math.Pi*t/1.2)
	}
	addNoiseBurst(b, r, 0, 1.1, 300, 0.7, 0.15, 0.6) // 맷돌
	return finish(b, 0.35)
}

func genDoor(r *srng, i int) *Smp {
	b := mkbuf(0.4)
	addTone(b, 0, 0.2, 150, 110, 0.8, 0.05)
	addPartials(b, r, 0, 420, []float64{1, 2.5}, 0.4, 0.03)
	addTone(b, 0.13, 0.2, 140, 100, 0.5, 0.05)
	return finish(b, 0.5)
}

// ---- 일 ----

func genHammer(r *srng, i int) *Smp {
	b := mkbuf(0.25)
	addPartials(b, r, 0, r.rng(1000, 1400), []float64{1, 2.7, 4.1}, 0.6, 0.02)
	addTone(b, 0, 0.1, r.rng(250, 330), 200, 0.7, 0.025)
	addNoiseBurst(b, r, 0, 0.02, 3000, 1, 0.4, 0.004)
	return finish(b, 0.45)
}

func genChop(r *srng, i int) *Smp {
	b := mkbuf(0.25)
	addTone(b, 0, 0.12, r.rng(350, 450), 260, 0.8, 0.03)
	addNoiseBurst(b, r, 0, 0.06, r.rng(1200, 1800), 1, 0.7, 0.015)
	addPartials(b, r, 0, 780, []float64{1, 1.9}, 0.25, 0.02)
	return finish(b, 0.45)
}

func genMine(r *srng, i int) *Smp {
	b := mkbuf(0.35)
	addPartials(b, r, 0, r.rng(2400, 3200), []float64{1, 1.35, 2.2, 2.9}, 0.6, 0.03)
	addNoiseBurst(b, r, 0, 0.04, 2500, 1, 0.6, 0.01)
	addGrains(b, r, 0.02, 0.3, 6, 1500, 5000, 0.25)
	return finish(b, 0.45)
}

func genFarm(r *srng, i int) *Smp {
	b := mkbuf(0.4)
	bq := newBQ('b', 900, 0.8)
	for j := range b {
		t := float64(j) / sndRate
		b[j] += bq.do(r.n()) * math.Sin(math.Pi*t/0.4)
	}
	addTone(b, 0.15, 0.08, 220, 160, 0.3, 0.02)
	return finish(b, 0.25)
}

func genForage(r *srng, i int) *Smp {
	b := mkbuf(0.45)
	addGrains(b, r, 0, 0.4, 40, 2500, 7000, 0.4)
	return finish(b, 0.25)
}

func genSplash(r *srng, i int) *Smp {
	b := mkbuf(0.6)
	lp := newBQ('l', 2500, 0.7)
	for j := range b {
		t := float64(j) / sndRate
		b[j] += lp.do(r.n()) * att(t, 0.01, 0.12)
	}
	for k := 0; k < 6; k++ {
		t := r.rng(0.05, 0.45)
		addTone(b, t, 0.04, r.rng(600, 1000), r.rng(1300, 2000), 0.25, 0.012)
	}
	return finish(b, 0.4)
}

func genCoins(r *srng, i int) *Smp {
	b := mkbuf(0.6)
	for k := 0; k < 5+i*2; k++ {
		t := r.rng(0, 0.3)
		addPartials(b, r, t, r.rng(3000, 4500), []float64{1, 1.5, 2.3}, 0.4, 0.04)
	}
	return finish(b, 0.4)
}

func genAnvil(r *srng, i int) *Smp {
	b := mkbuf(0.9)
	addPartials(b, r, 0, r.rng(1100, 1300), []float64{1, 2.76, 5.4, 8.9}, 0.7, 0.25)
	addNoiseBurst(b, r, 0, 0.01, 5000, 1, 0.3, 0.002)
	return finish(b, 0.45)
}

// ---- 알림·음악적 효과 ----

func bellTone(b []float64, r *srng, t0, f, amp, tau float64) {
	addPartials(b, r, t0, f, []float64{0.5, 1, 1.19, 1.5, 2, 2.5, 2.98}, amp, tau)
}

func genBell(r *srng, i int) *Smp {
	b := mkbuf(2.6)
	for k := 0; k < 3; k++ {
		bellTone(b, r, float64(k)*0.42, 600, 0.6, 0.7)
	}
	return finish(b, 0.5)
}

// brass: 나팔 소리 한 음(톱니 + 저역 통과, 소리가 커질수록 밝아진다)
func brass(b []float64, t0, f, dur, amp float64, r *srng) {
	s := int(t0 * sndRate)
	n := int(dur * sndRate)
	lp := newBQ('l', 800, 0.9)
	ph := 0.0
	for j := 0; j < n && s+j < len(b); j++ {
		t := float64(j) / sndRate
		e := math.Min(1, t/0.06) * math.Min(1, (dur-t)/0.08)
		vib := 1 + 0.004*math.Sin(2*math.Pi*5*t)*math.Min(1, t/0.3)
		fr := f * vib
		if t < 0.04 {
			fr *= 0.97 + 0.03*t/0.04 // 입술이 음에 닿는 순간
		}
		ph += fr / sndRate
		ph -= math.Floor(ph)
		lp.set('l', 500+2600*e, 0.8)
		b[s+j] += lp.do(ph*2-1) * e * amp
	}
}

func genHorn(r *srng, i int) *Smp {
	b := mkbuf(1.6)
	brass(b, 0, 146.8, 0.5, 0.8, r)
	brass(b, 0.5, 220, 1.0, 0.9, r)
	return finish(reverbTail(b, 0.4, 0.6), 0.55)
}

func genFanfare(r *srng, i int) *Smp {
	b := mkbuf(2.6)
	notes := []struct{ t, f, d float64 }{{0, 261.6, 0.22}, {0.22, 329.6, 0.22}, {0.44, 392, 0.22}, {0.7, 523.3, 1.6}}
	for _, n := range notes {
		brass(b, n.t, n.f, n.d, 0.7, r)
		brass(b, n.t, n.f*0.5, n.d, 0.35, r)
	}
	addTone(b, 0.7, 0.4, 90, 60, 0.5, 0.15) // 북
	return finish(reverbTail(b, 0.45, 0.6), 0.6)
}

func genChime(r *srng, i int) *Smp {
	b := mkbuf(1.4)
	addPartials(b, r, 0, 880, []float64{1, 2.01, 3}, 0.5, 0.35)
	addPartials(b, r, 0.15, 1318.5, []float64{1, 2.01, 3}, 0.5, 0.4)
	return finish(b, 0.4)
}

func genTrain(r *srng, i int) *Smp {
	b := mkbuf(0.8)
	addPartials(b, r, 0, 659, []float64{1, 2, 3.01}, 0.5, 0.2)
	return finish(b, 0.3)
}

func genBuilt(r *srng, i int) *Smp {
	b := mkbuf(1.2)
	addTone(b, 0, 0.2, 160, 100, 0.8, 0.05)
	addTone(b, 0.12, 0.2, 160, 100, 0.8, 0.05)
	addPartials(b, r, 0.25, 784, []float64{1, 2, 3.01}, 0.45, 0.3)
	return finish(b, 0.45)
}

func genClick(r *srng, i int) *Smp {
	b := mkbuf(0.06)
	addPartials(b, r, 0, 1700, []float64{1, 2.3}, 0.6, 0.008)
	addTone(b, 0, 0.03, 400, 300, 0.4, 0.008)
	return finish(b, 0.3)
}

func genChant(r *srng, i int) *Smp {
	// 성직자들의 낮은 성가(여러 목소리의 '아-오')
	return voiceChoir(r, []float64{110, 165, 220}, 1.8, false)
}

func genConvert(r *srng, i int) *Smp {
	return voiceChoir(r, []float64{196, 247, 294, 392}, 1.6, true)
}

func genFire(r *srng, i int) *Smp {
	b := mkbuf(1.6)
	lp := newBQ('l', 350, 0.7)
	for j := range b {
		t := float64(j) / sndRate
		b[j] += lp.do(r.n()) * 0.8 * math.Sin(math.Pi*t/1.6)
	}
	addGrains(b, r, 0, 1.5, 50, 1500, 6000, 0.5)
	return finish(b, 0.4)
}

func genRelic(r *srng, i int) *Smp {
	b := mkbuf(1.6)
	for k, f := range []float64{523.3, 659.3, 784, 1046.5} {
		addPartials(b, r, float64(k)*0.09, f, []float64{1, 2, 3}, 0.4, 0.4)
	}
	return finish(reverbTail(b, 0.4, 0.6), 0.45)
}

func genError(r *srng, i int) *Smp {
	b := mkbuf(0.2)
	addTone(b, 0, 0.15, 180, 150, 0.8, 0.05)
	addTone(b, 0, 0.15, 190, 160, 0.5, 0.05)
	return finish(b, 0.35)
}

func genVictory(r *srng, i int) *Smp {
	b := mkbuf(5)
	seq := []struct{ t, f, d float64 }{
		{0, 293.7, 0.3}, {0.3, 293.7, 0.15}, {0.45, 293.7, 0.15}, {0.6, 440, 0.6},
		{1.2, 392, 0.3}, {1.5, 440, 0.3}, {1.8, 587.3, 1.8},
	}
	for _, n := range seq {
		brass(b, n.t, n.f, n.d, 0.6, r)
		brass(b, n.t, n.f*0.75, n.d, 0.3, r)
	}
	for k := 0; k < 4; k++ {
		addTone(b, float64(k)*0.6, 0.4, 100, 60, 0.6, 0.12)
	}
	for k, f := range []float64{146.8, 220, 293.7} {
		ksPluck(b, r, 1.8+float64(k)*0.05, f, 0.4, 0.9995, 0.5, 2.5)
	}
	return finish(reverbTail(b, 0.5, 0.65), 0.6)
}

func genDefeat(r *srng, i int) *Smp {
	b := mkbuf(5)
	seq := []struct{ t, f, d float64 }{{0, 220, 0.9}, {0.9, 207.7, 0.9}, {1.8, 196, 0.9}, {2.7, 146.8, 2}}
	for _, n := range seq {
		brass(b, n.t, n.f, n.d, 0.45, r)
	}
	for k := 0; k < 3; k++ {
		addTone(b, float64(k)*1.8, 0.8, 70, 50, 0.6, 0.3)
	}
	return finish(reverbTail(b, 0.5, 0.7), 0.55)
}

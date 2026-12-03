package main

import "math"

// 6.0.0 고구려·백제·신라 외형.
// 근거: docs/research/threekingdoms60-research.md(웹 검색 요약)와 사용자 제공 참고 그림
//   백제: 금빛 찰갑에 검은 테·금 무늬, 붉은 치마, 붉은 술 달린 금투구
//   신라: 은백 판갑(세로 철판)과 찰갑 소매, 붉은 치마, 양옆으로 벌어진 목가리개의 은투구와 붉은 술
//   고구려: 붉은 끈으로 엮은 금빛 찰갑(다리까지), 붉은 허리띠·망토, 앞 뿔 장식 투구. 개마무사는 전신 찰갑과 다리까지 내려온 미늘 마갑
// 갑옷 구조는 한·삼국(eaHan) 찰갑 그리기를 그대로 쓰고 색·투구·관모만 문명별로 바꾼다.

// 삼국 투구·관모(동북아 투구 번호대 100~119 안)
const (
	HelmGoguryeo60  HelmKind = iota + 112 // 고구려 종장판주: 세로 판, 앞 뿔 장식, 붉은 끈 드림, 깃대 술
	HelmBaekje60                          // 백제 금투구: 가로 띠, 검은 얼굴 가리개, 큰 붉은 술
	HelmSilla60                           // 신라 은투구: 양옆으로 휘어 벌어진 목가리개, 붉은 술
	HelmJeolpung60                        // 고구려 절풍(가죽 고깔)과 새깃 둘(조우관)
	HelmBaekjeCap60                       // 백제 검은 비단 관, 장수는 은화관식
	HelmSillaCap60                        // 신라 고깔 모양 건, 장수는 새날개 관식
)

// 동아시아 견본 건물 배치를 빌려 올 문명(고구려는 한식 북방, 백제·신라는 한반도 남부 배치)
var samgukLayout60 = map[string]string{"goguryeo": "caowei", "baekje": "haedong", "silla": "haedong"}

func samgukCiv60(key string) bool { return key == "goguryeo" || key == "baekje" || key == "silla" }

func samgukHelmKind60(h HelmKind) bool { return h >= HelmGoguryeo60 && h <= HelmSillaCap60 }

// 찰갑(미늘) 색
func samgukLam60(civ string) (RGB, bool) {
	switch civ {
	case "goguryeo":
		return hexc(0xe0a03c), true // 붉은 끈으로 엮은 주황빛 금색 미늘
	case "baekje":
		return hexc(0xd4ac34), true
	case "silla":
		return hexc(0xc4c8ce), true
	}
	return RGB{}, false
}

// 갑옷 아래 옷(치마·포) 색. 무장은 붉은 치마, 경장은 고구려 황토·백제 비색·신라 황의
func samgukCoat60(civ string, pc RGB, armed bool) (RGB, bool) {
	switch civ {
	case "goguryeo":
		if armed {
			return pc.Mix(hexc(0xc8803a), .85), true // 다리까지 내려온 미늘 자락
		}
		return pc.Mix(hexc(0xc9aa72), .7), true
	case "baekje":
		if armed {
			return pc.Mix(hexc(0xc0281e), .75), true
		}
		return pc.Mix(hexc(0xa33a2a), .7), true
	case "silla":
		if armed {
			return pc.Mix(hexc(0xb8261c), .75), true
		}
		return pc.Mix(hexc(0xc9a227), .7), true
	}
	return RGB{}, false
}

// eaLook 뒤에 병사 투구·관모를 문명별로 바꾼다
func samgukHelm60(st *ArtStyle, l *Look, heavy bool) {
	switch st.Civ {
	case "goguryeo":
		l.Helm = ternH(heavy, HelmGoguryeo60, HelmJeolpung60)
		if heavy && l.Mount == MFoot && l.Armor >= .6 {
			l.Cape = true // 참고 그림: 붉은 망토
		}
	case "baekje":
		l.Helm = ternH(heavy, HelmBaekje60, HelmBaekjeCap60)
	case "silla":
		l.Helm = ternH(heavy, HelmSilla60, HelmSillaCap60)
	}
}

// 고유 유닛 외형(revision57UnitLook 다음)
func samgukUnitLook60(u *UnitData, l *Look, st *ArtStyle) {
	elite := u.ID%2 == 1
	tier := ternInt(elite, 2, 1)
	switch {
	case u.ID == malkhazID60:
		// 말하즈얀 연대: 원뿔 쇠투구(사슬 드림)·미늘 갑옷·둥근 방패·긴 창의 중보병, 근위대의 붉은 망토
		*l = Look{Scale: 1.04, Mount: MFoot, Weapon: WSpear, Shield: 1, Armor: .85, Helm: HelmConical, Plume: true, Cape: true, Tier: 2, WLen: 1.12}
	case isGaema60(u):
		*l = Look{Scale: 1, Mount: MHorse, Weapon: WLance, Barding: true, Armor: .95, Helm: HelmGoguryeo60, EA: eaHan, Tier: tier, Elite: elite, WLen: 1.25}
	case isGyeolsa60(u):
		*l = Look{Scale: 1, Mount: MFoot, Weapon: WSword, Shield: 9, Armor: .82, Helm: HelmBaekje60, EA: eaHan, Tier: tier, Elite: elite, Lacquer: true, Cape: elite}
	case isNodang60(u):
		*l = Look{Scale: 1, Mount: MFoot, Weapon: WCrossbow, Armor: .5, Helm: HelmSilla60, EA: eaHan, Tier: tier, Elite: elite, WLen: 1.1}
	case isRepeater60(u):
		*l = Look{Scale: 1, Mount: MFoot, Weapon: WCrossbow, Repeater: true, Armor: .55, Helm: HelmHan, EA: eaHan, Tier: tier, Elite: elite}
	case isBaekjeShip60(u):
		*l = Look{Scale: 1, Ship: "baekjeship", Tier: tier, Elite: elite}
	}
}

// 개마무사 마갑: 철 미늘에 붉은 끈(마주 포함)
func samgukHorseKit60(st *ArtStyle, k *horseKitT) {
	if st.Civ == "goguryeo" && k.lam != (RGB{}) {
		k.lam, k.lace, k.deep = hexc(0x5c6068), hexc(0xa8281e), .13
	}
}

// ---- 투구·관모 ----

func samgukHelmet60(m *Mesh, l Look, head V3, s float64, pc RGB) bool {
	if !samgukHelmKind60(l.Helm) {
		return false
	}
	at := func(x, y, z float64) V3 { return head.Add(v3(x*s, y*s, z*s)) }
	L := func(dz, h float64, prof [][2]float64, n int, col RGB, mat Mat, cap bool) {
		old := m.SetMat(mat)
		p := make([][2]float64, len(prof))
		for i, q := range prof {
			p[i] = [2]float64{q[0], q[1] * s}
		}
		m.Lathe(head.X, head.Y, head.Z+dz*s, h*s, p, n, col, cap)
		m.SetMat(old)
	}
	// 머리 둘레 a0~a1 구간에 미늘 드림(뒤·옆), 줄마다 끈 색 띠
	skirt := func(z0, z1, r0, r1, a0, a1 float64, lam, lace RGB, rows int) {
		old := m.SetMat(MatMetal)
		n := 12
		for k := 0; k < rows; k++ {
			za := z0 + (z1-z0)*float64(k)/float64(rows)
			zb := z0 + (z1-z0)*float64(k+1)/float64(rows)
			ra := r0 + (r1-r0)*float64(k)/float64(rows)
			rb := r0 + (r1-r0)*float64(k+1)/float64(rows)
			for i := 0; i < n; i++ {
				b0 := a0 + (a1-a0)*float64(i)/float64(n)
				b1 := a0 + (a1-a0)*float64(i+1)/float64(n)
				c := lam.Scale(.9 + .1*float64((i+k)%2))
				m.Face(c, at(math.Cos(b0)*ra, math.Sin(b0)*ra, za), at(math.Cos(b1)*ra, math.Sin(b1)*ra, za),
					at(math.Cos(b1)*rb, math.Sin(b1)*rb, zb), at(math.Cos(b0)*rb, math.Sin(b0)*rb, zb))
			}
			m.SetMat(MatFlat)
			for i := 0; i <= n; i++ {
				b := a0 + (a1-a0)*float64(i)/float64(n)
				m.Face(lace, at(math.Cos(b)*(ra+.002), math.Sin(b)*(ra+.002), za-.002), at(math.Cos(b)*(rb+.002), math.Sin(b)*(rb+.002), zb+.002),
					at(math.Cos(b+.04)*(rb+.002), math.Sin(b+.04)*(rb+.002), zb+.002))
			}
			m.SetMat(MatMetal)
		}
		m.SetMat(old)
	}
	plume := func(z float64, col RGB, big float64) {
		old := m.SetMat(MatFur)
		m.Lathe(head.X-.006*s, head.Y, head.Z+z*s, .05*big*s, [][2]float64{{0, .012 * s}, {.35, .032 * big * s}, {1, .004 * s}}, 10, col, true)
		for i := 0; i < 5; i++ {
			a := float64(i) / 5 * 2 * math.Pi
			p := at(-.006+math.Cos(a)*.012, math.Sin(a)*.012, z+.02)
			m.Face(col.Scale(.9), p, p.Add(v3((math.Cos(a)*.04-.03)*big*s, math.Sin(a)*.04*big*s, -.03*big*s)), p.Add(v3((math.Cos(a)*.05-.04)*big*s, math.Sin(a)*.05*big*s, .005*s)))
		}
		m.SetMat(old)
	}
	red := hexc(0xc8281e)
	gold := hexc(0xd4a23a)
	switch l.Helm {
	case HelmGoguryeo60:
		skull := iron60().Mix(gold, .3)
		if l.Elite || l.Tier >= 2 {
			skull = gold
		}
		L(-.02, .115, [][2]float64{{0, .07}, {.5, .069}, {.85, .052}, {1, .014}}, 14, skull, MatMetal, true)
		// 세로 판 이음(종장판)과 금 테
		m.SetMat(MatFlat)
		for i := 0; i < 10; i++ {
			a := float64(i) / 10 * 2 * math.Pi
			if math.Cos(a) > .8 {
				continue
			}
			p0, p1 := at(math.Cos(a)*.0715, math.Sin(a)*.0715, -.015), at(math.Cos(a)*.056, math.Sin(a)*.056, .072)
			t := v3(-math.Sin(a)*.002*s, math.Cos(a)*.002*s, 0)
			m.Face(skull.Scale(.6), p0.Sub(t), p0.Add(t), p1.Add(t), p1.Sub(t))
		}
		L(-.024, .014, [][2]float64{{0, .074}, {1, .073}}, 14, gold, MatMetal, false)
		// 붉은 끈 미늘 드림(볼·목)
		skirt(-.03, -.115, .074, .088, .9, 2*math.Pi-.9, iron60().Mix(gold, .45), red, 3)
		// 앞 뿔 장식(참고 그림)과 깃대·붉은 술·작은 깃발
		m.SetMat(MatMetal)
		for _, sd := range []float64{-1, 1} {
			m.Rod(at(.05, sd*.018, .045), at(.085, sd*.05, .125), .007*s, .003*s, 5, gold)
		}
		m.Rod(at(0, 0, .09), at(-.012, 0, .2), .005*s, .004*s, 5, gold)
		plume(.17, red, 1)
		m.SetMat(MatCloth)
		m.Face(pc, at(-.012, 0, .2), at(-.07, 0, .19), at(-.06, 0, .16), at(-.01, 0, .17))
	case HelmBaekje60:
		L(-.025, .14, [][2]float64{{0, .072}, {.55, .071}, {.85, .058}, {1, .02}}, 14, gold, MatMetal, true)
		// 가로 띠·세로 줄 격자(참고 그림의 금 판)
		m.SetMat(MatFlat)
		for k := 0; k < 3; k++ {
			L(-.005+float64(k)*.035, .006, [][2]float64{{0, .0725 - float64(k)*.003}, {1, .0725 - float64(k)*.003}}, 14, gold.Scale(.72), MatFlat, false)
		}
		// 검은 얼굴 가리개와 금 테
		m.Face(hexc(0x161210), at(.072, -.04, -.085), at(.072, .04, -.085), at(.072, .045, -.02), at(.072, -.045, -.02))
		m.Face(gold.Scale(.85), at(.0725, -.05, -.02), at(.0725, .05, -.02), at(.0725, .05, -.008), at(.0725, -.05, -.008))
		// 금 미늘 목가리개와 검은 끈
		skirt(-.035, -.12, .074, .09, .85, 2*math.Pi-.85, gold.Scale(.95), hexc(0x1a1410), 3)
		m.SetMat(MatMetal)
		m.Rod(at(0, 0, .11), at(0, 0, .15), .008*s, .006*s, 6, gold)
		plume(.14, red, 1.45)
	case HelmSilla60:
		silver := hexc(0xc8ccd2)
		L(-.02, .12, [][2]float64{{0, .07}, {.5, .069}, {.85, .054}, {1, .016}}, 14, silver, MatMetal, true)
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			a := float64(i)/8*2*math.Pi + .2
			if math.Cos(a) > .8 {
				continue
			}
			p0, p1 := at(math.Cos(a)*.0712, math.Sin(a)*.0712, -.012), at(math.Cos(a)*.054, math.Sin(a)*.054, .075)
			t := v3(-math.Sin(a)*.0018*s, math.Cos(a)*.0018*s, 0)
			m.Face(silver.Scale(.7), p0.Sub(t), p0.Add(t), p1.Add(t), p1.Sub(t))
		}
		// 양옆으로 휘어 벌어지는 판 목가리개(검은 테)와 앞 차양
		skirt(-.025, -.1, .074, .13, .75, 2*math.Pi-.75, silver.Scale(.96), hexc(0x2a1a18), 2)
		m.SetMat(MatMetal)
		m.Face(silver.Scale(.9), at(.06, -.06, -.012), at(.06, .06, -.012), at(.1, .04, -.02), at(.1, -.04, -.02))
		m.SetMat(MatFlat)
		m.Face(hexc(0x161210), at(.07, -.035, -.08), at(.07, .035, -.08), at(.07, .04, -.025), at(.07, -.04, -.025))
		m.SetMat(MatMetal)
		m.Rod(at(0, 0, .095), at(0, 0, .14), .009*s, .007*s, 6, silver)
		plume(.135, red, 1.15)
	case HelmJeolpung60:
		L(-.015, .13, [][2]float64{{0, .068}, {.4, .058}, {.85, .028}, {1, .006}}, 12, hexc(0x3a2a20), MatCloth, true)
		m.SetMat(MatFlat)
		m.Rod(at(.01, -.06, -.02), at(.04, -.03, -.09), .002*s, .002*s, 3, hexc(0x2a1a14))
		m.Rod(at(.01, .06, -.02), at(.04, .03, -.09), .002*s, .002*s, 3, hexc(0x2a1a14))
		// 새깃 둘(조우관). 장수는 깃이 길고 금 테
		ln := ternF(l.Elite || l.Tier >= 2, .2, .14)
		for _, sd := range []float64{-1, 1} {
			b := at(-.01, sd*.03, .06)
			tip := b.Add(v3(-.03*s, sd*.035*s, ln*s))
			m.Face(hexc(0xece4d0), b, tip, b.Add(v3(-.012*s, sd*.008*s, .04*s)))
			m.Face(hexc(0x2a2220), tip, tip.Add(v3(.004*s, -sd*.006*s, -.03*s)), b.Add(v3(-.02*s, sd*.02*s, ln*.7*s)))
		}
		if l.Elite || l.Tier >= 2 {
			L(-.016, .012, [][2]float64{{0, .07}, {1, .07}}, 12, gold, MatMetal, false)
		}
	case HelmBaekjeCap60:
		L(-.01, .075, [][2]float64{{0, .068}, {.6, .064}, {1, .03}}, 12, hexc(0x1a1818), MatCloth, true)
		m.SetMat(MatFlat)
		L(-.012, .01, [][2]float64{{0, .07}, {1, .07}}, 12, hexc(0x2a2828), MatCloth, false)
		if l.Elite || l.Tier >= 1 {
			// 은화관식: 은판을 ∧로 접어 관 앞에 꽂는다
			ag := hexc(0xd0d2d8)
			m.SetMat(MatMetal)
			b := at(.06, 0, .04)
			for _, sd := range []float64{-1, 1} {
				m.Face(ag, b, b.Add(v3(-.01*s, sd*.03*s, .03*s)), b.Add(v3(-.004*s, sd*.012*s, .1*s)), b.Add(v3(0, 0, .12*s)))
			}
			m.Sphere(b.X, b.Y, b.Z+.12*s, .006*s, 5, ag)
		}
	case HelmSillaCap60:
		L(-.012, .14, [][2]float64{{0, .068}, {.3, .062}, {.8, .03}, {1, .008}}, 12, hexc(0xe2d8bc), MatCloth, true)
		L(-.014, .016, [][2]float64{{0, .07}, {1, .07}}, 12, hexc(0x2a1a18), MatCloth, false)
		if l.Elite || l.Tier >= 2 {
			// 새날개 관식(천마총)
			m.SetMat(MatMetal)
			b := at(.065, 0, .02)
			for _, sd := range []float64{-1, 1} {
				m.Face(gold, b, b.Add(v3(-.02*s, sd*.06*s, .07*s)), b.Add(v3(-.01*s, sd*.04*s, .12*s)), b.Add(v3(0, sd*.008*s, .06*s)))
			}
		}
	}
	return true
}

func iron60() RGB { return hexc(0x5a5e66) }

// lamFor60: 찰갑 색(결사대는 검은 옻칠)
func lamFor60(l Look, k eaKind, st *ArtStyle) RGB {
	if l.Lacquer {
		return hexc(0x1c1614)
	}
	return eaLamColor(k, st)
}

// samgukMatSail60: 삼국 준구조선의 돗자리 사각 돛(돛 증거는 없어 추정)과 뱃전 방패
func samgukMatSail60(m *Mesh, h *hull, st *ArtStyle, pc RGB, tier int) {
	wood := h.wood
	mast(m, h.L*0.05, h.H, .5, .01, wood)
	z0, z1 := h.H+.14, h.H+.46
	w := .15 + .015*float64(tier)
	m.Begin(1)
	m.SetMat(MatThatch)
	x := h.L*0.05 + .01
	m.Face(sailCloth(st, hexc(0xc4b08a)), v3(x, -w, z0), v3(x, w, z0), v3(x, w, z1), v3(x, -w, z1))
	m.SetMat(MatFlat)
	for k := 0; k <= 4; k++ {
		z := z0 + (z1-z0)*float64(k)/4
		m.Rod(v3(x+.003, -w-.01, z), v3(x+.003, w+.01, z), .0035, .0035, 4, wood.Scale(.8))
	}
	m.Face(pc, v3(h.L*0.05, 0, h.H+.5), v3(h.L*0.05-.1, 0, h.H+.48), v3(h.L*0.05-.08, 0, h.H+.45), v3(h.L*0.05, 0, h.H+.46))
}

// ---- 백제 병선 ----

// baekjeShip60: 준구조선(통나무 바닥 + 판재 두 단). 앞으로 뻗어 높이 솟은 이물, 열린 U자 고물,
// 한쪽 노 여섯, 고물 조타노, 돗자리 사각 돛 하나(돛은 증거가 없어 추정), 뱃전의 붉고 검은 방패.
func baekjeShip60(m *Mesh, st *ArtStyle, pc RGB, anim float64, tier int) {
	L, W, H := 0.76, 0.2, 0.15
	if tier >= 2 {
		L, W, H = 0.84, 0.22, 0.16
	}
	wood := hexc(0x6a4a2e)
	h := &hull{wood: wood, band: hexc(0x2a1a14).Mix(pc, .35)}
	h.L, h.W, h.H = L, W, H
	h.bowUp, h.sternUp, h.full, h.bottom, h.strakes = .16, .1, 2.0, .5, 2
	h.draw(m)
	m.Begin(1)
	m.SetMat(MatPlank)
	// 통나무 바닥 띠(짙은 색)와 판재 이음줄
	for _, sd := range []float64{-1, 1} {
		a, b := h.pt(-.85, sd, .35), h.pt(.85, sd, .35)
		m.Face(wood.Scale(.7), a.Add(v3(0, sd*.004, -.006)), b.Add(v3(0, sd*.004, -.006)), b.Add(v3(0, sd*.004, .006)), a.Add(v3(0, sd*.004, .006)))
	}
	// 이물: 앞으로 뻗어 솟은 판(말이산 배모양 토기), 고물: 두 갈래로 열린 판
	bz := h.sheer(1)
	m.Face(wood.Scale(.92), v3(L, -.025, bz-.05), v3(L, .025, bz-.05), v3(L+.1, .02, bz+.13), v3(L+.1, -.02, bz+.13))
	m.Face(wood.Scale(.85), v3(L+.1, -.02, bz+.13), v3(L+.1, .02, bz+.13), v3(L+.13, .015, bz+.15), v3(L+.13, -.015, bz+.15))
	sz := h.sheer(-1)
	for _, sd := range []float64{-1, 1} {
		m.Face(wood, v3(-L, sd*.01, sz-.04), v3(-L, sd*.05, sz-.04), v3(-L-.05, sd*.06, sz+.1), v3(-L-.05, sd*.02, sz+.1))
	}
	// 노와 조타노
	ancOars(m, h, 6, -.6, .55, .55, anim, wood.Scale(1.1))
	m.Rod(v3(-L+.02, W*.7, H), v3(-L-.12, W*.9, -.02), .008, .012, 5, wood)
	// 뱃전 방패(백제 붉은·검은 칠, 가운데 플레이어 색)
	m.SetMat(MatFlat)
	for i := 0; i < 5; i++ {
		x := -.45 + float64(i)*.22
		for _, sd := range []float64{-1, 1} {
			c := h.pt(x/L, sd, 1).Add(v3(0, sd*.006, -.01))
			var pts []V3
			for k := 0; k < 8; k++ {
				a := float64(k) / 8 * 2 * math.Pi
				pts = append(pts, c.Add(v3(math.Cos(a)*.035, 0, math.Sin(a)*.035)))
			}
			m.Face(ternRGB(i%2 == 0, hexc(0xa8281e), hexc(0x1a1614)), pts...)
			var in []V3
			for _, p := range pts {
				in = append(in, c.Add(p.Sub(c).Mul(.45)).Add(v3(0, sd*.002, 0)))
			}
			m.Face(pc, in...)
		}
	}
	// 갑판 위 망루(작은 지붕 칸)
	m.SetMat(MatPlank)
	m.Box(-L*.55, -W*.45, H, -L*.25, W*.45, H+.08, wood.Scale(.9), wood)
	m.SetMat(MatThatch)
	m.Face(hexc(0x8a7a5a), v3(-L*.58, -W*.55, H+.08), v3(-L*.22, -W*.55, H+.08), v3(-L*.22, 0, H+.13), v3(-L*.58, 0, H+.13))
	m.Face(hexc(0x7a6a4a), v3(-L*.58, W*.55, H+.08), v3(-L*.22, W*.55, H+.08), v3(-L*.22, 0, H+.13), v3(-L*.58, 0, H+.13))
	// 돛대와 돗자리 사각 돛(가로 살대)
	mast(m, L*.05, H, .62, .012, wood)
	mat := hexc(0xc4b08a)
	z0, z1 := H+.16, H+.58
	w := .2 + .02*float64(tier)
	m.Begin(1)
	m.SetMat(MatThatch)
	m.Face(mat, v3(L*.05+.012, -w, z0), v3(L*.05+.012, w, z0), v3(L*.05+.012, w, z1), v3(L*.05+.012, -w, z1))
	m.SetMat(MatFlat)
	for k := 0; k <= 5; k++ {
		z := z0 + (z1-z0)*float64(k)/5
		m.Rod(v3(L*.05+.015, -w-.01, z), v3(L*.05+.015, w+.01, z), .004, .004, 4, wood.Scale(.8))
	}
	m.Face(pc, v3(L*.05, 0, H+.62), v3(L*.05-.12, 0, H+.6), v3(L*.05-.1, 0, H+.56), v3(L*.05, 0, H+.57))
}

// ---- 대기념물 ----

func threeKingdomsWonder60(m *Mesh, civ *CivData, pc RGB) bool {
	st := styleOf(civ)
	grass := hexc(0x6a8a4a)
	switch civ.Wonder.Recipe {
	case "janggun60":
		// 장군총: 화강암 장대석을 7단 계단식으로 쌓은 돌무지 무덤, 기단 둘레 호석, 꼭대기 건물 터, 앞의 배총
		m.Begin(0)
		m.Box(.05, .05, 0, 4.95, 4.95, .05, grass, grass)
		stone := hexc(0xb8b2a4)
		m.Begin(1)
		m.SetMat(MatCut)
		for k := 0; k < 7; k++ {
			o := .5 + float64(k)*.2
			z := .05 + float64(k)*.26
			c := stone.Scale(1 - .03*float64(k%2))
			m.Box(o, o, z, 5-o, 5-o, z+.26, c.Scale(.92), c)
			// 단마다 장대석 줄눈
			m.SetMat(MatFlat)
			for i := 1; i < 6; i++ {
				x := o + (5-2*o)*float64(i)/6
				m.Face(c.Scale(.75), v3(x, o-.001, z+.02), v3(x+.01, o-.001, z+.02), v3(x+.01, o-.001, z+.24), v3(x, o-.001, z+.24))
				m.Face(c.Scale(.75), v3(o-.001, x, z+.02), v3(o-.001, x+.01, z+.02), v3(o-.001, x+.01, z+.24), v3(o-.001, x, z+.24))
			}
			m.SetMat(MatCut)
		}
		// 기단에 기대 세운 큰 호석(변마다 셋)
		m.Begin(2)
		m.SetMat(MatRock)
		for i := 0; i < 3; i++ {
			t := .9 + float64(i)*1.6
			m.Box(t-.18, .25, .05, t+.18, .5, .7, stone.Scale(.85), stone.Scale(.9))
			m.Box(.25, t-.18, .05, .5, t+.18, .7, stone.Scale(.85), stone.Scale(.9))
		}
		// 꼭대기 사당(기와 지붕)
		m.Begin(3)
		top := .05 + 7*.26
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{1.95, 1.95}, {3.05, 1.95}, {1.95, 3.05}, {3.05, 3.05}} {
			m.Rod(v3(p[0], p[1], top), v3(p[0], p[1], top+.45), .04, .04, 8, hexc(0x9a3a2a))
		}
		m.SetMat(MatTile)
		m.Hip(1.75, 1.75, 3.25, 3.25, top+.45, .35, .25, .5, hexc(0x8a4a3a))
		m.SetMat(MatCloth)
		m.Face(pc, v3(2.5, 2.5, top+.8), v3(2.5, 2.5, top+1.2), v3(2.8, 2.5, top+1.1), v3(2.8, 2.5, top+.95))
		_ = st
	case "jeongnim60":
		// 정림사지 오층석탑: 넓고 얇은 지붕돌(옥개석)과 끝이 살짝 들린 처마, 낮은 기단, 앞뜰 석등과 연못
		m.Begin(0)
		m.Box(.05, .05, 0, 4.95, 4.95, .05, hexc(0xb8a888), hexc(0xb8a888))
		m.SetMat(MatFlat)
		m.Face(hexc(0x3a6a8a), v3(.4, 3.8, .055), v3(1.6, 3.8, .055), v3(1.6, 4.6, .055), v3(.4, 4.6, .055))
		g := hexc(0xc8c2b4)
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(1.5, 1.5, .05, 3.5, 3.5, .35, g.Scale(.9), g)
		z := .35
		for k := 0; k < 5; k++ {
			w := .62 - float64(k)*.07
			hb := ternF(k == 0, .62, .32-float64(k)*.02)
			m.Box(2.5-w*.55, 2.5-w*.55, z, 2.5+w*.55, 2.5+w*.55, z+hb, g.Scale(.95), g)
			// 우주(모서리 기둥) 표시
			m.SetMat(MatFlat)
			for _, sd := range []float64{-1, 1} {
				x := 2.5 + sd*w*.55
				m.Face(g.Scale(.8), v3(x-sd*.04, 2.5-w*.55-.001, z), v3(x, 2.5-w*.55-.001, z), v3(x, 2.5-w*.55-.001, z+hb), v3(x-sd*.04, 2.5-w*.55-.001, z+hb))
			}
			m.SetMat(MatCut)
			z += hb
			// 옥개석: 넓고 얇게, 처마 끝을 살짝 들어 올린다
			r := w*1.05 + .2
			m.Box(2.5-r, 2.5-r, z, 2.5+r, 2.5+r, z+.05, g.Scale(.85), g.Scale(1.02))
			m.Pyramid(2.5-r, 2.5-r, 2.5+r, 2.5+r, z+.05, .06, g)
			for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				m.Box(2.5+c[0]*r-.04, 2.5+c[1]*r-.04, z+.04, 2.5+c[0]*r+.04, 2.5+c[1]*r+.04, z+.08, g, g)
			}
			z += .11
		}
		m.SetMat(MatMetal)
		m.Rod(v3(2.5, 2.5, z), v3(2.5, 2.5, z+.45), .03, .015, 8, hexc(0x8a7a4a))
		for k := 0; k < 4; k++ {
			m.Lathe(2.5, 2.5, z+.08+float64(k)*.08, .02, [][2]float64{{0, .05 - .008*float64(k)}, {1, .05 - .008*float64(k)}}, 10, hexc(0x8a7a4a), true)
		}
		// 석등
		m.Begin(2)
		m.SetMat(MatCut)
		m.Rod(v3(2.5, .9, .05), v3(2.5, .9, .5), .05, .05, 8, g)
		m.Box(2.4, .8, .5, 2.6, 1.0, .68, g, g)
		m.Pyramid(2.35, .75, 2.65, 1.05, .68, .12, g.Scale(.9))
		m.SetMat(MatCloth)
		m.Face(pc, v3(4.3, 1.0, .05), v3(4.3, 1.0, .9), v3(4.6, 1.0, .82), v3(4.6, 1.0, .65))
	case "hwangnyong60":
		// 황룡사 구층목탑: 넓은 돌 기단 위 아홉 층 목탑(층마다 처마와 단청), 큰 치미의 금당
		m.Begin(0)
		m.Box(.05, .05, 0, 4.95, 4.95, .05, hexc(0xb8a888), hexc(0xb8a888))
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(1.0, 1.0, .05, 4.0, 4.0, .3, hexc(0xb0aa9c), hexc(0xc8c2b4))
		z := .3
		col := hexc(0xa8382a)
		tile := hexc(0x4a4e54)
		for k := 0; k < 9; k++ {
			w := 1.05 - float64(k)*.075
			hh := .28 - float64(k)*.008
			m.SetMat(MatPlaster)
			m.Box(2.5-w*.5, 2.5-w*.5, z, 2.5+w*.5, 2.5+w*.5, z+hh, hexc(0xe8e2d4), hexc(0xece6da))
			m.SetMat(MatPlank)
			for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				m.Rod(v3(2.5+c[0]*w*.5, 2.5+c[1]*w*.5, z), v3(2.5+c[0]*w*.5, 2.5+c[1]*w*.5, z+hh), .022, .022, 6, col)
			}
			m.SetMat(MatFlat)
			m.Box(2.5-w*.5-.01, 2.5-w*.5-.01, z+hh-.04, 2.5+w*.5+.01, 2.5+w*.5+.01, z+hh, hexc(0x3a7a5a), hexc(0x3a7a5a))
			z += hh
			r := w*.5 + .14
			m.SetMat(MatTile)
			m.Hip(2.5-r, 2.5-r, 2.5+r, 2.5+r, z, .12, .05, .3, tile)
			z += .08
		}
		m.SetMat(MatMetal)
		m.Rod(v3(2.5, 2.5, z), v3(2.5, 2.5, z+.6), .03, .012, 8, hexc(0xb89040))
		for k := 0; k < 5; k++ {
			m.Lathe(2.5, 2.5, z+.08+float64(k)*.085, .02, [][2]float64{{0, .07 - .01*float64(k)}, {1, .07 - .01*float64(k)}}, 10, hexc(0xc8a040), true)
		}
		// 큰 치미를 얹은 금당(앞)
		m.Begin(2)
		m.SetMat(MatPlank)
		for x := .5; x <= 1.7; x += .4 {
			m.Rod(v3(x, 4.2, .05), v3(x, 4.2, .5), .03, .03, 6, col)
		}
		m.SetMat(MatTile)
		m.Hip(.35, 3.9, 1.85, 4.75, .5, .4, .2, .45, tile)
		m.SetMat(MatMetal)
		for _, x := range []float64{.75, 1.45} {
			m.Face(hexc(0x3a3e44), v3(x, 4.32, .9), v3(x+.02, 4.32, 1.12), v3(x-.08, 4.32, 1.05), v3(x-.06, 4.32, .9))
		}
		m.SetMat(MatCloth)
		m.Face(pc, v3(4.4, 1.0, .05), v3(4.4, 1.0, .9), v3(4.7, 1.0, .82), v3(4.7, 1.0, .65))
	default:
		return false
	}
	return true
}

// ---- 문명 양식 표 등록 ----

func init() {
	civArts["goguryeo"] = civArt{f: FLintel, wall: hexc(0xe8e0cc), stone: hexc(0xb8b2a4), roof: hexc(0x8a4a3a), accent: hexc(0xa8281e), cloth: hexc(0xc9aa72), shield: 1}
	civArts["baekje"] = civArt{f: FLintel, wall: hexc(0xece6d8), stone: hexc(0xc8c2b4), roof: hexc(0x6a7478), accent: hexc(0x1f2a44), cloth: hexc(0xa33a2a), shield: 1}
	civArts["silla"] = civArt{f: FLintel, wall: hexc(0xece6da), stone: hexc(0xc0bab0), roof: hexc(0x2e3036), accent: hexc(0x7a1f1f), cloth: hexc(0xc9a227), shield: 1}
	civShapes["goguryeo"] = civShapeDef{hPitHouse, cDefault, kDefault, eSun, emGold, hexc(0xa8281e), hk(HelmJeolpung60)}
	civShapes["baekje"] = civShapeDef{hPitHouse, cDefault, kDefault, eDisc, emWhite, hexc(0x1f2a44), hk(HelmBaekjeCap60)}
	civShapes["silla"] = civShapeDef{hPitHouse, cDefault, kDefault, eTriDots, emGold, hexc(0x7a1f1f), hk(HelmSillaCap60)}
	civTune["goguryeo"] = civTuneT{cloth: hexc(0xc9aa72), pants: hexc(0xb89a62), trim: hexc(0x2a1e18), metal: hexc(0x5a5e66), sail: hexc(0xc9b58a), band: hexc(0x6b4a2e), vilHat: hk(HelmJeolpung60), wood: hexc(0x6b4a2e)}
	civTune["baekje"] = civTuneT{cloth: hexc(0xa33a2a), pants: hexc(0x2a3450), trim: hexc(0x1f2a44), metal: hexc(0x6a6a70), sail: hexc(0xbfae86), band: hexc(0x2a1a14), vilHat: hk(HelmBaekjeCap60), wood: hexc(0x5e4128)}
	civTune["silla"] = civTuneT{cloth: hexc(0xc9a227), pants: hexc(0x8a7a5a), trim: hexc(0x7a1f1f), metal: hexc(0x7a7e84), sail: hexc(0xc4b08a), band: hexc(0x6e5035), vilHat: hk(HelmSillaCap60), wood: hexc(0x6e5035)}
	ancShipArch["goguryeo"], ancShipArch["baekje"], ancShipArch["silla"] = aaHaniwa, aaHaniwa, aaHaniwa // 말이산 배모양 토기의 준구조선
	civShipArch["goguryeo"], civShipArch["baekje"], civShipArch["silla"] = aCanoe, aCanoe, aCanoe
	civLang["goguryeo"], civLang["baekje"], civLang["silla"] = "ko", "ko", "ko"
	civLeaders["goguryeo"] = []string{"광개토왕", "장수왕", "을지문덕", "연개소문", "양만춘"}
	civLeaders["baekje"] = []string{"근초고왕", "성왕", "계백", "무령왕", "의자왕"}
	civLeaders["silla"] = []string{"진흥왕", "김유신", "선덕여왕", "문무왕", "이사부"}
	if d, ok := clergyTab["haedong"]; ok {
		clergyTab["goguryeo"], clergyTab["baekje"], clergyTab["silla"] = d, d, d // 삼국에 들어온 불교의 승려
	}
	// 동아시아 견본 건축 틀에 삼국 색·지붕
	eaCivs["goguryeo"] = &eaCiv{
		hall:  eaRoofP{form: eaHip, o: .3, pitch: .82, lift: .06, liftL: .7, liftP: 2, flare: .04, sag: .25, roof: hexc(0x8a4a3a), eave: hexc(0x3a2a20), ridgeH: .06, hips: true, orn: ornChiwen, ornC: hexc(0x7a3a2a)},
		minor: eaRoofP{form: eaGable, o: .2, pitch: .8, sag: .2, roof: hexc(0x8a4a3a), eave: hexc(0x3a2a20), gable: hexc(0xe8e0cc), ridgeH: .045},
		col:   hexc(0x9a3a2a), beam: hexc(0x2a3a2a), beam2: hexc(0xa8281e),
		wall: hexc(0xe8e0cc), lower: hexc(0x8a8478), door: hexc(0x6a3a2a), lat: hexc(0x3a2a20),
		base: baseStone, baseC: hexc(0xb0aa9c), brk: .08, fill: fillHan,
	}
	eaCivs["baekje"] = &eaCiv{
		hall:  eaRoofP{form: eaHipGable, o: .32, pitch: .86, lift: .1, liftL: .8, liftP: 2.2, flare: .07, sag: .38, gableV: .5, rSag: .02, roof: hexc(0x6a7478), eave: hexc(0x3a7a5a), gable: hexc(0xe0d4bc), ridgeH: .06, hips: true, orn: ornChiwen, ornC: hexc(0x5a6266), figs: 2},
		minor: eaRoofP{form: eaGable, o: .22, pitch: .85, sag: .3, rSag: .02, roof: hexc(0x6a7478), eave: hexc(0x3a6a52), gable: hexc(0xece6d8), ridgeH: .05},
		col:   hexc(0x8a3a2a), beam: hexc(0x3a6a52), beam2: hexc(0xb8382a),
		wall: hexc(0xece6d8), lower: hexc(0x8a8478), door: hexc(0xece6d8), lat: hexc(0x6a4a2a),
		base: baseStone, baseC: hexc(0xc8c2b4), brk: .07, fill: fillKorea,
	}
	eaCivs["silla"] = &eaCiv{
		hall:  eaRoofP{form: eaHipGable, o: .34, pitch: .9, lift: .12, liftL: .9, liftP: 2, flare: .09, sag: .42, gableV: .5, rSag: .022, roof: hexc(0x2e3036), eave: hexc(0x2f5a6e), gable: hexc(0xa8382a), ridge: hexc(0xc8a040), ridgeT: hexc(0xb8902e), ridgeH: .07, hips: true, orn: ornChiwen, ornC: hexc(0xc8a040), figs: 3},
		minor: eaRoofP{form: eaGable, o: .22, pitch: .88, sag: .32, rSag: .02, roof: hexc(0x2e3036), eave: hexc(0x7a2a1e), gable: hexc(0xece6da), ridge: hexc(0xb8902e), ridgeH: .05},
		col:   hexc(0xa8382a), beam: hexc(0x2f5a6e), beam2: hexc(0xc8a040),
		wall: hexc(0xece6da), lower: hexc(0x8a8478), door: hexc(0xf0ece2), lat: hexc(0x7a5a3a),
		base: baseStone, baseC: hexc(0xc0bab0), brk: .075, dense: true, fill: fillKorea, entasis: true,
	}
}

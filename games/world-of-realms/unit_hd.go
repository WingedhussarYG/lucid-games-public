package main

import (
	"math"
	"os"
)

// 유닛 정밀 모형(4.4): 사람 몸통·팔다리 모양, 옷 장식, 말 장구, 배 밧줄·난간, 금속 반짝임.
// 모든 디테일은 문명 양식 값(옷감·옷 장식색·금속색·복식·투구·방패 문장·배 양식)을 그대로 따른다.
// REALMS_LOWDETAIL=1 이면 예전 단순 모형(느린 컴퓨터용).
var hdModels = os.Getenv("REALMS_LOWDETAIL") == ""

// rigTops: 배를 만드는 동안 세운 돛대 꼭대기(밧줄을 매단다)
var rigTops []V3

// walkFrames: 걷기 한 주기의 그림 수(공격·채집은 4장)
var walkFrames = 8

// inUnitMesh: 지금 유닛 모형을 만드는 중(매끄러운 분할을 유닛에만 쓴다)
var inUnitMesh bool

// hdBootCuff: 정강이 덮개 위 테(장화 목)
func hdBootCuff(m *Mesh, knee, ankle V3, s float64, c RGB) {
	// 무릎 아래로 접어 내린 장화 목(조금 밝은 가죽)
	a := lerp3(ankle, knee, 0.72)
	b := lerp3(ankle, knee, 0.86)
	m.SetMat(MatFlat)
	m.Rod(a, b, 0.034*s, 0.036*s, 8, c.Scale(1.25))
}

// hdBracer: 팔목 보호대
func hdBracer(m *Mesh, el, hand V3, s float64, c RGB) {
	a := lerp3(el, hand, 0.45)
	b := lerp3(el, hand, 0.85)
	m.SetMat(MatFlat)
	m.Rod(a, b, 0.024*s, 0.022*s, 6, c)
}

// hdTorso: 옷자락 단·허리 아래 앞치마 자락·어깨에 맨 띠(가죽)·옷깃. 색은 모두 문명 양식에서.
func hdTorso(m *Mesh, st *ArtStyle, l Look, pc RGB, base V3, s, hipZ, chestZ float64, armored, bare bool, cos costume) {
	m.Begin(1)
	trim := st.Tunic
	if trim == (RGB{}) {
		trim = st.Trim.Mix(hexc(0xd8b040), 0.35)
	}
	leather := hexc(0x5a3c22)
	// 옷자락 아래 단은 자락과 함께 그린다(unitmodel.go, 주름을 따라간다)
	// 허리띠 주머니와 칼집 끝(옆구리)
	if !bare {
		m.SetMat(MatFlat)
		bz := base.Z + (chestZ+0.0)*s
		m.Box(base.X+0.02*s, base.Y+0.06*s, bz-0.035*s, base.X+0.05*s, base.Y+0.078*s, bz+0.01*s, leather.Scale(1.15), leather.Scale(1.3))
	}
	// 어깨띠(오른 어깨 → 왼 허리): 화살통·칼집을 매는 가죽끈
	if !bare && l.Weapon != WTool && l.EA == eaNone {
		m.SetMat(MatFlat)
		a := base.Add(v3(0.078*s, -0.06*s, (chestZ+0.22)*s))
		b := base.Add(v3(0.08*s, 0.065*s, (chestZ+0.04)*s))
		if hdModels {
			// 몸통 곡면을 따라 비스듬히 감기는 띠(여러 마디)
			at := func(k, dz float64) V3 {
				y := -0.06 + 0.125*k
				t := (0.22 - 0.18*k + dz) / 0.24
				return base.Add(v3((chestX(t, y, 1.06)+0.003)*s, y*s, (chestZ+0.22-0.18*k+dz)*s))
			}
			for i := 0; i < 5; i++ {
				k0, k1 := float64(i)/5, float64(i+1)/5
				m.Face(leather, at(k0, 0), at(k0, -0.025), at(k1, -0.025), at(k1, 0))
			}
			b = at(1, 0)
		} else {
			m.Face(leather, a, a.Add(v3(0, 0, -0.025*s)), b.Add(v3(0, 0, -0.025*s)), b)
		}
		m.Box(b.X-0.004*s, b.Y-0.012*s, b.Z-0.03*s, b.X+0.008*s, b.Y+0.012*s, b.Z-0.005*s, hexc(0xc8a040), hexc(0xd8b050))
	}
	// 옷깃(플레이어 색 테 — 멀리서도 편이 보이게)
	if !bare && !armored {
		m.SetMat(MatCloth)
		if hdModels {
			// 목둘레 테
			m.Lathe(base.X-0.003*s, base.Y, base.Z+(chestZ+0.232)*s, 0.016*s, [][2]float64{{0, 0.05 * s}, {0.6, 0.045 * s}, {1, 0.038 * s}}, 16, pc.Mix(trim, 0.25), false)
		} else {
			nk := base.Add(v3(0, 0, (chestZ+0.225)*s))
			m.Lathe(nk.X, nk.Y, nk.Z, 0.02*s, [][2]float64{{0, 0.064 * s}, {1, 0.046 * s}}, 10, pc.Mix(trim, 0.25), false)
		}
	}
}

// hdHorse: 굵은 목·가슴, 굴레와 이마 장식, 안장 깔개 테, 풍성한 갈기·꼬리
func hdHorse(m *Mesh, s, h float64, hd V3, bc, mane, pc RGB, barding bool) {
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	m.Begin(1)
	m.SetMat(MatFur)
	// 가슴 근육과 굵은 목
	m.Sphere(0.23*s, 0, (h+0.12)*s, 0.085*s, 9, bc.Scale(1.04))
	m.Rod(P(0.22, 0, h+0.15), P(0.31, 0, h+0.3), 0.066*s, 0.048*s, 8, bc)
	// 갈기 술
	for i := 0; i < 6; i++ {
		t := float64(i) / 6
		p := lerp3(P(0.22, 0, h+0.22), P(0.34, 0, h+0.4), t)
		m.Rod(p, p.Add(v3(-0.05*s, 0, -0.045*s)), 0.016*s, 0.004*s, 4, mane)
	}
	// 꼬리 술
	m.Rod(P(-0.28, 0, h+0.15), P(-0.4, 0, h-0.1), 0.03*s, 0.012*s, 6, mane)
	// 굴레(가죽)와 이마 장식(플레이어 색)
	m.SetMat(MatFlat)
	strap := hexc(0x3a2414)
	m.Rod(hd.Add(v3(-0.02*s, -0.037*s, 0.02*s)), hd.Add(v3(-0.02*s, 0.037*s, 0.02*s)), 0.005*s, 0.005*s, 4, strap)
	m.Rod(hd.Add(v3(0.09*s, -0.03*s, -0.04*s)), hd.Add(v3(0.09*s, 0.03*s, -0.04*s)), 0.005*s, 0.005*s, 4, strap)
	m.Face(pc, hd.Add(v3(0.0, 0, 0.045*s)), hd.Add(v3(0.04*s, 0, 0.03*s)), hd.Add(v3(0.03*s, 0, 0.0)))
	if !barding {
		// 안장 깔개 금색 테와 등자
		m.Lathe(-0.01*s, 0, (h+0.09)*s, 0.012*s, [][2]float64{{0, 0.118 * s}, {1, 0.118 * s}}, 12, hexc(0xc8a040), false)
		for _, d := range []float64{-1, 1} {
			m.Rod(P(-0.01, d*0.1, h+0.2), P(0.0, d*0.12, h+0.02), 0.004*s, 0.004*s, 3, strap)
			m.Box(-0.015*s, d*0.12*s-0.012*s, (h+0.0)*s, 0.015*s, d*0.12*s+0.012*s, (h+0.02)*s, hexc(0x8a8a8a), hexc(0x9a9a9a))
		}
	}
}

// hdShip: 돛대 밧줄(앞뒤 버팀줄과 양옆 줄사다리), 뱃전 난간
func hdShip(m *Mesh, h *hull, wood RGB) {
	rope := hexc(0x3a2c1e)
	m.Begin(2)
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	for _, top := range rigTops {
		t := top.X / math.Max(0.01, h.L)
		// 앞뒤 버팀줄
		m.Rod(top, h.pt(math.Min(0.98, t+0.55), 0, 0).Add(v3(0, 0, 0.02)), 0.004, 0.004, 3, rope)
		m.Rod(top, h.pt(math.Max(-0.98, t-0.5), 0, 0).Add(v3(0, 0, 0.02)), 0.004, 0.004, 3, rope)
		// 양옆 줄(세 가닥씩)
		for _, side := range []float64{-1, 1} {
			for k := 0; k < 3; k++ {
				dt := (float64(k) - 1) * 0.06
				m.Rod(top.Add(v3(0, 0, -0.02)), h.pt(t+dt, side, 0), 0.003, 0.003, 3, rope)
			}
		}
	}
	// 난간: 기둥과 가로대
	m.Begin(1)
	m.SetMat(MatPlank)
	for _, side := range []float64{-1, 1} {
		var prev V3
		for i := 0; i <= 10; i++ {
			t := -0.85 + 1.7*float64(i)/10
			p := h.pt(t, side, 0)
			q := p.Add(v3(0, 0, 0.045))
			m.Rod(p, q, 0.005, 0.005, 3, wood.Scale(0.8))
			if i > 0 {
				m.Rod(prev, q, 0.005, 0.005, 3, wood.Scale(0.9))
			}
			prev = q
		}
	}
}

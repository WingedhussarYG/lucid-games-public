package main

import "math"

// 전차: 문명별 고증 양식(바퀴살 수·통바퀴, 차축 위치, 차체 난간, 끄는 짐승 수, 승무원, 화살통·낫 등).
// 근거는 docs/research/research_ancient2.md(전차 항목). 확인 못 한 것은 '추정'으로 적어 둔다.

type chariotStyle struct {
	spokes   int     // 바퀴살 수(0이면 통바퀴)
	wheelR   float64 // 바퀴 반지름
	wheels4  bool    // 바퀴 넷(수메르 전투 수레)
	axleBack bool    // 차축이 차체 뒤 끝(이집트·아시리아) / 아니면 가운데(히타이트·상)
	carL     float64 // 차체 길이
	carW     float64 // 차체 폭
	frontH   float64 // 앞 난간 높이
	backH    float64 // 뒤쪽 옆 난간 높이(0이면 뒤로 갈수록 낮아지지 않음)
	hoops    bool    // 옆을 판 대신 고리 둘로(켈트)
	siding   RGB     // 옆판 색(가죽·칠)
	trim     RGB     // 난간·테두리 색
	beasts   int     // 끄는 짐승 수(2·4)
	onager   bool    // 말 대신 당나귀(오나거)
	coat     RGB     // 짐승 털색
	crew     int     // 승무원(마부 포함)
	quiver   int     // 화살통: 0 없음, 1 옆에 비스듬히(이집트), 2 앞 모서리에 엇갈려(아시리아)
	hubLong  bool    // 긴 바퀴통(상·중국)
	plume    RGB     // 말 머리 깃털
	trap     RGB     // 말 등덮개
	panel    RGB     // 옆판 무늬 띠(0이면 없음)
	xband    RGB     // 앞판 X자 띠(옥수스 전차 모형, 0이면 없음)
	parasol  RGB     // 차 위 일산(0이면 없음)
	small    bool    // 작은 말(조랑말)
}

// chariotStyleOf: 문명별 전차 양식
func chariotStyleOf(civ string) chariotStyle {
	// 기본: 6살 바퀴, 가운데 차축, 말 둘, 둘이 탄다
	s := chariotStyle{spokes: 6, wheelR: 0.13, carL: 0.24, carW: 0.26, frontH: 0.13, backH: 0.08,
		siding: hexc(0x8a5a32), trim: hexc(0x5a3a1e), beasts: 2, coat: hexc(0x6a4a3a), crew: 2}
	switch civ {
	case "kemet":
		// 신왕국: 가벼운 D자 차체, 차축은 차체 맨 뒤, 6살, 뒤가 트임, 붉은 가죽·금박, 말 머리 깃털, 옆에 비스듬한 화살통
		s.axleBack, s.carL, s.frontH, s.backH = true, 0.2, 0.12, 0.05
		s.siding, s.trim, s.plume, s.quiver = hexc(0xb83a26), hexc(0xd8b040), hexc(0xe8e0d0), 1
		s.coat = hexc(0x8a5a3a)
	case "hatti":
		// 차축이 가운데인 무거운 차체, 6살, 셋이 탄다(마부·창병·방패병)
		s.carL, s.carW, s.frontH, s.backH, s.crew = 0.28, 0.3, 0.15, 0.12, 3
		s.siding, s.trim = hexc(0x6a4a2a), hexc(0x3a2a1a)
	case "ashur":
		// 신아시리아: 큰 8살 바퀴, 차축 뒤쪽, 높은 네모 차체에 무늬판, 앞 모서리에 엇갈린 화살통, 술 달린 등덮개
		s.spokes, s.wheelR, s.axleBack, s.carL, s.carW, s.frontH, s.backH, s.crew = 8, 0.16, true, 0.26, 0.3, 0.2, 0.18, 3
		s.siding, s.trim, s.panel, s.quiver, s.trap = hexc(0x7a5a3a), hexc(0xc8a040), hexc(0x2a4a8a), 2, hexc(0x9a2a2a)
		s.coat = hexc(0x5a3e2e)
	case "babylon":
		// 신바빌로니아: 아시리아형(8살, 추정)에 나무 차체와 좁은 청색 띠
		s.spokes, s.wheelR, s.axleBack, s.carL, s.carW, s.frontH, s.backH = 8, 0.15, true, 0.25, 0.28, 0.18, 0.15
		s.siding, s.trim, s.panel, s.quiver = hexc(0x956136), hexc(0x533621), hexc(0x2a4a8a), 2
	case "sumer":
		// 우르의 깃발: 통바퀴 넷, 높은 앞가림판, 오나거 넷, 앞에 창 통
		s.spokes, s.wheelR, s.wheels4, s.carL, s.carW, s.frontH, s.backH = 0, 0.11, true, 0.3, 0.22, 0.24, 0.1
		s.siding, s.trim, s.beasts, s.onager, s.coat = hexc(0x9a7a50), hexc(0x5a4028), 4, true, hexc(0x9a8a72)
	case "achaemenid":
		// 다리우스 인장(대영박물관): 8살 바퀴에 징 박은 두꺼운 테, 옆판 무늬, 말 둘
		s.spokes, s.wheelR, s.carL, s.carW, s.frontH, s.backH = 8, 0.15, 0.26, 0.28, 0.17, 0.14
		s.siding, s.trim, s.panel, s.quiver = hexc(0x6a3a8a), hexc(0xd8b040), hexc(0xd8c890), 1
	case "AncPersians":
		// 옥수스 금 전차 모형: 9살 큰 바퀴, 작은 말 넷, 짧고 낮은 차체, 앞판의 X자 띠
		s.spokes, s.wheelR, s.carL, s.carW, s.frontH, s.backH, s.beasts, s.small = 9, 0.15, 0.2, 0.26, 0.14, 0.12, 4, true
		s.siding, s.trim, s.xband = hexc(0xa8402a), hexc(0xc8a040), hexc(0xd8b040)
	case "paurava", "bengal", "hindsultan", "rajput", "tamil":
		// 히다스페스 전투의 무거운 인도 전차: 말 넷, 큰 바퀴(살 10, 추정), 셋 이상 탄다
		s.spokes, s.wheelR, s.carL, s.carW, s.frontH, s.backH, s.beasts, s.crew = 10, 0.16, 0.32, 0.34, 0.15, 0.13, 4, 4
		s.siding, s.trim, s.coat = hexc(0xc89040), hexc(0x8a2a1a), hexc(0xd0c4b0)
	case "yinshang", "caowei", "shuhan", "dongwu", "zhongyuan":
		// 은허 전차갱: 살 18개 큰 바퀴, 넓은 바퀴 간격, 가운데 차축, 긴 바퀴통, 작은 네모 차체, 셋(활·마부·과)
		s.spokes, s.wheelR, s.carL, s.carW, s.frontH, s.backH, s.crew, s.hubLong = 18, 0.17, 0.2, 0.3, 0.1, 0.1, 3, true
		s.siding, s.trim = hexc(0x2a1a14), hexc(0xa82a1a)
	case "gojoseon":
		// 고조선(요령 지역 청동 수레 부속): 중국형 큰 바퀴(살 수 추정), 청동 장식
		s.spokes, s.wheelR, s.carL, s.carW, s.frontH, s.backH, s.hubLong = 14, 0.15, 0.2, 0.28, 0.11, 0.1, true
		s.siding, s.trim, s.parasol = hexc(0x6a5a3a), hexc(0x4a8a6a), hexc(0xe8e0d0)
	case "gaels", "england", "thracia":
		// 켈트 전차: 가벼운 차체, 옆이 고리 둘, 살 12개 쇠테 바퀴, 조랑말 둘
		s.spokes, s.wheelR, s.carL, s.carW, s.frontH, s.backH, s.hoops = 12, 0.13, 0.24, 0.26, 0.12, 0.12, true
		s.siding, s.trim, s.coat = hexc(0x8a6a3a), hexc(0x4a4a4e), hexc(0x7a5a3a)
	}
	return s
}

// chariotWheel: 바퀴살 n개짜리 바퀴(n=0이면 세 쪽 널 통바퀴). 축은 y 방향.
func chariotWheel(m *Mesh, c V3, r float64, n int, col, rim RGB, hub float64) {
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	m.Begin(1)
	t := 0.012
	if n == 0 {
		m.LatheAxis(c.Add(v3(0, -t*1.4, 0)), v3(0, 1, 0), t*2.8, [][2]float64{{0, r}, {1, r}}, 14, col, true)
		// 세 쪽 널 이음과 가죽 테
		for _, dx := range []float64{-r * 0.35, r * 0.35} {
			h := math.Sqrt(r*r - dx*dx)
			for _, dy := range []float64{-t * 1.45, t * 1.45} {
				m.Rod(c.Add(v3(dx, dy, -h)), c.Add(v3(dx, dy, h)), 0.004, 0.004, 3, col.Scale(0.7))
			}
		}
	} else {
		seg := 16
		for i := 0; i < seg; i++ {
			a0 := float64(i) / float64(seg) * 2 * math.Pi
			a1 := float64(i+1) / float64(seg) * 2 * math.Pi
			p0, p1 := c.Add(v3(math.Cos(a0)*r, 0, math.Sin(a0)*r)), c.Add(v3(math.Cos(a1)*r, 0, math.Sin(a1)*r))
			q0, q1 := c.Add(v3(math.Cos(a0)*r*0.86, 0, math.Sin(a0)*r*0.86)), c.Add(v3(math.Cos(a1)*r*0.86, 0, math.Sin(a1)*r*0.86))
			for _, dy := range []float64{-t, t} {
				o := v3(0, dy, 0)
				m.Face(rim, p0.Add(o), p1.Add(o), q1.Add(o), q0.Add(o))
			}
			m.Face(rim.Scale(0.85), p0.Add(v3(0, -t, 0)), p1.Add(v3(0, -t, 0)), p1.Add(v3(0, t, 0)), p0.Add(v3(0, t, 0)))
		}
		sw := math.Max(0.004, r*0.05*6/float64(n))
		for i := 0; i < n; i++ {
			a := float64(i) / float64(n) * 2 * math.Pi
			m.Rod(c, c.Add(v3(math.Cos(a)*r*0.88, 0, math.Sin(a)*r*0.88)), sw, sw, 3, col.Scale(0.9))
		}
	}
	m.SetMat(MatFlat)
	m.LatheAxis(c.Add(v3(0, -hub, 0)), v3(0, 1, 0), hub*2, [][2]float64{{0, r * 0.12}, {0.5, r * 0.16}, {1, r * 0.1}}, 8, col.Scale(0.7), true)
}

// chariotMesh: 짐승(앞) + 끌채·멍에 + 바퀴 + 차체 + 승무원. 앞이 +x.
func chariotMesh(m *Mesh, kind string, st *ArtStyle, pc RGB, l Look, walk float64, attack humanPose) {
	cs := chariotStyleOf(st.Civ)
	reinforceHatti := kind == "scythe" && st.Civ == "hatti"
	reinforceSumer := kind == "scythe" && st.Civ == "sumer"
	scythe := kind == "scythe" && !reinforceHatti && !reinforceSumer
	if reinforceHatti {
		cs.frontH, cs.backH = .192, .167
		cs.panel = hexc(0xb88045)
	}
	if reinforceSumer {
		cs.frontH = .298
		cs.xband = hexc(0x704328)
	}
	if scythe && cs.beasts < 4 {
		cs.beasts = 4 // 낫날 병거는 넷이 끈다
	}
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.3)
	// ---- 끄는 짐승(나란히) ----
	bs := 0.72
	if cs.onager {
		bs = 0.56
	}
	if cs.small {
		bs = 0.6
	}
	hx := 0.36
	if cs.beasts == 4 {
		hx = 0.4
	}
	span := 0.09 * bs / 0.72
	if cs.onager || cs.small {
		span = 0.075
	}
	old := horseKit
	horseKit = horseKitT{draught: true, plume: cs.plume, trap: cs.trap}
	for i := 0; i < cs.beasts; i++ {
		y := (float64(i) - float64(cs.beasts-1)/2) * span * 2
		hm := NewMesh()
		ph := walk
		if i%2 == 1 {
			ph = -walk * 0.8
		}
		horseMesh(hm, cs.coat.Scale(1-0.06*float64(i%2)), false, pc, ph, bs)
		if cs.onager {
			// 오나거: 짧은 갈기 색과 옅은 배(색만 바꿔 눈속임)
			hm.Transform(func(p V3) V3 { return v3(p.X, p.Y, p.Z) })
		}
		hm.Transform(func(p V3) V3 { return p.Add(v3(hx, y, 0)) })
		m.Append(hm)
	}
	horseKit = old
	// ---- 차체 자리 ----
	r := cs.wheelR
	x1 := 0.02           // 차체 앞
	x0 := x1 - cs.carL   // 차체 뒤
	axX := (x0 + x1) / 2 // 가운데 차축
	if cs.axleBack {
		axX = x0 + 0.02
	}
	z0 := r + 0.015 // 바닥 높이
	w := cs.carW / 2
	if cs.wheels4 {
		axX = x0 + 0.05
	}
	m.Begin(2)
	m.SetMat(MatPlank)
	// 바퀴와 차축
	ty := w + 0.035
	if cs.hubLong {
		ty = w + 0.06
	}
	hub := 0.03
	if cs.hubLong {
		hub = 0.06
	}
	axles := []float64{axX}
	if cs.wheels4 {
		axles = []float64{x0 + 0.05, x1 - 0.04}
	}
	for _, ax := range axles {
		m.SetMat(MatPlank)
		m.Rod(v3(ax, -ty, r), v3(ax, ty, r), 0.012, 0.012, 5, wood.Scale(0.7))
		for _, sd := range []float64{-1, 1} {
			chariotWheel(m, v3(ax, sd*ty, r), r, cs.spokes, wood.Scale(0.85), cs.trim.Mix(wood, 0.5), hub)
		}
	}
	m.Begin(2)
	// 바닥
	m.SetMat(MatPlank)
	m.Box(x0, -w, z0-0.012, x1, w, z0, wood.Scale(0.8), wood)
	// 옆판·앞판: 앞이 높고 뒤로 갈수록 낮다. 뒤는 트임.
	m.SetMat(MatCloth)
	fz := z0 + cs.frontH
	bz := z0 + cs.backH
	if cs.hoops {
		// 켈트: 옆은 고리 둘(판 없이), 앞은 낮은 가로대
		m.SetMat(MatFlat)
		for _, sd := range []float64{-1, 1} {
			for k := 0; k < 2; k++ {
				ca := x0 + cs.carL*(0.27+0.46*float64(k))
				rr := cs.carL * 0.22
				var pp V3
				for j := 0; j <= 8; j++ {
					a := float64(j) / 8 * math.Pi
					p := v3(ca+math.Cos(a)*rr, sd*w, z0+math.Sin(a)*cs.frontH*1.1)
					if j > 0 {
						m.Rod(pp, p, 0.006, 0.006, 3, cs.trim)
					}
					pp = p
				}
			}
		}
		m.Rod(v3(x1, -w, fz), v3(x1, w, fz), 0.008, 0.008, 4, cs.trim)
	} else {
		for _, sd := range []float64{-1, 1} {
			m.Face(cs.siding, v3(x0, sd*w, z0), v3(x1, sd*w, z0), v3(x1, sd*w, fz), v3(x0, sd*w, bz))
			if cs.panel != (RGB{}) {
				// 옆판 무늬 띠
				m.Face(cs.panel, v3(x0+0.02, sd*(w+0.002), z0+0.02), v3(x1-0.02, sd*(w+0.002), z0+0.02),
					v3(x1-0.02, sd*(w+0.002), z0+0.02+(fz-z0)*0.35), v3(x0+0.02, sd*(w+0.002), z0+0.02+(bz-z0)*0.35))
			}
		}
		m.Face(cs.siding.Scale(0.9), v3(x1, -w, z0), v3(x1, w, z0), v3(x1, w, fz), v3(x1, -w, fz))
		m.SetMat(MatFlat)
		// 손잡이 난간
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x0, sd*w, bz), v3(x1, sd*w, fz), 0.008, 0.008, 4, cs.trim)
		}
		m.Rod(v3(x1, -w, fz), v3(x1, w, fz), 0.009, 0.009, 4, cs.trim)
	}
	m.SetMat(MatFlat)
	if cs.xband != (RGB{}) {
		// 앞판 X자 띠와 가운데 둥근 얼굴(베스 머리)
		m.Rod(v3(x1+0.004, -w*0.9, z0+0.01), v3(x1+0.004, w*0.9, fz-0.01), 0.006, 0.006, 3, cs.xband)
		m.Rod(v3(x1+0.004, w*0.9, z0+0.01), v3(x1+0.004, -w*0.9, fz-0.01), 0.006, 0.006, 3, cs.xband)
		m.Sphere(x1+0.008, 0, (z0+fz)/2, 0.016, 5, cs.xband)
	}
	if cs.parasol != (RGB{}) {
		// 일산: 차체 가운데 세운 대와 둥근 덮개
		m.Rod(v3(x0+cs.carL*0.45, 0, z0), v3(x0+cs.carL*0.45, 0, z0+0.78), 0.006, 0.006, 4, cs.trim)
		m.SetMat(MatCloth)
		m.Lathe(x0+cs.carL*0.45, 0, z0+0.7, 0.08, [][2]float64{{0, 0.17}, {0.5, 0.13}, {1, 0.01}}, 10, cs.parasol, true)
		m.SetMat(MatFlat)
	}
	// 화살통
	switch cs.quiver {
	case 1:
		m.Rod(v3(x1-0.02, w+0.012, fz-0.01), v3(x0+0.06, w+0.012, z0+0.01), 0.018, 0.016, 5, cs.trim)
		m.Rod(v3(x1-0.02, w+0.012, fz-0.01), v3(x1+0.01, w+0.012, fz+0.02), 0.012, 0.004, 4, hexc(0xd8d0b8))
	case 2:
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(x1-0.01, sd*(w+0.01), z0+0.02), v3(x1-0.06, sd*(w+0.01), fz+0.05), 0.017, 0.015, 5, cs.trim)
			m.Rod(v3(x1-0.06, sd*(w+0.01), z0+0.02), v3(x1-0.01, sd*(w+0.01), fz+0.05), 0.017, 0.015, 5, cs.siding.Scale(0.8))
		}
	}
	if cs.onager {
		// 수메르: 앞가림판에 꽂은 창 통
		m.Rod(v3(x1+0.01, w*0.5, z0+0.05), v3(x1+0.01, w*0.5, fz+0.08), 0.02, 0.02, 5, cs.trim)
		for k := 0; k < 3; k++ {
			m.Rod(v3(x1+0.01, w*0.5+float64(k-1)*0.01, fz), v3(x1+0.02, w*0.5+float64(k-1)*0.01, fz+0.16), 0.003, 0.002, 3, hexc(0xa08a60))
		}
	}
	if reinforceHatti {
		for _, sd := range []float64{-1, 1} {
			// 양측 널판 위에 가죽을 씌운 둥근 보조 방패.
			c := v3(x1-.081, sd*(w+.017), fz-.012)
			m.SetMat(MatPlank)
			m.LatheAxis(c, v3(0, sd, 0), .016, [][2]float64{{0, .069}, {1, .067}}, 12, cs.trim, true)
			m.SetMat(MatCloth)
			m.LatheAxis(c.Add(v3(0, sd*.017, 0)), v3(0, sd, 0), .008, [][2]float64{{0, .057}, {1, .052}}, 12, pc, true)
			m.SetMat(MatMetal)
			m.Sphere(c.X, c.Y+sd*.027, c.Z, .014, 6, hexc(0xb5894c))
		}
	}
	if reinforceSumer {
		m.SetMat(MatPlank)
		m.Rod(v3(x1+.015, -w*.53, z0+.047), v3(x1+.017, -w*.53, fz+.043), .027, .033, 8, cs.trim)
		for i := -1; i <= 1; i++ {
			y := -w*.53 + .017*float64(i)
			a := v3(x1+.017, y, fz+.04)
			b := v3(x1+.052, y+.016*float64(i), fz+.155)
			m.Rod(a, b, .004, .004, 4, wood)
			m.Rod(b, b.Add(v3(.01, 0, .043)), .009, .001, 4, hexc(0xa98448))
		}
	}
	// ---- 끌채(들려 올라가 멍에로)와 멍에 ----
	yokeX := hx + 0.14*bs/0.72
	yokeZ := 0.42 * bs / 0.72
	if cs.onager {
		yokeZ = 0.34
	}
	pm := v3((x1+yokeX)/2, 0, z0+(yokeZ-z0)*0.35)
	m.SetMat(MatPlank)
	m.Rod(v3(x0+0.03, 0, z0-0.01), v3(x1, 0, z0-0.01), 0.014, 0.014, 5, wood.Scale(0.75))
	m.Rod(v3(x1, 0, z0-0.01), pm, 0.014, 0.013, 5, wood.Scale(0.75))
	m.Rod(pm, v3(yokeX, 0, yokeZ), 0.013, 0.012, 5, wood.Scale(0.75))
	ys := span * float64(cs.beasts)
	m.Rod(v3(yokeX, -ys, yokeZ), v3(yokeX, ys, yokeZ), 0.011, 0.011, 5, cs.trim)
	// 고삐(멍에에서 마부 손으로)
	m.SetMat(MatFlat)
	for _, sd := range []float64{-1, 1} {
		m.Rod(v3(yokeX+0.05, sd*span, yokeZ+0.02), v3(x1-0.04, sd*0.03, z0+0.2), 0.003, 0.003, 3, hexc(0x3a2414))
	}
	// ---- 낫: 바퀴통 밖으로 긴 날, 끌채 끝에 창날 ----
	if scythe {
		m.SetMat(MatMetal)
		for _, sd := range []float64{-1, 1} {
			hb := v3(axX, sd*(ty+hub), r)
			m.Rod(hb, hb.Add(v3(-0.02, sd*0.2, -0.03)), 0.012, 0.004, 4, hexc(0xb8bcc0))
			m.Face(hexc(0xc8ccd0), hb.Add(v3(0, sd*0.05, 0.005)), hb.Add(v3(-0.03, sd*0.22, -0.03)), hb.Add(v3(0.03, sd*0.12, -0.012)))
		}
		m.Rod(v3(yokeX, 0, yokeZ), v3(yokeX+0.2, 0, yokeZ-0.02), 0.008, 0.002, 4, hexc(0xb8bcc0))
	}
	// ---- 승무원: 앞은 마부(고삐), 뒤는 전사(궁수·창병), 셋째는 방패잡이 ----
	hl := l
	hl.Mount = MFoot
	hl.Scale = 0.82
	hl.Cart = ""
	cx := x1 - 0.07
	driver := hl
	driver.Weapon, driver.Shield = WNone, 0
	fighter := hl
	if cs.crew >= 3 {
		sh := hl
		sh.Weapon = WNone
		if sh.Shield == 0 {
			sh.Shield = 1
		}
		humanMesh(m, st, sh, pc, v3(x0+0.07, -w*0.45, z0), humanPose{})
		humanMesh(m, st, fighter, pc, v3(x0+0.07, w*0.45, z0), attack)
		if cs.crew >= 4 {
			// 푸루: 궁수 하나 더(히다스페스의 6인승 전차를 넷으로 줄임)
			ar := hl
			ar.Weapon = WBow
			humanMesh(m, st, ar, pc, v3(x0+cs.carL*0.55, w*0.5, z0), humanPose{})
		}
	} else {
		humanMesh(m, st, fighter, pc, v3(x0+0.07, w*0.3, z0), attack)
	}
	humanMesh(m, st, driver, pc, v3(cx, -w*0.15, z0), humanPose{})
}

package main

import "math"

// 고대 배 꼴 추가분: 수메르 갈대배, 메소포타미아 둥근 가죽배(쿠파), 팔미라 둥근 상선.
// 근거: docs/research/research_ancient2.md(배 항목).

// ancReedBoat: 역청을 바른 갈대 다발배. 양끝이 높이 솟아 안으로 말리고, 다발을 묶은 줄이 띠로 보인다.
func ancReedBoat(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, war bool) {
	L, W, H := h.L, h.W, h.H
	h.bowUp, h.sternUp, h.full, h.strakes = 0.22, 0.24, 2.0, 0
	h.wood = hexc(0x2e2a24)
	h.band = hexc(0xc8b07a).Mix(pc, 0.35)
	h.draw(m)
	m.Begin(1)
	m.SetMat(MatThatch)
	reed := hexc(0xb89a5a)
	// 묶은 줄(갈대 다발을 감은 띠)
	for i := 0; i < 7; i++ {
		t := -0.75 + float64(i)*0.25
		for _, sd := range []float64{-1, 1} {
			p := h.pt(t, sd, 0.15)
			q := h.pt(t, sd, 0.85)
			m.Rod(p.Add(v3(0, sd*0.004, 0)), q.Add(v3(0, sd*0.004, 0)), 0.006, 0.006, 3, reed)
		}
	}
	// 양끝: 위로 솟아 안으로 말린 다발
	for _, e := range []float64{1, -1} {
		z := h.sheer(e)
		x := e * L
		a := v3(x, 0, z-0.02)
		b := v3(x+e*0.06, 0, z+0.12)
		c := v3(x+e*0.02, 0, z+0.22)
		d := v3(x-e*0.04, 0, z+0.2)
		m.Rod(a, b, 0.03, 0.024, 6, h.wood)
		m.Rod(b, c, 0.024, 0.016, 6, h.wood)
		m.Rod(c, d, 0.016, 0.01, 5, h.wood)
		m.Rod(b.Add(v3(0, 0, -0.03)), b.Add(v3(0, 0, -0.01)), 0.027, 0.027, 6, reed)
	}
	if kind == "fishing" {
		paddles(m, h, 3, anim, hexc(0x8a6a44), st.Skin)
		return
	}
	// 갈대 거적 돛(가늘고 높은 사각)
	mh := 0.52
	mast(m, 0.02, H-0.03, mh, 0.012, hexc(0x8a6a44))
	squareSail(m, 0.02, H+0.14, H+mh-0.02, 0.2, hexc(0xc8b07a), pc, 5, hexc(0x8a6a44))
	if war {
		ancOars(m, h, 6+tier, -L*0.55, L*0.55, 0.2, anim, hexc(0x8a6a44))
		shieldRow(m, h, 5, pc, hexc(0x8a6a3a), 0.022)
	} else {
		paddles(m, h, 5, anim, hexc(0x8a6a44), st.Skin)
	}
	_ = W
}

// ancKuphar: 버들 뼈대에 가죽을 씌운 둥근 배(헤로도토스 1.194). 둘이 서서 젓고 짐을 싣는다.
func ancKuphar(m *Mesh, kind string, pc RGB, anim float64) {
	r := 0.24
	if kind == "transport" || kind == "cog" {
		r = 0.32
	}
	hide := hexc(0x8a6a4a)
	m.Begin(1)
	m.SetMat(MatCloth)
	m.Lathe(0, 0, -0.04, 0.17, [][2]float64{{0, r * 0.62}, {0.35, r * 0.92}, {0.75, r}, {1, r * 0.97}}, 16, hide, true)
	m.SetMat(MatFlat)
	// 버들 뼈대 줄과 플레이어 색 테
	for k := 0; k < 3; k++ {
		z := 0.0 + float64(k)*0.04
		rr := r * (0.88 + 0.04*float64(k))
		m.Lathe(0, 0, z, 0.005, [][2]float64{{0, rr + 0.002}, {1, rr + 0.002}}, 16, hide.Scale(0.65), false)
	}
	m.Lathe(0, 0, 0.12, 0.012, [][2]float64{{0, r * 0.98}, {1, r * 0.98}}, 16, pc, false)
	if kind == "cog" {
		m.SetMat(MatThatch)
		m.Lathe(0, 0, .093, .181, [][2]float64{{0, .106}, {.43, .135}, {.85, .093}, {1, .02}}, 12, hexc(0xc49a51), true)
		m.Cylinder(0, 0, .164, .016, .137, 12, hide.Scale(.62))
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			m.Rod(v3(.132*math.Cos(a), .132*math.Sin(a), .176), v3(0, 0, .28), .005, .005, 3, hide.Scale(.7))
		}
	} else if kind == "transport" {
		m.SetMat(MatPlank)
		for _, s := range []float64{-1, 1} {
			y := s * r * .62
			m.Box(-.16, y-.044, .12, .16, y+.044, .155, hide.Scale(.6), hexc(0xd4ac73))
		}
	} else {
		for _, s := range []float64{-1, 1} {
			deckJar(m, 0, s*r*.38, 0, hexc(0xb86a3a))
		}
	}
	// 서서 젓는 두 사람
	for _, sd := range []float64{-1, 1} {
		x := sd * r * 0.55
		m.SetMat(MatCloth)
		m.Rod(v3(x, 0, 0.0), v3(x, 0, 0.2), 0.03, 0.026, 6, hexc(0xe8dcc0))
		m.SetMat(MatSkin)
		m.Sphere(x, 0, 0.24, 0.026, 6, hexc(0xb08a60))
		m.SetMat(MatPlank)
		sw := math.Sin(anim*2*math.Pi+sd) * 0.05
		m.Rod(v3(x, 0.04, 0.18), v3(x+sw, 0.16, -0.08), 0.007, 0.007, 3, hexc(0x8a6a44))
	}
}

// ancMerchant: 팔미라 사람의 둥근 상선(로마 시대형): 충각 없음, 큰 사각돛과 이물 쪽으로 기운 작은 돛(아르테몬), 백조목 고물
func ancMerchant(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, war bool, cloth RGB) {
	L, W, H := h.L, h.W, h.H
	h.bowUp, h.sternUp, h.full, h.bottom, h.strakes = 0.05, 0.12, 1.7, 0.55, 3
	h.draw(m)
	m.Begin(1)
	m.SetMat(MatPlank)
	sz := h.sheer(-1)
	// 백조목 고물: 위로 솟아 앞으로 굽은 목과 머리
	a := v3(-L, 0, sz)
	b := v3(-L*1.08, 0, sz+0.13)
	c := v3(-L*1.0, 0, sz+0.22)
	m.Rod(a, b, 0.022, 0.016, 5, h.wood)
	m.Rod(b, c, 0.016, 0.011, 5, h.wood)
	m.Sphere(c.X+0.012, 0, c.Z+0.006, 0.018, 5, hexc(0xe8dcc0))
	m.Rod(v3(c.X+0.02, 0, c.Z+0.006), v3(c.X+0.05, 0, c.Z-0.004), 0.007, 0.002, 4, hexc(0xc8a040))
	// 고물 선실
	m.Box(-L*0.82, -W*0.55, H-0.02, -L*0.55, W*0.55, H+0.08, h.wood.Scale(1.2), h.band)
	// 큰 사각돛
	mh := ternF(kind == "fishing", 0.42, 0.66)
	mast(m, 0.0, H-0.03, mh, 0.016, h.wood)
	squareSail(m, 0.0, H+0.14, H+mh-0.02, ternF(kind == "fishing", 0.18, 0.32), cloth, pc, 0, h.wood)
	// 아르테몬: 이물에서 앞으로 기운 돛대와 작은 돛
	if kind != "fishing" {
		bow := v3(L*0.9, 0, h.sheer(0.9))
		tip := bow.Add(v3(0.16, 0, 0.18))
		m.SetMat(MatLog)
		m.Rod(bow, tip, 0.009, 0.007, 4, h.wood)
		m.SetMat(MatCloth)
		m.Face(cloth.Scale(0.95), tip.Add(v3(-0.03, -0.09, -0.01)), tip.Add(v3(-0.03, 0.09, -0.01)), tip.Add(v3(-0.08, 0.09, -0.13)), tip.Add(v3(-0.08, -0.09, -0.13)))
	}
	if war {
		// 호위선: 노 한 단과 궁수 자리 방패 줄
		ancOars(m, h, 7+tier, -L*0.5, L*0.55, 0.2, anim, h.wood)
		shieldRow(m, h, 6+tier, pc, hexc(0x7a2a3a), 0.026)
		if tier > 0 {
			fightingBenches(m, h, pc, tier)
		}
	}
	_ = st
}

// ancEgyptWarship: 메디넷 하부 해전 부조의 전선: 노란 사자머리 이물, 낮고 장식 없는 고물,
// 돛대 꼭대기 망대, 줄로 걷는 넓은 사각돛(세로 브레일 줄), 노 1단, 뱃전의 궁수.
func ancEgyptWarship(m *Mesh, h *hull, kind string, pc RGB, anim float64, tier int, cloth RGB) {
	L, W, H := h.L, h.W, h.H
	h.bowUp, h.sternUp, h.full, h.bottom, h.strakes = 0.06, 0.08, 2.2, 0.35, 3
	h.wood = hexc(0x8a6a3a)
	h.band = hexc(0x2a6aa8).Mix(pc, 0.3)
	h.draw(m)
	m.Begin(1)
	gold := hexc(0xc8a040)
	bz := h.sheer(1)
	// 사자머리: 둥근 머리, 작은 귀 둘, 주둥이
	m.SetMat(MatMetal)
	hd := v3(L*1.02, 0, bz+0.06)
	m.Rod(v3(L*0.96, 0, bz-0.02), hd, 0.03, 0.03, 6, gold)
	m.Sphere(hd.X, 0, hd.Z, 0.045, 8, gold)
	m.Sphere(hd.X+0.04, 0, hd.Z-0.01, 0.024, 6, gold.Scale(0.9))
	for _, sd := range []float64{-1, 1} {
		m.Cone(hd.X-0.01, sd*0.028, hd.Z+0.03, 0.025, 0.012, 4, gold.Scale(0.85))
	}
	m.SetMat(MatFlat)
	for _, sd := range []float64{-1, 1} {
		m.Sphere(hd.X+0.03, sd*0.022, hd.Z+0.012, 0.006, 4, hexc(0x1a1410))
	}
	// 키잡이 노
	m.SetMat(MatPlank)
	for _, sd := range []float64{-1, 1} {
		m.Rod(v3(-L*0.85, sd*W*0.6, H+0.08), v3(-L*1.05, sd*W*1.05, -0.04), 0.008, 0.008, 3, h.wood)
	}
	// 돛대와 망대, 넓은 사각돛과 브레일 줄
	mh := 0.62
	mast(m, 0.04, H-0.03, mh, 0.014, h.wood)
	m.Box(0.01, -0.035, H+mh-0.04, 0.07, 0.035, H+mh+0.02, h.wood.Scale(0.85), h.wood)
	sw := 0.34
	squareSail(m, 0.04, H+0.16, H+mh-0.06, sw, cloth, pc, 0, h.wood)
	m.SetMat(MatFlat)
	for k := -2; k <= 2; k++ {
		y := float64(k) * sw * 0.33
		m.Rod(v3(0.06, y, H+0.17), v3(0.06, y, H+mh-0.07), 0.003, 0.003, 3, hexc(0xb8a880))
	}
	// 노 1단과 뱃전의 궁수(작게)
	ancOars(m, h, 8+tier, -L*0.5, L*0.55, 0.15, anim, h.wood)
	for i := 0; i < 3; i++ {
		x := -L*0.3 + float64(i)*L*0.3
		m.SetMat(MatSkin)
		m.Rod(v3(x, W*0.55, H), v3(x, W*0.55, H+0.13), 0.018, 0.016, 5, hexc(0xb07a50))
		m.Sphere(x, W*0.55, H+0.155, 0.018, 5, hexc(0x14100e))
	}
}

// ancEastBoat: 상의 널배와 고조선의 긴 통나무배(돛 없음)
func ancEastBoat(m *Mesh, h *hull, arch int, kind string, st *ArtStyle, pc RGB, anim float64, tier int, war bool) {
	L, W, H := h.L, h.W, h.H
	if arch == aaPlank {
		// 짧고 폭 넓은 널배: 뭉툭한 양끝, 흑칠 선체에 붉은 띠, 가로 칸막이, 삿대
		h.L, h.W = L*0.8, W*1.25
		L, W = h.L, h.W
		h.bowUp, h.sternUp, h.full, h.bottom, h.strakes = 0.04, 0.05, 3.2, 0.7, 3
		h.bowW, h.sternW = 0.55, 0.6
		h.wood = hexc(0x2a1a14)
		h.band = hexc(0xa82a1a).Mix(pc, 0.3)
		h.draw(m)
		m.Begin(1)
		m.SetMat(MatPlank)
		for _, x := range []float64{-L * 0.35, 0, L * 0.35} {
			m.Box(x-0.012, -W*0.85, H-0.06, x+0.012, W*0.85, H-0.005, hexc(0xa82a1a), hexc(0x8a2a1a))
		}
		// 삿대
		m.SetMat(MatLog)
		m.Rod(v3(-L*0.7, W*0.4, H+0.25), v3(-L*1.1, W*0.9, -0.08), 0.008, 0.008, 3, hexc(0x8a6a44))
		if kind != "fishing" {
			paddles(m, h, 4+tier, anim, hexc(0x8a6a44), st.Skin)
		}
		if war {
			shieldRow(m, h, 5, pc, hexc(0xa82a1a), 0.02)
		}
		return
	}
	// 고조선: 길고 좁은 통나무배, 노꾼 한 줄, 이물에 선 작살잡이
	h.L, h.W = L*1.1, W*0.7
	L, W = h.L, h.W
	h.bowUp, h.sternUp, h.full, h.bottom, h.strakes = 0.05, 0.04, 2.2, 0.3, 2
	h.wood = hexc(0x6a4a2a)
	h.band = hexc(0x4a8a6a).Mix(pc, 0.35)
	h.draw(m)
	paddles(m, h, ternI(kind == "fishing", 5, 9+tier), anim, hexc(0x8a6a44), st.Skin)
	m.Begin(1)
	x := L * 0.75
	m.SetMat(MatCloth)
	m.Rod(v3(x, 0, H), v3(x, 0, H+0.14), 0.02, 0.018, 5, hexc(0xd8ccb0))
	m.SetMat(MatSkin)
	m.Sphere(x, 0, H+0.165, 0.018, 5, st.Skin)
	m.SetMat(MatFlat)
	m.Sphere(x-0.004, 0, H+0.19, 0.01, 4, hexc(0x1a1410)) // 상투
	m.Rod(v3(x-0.04, 0.02, H+0.1), v3(x+0.2, 0.03, H+0.2), 0.005, 0.004, 3, hexc(0x8a6a44))
	m.Rod(v3(x+0.2, 0.03, H+0.2), v3(x+0.23, 0.03, H+0.21), 0.006, 0.001, 3, hexc(0x4a8a6a)) // 청동 작살 촉
	if war {
		shieldRow(m, h, 6, pc, hexc(0x6a4a2a), 0.018)
	}
}

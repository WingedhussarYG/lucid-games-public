package main

import "math"

// 동북아 배(4.5): 조선 판옥선·거북선, 명 정크 고물, 일본 돛.
//   판옥선: 평저 선체 위 판옥(방패판 벽), 윗갑판 여장(성가퀴), 붉은 기둥 장대, 가로 살 박은 네모 돛, 오방기.
//   거북선: 밝은 소나무 선체와 노 열 쌍, 틀 짠 네모 판 벽(판마다 둥근 포혈, 아래 판에 구름 무늬),
//           송곳을 줄지어 박은 낮은 둥근 지붕, 지붕을 뚫은 돛대 둘과 긴 네모 돛, 이물의 큰 용머리와 귀면, 고물 깃발과 키.
//   정크: 말굽 모양으로 솟은 고물 판(그림), 뱃전 흰·붉은 띠.

// rectBattenSail: 가로 살을 박은 긴 네모 돛(배 길이 방향, 조선 돛). 돛 끝 줄(아딧줄)이 고물 쪽으로 모인다.
func rectBattenSail(m *Mesh, x, z0, z1, w float64, cloth, wood RGB, n int) {
	m.Begin(1)
	old := m.SetMat(MatCloth)
	defer m.SetMat(old)
	y := 0.02
	xf, xa := x+w*0.32, x-w*0.68
	a, b := v3(xa, y, z1), v3(xf, y, z1)
	c, d := v3(xf, y, z0), v3(xa, y, z0)
	mid := func(p, q V3) V3 { return lerp3(p, q, 0.5).Add(v3(0, 0.03, 0)) }
	m1, m2 := mid(a, b), mid(d, c)
	m.Face(cloth, a, m1, m2, d)
	m.Face(cloth.Scale(0.95), m1, b, c, m2)
	m.SetMat(MatFlat)
	sheet := v3(xa-w*0.35, 0, z0-0.04)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p, q, r := lerp3(a, d, t), lerp3(m1, m2, t), lerp3(b, c, t)
		for _, dy := range []float64{0.007, -0.006} {
			o := v3(0, dy, 0)
			m.Rod(p.Add(o), q.Add(o), 0.004, 0.004, 3, wood.Scale(0.55))
			m.Rod(q.Add(o), r.Add(o), 0.004, 0.004, 3, wood.Scale(0.55))
		}
		if i%2 == 1 {
			m.Rod(p, sheet, 0.002, 0.002, 3, hexc(0x3a2c1e))
		}
	}
	// 돛 가장자리 줄
	m.Rod(a, d, 0.003, 0.003, 3, hexc(0x5a4630))
	m.Rod(b, c, 0.003, 0.003, 3, hexc(0x5a4630))
}

// obangFlag: 장대 끝의 네모 깃발(오방색)
func obangFlag(m *Mesh, x, y, z, h, fw float64, col, pole RGB) {
	m.Rod(v3(x, y, z), v3(x, y, z+h), 0.004, 0.004, 3, pole)
	m.Face(col, v3(x, y, z+h), v3(x-fw, y+0.008, z+h-0.01), v3(x-fw, y+0.008, z+h-fw*0.85), v3(x, y, z+h-fw*0.8))
}

var obang = []RGB{hexc(0x2a4a9a), hexc(0xb82a24), hexc(0xd8b030), hexc(0xe8e4d8), hexc(0x1e1e22)}

// 조선 판옥선: 평저 선체 위 판옥, 윗갑판 여장과 장대(지휘소), 네모 돛 둘, 오방기
func shipKorea(m *Mesh, h *hull, kind string, st *ArtStyle, pc RGB, anim float64, tier int, big bool) {
	h.bowUp, h.sternUp = 0.05, 0.1
	h.bowW, h.sternW, h.full, h.bottom, h.strakes = 0.6, 0.62, 4, 0.18, 4
	h.wood = hexc(0x9a7a50) // 칠하지 않은 소나무
	h.band = h.wood.Scale(0.78)
	h.draw(m)
	L, H := h.L, h.H
	wood := h.wood
	sailC := hexc(0xddd2b6) // 무명 돛
	if kind == "cog" {
		// The two merchant sails keep their masthead positions above the hold.
		for i, x := range []float64{L * .42, -L * .42} {
			hh := .62 - .08*float64(i)
			mast(m, x, H-.03, hh+.13, .017, wood)
			rectBattenSail(m, x+.02, H+.22, H+.12+hh*.93, .30, sailC, wood, 7)
		}
		return
	}
	if kind == "fishing" || kind == "transport" && tier == 0 {
		mast(m, 0, H-0.03, 0.45, 0.015, wood)
		rectBattenSail(m, 0.02, H+0.06, H+0.42, 0.26, sailC, wood, 6)
		return
	}
	// 판옥: 방패판을 세워 두른 높은 갑판집
	m.Begin(1)
	m.SetMat(MatPlank)
	x0, x1 := -L*0.84, L*0.8
	w := h.W * 1.06
	top := H + 0.12
	m.Box(x0, -w, H-0.03, x1, w, top, wood.Scale(0.9), wood.Mix(hexc(0xc8a878), 0.3))
	m.SetMat(MatFlat)
	np := 9
	for i := 0; i <= np; i++ {
		x := x0 + (x1-x0)*float64(i)/float64(np)
		for _, s := range []float64{-1, 1} {
			// 방패판 이음
			m.Face(wood.Scale(0.62), v3(x-0.003, s*(w+0.002), H-0.02), v3(x+0.003, s*(w+0.002), H-0.02), v3(x+0.003, s*(w+0.002), top), v3(x-0.003, s*(w+0.002), top))
			if i == np {
				continue
			}
			// 총통 구멍(아래)과 활 쏘는 구멍(위)
			xc := x + (x1-x0)/float64(np)/2
			m.Face(hexc(0x161010), v3(xc-0.013, s*(w+0.003), H+0.03), v3(xc+0.013, s*(w+0.003), H+0.03), v3(xc+0.013, s*(w+0.003), H+0.058), v3(xc-0.013, s*(w+0.003), H+0.058))
			m.Face(hexc(0x161010), v3(xc-0.005, s*(w+0.003), H+0.08), v3(xc+0.005, s*(w+0.003), H+0.08), v3(xc+0.005, s*(w+0.003), H+0.105), v3(xc-0.005, s*(w+0.003), H+0.105))
			if (big || kind == "cannon") && i%2 == 0 {
				m.SetMat(MatMetal)
				p := v3(xc, s*(w+0.003), H+0.044)
				m.Rod(p, p.Add(v3(0, s*0.035, 0)), 0.008, 0.007, 4, hexc(0x3a3a34))
				m.SetMat(MatFlat)
			}
		}
	}
	// 윗갑판 여장(성가퀴)
	m.SetMat(MatPlank)
	m.Crenel(x0, -w, x1, w, top, 0.03, wood.Scale(0.8))
	// 장대: 붉은 기둥, 난간, 팔작지붕(큰 배는 2층)
	m.Begin(1)
	ax0, ax1, aw := -L*0.14, L*0.22, w*0.5
	floors := 1
	if big || tier >= 2 || kind == "cannon" {
		floors = 2
	}
	z := top
	for f := 0; f < floors; f++ {
		k := 1 - 0.18*float64(f)
		fx0, fx1, fw := ax0*k, ax1*k, aw*k
		m.SetMat(MatFlat)
		for _, x := range []float64{fx0, fx1} {
			for _, s := range []float64{-1, 1} {
				m.Rod(v3(x, s*fw, z), v3(x, s*fw, z+0.09), 0.007, 0.007, 4, hexc(0x9a2a1e))
			}
		}
		m.SetMat(MatPlank)
		m.Box(fx0, -fw, z+0.005, fx1, fw, z+0.02, hexc(0x7a3a24), wood.Mix(hexc(0xc8a878), 0.3))
		z += 0.09
		m.SetMat(MatTile)
		m.CurvedHip(fx0-0.03, -fw-0.03, fx1+0.03, fw+0.03, z, 0.055, 0.025, hexc(0x3a3e44))
		m.SetMat(MatFlat)
		// 처마 밑 단청 띠
		m.Face(hexc(0x2a7a6a), v3(fx0-0.03, fw+0.031, z-0.004), v3(fx1+0.03, fw+0.031, z-0.004), v3(fx1+0.03, fw+0.031, z+0.006), v3(fx0-0.03, fw+0.031, z+0.006))
		m.Face(hexc(0x2a7a6a), v3(fx0-0.03, -fw-0.031, z-0.004), v3(fx1+0.03, -fw-0.031, z-0.004), v3(fx1+0.03, -fw-0.031, z+0.006), v3(fx0-0.03, -fw-0.031, z+0.006))
		z += 0.04
	}
	// 돛대 둘과 네모 돛
	xs := []float64{L * 0.42, -L * 0.42}
	for i, xm := range xs {
		hh := 0.62 - 0.08*float64(i)
		mast(m, xm, top-0.02, hh, 0.017, wood)
		rectBattenSail(m, xm+0.02, top+0.1, top+hh*0.93, 0.3, sailC, wood, 7)
	}
	// 오방기(여장 둘레)와 수자기(플레이어 색)
	m.Begin(1)
	m.SetMat(MatCloth)
	for i := 0; i < 5; i++ {
		x := x0 + 0.05 + (x1-x0-0.1)*float64(i)/4
		for _, s := range []float64{-1, 1} {
			if (i+int(s+1)/2)%2 == 1 {
				continue
			}
			obangFlag(m, x, s*w, top, 0.13, 0.05, obang[i], wood.Scale(0.6))
		}
	}
	obangFlag(m, x1-0.03, 0, top, 0.28, 0.11, pc, wood.Scale(0.6))
	obangFlag(m, x0+0.03, 0, top, 0.26, 0.1, pc, wood.Scale(0.6))
	m.SetMat(MatFlat)
	oars(m, h, 8+tier, -L*0.62, L*0.56, anim, wood)
}

// 거북선: 사진 속 복원 모형과 『이충무공전서』 그림을 따른다.
func turtleShip(m *Mesh, st *ArtStyle, pc RGB, anim float64, tier int) {
	L, W, H := shipDims("turtle")
	wood := hexc(0xb08c5c) // 밝은 소나무
	h := &hull{wood: wood, band: wood.Scale(0.82)}
	h.L, h.W, h.H = L, W, H
	h.bowUp, h.sternUp = 0.07, 0.11
	h.bowW, h.sternW, h.full, h.bottom, h.strakes = 0.5, 0.55, 4, 0.2, 4
	h.draw(m)
	// ---- 상장 벽: 틀을 짠 네모 판(판마다 둥근 포혈, 아랫줄 몇 칸엔 구름 무늬) ----
	m.Begin(1)
	x0, x1 := -L*0.8, L*0.84
	wz0, wz1 := H-0.02, H+0.14
	np := 10
	panel := hexc(0xd2b386)
	frame := hexc(0x6a4a2a)
	half := func(x float64) float64 { return h.half(x/L)*1.03 + 0.004 }
	wallPt := func(x, s, z float64) V3 { return v3(x, s*half(x), z) }
	zr := wz0 + (wz1-wz0)*0.38 // 아랫줄·윗줄 경계
	for _, s := range []float64{-1, 1} {
		for i := 0; i < np; i++ {
			xa := x0 + (x1-x0)*float64(i)/float64(np)
			xb := x0 + (x1-x0)*float64(i+1)/float64(np)
			m.SetMat(MatPlank)
			m.Face(panel.Scale(0.92), wallPt(xa, s, wz0), wallPt(xb, s, wz0), wallPt(xb, s, zr), wallPt(xa, s, zr))
			m.Face(panel, wallPt(xa, s, zr), wallPt(xb, s, zr), wallPt(xb, s, wz1), wallPt(xa, s, wz1))
			m.SetMat(MatFlat)
			o := v3(0, s*0.003, 0)
			// 둥근 포혈(윗줄 판 가운데)
			xc := (xa + xb) / 2
			c := wallPt(xc, s, (zr+wz1)/2).Add(o)
			var pts []V3
			for k := 0; k < 8; k++ {
				an := float64(k) / 8 * 2 * math.Pi
				pts = append(pts, c.Add(v3(math.Cos(an)*0.017, 0, math.Sin(an)*0.017)))
			}
			m.Face(hexc(0x120c08), pts...)
			// 구름 무늬(쪽빛·보라, 아랫줄 몇 칸)
			if (i+int(s+1)/2)%3 == 1 {
				cc := wallPt(xc, s, (wz0+zr)/2).Add(o)
				col := ternRGB(i%2 == 0, hexc(0x3a4a9a), hexc(0x6a4a8a))
				for k := -1; k <= 1; k++ {
					p := cc.Add(v3(float64(k)*0.016, 0, 0.004*float64(k*k)))
					var q []V3
					for j := 0; j < 6; j++ {
						an := float64(j) / 6 * 2 * math.Pi
						q = append(q, p.Add(v3(math.Cos(an)*0.011, 0, math.Sin(an)*0.008)))
					}
					m.Face(col, q...)
				}
			}
		}
		// 틀: 세로 기둥과 가로 띠
		for i := 0; i <= np; i++ {
			x := x0 + (x1-x0)*float64(i)/float64(np)
			p0, p1 := wallPt(x, s, wz0).Add(v3(0, s*0.004, 0)), wallPt(x, s, wz1).Add(v3(0, s*0.004, 0))
			m.Face(frame, p0.Add(v3(-0.004, 0, 0)), p0.Add(v3(0.004, 0, 0)), p1.Add(v3(0.004, 0, 0)), p1.Add(v3(-0.004, 0, 0)))
		}
		for _, zz := range []float64{wz0 + 0.004, zr, wz1 - 0.004} {
			for i := 0; i < np; i++ {
				xa := x0 + (x1-x0)*float64(i)/float64(np)
				xb := x0 + (x1-x0)*float64(i+1)/float64(np)
				a, b := wallPt(xa, s, zz).Add(v3(0, s*0.004, 0)), wallPt(xb, s, zz).Add(v3(0, s*0.004, 0))
				m.Face(frame, a.Add(v3(0, 0, -0.004)), b.Add(v3(0, 0, -0.004)), b.Add(v3(0, 0, 0.004)), a.Add(v3(0, 0, 0.004)))
			}
		}
	}
	// 앞·뒤 벽
	m.SetMat(MatPlank)
	for _, x := range []float64{x0, x1} {
		m.Face(panel.Scale(0.88), wallPt(x, -1, wz0), wallPt(x, 1, wz0), wallPt(x, 1, wz1), wallPt(x, -1, wz1))
	}
	// ---- 지붕: 낮게 둥근 판 지붕에 송곳을 줄지어 박았다 ----
	m.Begin(1)
	rh := 0.075
	roof := func(u, v float64) V3 {
		x := x0 + (x1-x0)*u
		hw := half(x) + 0.012
		end := math.Sin(math.Pi * (0.06 + 0.88*u))
		z := wz1 + rh*math.Cos(v*math.Pi/2)*(0.7+0.3*end)
		return v3(x, v*hw, z)
	}
	nx, ny := 12, 6
	plate := hexc(0x5a4028)
	m.SetMat(MatPlank)
	for i := 0; i < nx; i++ {
		for j := 0; j < ny; j++ {
			u0, u1 := float64(i)/float64(nx), float64(i+1)/float64(nx)
			v0, v1 := -1+2*float64(j)/float64(ny), -1+2*float64(j+1)/float64(ny)
			c := ternRGB((i+j)%2 == 0, plate, plate.Scale(0.86))
			m.Face(c, roof(u0, v0), roof(u1, v0), roof(u1, v1), roof(u0, v1))
		}
	}
	// 앞뒤 끝 막음(박공)
	for _, u := range []float64{0, 1} {
		var pts []V3
		for j := 0; j <= ny; j++ {
			pts = append(pts, roof(u, -1+2*float64(j)/float64(ny)))
		}
		m.Face(plate.Scale(0.8), pts...)
	}
	// 송곳: 지붕 가운데 길을 빼고 줄지어
	m.SetMat(MatMetal)
	for i := 1; i < 15; i++ {
		u := float64(i) / 15
		for _, v := range []float64{-0.88, -0.64, -0.38, 0.38, 0.64, 0.88} {
			p := roof(u, v)
			m.Cone(p.X, p.Y, p.Z-0.003, 0.03, 0.006, 4, hexc(0xb8b8b0))
		}
	}
	rtop := wz1 + rh
	// ---- 돛대 둘과 긴 네모 돛 ----
	for i, xm := range []float64{L * 0.3, -L * 0.22} {
		hh := 0.56 - 0.06*float64(i)
		mast(m, xm, wz1, hh+0.04, 0.015, wood.Scale(0.8))
		rectBattenSail(m, xm+0.02, rtop+0.07, wz1+hh, 0.26, hexc(0xe2d8bc), wood, 7)
	}
	// ---- 이물: 앞 벽에 붙인 큰 용머리(입을 벌리고 뿔은 뒤로), 아래 귀면 ----
	dragonHead(m, v3(x1-0.03, 0, wz1-0.03), 2, 0.35, hexc(0x7a4a24), hexc(0xd8b040))
	m.Begin(1)
	m.SetMat(MatFlat)
	bp := h.pt(1, 0, 0.35).Add(v3(0.006, 0, 0))
	fw := h.half(1) * 0.75
	m.Face(hexc(0x3a2a20), bp.Add(v3(0, -fw, -0.045)), bp.Add(v3(0, fw, -0.045)), bp.Add(v3(0, fw, 0.045)), bp.Add(v3(0, -fw, 0.045)))
	for _, s := range []float64{-1, 1} {
		e := bp.Add(v3(0.003, s*fw*0.45, 0.018))
		m.Face(hexc(0xf0e0b0), e.Add(v3(0, -0.014, -0.01)), e.Add(v3(0, 0.014, -0.01)), e.Add(v3(0, 0.01, 0.011)), e.Add(v3(0, -0.01, 0.011)))
		m.Face(hexc(0xb02a1a), e.Add(v3(0.002, -0.005, -0.004)), e.Add(v3(0.002, 0.005, -0.004)), e.Add(v3(0.002, 0, 0.005)))
		// 뿔
		m.Face(hexc(0xd8b040), bp.Add(v3(0.002, s*fw*0.7, 0.04)), bp.Add(v3(0.002, s*fw*0.95, 0.075)), bp.Add(v3(0.002, s*fw*0.5, 0.045)))
	}
	mouth := bp.Add(v3(0.003, 0, -0.022))
	m.Face(hexc(0xb02a1a), mouth.Add(v3(0, -fw*0.6, 0)), mouth.Add(v3(0, fw*0.6, 0)), mouth.Add(v3(0, 0, -0.02)))
	for k := -2; k <= 2; k++ {
		tp := mouth.Add(v3(0.001, float64(k)*fw*0.2, 0))
		m.Face(hexc(0xf0ece0), tp.Add(v3(0, -0.006, 0)), tp.Add(v3(0, 0.006, 0)), tp.Add(v3(0, 0, -0.012)))
	}
	// ---- 고물: 키와 술 달린 깃발 ----
	m.SetMat(MatPlank)
	sz := h.sheer(-1)
	m.Box(-L*1.07, -0.012, -0.03, -L*0.98, 0.012, sz-0.02, wood.Scale(0.7), wood.Scale(0.8))
	m.Rod(v3(-L*1.0, 0, sz-0.04), v3(-L*1.1, 0, sz+0.06), 0.008, 0.008, 4, wood.Scale(0.7))
	m.SetMat(MatFlat)
	fx := x0 + 0.04
	pz := rtop
	m.Rod(v3(fx, 0, wz1), v3(fx, 0, pz+0.36), 0.005, 0.005, 3, wood.Scale(0.6))
	fl := []V3{v3(fx, 0, pz+0.35), v3(fx-0.15, 0.01, pz+0.34), v3(fx-0.15, 0.01, pz+0.22), v3(fx, 0, pz+0.21)}
	m.Face(pc, fl...)
	fringe := hexc(0xe8c840)
	for k := 0; k < 6; k++ {
		x := fx - 0.15*float64(k)/6
		m.Face(fringe, v3(x, 0.006, pz+0.212), v3(x-0.025, 0.007, pz+0.212), v3(x-0.0125, 0.007, pz+0.19))
	}
	for k := 0; k < 4; k++ {
		zz := pz + 0.34 - 0.12*float64(k)/4
		m.Face(fringe, v3(fx-0.15, 0.01, zz), v3(fx-0.15, 0.01, zz-0.03), v3(fx-0.172, 0.011, zz-0.015))
	}
	if tier >= 1 {
		// 정예: 이물 쪽에 수자기 하나 더
		m.Rod(v3(x1-0.06, 0, wz1), v3(x1-0.06, 0, pz+0.26), 0.004, 0.004, 3, wood.Scale(0.6))
		m.Face(hexc(0xe8dcc0), v3(x1-0.06, 0, pz+0.26), v3(x1-0.18, 0.01, pz+0.25), v3(x1-0.18, 0.01, pz+0.15), v3(x1-0.06, 0, pz+0.16))
	}
	// ---- 노: 한쪽 열, 아래 선체에서 비스듬히 ----
	oars(m, h, 10, -L*0.68, L*0.62, anim, wood.Scale(0.85))
}

// junkStern: 정크의 말굽 모양으로 솟은 고물 판(붉은 칠에 금빛 해)과 뱃전 띠
func junkStern(m *Mesh, h *hull, pc RGB, painted RGB) {
	m.Begin(1)
	old := m.SetMat(MatPlank)
	defer m.SetMat(old)
	z := h.sheer(-1)
	hw := h.half(-1) + 0.01
	x := -h.L - 0.005
	pts := []V3{v3(x, -hw, z-0.02), v3(x-0.02, -hw*1.15, z+0.1), v3(x-0.03, -hw*0.7, z+0.17), v3(x-0.032, 0, z+0.19), v3(x-0.03, hw*0.7, z+0.17), v3(x-0.02, hw*1.15, z+0.1), v3(x, hw, z-0.02)}
	m.Face(painted, pts...)
	m.SetMat(MatFlat)
	c := v3(x-0.025, 0, z+0.09)
	var sun []V3
	for k := 0; k < 8; k++ {
		an := float64(k) / 8 * 2 * math.Pi
		sun = append(sun, c.Add(v3(-0.003, math.Cos(an)*0.035, math.Sin(an)*0.035)))
	}
	m.Face(hexc(0xd8b040), sun...)
	// 뱃전 띠(흰·플레이어 색)
	for _, side := range []float64{-1, 1} {
		for i := 0; i < 10; i++ {
			t0, t1 := -0.95+1.9*float64(i)/10, -0.95+1.9*float64(i+1)/10
			o := v3(0, side*0.004, 0)
			m.Face(hexc(0xe8e2d0), h.pt(t0, side, 0.06).Add(o), h.pt(t1, side, 0.06).Add(o), h.pt(t1, side, 0.11).Add(o), h.pt(t0, side, 0.11).Add(o))
			m.Face(pc.Mix(hexc(0xa82a24), 0.4), h.pt(t0, side, 0.11).Add(o), h.pt(t1, side, 0.11).Add(o), h.pt(t1, side, 0.15).Add(o), h.pt(t0, side, 0.15).Add(o))
		}
	}
}

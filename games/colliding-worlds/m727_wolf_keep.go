package main

import "math"

// 겨울 늑대들의 도시(p_vorlisk) 가운데 요새: 언덕 위 중부 유럽풍 성(독자 설계).
//
//	바깥 성벽(여덟모 성벽·버팀벽·돌출 총안·성가퀴, 높이가 다른 원탑) → 바깥 뜰(마구간·대장간)
//	→ 안쪽 성벽(더 높은 성벽·모서리 망루) → 안뜰(여러 층 본성탑·큰 홀·예배당·우물·작은 집).
//	정문은 언덕 비탈이 해자 건널목(45°)으로 내려가는 남동쪽 모서리에 있고, 문루(아치·내리닫이 쇠창살·
//	돌출 총안)에서 비탈길과 세 아치 돌다리가 얼어붙은 해자를 건넌다.
//	깃발과 늘어뜨린 기에는 이 지도만의 문장(짙은 청록 바탕에 은빛 늑대 머리와 흰 별)을 단다.
//
// 메시 좌표는 발자국(FP) 한 변이 1이다. 다리와 비탈길은 발자국 밖(해자까지) 지형 높이를 따라 내려간다.

// 요새 색
var (
	wkStone   = hexc(0xa9a69c) // 석회암 마름돌
	wkStoneL  = hexc(0xc4c1b6)
	wkStoneD  = hexc(0x8a877e)
	wkCourse  = hexc(0x7d7a71) // 돌 줄눈 띠
	wkStain   = hexc(0x6b6962) // 밑동 풍화 얼룩
	wkRock    = hexc(0x6f7276)
	wkRockL   = hexc(0x8b8f92)
	wkSlate   = hexc(0x3d4852)
	wkSlateL  = hexc(0x4f5b66)
	wkSnow    = hexc(0xeef2f5)
	wkSnowB   = hexc(0xd9e2ea)
	wkDark    = hexc(0x1d1f22)
	wkWood    = hexc(0x5b4532)
	wkWoodD   = hexc(0x3e2f22)
	wkIron    = hexc(0x2b2d30)
	wkPave    = hexc(0x9c9a92)
	wkField   = hexc(0x1f4a5a) // 문장 바탕
	wkWolf    = hexc(0xd9dee2) // 은빛 늑대
	wkBorder  = hexc(0x7a2e25)
	wkWater   = hexc(0x2c4b5a)
	wkIceEdge = hexc(0xc8d6df)
)

// wkHash: 같은 자리면 늘 같은 값(0~1). 돌 색 얼룩·눈 덩이 배치용.
func wkHash(a, b float64) float64 {
	v := math.Sin(a*127.1+b*311.7) * 43758.5453
	return v - math.Floor(v)
}

// wolfKeepGround: 요새 가운데를 0으로 한 지형 높이(메시 단위). 다리·비탈길을 지형에 붙이는 데 쓴다.
func wolfKeepGround(x, y float64) float64 {
	const s, fp = 120.0, .118
	z0 := wolfCellAt(wolfCenter.x, wolfCenter.y, s).z
	z := wolfCellAt(wolfCenter.x+x*fp, wolfCenter.y+y*fp, s).z
	return (z - z0) / fp
}

// wkFrame: 한 점과 방향(각도)으로 정한 국소 좌표. u = 방향, v = 왼쪽으로 직각.
type wkFrame struct{ x, y, c, s float64 }

func wkF(x, y, ang float64) wkFrame { return wkFrame{x, y, math.Cos(ang), math.Sin(ang)} }
func (f wkFrame) p(u, v, z float64) V3 {
	return v3(f.x+u*f.c-v*f.s, f.y+u*f.s+v*f.c, z)
}

// obox: 국소 좌표의 상자(u0..u1, v0..v1, z0..z1). 밑면은 그리지 않는다.
func (f wkFrame) obox(m *Mesh, u0, v0, u1, v1, z0, z1 float64, side, top RGB) {
	a, b, c, d := f.p(u0, v0, 0), f.p(u1, v0, 0), f.p(u1, v1, 0), f.p(u0, v1, 0)
	at := func(q V3, z float64) V3 { q.Z = z; return q }
	m.Face(top, at(a, z1), at(b, z1), at(c, z1), at(d, z1))
	m.Face(side, at(a, z0), at(b, z0), at(b, z1), at(a, z1))
	m.Face(side, at(b, z0), at(c, z0), at(c, z1), at(b, z1))
	m.Face(side, at(c, z0), at(d, z0), at(d, z1), at(c, z1))
	m.Face(side, at(d, z0), at(a, z0), at(a, z1), at(d, z1))
}

// quadV: 국소 v = vv 면(바깥쪽을 보는 벽면) 위의 사각형(u0..u1, z0..z1).
func (f wkFrame) quadV(m *Mesh, vv, u0, u1, z0, z1 float64, c RGB) {
	m.Face(c, f.p(u0, vv, z0), f.p(u1, vv, z0), f.p(u1, vv, z1), f.p(u0, vv, z1))
}

// archV: 국소 v = vv 면 위의 아치 구멍(가운데 u, 폭 w, 밑 z0, 아치 꼭대기 z1).
func (f wkFrame) archV(m *Mesh, vv, u, w, z0, z1 float64, c RGB) {
	pts := []V3{f.p(u-w/2, vv, z0), f.p(u+w/2, vv, z0)}
	spring := z1 - w/2
	for i := 0; i <= 6; i++ {
		a := float64(i) / 6 * math.Pi
		pts = append(pts, f.p(u+w/2*math.Cos(a), vv, spring+w/2*math.Sin(a)))
	}
	m.Face(c, pts...)
}

// wkWall: a→b 성벽. 바깥쪽은 가운데(ox, oy)에서 먼 쪽. 성가퀴·돌출 총안·버팀벽·줄눈·풍화·눈.
func wkWall(m *Mesh, ax, ay, bx, by, ox, oy, th, z0, h float64, machi, buttress bool) {
	dx, dy := bx-ax, by-ay
	l := math.Hypot(dx, dy)
	ang := math.Atan2(dy, dx)
	f := wkF((ax+bx)/2, (ay+by)/2, ang)
	// 바깥 방향이 +v 가 되게
	if nx, ny := -math.Sin(ang), math.Cos(ang); nx*((ax+bx)/2-ox)+ny*((ay+by)/2-oy) < 0 {
		f = wkF((ax+bx)/2, (ay+by)/2, ang+math.Pi)
	}
	hl, ht := l/2, th/2
	z1 := z0 + h
	tone := .94 + .1*wkHash(ax, by)
	m.SetMat(MatCut)
	f.obox(m, -hl, -ht, hl, ht, z0, z1, wkStone.Scale(tone), wkStoneL)
	m.SetMat(MatFlat)
	// 밑동 풍화 얼룩과 바닥 돌림띠(초석)
	f.obox(m, -hl, ht-.002, hl, ht+.008, z0, z0+.022, wkStoneD.Scale(tone), wkStoneD)
	f.quadV(m, ht+.0085, -hl, hl, z0+.022, z0+.032, wkStain)
	// 돌 줄눈 띠
	for z := z0 + .05; z < z1-.035; z += .034 {
		f.quadV(m, ht+.001, -hl, hl, z, z+.0035, wkCourse)
	}
	// 풍화: 성가퀴 아래로 흘러내린 얼룩 줄
	for u := -hl + .02; u < hl-.01; u += .021 {
		if r := wkHash(u*3, ay); r > .55 {
			f.quadV(m, ht+.0012, u-.003, u+.003, z1-.02-.05*r, z1-.004, wkStain.Mix(wkStone, .45))
		}
	}
	// 화살 구멍
	for u := -hl + .05; u < hl-.03; u += .075 {
		f.quadV(m, ht+.0015, u-.004, u+.004, z0+.05, z0+.05+h*.32, wkDark)
	}
	top := z1
	if machi {
		// 돌출 총안: 받침돌 줄 위로 성가퀴 난간이 바깥으로 튀어나온다
		for u := -hl + .012; u < hl-.006; u += .026 {
			f.obox(m, u-.006, ht, u+.006, ht+.016, z1-.03, z1, wkStoneD, wkStone)
			f.obox(m, u-.005, ht, u+.005, ht+.010, z1-.045, z1-.03, wkStoneD, wkStoneD)
		}
		f.obox(m, -hl, ht-.004, hl, ht+.018, z1, z1+.012, wkStone.Scale(tone*.97), wkStoneL)
		// 총안 틈(어둡게)
		for u := -hl + .025; u < hl-.01; u += .026 {
			f.quadV(m, ht+.0185, u-.004, u+.004, z1-.004, z1+.002, wkDark)
		}
		top = z1 + .012
	}
	// 성가퀴(바깥쪽 높은 난간 + 톱니, 안쪽 낮은 난간)
	vo := ht
	if machi {
		vo = ht + .014
	}
	f.obox(m, -hl, vo-.012, hl, vo, top, top+.012, wkStone.Scale(tone), wkStoneL)
	f.obox(m, -hl, -ht, hl, -ht+.008, top, top+.008, wkStone.Scale(tone), wkStoneL)
	n := int(l / .024)
	for i := 0; i < n; i += 2 {
		u := -hl + (float64(i)+.5)*l/float64(n)
		w := l / float64(n) / 2 * 1.1
		f.obox(m, u-w, vo-.012, u+w, vo, top+.012, top+.03, wkStone.Scale(tone), wkStoneL)
		// 톱니 위 눈
		if wkHash(u, ax) > .25 {
			f.obox(m, u-w*.9, vo-.011, u+w*.9, vo-.001, top+.03, top+.035, wkSnow, wkSnow)
		}
	}
	// 통로 위 눈
	f.obox(m, -hl, -ht+.008, hl, vo-.012, top, top+.003, wkSnowB, wkSnow)
	if buttress {
		// 버팀벽: 아래가 넓은 경사 기둥
		for u := -hl + .07; u < hl-.05; u += .13 {
			a0, a1 := f.p(u-.012, ht, z0), f.p(u+.012, ht, z0)
			b0, b1 := f.p(u-.012, ht+.03, z0), f.p(u+.012, ht+.03, z0)
			t0, t1 := f.p(u-.012, ht, z0+h*.72), f.p(u+.012, ht, z0+h*.72)
			m.SetMat(MatCut)
			m.Face(wkStoneD, b0, b1, t1, t0)
			m.Face(wkStone, a0, b0, t0)
			m.Face(wkStone, a1, b1, t1)
			m.SetMat(MatFlat)
			m.Face(wkSnow, t0, t1, f.p(u+.012, ht+.006, z0+h*.72-.004), f.p(u-.012, ht+.006, z0+h*.72-.004))
		}
	}
}

// wkTower: 둥근 탑(높이 h). 줄눈 고리, 화살 구멍, 돌출 총안 고리, 톱니, 원뿔 지붕(눈) 또는 평지붕.
func wkTower(m *Mesh, x, y, z0, r, h float64, roof bool, flag bool) {
	n := 14
	z1 := z0 + h
	m.SetMat(MatCut)
	// 아래는 살짝 넓다(경사진 밑동)
	m.Frustum(x, y, z0, .05, r*1.12, r, n, wkStoneD)
	m.Cylinder(x, y, z0+.05, h-.05, r, n, wkStone.Scale(.95+.08*wkHash(x, y)))
	m.SetMat(MatFlat)
	for z := z0 + .07; z < z1-.04; z += .05 {
		m.Cylinder(x, y, z, .004, r*1.008, n, wkCourse)
	}
	// 화살 구멍(바깥쪽 둘레)
	for k := 0; k < 8; k++ {
		a := float64(k)/8*2*math.Pi + .2
		for _, zz := range []float64{z0 + h*.35, z0 + h*.65} {
			if (k+int(zz*100))%2 == 0 {
				continue
			}
			cx, cy := x+math.Cos(a)*r*1.01, y+math.Sin(a)*r*1.01
			tx, ty := -math.Sin(a)*.0045, math.Cos(a)*.0045
			m.Face(wkDark, v3(cx-tx, cy-ty, zz), v3(cx+tx, cy+ty, zz), v3(cx+tx, cy+ty, zz+.035), v3(cx-tx, cy-ty, zz+.035))
		}
	}
	// 돌출 총안 고리: 받침돌 + 넓어진 난간
	for k := 0; k < 16; k++ {
		a := float64(k) / 16 * 2 * math.Pi
		cx, cy := x+math.Cos(a)*(r+.006), y+math.Sin(a)*(r+.006)
		m.Box(cx-.005, cy-.005, z1-.03, cx+.005, cy+.005, z1, wkStoneD, wkStoneD)
	}
	m.SetMat(MatCut)
	m.Cylinder(x, y, z1, .02, r*1.14, n, wkStone)
	m.SetMat(MatFlat)
	if roof {
		// 원뿔 슬레이트 지붕(처마가 내민다), 위쪽은 눈, 꼭대기 장식
		rr := r * 1.22
		m.SetMat(MatSlate)
		m.Lathe(x, y, z1+.012, r*2.4, [][2]float64{{0, rr}, {.08, rr * .92}, {.55, rr * .45}, {1, 0}}, n, wkSlate, false)
		m.SetMat(MatFlat)
		m.Lathe(x, y, z1+.012+r*2.4*.62, r*2.4*.38+.002, [][2]float64{{0, rr * .37}, {1, 0}}, n, wkSnow, false)
		// 지붕 아래 쪽 눈 덩이
		for k := 0; k < 5; k++ {
			a := float64(k)*1.3 + x*7
			cx, cy := x+math.Cos(a)*rr*.7, y+math.Sin(a)*rr*.7
			m.Lathe(cx, cy, z1+.012+r*2.4*.1, .012, [][2]float64{{0, .016}, {1, 0}}, 6, wkSnowB, false)
		}
		m.Rod(v3(x, y, z1+.012+r*2.4), v3(x, y, z1+.012+r*2.4+.04), .004, .002, 4, wkIron)
		if flag {
			wkBanner(m, x, y, z1+.012+r*2.4+.03, .05, .07)
		}
	} else {
		// 평지붕 + 톱니 고리
		m.Cylinder(x, y, z1+.02, .002, r*1.08, n, wkSnowB)
		for k := 0; k < 10; k += 1 {
			if k%2 == 1 {
				continue
			}
			a := float64(k) / 10 * 2 * math.Pi
			cx, cy := x+math.Cos(a)*r*1.06, y+math.Sin(a)*r*1.06
			m.Box(cx-.01, cy-.01, z1+.02, cx+.01, cy+.01, z1+.045, wkStone, wkSnow)
		}
		if flag {
			m.Rod(v3(x, y, z1+.02), v3(x, y, z1+.13), .004, .003, 4, wkWoodD)
			wkBanner(m, x, y, z1+.13, .05, .07)
		}
	}
}

// wkEmblem: 문장(바탕 + 테 + 은빛 늑대 머리 + 흰 별). p(u, v) 는 깃발 면 위의 점(u 0..1 가로, v 0..1 아래로).
func wkEmblem(m *Mesh, pl func(u, v, layer float64) V3) {
	p := func(u, v float64) V3 { return pl(u, v, 0) }
	m.Face(wkBorder, p(0, 0), p(1, 0), p(1, 1), p(0, 1))
	p = func(u, v float64) V3 { return pl(u, v, 1) }
	m.Face(wkField, p(.08, .06), p(.92, .06), p(.92, .94), p(.08, .94))
	p = func(u, v float64) V3 { return pl(u, v, 2) }
	// 왼쪽을 보는 늑대 머리(귀 둘, 주둥이, 목)
	head := [][2]float64{{.70, .78}, {.66, .55}, {.70, .40}, {.64, .20}, {.56, .34}, {.48, .30}, {.42, .14}, {.36, .34},
		{.24, .44}, {.16, .52}, {.22, .58}, {.34, .58}, {.40, .66}, {.46, .78}}
	pts := make([]V3, 0, len(head))
	for _, q := range head {
		pts = append(pts, p(q[0], q[1]*.78+.04))
	}
	m.Face(wkWolf, pts...)
	// 별
	cx, cy := .5, .84
	var st []V3
	for k := 0; k < 10; k++ {
		a := float64(k)/10*2*math.Pi - math.Pi/2
		rr := .08
		if k%2 == 1 {
			rr = .035
		}
		st = append(st, p(cx+rr*math.Cos(a), cy+rr*math.Sin(a)))
	}
	m.Face(wkSnow, st...)
}

// wkBanner: 깃대 꼭대기(x, y, z)에서 동쪽으로 날리는 깃발(폭 w, 높이 h).
func wkBanner(m *Mesh, x, y, z, w, h float64) {
	m.Rod(v3(x, y, z-h-.01), v3(x, y, z+.01), .003, .003, 4, wkWoodD)
	// 동쪽(+x)으로 날린다: 깃발 면이 남쪽(+y, 보는 쪽)을 본다
	wkEmblem(m, func(u, v, l float64) V3 {
		sag := .006 * math.Sin(u*3)
		return v3(x+.002+u*w, y+sag+l*.0012, z-v*h-u*.01)
	})
}

// wkHangingBanner: 벽면(프레임 f, 바깥 면 vv)에 늘어뜨린 긴 기.
func wkHangingBanner(m *Mesh, f wkFrame, vv, u, z, w, h float64) {
	f.obox(m, u-w/2-.004, vv, u+w/2+.004, vv+.006, z-.004, z+.002, wkWoodD, wkWoodD)
	wkEmblem(m, func(a, b, l float64) V3 {
		zz := z - b*h
		if b > .9 { // 아래 끝은 제비꼬리
			d := math.Abs(a-.5) * 2
			zz = z - (.9+.1*d)*h
		}
		return f.p(u-w/2+a*w, vv+.007+l*.0012, zz)
	})
}

// wkChimney: 굴뚝(돌, 갓돌, 검은 입, 위에 눈).
func wkChimney(m *Mesh, x, y, z0, h float64) {
	m.SetMat(MatCut)
	m.Box(x-.012, y-.012, z0, x+.012, y+.012, z0+h, wkStoneD, wkStone)
	m.SetMat(MatFlat)
	m.Box(x-.016, y-.016, z0+h, x+.016, y+.016, z0+h+.008, wkStone, wkSnow)
	m.Box(x-.007, y-.007, z0+h+.008, x+.007, y+.007, z0+h+.0085, wkDark, wkDark)
}

// wkGableHouse: 박공지붕 집(지붕 위 눈, 창, 문, 굴뚝). alongX = 용마루가 x 방향.
func wkGableHouse(m *Mesh, x0, y0, x1, y1, z0, h, rh float64, alongX bool, wall RGB, chimney bool) {
	m.SetMat(MatPlaster)
	m.Box(x0, y0, z0, x1, y1, z0+h, wall, wall)
	m.SetMat(MatFlat)
	// 나무 뼈대 띠(중부 유럽풍)
	m.Box(x0-.001, y0-.001, z0+h*.48, x1+.001, y1+.001, z0+h*.52, wkWoodD, wkWoodD)
	m.SetMat(MatSlate)
	if alongX {
		m.GableX(x0, y0, x1, y1, z0+h, rh, .008, wkSlate, wall)
	} else {
		m.GableY(x0, y0, x1, y1, z0+h, rh, .008, wkSlate, wall)
	}
	m.SetMat(MatFlat)
	// 지붕 눈: 용마루 쪽 위 절반을 덮는 판
	xm, ym := (x0+x1)/2, (y0+y1)/2
	if alongX {
		for _, s := range []float64{-1, 1} {
			yy := ym + s*(y1-y0)/2*.55
			m.Face(wkSnow, v3(x0-.006, ym, z0+h+rh+.002), v3(x1+.006, ym, z0+h+rh+.002), v3(x1+.006, yy, z0+h+rh*.45+.002), v3(x0-.006, yy, z0+h+rh*.45+.002))
		}
		for x := x0 + .02; x < x1-.01; x += .03 {
			m.WinY(y1, x, z0+h*.58, z0+h*.85, .01, wkDark, false)
			m.WinY(y1, x, z0+h*.12, z0+h*.38, .01, wkDark, false)
		}
		if chimney {
			wkChimney(m, x1-.03, ym-.01, z0+h+rh*.4, rh*.9)
		}
	} else {
		for _, s := range []float64{-1, 1} {
			xx := xm + s*(x1-x0)/2*.55
			m.Face(wkSnow, v3(xm, y0-.006, z0+h+rh+.002), v3(xm, y1+.006, z0+h+rh+.002), v3(xx, y1+.006, z0+h+rh*.45+.002), v3(xx, y0-.006, z0+h+rh*.45+.002))
		}
		for y := y0 + .02; y < y1-.01; y += .03 {
			m.WinX(x1, y, z0+h*.58, z0+h*.85, .01, wkDark, false)
			m.WinX(x1, y, z0+h*.12, z0+h*.38, .01, wkDark, false)
		}
		if chimney {
			wkChimney(m, xm+.01, y1-.03, z0+h+rh*.4, rh*.9)
		}
	}
}

// wolfKeepMesh: 요새 전체.
func wolfKeepMesh(m *Mesh) {
	m.ZBuf = true
	const base = .05 // 언덕 꼭대기 바위 받침 위
	// ---- 언덕 꼭대기: 위쪽은 바위 벼랑, 아래쪽은 눈 덮인 갈색 풀밭 비탈(지형 높이까지 내려간다) ----
	nR := 28
	var rim, mid, foot []V3
	for k := 0; k < nR; k++ {
		a := float64(k) / float64(nR) * 2 * math.Pi
		r0 := .425 + .018*math.Sin(a*5+.7)
		r1 := .455 + .02*math.Sin(a*4+.3)
		r2 := .56 + .03*math.Sin(a*3+1.1) + .02*wkHash(a, 1)
		rim = append(rim, v3(r0*math.Cos(a), r0*math.Sin(a), base))
		mx, my := r1*math.Cos(a), r1*math.Sin(a)
		mid = append(mid, v3(mx, my, wolfKeepGround(mx, my)+.035+.02*wkHash(a, 4)))
		fx, fy := r2*math.Cos(a), r2*math.Sin(a)
		foot = append(foot, v3(fx, fy, wolfKeepGround(fx, fy)-.006))
	}
	for k := 0; k < nR; k++ {
		j := (k + 1) % nR
		m.SetMat(MatRock)
		m.Face(wkRock.Scale(.85+.25*wkHash(float64(k), 2)), rim[k], rim[j], mid[j], mid[k])
		m.SetMat(MatGround)
		heath := hexc(0x6f6858).Mix(hexc(0x55604a), wkHash(float64(k), 6))
		m.Face(heath, mid[k], mid[j], foot[j], foot[k])
		m.SetMat(MatFlat)
		// 비탈의 눈 덩이와 드러난 바위
		p := lerp3(lerp3(mid[k], mid[j], .5), lerp3(foot[k], foot[j], .5), .35+.4*wkHash(float64(k), 5))
		if k%3 != 1 {
			m.Lathe(p.X, p.Y, p.Z-.003, .01, [][2]float64{{0, .022 + .012*wkHash(float64(k), 7)}, {1, .004}}, 7, wkSnowB, false)
		} else {
			m.SetMat(MatRock)
			m.Lathe(p.X, p.Y, p.Z-.006, .03, [][2]float64{{0, .02}, {.6, .014}, {1, 0}}, 5, wkRockL, false)
			m.SetMat(MatFlat)
		}
	}
	m.SetMat(MatFlat)
	// 바깥 뜰 바닥(마당돌)
	m.Face(wkPave, func() []V3 {
		var q []V3
		for _, p := range rim {
			q = append(q, v3(p.X*.97, p.Y*.97, base+.002))
		}
		return q
	}()...)

	// ---- 바깥 성벽: 여덟 모(정문 모서리는 남동 45°) ----
	type pt struct{ x, y float64 }
	R := .385
	var ov []pt
	for k := 0; k < 8; k++ {
		a := float64(k)*math.Pi/4 + math.Pi/8
		rr := R + .015*math.Sin(float64(k)*2.3)
		ov = append(ov, pt{rr * math.Cos(a), rr * math.Sin(a)})
	}
	// 정문은 ov[1](67.5°, 해자 건널목 쪽) 모서리: 그 모서리의 원탑 대신 문루가 선다
	gateU := .1 // 문루 반폭 + 여유
	cut := func(a, b pt, fromB bool) (float64, float64, float64, float64) {
		l := math.Hypot(b.x-a.x, b.y-a.y)
		t := gateU / l
		if fromB { // b 쪽을 자른다
			return a.x, a.y, b.x - (b.x-a.x)*t, b.y - (b.y-a.y)*t
		}
		return a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t, b.x, b.y
	}
	for k := 0; k < 8; k++ {
		a, b := ov[k], ov[(k+1)%8]
		x0, y0, x1, y1 := a.x, a.y, b.x, b.y
		if k == 0 {
			x0, y0, x1, y1 = cut(a, b, true)
		} else if k == 1 {
			x0, y0, x1, y1 = cut(a, b, false)
		}
		wkWall(m, x0, y0, x1, y1, 0, 0, .032, base, .13, true, true)
	}
	// 바깥 원탑: 높이를 다르게
	th := []float64{.25, .25, .3, .22, .34, .24, .28, .21}
	for k, p := range ov {
		if k == 1 {
			continue
		}
		wkTower(m, p.x, p.y, base, .052+.008*float64(k%3), th[k], true, k == 4 || k == 2)
	}

	// ---- 바깥 뜰 건물(정문 양쪽 성벽 안쪽): 마구간, 대장간 ----
	wkGableHouse(m, .14, .23, .26, .29, base, .07, .05, true, hexc(0xb7ab96), true)
	wkGableHouse(m, .25, .08, .31, .2, base, .065, .045, false, hexc(0xb2a690), true)
	// 장작더미와 수레
	m.Box(.2, .2, base, .24, .215, base+.02, wkWood, wkWood.Scale(1.2))
	m.Box(.2, .2, base+.02, .24, .215, base+.024, wkSnow, wkSnow)

	// ---- 정문(문루) + 비탈길 + 해자 다리: 국소 좌표(u = 옆, v = 바깥) ----
	ga := math.Atan2(ov[1].y, ov[1].x)
	gr := math.Hypot(ov[1].x, ov[1].y) - .01
	gf := wkF(gr*math.Cos(ga), gr*math.Sin(ga), ga-math.Pi/2)
	// 문루 밑 축대(비탈 위로 내민 돌 받침)
	m.SetMat(MatCut)
	gf.obox(m, -.105, -.07, .105, .1, wolfKeepGround(gf.x, gf.y)-.09, base, wkStoneD, wkPave)
	m.SetMat(MatFlat)
	wkGatehouse(m, gf, base)
	wkBridge(m, gf, base)

	// ---- 안쪽 성벽(더 높다) ----
	I := .235
	iv := []pt{{-I, -I}, {I, -I}, {I, I}, {-I, I}}
	for k := 0; k < 4; k++ {
		a, b := iv[k], iv[(k+1)%4]
		if k == 2 { // 남쪽 벽(안문)
			wkWall(m, a.x, a.y, .045, b.y, 0, 0, .03, base, .19, false, false)
			wkWall(m, -.045, a.y, b.x, b.y, 0, 0, .03, base, .19, false, false)
			continue
		}
		wkWall(m, a.x, a.y, b.x, b.y, 0, 0, .03, base, .19, false, k == 1)
	}
	// 안문: 작은 네모 문탑
	inf := wkF(0, I, 0)
	m.SetMat(MatCut)
	inf.obox(m, -.05, -.03, .05, .03, base, base+.27, wkStone, wkStoneL)
	m.SetMat(MatFlat)
	inf.archV(m, .0305, 0, .04, base, base+.08, wkDark)
	for z := base + .1; z < base+.26; z += .034 {
		inf.quadV(m, .031, -.05, .05, z, z+.0035, wkCourse)
	}
	inf.quadV(m, .031, -.006, .006, base+.14, base+.19, wkDark)
	m.SetMat(MatSlate)
	m.Hip(-.05, I-.03, .05, I+.03, base+.27, .07, .01, .3, wkSlate)
	m.SetMat(MatFlat)
	m.Hip(-.03, I-.015, .03, I+.015, base+.31, .03, 0, .3, wkSnow)
	// 안쪽 모서리 망루(성벽 위로 내민 작은 탑, 원뿔 지붕)
	for k, p := range iv {
		wkTower(m, p.x, p.y, base, .04, .25+.03*float64(k%2), true, false)
	}

	// ---- 안뜰 ----
	m.Face(wkPave.Scale(1.04), v3(-I+.015, -I+.015, base+.004), v3(I-.015, -I+.015, base+.004), v3(I-.015, I-.015, base+.004), v3(-I+.015, I-.015, base+.004))
	for k := 0; k < 9; k++ { // 눈 쌓인 자리
		x := -.18 + .36*wkHash(float64(k), 7)
		y := -.02 + .2*wkHash(float64(k), 8)
		m.Lathe(x, y, base+.004, .004, [][2]float64{{0, .02 + .015*wkHash(float64(k), 9)}, {1, .01}}, 7, wkSnowB, true)
	}
	// 우물
	m.SetMat(MatCut)
	m.Cylinder(.06, .1, base, .025, .022, 10, wkStone)
	m.SetMat(MatFlat)
	m.Cylinder(.06, .1, base+.025, .001, .016, 10, wkDark)
	m.Rod(v3(.042, .1, base+.025), v3(.042, .1, base+.07), .003, .003, 4, wkWood)
	m.Rod(v3(.078, .1, base+.025), v3(.078, .1, base+.07), .003, .003, 4, wkWood)
	m.Pyramid(.035, .08, .085, .12, base+.07, .025, wkSlate)

	wkKeepTower(m, -.115, -.115, base)
	wkGreatHall(m, base)
	wkChapel(m, -.16, .12, base)
	// 작은 집(창고·병사 숙소)
	wkGableHouse(m, .1, .04, .2, .1, base, .06, .045, true, hexc(0xbdb29e), true)
	wkGableHouse(m, .15, .13, .21, .2, base, .055, .04, false, hexc(0xb5aa95), false)
}

// wkGatehouse: 문루(국소 프레임: u = 성벽 방향, v = 바깥). 아치 통로, 내리닫이 쇠창살, 돌출 총안, 양옆 반원탑, 지붕, 늑대 기.
func wkGatehouse(m *Mesh, f wkFrame, base float64) {
	w, d, h := .085, .06, .25
	m.SetMat(MatCut)
	f.obox(m, -w, -d, w, d, base, base+h, wkStone, wkStoneL)
	m.SetMat(MatFlat)
	for z := base + .05; z < base+h-.02; z += .034 {
		f.quadV(m, d+.001, -w, w, z, z+.0035, wkCourse)
	}
	// 아치 통로: 둘레 아치돌 + 어두운 통로 + 쇠창살
	f.archV(m, d+.0015, 0, .072, base, base+.115, wkStoneD)
	f.archV(m, d+.003, 0, .058, base, base+.1, wkDark)
	for u := -.024; u <= .025; u += .012 {
		f.obox(m, u-.0018, d+.004, u+.0018, d+.0075, base+.03, base+.098-math.Abs(u)*.5, wkIron, wkIron)
	}
	for z := base + .04; z < base+.095; z += .016 {
		f.obox(m, -.027, d+.004, .027, d+.0075, z, z+.003, wkIron, wkIron)
	}
	// 쇠창살 끝 뾰족
	for u := -.024; u <= .025; u += .012 {
		m.Face(wkIron, f.p(u-.003, d+.006, base+.03), f.p(u+.003, d+.006, base+.03), f.p(u, d+.006, base+.018))
	}
	// 아치 위 문장 돌판과 창
	wkHangingBanner(m, f, d, 0, base+.215, .045, .07)
	f.quadV(m, d+.0015, -.06, -.05, base+.15, base+.19, wkDark)
	f.quadV(m, d+.0015, .05, .06, base+.15, base+.19, wkDark)
	// 돌출 총안 회랑
	for u := -w + .006; u < w; u += .022 {
		f.obox(m, u-.006, d, u+.006, d+.02, base+h-.035, base+h, wkStoneD, wkStone)
	}
	f.obox(m, -w-.004, -d, w+.004, d+.022, base+h, base+h+.016, wkStone, wkStoneL)
	for u := -w + .01; u < w; u += .022 {
		f.quadV(m, d+.0225, u-.004, u+.004, base+h-.006, base+h+.003, wkDark)
	}
	// 지붕(가파른 박공, 눈)
	m.SetMat(MatSlate)
	a0, a1 := f.p(-w-.01, -d-.01, base+h+.016), f.p(w+.01, -d-.01, base+h+.016)
	b0, b1 := f.p(-w-.01, d+.025, base+h+.016), f.p(w+.01, d+.025, base+h+.016)
	r0, r1 := f.p(-w-.01, .007, base+h+.12), f.p(w+.01, .007, base+h+.12)
	m.Face(wkSlate, a0, a1, r1, r0)
	m.Face(wkSlate, b0, b1, r1, r0)
	m.SetMat(MatCut)
	m.Face(wkStone, f.p(-w, -d, base+h+.016), f.p(-w, d+.02, base+h+.016), f.p(-w, .007, base+h+.115))
	m.Face(wkStone, f.p(w, -d, base+h+.016), f.p(w, d+.02, base+h+.016), f.p(w, .007, base+h+.115))
	m.SetMat(MatFlat)
	s0, s1 := f.p(-w-.01, .028, base+h+.072), f.p(w+.01, .028, base+h+.072)
	m.Face(wkSnow, s0, s1, f.p(w+.01, .007, base+h+.122), f.p(-w-.01, .007, base+h+.122))
	m.Face(wkSnow, f.p(-w-.01, -.014, base+h+.072), f.p(w+.01, -.014, base+h+.072), f.p(w+.01, .007, base+h+.122), f.p(-w-.01, .007, base+h+.122))
	// 양옆 반원탑(바깥으로 내민다), 하나는 더 높다
	for i, u := range []float64{-w - .01, w + .01} {
		p := f.p(u, d-.015, 0)
		wkTower(m, p.X, p.Y, base, .04, h+.04+.04*float64(i), true, i == 1)
	}
}

// wkBridge: 문루 앞에서 지형을 따라 내려가는 비탈길과 얼어붙은 해자를 건너는 세 아치 돌다리.
func wkBridge(m *Mesh, f wkFrame, base float64) {
	const v0 = .06 // 문루 앞면
	gz := func(v float64) float64 {
		p := f.p(0, v, 0)
		return wolfKeepGround(p.X, p.Y)
	}
	// 해자 둑: 가운데에서 메시 단위 반지름 약 .74(안쪽 둑) ~ 1.04(바깥 둑)
	gr := math.Hypot(f.x, f.y)
	vIn, vOut := .70-gr, 1.07-gr
	hw := .038                                // 길 반폭
	top := math.Max(gz(vIn), gz(vOut)) + .065 // 다리 위(아치가 물 위로 드러나게)
	deck := func(v float64) float64 {
		switch {
		case v < .08:
			return base
		case v < vIn:
			// 비탈길: 문 앞 받침에서 안쪽 둑까지 지형 위로
			t := (v - .08) / (vIn - .08)
			return base + (top-base)*t
		case v <= vOut:
			return top
		default:
			// 바깥 둑으로 내려오는 끝 경사
			t := math.Min(1, (v-vOut)/.07)
			return top + (gz(v)+.004-top)*t
		}
	}
	step := .02
	vEnd := vOut + .07
	for v := v0; v < vEnd; v += step {
		va, vb := v, math.Min(v+step, vEnd)
		za, zb := deck(va), deck(vb)
		m.SetMat(MatCut)
		m.Face(wkPave, f.p(-hw, va, za), f.p(hw, va, za), f.p(hw, vb, zb), f.p(-hw, vb, zb))
		m.SetMat(MatFlat)
		// 길 위 눈(가장자리)
		m.Face(wkSnowB, f.p(-hw, va, za+.001), f.p(-hw+.012, va, za+.001), f.p(-hw+.012, vb, zb+.001), f.p(-hw, vb, zb+.001))
		// 난간(양쪽)
		for _, s := range []float64{-1, 1} {
			u0, u1 := s*hw, s*(hw+.008)
			if s < 0 {
				u0, u1 = u1, u0
			}
			m.SetMat(MatCut)
			m.Face(wkStone, f.p(u0, va, za+.018), f.p(u1, va, za+.018), f.p(u1, vb, zb+.018), f.p(u0, vb, zb+.018))
			m.Face(wkStoneD, f.p(s*(hw+.008), va, za-.012), f.p(s*(hw+.008), vb, zb-.012), f.p(s*(hw+.008), vb, zb+.018), f.p(s*(hw+.008), va, za+.018))
			m.Face(wkStone, f.p(s*hw, va, za), f.p(s*hw, vb, zb), f.p(s*hw, vb, zb+.018), f.p(s*hw, va, za+.018))
			m.SetMat(MatFlat)
			m.Face(wkSnow, f.p(u0, va, za+.0185), f.p(u1, va, za+.0185), f.p(u1, vb, zb+.0185), f.p(u0, vb, zb+.0185))
		}
		// 비탈길 옆 축대(지형까지 내려간 벽)
		if va >= .08 && va < vIn || va >= vOut {
			for _, s := range []float64{-1, 1} {
				u := s * (hw + .008)
				m.SetMat(MatCut)
				m.Face(wkStoneD, f.p(u, va, za-.012), f.p(u, vb, zb-.012), f.p(u, vb, gz(vb)-.01), f.p(u, va, gz(va)-.01))
				m.SetMat(MatFlat)
			}
		}
	}
	// 다리 몸통과 세 아치(양쪽 면), 교각의 물가름돌, 아래 얼음 물
	zd := deck(vIn + .01)
	zw := math.Min(gz(vIn), gz(vOut)) - .005
	span := vOut - vIn
	for _, s := range []float64{-1, 1} {
		u := s * (hw + .008)
		m.SetMat(MatCut)
		m.Face(wkStone, f.p(u, vIn, zw), f.p(u, vOut, zw), f.p(u, vOut, zd-.012), f.p(u, vIn, zd-.012))
		m.SetMat(MatFlat)
		for k := 0; k < 3; k++ {
			c := vIn + span*(float64(k)+.5)/3
			aw := span / 3 * .72
			var pts []V3
			pts = append(pts, f.p(u+s*.001, c-aw/2, zw))
			for i := 0; i <= 8; i++ {
				a := math.Pi - float64(i)/8*math.Pi
				pts = append(pts, f.p(u+s*.001, c+aw/2*math.Cos(a), zw+(zd-zw-.03)*math.Sin(a)*.9+.004))
			}
			pts = append(pts, f.p(u+s*.001, c+aw/2, zw))
			m.Face(wkDark.Mix(wkWater, .5), pts...)
			// 아치돌 테
			for i := 0; i < 8; i++ {
				a := math.Pi - (float64(i)+.5)/8*math.Pi
				pv := c + aw/2*1.08*math.Cos(a)
				pz := zw + (zd-zw-.03)*math.Sin(a)*.9*1.08 + .004
				m.Face(wkStoneD, f.p(u+s*.0015, pv-.004, pz-.004), f.p(u+s*.0015, pv+.004, pz-.004), f.p(u+s*.0015, pv+.004, pz+.004), f.p(u+s*.0015, pv-.004, pz+.004))
			}
		}
		// 교각 물가름돌(뾰족한 앞부리)
		for k := 1; k < 3; k++ {
			c := vIn + span*float64(k)/3
			m.SetMat(MatCut)
			m.Face(wkStoneD, f.p(u, c-.012, zw), f.p(u+s*.022, c, zw), f.p(u+s*.022, c, zw+.03), f.p(u, c-.012, zw+.03))
			m.Face(wkStone, f.p(u, c+.012, zw), f.p(u+s*.022, c, zw), f.p(u+s*.022, c, zw+.03), f.p(u, c+.012, zw+.03))
			m.SetMat(MatFlat)
			m.Face(wkSnow, f.p(u, c-.012, zw+.03), f.p(u+s*.022, c, zw+.03), f.p(u, c+.012, zw+.03))
		}
	}
	// 다리 양 끝 기둥(위에 눈 덮인 공), 바깥 끝에는 늑대 기
	for _, v := range []float64{vIn, vOut} {
		for _, s := range []float64{-1, 1} {
			p := f.p(s*(hw+.004), v, 0)
			z := deck(v)
			m.SetMat(MatCut)
			m.Box(p.X-.012, p.Y-.012, z-.01, p.X+.012, p.Y+.012, z+.04, wkStone, wkStoneL)
			m.SetMat(MatFlat)
			m.Sphere(p.X, p.Y, z+.05, .01, 6, wkSnow)
		}
	}
	p := f.p(hw+.02, vOut-.01, 0)
	m.Rod(v3(p.X, p.Y, deck(vOut)), v3(p.X, p.Y, deck(vOut)+.15), .004, .003, 4, wkWoodD)
	wkBanner(m, p.X, p.Y, deck(vOut)+.15, .05, .07)
}

// wkKeepTower: 여러 층 본성탑(층 띠, 층마다 창, 모서리 내민 망루, 가파른 모임지붕, 굴뚝, 늘어뜨린 기).
func wkKeepTower(m *Mesh, cx, cy, base float64) {
	hw := .085
	x0, y0, x1, y1 := cx-hw, cy-hw, cx+hw, cy+hw
	floors := []float64{base, base + .11, base + .2, base + .29, base + .38, base + .46}
	top := floors[len(floors)-1]
	m.SetMat(MatCut)
	// 아래층은 경사진 굽(지대석)
	m.Box(x0-.012, y0-.012, base, x1+.012, y1+.012, base+.03, wkStoneD, wkStone)
	m.Box(x0, y0, base+.03, x1, y1, top, wkStone, wkStoneL)
	m.SetMat(MatFlat)
	front := []wkFrame{wkF(cx, cy, 0), wkF(cx, cy, math.Pi/2), wkF(cx, cy, math.Pi), wkF(cx, cy, -math.Pi/2)}
	for fi, f := range front {
		// 층 띠(돌출 코니스)
		for _, z := range floors[1:] {
			f.obox(m, -hw-.004, hw-.002, hw+.004, hw+.006, z-.006, z, wkStoneD, wkSnow)
		}
		for z := base + .05; z < top-.02; z += .034 {
			f.quadV(m, hw+.001, -hw, hw, z, z+.003, wkCourse)
		}
		// 창: 아래층은 화살 구멍, 위층은 아치 창 두 개
		for i := 0; i+1 < len(floors); i++ {
			z0, z1 := floors[i], floors[i+1]
			if i == 0 {
				f.quadV(m, hw+.0015, -.004, .004, z0+.04, z1-.025, wkDark)
				continue
			}
			for _, u := range []float64{-.035, .035} {
				f.archV(m, hw+.0015, u, .022, z0+.025, z1-.022, wkStoneD)
				f.archV(m, hw+.003, u, .015, z0+.028, z1-.026, wkDark)
				f.obox(m, u-.014, hw, u+.014, hw+.008, z0+.022, z0+.026, wkStone, wkSnow) // 창턱 눈
			}
		}
		// 위층 돌출 총안 + 톱니
		for u := -hw + .006; u < hw; u += .02 {
			f.obox(m, u-.005, hw, u+.005, hw+.014, top-.03, top, wkStoneD, wkStone)
		}
		f.obox(m, -hw-.004, hw-.01, hw+.004, hw+.016, top, top+.014, wkStone, wkStoneL)
		for u := -hw + .01; u < hw; u += .028 {
			f.obox(m, u-.007, hw+.004, u+.007, hw+.016, top+.014, top+.036, wkStone, wkSnow)
		}
		if fi == 1 || fi == 0 {
			wkHangingBanner(m, f, hw+.002, 0, floors[3]-.01, .04, .13)
		}
	}
	// 모서리 내민 망루(받침돌 위)
	for i, p := range [][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}} {
		m.SetMat(MatCut)
		m.Lathe(p[0], p[1], top-.07, .07, [][2]float64{{0, .005}, {.6, .022}, {1, .028}}, 10, wkStoneD, false)
		m.SetMat(MatFlat)
		wkTower(m, p[0], p[1], top, .028, .07+.02*float64(i%2), true, i == 2)
	}
	// 가파른 모임지붕(안쪽, 성가퀴 뒤) + 눈 + 지붕창 + 굴뚝
	m.SetMat(MatSlate)
	m.Hip(x0+.012, y0+.012, x1-.012, y1-.012, top+.014, .17, .0, .15, wkSlate)
	m.SetMat(MatFlat)
	m.Hip(x0+.045, y0+.045, x1-.045, y1-.045, top+.014+.17*.53, .17*.47+.002, .0, .15, wkSnow)
	for _, f := range front[:2] {
		p := f.p(0, hw-.03, 0)
		m.Box(p.X-.012, p.Y-.012, top+.03, p.X+.012, p.Y+.012, top+.07, wkStone, wkStone)
		m.Pyramid(p.X-.016, p.Y-.016, p.X+.016, p.Y+.016, top+.07, .03, wkSlateL)
		f.quadV(m, hw-.0175, -.006, .006, top+.038, top+.062, wkDark)
	}
	wkChimney(m, x0+.03, cy+.02, top+.06, .1)
	wkChimney(m, x1-.035, cy-.02, top+.06, .085)
	m.Rod(v3(cx, cy, top+.18), v3(cx, cy, top+.27), .004, .003, 4, wkIron)
	wkBanner(m, cx, cy, top+.27, .07, .09)
}

// wkGreatHall: 안뜰 북동의 큰 홀(높은 박공지붕, 버팀벽, 긴 창, 굴뚝 둘, 박공 끝 원형 창).
func wkGreatHall(m *Mesh, base float64) {
	x0, y0, x1, y1 := .0, -.215, .215, -.075
	h := .13
	m.SetMat(MatCut)
	m.Box(x0, y0, base, x1, y1, base+h, wkStone, wkStoneL)
	m.SetMat(MatFlat)
	f := wkF((x0+x1)/2, (y0+y1)/2, 0) // v = +y (남쪽 면)
	hl, hd := (x1-x0)/2, (y1-y0)/2
	for z := base + .04; z < base+h-.01; z += .034 {
		f.quadV(m, hd+.001, -hl, hl, z, z+.003, wkCourse)
	}
	for u := -hl + .03; u < hl-.01; u += .04 {
		f.archV(m, hd+.0015, u, .02, base+.035, base+.11, wkStoneD)
		f.archV(m, hd+.003, u, .013, base+.04, base+.105, wkDark)
		// 버팀벽
		uu := u + .02
		if uu < hl-.01 {
			f.obox(m, uu-.006, hd, uu+.006, hd+.02, base, base+h*.8, wkStoneD, wkSnow)
		}
	}
	// 동쪽 박공 면 장미창
	ef := wkF((x0+x1)/2, (y0+y1)/2, -math.Pi/2) // v = +x
	m.SetMat(MatSlate)
	m.GableX(x0, y0, x1, y1, base+h, .12, .012, wkSlate, wkStone)
	m.SetMat(MatFlat)
	var rose []V3
	for k := 0; k < 12; k++ {
		a := float64(k) / 12 * 2 * math.Pi
		rose = append(rose, ef.p(.025*math.Cos(a), hl+.0015, base+h+.04+.025*math.Sin(a)))
	}
	m.Face(wkDark, rose...)
	ef.archV(m, hl+.0015, 0, .03, base, base+.06, wkWoodD)
	// 지붕 눈(위 절반), 처마 고드름 대신 눈 띠
	ym := (y0 + y1) / 2
	for _, s := range []float64{-1, 1} {
		yy := ym + s*hd*.6
		m.Face(wkSnow, v3(x0-.012, ym, base+h+.122), v3(x1+.012, ym, base+h+.122), v3(x1+.012, yy, base+h+.12*.42), v3(x0-.012, yy, base+h+.12*.42))
	}
	// 용마루 작은 종탑
	m.Box(.1, ym-.012, base+h+.1, .124, ym+.012, base+h+.16, wkWood, wkWood)
	m.Pyramid(.096, ym-.016, .128, ym+.016, base+h+.16, .05, wkSlateL)
	wkChimney(m, .03, ym+.03, base+h+.05, .12)
	wkChimney(m, .19, ym-.03, base+h+.05, .11)
}

// wkChapel: 안뜰 남서의 작은 예배당(박공 몸채 + 높은 첨탑).
func wkChapel(m *Mesh, cx, cy, base float64) {
	x0, y0, x1, y1 := cx-.04, cy-.06, cx+.04, cy+.07
	m.SetMat(MatCut)
	m.Box(x0, y0, base, x1, y1, base+.1, wkStoneL, wkStoneL)
	m.SetMat(MatSlate)
	m.GableY(x0, y0, x1, y1, base+.1, .08, .008, wkSlate, wkStoneL)
	m.SetMat(MatFlat)
	xm := (x0 + x1) / 2
	for _, s := range []float64{-1, 1} {
		xx := xm + s*.04*.6
		m.Face(wkSnow, v3(xm, y0-.008, base+.182), v3(xm, y1+.008, base+.182), v3(xx, y1+.008, base+.1+.08*.42), v3(xx, y0-.008, base+.1+.08*.42))
	}
	for y := y0 + .025; y < y1-.01; y += .035 {
		m.WinX(x1, y, base+.03, base+.085, .012, wkDark, true)
	}
	m.WinY(y1, xm, base+.03, base+.09, .02, wkDark, true)
	// 첨탑(네모 탑 + 팔모 첨탑)
	tx, ty := xm, y0+.02
	m.SetMat(MatCut)
	m.Box(tx-.025, ty-.025, base, tx+.025, ty+.025, base+.2, wkStoneL, wkStoneL)
	m.SetMat(MatFlat)
	m.WinY(ty+.025, tx, base+.14, base+.185, .014, wkDark, true)
	m.WinX(tx+.025, ty, base+.14, base+.185, .014, wkDark, true)
	m.SetMat(MatSlate)
	m.Cone(tx, ty, base+.2, .17, .034, 8, wkSlate)
	m.SetMat(MatFlat)
	m.Cone(tx, ty, base+.2+.17*.7, .17*.3+.002, .034*.3, 8, wkSnow)
	m.Rod(v3(tx, ty, base+.37), v3(tx, ty, base+.41), .003, .002, 4, wkIron)
	m.Rod(v3(tx-.012, ty, base+.395), v3(tx+.012, ty, base+.395), .002, .002, 4, wkIron)
}

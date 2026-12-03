package main

import "math"

// 동아시아 문명별 건축 견본: 같은 '돌 기단 + 회벽 상자 + 곡선 지붕' 틀을 문명마다
// 기단·기둥·칸 채움·두공·단청·지붕 곡선·마루 장식이 다른 전각으로 바꾼다.
// 사료: docs/research(견본 조사 eastasia.md). archV2가 켜진 견본 시트에서만 쓴다.

// 기단 꼴
const (
	baseStone  = iota // 장대석 돌 기단(한국)
	baseMarble        // 흰 돌난간을 두른 높은 기단(중국 궁)
	baseBrick         // 회색 벽돌 기단
	baseEarth         // 판축 흙 기단(한대·요)
	baseDeck          // 낮은 돌 + 들린 마루와 난간(일본)
	baseNone          // 기단 없음(성문 받침 위 등)
)

// 칸 채움(보이는 앞면 두 면)
const (
	fillChina = iota // 긴 면 격자문, 끝면 붉은·회색 벽
	fillKorea        // 긴 면 띠살문, 끝면 회벽 + 인방 + 화방벽
	fillJapan        // 긴 면 쇼지 + 검은 요판, 끝면 신카베
	fillHan          // 흙벽 + 세로 살창(직령창)
	fillLiao         // 흰 벽 + 정 박은 판문 + 세로 살창
)

type eaCiv struct {
	hall, minor eaRoofP // 큰 전각 / 작은 건물 지붕
	col         RGB     // 기둥
	beam, beam2 RGB     // 창방·두공 단청(바탕, 띠)
	wall, lower RGB     // 회벽, 벽 아랫부분
	door, lat   RGB     // 창호 바탕(종이·판문), 창살
	base        int
	baseC       RGB
	brk         float64 // 두공 높이
	dense       bool    // 다포: 기둥 사이에도 두공
	fill        int
	entasis     bool // 배흘림기둥
}

var eaGray = hexc(0x5a5e62)

var eaCivs = map[string]*eaCiv{
	// 명: 모서리만 드는 오목 지붕, 붉은 기둥·담, 청록 단청, 촘촘한 두공, 흰 돌난간
	"zhongyuan": {
		hall:  eaRoofP{form: eaHipGable, o: 0.28, pitch: 1.0, lift: 0.1, liftL: 0.5, liftP: 3, flare: 0.05, sag: 0.55, gableV: 0.45, roof: hexc(0xd8a830), eave: hexc(0x2a5a7a), gable: hexc(0x9a3a2a), ridge: hexc(0xc8962a), ridgeH: 0.065, hips: true, orn: ornDragon, ornC: hexc(0xc8962a), figs: 4},
		minor: eaRoofP{form: eaGable, o: 0.2, pitch: 0.85, sag: 0.5, roof: eaGray, eave: hexc(0x3a3a3a), gable: hexc(0x8a8a86), ridgeH: 0.05},
		col:   hexc(0xa8302a), beam: hexc(0x2a5a7a), beam2: hexc(0x3a7a5a),
		wall: hexc(0x9a3a2a), lower: hexc(0x8a8a86), door: hexc(0xc8a070), lat: hexc(0x8a2a22),
		base: baseMarble, baseC: hexc(0xe8e4dc), brk: 0.075, dense: true, fill: fillChina,
	},
	// 조선 초: 고른 곡선(앙곡·안허리곡), 흰 양성 마루, 석간주 기둥, 뇌록 단청, 장대석
	"haedong": {
		hall:  eaRoofP{form: eaHipGable, o: 0.32, pitch: 0.95, lift: 0.16, liftL: 1.1, liftP: 1.8, flare: 0.12, sag: 0.45, gableV: 0.5, rSag: 0.025, roof: hexc(0x4a5058), eave: hexc(0x4f7a5e), gable: hexc(0xc8b8a0), ridge: hexc(0xf0ece4), ridgeT: hexc(0x3e444c), ridgeH: 0.06, hips: true, orn: ornKorean, ornC: hexc(0x3e444c), figs: 3},
		minor: eaRoofP{form: eaGable, o: 0.22, pitch: 0.9, sag: 0.35, rSag: 0.02, roof: hexc(0x4a5058), eave: hexc(0x5a3a2a), gable: hexc(0xe8e0cc), ridgeH: 0.05},
		col:   hexc(0x8a3a2a), beam: hexc(0x4f7a5e), beam2: hexc(0xb8382a),
		wall: hexc(0xf0ece4), lower: hexc(0x8a8478), door: hexc(0xf2eee2), lat: hexc(0x7a5a3a),
		base: baseStone, baseC: hexc(0xbcb8ac), brk: 0.07, dense: true, fill: fillKorea, entasis: true,
	},
	// 무로마치~모모야마: 깊은 처마, 거의 곧은 면, 회흑 이부시 기와, 생나무 기둥, 흰 벽, 들린 마루
	"nihon": {
		hall:  eaRoofP{form: eaHipGable, o: 0.4, pitch: 1.05, lift: 0.04, liftL: 0.6, liftP: 3, flare: 0.02, sag: 0.22, gableV: 0.55, roof: hexc(0x4a4c50), eave: hexc(0xd8d0c0), gable: hexc(0xf0ece4), ridgeH: 0.085, hips: true, orn: ornOni, ornC: hexc(0x3a3c40)},
		minor: eaRoofP{form: eaGable, o: 0.26, pitch: 0.75, sag: 0.1, roof: hexc(0x6a5a48), eave: hexc(0x5a4a3a), gable: hexc(0xf0ece4), ridgeH: 0.04},
		col:   hexc(0x5a4632), beam: hexc(0x5a4632), beam2: hexc(0x5a4632),
		wall: hexc(0xf0ece4), lower: hexc(0x2a2622), door: hexc(0xf4f0e4), lat: hexc(0x4a3a2a),
		base: baseDeck, baseC: hexc(0xa49e92), brk: 0.045, fill: fillJapan,
	},
	// 금: 북송 개봉을 본뜬 한식 전각(치미, 회색 기와 + 황유리 마루), 통나무 민가
	"jurchen_jin": {
		hall:  eaRoofP{form: eaHipGable, o: 0.32, pitch: 0.85, lift: 0.1, liftL: 0.7, liftP: 2.4, flare: 0.06, sag: 0.4, gableV: 0.5, roof: eaGray, eave: hexc(0x8a4a2a), gable: hexc(0xa8402a), ridge: hexc(0xd8a830), ridgeT: hexc(0xc8962a), ridgeH: 0.06, hips: true, orn: ornChiwen, ornC: hexc(0xd8a830)},
		minor: eaRoofP{form: eaGable, o: 0.18, pitch: 0.7, sag: 0.15, roof: hexc(0x8a7a62), eave: hexc(0x6a4a2a), gable: hexc(0x7a5a3a), ridgeH: 0.04, mat: MatPlank},
		col:   hexc(0xa83a2a), beam: hexc(0xa8602a), beam2: hexc(0x3a6a4a),
		wall: hexc(0xe6dccb), lower: hexc(0x8a8a86), door: hexc(0x9a4a2a), lat: hexc(0x6a2a1a),
		base: baseBrick, baseC: hexc(0x8a8680), brk: 0.08, fill: fillLiao,
	},
	// 요: 당풍 낮은 물매·깊은 처마·큰 두공·큰 치미, 붉은 기둥 흰 벽, 판축
	"khitan_liao": {
		hall:  eaRoofP{form: eaHip, o: 0.38, pitch: 0.62, lift: 0.06, liftL: 0.8, liftP: 2, flare: 0.05, sag: 0.3, roof: eaGray, eave: hexc(0x9a3a2a), ridgeH: 0.065, hips: true, orn: ornChiwen, ornC: hexc(0x4a4c4c)},
		minor: eaRoofP{form: eaGable, o: 0.22, pitch: 0.6, sag: 0.2, roof: eaGray, eave: hexc(0x6a3a2a), gable: hexc(0xe8e4dc), ridgeH: 0.045},
		col:   hexc(0x9a3a2a), beam: hexc(0x9a3a2a), beam2: hexc(0xd8c8a0),
		wall: hexc(0xe8e4dc), lower: hexc(0xb89a6a), door: hexc(0x8a3a2a), lat: hexc(0x6a2a1a),
		base: baseEarth, baseC: hexc(0xb89a6a), brk: 0.13, fill: fillLiao,
	},
	// 촉한: 곧은 한대 지붕, 짙은 나무 골조 + 흰 벽(천두식), 돌 쌍궐
	"shuhan": {
		hall:  eaRoofP{form: eaHip, o: 0.26, pitch: 0.72, lift: 0.015, liftL: 0.4, liftP: 2, sag: 0.05, roof: hexc(0x555752), eave: hexc(0x3a2a20), ridgeH: 0.05, hips: true, orn: ornHanUp},
		minor: eaRoofP{form: eaGable, o: 0.2, pitch: 0.7, sag: 0.03, roof: hexc(0x555752), eave: hexc(0x3a2a20), gable: hexc(0xe8e2d2), ridgeH: 0.045, orn: ornHanUp},
		col:   hexc(0x3a2a20), beam: hexc(0x3a2a20), beam2: hexc(0x8a2a1a),
		wall: hexc(0xe8e2d2), lower: hexc(0x8a7a62), door: hexc(0x5a3a28), lat: hexc(0x2a2018),
		base: baseEarth, baseC: hexc(0xa89070), brk: 0.05, fill: fillHan,
	},
	// 조위: 곧은 한대 지붕, 북방 황토 판축, 업성 삼대
	"caowei": {
		hall:  eaRoofP{form: eaHip, o: 0.24, pitch: 0.75, lift: 0.015, liftL: 0.4, liftP: 2, sag: 0.05, roof: hexc(0x4a4c54), eave: hexc(0x2a2420), ridgeH: 0.05, hips: true, orn: ornHanUp},
		minor: eaRoofP{form: eaGable, o: 0.18, pitch: 0.7, sag: 0.03, roof: hexc(0x6a6a66), eave: hexc(0x2a2420), gable: hexc(0xc8b088), ridgeH: 0.045, orn: ornHanUp},
		col:   hexc(0x6a2a20), beam: hexc(0x2a2420), beam2: hexc(0x8a2a1a),
		wall: hexc(0xd2bc94), lower: hexc(0xb89a6a), door: hexc(0x4a2a1e), lat: hexc(0x2a2018),
		base: baseEarth, baseC: hexc(0xb89a6a), brk: 0.05, fill: fillHan,
	},
	// 손오: 곧은 한대 지붕(맞배), 강가 말뚝·목책, 붉은 칠, 혼병 누각
	"dongwu": {
		hall:  eaRoofP{form: eaHip, o: 0.28, pitch: 0.8, lift: 0.02, liftL: 0.4, liftP: 2, sag: 0.08, roof: hexc(0x4a4440), eave: hexc(0x7a2a1a), ridgeH: 0.05, hips: true, orn: ornHanUp},
		minor: eaRoofP{form: eaGable, o: 0.22, pitch: 0.85, sag: 0.05, roof: hexc(0x4a4440), eave: hexc(0x7a2a1a), gable: hexc(0xeadfcc), ridgeH: 0.045, orn: ornHanUp},
		col:   hexc(0xa83a2a), beam: hexc(0x2a2420), beam2: hexc(0xa83a2a),
		wall: hexc(0xeadfcc), lower: hexc(0x6a5a48), door: hexc(0x7a3a2a), lat: hexc(0x2a2018),
		base: baseEarth, baseC: hexc(0x9a8a70), brk: 0.05, fill: fillHan,
	},
}

func eaCivOf(civ *CivData) *eaCiv {
	if !archV2 || civ == nil {
		return nil
	}
	return eaCivs[civ.Key]
}

// roofWith: 지붕 값을 고쳐 쓴다(색·꼴만 바꿀 때)
func roofWith(p eaRoofP, f func(*eaRoofP)) *eaRoofP {
	f(&p)
	return &p
}

// eaBase는 기단을 깔고 기단 높이를 돌려준다. big은 큰 전각(계단·난간).
func eaBase(m *Mesh, c *eaCiv, x0, y0, x1, y1, zb float64, big bool) {
	if c.base == baseNone {
		return
	}
	defer m.SetMat(m.SetMat(MatCut))
	e := 0.09
	bc := c.baseC
	switch c.base {
	case baseStone:
		// 장대석: 길게 다듬은 돌을 켜켜이(줄눈 선)
		m.Box(x0-e, y0-e, 0, x1+e, y1+e, zb, bc, bc.Scale(1.05))
		m.SetMat(MatFlat)
		for z := zb / 2; z < zb-0.01; z += zb / 2 {
			wface{'y', y1 + e}.quad(m, bc.Scale(0.78), x0-e, z-0.004, x1+e, z+0.004, 0.003)
			wface{'x', x1 + e}.quad(m, bc.Scale(0.78), y0-e, z-0.004, y1+e, z+0.004, 0.003)
		}
		m.SetMat(MatCut)
	case baseMarble:
		m.SetMat(MatMarble)
		m.Box(x0-e, y0-e, 0, x1+e, y1+e, zb, bc, bc.Scale(1.03))
		if big {
			// 흰 돌난간: 기둥과 난간대
			ee := e - 0.02
			n := int(math.Round((x1 - x0 + 2*ee) / 0.16))
			for i := 0; i <= n; i++ {
				x := x0 - ee + (x1-x0+2*ee)*float64(i)/float64(n)
				for _, y := range []float64{y0 - ee, y1 + ee} {
					m.Box(x-0.012, y-0.012, zb, x+0.012, y+0.012, zb+0.085, bc, bc)
				}
			}
			n = int(math.Round((y1 - y0 + 2*ee) / 0.16))
			for i := 0; i <= n; i++ {
				y := y0 - ee + (y1-y0+2*ee)*float64(i)/float64(n)
				for _, x := range []float64{x0 - ee, x1 + ee} {
					m.Box(x-0.012, y-0.012, zb, x+0.012, y+0.012, zb+0.085, bc, bc)
				}
			}
			for _, s := range [][4]float64{{x0 - ee, y1 + ee - 0.008, x1 + ee, y1 + ee + 0.008}, {x1 + ee - 0.008, y0 - ee, x1 + ee + 0.008, y1 + ee}, {x0 - ee, y0 - ee - 0.008, x1 + ee, y0 - ee + 0.008}, {x0 - ee - 0.008, y0 - ee, x0 - ee + 0.008, y1 + ee}} {
				m.Box(s[0], s[1], zb+0.055, s[2], s[3], zb+0.07, bc, bc)
			}
		}
	case baseBrick:
		m.SetMat(MatBrick)
		m.Box(x0-e, y0-e, 0, x1+e, y1+e, zb, bc, bc.Scale(1.05))
		m.SetMat(MatCut)
		m.Box(x0-e-0.01, y0-e-0.01, zb-0.025, x1+e+0.01, y1+e+0.01, zb, bc.Mix(hexc(0xd8d4c8), 0.5), bc.Mix(hexc(0xd8d4c8), 0.5))
	case baseEarth:
		// 판축: 층층이 다진 흙 줄
		m.SetMat(MatMud)
		m.Box(x0-e, y0-e, 0, x1+e, y1+e, zb, bc, bc.Scale(1.06))
		m.SetMat(MatFlat)
		for z := 0.05; z < zb-0.02; z += 0.05 {
			wface{'y', y1 + e}.quad(m, bc.Scale(0.86), x0-e, z-0.003, x1+e, z+0.003, 0.003)
			wface{'x', x1 + e}.quad(m, bc.Scale(0.86), y0-e, z-0.003, y1+e, z+0.003, 0.003)
		}
	case baseDeck:
		// 낮은 돌 위 들린 마루(엔가와)와 난간
		zs := zb * 0.35
		m.Box(x0-e, y0-e, 0, x1+e, y1+e, zs, bc, bc)
		m.SetMat(MatPlank)
		wd := c.col.Mix(hexc(0x8a6a48), 0.4)
		for _, p := range [][2]float64{{x1 + e, y1 + e}, {x0 - e, y1 + e}, {x1 + e, y0 - e}, {(x0 + x1) / 2, y1 + e}, {x1 + e, (y0 + y1) / 2}} {
			m.Rod(v3(p[0], p[1], zs), v3(p[0], p[1], zb), 0.016, 0.016, 4, wd)
		}
		m.Box(x0-e-0.02, y0-e-0.02, zb-0.025, x1+e+0.02, y1+e+0.02, zb, wd.Scale(0.9), wd.Mix(hexc(0xb89a70), 0.4))
		if big {
			for _, f := range []struct {
				f      wface
				u0, u1 float64
			}{{wface{'y', y1 + e + 0.01}, x0 - e, x1 + e}, {wface{'x', x1 + e + 0.01}, y0 - e, y1 + e}} {
				n := int(math.Round((f.u1 - f.u0) / 0.25))
				for i := 0; i <= n; i++ {
					u := f.u0 + (f.u1-f.u0)*float64(i)/float64(n)
					f.f.box(m, u-0.008, zb, u+0.008, zb+0.07, -0.008, 0.008, wd, wd)
				}
				f.f.box(m, f.u0, zb+0.055, f.u1, zb+0.07, -0.01, 0.01, wd, wd)
			}
		}
	}
	if big && zb > 0.1 && c.base != baseDeck {
		// 앞 돌계단(긴 면 가운데)
		m.SetMat(ternMat(c.base == baseEarth, MatMud, MatCut))
		xm := (x0 + x1) / 2
		for i := 0; i < 3; i++ {
			f := float64(i) / 3
			m.Box(xm-0.22, y1+e, 0, xm+0.22, y1+e+0.16*(1-f), zb*(f+1/3.0), bc.Scale(0.96), bc)
		}
	}
}

// eaBody는 기단(zb) 위에 기둥·칸 채움·창방·두공을 세우고 지붕을 올릴 높이를 돌려준다.
// 보이는 두 면(+y, +x)만 꾸민다. 긴 면이 정면이다.
func eaBody(m *Mesh, c *eaCiv, x0, y0, x1, y1, zb, h float64, big bool) float64 {
	m.SetMat(MatPlaster)
	in := 0.035
	wallC := c.wall
	m.Box(x0+in, y0+in, zb, x1-in, y1-in, h, wallC, wallC)
	alongX := x1-x0 >= y1-y0
	faces := []struct {
		f      wface
		u0, u1 float64
		front  bool
	}{{wface{'y', y1 - in}, x0, x1, alongX}, {wface{'x', x1 - in}, y0, y1, !alongX}}
	beamH := 0.055
	zt := h - beamH // 칸 채움 윗선
	for _, fc := range faces {
		n := max(1, int(math.Round((fc.u1-fc.u0)/0.5)))
		bw := (fc.u1 - fc.u0) / float64(n)
		for i := 0; i < n; i++ {
			u0 := fc.u0 + bw*float64(i) + 0.03
			u1 := u0 + bw - 0.06
			eaInfill(m, c, fc.f, u0, u1, zb, zt, fc.front, i, n)
		}
		// 창방(단청 띠)
		m.SetMat(MatPlank)
		fc.f.quad(m, c.beam, fc.u0, zt, fc.u1, h, 0.012)
		fc.f.quad(m, c.beam2, fc.u0, zt+beamH*0.4, fc.u1, zt+beamH*0.6, 0.014)
	}
	// 기둥
	m.SetMat(MatPlank)
	cr := 0.03
	for _, fc := range faces {
		n := max(1, int(math.Round((fc.u1-fc.u0)/0.5)))
		for i := 0; i <= n; i++ {
			u := fc.u0 + (fc.u1-fc.u0)*float64(i)/float64(n)
			p := fc.f.p(u, zb, 0.005)
			q := fc.f.p(u, zt, 0.005)
			if c.entasis {
				mid := lerp3(p, q, 0.35)
				m.Rod(p, mid, cr*0.95, cr*1.12, 6, c.col)
				m.Rod(mid, q, cr*1.12, cr*0.85, 6, c.col)
			} else {
				m.Rod(p, q, cr, cr, 6, c.col)
			}
			// 주춧돌
			m.SetMat(MatCut)
			m.Box(p.X-0.04, p.Y-0.04, zb, p.X+0.04, p.Y+0.04, zb+0.02, c.baseC.Scale(0.95), c.baseC)
			m.SetMat(MatPlank)
		}
	}
	// 두공: 기둥 위(다포는 칸 사이에도) 짧은 받침을 층층이
	top := h
	if c.brk > 0 {
		bh := c.brk
		m.SetMat(MatPlank)
		under := c.beam.Scale(0.55)
		m.Box(x0+in+0.01, y0+in+0.01, h, x1-in-0.01, y1-in-0.01, h+bh, under, under)
		for _, fc := range faces {
			n := max(1, int(math.Round((fc.u1-fc.u0)/0.5)))
			step := 1.0
			if c.dense {
				step = 0.5
			}
			for t := 0.0; t <= float64(n)+1e-6; t += step {
				u := fc.u0 + (fc.u1-fc.u0)*t/float64(n)
				for k := 0; k < 3; k++ {
					z := h + bh*float64(k)/3
					w := 0.03 + 0.025*float64(k)
					d := 0.012 + 0.03*float64(k)/2
					fc.f.box(m, u-w, z, u+w, z+bh/3*0.85, -0.01, d, ternRGB(k%2 == 0, c.beam, c.beam2), c.beam)
				}
			}
		}
		top = h + bh
	}
	return top
}

// eaInfill은 한 칸(u0~u1, z0~z1)을 문명식 문·창·벽으로 채운다. front는 정면(긴 면).
func eaInfill(m *Mesh, c *eaCiv, f wface, u0, u1, z0, z1 float64, front bool, i, n int) {
	old := m.SetMat(MatFlat)
	defer m.SetMat(old)
	hgt := z1 - z0
	mid := i == n/2 || (n%2 == 0 && i == n/2-1)
	grid := func(a0, b0, a1, b1 float64, nu, nz int, col RGB, w float64) {
		for k := 1; k < nu; k++ {
			u := a0 + (a1-a0)*float64(k)/float64(nu)
			f.quad(m, col, u-w, b0, u+w, b1, 0.01)
		}
		for k := 1; k < nz; k++ {
			z := b0 + (b1-b0)*float64(k)/float64(nz)
			f.quad(m, col, a0, z-w, a1, z+w, 0.01)
		}
	}
	switch c.fill {
	case fillChina:
		if front {
			// 격자문: 위 격자(종이 바탕), 아래 판(裙板)
			f.quad(m, c.lat, u0, z0, u1, z1, 0.006)
			zs := z0 + hgt*0.38
			f.quad(m, c.door, u0+0.02, zs, u1-0.02, z1-0.02, 0.008)
			grid(u0+0.02, zs, u1-0.02, z1-0.02, 4, 5, c.lat, 0.005)
			f.quad(m, c.lat.Scale(0.8), u0+0.03, z0+0.03, u1-0.03, zs-0.03, 0.008)
		} else {
			f.quad(m, c.wall.Scale(0.96), u0, z0, u1, z1, 0.004)
		}
	case fillKorea:
		if front {
			// 띠살문: 세로살 묶음 + 위·가운데·아래 가로띠, 가운데 칸만 문, 옆 칸은 머름 위 창
			za := z0
			if !mid {
				za = z0 + hgt*0.3
				f.quad(m, c.lat.Mix(c.wall, 0.3), u0, z0, u1, za, 0.006) // 머름
			}
			f.quad(m, c.lat, u0, za, u1, z1, 0.006)
			f.quad(m, c.door, u0+0.015, za+0.015, u1-0.015, z1-0.015, 0.008)
			grid(u0+0.015, za+0.015, u1-0.015, z1-0.015, 7, 1, c.lat, 0.003)
			for _, t := range []float64{0.12, 0.5, 0.88} {
				z := za + (z1-za)*t
				f.quad(m, c.lat, u0, z-0.012, u1, z+0.012, 0.01)
			}
		} else {
			// 회벽 + 인방 + 아래 화방벽(돌 박은 벽)
			zl := z0 + hgt*0.32
			f.quad(m, c.lower, u0, z0, u1, zl, 0.006)
			for k := 0; k < 6; k++ {
				for j := 0; j < 2; j++ {
					uu := u0 + (u1-u0)*(float64(k)+0.5+0.5*float64(j%2))/6.5
					zz := z0 + (zl-z0)*(0.3+0.4*float64(j))
					f.quad(m, c.lower.Scale(1.25), uu-0.018, zz-0.014, uu+0.018, zz+0.014, 0.008)
				}
			}
			f.quad(m, c.lat, u0, zl, u1, zl+0.025, 0.01)
			f.quad(m, c.lat, u0, z0+hgt*0.7, u1, z0+hgt*0.7+0.02, 0.01)
		}
	case fillJapan:
		// 요판(검은 판벽) 아래, 위는 쇼지(앞) 또는 흰 회벽(끝)
		zl := z0 + hgt*0.22
		f.quad(m, c.lower, u0, z0, u1, zl, 0.006)
		if front {
			f.quad(m, c.door, u0, zl, u1, z1, 0.006)
			grid(u0, zl, u1, z1, 4, 6, c.lat, 0.003)
		} else {
			f.quad(m, c.col, u0, zl+(z1-zl)*0.55, u1, zl+(z1-zl)*0.55+0.022, 0.01) // 나게시
		}
	case fillHan:
		if front && mid {
			// 판문
			f.quad(m, c.door, u0+0.04, z0, u1-0.04, z0+hgt*0.8, 0.008)
			f.quad(m, c.lat, (u0+u1)/2-0.004, z0, (u0+u1)/2+0.004, z0+hgt*0.8, 0.01)
		} else {
			// 세로 살창(직령창)
			za, zb := z0+hgt*0.45, z0+hgt*0.78
			f.quad(m, c.lat, u0+0.05, za, u1-0.05, zb, 0.008)
			for k := 1; k < 6; k++ {
				u := u0 + 0.05 + (u1-u0-0.1)*float64(k)/6
				f.quad(m, c.wall.Scale(0.85), u-0.006, za+0.01, u+0.006, zb-0.01, 0.01)
			}
		}
		// 천두식 짙은 골조 띠
		f.quad(m, c.col, u0, z0+hgt*0.4, u1, z0+hgt*0.4+0.02, 0.01)
	case fillLiao:
		if front && mid {
			// 정 박은 판문
			f.quad(m, c.door, u0+0.02, z0, u1-0.02, z0+hgt*0.85, 0.008)
			for _, zz := range []float64{0.2, 0.4, 0.6} {
				for k := 1; k < 5; k++ {
					uu := u0 + 0.02 + (u1-u0-0.04)*float64(k)/5
					z := z0 + hgt*zz
					f.quad(m, hexc(0xd8b040), uu-0.008, z-0.008, uu+0.008, z+0.008, 0.011)
				}
			}
		} else if front {
			za, zb := z0+hgt*0.4, z0+hgt*0.75
			f.quad(m, c.lat, u0+0.05, za, u1-0.05, zb, 0.008)
			for k := 1; k < 7; k++ {
				u := u0 + 0.05 + (u1-u0-0.1)*float64(k)/7
				f.quad(m, c.door.Mix(hexc(0xffffff), 0.5), u-0.005, za+0.01, u+0.005, zb-0.01, 0.01)
			}
		}
	}
}

// eaHall2는 기단·몸체·지붕을 갖춘 전각 하나다. 지붕 꼭대기 높이를 돌려준다.
func eaHall2(m *Mesh, c *eaCiv, rp *eaRoofP, x0, y0, x1, y1, zb, h float64, big bool) float64 {
	m.Begin(1)
	eaBase(m, c, x0, y0, x1, y1, zb, big)
	top := eaBody(m, c, x0, y0, x1, y1, zb, zb+h, big)
	m.Begin(2)
	return top + eaRoof(m, rp, x0, y0, x1, y1, top)
}

// eaHall2Story: 아래층 지붕(처마 고리) 위에 몸을 들인 위층과 지붕을 얹는다(겹처마·중층).
func eaHall2Story(m *Mesh, c *eaCiv, lower, upper *eaRoofP, x0, y0, x1, y1, zb, h, h2, ins float64) float64 {
	m.Begin(1)
	eaBase(m, c, x0, y0, x1, y1, zb, true)
	top := eaBody(m, c, x0, y0, x1, y1, zb, zb+h, true)
	m.Begin(2)
	lr := roofWith(*lower, func(p *eaRoofP) { p.orn, p.ridgeH, p.figs = ornNone, 0.02, 0 })
	lt := eaRoof(m, lr, x0, y0, x1, y1, top)
	m.Begin(3)
	z1 := top + lt*0.55
	top2 := eaBody(m, c, x0+ins, y0+ins, x1-ins, y1-ins, z1, z1+h2, true)
	m.Begin(4)
	return top2 + eaRoof(m, upper, x0+ins, y0+ins, x1-ins, y1-ins, top2)
}

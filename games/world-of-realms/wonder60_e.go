package main

import (
	"math"
	"sort"
)

// 6.0.0 대기념물 세밀화 — 묶음 E(남아시아·동남아시아 10종).
// 실제 유적의 평면·층수·탑 배치·재질 색을 따른다. 사라진 윗부분은 널리 알려진 복원안을 따르고 주석에 '추정'이라 적는다.
// 모든 이름 끝에 E60을 붙인다.

func init() {
	wonderFine60["hindsultan"] = hindustanisWonderE60
	wonderFine60["bengal"] = bengalisWonderE60
	wonderFine60["tamil"] = dravidiansWonderE60
	wonderFine60["rajput"] = gurjarasWonderE60
	wonderFine60["irrawaddy"] = burmeseWonderE60
	wonderFine60["paurava"] = puruWonderE60
	wonderFine60["angkor_realm"] = khmerWonderE60
	wonderFine60["nusantara"] = malayWonderE60
	wonderFine60["daiviet"] = vietnameseWonderE60
	wonderFine60["siam_realm"] = siameseWonderE60
}

// ---- 공통 도우미 ----

// symE60: 한 면(+y 쪽을 보는 정면)을 지어 (cx, cy) 둘레로 n번 돌려 붙인다.
// k=0은 +y 면, n=4일 때 k=1은 +x 면(둘 다 화면에 보이는 면)이다.
func symE60(m *Mesh, cx, cy float64, n int, build func(s *Mesh, k int)) {
	lay, mat := m.cur.Layer, m.M
	for k := 0; k < n; k++ {
		s := NewMesh()
		s.cur.Layer = lay
		s.M = mat
		build(s, k)
		sn, cs := math.Sincos(-2 * math.Pi * float64(k) / float64(n))
		s.Transform(func(p V3) V3 {
			dx, dy := p.X-cx, p.Y-cy
			return v3(cx+dx*cs-dy*sn, cy+dx*sn+dy*cs, p.Z)
		})
		m.Append(s)
	}
	m.Begin(lay)
	m.SetMat(mat)
}

// taperE60: 밑면과 윗면 크기가 다른 네모 뿔대(바닥면 생략)
func taperE60(m *Mesh, x0, y0, x1, y1, z0, X0, Y0, X1, Y1, z1 float64, side, top RGB) {
	defer m.primBegin().primEnd()
	a, b, c, d := v3(x0, y0, z0), v3(x1, y0, z0), v3(x1, y1, z0), v3(x0, y1, z0)
	A, B, C, D := v3(X0, Y0, z1), v3(X1, Y0, z1), v3(X1, Y1, z1), v3(X0, Y1, z1)
	m.Face(top, A, B, C, D)
	m.Face(side, d, c, C, D)
	m.Face(side, b, c, C, B)
	m.Face(side, a, b, B, A)
	m.Face(side, a, d, D, A)
}

// plusE60: 모서리를 접어 들인(들여쌓은) 네모 평면의 층. plan은 (축 방향 반길이, 반폭) 쌍들이고,
// 쌍마다 십자로 두 상자를 놓아 합친다. s0·s1은 아래·위 배율, off는 바깥으로 내미는 양(띠·처마).
func plusE60(m *Mesh, cx, cy, z0, z1, s0, s1, off float64, plan [][2]float64, side, top RGB) {
	for _, p := range plan {
		e0, w0, e1, w1 := p[0]*s0+off, p[1]*s0+off, p[0]*s1+off, p[1]*s1+off
		taperE60(m, cx-e0, cy-w0, cx+e0, cy+w0, z0, cx-e1, cy-w1, cx+e1, cy+w1, z1, side, top)
		if p[0] != p[1] {
			taperE60(m, cx-w0, cy-e0, cx+w0, cy+e0, z0, cx-w1, cy-e1, cx+w1, cy+e1, z1, side, top)
		}
	}
}

// 아치 꼴
const (
	arPointE60 = iota // 첨두(무굴식 네 중심 아치에 가깝게)
	arRoundE60        // 반원
	arRectE60         // 네모(인방)
	arOgeeE60         // 오지·말굽(차이티야 창, 연꽃잎 꼴)
)

// archPtsE60: 아치 윤곽. 가운데 아래를 (0, 0)으로 한 (u, z) 점열(왼쪽 아래 → 꼭대기 → 오른쪽 아래).
func archPtsE60(w, h float64, kind int) [][2]float64 {
	if kind == arRectE60 {
		return [][2]float64{{-w / 2, 0}, {-w / 2, h}, {w / 2, h}, {w / 2, 0}}
	}
	var half [][2]float64 // 오른쪽 반: 어깨 → 꼭대기
	switch kind {
	case arRoundE60:
		for i := 0; i <= 4; i++ {
			a := float64(i) / 4 * math.Pi / 2
			half = append(half, [2]float64{w / 2 * math.Cos(a), w / 2 * math.Sin(a)})
		}
	case arOgeeE60:
		for _, p := range [][2]float64{{.5, 0}, {.52, .2}, {.44, .42}, {.26, .58}, {.1, .72}, {0, .95}} {
			half = append(half, [2]float64{p[0] * w, p[1] * w})
		}
	default:
		R := .68 * w
		am := math.Acos((R - w/2) / R)
		for i := 0; i <= 4; i++ {
			a := float64(i) / 4 * am
			half = append(half, [2]float64{w/2 - R + R*math.Cos(a), R * math.Sin(a)})
		}
		half[4][0] = 0
	}
	rise := half[len(half)-1][1]
	if rise > h*.95 {
		f := h * .95 / rise
		for i := range half {
			half[i][1] *= f
		}
		rise = h * .95
	}
	hs := h - rise
	out := [][2]float64{{-w / 2, 0}}
	for i := 0; i < len(half); i++ {
		out = append(out, [2]float64{-half[i][0], hs + half[i][1]})
	}
	for i := len(half) - 2; i >= 0; i-- {
		out = append(out, [2]float64{half[i][0], hs + half[i][1]})
	}
	return append(out, [2]float64{w / 2, 0})
}

// archE60: 벽에 파는 아치 감실 하나
type archE60 struct {
	u, z, w, h float64 // 벽 가운데에서 잰 위치, 바닥 높이, 폭, 높이
	kind       int
	d          float64 // 들어간 깊이
	in         RGB     // 안쪽 벽 색
	rim        RGB     // 아치 안둘레(홍예 밑면) 색. 비우면 벽보다 조금 어둡게
	door       RGB     // 안쪽 벽에 그릴 문·창 색(비우면 없음)
	dw, dh     float64 // 문 크기(아치에 대한 비율)
	frame      RGB     // 아치를 두르는 네모 띠(비우면 없음)
	ft         float64 // 띠 굵기
}

// wallE60: a→b로 선 수직 벽(높이 z0~z1)을 짓고 아치 감실을 실제로 파 넣는다. 벽의 바깥은 a→b의 왼쪽이다.
// 같은 u에 놓인 아치는 위아래로 쌓인 것으로 본다(서로 겹치면 안 된다).
func wallE60(m *Mesh, a, b V3, z0, z1 float64, c RGB, arches ...archE60) {
	dx, dy := b.X-a.X, b.Y-a.Y
	L := math.Hypot(dx, dy)
	dx, dy = dx/L, dy/L
	nx, ny := -dy, dx
	mx, my := (a.X+b.X)/2, (a.Y+b.Y)/2
	P := func(u, z, dep float64) V3 { return v3(mx+dx*u-nx*dep, my+dy*u-ny*dep, z) }
	quad := func(col RGB, u0, u1, za, zb float64) {
		if u1-u0 < 1e-6 || zb-za < 1e-6 {
			return
		}
		m.Face(col, P(u0, za, 0), P(u1, za, 0), P(u1, zb, 0), P(u0, zb, 0))
	}
	ar := append([]archE60(nil), arches...)
	sort.SliceStable(ar, func(i, j int) bool {
		if ar[i].u != ar[j].u {
			return ar[i].u < ar[j].u
		}
		return ar[i].z < ar[j].z
	})
	m.primBegin()
	cur := -L / 2
	for i := 0; i < len(ar); {
		j, wm := i, 0.
		for j < len(ar) && math.Abs(ar[j].u-ar[i].u) < 1e-6 {
			wm = math.Max(wm, ar[j].w)
			j++
		}
		u0, u1 := ar[i].u-wm/2, ar[i].u+wm/2
		quad(c, cur, u0, z0, z1)
		zc := z0
		for _, q := range ar[i:j] {
			quad(c, u0, u1, zc, q.z)
			quad(c, u0, q.u-q.w/2, q.z, q.z+q.h)
			quad(c, q.u+q.w/2, u1, q.z, q.z+q.h)
			pts := archPtsE60(q.w, q.h, q.kind)
			np := len(pts)
			if q.kind != arRectE60 {
				// 아치 어깨 위 삼각 벽(스팬드럴): 바깥 모서리에서 부채꼴로
				l := []V3{P(q.u-q.w/2, q.z+q.h, 0)}
				r := []V3{P(q.u+q.w/2, q.z+q.h, 0)}
				for k := 1; k <= np/2; k++ {
					l = append(l, P(q.u+pts[k][0], q.z+pts[k][1], 0))
					r = append(r, P(q.u+pts[np-1-k][0], q.z+pts[np-1-k][1], 0))
				}
				m.Face(c, l...)
				m.Face(c, r...)
			}
			rim := q.rim
			if rim == (RGB{}) {
				rim = c.Scale(.8)
			}
			back := make([]V3, np)
			for k := 0; k < np; k++ {
				back[k] = P(q.u+pts[k][0], q.z+pts[k][1], q.d)
				if k+1 < np {
					m.Face(rim, P(q.u+pts[k][0], q.z+pts[k][1], 0), P(q.u+pts[k+1][0], q.z+pts[k+1][1], 0),
						P(q.u+pts[k+1][0], q.z+pts[k+1][1], q.d), back[k])
				}
			}
			m.Face(c.Scale(1.04), P(q.u-q.w/2, q.z, 0), P(q.u+q.w/2, q.z, 0), P(q.u+q.w/2, q.z, q.d), P(q.u-q.w/2, q.z, q.d))
			m.Face(q.in, back...)
			zc = q.z + q.h
		}
		quad(c, u0, u1, zc, z1)
		cur = u1
		i = j
	}
	quad(c, cur, L/2, z0, z1)
	m.primEnd()
	// 장식: 안쪽 문·창, 아치를 두른 네모 띠
	om := m.SetMat(MatFlat)
	for _, q := range ar {
		if q.door != (RGB{}) {
			pts := archPtsE60(q.w*q.dw, q.h*q.dh, q.kind)
			f := make([]V3, len(pts))
			for k, p := range pts {
				f[k] = P(q.u+p[0], q.z+p[1], q.d-.004)
			}
			m.Face(q.door, f...)
		}
	}
	m.SetMat(om)
	for _, q := range ar {
		if q.frame != (RGB{}) {
			t := q.ft
			for _, r := range [][4]float64{{q.u - q.w/2 - t, q.u - q.w/2, q.z, q.z + q.h + t}, {q.u + q.w/2, q.u + q.w/2 + t, q.z, q.z + q.h + t}, {q.u - q.w/2, q.u + q.w/2, q.z + q.h, q.z + q.h + t}} {
				m.Face(q.frame, P(r[0], r[2], -.004), P(r[1], r[2], -.004), P(r[1], r[3], -.004), P(r[0], r[3], -.004))
			}
		}
	}
}

// stripE60: a→b 벽면에 덧대는 가로 띠(바깥으로 off만큼 띄운 장식 면)
func stripE60(m *Mesh, a, b V3, z0, z1, off float64, c RGB) {
	dx, dy := b.X-a.X, b.Y-a.Y
	L := math.Hypot(dx, dy)
	ox, oy := -dy/L*off, dx/L*off
	m.Face(c, v3(a.X+ox, a.Y+oy, z0), v3(b.X+ox, b.Y+oy, z0), v3(b.X+ox, b.Y+oy, z1), v3(a.X+ox, a.Y+oy, z1))
}

// blockE60: +y를 보는 네모 덩이(x0~x1, 뒤 yb ~ 앞 yf). 앞면에 아치를 파고 양 옆면과 윗면을 붙인다(뒷면 생략).
func blockE60(m *Mesh, x0, x1, yb, yf, z0, z1 float64, c, top RGB, arches ...archE60) {
	m.primBegin()
	m.Face(top, v3(x0, yb, z1), v3(x1, yb, z1), v3(x1, yf, z1), v3(x0, yf, z1))
	m.Face(c, v3(x0, yb, z0), v3(x0, yf, z0), v3(x0, yf, z1), v3(x0, yb, z1))
	m.Face(c, v3(x1, yb, z0), v3(x1, yf, z0), v3(x1, yf, z1), v3(x1, yb, z1))
	m.primEnd()
	wallE60(m, v3(x0, yf, 0), v3(x1, yf, 0), z0, z1, c, arches...)
}

// lobedE60: 세로 골이 진 회전체(아말라카·연꽃 봉오리·참외 꼴 돔). 둘레 n각의 짝·홀 꼭짓점 반지름을 dep 비율만큼 달리한다.
func lobedE60(m *Mesh, cx, cy, z0, h float64, prof [][2]float64, n int, dep float64, c RGB) {
	defer m.primBegin().primEnd()
	ring := func(k int) []V3 {
		pts := make([]V3, n)
		for i := 0; i < n; i++ {
			a := 2 * math.Pi * float64(i) / float64(n)
			r := prof[k][1]
			if i%2 == 1 {
				r *= 1 - dep
			}
			pts[i] = v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z0+h*prof[k][0])
		}
		return pts
	}
	prev := ring(0)
	for k := 1; k < len(prof); k++ {
		cur := ring(k)
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			col := c
			if i%2 == 1 {
				col = c.Scale(.9)
			}
			if prof[k][1] < 1e-6 {
				m.Face(col, prev[i], prev[j], cur[i])
			} else {
				m.Face(col, prev[i], prev[j], cur[j], cur[i])
			}
		}
		prev = cur
	}
	if prof[len(prof)-1][1] > 1e-6 {
		m.Face(c.Scale(1.05), prev...)
	}
}

// stairE60: +y 쪽으로 내려가는 계단(x0~x1, 위 끝 y0 → 아래 끝 y1, 높이 zt → zb)
func stairE60(m *Mesh, x0, x1, y0, y1, zb, zt float64, n int, c RGB) {
	for i := 0; i < n; i++ {
		f0, f1 := float64(i)/float64(n), float64(i+1)/float64(n)
		m.Box(x0, y0+(y1-y0)*f0, zb, x1, y0+(y1-y0)*f1, zb+(zt-zb)*(1-f0), c.Scale(.88), c.Scale(1.06))
	}
}

// chhatriE60: 기둥 np개가 받친 작은 돔 정자(차트리). r 반지름, h 전체 높이.
func chhatriE60(m *Mesh, cx, cy, z, r, h float64, np int, pil, dome RGB, mat Mat) {
	om := m.SetMat(MatCut)
	m.Prism(cx, cy, z, h*.06, r*1.12, 8, pil.Scale(.92))
	a0 := math.Pi / float64(np)
	for i := 0; i < np; i++ {
		a := a0 + 2*math.Pi*float64(i)/float64(np)
		x, y := cx+math.Cos(a)*r*.88, cy+math.Sin(a)*r*.88
		m.Rod(v3(x, y, z+h*.06), v3(x, y, z+h*.5), r*.11, r*.1, 4, pil)
	}
	// 넓게 내민 차양(차자)과 낮은 목
	m.Lathe(cx, cy, z+h*.5, h*.05, [][2]float64{{0, r * 1.42}, {1, r * 1.05}}, 8, pil.Scale(.86), true)
	m.Cylinder(cx, cy, z+h*.55, h*.07, r*.92, 8, pil)
	m.SetMat(mat)
	m.Lathe(cx, cy, z+h*.62, h*.3, [][2]float64{{0, r * .9}, {.3, r * .86}, {.6, r * .66}, {.85, r * .36}, {1, r * .08}}, 10, dome, false)
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, z+h*.9), v3(cx, cy, z+h*1.06), r*.07, r*.02, 4, cGold)
	m.SetMat(om)
}

// bellStupaE60: 작은 종 모양 탑(봉헌탑·모서리 탑). 받침, 종, 뾰족한 상륜.
func bellStupaE60(m *Mesh, cx, cy, z, r, h float64, n int, c, tip RGB) {
	m.Lathe(cx, cy, z, h, [][2]float64{{0, r}, {.1, r}, {.12, r * .82}, {.2, r * .86}, {.4, r * .74}, {.52, r * .46}, {.58, r * .2}, {.62, r * .26}, {.66, r * .14}, {1, 0}}, n, c, false)
	if tip != c {
		m.Cone(cx, cy, z+h*.7, h*.34, r*.1, 5, tip)
	}
}

// ngonE60: 돌려 놓을 수 있는 정다각 뿔대(rot 라디안). 팔각 단의 평평한 면을 축에 맞출 때 쓴다.
func ngonE60(m *Mesh, cx, cy, z0, z1, r0, r1 float64, n int, rot float64, side, top RGB) {
	defer m.primBegin().primEnd()
	lo, hi := make([]V3, n), make([]V3, n)
	for i := 0; i < n; i++ {
		sn, cs := math.Sincos(rot + 2*math.Pi*float64(i)/float64(n))
		lo[i], hi[i] = v3(cx+cs*r0, cy+sn*r0, z0), v3(cx+cs*r1, cy+sn*r1, z1)
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		m.Face(side, lo[i], lo[j], hi[j], hi[i])
	}
	m.Face(top, hi...)
}

// rampWallE60: +y 쪽으로 내려가는 계단 옆의 비스듬한 난간벽(x0~x1, y0 위 끝 → y1 아래 끝, 윗선 zt → ze)
func rampWallE60(m *Mesh, x0, x1, y0, y1, zb, zt, ze float64, c RGB) {
	defer m.primBegin().primEnd()
	m.Face(c.Scale(1.06), v3(x0, y0, zt), v3(x1, y0, zt), v3(x1, y1, ze), v3(x0, y1, ze))
	m.Face(c, v3(x0, y1, zb), v3(x1, y1, zb), v3(x1, y1, ze), v3(x0, y1, ze))
	for _, x := range []float64{x0, x1} {
		m.Face(c.Scale(.92), v3(x, y0, zb), v3(x, y1, zb), v3(x, y1, ze), v3(x, y0, zt))
	}
}

// ---- 힌두스탄: 후마윤 묘(델리, 1570년경) ----

// hindustanisWonderE60: 모서리를 접은 높은 기단(변마다 아치 17칸), 붉은 사암 몸체에 흰 대리석 띠,
// 네 면 한가운데의 큰 이완(피슈타크)과 양옆 2층 아치, 높은 북 위의 흰 대리석 겹돔, 지붕의 차트리(작은 것은 푸른 타일 돔).
func hindustanisWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	rs, rsD := hexc(0xb4533a), hexc(0x8e3f2c)
	wm := hexc(0xf0ebe0)
	bf := hexc(0xd8bd8c)
	dk := hexc(0x33241e)
	blue := hexc(0x3f86a0)
	// 바닥: 차르바그(사분 정원)의 포장 길과 네 축의 물길
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.06, .06, 0, 4.94, 4.94, .04, bf.Scale(.9), bf)
	m.Box(.24, .24, .04, 4.76, 4.76, .1, rsD, rs.Mix(bf, .4))
	m.SetMat(MatFlat)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		s.Face(hexc(0x4f8fa8), v3(cx-.07, 4.76, .046), v3(cx+.07, 4.76, .046), v3(cx+.07, 4.94, .046), v3(cx-.07, 4.94, .046))
	})

	// 기단: 변마다 아치 17칸(가운데 칸은 계단 입구), 접은 모서리에 한 칸
	const A0, cut0, zp = 2.12, .32, .6
	m.Begin(1)
	m.SetMat(MatCut)
	cell := archE60{z: .13, w: .135, h: .32, kind: arPointE60, d: .05, in: rs.Scale(.6), rim: wm.Scale(.92), door: dk, dw: .6, dh: .72}
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		var ar []archE60
		for i := -8; i <= 8; i++ {
			q := cell
			q.u = float64(i) * .208
			if i == 0 {
				q.w, q.h, q.d, q.dw, q.dh = .19, .38, .09, .8, .85
			}
			ar = append(ar, q)
		}
		a, b := v3(cx-A0+cut0, cy+A0, 0), v3(cx+A0-cut0, cy+A0, 0)
		wallE60(s, a, b, .1, zp, rs, ar...)
		q := cell
		q.w = .17
		c2 := v3(cx+A0, cy+A0-cut0, 0)
		wallE60(s, b, c2, .1, zp, rs, q)
		// 기단 윗선의 흰 띠와 낮은 난간
		stripE60(s, a, b, zp-.07, zp-.035, .006, wm)
		stripE60(s, b, c2, zp-.07, zp-.035, .006, wm)
		s.Box(cx-A0+cut0, cy+A0-.035, zp, cx+A0-cut0, cy+A0, zp+.05, rs, rs.Scale(1.08))
		// 가운데 칸 앞 계단
		stairE60(s, cx-.1, cx+.1, cy+A0, cy+A0+.12, .1, .2, 3, rs.Mix(bf, .3))
	})
	oct := func(A, cut, z float64) []V3 {
		return []V3{v3(cx-A+cut, cy-A, z), v3(cx+A-cut, cy-A, z), v3(cx+A, cy-A+cut, z), v3(cx+A, cy+A-cut, z),
			v3(cx+A-cut, cy+A, z), v3(cx-A+cut, cy+A, z), v3(cx-A, cy+A-cut, z), v3(cx-A, cy-A+cut, z)}
	}
	m.primBegin()
	m.Face(rs.Mix(bf, .45), oct(A0, cut0, zp)...)
	m.primEnd()

	// 묘 몸체: 모서리를 접은 네모(팔각처럼 보인다). 면마다 피슈타크 + 양옆 2층 아치 덩이 + 접은 모서리의 2층 아치
	const A, cut, hw, hp = 1.36, .44, 1.2, 1.52
	yf := cy + A
	sm := archE60{w: .24, h: .42, kind: arPointE60, d: .07, in: rs.Scale(.66), rim: wm.Scale(.9), door: dk, dw: .55, dh: .72, frame: wm, ft: .022}
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		lo, hi := sm, sm
		lo.z, hi.z = zp+.1, zp+.67
		for _, sd := range []float64{-1, 1} {
			x0, x1 := cx+sd*.71-.21, cx+sd*.71+.21
			wallE60(s, v3(x0, yf, 0), v3(x1, yf, 0), zp, zp+hw, rs, lo, hi)
			stripE60(s, v3(x0, yf, 0), v3(x1, yf, 0), zp+hw-.05, zp+hw, .006, wm)
			stripE60(s, v3(x0, yf, 0), v3(x1, yf, 0), zp, zp+.05, .006, bf)
			// 덩이와 피슈타크 사이의 좁게 물러난 벽
			g0, g1 := cx+sd*.5, cx+sd*.42
			s.Face(rs.Scale(.7), v3(g0, yf-.12, zp), v3(g1, yf-.12, zp), v3(g1, yf-.12, zp+hw), v3(g0, yf-.12, zp+hw))
			s.Face(rs.Scale(.85), v3(g0, yf-.12, zp), v3(g0, yf, zp), v3(g0, yf, zp+hw), v3(g0, yf-.12, zp+hw))
		}
		// 접은 모서리
		c1, c2 := v3(cx+A-cut, yf, 0), v3(cx+A, cy+A-cut, 0)
		lo.w, hi.w = .3, .3
		wallE60(s, c1, c2, zp, zp+hw, rs, lo, hi)
		stripE60(s, c1, c2, zp+hw-.05, zp+hw, .006, wm)
		stripE60(s, c1, c2, zp, zp+.05, .006, bf)
		// 피슈타크: 흰 띠를 두른 큰 첨두 아치, 안쪽에 문과 살창
		blockE60(s, cx-.42, cx+.42, yf-.34, yf+.07, zp, zp+hp, rs, rs.Scale(1.06),
			archE60{z: zp + .03, w: .52, h: 1.2, kind: arPointE60, d: .26, in: rs.Scale(.78), rim: bf, door: dk, dw: .42, dh: .4, frame: wm, ft: .045})
		s.SetMat(MatFlat)
		by := yf + .07 - .26 + .004
		s.Face(bf, v3(cx-.16, by, zp+.5), v3(cx+.16, by, zp+.5), v3(cx+.16, by, zp+.56), v3(cx-.16, by, zp+.56))
		s.WinY(by-.012, cx, zp+.64, zp+.94, .2, dk, true)
		// 스팬드럴의 흰 별 무늬, 윗선 흰 띠
		for _, sd := range []float64{-1, 1} {
			x := cx + sd*.2
			s.Face(wm, v3(x-.03, yf+.076, zp+1.14), v3(x, yf+.076, zp+1.11), v3(x+.03, yf+.076, zp+1.14), v3(x, yf+.076, zp+1.17))
		}
		s.SetMat(MatCut)
		s.Box(cx-.435, yf-.34, zp+hp-.045, cx+.435, yf+.085, zp+hp, wm, rs.Mix(bf, .35))
		// 피슈타크 양 모서리의 가는 첨탑(굴다스타)
		for _, sd := range []float64{-1, 1} {
			x := cx + sd*.42
			s.Rod(v3(x, yf+.06, zp+hp), v3(x, yf+.06, zp+hp+.16), .016, .012, 4, wm)
			s.Cone(x, yf+.06, zp+hp+.16, .05, .022, 4, wm)
		}
		// 지붕 차트리: 피슈타크 뒤 양옆의 작은 것(푸른 타일 돔)
		for _, sd := range []float64{-1, 1} {
			chhatriE60(s, cx+sd*.66, yf-.2, zp+hw, .1, .36, 4, wm.Scale(.95), blue, MatTile)
		}
	})
	m.primBegin()
	m.Face(rs.Mix(bf, .35), oct(A, cut, zp+hw)...)
	m.primEnd()
	// 모서리 큰 차트리 넷
	m.Begin(2)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		chhatriE60(m, cx+p[0]*.98, cy+p[1]*.98, zp+hw, .17, .54, 8, rs.Mix(wm, .25), wm, MatMarble)
	}
	// 북(드럼): 붉은 사암에 흰 대리석 띠와 판
	zr := zp + hw
	m.SetMat(MatCut)
	m.Prism(cx, cy, zr, .09, .86, 8, rs.Scale(.95))
	m.Cylinder(cx, cy, zr+.09, .05, .73, 24, wm)
	m.Cylinder(cx, cy, zr+.14, .3, .705, 24, rs)
	m.Cylinder(cx, cy, zr+.44, .05, .74, 24, wm)
	m.SetMat(MatFlat)
	for i := 0; i < 16; i++ {
		a0, a1 := 2*math.Pi*(float64(i)+.3)/16, 2*math.Pi*(float64(i)+.7)/16
		r := .712
		m.Face(wm.Scale(.96), v3(cx+math.Cos(a0)*r, cy+math.Sin(a0)*r, zr+.21), v3(cx+math.Cos(a1)*r, cy+math.Sin(a1)*r, zr+.21),
			v3(cx+math.Cos(a1)*r, cy+math.Sin(a1)*r, zr+.39), v3(cx+math.Cos(a0)*r, cy+math.Sin(a0)*r, zr+.39))
	}
	// 흰 대리석 돔과 놋쇠 상륜
	m.SetMat(MatMarble)
	zd := zr + .49
	m.Lathe(cx, cy, zd, 1.0, [][2]float64{{0, .72}, {.07, .78}, {.2, .82}, {.34, .8}, {.48, .735}, {.62, .615}, {.75, .46}, {.86, .3}, {.94, .15}, {1, .035}}, 24, wm, false)
	m.SetMat(MatMetal)
	m.Rod(v3(cx, cy, zd+.98), v3(cx, cy, zd+1.34), .022, .008, 5, cGold)
	for i, r := range []float64{.05, .038, .028} {
		m.Sphere(cx, cy, zd+1.04+float64(i)*.08, r, 6, cGold)
	}
	m.Begin(3)
	m.SetMat(MatFlat)
	m.Flag(4.28, 4.28, zp, .62, pc)
}

// ---- 벵골: 소마푸라 마하비하라(파하르푸르, 8세기 말) ----

// bengalisWonderE60: 승방 177칸이 네모나게 둘러싼 안뜰, 북문, 한가운데 십자형 3단 벽돌 사당(모서리를 여러 번 접은 평면,
// 단마다 테라코타 판 띠와 둘레길). 사라진 꼭대기는 네모 탑 위 층단 지붕과 작은 탑으로 복원(추정).
func bengalisWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	bk, bkD := hexc(0xa85a3c), hexc(0x86442e)
	tc := hexc(0xcc7a40)
	lm := hexc(0xcdb38e)
	dk := hexc(0x2c1c14)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .03, hexc(0x8f8a56), hexc(0xa39a62))
	m.SetMat(MatBrick)
	m.Box(cx-1.55, cy-1.55, .03, cx+1.55, cy+1.55, .045, bkD, bk.Mix(lm, .35))

	// 승방: 바깥벽은 두껍고 밋밋하다. 안뜰 쪽으로 툇마루와 방 문이 줄지어 있다
	m.Begin(1)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		s.Box(.14, 4.44, .03, 4.86, 4.86, .38, bk, bk.Mix(lm, .25))
		s.Box(.12, 4.84, .03, 4.88, 4.88, .11, bkD, bkD)
		s.Box(.14, 4.8, .38, 4.86, 4.86, .43, bk.Scale(.94), bk)
		s.Box(.58, 4.3, .03, 4.42, 4.44, .075, lm.Scale(.8), lm.Scale(.95))
		s.SetMat(MatFlat)
		for i := 0; i < 17; i++ {
			x := .72 + float64(i)*.222
			if math.Abs(x-cx) < .34 {
				continue
			}
			s.Face(dk, v3(x-.05, 4.434, .085), v3(x+.05, 4.434, .085), v3(x+.05, 4.434, .27), v3(x-.05, 4.434, .27))
			s.Face(lm, v3(x-.065, 4.433, .27), v3(x+.065, 4.433, .27), v3(x+.065, 4.433, .295), v3(x-.065, 4.433, .295))
		}
		s.SetMat(MatBrick)
		if k == 0 {
			// 북문: 바깥으로 튀어나온 문루와 기둥 선 문간, 계단
			blockE60(s, cx-.46, cx+.46, 4.2, 4.93, .03, .56, bk, bk.Mix(lm, .25),
				archE60{z: .1, w: .3, h: .34, kind: arRectE60, d: .12, in: dk},
				archE60{u: -.3, z: .18, w: .1, h: .22, kind: arRectE60, d: .03, in: bkD},
				archE60{u: .3, z: .18, w: .1, h: .22, kind: arRectE60, d: .03, in: bkD})
			s.Box(cx-.48, 4.18, .56, cx+.48, 4.95, .6, lm.Scale(.9), bk.Mix(lm, .35))
			s.Face(bk, v3(cx-.46, 4.2, .03), v3(cx+.46, 4.2, .03), v3(cx+.46, 4.2, .56), v3(cx-.46, 4.2, .56))
			for _, sd := range []float64{-1, 1} {
				s.Rod(v3(cx+sd*.08, 4.9, .1), v3(cx+sd*.08, 4.9, .44), .022, .022, 5, lm)
			}
			stairE60(s, cx-.2, cx+.2, 4.93, 4.99, .0, .1, 2, lm.Scale(.9))
		} else {
			// 나머지 세 변 가운데의 큰 방(안뜰 쪽으로 튀어나온다)
			s.Box(cx-.32, 4.22, .03, cx+.32, 4.5, .47, bk, bk.Mix(lm, .25))
			s.SetMat(MatFlat)
			s.Face(dk, v3(cx-.09, 4.214, .08), v3(cx+.09, 4.214, .08), v3(cx+.09, 4.214, .32), v3(cx-.09, 4.214, .32))
			s.SetMat(MatBrick)
		}
	})

	// 가운데 사당: 십자형 3단
	plan := [][2]float64{{1.32, .4}, {1.1, .66}, {.88, .88}}
	terr := func(z0, z1, s float64, pl [][2]float64) {
		m.SetMat(MatBrick)
		plusE60(m, cx, cy, z0, z1, s, s, 0, pl, bk, bk.Mix(lm, .3))
		h := z1 - z0
		plusE60(m, cx, cy, z0, z0+h*.14, s, s, .016, pl, bkD, bkD)
		// 테라코타 판 띠 두 줄
		m.SetMat(MatFlat)
		plusE60(m, cx, cy, z0+h*.3, z0+h*.42, s, s, .008, pl, tc, tc)
		plusE60(m, cx, cy, z0+h*.56, z0+h*.68, s, s, .008, pl, tc.Scale(.9), tc)
		m.SetMat(MatBrick)
		plusE60(m, cx, cy, z1-h*.1, z1, s, s, .028, pl, lm.Scale(.9), bk.Mix(lm, .4))
	}
	m.Begin(1)
	terr(.045, .4, 1, plan)
	terr(.4, .82, .8, plan)
	plan3 := [][2]float64{{.92, .26}, {.72, .46}, {.58, .58}}
	terr(.82, 1.3, 1, plan3)
	// 3단 팔 끝의 앞방 문(네 방향)
	m.Begin(2)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		wallE60(s, v3(cx-.26, cy+.921, 0), v3(cx+.26, cy+.921, 0), .87, 1.24, bk,
			archE60{z: .87, w: .2, h: .3, kind: arOgeeE60, d: .06, in: dk, rim: lm})
		// 1단·2단을 오르는 북쪽 큰 계단
		if k == 0 {
			stairE60(s, cx-.22, cx+.22, cy+1.32, cy+1.62, .045, .4, 6, lm.Scale(.92))
			s.Box(cx-.27, cy+1.32, .045, cx-.22, cy+1.64, .3, bk, bk)
			s.Box(cx+.22, cy+1.32, .045, cx+.27, cy+1.64, .3, bk, bk)
			stairE60(s, cx-.18, cx+.18, cy+1.056, cy+1.3, .4, .82, 5, lm.Scale(.92))
		}
		// 단 벽의 얕은 벽기둥(리듬)
		s.SetMat(MatFlat)
		for _, x := range []float64{-.24, 0, .24} {
			if k == 0 && x == 0 {
				continue
			}
			s.Face(bkD, v3(cx+x-.025, cy+1.326, .1), v3(cx+x+.025, cy+1.326, .1), v3(cx+x+.025, cy+1.326, .36), v3(cx+x-.025, cy+1.326, .36))
		}
	})
	// 가운데 네모 탑(속이 빈 벽돌 통): 면마다 감실, 위는 층단 지붕과 작은 탑(추정)
	m.Begin(2)
	m.SetMat(MatBrick)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		wallE60(s, v3(cx-.46, cy+.46, 0), v3(cx+.46, cy+.46, 0), 1.3, 2.0, bk,
			archE60{z: 1.42, w: .26, h: .4, kind: arOgeeE60, d: .05, in: bkD.Scale(.8), rim: lm, door: dk, dw: .5, dh: .6})
		for _, sd := range []float64{-1, 1} {
			s.Box(cx+sd*.43-.035, cy+.46, 1.3, cx+sd*.43+.035, cy+.475, 2.0, bk.Scale(1.06), bk)
		}
	})
	m.Box(cx-.48, cy-.48, 1.3, cx+.48, cy+.48, 1.37, bkD, bkD)
	m.SetMat(MatFlat)
	m.Box(cx-.47, cy-.47, 1.78, cx+.47, cy+.47, 1.86, tc, tc)
	m.SetMat(MatBrick)
	m.Box(cx-.52, cy-.52, 1.94, cx+.52, cy+.52, 2.0, lm.Scale(.92), lm)
	z := 2.0
	for i := 0; i < 4; i++ {
		r := .45 - float64(i)*.075
		m.Box(cx-r, cy-r, z, cx+r, cy+r, z+.11, bk.Scale(1-.04*float64(i%2)), bk.Mix(lm, .3))
		m.Box(cx-r-.025, cy-r-.025, z+.11, cx+r+.025, cy+r+.025, z+.14, lm.Scale(.82), bk.Mix(lm, .45))
		// 층 모서리의 작은 탑
		if i < 3 {
			for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				bellStupaE60(m, cx+p[0]*(r-.03), cy+p[1]*(r-.03), z+.14, .04, .13, 6, bk.Mix(lm, .25), bk.Mix(lm, .25))
			}
		}
		z += .14
	}
	m.Cylinder(cx, cy, z, .07, .2, 12, bk)
	bellStupaE60(m, cx, cy, z+.07, .2, .62, 12, bk.Mix(lm, .2), cGold)
	// 안뜰의 봉헌탑과 우물
	m.Begin(1)
	for _, p := range [][3]float64{{3.95, 3.7, .11}, {3.7, 3.98, .08}, {1.0, 3.85, .1}, {3.9, 1.1, .1}, {1.05, 1.0, .09}} {
		m.Box(p[0]-p[2]*1.2, p[1]-p[2]*1.2, .03, p[0]+p[2]*1.2, p[1]+p[2]*1.2, .09, bkD, bk)
		bellStupaE60(m, p[0], p[1], .09, p[2], p[2]*3, 8, bk.Mix(lm, .15), bk.Mix(lm, .15))
	}
	m.Cylinder(4.0, 3.2, .03, .08, .09, 10, lm.Scale(.8))
	m.Begin(3)
	m.SetMat(MatFlat)
	m.Flag(cx+.36, 4.9, .6, .5, pc)
}

// ---- 드라비다: 브리하디슈바라 사원(탄자부르, 1010년) ----

// dravidiansWonderE60: 화강암 비마나 — 2층 벽체 위에 13층이 곧게 줄어드는 피라미드, 팔각 목과 한 덩이 돔 지붕돌, 금빛 칼라샤.
// 동쪽으로 이어진 평지붕 만다파, 그 앞에 떨어져 선 난디 정자(기둥 위 평지붕, 검은 난디 상),
// 북쪽의 암만 사당·찬디케슈바라 사당과 경내를 두른 기둥 회랑 한 변.
func dravidiansWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, vy = 2.95, 1.5
	g, gD, gL := hexc(0xc9a67e), hexc(0xa5825e), hexc(0xdcc09a)
	dk := hexc(0x3a2c22)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, hexc(0xb8a688), hexc(0xcab896))
	// 낮은 바깥 기단(우파피타)과 몰딩 띠(아디슈타나)
	m.Begin(1)
	const hv, mw, my1 = 1.0, .6, 3.55
	m.Box(cx-hv-.1, vy-hv-.1, .05, cx+hv+.1, vy+hv+.1, .17, gD, g)
	m.Box(cx-mw-.1, vy+hv, .05, cx+mw+.1, my1+.1, .17, gD, g)
	for _, b := range [][3]float64{{.17, .23, .035}, {.23, .28, .0}, {.28, .34, .025}} {
		c := g
		if b[2] == 0 {
			c = gD
		}
		m.Box(cx-hv-b[2], vy-hv-b[2], b[0], cx+hv+b[2], vy+hv+b[2], b[1], c, gL)
		m.Box(cx-mw-b[2], vy+hv, b[0], cx+mw+b[2], my1+b[2], b[1], c, gL)
	}
	// 비마나 벽체 두 층: 벽기둥 사이 감실, 층 사이와 위에 크게 내민 처마(카포타)
	niche := archE60{w: .11, h: .2, kind: arRectE60, d: .03, in: gD.Scale(.7)}
	symE60(m, cx, vy, 4, func(s *Mesh, k int) {
		for f := 0; f < 2; f++ {
			z0 := .34 + float64(f)*.4
			z1 := z0 + .36
			var ar []archE60
			for _, u := range []float64{-.74, -.38, .38, .74} {
				q := niche
				q.u, q.z = u, z0+.08
				ar = append(ar, q)
			}
			ar = append(ar, archE60{z: z0 + .04, w: .22, h: .28, kind: arRectE60, d: .05, in: dk, frame: gL, ft: .025})
			wallE60(s, v3(cx-hv, vy+hv, 0), v3(cx+hv, vy+hv, 0), z0, z1, g, ar...)
			for _, u := range []float64{-.96, -.56, -.2, .2, .56, .96} {
				s.Box(cx+u-.03, vy+hv, z0, cx+u+.03, vy+hv+.02, z1, gL, gL)
			}
		}
	})
	m.Box(cx-hv-.06, vy-hv-.06, .7, cx+hv+.06, vy+hv+.06, .74, gD, gL)
	m.Box(cx-hv-.07, vy-hv-.07, 1.1, cx+hv+.07, vy+hv+.07, 1.145, gD, gL)

	// 13층 피라미드: 층마다 처마 띠와 작은 사당 줄(모서리 쿠타, 가운데 살라)
	m.Begin(2)
	z := vimanaE60(m, cx, vy, 1.145, .94, .34, 13, .215, .16, g, gD, gL)
	// 꼭대기: 네모 받침 모서리의 난디, 팔각 목(그리바), 여덟 모 돔 지붕돌(시카라), 금빛 스투피
	m.Begin(3)
	m.Box(cx-.33, vy-.33, z, cx+.33, vy+.33, z+.035, gD, gL)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		m.Box(cx+p[0]*.28-.035, vy+p[1]*.28-.035, z+.035, cx+p[0]*.28+.035, vy+p[1]*.28+.035, z+.09, gD.Scale(.8), gD)
	}
	m.Prism(cx, vy, z+.035, .15, .22, 8, g)
	m.Lathe(cx, vy, z+.185, .38, [][2]float64{{0, .29}, {.1, .35}, {.3, .37}, {.55, .33}, {.78, .235}, {.92, .13}, {1, .05}}, 8, gL.Scale(.96), true)
	m.SetMat(MatMetal)
	m.Lathe(cx, vy, z+.565, .2, [][2]float64{{0, .03}, {.2, .06}, {.4, .03}, {.6, .045}, {.8, .015}, {1, 0}}, 8, cGold, false)

	// 만다파: 비마나보다 낮은 평지붕 긴 채. 옆면에 벽기둥과 감실, 옆 계단
	m.Begin(1)
	m.SetMat(MatCut)
	const my0, mz = vy + hv, .95
	var ar []archE60
	for i := 0; i < 5; i++ {
		q := niche
		q.u, q.z, q.h = -.42+float64(i)*.21, .44, .26
		if i == 2 {
			q.w, q.h, q.z, q.in = .16, .36, .34, dk
		}
		ar = append(ar, q)
	}
	wallE60(m, v3(cx+mw, my1, 0), v3(cx+mw, my0, 0), .34, mz, g, ar...)
	wallE60(m, v3(cx-mw, my1, 0), v3(cx+mw, my1, 0), .34, mz, g,
		archE60{z: .34, w: .26, h: .44, kind: arRectE60, d: .08, in: dk, frame: gL, ft: .03},
		archE60{u: -.38, z: .44, w: .1, h: .26, kind: arRectE60, d: .03, in: gD.Scale(.7)},
		archE60{u: .38, z: .44, w: .1, h: .26, kind: arRectE60, d: .03, in: gD.Scale(.7)})
	m.Box(cx-mw, my0, .34, cx-mw+.02, my1, mz, g, g)
	m.primBegin()
	m.Face(gL, v3(cx-mw, my0, mz), v3(cx+mw, my0, mz), v3(cx+mw, my1, mz), v3(cx-mw, my1, mz))
	m.primEnd()
	for i := 0; i <= 5; i++ {
		y := my1 - .02 - float64(i)*.205
		m.Box(cx+mw, y-.028, .34, cx+mw+.02, y+.028, mz, gL, gL)
	}
	m.Box(cx-mw-.05, my0, mz, cx+mw+.05, my1+.05, mz+.04, gD, gL)
	m.Box(cx-mw+.03, my0, mz+.04, cx+mw-.03, my1-.03, mz+.09, g, gL)
	// 옆 계단(북·남 출입구)과 정면 계단
	m.Box(cx+mw, 2.88, .05, cx+mw+.2, 3.16, .34, gD, gL)
	for i := 0; i < 4; i++ {
		f := float64(i) / 4
		m.Box(cx+mw+.2+f*.2, 2.92, .05, cx+mw+.2+(f+.25)*.2, 3.12, .05+.29*(1-f), g.Scale(.88), gL)
	}
	stairE60(m, cx-.26, cx+.26, my1, my1+.28, .05, .34, 6, g)
	m.Box(cx-.32, my1, .05, cx-.26, my1+.3, .4, gD, gL)
	m.Box(cx+.26, my1, .05, cx+.32, my1+.3, .4, gD, gL)

	// 난디 정자: 높은 기단, 기둥 열둘, 평지붕과 처마. 안에 사당을 바라보는 검은 난디
	const ny0, ny1 = 3.95, 4.64
	m.Begin(2)
	m.Box(cx-.42, ny0, .05, cx+.42, ny1, .28, g, gL)
	m.Box(cx-.44, ny0-.02, .05, cx+.44, ny1+.02, .1, gD, gD)
	m.Box(cx-.44, ny0-.02, .24, cx+.44, ny1+.02, .28, gD, gL)
	stairE60(m, cx-.16, cx+.16, ny1, ny1+.2, .05, .28, 4, g)
	m.SetMat(MatRock)
	nd := hexc(0x3c3834)
	m.Ellipsoid(v3(cx, ny1-.2, .42), v3(cx, ny0+.22, .43), .13, 8, nd)
	m.Sphere(cx, ny0+.26, .55, .07, 6, nd)
	m.Ellipsoid(v3(cx, ny0+.22, .52), v3(cx, ny0+.1, .56), .065, 6, nd)
	m.SetMat(MatCut)
	for _, x := range []float64{-.34, -.115, .115, .34} {
		for _, y := range []float64{ny0 + .08, ny0 + .26, ny1 - .26, ny1 - .08} {
			if math.Abs(x) < .3 && y > ny0+.1 && y < ny1-.1 {
				continue
			}
			m.Box(cx+x-.035, y-.035, .28, cx+x+.035, y+.035, .33, gD, gL)
			m.Rod(v3(cx+x, y, .33), v3(cx+x, y, .72), .028, .026, 6, gL)
			m.Box(cx+x-.04, y-.04, .7, cx+x+.04, y+.04, .75, gD, gL)
		}
	}
	m.Begin(3)
	m.Box(cx-.47, ny0-.05, .75, cx+.47, ny1+.05, .79, gD, gL)
	m.Box(cx-.41, ny0+.01, .79, cx+.41, ny1-.01, .86, g, gL)

	// 암만 사당(남향): 작은 비마나와 앞 만다파
	m.Begin(1)
	const ax, ay = .95, 3.7
	m.Box(ax-.36, ay-.36, .05, ax+1.0, ay+.36, .14, gD, g)
	m.Box(ax-.28, ay-.28, .14, ax+.28, ay+.28, .62, g, gL)
	m.Box(ax-.31, ay-.31, .58, ax+.31, ay+.31, .62, gD, gL)
	m.Box(ax+.28, ay-.24, .14, ax+.92, ay+.24, .5, g, gL)
	m.Box(ax+.28, ay-.27, .5, ax+.95, ay+.27, .54, gD, gL)
	m.SetMat(MatFlat)
	m.WinX(ax+.92, ay, .16, .4, .14, dk, false)
	for _, y := range []float64{-.17, 0, .17} {
		m.WinY(ay+.28, ax+y, .26, .46, .06, gD.Scale(.7), false)
	}
	m.SetMat(MatCut)
	m.Begin(2)
	za := vimanaE60(m, ax, ay, .62, .27, .13, 4, .13, .11, g, gD, gL)
	m.Prism(ax, ay, za, .05, .08, 8, g)
	m.Lathe(ax, ay, za+.05, .15, [][2]float64{{0, .11}, {.15, .14}, {.5, .135}, {.8, .08}, {1, .02}}, 8, gL.Scale(.96), true)
	m.SetMat(MatMetal)
	m.Cone(ax, ay, za+.2, .08, .025, 5, cGold)
	// 찬디케슈바라 사당: 비마나 북쪽 곁의 작은 사당
	m.SetMat(MatCut)
	const qx, qy = 1.3, 2.35
	m.Box(qx-.2, qy-.2, .05, qx+.2, qy+.2, .12, gD, g)
	m.Box(qx-.15, qy-.15, .12, qx+.15, qy+.15, .46, g, gL)
	m.Box(qx-.18, qy-.18, .43, qx+.18, qy+.18, .47, gD, gL)
	zq := vimanaE60(m, qx, qy, .47, .15, .09, 2, .1, .09, g, gD, gL)
	m.Lathe(qx, qy, zq, .13, [][2]float64{{0, .07}, {.2, .1}, {.6, .09}, {1, .015}}, 8, gL.Scale(.96), true)
	m.SetMat(MatFlat)
	m.WinX(qx+.15, qy, .14, .34, .1, dk, false)

	// 경내 회랑(북쪽 한 변): 뒷벽, 기둥 줄, 평지붕
	m.Begin(1)
	m.SetMat(MatCut)
	m.Box(.12, .14, .05, .2, 4.86, .46, g, gL)
	m.Box(.2, .14, .05, .5, 4.86, .1, gD, g)
	for y := .22; y < 4.85; y += .22 {
		m.Rod(v3(.45, y, .1), v3(.45, y, .4), .022, .022, 5, gL)
	}
	m.Box(.12, .12, .4, .52, 4.88, .45, gD, gL)
	m.Box(.12, .12, .45, .2, 4.88, .5, g, gL)
	m.Begin(3)
	m.SetMat(MatFlat)
	m.Flag(4.4, 4.4, .05, .85, pc)
}

// vimanaE60: 드라비다식 층단 탑(탈라). n층이 r0→r1로 곧게 줄고, 층마다 처마 띠와 모서리 쿠타·가운데 살라가 선다.
// 살라는 화면에 보이는 두 면(+x, +y)에만 놓는다. 꼭대기 높이를 돌려준다.
func vimanaE60(m *Mesh, cx, cy, z, r0, r1 float64, n int, h0, h1 float64, g, gD, gL RGB) float64 {
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		r := r0 + (r1-r0)*t
		h := h0 + (h1-h0)*t
		in := r0 * .035
		c := g.Scale(1 - .05*float64(i%2))
		m.Box(cx-r+in, cy-r+in, z, cx+r-in, cy+r-in, z+h, c, gL)
		m.Box(cx-r, cy-r, z+h*.52, cx+r, cy+r, z+h*.52+h*.1, gD, gL)
		// 모서리 쿠타(네모 작은 사당)
		ks := r0 * (.058 - .018*t)
		for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			x, y := cx+p[0]*(r-ks), cy+p[1]*(r-ks)
			m.Box(x-ks, y-ks, z, x+ks, y+ks, z+h*.5, gL.Scale(.97), gL)
			m.Pyramid(x-ks*1.1, y-ks*1.1, x+ks*1.1, y+ks*1.1, z+h*.5, h*.36, g.Scale(.93))
		}
		// 살라(긴 통지붕 사당)
		var us []float64
		switch {
		case i*5 < n*2:
			us = []float64{-.5, 0, .5}
		case i*4 < n*3:
			us = []float64{0}
		}
		for _, u := range us {
			w := ks * 2.1
			if u == 0 {
				w = ks * 3
			}
			x, y := cx+u*r, cy+r-ks
			m.Box(x-w, y-ks, z, x+w, y+ks, z+h*.5, gL.Scale(.97), gL)
			m.GableX(x-w, y-ks, x+w, y+ks, z+h*.5, h*.3, 0, g.Scale(.93), gD)
			x, y = cx+r-ks, cy+u*r
			m.Box(x-ks, y-w, z, x+ks, y+w, z+h*.5, gL.Scale(.97), gL)
			m.GableY(x-ks, y-w, x+ks, y+w, z+h*.5, h*.3, 0, g.Scale(.93), gD)
		}
		z += h
	}
	return z
}

// ---- 구르자라: 솜나트 사원(프라바스 파탄; 지금 건물은 1951년에 마루-구르자라 양식으로 다시 세운 것) ----

// spireE60: 곡선 시카라 한 채. 모서리를 접은 네모 평면이 위로 갈수록 안으로 휘며 줄고, 꼭대기에 주름진 아말라카가 놓인다.
// n은 가로 켜 수, lata는 면 가운데 돌출 띠(라타)의 색. fine이 아니면 작은 탑용으로 면을 아낀다.
func spireE60(m *Mesh, cx, cy, z0, r, h float64, n int, c, lata RGB, fine bool) {
	rr := func(t float64) float64 { return r * (1 - .7*math.Pow(t, 1.9)) }
	for i := 0; i < n; i++ {
		t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
		sh := 1 - .07*float64(i%2)
		za, zb := z0+h*t0, z0+h*t1
		if fine {
			plusE60(m, cx, cy, za, zb, rr(t0), rr(t1)*1.02, 0, [][2]float64{{.88, .88}}, c.Scale(sh), c)
			plusE60(m, cx, cy, za, zb, rr(t0), rr(t1)*1.02, 0, [][2]float64{{1, .46}}, lata.Scale(sh), lata)
		} else {
			plusE60(m, cx, cy, za, zb, rr(t0), rr(t1)*1.02, 0, [][2]float64{{1, 1}}, lata.Mix(c, .5).Scale(sh), c)
		}
	}
	rn := rr(1)
	if fine {
		m.Cylinder(cx, cy, z0+h, r*.1, rn*.7, 8, c.Scale(.85))
		lobedE60(m, cx, cy, z0+h+r*.08, r*.24, [][2]float64{{0, rn * .7}, {.25, rn * 1.2}, {.5, rn * 1.32}, {.75, rn * 1.2}, {1, rn * .6}}, 16, .14, c)
	} else {
		m.Lathe(cx, cy, z0+h, r*.3, [][2]float64{{0, rn * .7}, {.3, rn * 1.3}, {.7, rn * 1.2}, {1, rn * .3}}, 6, c, true)
	}
}

// gurjarasWonderE60: 꿀빛 사암의 세카리 시카라(큰 탑에 작은 반쪽 탑 우루슈링가가 층층이 붙는다)와 아말라카·칼라샤·깃대,
// 높은 몰딩 기단, 발코니가 난 2층 만다파와 종 모양 장식이 층층이 쌓인 삼바라나 지붕, 동쪽 현관. 바닷가의 화살 기둥(반 스탐바).
func gurjarasWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cy, sx, mx = 2.5, 1.6, 3.12 // 중심축 y, 성소 중심 x, 만다파 중심 x
	c, cD, cL := hexc(0xe2cd9a), hexc(0xb69a66), hexc(0xf2e2b6)
	dk := hexc(0x3a2c20)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, hexc(0xc2b392), hexc(0xd4c6a4))
	m.Box(.4, 1.25, .05, 4.5, 3.75, .17, cD, cL.Scale(.94))
	stairE60(m, 2.0, 3.0, 3.75, 3.93, .05, .17, 2, c)
	sanct := [][2]float64{{.8, .36}, {.7, .7}}
	hall := [][2]float64{{.98, .4}, {.74, .74}}
	// 기단(피타)과 벽체(만도바라): 몰딩 띠, 조각 감실 띠, 처마
	m.Begin(1)
	body := func(x float64, pl [][2]float64, zt float64) {
		plusE60(m, x, cy, .17, zt, 1, 1, 0, pl, c, cL)
		plusE60(m, x, cy, .17, .25, 1, 1, .05, pl, cD, cL)
		plusE60(m, x, cy, .25, .33, 1, 1, .03, pl, c, cL)
		plusE60(m, x, cy, .33, .37, 1, 1, .045, pl, cD.Scale(.9), cL)
		plusE60(m, x, cy, .37, .46, 1, 1, .02, pl, cL, cL)
		// 조각 띠(장가): 어두운 감실과 밝은 상이 번갈아 보이도록 두 줄
		plusE60(m, x, cy, .6, .78, 1, 1, .008, pl, cD.Scale(.82), cL)
		plusE60(m, x, cy, .66, .72, 1, 1, .016, pl, cL, cL)
		plusE60(m, x, cy, zt-.07, zt, 1, 1, .05, pl, cD, cL)
	}
	body(sx, sanct, 1.08)
	body(mx, hall, 1.08)
	m.Box(sx, cy-.5, .17, mx, cy+.5, 1.08, c, cL)
	// 성소 세 면 가운데의 발코니 창(자로카)
	m.SetMat(MatFlat)
	m.WinY(cy+.8, sx, .5, .82, .22, dk, false)
	m.Face(cL, v3(sx-.14, cy+.83, .46), v3(sx+.14, cy+.83, .46), v3(sx+.14, cy+.83, .54), v3(sx-.14, cy+.83, .54))
	m.SetMat(MatCut)

	// 시카라: 큰 탑 + 면마다 세 겹 우루슈링가 + 모서리 작은 탑 세 줄
	m.Begin(2)
	const z0, sr, sh = 1.08, .6, 2.62
	// 면 가운데의 우루슈링가 세 겹: {축에서의 거리, 반지름, 밑 높이, 키}
	for _, q := range [][4]float64{{.57, .23, 0, 1.0}, {.47, .2, .52, .88}, {.42, .16, 1.02, .76}} {
		for k := 0; k < 4; k++ {
			sn, cs := math.Sincos(float64(k) * math.Pi / 2)
			spireE60(m, sx+cs*q[0], cy+sn*q[0], z0+q[2], q[1], q[3], 5, c, cL, true)
		}
	}
	// 모서리의 작은 탑 세 줄과 그 사이 작은 탑
	for _, q := range [][4]float64{{.57, .14, 0, .62}, {.47, .12, .46, .56}, {.39, .1, .88, .5}} {
		for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			spireE60(m, sx+p[0]*q[0], cy+p[1]*q[0], z0+q[2], q[1], q[3], 4, c.Scale(.97), cL, false)
		}
	}
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		spireE60(m, sx+p[0]*.62, cy+p[1]*.33, z0, .11, .5, 4, c.Scale(.97), cL, false)
		spireE60(m, sx+p[0]*.33, cy+p[1]*.62, z0, .11, .5, 4, c.Scale(.97), cL, false)
	}
	spireE60(m, sx, cy, z0, sr, sh, 12, c, cL, true)
	zt := z0 + sh + sr*.3
	m.SetMat(MatMetal)
	m.Lathe(sx, cy, zt, .26, [][2]float64{{0, .05}, {.2, .1}, {.42, .05}, {.6, .07}, {.8, .02}, {1, 0}}, 8, cGold, false)
	// 깃대와 긴 삼각 깃발(드와자)
	m.Begin(3)
	m.SetMat(MatPlank)
	fx, fy := sx-.12, cy+.12
	m.Rod(v3(fx, fy, zt-.12), v3(fx, fy, zt+.5), .014, .01, 4, hexc(0x8a6a3a))
	m.SetMat(MatCloth)
	m.Face(pc, v3(fx, fy, zt+.5), v3(fx, fy, zt+.3), v3(fx+.34, fy+.2, zt+.36))

	// 만다파 2층: 발코니(기둥 사이가 뚫린 층)와 삼바라나 지붕
	m.Begin(2)
	m.SetMat(MatCut)
	plusE60(m, mx, cy, 1.08, 1.5, 1, 1, -.05, hall, c, cL)
	m.SetMat(MatFlat)
	plusE60(m, mx, cy, 1.2, 1.4, 1, 1, -.042, hall, dk, dk)
	m.SetMat(MatCut)
	for _, e := range [][3]float64{{.93, -.3, .3}, {.69, .45, .69}} {
		// 발코니 기둥: 팔 끝면과 몸체 면
		for i := 0; i <= 3; i++ {
			v := e[1] + (e[2]-e[1])*float64(i)/3
			for _, sg := range []float64{-1, 1} {
				m.Box(mx+v-.02, cy+sg*e[0]-.02, 1.2, mx+v+.02, cy+sg*e[0]+.02, 1.4, cL, cL)
				m.Box(mx+sg*e[0]-.02, cy+v-.02, 1.2, mx+sg*e[0]+.02, cy+v+.02, 1.4, cL, cL)
				if e[1] > 0 {
					m.Box(mx-v-.02, cy+sg*e[0]-.02, 1.2, mx-v+.02, cy+sg*e[0]+.02, 1.4, cL, cL)
					m.Box(mx+sg*e[0]-.02, cy-v-.02, 1.2, mx+sg*e[0]+.02, cy-v+.02, 1.4, cL, cL)
				}
			}
		}
	}
	plusE60(m, mx, cy, 1.5, 1.56, 1, 1, .03, hall, cD, cL)
	zr := 1.56
	for i := 0; i < 7; i++ {
		r := .92 - float64(i)*.105
		pl := [][2]float64{{r, r * .46}, {r * .78, r * .78}}
		if i > 3 {
			pl = [][2]float64{{r * .85, r * .85}}
		}
		plusE60(m, mx, cy, zr, zr+.1, 1, .93, 0, pl, c.Scale(1-.06*float64(i%2)), cL)
		// 층 가장자리의 종 모양 장식(간타)
		bs := .035
		nb := 5 - i/2
		for j := 0; j < nb; j++ {
			v := (float64(j)/float64(nb-1)*2 - 1) * r * .72
			for _, sg := range []float64{-1, 1} {
				for _, q := range [][2]float64{{mx + v, cy + sg*r*.8}, {mx + sg*r*.8, cy + v}} {
					m.Pyramid(q[0]-bs, q[1]-bs, q[0]+bs, q[1]+bs, zr+.1, .075, cL)
				}
			}
		}
		zr += .1
	}
	lobedE60(m, mx, cy, zr, .14, [][2]float64{{0, .12}, {.3, .2}, {.6, .19}, {1, .08}}, 16, .14, c)
	m.SetMat(MatMetal)
	m.Lathe(mx, cy, zr+.14, .18, [][2]float64{{0, .035}, {.25, .07}, {.5, .03}, {.7, .045}, {1, 0}}, 8, cGold, false)

	// 동쪽 현관: 기둥 넷과 작은 층단 지붕, 계단
	m.Begin(2)
	m.SetMat(MatCut)
	const px0, px1 = 4.1, 4.42
	m.Box(px0, cy-.36, .17, px1, cy+.36, .46, c, cL)
	m.Box(px0, cy-.38, .17, px1+.02, cy+.38, .25, cD, cL)
	for _, y := range []float64{-.3, .3} {
		for _, x := range []float64{px0 + .05, px1 - .05} {
			m.Rod(v3(x, cy+y, .46), v3(x, cy+y, .98), .035, .03, 6, cL)
		}
	}
	m.Box(px0-.02, cy-.4, .98, px1+.04, cy+.4, 1.05, cD, cL)
	for i := 0; i < 3; i++ {
		f := float64(i) * .07
		zz := 1.05 + float64(i)*.07
		m.Box(px0+f, cy-.36+f*1.4, zz, px1-f, cy+.36-f*1.4, zz+.07, c.Scale(1-.06*float64(i%2)), cL)
	}
	lobedE60(m, (px0+px1)/2, cy, 1.26, .08, [][2]float64{{0, .06}, {.4, .1}, {1, .04}}, 12, .14, c)
	m.SetMat(MatFlat)
	m.WinX(px0, cy, .46, .9, .3, dk, false)
	m.SetMat(MatCut)
	for i := 0; i < 4; i++ {
		f := float64(i) / 4
		m.Box(px1+f*.24, cy-.26, .05, px1+(f+.25)*.24, cy+.26, .05+.41*(1-f), c.Scale(.88), cL)
	}

	// 반 스탐바: 바다 쪽 난간의 화살 기둥(기둥 위 지구와 남쪽을 가리키는 화살)
	m.Begin(3)
	m.Box(.62, 4.22, .05, .86, 4.46, .14, cD, cL)
	m.Rod(v3(.74, 4.34, .14), v3(.74, 4.34, .62), .04, .034, 6, cL)
	m.Sphere(.74, 4.34, .68, .065, 8, cL.Scale(.92))
	m.SetMat(MatMetal)
	m.Rod(v3(.6, 4.34, .68), v3(.9, 4.34, .68), .012, .012, 4, cGold)
	m.Cone(.9, 4.34, .68, .0, .0, 4, cGold)
}

// ---- 버마: 쉐지곤 파고다(바간 냥우, 11세기 말~12세기 초) ----

// pyatthatE60: 버마식 겹지붕 누각(파탓). 네모 기단과 기둥, 위로 줄어드는 다섯 겹 지붕과 금빛 첨탑.
func pyatthatE60(m *Mesh, cx, cy, z, r float64, wall, roof, gold RGB) {
	m.SetMat(MatPlaster)
	m.Box(cx-r, cy-r, z, cx+r, cy+r, z+r*.25, wall.Scale(.9), wall)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		m.Rod(v3(cx+p[0]*r*.8, cy+p[1]*r*.8, z+r*.25), v3(cx+p[0]*r*.8, cy+p[1]*r*.8, z+r*1.3), r*.09, r*.08, 5, wall)
	}
	m.Box(cx-r*.5, cy-r*.5, z+r*.25, cx+r*.5, cy+r*.5, z+r*1.3, wall, wall)
	zz := z + r*1.3
	for i := 0; i < 5; i++ {
		rr := r * (1.05 - float64(i)*.19)
		m.SetMat(MatTile)
		m.Hip(cx-rr, cy-rr, cx+rr, cy+rr, zz, r*.34, r*.14, 0, roof)
		m.SetMat(MatMetal)
		m.Box(cx-rr*.6, cy-rr*.6, zz+r*.16, cx+rr*.6, cy+rr*.6, zz+r*.4, gold.Scale(.85), gold)
		zz += r * .4
	}
	m.Cone(cx, cy, zz, r*1.1, r*.12, 5, gold)
}

// burmeseWonderE60: 금박을 입힌 탑 — 네모 3단(본생담 유약 판을 끼운 감실 줄, 모서리 작은 탑), 네 방향 계단,
// 팔각 단을 거쳐 가운데 띠를 두른 종 몸체, 고리 겹 첨탑, 연꽃·바나나 봉오리, 티(우산). 계단 아래 사자(친테), 둘레의 겹지붕 누각.
func burmeseWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	gold, goldD := hexc(0xe0b23c), hexc(0xb88a2c)
	white := hexc(0xece4d0)
	green := hexc(0x2f6a48)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, hexc(0xc4b48e), hexc(0xd8c9a2))
	m.Begin(1)
	m.SetMat(MatMetal)
	// 네모 3단
	tr := []float64{1.78, 1.5, 1.22}
	for i, r := range tr {
		z0 := .05 + float64(i)*.26
		symE60(m, cx, cy, 4, func(s *Mesh, k int) {
			var ar []archE60
			if k < 2 {
				n := 9 - i
				for j := 0; j < n; j++ {
					u := (float64(j)/float64(n-1)*2 - 1) * (r - .16)
					if math.Abs(u) < .3 {
						continue
					}
					ar = append(ar, archE60{u: u, z: z0 + .07, w: .11, h: .11, kind: arRectE60, d: .02, in: green})
				}
			}
			wallE60(s, v3(cx-r, cy+r, 0), v3(cx+r, cy+r, 0), z0, z0+.26, gold.Scale(.92), ar...)
			s.Box(cx-r-.02, cy+r-.02, z0, cx+r+.02, cy+r+.02, z0+.05, goldD, goldD)
			s.Box(cx-r, cy+r-.06, z0+.26, cx+r, cy+r, z0+.3, goldD, gold)
		})
		m.primBegin()
		m.Face(gold.Scale(1.02), v3(cx-r, cy-r, z0+.26), v3(cx+r, cy-r, z0+.26), v3(cx+r, cy+r, z0+.26), v3(cx-r, cy+r, z0+.26))
		m.primEnd()
		// 모서리 작은 탑
		for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			sz := .1 - float64(i)*.012
			bellStupaE60(m, cx+p[0]*(r-.13), cy+p[1]*(r-.13), z0+.26, sz, sz*3.6, 10, gold, gold)
		}
	}
	// 네 방향 계단과 난간벽, 계단 아래 사자
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		stairE60(s, cx-.2, cx+.2, cy+1.2, cy+2.12, .05, .83, 12, gold.Scale(.9))
		for _, sd := range []float64{-1, 1} {
			rampWallE60(s, cx+sd*.2, cx+sd*.27, cy+1.2, cy+2.16, .05, .95, .19, goldD)
			if k < 2 {
				s.SetMat(MatPlaster)
				x := cx + sd*.36
				s.Box(x-.07, cy+2.14, .05, x+.07, cy+2.36, .1, white.Scale(.85), white)
				s.Ellipsoid(v3(x, cy+2.18, .19), v3(x, cy+2.3, .22), .07, 6, white)
				s.Sphere(x, cy+2.31, .31, .06, 6, white)
				s.SetMat(MatMetal)
				s.Cone(x, cy+2.31, .35, .06, .035, 5, gold)
			}
		}
	})
	// 팔각 단 둘과 둥근 받침
	z := .83
	m.Begin(2)
	ngonE60(m, cx, cy, z, z+.13, 1.2, 1.17, 8, math.Pi/8, gold.Scale(.9), gold)
	ngonE60(m, cx, cy, z+.13, z+.24, 1.08, 1.05, 8, math.Pi/8, gold.Scale(.95), gold)
	for i := 0; i < 8; i++ {
		a := math.Pi/8 + float64(i)*math.Pi/4
		m.Lathe(cx+math.Cos(a)*1.11, cy+math.Sin(a)*1.11, z+.13, .14, [][2]float64{{0, .03}, {.4, .05}, {.7, .025}, {1, .04}}, 6, gold, true)
	}
	z += .24
	// 종 몸체(가운데 띠), 고리 겹 첨탑, 연꽃, 바나나 봉오리
	const H = 2.75
	m.Lathe(cx, cy, z, H, [][2]float64{{0, 1.0}, {.025, 1.0}, {.03, .95}, {.055, .95}, {.06, .9}, {.085, .9}, {.1, .85}, {.16, .8}, {.215, .76},
		{.22, .79}, {.245, .785}, {.25, .74}, {.31, .69}, {.36, .62}, {.4, .52}, {.43, .41}, {.455, .33}}, 28, gold, false)
	for i := 0; i < 7; i++ {
		t := float64(i) / 7
		r := .34 - .2*t
		zz := z + H*(.455+.19*t)
		m.Lathe(cx, cy, zz-.012, H*.19/7+.012, [][2]float64{{0, r * .9}, {.3, r * 1.08}, {.7, r * 1.04}, {1, r * .82}}, 20, gold.Scale(1-.05*float64(i%2)), false)
	}
	m.Lathe(cx, cy, z+H*.645, H*.2, [][2]float64{{0, .13}, {.1, .2}, {.2, .12}, {.28, .11}, {.38, .18}, {.5, .1}, {.6, .1}, {.72, .125}, {.85, .08}, {1, .03}}, 16, gold, false)
	// 종 가운데 띠 아래로 늘어진 꽃줄 장식
	m.SetMat(MatFlat)
	for i := 0; i < 20; i++ {
		a0, a1 := 2*math.Pi*float64(i)/20, 2*math.Pi*(float64(i)+1)/20
		am := (a0 + a1) / 2
		zb := z + H*.215
		m.Face(goldD, v3(cx+math.Cos(a0)*.765, cy+math.Sin(a0)*.765, zb), v3(cx+math.Cos(a1)*.765, cy+math.Sin(a1)*.765, zb),
			v3(cx+math.Cos(am)*.8, cy+math.Sin(am)*.8, zb-H*.05))
	}
	m.SetMat(MatMetal)
	// 티(우산): 고리 겹 원뿔과 풍향 깃, 꼭대기 구슬
	zt := z + H*.845
	for i := 0; i < 5; i++ {
		r := .11 - float64(i)*.018
		m.Lathe(cx, cy, zt+float64(i)*.05, .05, [][2]float64{{0, r}, {1, r * .6}}, 12, gold.Scale(1.06), true)
	}
	m.Rod(v3(cx, cy, zt+.25), v3(cx, cy, zt+.5), .012, .006, 4, gold)
	m.Sphere(cx, cy, zt+.5, .025, 6, white)
	m.Begin(3)
	m.SetMat(MatCloth)
	m.Face(pc, v3(cx, cy, zt+.34), v3(cx+.02, cy-.16, zt+.37), v3(cx, cy, zt+.42))
	// 둘레의 겹지붕 누각(타자웅) 둘
	m.Begin(2)
	pyatthatE60(m, 4.45, .62, .05, .27, white, hexc(0x7a3428), gold)
	pyatthatE60(m, .62, 4.45, .05, .27, white, hexc(0x7a3428), gold)
}

// ---- 푸루: 탁실라 다르마라지카 대탑(마우리아 때 처음 쌓고 쿠샨 때 키운 탑) ----

// puruWonderE60: 둥근 기단과 네 방향 계단, 벽기둥 띠를 두른 낮은 북, 돌을 입히고 회를 바른 반구 돔, 네모 하르미카와 겹우산.
// 탑돌이 길 바깥을 작은 봉헌탑과 감실 사당이 고리처럼 둘러싼다. 하르미카·우산은 간다라 탑 부조에 따른 복원(추정).
func puruWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	st, stD, stL := hexc(0xb9aa8c), hexc(0x94866a), hexc(0xd0c4a6)
	pl := hexc(0xe6dfcc)
	dk := hexc(0x3a3026)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .04, hexc(0x9a8c68), hexc(0xab9c74))
	m.SetMat(MatStone)
	m.Cylinder(cx, cy, .04, .02, 2.02, 32, stL.Scale(.95))

	// 둘레의 봉헌탑과 감실 사당(네 방향 길목은 비운다)
	m.Begin(1)
	const nr = 24
	for i := 0; i < nr; i++ {
		a := 2 * math.Pi * float64(i) / nr
		if i%6 == 0 {
			continue // 계단 앞 길목
		}
		x, y := cx+math.Cos(a)*2.08, cy+math.Sin(a)*2.08
		if i%2 == 0 {
			// 네모 기단 위 작은 탑
			m.SetMat(MatStone)
			m.Box(x-.15, y-.15, .04, x+.15, y+.15, .16, stD, st)
			m.Box(x-.12, y-.12, .16, x+.12, y+.12, .24, st, stL)
			m.SetMat(MatPlaster)
			m.Cylinder(x, y, .24, .07, .1, 10, pl.Scale(.94))
			m.Dome(x, y, .31, .1, .1, 10, pl)
			m.SetMat(MatStone)
			m.Box(x-.03, y-.03, .41, x+.03, y+.03, .45, st, st)
			m.Cylinder(x, y, .47, .012, .06, 8, stL)
		} else {
			// 안쪽으로 문을 낸 감실 사당
			m.SetMat(MatStone)
			s := NewMesh()
			s.cur.Layer = 1
			s.SetMat(MatStone)
			blockE60(s, -.17, .17, -.14, .14, .04, .36, st, stL, archE60{z: .1, w: .16, h: .22, kind: arOgeeE60, d: .1, in: dk, rim: stL})
			s.Face(st, v3(-.17, -.14, .04), v3(.17, -.14, .04), v3(.17, -.14, .36), v3(-.17, -.14, .36))
			s.Box(-.19, -.16, .36, .19, .16, .39, stD, stL)
			sn, cs := math.Sincos(a + math.Pi/2)
			s.Transform(func(p V3) V3 { return v3(x+p.X*cs-p.Y*sn, y+p.X*sn+p.Y*cs, p.Z) })
			m.Append(s)
			m.Begin(1)
		}
	}

	// 둥근 기단(메디)과 네 방향 계단
	m.Begin(1)
	m.SetMat(MatStone)
	m.Lathe(cx, cy, .04, .34, [][2]float64{{0, 1.62}, {.18, 1.62}, {.2, 1.57}, {.82, 1.57}, {.85, 1.61}, {1, 1.61}}, 32, st, true)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		stairE60(s, cx-.2, cx+.2, cy+1.5, cy+1.98, .04, .38, 6, stL)
		for _, sd := range []float64{-1, 1} {
			rampWallE60(s, cx+sd*.2, cx+sd*.26, cy+1.5, cy+2.0, .04, .42, .1, st)
		}
	})
	// 북: 받침 몰딩, 벽기둥과 감실이 번갈아 도는 띠, 처마
	m.Begin(2)
	m.Lathe(cx, cy, .38, .36, [][2]float64{{0, 1.36}, {.12, 1.36}, {.16, 1.31}, {.84, 1.31}, {.88, 1.36}, {1, 1.34}}, 32, st, true)
	m.SetMat(MatFlat)
	const np = 32
	for i := 0; i < np; i++ {
		a0 := 2 * math.Pi * float64(i) / np
		P := func(a, z float64) V3 { return v3(cx+math.Cos(a)*1.318, cy+math.Sin(a)*1.318, z) }
		w := 2 * math.Pi / np
		m.Face(stL, P(a0, .44), P(a0+w*.22, .44), P(a0+w*.22, .68), P(a0, .68))
		if i%2 == 0 {
			m.Face(dk.Mix(st, .3), P(a0+w*.42, .47), P(a0+w*.8, .47), P(a0+w*.8, .61), P(a0+w*.61, .66), P(a0+w*.42, .61))
		}
	}
	// 돔(안다)
	m.SetMat(MatPlaster)
	m.Dome(cx, cy, .74, 1.27, 1.14, 32, pl)
	// 하르미카(네모 난간 상자)와 거꾸로 층단 받침, 찰주와 돌 우산 셋
	m.Begin(3)
	m.SetMat(MatStone)
	z := 1.85
	m.Box(cx-.18, cy-.18, z, cx+.18, cy+.18, z+.17, st, stL)
	m.SetMat(MatFlat)
	for _, u := range []float64{-.11, 0, .11} {
		m.WinY(cy+.18, cx+u, z+.03, z+.14, .04, stD.Scale(.7), false)
		m.WinX(cx+.18, cy+u, z+.03, z+.14, .04, stD.Scale(.7), false)
	}
	m.SetMat(MatCut)
	for i := 0; i < 3; i++ {
		r := .16 + float64(i)*.045
		m.Box(cx-r, cy-r, z+.17+float64(i)*.03, cx+r, cy+r, z+.2+float64(i)*.03, stD, stL)
	}
	z += .26
	m.Rod(v3(cx, cy, z), v3(cx, cy, z+.6), .03, .018, 6, st)
	m.SetMat(MatFlat)
	for i, r := range []float64{.38, .29, .2} {
		zz := z + .12 + float64(i)*.15
		m.Lathe(cx, cy, zz, .06, [][2]float64{{0, r * .92}, {.25, r}, {.5, r * .8}, {1, r * .12}}, 18, stL.Scale(1.02), false)
		m.Cylinder(cx, cy, zz-.004, .004, r*.92, 18, stD)
	}
	m.SetMat(MatMetal)
	m.Cone(cx, cy, z+.6, .1, .03, 6, cGold)
	// 경내의 조금 큰 봉헌탑 둘(높은 네모 기단, 쿠샨식)
	m.Begin(2)
	for _, p := range [][2]float64{{4.42, .58}, {.58, 4.42}} {
		m.SetMat(MatStone)
		m.Box(p[0]-.3, p[1]-.3, .04, p[0]+.3, p[1]+.3, .2, stD, st)
		m.Box(p[0]-.24, p[1]-.24, .2, p[0]+.24, p[1]+.24, .36, st, stL)
		m.Cylinder(p[0], p[1], .36, .16, .2, 14, st)
		m.SetMat(MatPlaster)
		m.Dome(p[0], p[1], .52, .2, .2, 14, pl)
		m.SetMat(MatStone)
		m.Box(p[0]-.05, p[1]-.05, .71, p[0]+.05, p[1]+.05, .78, st, stL)
		m.Rod(v3(p[0], p[1], .78), v3(p[0], p[1], .98), .012, .01, 4, st)
		m.Lathe(p[0], p[1], .84, .025, [][2]float64{{0, .1}, {1, .02}}, 10, stL, false)
		m.Lathe(p[0], p[1], .91, .02, [][2]float64{{0, .07}, {1, .015}}, 10, stL, false)
	}
	m.Begin(3)
	m.SetMat(MatFlat)
	m.Flag(cx+.5, cy+1.86, .38, .55, pc)
}

// ---- 크메르: 앙코르 와트 중앙 성소(12세기 전반) ----

// vaultE60: a→b를 따라 놓인 뾰족한 궁륭 지붕(반폭 hw, 높이 h)과 용마루 장식 띠. 양 끝은 막는다.
func vaultE60(m *Mesh, a, b V3, hw, h float64, c RGB) {
	defer m.primBegin().primEnd()
	dx, dy := b.X-a.X, b.Y-a.Y
	L := math.Hypot(dx, dy)
	nx, ny := -dy/L, dx/L
	pr := [][2]float64{{-1, 0}, {-.88, .42}, {-.52, .8}, {0, 1}, {.52, .8}, {.88, .42}, {1, 0}}
	P := func(q V3, k int) V3 { return v3(q.X+nx*pr[k][0]*hw, q.Y+ny*pr[k][0]*hw, q.Z+pr[k][1]*h) }
	var ea, eb []V3
	for k := range pr {
		ea, eb = append(ea, P(a, k)), append(eb, P(b, k))
		if k > 0 {
			m.Face(c.Scale(1-.07*float64(k%2)), P(a, k-1), P(b, k-1), P(b, k), P(a, k))
		}
	}
	m.Face(c.Scale(.85), ea...)
	m.Face(c.Scale(.85), eb...)
	t := v3(0, 0, h)
	u := v3(nx*.012, ny*.012, 0)
	m.Face(c.Scale(.7), a.Add(t).Add(u), b.Add(t).Add(u), b.Add(t).Add(u).Add(v3(0, 0, .035)), a.Add(t).Add(u).Add(v3(0, 0, .035)))
	m.Face(c.Scale(.7), a.Add(t).Sub(u), b.Add(t).Sub(u), b.Add(t).Sub(u).Add(v3(0, 0, .035)), a.Add(t).Sub(u).Add(v3(0, 0, .035)))
}

// prasatE60: 크메르 연꽃 봉오리 탑(프라삿). 모서리를 접은 몸체, 네 면의 문과 불꽃 꼴 박공, 위로 줄어드는 층마다
// 모서리 장식(안테픽스)이 서서 솔방울 같은 윤곽을 만든다. 꼭대기는 연꽃 관.
func prasatE60(m *Mesh, cx, cy, z0, r, h float64, c, cD, cL RGB, fine bool, tiers []float64) {
	plan := [][2]float64{{1, .5}, {.82, .82}}
	hb := h * .26
	plusE60(m, cx, cy, z0, z0+hb, r, r, 0, plan, c, c)
	plusE60(m, cx, cy, z0, z0+hb*.16, r, r, r*.07, plan, cD, cL)
	plusE60(m, cx, cy, z0+hb, z0+hb+h*.03, r, r, r*.09, plan, cD, cL)
	if fine {
		symE60(m, cx, cy, 4, func(s *Mesh, k int) {
			s.SetMat(MatFlat)
			y := cy + r + .004
			s.Face(hexc(0x2a241c), v3(cx-r*.2, y, z0+hb*.16), v3(cx+r*.2, y, z0+hb*.16), v3(cx+r*.2, y, z0+hb*.7), v3(cx-r*.2, y, z0+hb*.7))
			// 박공: 불꽃 꼴(오지) 윤곽
			pts := archPtsE60(r*.86, hb*.5, arOgeeE60)
			f := make([]V3, 0, len(pts))
			for _, q := range pts[1 : len(pts)-1] {
				f = append(f, v3(cx+q[0], y+.004, z0+hb*.7+q[1]))
			}
			s.Face(cL, f...)
		})
	}
	z := z0 + hb + h*.03
	sc := []float64{.97, .9, .8, .67, .52, .36}
	n := 5
	if !fine {
		n = 4
		sc = []float64{.97, .86, .7, .52, .34}
	}
	if tiers != nil {
		sc, n = tiers, len(tiers)-1
	}
	th := h * .6 / float64(n)
	for i := 0; i < n; i++ {
		s0 := sc[i] * r
		plusE60(m, cx, cy, z, z+th*.8, s0, s0*.95, 0, plan, c.Scale(1-.05*float64(i%2)), c)
		plusE60(m, cx, cy, z+th*.8, z+th, s0*.95, s0*.95, r*.05, plan, cD, cL)
		// 층 처마 위 모서리 장식
		as := r * .095 * sc[i]
		if tiers != nil {
			as *= .7 // 아유타야식: 장식이 잘고 윤곽이 매끈하다
		}
		s1 := sc[i+1] * r
		for _, q := range [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {.84, .84}, {-.84, .84}, {.84, -.84}, {-.84, -.84}} {
			x, y := cx+q[0]*(s1+as*.4), cy+q[1]*(s1+as*.4)
			m.Pyramid(x-as, y-as, x+as, y+as, z+th, th*.5, cL.Scale(.96))
		}
		z += th
	}
	rt := sc[n] * r
	lobedE60(m, cx, cy, z, h*.11, [][2]float64{{0, rt * .95}, {.2, rt * 1.12}, {.45, rt * .95}, {.72, rt * .58}, {1, rt * .12}}, 12, .12, c)
	m.Rod(v3(cx, cy, z+h*.105), v3(cx, cy, z+h*.16), r*.06, r*.015, 4, cD)
}

// khmerWonderE60: 앙코르 와트의 맨 위 단(바칸) — 가파른 3단 기단과 변마다 세 줄 계단, 꼭대기 회랑이 네 모서리 탑을 잇고
// 십자 회랑이 한가운데 큰 탑으로 모이는 다섯 탑(퀸컹스). 아래에는 둘째 단 회랑과 모서리 탑, 변 가운데 문루.
func khmerWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	c, cD, cL := hexc(0x9c917a), hexc(0x746a54), hexc(0xb6ab90)
	dk := hexc(0x2a241c)
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, cD.Scale(.95), c.Scale(.92))
	// 창: 어두운 틈에 돌 난간동자(선반 깎은 살)
	win := func(s *Mesh, x, y, z0, z1, w float64) {
		s.Face(dk, v3(x-w/2, y, z0), v3(x+w/2, y, z0), v3(x+w/2, y, z1), v3(x-w/2, y, z1))
		for _, u := range []float64{-.25, .25} {
			s.Face(cL, v3(x+u*w-.008, y+.003, z0), v3(x+u*w+.008, y+.003, z0), v3(x+u*w+.008, y+.003, z1), v3(x+u*w-.008, y+.003, z1))
		}
	}
	// 둘째 단 회랑(바깥 고리)
	const Ro, Ri = 2.2, 1.9
	m.Begin(1)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		s.Box(cx-Ro-.04, cy+Ri-.04, .05, cx+Ro+.04, cy+Ro+.04, .2, cD, c)
		s.Box(cx-Ro, cy+Ri, .2, cx+Ro, cy+Ro, .44, c, c)
		vaultE60(s, v3(cx-Ro+.15, cy+(Ro+Ri)/2, .44), v3(cx+Ro-.15, cy+(Ro+Ri)/2, .44), .17, .15, cD.Scale(1.08))
		s.SetMat(MatFlat)
		for i := -6; i <= 6; i++ {
			x := cx + float64(i)*.29
			if i == 0 || i == -1 || i == 1 {
				continue
			}
			win(s, x, cy+Ro+.004, .27, .39, .12)
			win(s, x, cy+Ri-.004, .27, .39, .12)
		}
		s.SetMat(MatCut)
		// 변 가운데 문루(고푸라): 박공 지붕과 문, 계단
		s.Box(cx-.3, cy+Ri-.1, .05, cx+.3, cy+Ro+.1, .6, c, c)
		s.GableY(cx-.3, cy+Ri-.1, cx+.3, cy+Ro+.1, .6, .24, .02, cD.Scale(1.08), cL)
		s.Box(cx-.5, cy+Ri-.02, .2, cx+.5, cy+Ro+.02, .52, c, c)
		vaultE60(s, v3(cx-.5, cy+(Ro+Ri)/2, .52), v3(cx+.5, cy+(Ro+Ri)/2, .52), .17, .13, cD.Scale(1.08))
		s.SetMat(MatFlat)
		s.Face(dk, v3(cx-.11, cy+Ro+.104, .2), v3(cx+.11, cy+Ro+.104, .2), v3(cx+.11, cy+Ro+.104, .5), v3(cx-.11, cy+Ro+.104, .5))
		s.SetMat(MatCut)
		stairE60(s, cx-.17, cx+.17, cy+Ro+.1, cy+Ro+.22, .05, .2, 3, cL)
	})
	m.Begin(2)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		prasatE60(m, cx+p[0]*(Ro-.15), cy+p[1]*(Ro-.15), .2, .25, 1.0, c, cD, cL, false, nil)
	}

	// 바칸: 가파른 3단 기단
	m.Begin(1)
	for i := 0; i < 3; i++ {
		r := 1.56 - float64(i)*.085
		z := .05 + float64(i)*.3
		m.Box(cx-r, cy-r, z, cx+r, cy+r, z+.3, c.Scale(1-.04*float64(i%2)), c)
		m.Box(cx-r-.025, cy-r-.025, z, cx+r+.025, cy+r+.025, z+.05, cD, cL)
		m.Box(cx-r-.02, cy-r-.02, z+.24, cx+r+.02, cy+r+.02, z+.3, cD, cL)
	}
	const zb, Rt = .95, 1.39
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		// 변마다 계단 셋(가운데 + 모서리 탑 앞)
		for _, u := range []float64{-1.17, 0, 1.17} {
			w := .11
			if u == 0 {
				w = .17
			}
			stairE60(s, cx+u-w, cx+u+w, cy+Rt, cy+1.84, .05, zb, 10, cL)
			for _, sd := range []float64{-1, 1} {
				rampWallE60(s, cx+u+sd*w, cx+u+sd*(w+.045), cy+Rt, cy+1.86, .05, zb+.05, .1, c)
			}
		}
		// 꼭대기 회랑: 창이 난 벽과 궁륭 지붕
		s.Box(cx-Rt+.03, cy+1.12, zb, cx+Rt-.03, cy+Rt-.03, zb+.25, c, c)
		vaultE60(s, v3(cx-Rt+.2, cy+1.24, zb+.25), v3(cx+Rt-.2, cy+1.24, zb+.25), .14, .13, cD.Scale(1.08))
		s.SetMat(MatFlat)
		for i := -4; i <= 4; i++ {
			if i == 0 {
				continue
			}
			win(s, cx+float64(i)*.2, cy+Rt-.026, zb+.07, zb+.2, .1)
		}
		s.SetMat(MatCut)
		// 변 가운데 문간과 박공, 가운데 탑으로 이어지는 십자 회랑
		s.Box(cx-.2, cy+1.05, zb, cx+.2, cy+Rt+.02, zb+.36, c, c)
		s.GableY(cx-.2, cy+1.05, cx+.2, cy+Rt+.02, zb+.36, .2, .02, cD.Scale(1.08), cL)
		s.SetMat(MatFlat)
		s.Face(dk, v3(cx-.08, cy+Rt+.024, zb), v3(cx+.08, cy+Rt+.024, zb), v3(cx+.08, cy+Rt+.024, zb+.28), v3(cx-.08, cy+Rt+.024, zb+.28))
		s.SetMat(MatCut)
		s.Box(cx-.13, cy+.4, zb, cx+.13, cy+1.1, zb+.3, c, c)
		vaultE60(s, v3(cx, cy+.4, zb+.3), v3(cx, cy+1.1, zb+.3), .13, .13, cD.Scale(1.08))
		for _, y := range []float64{.62, .8, .98} {
			s.SetMat(MatFlat)
			s.Face(dk, v3(cx+.134, cy+y-.04, zb+.08), v3(cx+.134, cy+y+.04, zb+.08), v3(cx+.134, cy+y+.04, zb+.22), v3(cx+.134, cy+y-.04, zb+.22))
			s.SetMat(MatCut)
		}
	})
	// 다섯 탑
	m.Begin(2)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		prasatE60(m, cx+p[0]*1.2, cy+p[1]*1.2, zb, .27, 1.62, c, cD, cL, true, nil)
	}
	m.Box(cx-.62, cy-.62, zb, cx+.62, cy+.62, zb+.14, cD, c)
	m.Begin(3)
	prasatE60(m, cx, cy, zb+.14, .5, 3.0, c, cD, cL, true, nil)
	m.SetMat(MatFlat)
	m.Flag(4.62, 4.62, .2, .7, pc)
}

// ---- 말레이: 칼라산 사원(자와 중부, 778년 비문) ----

// malayWonderE60: 안산암으로 쌓은 십자형(스무 모서리) 불교 사원. 네모 기단, 높은 몰딩 받침, 네 팔 끝의 문 위에 큰 칼라 머리,
// 벽감과 처마 장식, 지붕은 몸체를 닮은 1단과 팔각 2·3단에 작은 탑(다고바)이 줄지어 돌고 꼭대기에 큰 탑(무너진 윗부분은 추정).
func malayWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.5
	c, cD, cL := hexc(0x8f8c84), hexc(0x6a6760), hexc(0xaaa79d)
	vl := hexc(0xcbc4ae) // 바즈라레파(흰 회반죽)가 남은 곳
	dk := hexc(0x26221e)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .04, hexc(0x7f8a52), hexc(0x8e9a5c))
	m.SetMat(MatStone)
	m.Box(.5, .5, .04, 4.5, 4.5, .1, cD, c.Scale(.95))
	// 기단(바투르)과 동쪽 계단
	m.Begin(1)
	m.Box(cx-1.8, cy-1.8, .1, cx+1.8, cy+1.8, .34, c, cL.Scale(.96))
	m.Box(cx-1.84, cy-1.84, .1, cx+1.84, cy+1.84, .16, cD, cL)
	m.Box(cx-1.83, cy-1.83, .29, cx+1.83, cy+1.83, .34, cD, cL.Scale(.96))
	stairE60(m, cx-.26, cx+.26, cy+1.8, cy+2.1, .04, .34, 5, cL)
	for _, sd := range []float64{-1, 1} {
		rampWallE60(m, cx+sd*.26, cx+sd*.33, cy+1.8, cy+2.14, .04, .42, .12, c)
	}
	plan := [][2]float64{{1.14, .5}, {.86, .86}}
	// 받침 몰딩(층층이 줄어든다)과 몸체, 처마
	for i, b := range [][3]float64{{.34, .44, .1}, {.44, .52, .06}, {.52, .58, .09}, {.58, .66, .03}} {
		plusE60(m, cx, cy, b[0], b[1], 1, 1, b[2], plan, ternRGB(i%2 == 0, c, cD), cL)
	}
	plusE60(m, cx, cy, .66, 1.52, 1, 1, 0, plan, c, c)
	plusE60(m, cx, cy, 1.52, 1.58, 1, 1, .05, plan, cD, cL)
	plusE60(m, cx, cy, 1.58, 1.66, 1, 1, .1, plan, c, cL)
	m.Begin(2)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		// 팔 끝: 문(깊게 들어간 문간)과 그 위 큰 칼라 머리, 양옆 마카라
		yf := cy + 1.28
		blockE60(s, cx-.38, cx+.38, cy+1.13, yf, .66, 1.5, c, cL,
			archE60{z: .66, w: .3, h: .46, kind: arRectE60, d: .13, in: dk, rim: cL})
		s.Box(cx-.42, cy+1.13, .58, cx+.42, yf+.04, .66, cD, cL)
		s.Box(cx-.41, cy+1.13, 1.5, cx+.41, yf+.03, 1.56, cD, cL)
		s.SetMat(MatFlat)
		ky := yf + .006
		kc := cL.Mix(vl, .45)
		// 칼라 머리: 문 위를 덮는 큰 얼굴(부릅뜬 눈, 벌린 입), 문설주를 따라 내려오는 띠 끝의 마카라
		s.Face(kc, v3(cx-.24, ky, 1.14), v3(cx+.24, ky, 1.14), v3(cx+.28, ky, 1.24), v3(cx+.2, ky, 1.38), v3(cx, ky, 1.47), v3(cx-.2, ky, 1.38), v3(cx-.28, ky, 1.24))
		for _, sd := range []float64{-1, 1} {
			s.Face(dk, v3(cx+sd*.07, ky+.004, 1.28), v3(cx+sd*.15, ky+.004, 1.29), v3(cx+sd*.14, ky+.004, 1.34), v3(cx+sd*.07, ky+.004, 1.33))
			s.Face(kc, v3(cx+sd*.16, ky, .7), v3(cx+sd*.21, ky, .7), v3(cx+sd*.21, ky, 1.14), v3(cx+sd*.16, ky, 1.14))
			s.Face(kc, v3(cx+sd*.16, ky, .66), v3(cx+sd*.3, ky, .66), v3(cx+sd*.27, ky, .76), v3(cx+sd*.16, ky, .8))
		}
		s.Face(dk, v3(cx-.11, ky+.004, 1.15), v3(cx+.11, ky+.004, 1.15), v3(cx+.08, ky+.004, 1.21), v3(cx-.08, ky+.004, 1.21))
		s.SetMat(MatStone)
		// 몸체 모서리 쪽 벽: 칼라-마카라 틀을 두른 높은 벽감
		for _, sd := range []float64{-1, 1} {
			x := cx + sd*.68
			wallE60(s, v3(x-.18, cy+.861, 0), v3(x+.18, cy+.861, 0), .7, 1.5, c,
				archE60{z: .78, w: .16, h: .5, kind: arOgeeE60, d: .04, in: cD.Scale(.75), rim: vl, frame: cL, ft: .025})
		}
		// 처마 위 장식(안테픽스) 줄
		for i := -3; i <= 3; i++ {
			x := cx + float64(i)*.17
			s.Pyramid(x-.04, cy+1.15, x+.04, cy+1.23, 1.66, .09, cL)
		}
	})
	// 지붕 1단: 몸체 평면을 따르는 네모 단, 감실과 둘레의 작은 탑
	tiny := func(x, y, z, r float64) {
		m.Lathe(x, y, z, r*3.4, [][2]float64{{0, r}, {.12, r}, {.16, r * .8}, {.45, r * .7}, {.6, r * .3}, {1, 0}}, 6, cL, false)
	}
	m.Begin(2)
	p1 := [][2]float64{{1.02, .42}, {.74, .74}}
	plusE60(m, cx, cy, 1.66, 2.06, 1, 1, 0, p1, c.Scale(.97), c)
	plusE60(m, cx, cy, 2.06, 2.12, 1, 1, .05, p1, cD, cL)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		s.SetMat(MatFlat)
		for _, u := range []float64{-.22, 0, .22} {
			f := archPtsE60(.12, .24, arOgeeE60)
			pts := make([]V3, len(f))
			for i, q := range f {
				pts[i] = v3(cx+u+q[0], cy+1.026, 1.74+q[1])
			}
			s.Face(ternRGB(u == 0, dk, vl.Scale(.9)), pts...)
		}
	})
	for k := 0; k < 4; k++ {
		sn, cs := math.Sincos(float64(k) * math.Pi / 2)
		for _, q := range [][2]float64{{-.36, 1.06}, {0, 1.06}, {.36, 1.06}, {.6, .82}, {.82, .6}} {
			tiny(cx+q[0]*cs-q[1]*sn, cy+q[0]*sn+q[1]*cs, 1.66, .055)
		}
	}
	// 지붕 2·3단: 팔각 단과 감실, 작은 탑 고리
	oct := func(z0, z1, r float64, nst int, rs float64) {
		ngonE60(m, cx, cy, z0, z1, r, r*.97, 8, math.Pi/8, c.Scale(.97), c)
		ngonE60(m, cx, cy, z1, z1+.05, r*1.06, r*1.06, 8, math.Pi/8, cD, cL)
		m.SetMat(MatFlat)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			sn, cs := math.Sincos(a)
			d := r*math.Cos(math.Pi/8) + .006
			f := archPtsE60(r*.3, (z1-z0)*.7, arOgeeE60)
			pts := make([]V3, len(f))
			for j, q := range f {
				pts[j] = v3(cx+cs*d-sn*q[0], cy+sn*d+cs*q[0], z0+(z1-z0)*.12+q[1])
			}
			m.Face(ternRGB(i%2 == 0, dk, vl.Scale(.9)), pts...)
		}
		m.SetMat(MatStone)
		for i := 0; i < nst; i++ {
			a := 2 * math.Pi * (float64(i) + .5) / float64(nst)
			tiny(cx+math.Cos(a)*rs, cy+math.Sin(a)*rs, z0, .05)
		}
	}
	oct(2.12, 2.52, .7, 16, .86)
	oct(2.57, 2.9, .5, 8, .62)
	// 꼭대기 큰 탑: 연꽃 받침, 종, 하르미카, 상륜
	m.Begin(3)
	m.Lathe(cx, cy, 2.95, .95, [][2]float64{{0, .42}, {.06, .44}, {.1, .36}, {.14, .38}, {.3, .37}, {.44, .31}, {.54, .2}, {.56, .12}, {.62, .12}, {.63, .07}, {.86, .035}, {1, 0}}, 16, cL.Scale(.98), false)
	m.SetMat(MatFlat)
	m.Flag(cx+1.6, cy+1.6, .34, .7, pc)
}

// ---- 베트남: 붓탑 사원(박닌, 17세기)과 바오응이엠 석탑 ----

// vietRoofE60: 북베트남 절집 지붕 — 낮고 넓은 팔작에 모서리(다우다오)가 크게 들린다. 적갈색 납작 기와.
func vietRoofE60(o float64, form int) *eaRoofP {
	return &eaRoofP{form: form, o: o, pitch: .82, lift: o * .7, liftL: .5, liftP: 2.4, flare: o * .35, tip: o * .5, sag: .4, gableV: .5,
		roof: hexc(0x6c3a2a), eave: hexc(0x4e281c), gable: hexc(0xddd6c2), ridge: hexc(0xcfc8b4), ridgeT: hexc(0xddd6c2), ridgeH: .035, hips: true}
}

// vietHallE60: 돌 기단 위 나무 기둥·판벽의 불전 한 채. 앞면(+y 또는 +x)에 문살 칸을 그린다.
func vietHallE60(m *Mesh, x0, y0, x1, y1, z, h, o float64, form int) float64 {
	wood, base := hexc(0x5e3b26), hexc(0xa9a596)
	m.SetMat(MatCut)
	m.Box(x0-.06, y0-.06, z, x1+.06, y1+.06, z+.07, base.Scale(.85), base)
	m.SetMat(MatPlank)
	m.Box(x0, y0, z+.07, x1, y1, z+.07+h, wood, wood)
	m.SetMat(MatFlat)
	n := int((x1 - x0) / .2)
	for i := 0; i < n; i++ {
		x := x0 + (x1-x0)*(float64(i)+.5)/float64(n)
		m.WinY(y1, x, z+.1, z+.07+h*.82, (x1-x0)/float64(n)*.62, hexc(0x2a1c14), false)
	}
	n = int((y1 - y0) / .2)
	for i := 0; i < n; i++ {
		y := y0 + (y1-y0)*(float64(i)+.5)/float64(n)
		m.WinX(x1, y, z+.1, z+.07+h*.82, (y1-y0)/float64(n)*.62, hexc(0x2a1c14), false)
	}
	return eaRoof(m, vietRoofE60(o, form), x0, y0, x1, y1, z+.07+h)
}

// stoneTowerE60: 붓탑의 돌탑. 난간 두른 기단, 층마다 좁은 처마가 도는 n각 탑신, 붓끝 꼴 꼭대기.
func stoneTowerE60(m *Mesh, cx, cy, z, r, h float64, sides, floors int, st RGB) {
	rot := math.Pi / float64(sides)
	stD, stL := st.Scale(.78), st.Scale(1.08)
	m.SetMat(MatCut)
	// 기단과 돌난간
	ngonE60(m, cx, cy, z, z+h*.05, r*2.1, r*2.1, sides, rot, stD, st)
	for i := 0; i < sides; i++ {
		a0, a1 := rot+2*math.Pi*float64(i)/float64(sides), rot+2*math.Pi*float64(i+1)/float64(sides)
		p, q := v3(cx+math.Cos(a0)*r*2, cy+math.Sin(a0)*r*2, z+h*.05), v3(cx+math.Cos(a1)*r*2, cy+math.Sin(a1)*r*2, z+h*.05)
		m.Rod(p, p.Add(v3(0, 0, h*.075)), r*.09, r*.09, 4, stL)
		m.Face(st, p, q, q.Add(v3(0, 0, h*.055)), p.Add(v3(0, 0, h*.055)))
	}
	zz := z + h*.05
	ngonE60(m, cx, cy, zz, zz+h*.04, r*1.3, r*1.2, sides, rot, stD, stL)
	zz += h * .04
	for f := 0; f < floors; f++ {
		t := float64(f) / float64(floors)
		rr := r * (1 - .42*t)
		fh := h * .62 / float64(floors) * (1.5 - t)
		if f == 0 {
			rr = r * 1.06
		}
		ngonE60(m, cx, cy, zz, zz+fh*.8, rr, rr*.96, sides, rot, st.Scale(1-.04*float64(f%2)), st)
		// 층마다 문·감실(앞을 보는 면)
		m.SetMat(MatFlat)
		for i := 0; i < sides; i++ {
			a := 2 * math.Pi * float64(i) / float64(sides)
			if sides == 8 && i%2 == 1 && f > 0 {
				continue
			}
			sn, cs := math.Sincos(a)
			d := rr*math.Cos(rot) + .004
			w := rr * .3
			m.Face(hexc(0x2e2a24), v3(cx+cs*d-sn*w, cy+sn*d+cs*w, zz+fh*.12), v3(cx+cs*d+sn*w, cy+sn*d-cs*w, zz+fh*.12),
				v3(cx+cs*d+sn*w, cy+sn*d-cs*w, zz+fh*.55), v3(cx+cs*d, cy+sn*d, zz+fh*.68), v3(cx+cs*d-sn*w, cy+sn*d+cs*w, zz+fh*.55))
		}
		m.SetMat(MatCut)
		// 좁은 처마
		ngonE60(m, cx, cy, zz+fh*.8, zz+fh*.86, rr*.98, rr*1.42, sides, rot, stD, stL)
		ngonE60(m, cx, cy, zz+fh*.86, zz+fh, rr*1.42, rr*.9, sides, rot, st, st)
		zz += fh
	}
	// 붓끝: 연꽃 받침, 호리병, 뾰족한 끝
	rt := r * .6
	m.Lathe(cx, cy, zz, h*.23, [][2]float64{{0, rt * .7}, {.08, rt}, {.16, rt * .6}, {.3, rt * .95}, {.45, rt * .85}, {.6, rt * .45}, {.7, rt * .5}, {1, 0}}, 10, stL, false)
}

// vietnameseWonderE60: 남북 축을 따라 삼문 — 종루(2층) — 앞채·향당·윗채(工 자) — 돌다리 — 3층 지붕의 틱티엔암 — 뒤채가 늘어서고
// 양쪽에 긴 회랑이 감싼다(내공외국 배치). 동쪽 밖에 팔각 5층 바오응이엠 석탑(붓끝 꼴 꼭대기), 뒤쪽에 네모 똔득 석탑.
func vietnameseWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const ax = 2.15 // 중심축 x
	base := hexc(0xa9a596)
	stone := hexc(0xb7b6a4)
	wood := hexc(0x5e3b26)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.08, .08, 0, 4.92, 4.92, .04, hexc(0x86905a), hexc(0x97a064))
	m.SetMat(MatBrick)
	m.Box(.55, .2, .04, 3.8, 4.85, .06, hexc(0x9a6a4e), hexc(0xb07c5c))
	m.SetMat(MatFlat)
	// 연못과 돌다리
	m.Face(hexc(0x4f7f86), v3(ax-.55, 1.58, .065), v3(ax+.55, 1.58, .065), v3(ax+.55, 1.98, .065), v3(ax-.55, 1.98, .065))

	m.Begin(1)
	// 양쪽 긴 회랑
	for _, x := range []float64{.62, 3.42} {
		m.SetMat(MatCut)
		m.Box(x-.03, .5, .06, x+.33, 4.1, .12, base.Scale(.85), base)
		m.SetMat(MatPlank)
		for y := .58; y < 4.1; y += .32 {
			m.Rod(v3(x+.02, y, .12), v3(x+.02, y, .36), .018, .018, 4, wood)
			m.Rod(v3(x+.28, y, .12), v3(x+.28, y, .36), .018, .018, 4, wood)
		}
		m.SetMat(MatPlaster)
		m.Box(x+.12, .52, .12, x+.18, 4.08, .36, hexc(0xddd6c2), hexc(0xddd6c2))
		eaRoof(m, vietRoofE60(.08, eaGable), x, .5, x+.3, 4.1, .36)
	}
	// 뒤채
	vietHallE60(m, 1.05, .32, 3.25, .72, .06, .28, .1, eaHipGable)
	// 틱티엔암: 3층 지붕 누각
	m.Begin(2)
	z := .06
	for i, r := range []float64{.42, .32, .22} {
		m.SetMat(MatCut)
		if i == 0 {
			m.Box(ax-r-.08, 1.15-r-.08, z, ax+r+.08, 1.15+r+.08, z+.08, base.Scale(.85), base)
			z += .08
		}
		m.SetMat(MatPlank)
		m.Box(ax-r, 1.15-r, z, ax+r, 1.15+r, z+.26, wood, wood)
		m.SetMat(MatFlat)
		for _, u := range []float64{-.5, 0, .5} {
			m.WinY(1.15+r, ax+u*r, z+.04, z+.2, r*.3, hexc(0x2a1c14), false)
			m.WinX(ax+r, 1.15+u*r, z+.04, z+.2, r*.3, hexc(0x2a1c14), false)
		}
		z += .26
		f := eaHip
		if i == 2 {
			f = eaHipGable
		}
		hh := eaRoof(m, vietRoofE60(.13-float64(i)*.015, f), ax-r, 1.15-r, ax+r, 1.15+r, z)
		if i < 2 {
			z += hh * .5
		}
	}
	// 돌다리: 세 칸 홍예 위로 살짝 솟은 길과 돌난간
	m.Begin(1)
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		y := 1.58 + float64(i)*.08
		zt := .1 + .06*math.Sin(math.Pi*(float64(i)+.5)/5)
		m.Box(ax-.14, y, .06, ax+.14, y+.08, zt, stone.Scale(.85), stone)
		for _, sd := range []float64{-1, 1} {
			m.Box(ax+sd*.14-.015, y, zt, ax+sd*.14+.015, y+.08, zt+.07, stone, stone.Scale(1.06))
		}
	}
	// 윗채(트엉디엔): 돌난간 두른 기단 위, 향당으로 앞채와 이어진다
	m.Begin(2)
	m.Box(ax-.9, 1.98, .06, ax+.9, 2.62, .16, stone.Scale(.85), stone)
	for _, sd := range []float64{-1, 1} {
		m.Box(ax+sd*.9-.02, 1.98, .16, ax+sd*.9+.02, 2.62, .25, stone, stone.Scale(1.06))
	}
	m.Box(ax-.9, 1.98, .16, ax+.9, 2.02, .25, stone, stone.Scale(1.06))
	vietHallE60(m, ax-.72, 2.08, ax+.72, 2.56, .16, .3, .12, eaHipGable)
	vietHallE60(m, ax-.26, 2.56, ax+.26, 3.02, .06, .32, .07, eaGable)
	// 앞채(띠엔드엉): 가장 넓은 채
	vietHallE60(m, ax-1.05, 3.02, ax+1.05, 3.5, .06, .32, .13, eaHipGable)
	// 종루: 2층 누각(위층은 기둥만 선 종각)
	z = .06
	m.SetMat(MatCut)
	m.Box(ax-.36, 3.72, z, ax+.36, 4.28, z+.07, base.Scale(.85), base)
	m.SetMat(MatPlank)
	m.Box(ax-.3, 3.78, z+.07, ax+.3, 4.22, z+.4, wood, wood)
	m.SetMat(MatFlat)
	m.WinY(4.22, ax, z+.09, z+.34, .2, hexc(0x2a1c14), false)
	m.WinX(ax+.3, 4.0, z+.09, z+.34, .16, hexc(0x2a1c14), false)
	hh := eaRoof(m, vietRoofE60(.12, eaHip), ax-.3, 3.78, ax+.3, 4.22, z+.4)
	z += .4 + hh*.45
	m.SetMat(MatPlank)
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		m.Rod(v3(ax+p[0]*.2, 4.0+p[1]*.15, z), v3(ax+p[0]*.2, 4.0+p[1]*.15, z+.3), .02, .02, 4, wood)
	}
	m.SetMat(MatMetal)
	m.Lathe(ax, 4.0, z+.06, .18, [][2]float64{{0, .08}, {.6, .07}, {.9, .04}, {1, 0}}, 8, hexc(0x6a5a3a), false)
	eaRoof(m, vietRoofE60(.12, eaHipGable), ax-.22, 3.83, ax+.22, 4.17, z+.3)
	// 삼문: 세 칸 문
	m.SetMat(MatPlaster)
	m.Box(ax-.5, 4.5, .06, ax+.5, 4.7, .36, hexc(0xddd6c2), hexc(0xddd6c2))
	m.SetMat(MatFlat)
	for _, u := range []float64{-.32, 0, .32} {
		m.WinY(4.7, ax+u, .06, ternF(u == 0, .32, .27), ternF(u == 0, .2, .15), hexc(0x2a1c14), true)
	}
	eaRoof(m, vietRoofE60(.1, eaHipGable), ax-.5, 4.5, ax+.5, 4.7, .36)

	// 바오응이엠 탑(팔각 5층, 붓끝)과 똔득 탑(네모)
	m.Begin(3)
	stoneTowerE60(m, 4.25, 3.05, .04, .25, 2.3, 8, 5, stone)
	stoneTowerE60(m, 4.3, 1.1, .04, .2, 1.35, 4, 3, stone.Scale(.95))
	m.SetMat(MatFlat)
	m.Flag(ax+.75, 4.75, .06, .75, pc)
}

// ---- 시암: 왓 마하탓(아유타야, 14세기 말; 큰 프랑은 1911년에 무너졌다) ----

// bellChediE60: 스리랑카식 종 모양 체디(네모 받침, 고리 겹 받침, 종, 네모 대좌, 고리 첨탑)
func bellChediE60(m *Mesh, cx, cy, z, r, h float64, brick, stucco RGB) {
	m.SetMat(MatBrick)
	m.Box(cx-r*1.15, cy-r*1.15, z, cx+r*1.15, cy+r*1.15, z+h*.1, brick, brick.Scale(1.08))
	ngonE60(m, cx, cy, z+h*.1, z+h*.2, r*1.05, r*.95, 8, math.Pi/8, brick, brick.Scale(1.08))
	m.SetMat(MatPlaster)
	m.Lathe(cx, cy, z+h*.2, h*.8, [][2]float64{{0, r * .9}, {.06, r * .9}, {.07, r * .8}, {.12, r * .8}, {.13, r * .7}, {.2, r * .72}, {.36, r * .6}, {.44, r * .4},
		{.45, r * .3}, {.52, r * .3}, {.53, r * .2}, {.6, r * .22}, {.8, r * .1}, {1, 0}}, 12, stucco, false)
}

// siameseWonderE60: 높은 층단 벽돌 기단 위의 큰 프랑(옥수수 속대 꼴 탑, 동쪽으로 긴 현관)과 기단 모서리의 작은 프랑 넷,
// 불상이 줄지어 앉은 네모 회랑(라비앙), 동쪽에 겹지붕 큰 법당(위한), 둘레의 팔각 층탑과 종 모양 체디.
// 큰 프랑의 모습은 무너지기 전 사진과 태국 예술국 복원 모형을 따른 것(추정).
func siameseWonderE60(m *Mesh, civ *CivData, pc RGB) {
	const cx, cy = 2.5, 2.05
	bk := hexc(0xa85a3c)
	stu, stuD, stuL := hexc(0xe6dac0), hexc(0xbfb193), hexc(0xf2ead6)
	tile := hexc(0xb0542c)
	dk := hexc(0x2a1e16)
	m.Begin(0)
	m.SetMat(MatBrick)
	m.Box(.08, .08, 0, 4.92, 4.92, .05, hexc(0x9a6a4a), hexc(0xb58a66))
	// 회랑(라비앙): 바깥은 막힌 흰 벽, 안뜰 쪽은 기둥. 지붕 아래 불상 줄
	const Ro, Ri = 1.72, 1.42
	m.Begin(1)
	symE60(m, cx, cy, 4, func(s *Mesh, k int) {
		s.SetMat(MatBrick)
		s.Box(cx-Ro-.03, cy+Ri-.03, .05, cx+Ro+.03, cy+Ro+.03, .12, bk.Scale(.85), bk)
		s.SetMat(MatPlaster)
		s.Box(cx-Ro, cy+Ro-.06, .12, cx+Ro, cy+Ro, .4, stu, stu)
		for i := 0; i <= 12; i++ {
			x := cx - Ri + float64(i)*Ri/6
			s.Rod(v3(x, cy+Ri+.02, .12), v3(x, cy+Ri+.02, .4), .022, .02, 5, stuL)
			if i < 12 && k >= 2 {
				// 불상(먼 두 변에서만 보인다)
				s.SetMat(MatMetal)
				xb := x + Ri/12
				s.Box(xb-.04, cy+Ro-.14, .12, xb+.04, cy+Ro-.06, .17, cGold.Scale(.8), cGold)
				s.Sphere(xb, cy+Ro-.1, .21, .04, 5, cGold)
				s.Sphere(xb, cy+Ro-.1, .27, .022, 5, cGold)
				s.SetMat(MatPlaster)
			}
		}
		s.SetMat(MatTile)
		if k == 0 {
			// 동쪽 변은 법당이 가운데를 끊는다
			s.GableX(cx-Ro, cy+Ri, cx-.5, cy+Ro, .4, .17, .04, tile, stuL)
			s.GableX(cx+.5, cy+Ri, cx+Ro, cy+Ro, .4, .17, .04, tile, stuL)
		} else {
			s.GableX(cx-Ro, cy+Ri, cx+Ro, cy+Ro, .4, .17, .04, tile, stuL)
		}
	})
	// 큰 프랑의 층단 기단(모서리를 접은 평면)과 동쪽 현관·계단
	plan := [][2]float64{{1, .52}, {.8, .8}}
	m.Begin(1)
	m.SetMat(MatBrick)
	for i := 0; i < 3; i++ {
		r := 1.02 - float64(i)*.13
		z := .05 + float64(i)*.22
		plusE60(m, cx, cy, z, z+.22, r, r, 0, plan, bk.Scale(1-.05*float64(i%2)), bk.Scale(1.08))
		plusE60(m, cx, cy, z, z+.05, r, r, .025, plan, bk.Scale(.82), bk)
		plusE60(m, cx, cy, z+.17, z+.22, r, r, .02, plan, stuD, stu)
	}
	const zb = .71
	m.Box(cx-.2, cy+.7, .05, cx+.2, cy+1.32, zb, bk, bk.Scale(1.08))
	stairE60(m, cx-.17, cx+.17, cy+1.32, cy+1.42, .05, .3, 3, stuD)
	stairE60(m, cx-.13, cx+.13, cy+.86, cy+1.32, .3, zb, 7, stu)
	// 기단 모서리의 작은 프랑 넷
	m.Begin(2)
	corn := []float64{.96, .88, .77, .63, .47, .3}
	for _, p := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		m.SetMat(MatBrick)
		x, y := cx+p[0]*.72, cy+p[1]*.72
		m.Box(x-.2, y-.2, .27, x+.2, y+.2, .56, bk, bk.Scale(1.08))
		m.SetMat(MatPlaster)
		prasatE60(m, x, y, .56, .16, 1.0, stu, stuD, stuL, false, corn)
	}
	// 큰 프랑: 가늘고 높은 옥수수 속대 꼴, 꼭대기에 금빛 놉파술(삼지창 꼴 장식)
	m.Begin(3)
	m.SetMat(MatPlaster)
	prasatE60(m, cx, cy, zb, .46, 3.05, stu, stuD, stuL, true, []float64{.98, .95, .9, .83, .74, .63, .5, .35})
	// 동쪽 현관(묵): 탑 몸체에서 길게 나온 방과 박공 지붕
	m.Box(cx-.2, cy+.4, zb, cx+.2, cy+.86, zb+.5, stu, stu)
	m.SetMat(MatTile)
	m.GableY(cx-.2, cy+.4, cx+.2, cy+.86, zb+.5, .26, .04, tile, stuL)
	m.SetMat(MatFlat)
	m.WinY(cy+.86, cx, zb, zb+.4, .16, dk, true)
	m.SetMat(MatMetal)
	zt := zb + 3.05
	m.Rod(v3(cx, cy, zt), v3(cx, cy, zt+.36), .02, .008, 4, cGold)
	for _, a := range []float64{0, math.Pi / 2, math.Pi, 3 * math.Pi / 2} {
		for _, zz := range []float64{.08, .2} {
			m.Rod(v3(cx, cy, zt+zz), v3(cx+math.Cos(a)*.07, cy+math.Sin(a)*.07, zt+zz+.1), .008, .004, 3, cGold)
		}
	}

	// 큰 법당(위한 루앙): 벽돌 기단, 흰 벽과 좁고 긴 창, 세 겹으로 포개진 박공 지붕과 금빛 초파
	const vx0, vx1, vy0, vy1 = 1.98, 3.02, 3.5, 4.72
	m.Begin(2)
	m.SetMat(MatBrick)
	m.Box(vx0-.1, vy0, .05, vx1+.1, vy1+.06, .17, bk.Scale(.85), bk)
	stairE60(m, cx-.2, cx+.2, vy1+.06, vy1+.16, .05, .17, 2, stuD)
	m.SetMat(MatPlaster)
	m.Box(vx0, vy0, .17, vx1, vy1, .62, stu, stu)
	m.SetMat(MatFlat)
	for i := 0; i < 6; i++ {
		m.WinX(vx1, vy0+.12+float64(i)*.2, .27, .52, .06, dk, false)
	}
	m.WinY(vy1, cx, .17, .5, .2, dk, true)
	for _, u := range []float64{-.34, .34} {
		m.WinY(vy1, cx+u, .17, .44, .13, dk, true)
	}
	// 옆 처마 지붕(낮은 단)
	m.SetMat(MatTile)
	for _, sd := range []float64{-1, 1} {
		x := cx + sd*.52
		m.primBegin()
		m.Face(tile.Scale(.94), v3(x+sd*.16, vy0, .5), v3(x+sd*.16, vy1+.03, .5), v3(x-sd*.14, vy1+.03, .72), v3(x-sd*.14, vy0, .72))
		m.primEnd()
	}
	for i := 0; i < 3; i++ {
		f := float64(i)
		ya, yb := vy0+f*.2, vy1-f*.2
		m.SetMat(MatTile)
		m.GableY(vx0+.12, ya, vx1-.12, yb, .62+f*.07, .5, .05, tile.Scale(1-.04*f), stuL)
		// 박공 끝의 초파(새 부리 꼴 장식)
		m.SetMat(MatMetal)
		for _, y := range []float64{ya - .05, yb + .05} {
			sg := ternF(y > (ya+yb)/2, 1., -1.)
			m.Rod(v3(cx, y, 1.12+f*.07), v3(cx, y+sg*.07, 1.3+f*.07), .014, .004, 3, cGold)
		}
	}
	m.SetMat(MatFlat)
	m.Face(cGold.Scale(.9), v3(cx-.2, vy1-.4+.012, 1.0), v3(cx+.2, vy1-.4+.012, 1.0), v3(cx, vy1-.4+.012, 1.2))

	// 팔각 층탑(네 층이 줄어드는 체디)과 종 모양 체디들
	m.Begin(2)
	const ox, oy = 4.2, 4.15
	z := .05
	for i := 0; i < 4; i++ {
		r := .34 - float64(i)*.065
		m.SetMat(MatBrick)
		ngonE60(m, ox, oy, z, z+.22, r, r*.96, 8, math.Pi/8, bk.Scale(1-.05*float64(i%2)), bk.Scale(1.08))
		m.SetMat(MatPlaster)
		ngonE60(m, ox, oy, z+.22, z+.26, r*1.08, r*1.02, 8, math.Pi/8, stuD, stu)
		m.SetMat(MatFlat)
		for j := 0; j < 8; j++ {
			sn, cs := math.Sincos(float64(j) * math.Pi / 4)
			d, w := r*math.Cos(math.Pi/8)+.005, r*.17
			m.Face(stu, v3(ox+cs*d-sn*w, oy+sn*d+cs*w, z+.05), v3(ox+cs*d+sn*w, oy+sn*d-cs*w, z+.05), v3(ox+cs*d+sn*w, oy+sn*d-cs*w, z+.15), v3(ox+cs*d, oy+sn*d, z+.2), v3(ox+cs*d-sn*w, oy+sn*d+cs*w, z+.15))
		}
		z += .26
	}
	bellChediE60(m, ox, oy, z, .1, .42, bk, stu)
	bellChediE60(m, .78, 4.2, .05, .26, 1.0, bk, stu)
	bellChediE60(m, 4.3, 3.3, .05, .17, .7, bk, stu)
	bellChediE60(m, .7, 3.4, .05, .15, .6, bk, stu)
	m.Begin(3)
	m.SetMat(MatFlat)
	m.Flag(3.4, 4.7, .05, .8, pc)
}

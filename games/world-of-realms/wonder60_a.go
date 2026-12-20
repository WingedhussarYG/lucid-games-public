package main

import "math"

// 6.0.0 대기념물 세밀화 — 묶음 A(서유럽 열 문명).
// 실제 유적의 평면·탑 배치·창 리듬·재질 색을 기준으로 다시 짰다(wonders60-a.md에 문명별 근거).
// 화면에는 +x(오른쪽 앞, 그늘)와 +y(왼쪽 앞, 햇빛) 면만 보이므로 창·버팀벽 같은 세부는 그 두 면에만 붙인다.

func init() {
	wonderFine60["england"] = britonsWonderA60
	wonderFine60["francia"] = franksWonderA60
	wonderFine60["gaels"] = celtsWonderA60
	wonderFine60["reich"] = teutonsWonderA60
	wonderFine60["comuni"] = italiansWonderA60
	wonderFine60["burgundy"] = burgundiansWonderA60
	wonderFine60["sicily"] = siciliansWonderA60
	wonderFine60["heptarchy"] = saxonsWonderA60
	wonderFine60["castile"] = spanishWonderA60
	wonderFine60["portugal"] = portugueseWonderA60
}

// ---- 도우미 ----

// decA60: 벽에 붙이는 장식 면을 띄우는 거리
const decA60 = 0.012

// wallA60: 벽면 좌표계. 장식을 (가로 s, 높이 z, 바깥으로 d)로 놓는다
type wallA60 struct {
	m    *Mesh
	o    V3      // s=0인 벽 밑 기준점
	u, n V3      // 가로 방향과 바깥 법선
	l    float64 // 벽 길이(다각형 면일 때)
}

// wyA60은 +y를 보는 벽(s는 x 좌표 그대로), wxA60은 +x를 보는 벽(s는 y 좌표 그대로)이다
func wyA60(m *Mesh, y float64) wallA60 { return wallA60{m, v3(0, y, 0), v3(1, 0, 0), v3(0, 1, 0), 0} }
func wxA60(m *Mesh, x float64) wallA60 { return wallA60{m, v3(x, 0, 0), v3(0, 1, 0), v3(1, 0, 0), 0} }

func (w wallA60) p(s, z, d float64) V3 {
	return v3(w.o.X+w.u.X*s+w.n.X*d, w.o.Y+w.u.Y*s+w.n.Y*d, w.o.Z+z)
}

// vis: 화면 쪽을 보는 면인가
func (w wallA60) vis() bool { return w.n.X+w.n.Y > 0.05 }

func (w wallA60) poly(c RGB, pts [][2]float64) {
	vs := make([]V3, len(pts))
	for i, q := range pts {
		vs[i] = w.p(q[0], q[1], decA60)
	}
	w.m.Face(c, vs...)
}

func (w wallA60) rect(c RGB, s0, s1, z0, z1 float64) {
	w.poly(c, [][2]float64{{s0, z0}, {s1, z0}, {s1, z1}, {s0, z1}})
}

// tri: 박공 삼각형
func (w wallA60) tri(c RGB, s0, s1, z0, z1 float64) {
	w.poly(c, [][2]float64{{s0, z0}, {s1, z0}, {(s0 + s1) / 2, z1}})
}

// archPtsA60: 아치 꼴(첨두 또는 반원)의 윤곽. s가 가운데, wd가 폭
func archPtsA60(s, z0, z1, wd float64, pointed bool) [][2]float64 {
	h := wd / 2
	pts := [][2]float64{{s - h, z0}, {s + h, z0}}
	if pointed {
		rise := math.Min(wd*.87, (z1-z0)*.7)
		zs := z1 - rise
		for i := 0; i <= 3; i++ {
			a := float64(i) / 3 * math.Pi / 3
			pts = append(pts, [2]float64{s - h + wd*math.Cos(a), zs + rise*math.Sin(a)/.866})
		}
		for i := 2; i >= 0; i-- {
			a := float64(i) / 3 * math.Pi / 3
			pts = append(pts, [2]float64{s + h - wd*math.Cos(a), zs + rise*math.Sin(a)/.866})
		}
		return pts
	}
	rise := math.Min(h, (z1-z0)*.7)
	zs := z1 - rise
	for i := 0; i <= 6; i++ {
		a := float64(i) / 6 * math.Pi
		pts = append(pts, [2]float64{s + h*math.Cos(a), zs + rise*math.Sin(a)})
	}
	return pts
}

func (w wallA60) arch(c RGB, s, z0, z1, wd float64, pointed bool) {
	w.poly(c, archPtsA60(s, z0, z1, wd, pointed))
}

// win: 돌 테두리를 두른 아치 창. lights가 2 이상이면 세로 창살(멀리언)을 넣는다
func (w wallA60) win(glass, frame RGB, s, z0, z1, wd float64, lights int, pointed bool) {
	t := math.Max(.018, wd*.14)
	w.arch(frame, s, z0-t*.5, z1+t, wd+2*t, pointed)
	w.arch(glass, s, z0, z1, wd, pointed)
	for i := 1; i < lights; i++ {
		x := s - wd/2 + wd*float64(i)/float64(lights)
		zt := z1 - wd*.45*math.Abs(x-s)/(wd/2) - wd*.12
		w.rect(frame, x-.008, x+.008, z0, zt)
	}
}

func (w wallA60) disc(c RGB, s, z, r float64, n int) {
	pts := make([][2]float64, n)
	for i := range pts {
		a := 2 * math.Pi * float64(i) / float64(n)
		pts[i] = [2]float64{s + r*math.Cos(a), z + r*math.Sin(a)}
	}
	w.poly(c, pts)
}

// rose: 장미창(돌 테, 유리, 바큇살, 가운데 고리)
func (w wallA60) rose(glass, frame RGB, s, z, r float64, spokes int) {
	w.disc(frame, s, z, r*1.16, 16)
	w.disc(glass, s, z, r, 16)
	t := math.Max(.007, r*.05)
	for i := 0; i < spokes; i++ {
		a := 2 * math.Pi * float64(i) / float64(spokes)
		c, sn := math.Cos(a), math.Sin(a)
		w.poly(frame, [][2]float64{{s - sn*t, z + c*t}, {s + sn*t, z - c*t}, {s + c*r + sn*t, z + sn*r - c*t}, {s + c*r - sn*t, z + sn*r + c*t}})
	}
	w.disc(frame, s, z, r*.3, 8)
	w.disc(glass, s, z, r*.16, 8)
}

// box: 벽에서 d0~d1만큼 나온 덩이(버팀기둥·띠·난간)
func (w wallA60) box(side, top RGB, s0, s1, z0, z1, d0, d1 float64) {
	defer w.m.primBegin().primEnd()
	m := w.m
	a, b, c, d := w.p(s0, z0, d0), w.p(s1, z0, d0), w.p(s1, z0, d1), w.p(s0, z0, d1)
	up := v3(0, 0, z1-z0)
	m.Face(top, a.Add(up), b.Add(up), c.Add(up), d.Add(up))
	m.Face(side, d, c, c.Add(up), d.Add(up))
	m.Face(side, a, d, d.Add(up), a.Add(up))
	m.Face(side, b, c, c.Add(up), b.Add(up))
	m.Face(side, a, b, b.Add(up), a.Add(up))
}

// butt: 버팀벽. 윗면이 바깥으로 기운다(물매 단)
func (w wallA60) butt(c RGB, s, wd, z0, z1, d float64) {
	defer w.m.primBegin().primEnd()
	m := w.m
	s0, s1 := s-wd/2, s+wd/2
	zo := z1 - d*1.1
	m.Face(c.Scale(1.06), w.p(s0, z1, 0), w.p(s1, z1, 0), w.p(s1, zo, d), w.p(s0, zo, d))
	m.Face(c, w.p(s0, z0, d), w.p(s1, z0, d), w.p(s1, zo, d), w.p(s0, zo, d))
	m.Face(c.Scale(.94), w.p(s0, z0, 0), w.p(s0, z0, d), w.p(s0, zo, d), w.p(s0, z1, 0))
	m.Face(c.Scale(.94), w.p(s1, z0, 0), w.p(s1, z0, d), w.p(s1, zo, d), w.p(s1, z1, 0))
}

// flyer: 플라잉 버트레스. (d0, z0)에서 (d1, z1)로 내려가는 비스듬한 보
func (w wallA60) flyer(c RGB, s, wd, d0, z0, d1, z1, th float64) {
	defer w.m.primBegin().primEnd()
	m := w.m
	s0, s1 := s-wd/2, s+wd/2
	m.Face(c.Scale(1.05), w.p(s0, z0, d0), w.p(s1, z0, d0), w.p(s1, z1, d1), w.p(s0, z1, d1))
	m.Face(c.Scale(.9), w.p(s0, z0, d0), w.p(s0, z1, d1), w.p(s0, z1-th, d1), w.p(s0, z0-th*1.8, d0))
	m.Face(c.Scale(.9), w.p(s1, z0, d0), w.p(s1, z1, d1), w.p(s1, z1-th, d1), w.p(s1, z0-th*1.8, d0))
}

// gablet: 벽에서 나온 작은 박공(포털 덮개·지붕창). 앞 삼각형과 두 물매
func (w wallA60) gablet(front, roof RGB, s, wd, z0, h, d0, d1 float64) {
	defer w.m.primBegin().primEnd()
	m := w.m
	a0, b0, t0 := w.p(s-wd/2, z0, d0), w.p(s+wd/2, z0, d0), w.p(s, z0+h, d0)
	a1, b1, t1 := w.p(s-wd/2, z0, d1), w.p(s+wd/2, z0, d1), w.p(s, z0+h, d1)
	m.Face(roof, a0, a1, t1, t0)
	m.Face(roof.Scale(.96), b0, b1, t1, t0)
	m.Face(front, a1, b1, t1)
}

// ringA60: 정다각형 꼭짓점. 면 법선이 rot, rot+2π/n, … 을 향한다
func ringA60(cx, cy, z, r float64, n int, rot float64) []V3 {
	pts := make([]V3, n)
	for k := range pts {
		a := rot + (float64(k)+.5)*2*math.Pi/float64(n)
		pts[k] = v3(cx+r*math.Cos(a), cy+r*math.Sin(a), z)
	}
	return pts
}

// loftA60: 방향을 정할 수 있는 다각 기둥·뿔·단. prof는 {높이 z, 반지름 r}(절대 높이)
func loftA60(m *Mesh, cx, cy float64, n int, rot float64, c RGB, cap bool, prof ...[2]float64) {
	defer m.primBegin().primEnd()
	prev := ringA60(cx, cy, prof[0][0], prof[0][1], n, rot)
	for k := 1; k < len(prof); k++ {
		cur := ringA60(cx, cy, prof[k][0], prof[k][1], n, rot)
		for i := 0; i < n; i++ {
			j := (i + 1) % n
			sh := 1 - .04*float64(i%2)
			switch {
			case prof[k][1] < 1e-6:
				m.Face(c.Scale(sh), prev[i], prev[j], cur[i])
			case prof[k-1][1] < 1e-6:
				m.Face(c.Scale(sh), prev[i], cur[j], cur[i])
			default:
				m.Face(c.Scale(sh), prev[i], prev[j], cur[j], cur[i])
			}
		}
		prev = cur
	}
	if cap && prof[len(prof)-1][1] > 1e-6 {
		m.Face(c.Scale(1.05), prev...)
	}
}

// polyWallsA60: loftA60 다각 기둥의 면마다 벽면 좌표계(s는 0~l)
func polyWallsA60(m *Mesh, cx, cy, r float64, n int, rot float64) []wallA60 {
	ws := make([]wallA60, n)
	for k := range ws {
		a := rot + float64(k)*2*math.Pi/float64(n)
		a0, a1 := a-math.Pi/float64(n), a+math.Pi/float64(n)
		p0 := v3(cx+r*math.Cos(a0), cy+r*math.Sin(a0), 0)
		p1 := v3(cx+r*math.Cos(a1), cy+r*math.Sin(a1), 0)
		ws[k] = wallA60{m, p0, p1.Sub(p0).Norm(), v3(math.Cos(a), math.Sin(a), 0), p1.Sub(p0).Len()}
	}
	return ws
}

// apseA60: 반원(다각) 제단부 벽. (cx, cy)가 지름 가운데, dir 쪽으로 볼록하다. 면마다 벽면 좌표계를 돌려준다
func apseA60(m *Mesh, cx, cy, r, z0, z1, dir float64, n int, c RGB) []wallA60 {
	ws := make([]wallA60, n)
	m.primBegin()
	for i := 0; i < n; i++ {
		a0 := dir - math.Pi/2 + math.Pi*float64(i)/float64(n)
		a1 := dir - math.Pi/2 + math.Pi*float64(i+1)/float64(n)
		p0 := v3(cx+r*math.Cos(a0), cy+r*math.Sin(a0), 0)
		p1 := v3(cx+r*math.Cos(a1), cy+r*math.Sin(a1), 0)
		up0, up1 := v3(0, 0, z0), v3(0, 0, z1)
		m.Face(c.Scale(1-.03*float64(i%2)), p0.Add(up0), p1.Add(up0), p1.Add(up1), p0.Add(up1))
		am := (a0 + a1) / 2
		ws[i] = wallA60{m, p0, p1.Sub(p0).Norm(), v3(math.Cos(am), math.Sin(am), 0), p1.Sub(p0).Len()}
	}
	m.primEnd()
	return ws
}

// apseRoofA60: 제단부의 반원뿔 지붕
func apseRoofA60(m *Mesh, cx, cy, r, z0, h, dir float64, n int, c RGB) {
	defer m.primBegin().primEnd()
	ap := v3(cx, cy, z0+h)
	for i := 0; i < n; i++ {
		a0 := dir - math.Pi/2 + math.Pi*float64(i)/float64(n)
		a1 := dir - math.Pi/2 + math.Pi*float64(i+1)/float64(n)
		m.Face(c.Scale(1-.04*float64(i%2)), v3(cx+r*math.Cos(a0), cy+r*math.Sin(a0), z0), v3(cx+r*math.Cos(a1), cy+r*math.Sin(a1), z0), ap)
	}
}

// gableA60: 맞배지붕(용마루가 alongX면 x축, 아니면 y축). 지붕 면은 rmat, 박공 벽은 지금 재질
func gableA60(m *Mesh, alongX bool, x0, y0, x1, y1, z0, h, o float64, roof, gable RGB, rmat Mat) {
	defer m.primBegin().primEnd()
	om := m.M
	var a, b, c, d, r0, r1 V3
	if alongX {
		ym := (y0 + y1) / 2
		a, b = v3(x0-o, y0-o, z0-o*.5), v3(x1+o, y0-o, z0-o*.5)
		c, d = v3(x1+o, y1+o, z0-o*.5), v3(x0-o, y1+o, z0-o*.5)
		r0, r1 = v3(x0-o, ym, z0+h), v3(x1+o, ym, z0+h)
		m.Face(gable, v3(x0, y0, z0), v3(x0, y1, z0), v3(x0, ym, z0+h*.97))
		m.Face(gable, v3(x1, y0, z0), v3(x1, y1, z0), v3(x1, ym, z0+h*.97))
	} else {
		xm := (x0 + x1) / 2
		a, b = v3(x0-o, y0-o, z0-o*.5), v3(x0-o, y1+o, z0-o*.5)
		c, d = v3(x1+o, y1+o, z0-o*.5), v3(x1+o, y0-o, z0-o*.5)
		r0, r1 = v3(xm, y0-o, z0+h), v3(xm, y1+o, z0+h)
		m.Face(gable, v3(x0, y0, z0), v3(x1, y0, z0), v3(xm, y0, z0+h*.97))
		m.Face(gable, v3(x0, y1, z0), v3(x1, y1, z0), v3(xm, y1, z0+h*.97))
	}
	m.SetMat(rmat)
	m.Face(roof, a, b, r1, r0)
	m.Face(roof.Scale(.97), d, c, r1, r0)
	roofEdges(m, roof, o, [2]V3{a, b}, [2]V3{d, c}, [2]V3{a, r0}, [2]V3{d, r0}, [2]V3{b, r1}, [2]V3{c, r1})
	m.SetMat(om)
}

// leanA60: 달개지붕(측랑 지붕). 낮은 처마 (x0,y0)-(x1,y1), 높은 쪽으로 (dx, dy)만큼 들어가 zHi에 닿는다. 양 끝은 벽으로 막는다
func leanA60(m *Mesh, x0, y0, x1, y1, dx, dy, zLo, zHi float64, roof, wall RGB, rmat Mat) {
	defer m.primBegin().primEnd()
	om := m.M
	a, b := v3(x0, y0, zLo), v3(x1, y1, zLo)
	c, d := v3(x1+dx, y1+dy, zHi), v3(x0+dx, y0+dy, zHi)
	m.Face(wall, a, v3(x0+dx, y0+dy, zLo), d)
	m.Face(wall, b, v3(x1+dx, y1+dy, zLo), c)
	m.SetMat(rmat)
	m.Face(roof, a, b, c, d)
	m.SetMat(om)
}

// basilicaA60: x축으로 뻗은 바실리카 몸체. 본랑(반폭 hw, 벽 높이 hC, 지붕 높이 hR)과 양 측랑(바깥 반폭 aw, 벽 높이 hA, 달개지붕이 hL에서 본랑에 닿는다)
func basilicaA60(m *Mesh, x0, x1, cy, hw, aw, zb, hA, hL, hC, hR float64, wall, roof RGB, rmat Mat) {
	m.Box(x0, cy-aw, zb, x1, cy+aw, hA, wall, wall)
	leanA60(m, x0, cy+aw, x1, cy+aw, 0, hw-aw, hA, hL, roof, wall, rmat)
	leanA60(m, x0, cy-aw, x1, cy-aw, 0, aw-hw, hA, hL, roof, wall, rmat)
	m.Box(x0, cy-hw, zb, x1, cy+hw, hC, wall, wall)
	gableA60(m, true, x0, cy-hw, x1, cy+hw, hC, hR, .03, roof, wall, rmat)
}

// pinA60: 소첨탑(사각 몸통 + 뾰족 지붕)
func pinA60(m *Mesh, x, y, z0, wd, h float64, c RGB) {
	m.Box(x-wd/2, y-wd/2, z0, x+wd/2, y+wd/2, z0+h*.4, c, c)
	m.Pyramid(x-wd*.6, y-wd*.6, x+wd*.6, y+wd*.6, z0+h*.4, h*.6, c.Scale(.95))
}

// turretA60: 팔각 계단탑과 뾰족 지붕
func turretA60(m *Mesh, x, y, z0, z1, r, hs float64, c, roof RGB) {
	loftA60(m, x, y, 8, 0, c, false, [2]float64{z0, r}, [2]float64{z1, r})
	loftA60(m, x, y, 8, 0, roof, false, [2]float64{z1, r * 1.12}, [2]float64{z1 + hs, 0})
}

// crossA60: 지붕 꼭대기 십자가(가로대는 ax 방향)
func crossA60(m *Mesh, x, y, z, h float64, alongX bool, c RGB) {
	t := h * .09
	m.Box(x-t, y-t, z, x+t, y+t, z+h, c, c)
	if alongX {
		m.Box(x-h*.3, y-t, z+h*.58, x+h*.3, y+t, z+h*.58+2*t, c, c)
	} else {
		m.Box(x-t, y-h*.3, z+h*.58, x+t, y+h*.3, z+h*.58+2*t, c, c)
	}
}

// flatA60: 바닥에 깐 납작한 면(길·물·잔디)
func flatA60(m *Mesh, c RGB, x0, y0, x1, y1, z float64) {
	m.Face(c, v3(x0, y0, z), v3(x1, y0, z), v3(x1, y1, z), v3(x0, y1, z))
}

// treeA60: 둥근 활엽수(경내의 나무)
func treeA60(m *Mesh, x, y, z0, h float64, leaf RGB) {
	om := m.SetMat(MatBark)
	m.Rod(v3(x, y, z0), v3(x, y, z0+h*.5), h*.06, h*.04, 5, hexc(0x5a4530))
	m.SetMat(MatLeaf)
	m.Sphere(x, y, z0+h*.66, h*.3, 7, leaf)
	m.Sphere(x+h*.12, y-h*.08, z0+h*.5, h*.22, 6, leaf.Scale(.92))
	m.Sphere(x-h*.1, y+h*.1, z0+h*.52, h*.2, 6, leaf.Scale(1.06))
	m.SetMat(om)
}

// lancet3A60: 세 쪽 첨두창(가운데가 높다)
func (w wallA60) lancet3A60(glass RGB, s, z0, z1, wd float64) {
	g := wd * .36
	w.arch(glass, s-g, z0, z1-(z1-z0)*.18, wd*.26, true)
	w.arch(glass, s, z0, z1, wd*.28, true)
	w.arch(glass, s+g, z0, z1-(z1-z0)*.18, wd*.26, true)
}

// louvreA60: 종루의 미늘창 살(가로 줄)
func (w wallA60) louvreA60(c RGB, s, z0, z1, wd float64, n int) {
	for i := 1; i <= n; i++ {
		z := z0 + (z1-z0)*float64(i)/float64(n+1)
		w.rect(c, s-wd/2, s+wd/2, z-.007, z+.007)
	}
}

// ---- 브리튼: 치체스터 대성당 ----

// britonsWonderA60: 치체스터 대성당.
// 근거: 교차부 탑 위의 높은 팔각 석조 첨탑 하나(약 84m), 낮은 서쪽 쌍탑과 박공 포치, 이중 측랑 때문에 넓은 긴 본랑,
// 동쪽으로 길게 뻗은 낮은 성모 경당, 그리고 북서쪽에 따로 떨어져 선 종탑(15세기, 사각 몸통 위 팔각 등탑 — 잉글랜드 대성당 중 유일).
// 서쪽 정면이 +x, 북쪽 옆면이 +y. 지붕은 납판(20세기의 녹청 동판 기억을 살려 살짝 푸른 회색).
func britonsWonderA60(m *Mesh, civ *CivData, pc RGB) {
	stone, trim := hexc(0xd2cbb6), hexc(0xb4ad98)
	lead := hexc(0x7c888a)
	glass, door := hexc(0x26314a), hexc(0x4a3524)
	const cy, zb = 1.9, 0.05

	// 경내 잔디와 포장길
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0x7f9a58), hexc(0x86a35e))
	m.SetMat(MatFlat)
	path := hexc(0xc9bf9f)
	flatA60(m, path, 4.5, cy-.22, 4.9, cy+.22, zb+.004)
	flatA60(m, path, 3.78, cy+.75, 3.96, 3.42, zb+.004)
	flatA60(m, path, 3.78, 3.1, 4.9, 3.3, zb+.004)

	m.Begin(1)
	m.SetMat(MatCut)
	// 성모 경당(동쪽 끝, 낮고 길다)
	m.Box(.25, cy-.2, zb, 1.0, cy+.2, .62, stone, stone)
	gableA60(m, true, .25, cy-.2, 1.0, cy+.2, .62, .26, .03, lead, stone, MatSlate)
	wl := wyA60(m, cy+.2)
	for i := 0; i < 3; i++ {
		x := .39 + .24*float64(i)
		wl.win(glass, trim, x, .22, .52, .11, 2, true)
	}
	for i := 0; i < 4; i++ {
		wl.butt(stone, .27+.24*float64(i), .045, zb, .58, .07)
	}

	// 성가대석(동쪽 팔)과 본랑: 측랑 창, 버팀벽과 플라잉 버트레스, 고창의 세 쪽 첨두창
	arm := func(x0, x1, aw, hA, hL float64, bays int) {
		basilicaA60(m, x0, x1, cy, .3, aw, zb, hA, hL, 1.05, .4, stone, lead, MatSlate)
		wa, wc := wyA60(m, cy+aw), wyA60(m, cy+.3)
		bw := (x1 - x0) / float64(bays)
		wa.rect(trim, x0, x1, hA-.04, hA)
		wc.rect(trim, x0, x1, 1.0, 1.05)
		for i := 0; i < bays; i++ {
			x := x0 + bw*(float64(i)+.5)
			wa.win(glass, trim, x, .17, hA-.09, bw*.5, 2, true)
			wc.lancet3A60(glass, x, hL+.05, .98, bw*.75)
		}
		for i := 0; i <= bays; i++ {
			x := x0 + bw*float64(i)
			if i == bays {
				x -= .025
			}
			wa.butt(stone, x, .045, zb, hA+.06, .08)
			pinA60(m, x, cy+aw+.04, hA+.02, .05, .16, trim)
			wc.flyer(stone, x, .035, 0, .96, aw-.3+.02, hA+.08, .035)
		}
	}
	arm(1.0, 2.2, .6, .55, .76, 4)
	arm(2.75, 4.2, .75, .5, .78, 7)
	// 동쪽 박공 양옆의 팔각 소탑
	for _, s := range []float64{-1, 1} {
		turretA60(m, 1.0, cy+s*.3, .9, 1.42, .07, .3, stone, lead)
	}

	// 트랜셉트(북쪽 팔 끝에 큰 수직식 창)
	m.Box(2.2, cy-1.05, zb, 2.75, cy+1.05, 1.05, stone, stone)
	gableA60(m, false, 2.2, cy-1.05, 2.75, cy+1.05, 1.05, .4, .03, lead, stone, MatSlate)
	wt := wyA60(m, cy+1.05)
	wt.win(glass, trim, 2.475, .3, .95, .3, 5, true)
	wt.rect(trim, 2.33, 2.62, .6, .62)
	wt.arch(glass, 2.475, 1.12, 1.3, .08, true)
	wt.rect(trim, 2.2, 2.75, 1.03, 1.06)
	for _, x := range []float64{2.2, 2.75} {
		turretA60(m, x, cy+1.05, zb, 1.2, .075, .28, stone, lead)
	}
	wtx := wxA60(m, 2.75)
	wtx.arch(glass, cy+.9, .25, .55, .09, true)
	wtx.arch(glass, cy+.6, .84, 1.0, .07, true)

	// 교차부 탑: 쌍을 이룬 종루 창, 모서리 팔각 소탑, 팔각 첨탑
	const tx, th = 2.475, .29
	m.Begin(2)
	m.Box(tx-th, cy-th, 1.0, tx+th, cy+th, 1.92, stone, stone)
	m.Box(tx-th-.015, cy-th-.015, 1.9, tx+th+.015, cy+th+.015, 1.96, trim, trim)
	for _, w := range []wallA60{wxA60(m, tx+th), wyA60(m, cy+th)} {
		c0 := ternF(w.n.X > .5, cy, tx)
		w.rect(trim, c0-th, c0+th, 1.5, 1.525)
		for _, s := range []float64{-.13, .13} {
			w.win(hexc(0x2a2a30), trim, c0+s, 1.57, 1.85, .12, 2, true)
			w.louvreA60(hexc(0x5a5850), c0+s, 1.57, 1.78, .12, 4)
		}
	}
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		turretA60(m, tx+c[0]*th, cy+c[1]*th, 1.45, 2.02, .07, .3, stone, stone.Scale(.95))
	}
	spire := stone.Scale(.97)
	loftA60(m, tx, cy, 8, 0, spire, false, [2]float64{1.96, .3}, [2]float64{4.0, 0})
	for _, z := range []float64{2.62, 3.24} {
		r := .3 * (4.0 - z) / 2.04
		loftA60(m, tx, cy, 8, 0, trim, false, [2]float64{z, r + .012}, [2]float64{z + .07, r - .07*.147 + .012})
	}
	// 첨탑 밑동의 박공 지붕창
	for _, w := range []wallA60{wxA60(m, tx+.2), wyA60(m, cy+.2)} {
		c0 := ternF(w.n.X > .5, cy, tx)
		w.box(stone, stone, c0-.05, c0+.05, 1.97, 2.16, 0, .075)
		w.gablet(stone, trim, c0, .12, 2.16, .12, 0, .085)
		wf := w
		wf.o = wf.o.Add(w.n.Mul(.075))
		wf.arch(hexc(0x2a2a30), c0, 2.0, 2.15, .055, true)
	}
	m.SetMat(MatMetal)
	m.Rod(v3(tx, cy, 3.98), v3(tx, cy, 4.2), .01, .006, 4, cGold)
	m.Sphere(tx, cy, 4.2, .022, 5, cGold)
	m.SetMat(MatCut)

	// 서쪽 정면: 낮은 쌍탑 사이의 박공과 큰 서쪽 창, 박공 포치
	m.Begin(1)
	m.Box(4.2, cy-.3, zb, 4.5, cy+.3, 1.05, stone, stone)
	gableA60(m, true, 4.2, cy-.3, 4.5, cy+.3, 1.05, .4, .0, lead, stone, MatSlate)
	ww := wxA60(m, 4.5)
	ww.win(glass, trim, cy, .52, 1.0, .3, 4, true)
	ww.rect(trim, cy-.15, cy+.15, .74, .76)
	ww.rose(glass, trim, cy, 1.2, .05, 4)
	m.Box(4.5, cy-.17, zb, 4.74, cy+.17, .42, stone, stone)
	gableA60(m, true, 4.5, cy-.17, 4.74, cy+.17, .42, .16, .02, lead, stone, MatSlate)
	wp := wxA60(m, 4.74)
	wp.arch(trim, cy, zb, .4, .26, true)
	wp.arch(hexc(0x1e1a18), cy, zb, .37, .2, true)
	wp.rect(door, cy-.07, cy+.07, zb, .26)
	for _, s := range []float64{-1, 1} {
		y0, y1 := cy+s*.535-.235, cy+s*.535+.235
		m.Box(4.15, y0, zb, 4.62, y1, 1.5, stone, stone)
		m.SetMat(MatSlate)
		m.Pyramid(4.15, y0, 4.62, y1, 1.5, .17, lead)
		m.SetMat(MatCut)
		faces := []wallA60{wxA60(m, 4.62)}
		ctr := []float64{cy + s*.535}
		if s > 0 {
			faces = append(faces, wyA60(m, y1))
			ctr = append(ctr, 4.385)
		}
		for i, w := range faces {
			c0 := ctr[i]
			for _, z := range []float64{.55, .95, 1.2, 1.46} {
				w.rect(trim, c0-.235, c0+.235, z, z+.03)
			}
			w.win(glass, trim, c0, .2, .48, .09, 1, true)
			for _, d := range []float64{-.08, .08} {
				w.arch(glass, c0+d, .64, .9, .06, true)
				w.win(hexc(0x2a2a30), trim, c0+d, 1.25, 1.43, .08, 1, false)
			}
			for k := 0; k < 4; k++ {
				w.arch(trim.Scale(.85), c0-.15+.1*float64(k), 1.0, 1.17, .06, false)
			}
			w.box(stone, trim, c0-.235, c0-.165, zb, 1.2, 0, .04)
			w.box(stone, trim, c0+.165, c0+.235, zb, 1.2, 0, .04)
		}
	}
	// 북쪽 포치
	m.Box(3.77, cy+.75, zb, 3.97, cy+.97, .4, stone, stone)
	gableA60(m, false, 3.77, cy+.75, 3.97, cy+.97, .4, .14, .02, lead, stone, MatSlate)
	wyA60(m, cy+.97).arch(hexc(0x1e1a18), 3.87, zb, .34, .12, true)

	// 따로 선 종탑: 모서리 버팀벽의 사각 몸통, 총안 난간, 모서리 소첨탑이 받치는 팔각 등탑
	const bx0, by0, bs = 3.85, 3.42, .6
	bx1, by1 := bx0+bs, by0+bs
	m.Begin(2)
	m.Box(bx0, by0, zb, bx1, by1, 1.32, stone, stone)
	for i, w := range []wallA60{wxA60(m, bx1), wyA60(m, by1)} {
		c0 := []float64{by0 + bs/2, bx0 + bs/2}[i]
		for _, z := range []float64{.45, .86, 1.27} {
			w.rect(trim, c0-bs/2, c0+bs/2, z, z+.035)
		}
		if i == 0 {
			w.arch(hexc(0x1e1a18), c0, zb, .34, .14, true)
		} else {
			w.arch(glass, c0, .16, .36, .07, true)
		}
		w.win(glass, trim, c0, .55, .8, .13, 2, true)
		for _, d := range []float64{-.13, .13} {
			w.win(hexc(0x2a2a30), trim, c0+d, .94, 1.22, .11, 2, true)
			w.louvreA60(hexc(0x5a5850), c0+d, .94, 1.16, .11, 4)
		}
		w.butt(stone, c0-bs/2+.035, .08, zb, 1.12, .06)
		w.butt(stone, c0+bs/2-.035, .08, zb, 1.12, .06)
	}
	m.Crenel(bx0, by0, bx1, by1, 1.32, .05, stone)
	ox, oy := bx0+bs/2, by0+bs/2
	loftA60(m, ox, oy, 8, 0, stone, false, [2]float64{1.32, .24}, [2]float64{1.72, .24})
	loftA60(m, ox, oy, 8, 0, trim, true, [2]float64{1.7, .26}, [2]float64{1.78, .26})
	m.SetMat(MatSlate)
	loftA60(m, ox, oy, 8, 0, lead, false, [2]float64{1.78, .21}, [2]float64{1.92, 0})
	m.SetMat(MatCut)
	for _, w := range polyWallsA60(m, ox, oy, .24, 8, 0) {
		if w.vis() {
			w.win(hexc(0x2a2a30), trim, w.l/2, 1.42, 1.64, .08, 1, true)
		}
	}
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		px, py := ox+c[0]*(bs/2-.045), oy+c[1]*(bs/2-.045)
		pinA60(m, px, py, 1.32, .075, .46, stone)
		m.Rod(v3(px, py, 1.5), v3(ox+c[0]*.16, oy+c[1]*.16, 1.66), .014, .014, 4, trim)
	}

	// 경내의 나무와 깃발
	m.Begin(3)
	treeA60(m, .8, 3.7, zb, .7, hexc(0x4f7a3a))
	treeA60(m, 1.7, 4.3, zb, .8, hexc(0x58843e))
	treeA60(m, 2.9, 4.4, zb, .62, hexc(0x4a7436))
	treeA60(m, 4.4, .7, zb, .7, hexc(0x58843e))
	m.Flag(4.78, cy-.95, zb, 1.0, pc)
}

// swapXYA60: x축 방향으로 짠 모형을 y축 방향으로 눕힌다(정면이 +y, 햇빛 받는 쪽으로 온다)
func swapXYA60(m *Mesh) {
	m.Transform(func(p V3) V3 { return V3{p.Y, p.X, p.Z} })
}

// ---- 프랑크: 랭스 노트르담 대성당 ----

// franksWonderA60: 랭스 대성당.
// 근거: 첨탑 없이 평평하게 끝나는 81m 서쪽 쌍탑(모서리마다 열린 팔각 소탑), 박공을 얹고 앞으로 나온 세 포털,
// 가운데 큰 장미창, 그 위를 가로지르는 '왕들의 회랑', 천사 감실과 소첨탑을 인 버팀기둥에서 두 단으로 건너가는 플라잉 버트레스,
// 장미창이 있는 트랜셉트와 미완성 트랜셉트 탑, 방사형 경당을 두른 슈베와 '천사의 종탑'(납 첨탑). 서쪽 정면이 +y.
func franksWonderA60(m0 *Mesh, civ *CivData, pc RGB) {
	m := NewMesh()
	stone, trim := hexc(0xe6dec6), hexc(0xc8bc9c)
	lead := hexc(0x6c7a8a)
	glass, dark, door := hexc(0x22335a), hexc(0x231f1c), hexc(0x5a3a22)
	statue := hexc(0xefe6cc)
	const cy, zb = 2.5, 0.06
	const hw, aw = .3, .62 // 본랑·측랑 반폭
	const hA, hL, hC, hR = .75, 1.0, 1.6, .62
	ridge := hC + hR

	// 포장한 앞마당과 계단
	m.Begin(0)
	m.SetMat(MatCut)
	m.Box(.1, .1, 0, 4.9, 4.9, .03, hexc(0xb9b2a0), hexc(0xc4bdaa))
	m.Box(.2, cy-1.3, 0, 4.75, cy+1.3, zb, hexc(0xb9b2a0), hexc(0xcbc4b0))
	m.Box(4.55, cy-.75, 0, 4.82, cy+.75, zb+.0, hexc(0xb9b2a0), hexc(0xd2cab4))

	m.Begin(1)
	// 슈베: 고창 제단부, 주보랑, 방사형 경당 다섯
	const ex = 1.0
	for i, w := range apseA60(m, ex, cy, hw, zb, hC, math.Pi, 5, stone) {
		if i >= 3 {
			w.win(glass, trim, w.l/2, 1.05, 1.5, w.l*.5, 2, true)
		}
	}
	m.SetMat(MatSlate)
	apseRoofA60(m, ex, cy, hw+.03, hC, hR, math.Pi, 5, lead)
	m.SetMat(MatCut)
	apseA60(m, ex, cy, aw, zb, hA, math.Pi, 7, stone)
	m.SetMat(MatSlate)
	for i := 0; i < 7; i++ {
		a0 := math.Pi/2 + math.Pi*float64(i)/7
		a1 := math.Pi/2 + math.Pi*float64(i+1)/7
		m.Face(lead.Scale(1-.04*float64(i%2)), v3(ex+aw*math.Cos(a0), cy+aw*math.Sin(a0), hA), v3(ex+aw*math.Cos(a1), cy+aw*math.Sin(a1), hA),
			v3(ex+hw*math.Cos(a1), cy+hw*math.Sin(a1), hL), v3(ex+hw*math.Cos(a0), cy+hw*math.Sin(a0), hL))
	}
	m.SetMat(MatCut)
	for i := 0; i < 5; i++ {
		a := math.Pi/2 + math.Pi*(float64(i)+.5)/5
		px, py := ex+.68*math.Cos(a), cy+.68*math.Sin(a)
		loftA60(m, px, py, 8, a, stone, false, [2]float64{zb, .19}, [2]float64{.66, .19})
		m.SetMat(MatSlate)
		loftA60(m, px, py, 8, a, lead, false, [2]float64{.66, .21}, [2]float64{.92, 0})
		m.SetMat(MatCut)
		for _, w := range polyWallsA60(m, px, py, .19, 8, a) {
			if w.vis() {
				w.arch(glass, w.l/2, .22, .56, .06, true)
			}
		}
	}
	for i := 0; i <= 5; i++ {
		a := math.Pi/2 + math.Pi*float64(i)/5
		c, s := math.Cos(a), math.Sin(a)
		px, py := ex+.86*c, cy+.86*s
		m.Box(px-.04, py-.04, zb, px+.04, py+.04, 1.12, stone, stone)
		pinA60(m, px, py, 1.12, .07, .3, trim)
		m.Rod(v3(ex+hw*c, cy+hw*s, 1.5), v3(px, py, 1.15), .02, .02, 4, stone)
	}

	// 성가대석(이중 측랑)과 본랑
	arm := func(x0, x1, awx float64, bays int) {
		basilicaA60(m, x0, x1, cy, hw, awx, zb, hA, hL, hC, hR, stone, lead, MatSlate)
		wa, wc := wyA60(m, cy+awx), wyA60(m, cy+hw)
		bw := (x1 - x0) / float64(bays)
		wa.rect(trim, x0, x1, hA-.05, hA)
		for i := 0; i < bays; i++ {
			x := x0 + bw*(float64(i)+.5)
			wa.win(glass, trim, x, .22, .64, bw*.5, 2, true)
			wc.win(glass, trim, x, 1.06, 1.5, bw*.58, 2, true)
			wc.disc(trim, x, 1.4, bw*.1, 8)
			wc.disc(glass, x, 1.4, bw*.06, 8)
		}
		// 고창 위 난간(작은 아케이드)
		wc.box(trim, trim, x0, x1, hC-.02, hC+.045, 0, .025)
		// 버팀기둥: 천사 감실, 소첨탑, 두 단 플라잉 버트레스
		for i := 0; i <= bays; i++ {
			x := x0 + bw*float64(i)
			if i == 0 {
				x += .04
			}
			if i == bays {
				x -= .04
			}
			wa.box(stone, stone, x-.04, x+.04, zb, 1.18, 0, .2)
			wa.box(trim, trim, x-.05, x+.05, .72, .76, 0, .215)
			wf := wa
			wf.o = wf.o.Add(wa.n.Mul(.2))
			wf.arch(dark, x, .9, 1.14, .05, true)
			wf.rect(statue, x-.011, x+.011, .91, 1.07)
			pinA60(m, x, cy+awx+.1, 1.18, .085, .38, trim)
			wc.flyer(stone, x, .035, 0, 1.5, awx-hw+.02, 1.2, .035)
			wc.flyer(stone, x, .035, 0, 1.22, awx-hw+.02, .98, .035)
		}
	}
	arm(ex, 1.75, .85, 3)
	arm(2.35, 4.0, aw, 6)
	// 용마루의 금빛 백합 장식 띠와 천사의 종탑(슈베 끝 납 첨탑)
	m.Begin(2)
	m.SetMat(MatMetal)
	m.Box(ex, cy-.01, ridge-.01, 4.0, cy+.01, ridge+.035, hexc(0x9a8a50), hexc(0xb8a458))
	loftA60(m, ex+.06, cy, 6, 0, lead.Scale(.9), false, [2]float64{ridge - .08, .055}, [2]float64{ridge + .12, .04}, [2]float64{ridge + .16, .06}, [2]float64{ridge + .62, 0})
	m.SetMat(MatCut)

	// 트랜셉트: 가운데 박공과 장미창, 양옆의 낮은(미완성) 탑
	m.Begin(1)
	m.Box(1.75, cy-1.08, zb, 2.35, cy+1.08, hC, stone, stone)
	gableA60(m, false, 1.75, cy-1.08, 2.35, cy+1.08, hC, hR, .0, lead, stone, MatSlate)
	wt := wyA60(m, cy+1.08)
	wt.rose(glass, trim, 2.05, 1.2, .19, 8)
	for _, d := range []float64{-.17, 0, .17} {
		wt.win(glass, trim, 2.05+d, .36, .86, .1, 1, true)
	}
	wt.rect(trim, 1.75, 2.35, .9, .93)
	wt.box(trim, trim, 1.75, 2.35, hC-.06, hC+.05, 0, .03)
	for i := 0; i < 7; i++ {
		wt.arch(dark, 1.81+.08*float64(i), hC+.07, hC+.22, .045, true)
	}
	wt.rose(glass, trim, 2.05, hC+.36, .055, 4)
	for _, sy := range []float64{-1, 1} {
		for _, x0 := range []float64{1.5, 2.35} {
			y0, y1 := cy+sy*.94-.16, cy+sy*.94+.16
			m.Box(x0, y0, zb, x0+.25, y1, 1.82, stone, stone)
			m.SetMat(MatSlate)
			m.Pyramid(x0-.01, y0-.01, x0+.26, y1+.01, 1.82, .2, lead)
			m.SetMat(MatCut)
			if sy < 0 {
				continue
			}
			w := wyA60(m, y1)
			w.win(dark, trim, x0+.125, 1.15, 1.72, .11, 2, true)
			w.win(glass, trim, x0+.125, .3, .8, .09, 1, true)
			w.rect(trim, x0, x0+.25, .9, .93)
			w.rect(trim, x0, x0+.25, 1.78, 1.82)
			if x0 > 2 {
				wx := wxA60(m, x0+.25)
				wx.win(dark, trim, cy+sy*.94, 1.15, 1.72, .11, 2, true)
				wx.rect(trim, y0, y1, 1.78, 1.82)
			}
		}
	}

	// 서쪽 정면 덩이: 포털 단, 장미창 단, 왕들의 회랑
	const fx0, fx1, fw = 4.0, 4.55, .82
	m.Box(fx0, cy-fw, zb, fx1, cy+fw, 2.0, stone, stone)
	wf := wxA60(m, fx1)
	// 장미창 단: 첨두 아치 안의 큰 장미창, 탑 밑동의 열린 쌍 첨두창
	wf.arch(trim, cy, 1.0, 1.76, .58, true)
	wf.arch(stone.Scale(.9), cy, 1.02, 1.72, .52, true)
	wf.rose(glass, trim, cy, 1.36, .21, 12)
	for _, s := range []float64{-1, 1} {
		wf.win(dark, trim, cy+s*.56, 1.08, 1.68, .26, 2, true)
		wf.disc(trim, cy+s*.56, 1.52, .05, 8)
	}
	// 포털 셋: 깊은 첨두 아치와 박공 덮개, 팀파눔 자리의 작은 장미창
	portal := func(s, wd, h, gh float64) {
		wf.box(stone, stone, s-wd/2, s+wd/2, zb, h, 0, .16)
		wf.gablet(stone, stone.Scale(.92), s, wd+.06, h, gh, 0, .17)
		wp := wf
		wp.o = wp.o.Add(wf.n.Mul(.16))
		wp.arch(trim, s, zb, h-.02, wd*.86, true)
		wp.arch(dark, s, zb, h-.06, wd*.7, true)
		wp.rect(door, s-wd*.26, s+wd*.26, zb, h*.5)
		wp.rect(trim, s-.012, s+.012, zb, h*.5)
		wp.disc(glass, s, h*.66, wd*.14, 8)
		wg := wf
		wg.o = wg.o.Add(wf.n.Mul(.17))
		wg.disc(trim, s, h+gh*.36, gh*.14, 6)
	}
	portal(cy, .46, .84, .42)
	portal(cy-.55, .4, .72, .32)
	portal(cy+.55, .4, .72, .32)
	// 포털 사이와 모서리의 버팀기둥(감실과 소첨탑)
	for _, d := range []float64{-.8, -.28, .28, .8} {
		s := cy + d
		wf.box(stone, trim, s-.055, s+.055, zb, 1.72, 0, .1)
		wb := wf
		wb.o = wb.o.Add(wf.n.Mul(.1))
		wb.arch(dark, s, 1.2, 1.5, .06, true)
		wb.rect(statue, s-.012, s+.012, 1.21, 1.4)
		wb.rect(trim, s-.055, s+.055, .98, 1.02)
		pinA60(m, fx1+.05, s, 1.72, .09, .34, trim)
	}
	// 왕들의 회랑: 감실마다 선 임금 상
	wf.box(trim, trim, cy-fw, cy+fw, 1.74, 2.04, 0, .04)
	wk := wxA60(m, fx1+.04)
	for i := 0; i < 21; i++ {
		s := cy - fw + .04 + (2*fw-.08)*(float64(i)+.5)/21
		wk.arch(dark, s, 1.78, 1.99, .052, true)
		wk.rect(statue, s-.012, s+.012, 1.79, 1.93)
	}
	wk.gablet(trim, trim, cy, .2, 2.04, .14, -.04, 0)
	// 정면 덩이의 옆면(+y 쪽)
	ws := wyA60(m, cy+fw)
	ws.win(dark, trim, 4.275, 1.08, 1.68, .22, 2, true)
	ws.win(glass, trim, 4.275, .3, .8, .14, 2, true)
	ws.rect(trim, fx0, fx1, .96, 1.0)
	ws.box(stone, trim, fx0, fx0+.09, zb, 1.72, 0, .09)
	ws.box(stone, trim, fx1-.09, fx1, zb, 1.72, 0, .09)
	ws.box(trim, trim, fx0, fx1, 1.74, 2.04, 0, .04)
	wsk := wyA60(m, cy+fw+.04)
	for i := 0; i < 7; i++ {
		s := fx0 + .03 + (fx1-fx0-.06)*(float64(i)+.5)/7
		wsk.arch(dark, s, 1.78, 1.99, .052, true)
		wsk.rect(statue, s-.012, s+.012, 1.79, 1.93)
	}
	// 탑 사이로 보이는 본랑 박공
	m.Box(fx0, cy-hw, 2.0, fx0+.3, cy+hw, hC+.42, stone, stone)
	gableA60(m, true, fx0-.02, cy-hw, fx0+.3, cy+hw, hC, hR, 0, lead, stone, MatSlate)
	crossA60(m, fx0+.3, cy, ridge, .16, false, trim)

	// 쌍탑: 높고 가는 열린 첨두창의 팔각 몸통과 네 모서리의 열린 소탑, 평평한 꼭대기
	m.Begin(2)
	for _, s := range []float64{-1, 1} {
		tx, ty := fx0+.275, cy+s*.55
		m.Box(tx-.27, ty-.27, 2.0, tx+.27, ty+.27, 2.1, trim, trim)
		loftA60(m, tx, ty, 8, 0, stone, true, [2]float64{2.1, .25}, [2]float64{3.2, .25})
		loftA60(m, tx, ty, 8, 0, trim, true, [2]float64{3.16, .265}, [2]float64{3.26, .265})
		for _, w := range polyWallsA60(m, tx, ty, .25, 8, 0) {
			if w.vis() {
				w.win(dark, trim, w.l/2, 2.18, 3.08, w.l*.62, 2, true)
				w.rect(trim, 0, w.l, 2.62, 2.65)
			}
		}
		for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			px, py := tx+c[0]*.2, ty+c[1]*.2
			loftA60(m, px, py, 8, 0, stone, false, [2]float64{2.1, .075}, [2]float64{3.0, .075})
			loftA60(m, px, py, 8, 0, trim, false, [2]float64{3.0, .09}, [2]float64{3.36, 0})
			for _, w := range polyWallsA60(m, px, py, .075, 8, 0) {
				if w.vis() {
					w.rect(dark, w.l*.2, w.l*.8, 2.2, 2.52)
					w.rect(dark, w.l*.2, w.l*.8, 2.62, 2.94)
				}
			}
		}
	}
	// 처마 난간의 작은 성가퀴와 소첨탑, 포털 문설주의 조각상, 왕들의 회랑 위 소첨탑
	m.SetMat(MatCut)
	wcn := wyA60(m, cy+hw)
	for _, q := range [][3]float64{{ex, 1.75, 3}, {2.35, 4.0, 6}} {
		bw := (q[1] - q[0]) / q[2]
		for i := 0; i <= int(q[2]); i++ {
			x := math.Min(math.Max(q[0]+bw*float64(i), q[0]+.03), q[1]-.03)
			pinA60(m, x, cy+hw+.012, hC+.045, .04, .15, trim)
		}
		for x := q[0] + .06; x < q[1]-.04; x += .1 {
			wcn.box(trim, trim, x-.022, x+.022, hC+.045, hC+.085, 0, .025)
		}
	}
	wjs := wxA60(m, fx1+.16)
	for _, q := range [][2]float64{{cy, .46}, {cy - .55, .4}, {cy + .55, .4}} {
		for _, sd := range []float64{-1, 1} {
			wjs.rect(statue, q[0]+sd*q[1]*.4-.012, q[0]+sd*q[1]*.4+.012, zb+.14, zb+.34)
		}
	}
	for i := 0; i < 4; i++ {
		pinA60(m, fx1+.02, cy-.21+.14*float64(i), 2.04, .04, .14, trim)
	}
	for _, x := range []float64{1.78, 2.32} {
		pinA60(m, x, cy+1.06, hC+.05, .05, .2, trim)
	}
	m.Begin(3)
	m.Flag(4.7, cy+1.1, zb, 1.0, pc)
	swapXYA60(m)
	m0.Append(m)
}

// shellA60: 지붕 없는 폐허의 네 벽(두께 t)
func shellA60(m *Mesh, x0, y0, x1, y1, z0, z1, t float64, c RGB) {
	m.Box(x0, y0, z0, x1, y0+t, z1, c, c.Scale(1.06))
	m.Box(x0, y0, z0, x0+t, y1, z1, c, c.Scale(1.06))
	m.Box(x0, y1-t, z0, x1, y1, z1, c, c.Scale(1.06))
	m.Box(x1-t, y0, z0, x1, y1, z1, c, c.Scale(1.06))
}

// gableSlabA60: 벽 위에 선 삼각 박공 벽(두께 t만큼 안쪽으로). s0~s1 폭, z0에서 h만큼 솟는다
func (w wallA60) gableSlabA60(c RGB, s0, s1, z0, h, t float64) {
	defer w.m.primBegin().primEnd()
	sm := (s0 + s1) / 2
	a, b, p := w.p(s0, z0, 0), w.p(s1, z0, 0), w.p(sm, z0+h, 0)
	a2, b2, p2 := w.p(s0, z0, -t), w.p(s1, z0, -t), w.p(sm, z0+h, -t)
	w.m.Face(c, a, b, p)
	w.m.Face(c, a2, b2, p2)
	w.m.Face(c.Scale(1.06), a, a2, p2, p)
	w.m.Face(c.Scale(1.06), b, b2, p2, p)
}

// ---- 켈트: 캐셜의 바위 ----

// celtsWonderA60: 캐셜의 바위(성 패트릭의 바위).
// 근거: 석회암 바위 언덕 위를 두른 담, 지붕이 사라진 13세기 십자형 고딕 대성당(가는 첨두창, 교차부 탑, 서쪽 끝의 주교 탑집),
// 북쪽 트랜셉트 모서리의 12세기 둥근 탑(약 28m, 원뿔 지붕), 성가대석과 남쪽 트랜셉트 사이에 낀 사암빛 코맥 경당(쌍탑, 가파른 돌 지붕, 여러 단의 맹아치),
// 남쪽 입구의 성가대 사제관(슬레이트 지붕)과 성 패트릭 십자가. 동쪽이 +x, 남쪽이 +y.
func celtsWonderA60(m *Mesh, civ *CivData, pc RGB) {
	lime, limeD := hexc(0xaeaca0), hexc(0x8f8d82)
	sand, sandD := hexc(0xc9aa76), hexc(0x9c8052)
	dark := hexc(0x1f1d1c)
	grass := hexc(0x7fa052)
	const zp = .45 // 언덕 위 평지 높이

	// 풀밭과 바위 언덕
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .04, hexc(0x789650), hexc(0x82a25a))
	const nr = 22
	var bot, mid, top [nr]V3
	for i := 0; i < nr; i++ {
		a := 2 * math.Pi * float64(i) / nr
		r := 2.2 + .1*math.Sin(float64(i)*2.4) + .06*math.Cos(float64(i)*5.1)
		c, s := math.Cos(a), math.Sin(a)
		bot[i] = v3(2.5+r*c, 2.5+r*s, .04)
		mid[i] = v3(2.5+r*.93*c, 2.5+r*.93*s, .28+.05*math.Sin(float64(i)*1.7))
		top[i] = v3(2.5+r*.87*c, 2.5+r*.87*s, zp)
	}
	for i := 0; i < nr; i++ {
		j := (i + 1) % nr
		m.SetMat(MatRock)
		m.Face(hexc(0x8e8c80).Scale(1-.06*float64(i%3)), bot[i], bot[j], mid[j], mid[i])
		m.Face(hexc(0x9c9a8c).Scale(1-.05*float64(i%2)), mid[i], mid[j], top[j], top[i])
		m.SetMat(MatGround)
		m.Face(grass.Scale(1-.03*float64(i%2)), top[i], top[j], v3(2.5, 2.5, zp))
	}
	// 언덕 위를 두른 담
	m.Begin(1)
	m.SetMat(MatStone)
	for i := 0; i < nr; i++ {
		j := (i + 1) % nr
		p0, p1 := lerp3(v3(2.5, 2.5, 0), v3(top[i].X, top[i].Y, 0), .975), lerp3(v3(2.5, 2.5, 0), v3(top[j].X, top[j].Y, 0), .975)
		w := wallA60{m, p0, p1.Sub(p0).Norm(), top[i].Add(top[j]).Mul(.5).Sub(v3(2.5, 2.5, zp)).Norm(), p1.Sub(p0).Len()}
		w.box(limeD, lime, 0, w.l, zp, zp+.2, -.05, 0)
	}

	// 대성당(지붕 없음): 성가대석·교차부·트랜셉트·짧은 본랑
	const yN, yS = 1.98, 2.55
	const xW, xN, xC0, xC1, xE = .95, 1.5, 2.1, 2.67, 4.1
	const yTN, yTS = 1.25, 3.28
	const zw, zg, t = zp + .85, .45, .07 // 벽 꼭대기, 박공 높이, 벽 두께
	m.SetMat(MatStone)
	shellA60(m, xC1, yN, xE, yS, zp, zw, t, lime)
	shellA60(m, xN, yN, xC0, yS, zp, zw, t, lime)
	shellA60(m, xC0, yTN, xC1, yN, zp, zw, t, lime)
	shellA60(m, xC0, yS, xC1, yTS, zp, zw, t, lime)
	// 동쪽 박공과 세 쪽 첨두창
	we := wxA60(m, xE)
	we.gableSlabA60(lime, yN, yS, zw, zg, t)
	for _, d := range []float64{-.13, 0, .13} {
		we.arch(dark, (yN+yS)/2+d, zp+.22, zp+.78-math.Abs(d)*.6, .06, true)
	}
	we.arch(dark, (yN+yS)/2, zw+.08, zw+.26, .05, true)
	we.butt(lime, yN+.04, .08, zp, zp+.7, .07)
	we.butt(lime, yS-.04, .08, zp, zp+.7, .07)
	// 성가대석 남벽의 첨두창 줄
	wsS := wyA60(m, yS)
	for i := 0; i < 6; i++ {
		wsS.arch(dark, xC1+.14+.22*float64(i), zp+.3, zp+.72, .05, true)
	}
	for i := 0; i < 2; i++ {
		wsS.arch(dark, xN+.16+.3*float64(i), zp+.38, zp+.72, .05, true)
	}
	// 남쪽 트랜셉트: 박공, 세 쪽 첨두창, 모서리 소탑
	wtS := wyA60(m, yTS)
	wtS.gableSlabA60(lime, xC0, xC1, zw, zg, t)
	for _, d := range []float64{-.14, 0, .14} {
		wtS.arch(dark, (xC0+xC1)/2+d, zp+.2, zp+.76-math.Abs(d)*.5, .065, true)
	}
	wtS.disc(dark, (xC0+xC1)/2-.09, zw+.1, .03, 6)
	wtS.disc(dark, (xC0+xC1)/2+.09, zw+.1, .03, 6)
	for _, x := range []float64{xC0, xC1} {
		m.Box(x-.06, yTS-.06, zp, x+.06, yTS+.06, zw+.3, lime, lime)
		m.Pyramid(x-.06, yTS-.06, x+.06, yTS+.06, zw+.3, .14, limeD)
	}
	wtE := wxA60(m, xC1)
	for _, y := range []float64{yS + .25, yS + .5} {
		wtE.arch(dark, y, zp+.3, zp+.7, .05, true)
	}
	// 북쪽 트랜셉트 박공(뒤쪽)
	wyA60(m, yTN+t).gableSlabA60(lime, xC0, xC1, zw, zg, t)
	wtE.arch(dark, yTN+.3, zp+.3, zp+.7, .05, true)
	// 본랑 남쪽 포치
	m.Box(xN+.18, yS, zp, xN+.42, yS+.22, zp+.4, lime, lime)
	gableA60(m, false, xN+.18, yS, xN+.42, yS+.22, zp+.4, .14, .01, limeD, lime, MatStone)
	wyA60(m, yS+.22).arch(dark, xN+.3, zp, zp+.32, .12, true)

	// 교차부 탑과 서쪽 끝의 주교 탑집(아일랜드식 계단 총안)
	m.Begin(2)
	m.Box(xC0, yN, zp, xC1, yS, zp+1.75, lime, lime.Scale(.9))
	m.Crenel(xC0, yN, xC1, yS, zp+1.75, .06, lime)
	for i, w := range []wallA60{wxA60(m, xC1), wyA60(m, yS)} {
		c0 := []float64{(yN + yS) / 2, (xC0 + xC1) / 2}[i]
		w.rect(limeD, c0-.285, c0+.285, zp+1.3, zp+1.33)
		w.rect(limeD, c0-.285, c0+.285, zp+1.68, zp+1.71)
		for _, d := range []float64{-.1, .1} {
			w.arch(dark, c0+d, zp+1.4, zp+1.62, .05, true)
		}
		// 사라진 지붕이 닿던 자국
		w.poly(limeD, [][2]float64{{c0 - .25, zw}, {c0 - .22, zw}, {c0, zw + zg}, {c0, zw + zg + .04}})
		w.poly(limeD, [][2]float64{{c0 + .25, zw}, {c0 + .22, zw}, {c0, zw + zg}, {c0, zw + zg + .04}})
	}
	m.Box(xW, yN-.04, zp, xN, yS+.06, zp+1.5, lime, lime.Scale(.9))
	m.Crenel(xW, yN-.04, xN, yS+.06, zp+1.5, .07, lime)
	m.Box(xW, yS-.12, zp+1.5, xW+.18, yS+.06, zp+1.72, lime, lime)
	wth := wyA60(m, yS+.06)
	for _, q := range [][2]float64{{xW + .15, .3}, {xW + .38, .62}, {xW + .2, .95}, {xW + .4, 1.22}} {
		wth.rect(dark, q[0]-.015, q[0]+.015, zp+q[1], zp+q[1]+.14)
	}
	wxA60(m, xN).rect(dark, yS-.02, yS+.01, zp+1.05, zp+1.2)

	// 둥근 탑: 위로 갈수록 가늘고, 원뿔 돌 지붕 아래 사방으로 창
	const rx, ry = 2.82, 1.2
	m.Frustum(rx, ry, zp, 2.0, .14, .105, 12, lime)
	m.Cone(rx, ry, zp+2.0, .26, .12, 12, limeD)
	for i, w := range polyWallsA60(m, rx, ry, .112, 8, 0) {
		if w.vis() {
			w.rect(dark, w.l/2-.016, w.l/2+.016, zp+1.78, zp+1.92)
			if i == 1 {
				wd := w
				wd.o = wd.o.Add(w.n.Mul(.022))
				wd.arch(dark, w.l/2, zp+.3, zp+.5, .05, false)
				wd.rect(dark, w.l/2-.012, w.l/2+.012, zp+1.1, zp+1.2)
			}
		}
	}

	// 코맥 경당: 사암 벽의 맹아치 단, 가파른 돌 지붕, 본랑과 제단부 사이의 쌍탑
	const kx0, kx1, ky0, ky1 = 2.8, 3.5, 2.75, 3.2
	m.Begin(2)
	m.SetMat(MatCut)
	m.Box(kx0, ky0, zp, kx1, ky1, zp+.52, sand, sand)
	gableA60(m, true, kx0, ky0, kx1, ky1, zp+.52, .5, .015, sand.Scale(.88), sand, MatCut)
	m.Box(kx1, ky0+.09, zp, kx1+.36, ky1-.09, zp+.42, sand, sand)
	gableA60(m, true, kx1, ky0+.09, kx1+.36, ky1-.09, zp+.42, .36, .015, sand.Scale(.88), sand, MatCut)
	m.Box(kx1+.36, ky0+.16, zp, kx1+.46, ky1-.16, zp+.34, sand, sand.Scale(.88))
	wk := wyA60(m, ky1)
	wk.rect(sandD, kx0, kx1, zp+.27, zp+.29)
	wk.rect(sandD, kx0, kx1, zp+.5, zp+.52)
	for i := 0; i < 5; i++ {
		wk.arch(sandD, kx0+.2+.105*float64(i), zp+.06, zp+.25, .075, false)
	}
	for i := 0; i < 8; i++ {
		wk.arch(sandD, kx0+.045+.073*float64(i), zp+.31, zp+.47, .05, false)
	}
	wk.arch(sandD.Scale(.8), kx0+.09, zp, zp+.26, .13, false)
	wk.arch(dark, kx0+.09, zp, zp+.22, .085, false)
	wkc := wyA60(m, ky1-.09)
	for i := 0; i < 4; i++ {
		wkc.arch(sandD, kx1+.06+.08*float64(i), zp+.1, zp+.3, .055, false)
	}
	wkc.rect(sandD, kx1, kx1+.36, zp+.39, zp+.42)
	wke := wxA60(m, kx1+.36)
	wke.arch(dark, ky0+.12, zp+.14, zp+.3, .035, false)
	wke.arch(dark, ky1-.12, zp+.14, zp+.3, .035, false)
	wke.disc(dark, (ky0+ky1)/2, zp+.52, .028, 6)
	wxA60(m, kx1+.46).arch(dark, (ky0+ky1)/2, zp+.1, zp+.26, .035, false)
	for k, y0 := range []float64{ky0 - .18, ky1} {
		h := []float64{1.22, 1.12}[k]
		m.Box(kx1-.13, y0, zp, kx1+.05, y0+.18, zp+h, sand, sand.Scale(.9))
		if k == 0 {
			m.Pyramid(kx1-.14, y0-.01, kx1+.06, y0+.19, zp+h, .22, sand.Scale(.85))
		} else {
			m.Box(kx1-.14, y0-.01, zp+h, kx1+.06, y0+.19, zp+h+.05, sandD, sand)
		}
		for _, w := range []wallA60{wxA60(m, kx1+.05), wyA60(m, y0+.18)} {
			c0 := ternF(w.n.X > .5, y0+.09, kx1-.04)
			for z := .2; z < h-.05; z += .17 {
				w.rect(sandD, c0-.09, c0+.09, zp+z, zp+z+.02)
			}
			w.arch(dark, c0, zp+h-.14, zp+h-.03, .04, false)
			w.arch(dark, c0, zp+.6, zp+.7, .03, false)
		}
	}

	// 성가대 사제관과 기숙사(남쪽 입구), 성 패트릭 십자가
	m.SetMat(MatStone)
	slate := hexc(0x596068)
	m.Box(1.45, 3.42, zp, 2.35, 3.74, zp+.5, lime, lime)
	gableA60(m, true, 1.45, 3.42, 2.35, 3.74, zp+.5, .24, .03, slate, lime, MatSlate)
	m.Box(2.35, 3.48, zp, 2.7, 3.72, zp+.36, lime, lime)
	gableA60(m, true, 2.35, 3.48, 2.7, 3.72, zp+.36, .18, .03, slate, lime, MatSlate)
	m.Box(1.5, 3.5, zp+.5, 1.58, 3.58, zp+.86, limeD, limeD)
	wh := wyA60(m, 3.74)
	for i := 0; i < 4; i++ {
		x := 1.58 + .2*float64(i)
		wh.rect(dark, x-.025, x+.025, zp+.28, zp+.42)
		if i != 1 {
			wh.rect(dark, x-.02, x+.02, zp+.08, zp+.18)
		}
	}
	wh.arch(dark, 1.78, zp, zp+.22, .09, true)
	wyA60(m, 3.72).arch(dark, 2.52, zp, zp+.24, .12, false)
	wxA60(m, 2.7).rect(dark, 3.57, 3.63, zp+.12, zp+.24)
	m.Begin(3)
	m.SetMat(MatCut)
	m.Box(2.98, 3.5, zp, 3.12, 3.62, zp+.08, limeD, lime)
	crossA60(m, 3.05, 3.56, zp+.08, .34, true, lime)
	// 묘지의 켈트 십자가들
	for _, q := range [][2]float64{{3.7, 3.45}, {3.95, 3.1}, {3.4, 3.72}, {4.05, 2.8}, {1.2, 3.1}, {1.05, 2.9}} {
		crossA60(m, q[0], q[1], zp, .2, true, limeD)
		m.Sphere(q[0], q[1], zp+.2*.63, .028, 5, limeD)
	}
	// 벽 위의 아일랜드식 총안, 비탈의 바위 덩이, 담의 문기둥
	m.Begin(2)
	m.SetMat(MatStone)
	m.Crenel(xC1, yN, xE-t, yS, zw, .05, lime)
	m.Crenel(xC0, yS, xC1, yTS-t, zw, .05, lime)
	m.Crenel(xN, yN, xC0, yS, zw, .05, lime)
	m.SetMat(MatRock)
	for i := 0; i < 9; i++ {
		a := .3 + float64(i)*.72
		r := 2.05 + .1*math.Sin(float64(i)*3.1)
		m.Sphere(2.5+r*math.Cos(a), 2.5+r*math.Sin(a), .16+.03*float64(i%3), .11+.02*float64(i%2), 5, hexc(0x96948a).Scale(1-.05*float64(i%3)))
	}
	m.SetMat(MatStone)
	for _, x := range []float64{2.78, 2.95} {
		m.Box(x-.035, 3.86, zp, x+.035, 3.93, zp+.32, limeD, lime)
	}
	m.Flag(xW+.09, yS-.03, zp+1.72, .5, pc)
}

// ---- 튜턴: 마리아 라흐 수도원 ----

// lombardA60: 롬바르드 띠(처마 밑 작은 아치 줄)
func (w wallA60) lombardA60(c RGB, s0, s1, z float64, n int) {
	w.rect(c, s0, s1, z-.022, z)
	d := (s1 - s0) / float64(n)
	for i := 0; i < n; i++ {
		s := s0 + d*(float64(i)+.5)
		w.rect(c, s-d*.18, s+d*.18, z-.055, z-.022)
	}
}

// rhenishHelmA60: 라인 지방 마름모 지붕(네 박공 위에 마름모 네 면). 반폭 a, 박공 높이 g, 꼭대기는 2g
func rhenishHelmA60(m *Mesh, cx, cy, z0, a, g float64, roof, wall RGB) {
	defer m.primBegin().primEnd()
	ap := v3(cx, cy, z0+2*g)
	om := m.M
	for k := 0; k < 4; k++ {
		c, s := math.Cos(float64(k)*math.Pi/2), math.Sin(float64(k)*math.Pi/2)
		// 이 면의 박공 꼭대기와 양 모서리
		pk := v3(cx+c*a, cy+s*a, z0+g)
		c0 := v3(cx+c*a+s*a, cy+s*a-c*a, z0)
		c1 := v3(cx+c*a-s*a, cy+s*a+c*a, z0)
		m.Face(wall, c0, c1, pk)
		// 모서리 c1에서 다음 면의 박공 꼭대기로 가는 마름모
		pn := v3(cx-s*a, cy+c*a, z0+g)
		m.SetMat(MatSlate)
		m.Face(roof.Scale(1-.05*float64(k%2)), c1, pk, ap, pn)
		m.SetMat(om)
	}
}

// teutonsWonderA60: 마리아 라흐 수도원 성당.
// 근거: 탑 여섯 — 서쪽은 굵은 사각 중앙 탑(마름모 지붕, 추정)과 양옆의 둥근 계단탑, 동쪽은 낮고 넓은 팔각 교차부 탑과 양옆의 가는 사각 탑.
// 양쪽에 제단부가 있는 이중 성가대 바실리카, 서쪽 제단부 앞의 '낙원'(파라디지움: 열린 아케이드 세 날개가 둘러싼 안뜰과 사자 샘).
// 누런 응회암 벽에 검은 현무암 벽기둥과 롬바르드 띠, 짙은 슬레이트 지붕. 서쪽이 +x, 북쪽이 +y.
func teutonsWonderA60(m *Mesh, civ *CivData, pc RGB) {
	tuff, tuffL := hexc(0xd9bf86), hexc(0xe6d6aa)
	bas := hexc(0x5e5a5c) // 현무암 벽기둥·띠
	slate := hexc(0x4c525e)
	dark := hexc(0x1e1c1e)
	const cy, zb = 2.5, 0.05
	const hw, aw = .3, .62
	const hA, hL, hC, hR = .6, .8, 1.15, .36

	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0x7c9856), hexc(0x86a45e))
	m.SetMat(MatFlat)
	flatA60(m, hexc(0xcbbf9c), 4.72, cy-.2, 4.9, cy+.2, zb+.004)
	flatA60(m, hexc(0xcbbf9c), 3.9, cy-.48, 4.5, cy+.48, zb+.004)

	// 벽 한 구간: 양 끝과 사이의 현무암 벽기둥, 처마 밑 롬바르드 띠, 반원 아치 창
	bay := func(w wallA60, s0, s1, z0, z1 float64, n int, wz0, wz1, wd float64) {
		d := (s1 - s0) / float64(n)
		for i := 0; i <= n; i++ {
			s := s0 + d*float64(i)
			s = math.Min(math.Max(s, s0+.016), s1-.016)
			w.rect(bas, s-.016, s+.016, z0, z1)
		}
		w.lombardA60(bas, s0, s1, z1, n*4)
		for i := 0; i < n; i++ {
			s := s0 + d*(float64(i)+.5)
			if wd > 0 {
				w.arch(tuffL, s, wz0-.015, wz1+.02, wd+.04, false)
				w.arch(dark, s, wz0, wz1, wd, false)
			}
		}
	}

	m.Begin(1)
	m.SetMat(MatCut)
	// 동쪽 제단부와 성가대석
	const ax = .78
	m.Box(ax, cy-hw, zb, 1.0, cy+hw, hC, tuff, tuff)
	gableA60(m, true, ax, cy-hw, 1.0, cy+hw, hC, hR, 0, slate, tuff, MatSlate)
	for i, w := range apseA60(m, ax, cy, hw, zb, .95, math.Pi, 7, tuff) {
		if i >= 4 {
			bay(w, 0, w.l, zb, .95, 1, .4, .72, .06)
		}
	}
	m.SetMat(MatSlate)
	apseRoofA60(m, ax, cy, hw+.02, .95, .3, math.Pi, 7, slate)
	m.SetMat(MatCut)

	// 동쪽 트랜셉트
	m.Box(1.0, cy-.95, zb, 1.6, cy+.95, hC, tuff, tuff)
	gableA60(m, false, 1.0, cy-.95, 1.6, cy+.95, hC, hR, .02, slate, tuff, MatSlate)
	wt := wyA60(m, cy+.95)
	bay(wt, 1.0, 1.6, zb, hC, 2, .62, .95, .07)
	wt.arch(dark, 1.3, hC+.08, hC+.22, .05, false)
	wt.arch(dark, 1.3, zb, .34, .12, false)
	bay(wxA60(m, 1.6), cy+aw, cy+.95, zb, hC, 1, .62, .95, .07)

	// 본랑과 측랑
	basilicaA60(m, 1.6, 3.2, cy, hw, aw, zb, hA, hL, hC, hR, tuff, slate, MatSlate)
	bay(wyA60(m, cy+aw), 1.6, 3.2, zb, hA, 5, .26, .46, .07)
	bay(wyA60(m, cy+hw), 1.6, 3.2, hL, hC, 5, hL+.08, hC-.1, .07)

	// 서쪽 트랜셉트와 서쪽 제단부
	m.Box(3.2, cy-.75, zb, 3.75, cy+.75, hC, tuff, tuff)
	gableA60(m, false, 3.2, cy-.75, 3.75, cy+.75, hC, hR, .02, slate, tuff, MatSlate)
	bay(wyA60(m, cy+.75), 3.2, 3.75, zb, hC, 2, .62, .95, .07)
	wwx := wxA60(m, 3.75)
	bay(wwx, cy+.36, cy+.75, zb, hC, 1, .62, .95, .07)
	bay(wwx, cy-.75, cy-.36, zb, hC, 1, .62, .95, .07)
	for i, w := range apseA60(m, 3.75, cy, .36, zb, 1.0, 0, 7, tuff) {
		if w.vis() {
			wz := ternF(i%2 == 1, .08, 0)
			bay(w, 0, w.l, zb, 1.0, 1, .42+wz, .8, wz/.08*.07)
		}
	}
	m.SetMat(MatSlate)
	apseRoofA60(m, 3.75, cy, .38, 1.0, .32, 0, 7, slate)
	m.SetMat(MatCut)

	// 탑의 한 층: 벽기둥 틀, 롬바르드 띠, 쌍 아치 울림창
	storey := func(w wallA60, s0, s1, z0, z1 float64, open int) {
		w.rect(bas, s0, s0+.03, z0, z1)
		w.rect(bas, s1-.03, s1, z0, z1)
		w.lombardA60(bas, s0, s1, z1, int((s1-s0)/.05))
		d := (s1 - s0 - .06) / float64(open)
		for i := 0; i < open; i++ {
			s := s0 + .03 + d*(float64(i)+.5)
			zt := z1 - .09
			w.arch(tuffL, s, z0+.05, zt+.02, d*.86, false)
			w.arch(dark, s-d*.19, z0+.07, zt-.03, d*.3, false)
			w.arch(dark, s+d*.19, z0+.07, zt-.03, d*.3, false)
		}
	}

	m.Begin(2)
	// 동쪽 사각 탑 둘(성가대석과 트랜셉트 사이)
	for _, s := range []float64{-1, 1} {
		x0, y0 := ax, cy+s*.41-.11
		if s > 0 {
			y0 = cy + hw
		} else {
			y0 = cy - hw - .22
		}
		m.Box(x0, y0, zb, x0+.22, y0+.22, 2.6, tuff, tuff)
		m.SetMat(MatSlate)
		m.Pyramid(x0-.015, y0-.015, x0+.235, y0+.235, 2.6, .5, slate)
		m.SetMat(MatCut)
		for _, w := range []wallA60{wxA60(m, x0+.22), wyA60(m, y0+.22)} {
			c0 := ternF(w.n.X > .5, y0+.11, x0+.11)
			for k := 0; k < 4; k++ {
				z0 := 1.2 + .35*float64(k)
				storey(w, c0-.11, c0+.11, z0, z0+.35, ternInt(k > 1, 1, 0))
			}
			w.rect(bas, c0-.11, c0-.08, zb, 1.2)
			w.rect(bas, c0+.08, c0+.11, zb, 1.2)
		}
	}
	// 팔각 교차부 탑: 낮고 넓다. 창 띠와 낮은 팔모 지붕
	const ox = 1.3
	loftA60(m, ox, cy, 8, 0, tuff, false, [2]float64{hC, .36}, [2]float64{2.02, .36})
	m.SetMat(MatSlate)
	loftA60(m, ox, cy, 8, 0, slate, false, [2]float64{2.02, .385}, [2]float64{2.42, 0})
	m.SetMat(MatCut)
	for _, w := range polyWallsA60(m, ox, cy, .36, 8, 0) {
		if w.vis() {
			storey(w, 0, w.l, hC+.42, 2.02, 2)
			w.rect(bas, 0, w.l, hC+.4, hC+.43)
		}
	}
	// 서쪽 중앙 탑: 두 층 아케이드와 마름모 지붕
	const wx0, wth = 3.475, .29
	m.Box(wx0-wth, cy-wth, hC-.1, wx0+wth, cy+wth, 2.72, tuff, tuff)
	for _, w := range []wallA60{wxA60(m, wx0+wth), wyA60(m, cy+wth)} {
		c0 := ternF(w.n.X > .5, cy, wx0)
		storey(w, c0-wth, c0+wth, 1.52, 2.1, 0)
		storey(w, c0-wth, c0+wth, 2.1, 2.42, 3)
		storey(w, c0-wth, c0+wth, 2.42, 2.72, 3)
		w.arch(dark, c0, 1.72, 1.98, .07, false)
	}
	rhenishHelmA60(m, wx0, cy, 2.72, wth+.012, .33, slate, tuff)
	for _, w := range []wallA60{wxA60(m, wx0+wth+.012), wyA60(m, cy+wth+.012)} {
		c0 := ternF(w.n.X > .5, cy, wx0)
		w.arch(dark, c0-.05, 2.76, 2.9, .035, false)
		w.arch(dark, c0+.05, 2.76, 2.9, .035, false)
	}
	m.SetMat(MatMetal)
	m.Rod(v3(wx0, cy, 3.36), v3(wx0, cy, 3.56), .008, .006, 4, cGold)
	m.Sphere(wx0, cy, 3.4, .022, 5, cGold)
	m.SetMat(MatCut)
	// 서쪽 둥근 탑 둘: 띠로 나눈 원통과 원뿔 지붕
	for _, s := range []float64{-1, 1} {
		rx, ry := wx0, cy+s*.86
		m.Cylinder(rx, ry, zb, 2.3-zb, .13, 12, tuff)
		for _, z := range []float64{.75, 1.15, 1.55, 1.95, 2.27} {
			m.Cylinder(rx, ry, z, .035, .138, 12, bas)
		}
		m.SetMat(MatSlate)
		m.Cone(rx, ry, 2.3, .52, .15, 12, slate)
		m.SetMat(MatCut)
		for _, w := range polyWallsA60(m, rx, ry, .132, 8, 0) {
			if w.vis() {
				w.arch(dark, w.l/2-.022, 2.02, 2.2, .03, false)
				w.arch(dark, w.l/2+.022, 2.02, 2.2, .03, false)
				w.arch(dark, w.l/2, 1.66, 1.82, .03, false)
			}
		}
	}

	// 낙원(파라디지움): 안뜰을 둘러싼 세 날개의 열린 아케이드, 가운데 박공 문, 사자 샘
	m.Begin(1)
	const px0, px1, pw, ph = 3.8, 4.72, .7, .4
	m.Box(4.5, cy-pw, zb, px1, cy+pw, ph, tuff, tuff)
	m.Box(px0, cy+pw-.22, zb, 4.5, cy+pw, ph, tuff, tuff)
	m.Box(px0, cy-pw, zb, 4.5, cy-pw+.22, ph, tuff, tuff)
	gableA60(m, false, 4.5, cy-pw, px1, cy+pw, ph, .13, .02, slate, tuff, MatSlate)
	gableA60(m, true, px0, cy+pw-.22, 4.52, cy+pw, ph, .13, .02, slate, tuff, MatSlate)
	gableA60(m, true, px0, cy-pw, 4.52, cy-pw+.22, ph, .13, .02, slate, tuff, MatSlate)
	arc := func(w wallA60, s0, s1 float64, n int) {
		d := (s1 - s0) / float64(n)
		for i := 0; i < n; i++ {
			s := s0 + d*(float64(i)+.5)
			w.arch(dark, s, .12, .33, d*.7, false)
			w.rect(tuffL, s-.008, s+.008, .12, .25)
		}
		w.rect(bas, s0, s1, .095, .12)
		w.rect(bas, s0, s1, ph-.025, ph)
	}
	wpx := wxA60(m, px1)
	arc(wpx, cy-pw+.04, cy-.2, 4)
	arc(wpx, cy+.2, cy+pw-.04, 4)
	arc(wyA60(m, cy+pw), px0+.04, px1-.04, 8)
	arc(wyA60(m, cy-pw+.22), px0+.04, 4.5, 6)
	arc(wxA60(m, 4.5), cy-pw+.24, cy+pw-.24, 0)
	// 가운데 문: 앞으로 나온 박공과 깊은 반원 아치
	wpx.box(tuff, tuff, cy-.19, cy+.19, zb, .5, 0, .06)
	wpx.gablet(tuff, slate, cy, .44, .5, .17, -.2, .08)
	wpd := wxA60(m, px1+.06)
	wpd.arch(bas, cy, zb, .46, .3, false)
	wpd.arch(tuffL, cy, zb, .43, .25, false)
	wpd.arch(dark, cy, zb, .39, .19, false)
	if civ.heritageYear >= 1928 {
		// 사자 샘
		m.Begin(3)
		m.Cylinder(4.18, cy, zb, .07, .1, 8, hexc(0xa8a498))
		m.SetMat(MatFlat)
		m.Cylinder(4.18, cy, zb+.07, .005, .08, 8, hexc(0x4a7a9a))
		m.SetMat(MatCut)
		m.Cylinder(4.18, cy, zb, .16, .025, 5, hexc(0xa8a498))
		m.Sphere(4.18, cy, zb+.19, .035, 5, hexc(0x8a8478))

	}
	// 탑 꼭대기마다 금빛 십자가
	m.SetMat(MatMetal)
	for _, q := range [][3]float64{{ax + .11, cy + hw + .11, 3.1}, {ax + .11, cy - hw - .11, 3.1}, {ox, cy, 2.42}, {wx0, cy + .86, 2.82}, {wx0, cy - .86, 2.82}} {
		m.Rod(v3(q[0], q[1], q[2]-.03), v3(q[0], q[1], q[2]+.08), .008, .006, 4, cGold)
		crossA60(m, q[0], q[1], q[2]+.08, .12, false, cGold)
	}
	m.SetMat(MatCut)
	treeA60(m, 1.2, 4.5, zb, .66, hexc(0x58843e))
	treeA60(m, 4.3, 4.3, zb, .6, hexc(0x4a7436))
	treeA60(m, 2.2, 4.3, zb, .75, hexc(0x4f7a3a))
	treeA60(m, 3.3, 4.45, zb, .6, hexc(0x58843e))
	treeA60(m, .7, 4.0, zb, .7, hexc(0x4a7436))
	m.Flag(4.78, cy+.85, zb, .9, pc)
}

// ---- 이탈리아: 제노바 산 로렌초 대성당 ----

// stripesA60: 흑백 줄무늬 돌쌓기(리구리아 고딕). z0부터 pitch마다 높이 bh의 띠
func (w wallA60) stripesA60(c RGB, s0, s1, z0, z1, pitch, bh float64) {
	for z := z0; z+bh <= z1+1e-6; z += pitch {
		w.rect(c, s0, s1, z, z+bh)
	}
}

// biforaA60: 가운데 기둥으로 나뉜 쌍창(n쪽). 흰 테 안에 어두운 아치 n개
func (w wallA60) biforaA60(frame, dark RGB, s, z0, z1, wd float64, n int, pointed bool) {
	w.arch(frame, s, z0-.015, z1+.03, wd+.05, pointed)
	d := wd / float64(n)
	for i := 0; i < n; i++ {
		w.arch(dark, s-wd/2+d*(float64(i)+.5), z0, z1-.03, d*.74, pointed)
	}
}

// italiansWonderA60: 제노바 산 로렌초 대성당.
// 근거: 흰 대리석과 검은 돌을 번갈아 쌓은 줄무늬 정면, 깊게 파인 프랑스식 고딕 포털 셋, 가운데 큰 장미창,
// 오른쪽(남쪽)만 높이 올린 종탑(1522)과 왼쪽 탑 자리의 열린 로지아(1447), 계단 양옆의 사자 상,
// 옆면의 회색 줄무늬와 로마네스크 옆문, 교차부의 알레시 돔(팔각 고상부), 리구리아 슬레이트 지붕. 정면이 +y, 종탑이 +x 쪽. 종탑 꼭대기 꼴은 추정.
func italiansWonderA60(m0 *Mesh, civ *CivData, pc RGB) {
	m := NewMesh()
	white, black := hexc(0xece8dc), hexc(0x38383e)
	grey := hexc(0x7c7c82)
	pink := hexc(0xc99a8a)
	slate := hexc(0x5c626a)
	dark, door := hexc(0x1c1a1c), hexc(0x4a3526)
	const cy, zb = 2.5, 0.05
	const hw, aw = .3, .72
	const hA, hL, hC, hR = .95, 1.2, 1.62, .26

	// 광장 포장과 정면 계단
	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(.1, .1, 0, 4.9, 4.9, .03, hexc(0x8e8a84), hexc(0x9a968e))
	m.SetMat(MatMarble)
	for k := 0; k < 3; k++ {
		f := float64(k)
		m.Box(4.3, cy-.95+f*.04, 0, 4.78-f*.1, cy+.95-f*.04, .05+f*.04, hexc(0xc8c4b8), hexc(0xd8d4c8))
	}
	const zf = .13 // 정면 바닥(계단 위)

	m.Begin(1)
	m.SetMat(MatCut)
	// 동쪽 제단부(반원)와 양옆 작은 제단부
	for i, w := range apseA60(m, .9, cy, hw, zb, 1.35, math.Pi, 7, white) {
		_ = i
		w.stripesA60(grey, 0, w.l, .2, 1.3, .16, .05)
	}
	m.SetMat(MatSlate)
	apseRoofA60(m, .9, cy, hw+.02, 1.35, .28, math.Pi, 7, slate)
	m.SetMat(MatCut)
	for _, s := range []float64{-1, 1} {
		apseA60(m, .9, cy+s*.51, .19, zb, .8, math.Pi, 5, white)
		m.SetMat(MatSlate)
		apseRoofA60(m, .9, cy+s*.51, .2, .8, .18, math.Pi, 5, slate)
		m.SetMat(MatCut)
	}

	// 본랑과 측랑: 회색 줄무늬 벽, 맹아치 띠, 옆문(산 고타르도 문)
	basilicaA60(m, .9, 3.9, cy, hw, aw, zb, hA, hL, hC, hR, white, slate, MatSlate)
	wa := wyA60(m, cy+aw)
	wa.stripesA60(grey, .9, 3.9, zb+.04, hA-.02, .09, .04)
	for i := 0; i < 9; i++ {
		x := 1.08 + .32*float64(i)
		if i != 5 {
			wa.biforaA60(white, dark, x, .52, .76, .1, 1, false)
		}
	}
	for i := 0; i < 24; i++ {
		wa.arch(black, .96+.122*float64(i), hA-.1, hA-.03, .07, false)
	}
	wa.box(white, white, 2.56, 2.84, zb, .56, 0, .05)
	wsd := wyA60(m, cy+aw+.05)
	wsd.stripesA60(black, 2.56, 2.84, zb+.04, .54, .08, .04)
	wsd.arch(pink, 2.7, zb, .5, .2, false)
	wsd.arch(white, 2.7, zb, .46, .16, false)
	wsd.arch(dark, 2.7, zb, .42, .12, false)
	wsd.rect(door, 2.65, 2.75, zb, .3)
	wc := wyA60(m, cy+hw)
	wc.stripesA60(grey, .9, 3.9, hL+.04, hC, .1, .035)
	for i := 0; i < 9; i++ {
		wc.biforaA60(white, dark, 1.08+.32*float64(i), hL+.1, hC-.1, .1, 2, false)
	}

	// 교차부와 알레시 돔: 팔각 고상부, 납빛 돔, 꼭대기 등탑
	m.Begin(2)
	const dx = 1.45
	m.Box(dx-.36, cy-.36, 1.2, dx+.36, cy+.36, 1.78, white, white)
	wdm := wyA60(m, cy+.36)
	wdm.stripesA60(grey, dx-.36, dx+.36, 1.26, 1.76, .1, .035)
	wdm.rect(white, dx-.36, dx+.36, 1.74, 1.78)
	loftA60(m, dx, cy, 8, 0, white, false, [2]float64{1.78, .34}, [2]float64{2.2, .34})
	loftA60(m, dx, cy, 8, 0, grey, false, [2]float64{2.2, .37}, [2]float64{2.25, .37})
	for _, w := range polyWallsA60(m, dx, cy, .34, 8, 0) {
		if w.vis() {
			w.rect(grey, 0, .025, 1.78, 2.2)
			w.rect(grey, w.l-.025, w.l, 1.78, 2.2)
			w.win(dark, grey, w.l/2, 1.88, 2.12, .09, 1, false)
		}
	}
	m.SetMat(MatSlate)
	m.Dome(dx, cy, 2.25, .33, .3, 16, hexc(0x70767e))
	m.SetMat(MatCut)
	m.Cylinder(dx, cy, 2.52, .14, .055, 8, white)
	m.Cone(dx, cy, 2.66, .1, .07, 8, hexc(0x70767e))
	m.SetMat(MatMetal)
	m.Sphere(dx, cy, 2.78, .022, 5, cGold)
	crossA60(m, dx, cy, 2.79, .1, false, cGold)

	// 정면 덩이: 가운데 본랑 벽, 왼쪽 로지아 탑(−y), 오른쪽 종탑(+y)
	m.Begin(1)
	m.SetMat(MatMarble)
	const fx0, fx1, fw = 3.9, 4.4, .86
	m.Box(fx0, cy-fw, zb, fx1, cy+fw, 2.0, white, white)
	gableA60(m, true, fx0, cy-.31, fx1, cy+.31, 2.0, .2, 0, slate, white, MatSlate)
	wf := wxA60(m, fx1)
	wf.stripesA60(black, cy-fw, cy+fw, zf+.02, 1.0, .064, .032)
	wf.stripesA60(black, cy-fw, cy+fw, 1.06, 2.0, .105, .035)
	wf.stripesA60(black, cy-.3, cy+.3, 2.02, 2.08, .1, .03)
	// 포털 셋: 겹겹이 물러나는 첨두 아치(분홍·흰·검은 돌), 가운데 문 위 팀파눔
	portal := func(s, wd, h float64) {
		wf.arch(white, s, zf, h+.06, wd+.1, true)
		wf.arch(black, s, zf, h+.03, wd+.05, true)
		wf.arch(pink, s, zf, h, wd, true)
		wf.arch(white, s, zf, h-.04, wd-.06, true)
		wf.arch(dark, s, zf, h-.08, wd-.12, true)
		wf.rect(door, s-wd*.2, s+wd*.2, zf, zf+(h-zf)*.52)
		wf.rect(hexc(0xd8c890), s-wd*.2, s+wd*.2, zf+(h-zf)*.52, zf+(h-zf)*.6)
	}
	portal(cy, .4, .88)
	portal(cy-.56, .32, .76)
	portal(cy+.56, .32, .76)
	for _, d := range []float64{-.29, .29, -.82, .82} {
		wf.box(white, white, cy+d-.035, cy+d+.035, zf, 1.0, 0, .035)
		wp := wxA60(m, fx1+.035)
		wp.stripesA60(black, cy+d-.035, cy+d+.035, zf+.02, 1.0, .08, .04)
	}
	wf.box(white, white, cy-fw, cy+fw, 1.0, 1.05, 0, .03)
	wf.box(white, white, cy-fw, cy+fw, 1.97, 2.03, 0, .03)
	// 가운데: 맹아치 로지아 띠와 큰 장미창
	for i := 0; i < 5; i++ {
		wf.arch(dark, cy-.2+.1*float64(i), 1.1, 1.3, .06, false)
	}
	wf.rose(hexc(0x24304e), white, cy, 1.62, .2, 12)
	// 양 탑 정면의 쌍창
	for _, s := range []float64{-1, 1} {
		c0 := cy + s*.58
		wf.biforaA60(white, dark, c0, 1.12, 1.4, .22, 2, false)
		wf.biforaA60(white, dark, c0, 1.56, 1.9, .26, 3, false)
	}
	// 종탑 옆면(+y)과 정면 덩이의 옆면
	ws := wyA60(m, cy+fw)
	ws.stripesA60(black, fx0, fx1, zf-.06, 1.0, .064, .032)
	ws.stripesA60(black, fx0, fx1, 1.06, 2.0, .105, .035)
	ws.biforaA60(white, dark, 4.15, 1.12, 1.4, .2, 2, false)
	ws.biforaA60(white, dark, 4.15, 1.56, 1.9, .24, 3, false)
	ws.box(white, white, fx0, fx1, 1.0, 1.05, 0, .03)
	ws.box(white, white, fx0, fx1, 1.97, 2.03, 0, .03)

	// 종탑 윗부분: 줄무늬 두 층과 큰 창, 모서리 소첨탑과 팔각 뾰족 지붕
	m.Begin(2)
	const ty0, ty1 = cy + .34, cy + fw
	m.Box(fx0, ty0, 2.0, fx1, ty1, 3.2, white, white)
	tyc := (ty0 + ty1) / 2
	for i, w := range []wallA60{wxA60(m, fx1), wyA60(m, ty1)} {
		s0, s1 := []float64{ty0, fx0}[i], []float64{ty1, fx1}[i]
		c0 := (s0 + s1) / 2
		w.stripesA60(black, s0, s1, 2.06, 3.16, .105, .035)
		w.biforaA60(white, dark, c0, 2.14, 2.5, .26, 2, false)
		w.biforaA60(white, dark, c0, 2.72, 3.08, .3, 3, false)
		w.box(white, white, s0-.01, s1+.01, 2.58, 2.63, 0, .03)
		w.box(white, white, s0-.01, s1+.01, 3.16, 3.22, 0, .035)
	}
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		pinA60(m, 4.15+c[0]*.2, tyc+c[1]*.21, 3.2, .09, .32, white)
	}
	loftA60(m, 4.15, tyc, 8, 0, white, false, [2]float64{3.2, .17}, [2]float64{3.34, .17})
	m.SetMat(MatSlate)
	loftA60(m, 4.15, tyc, 8, 0, slate, false, [2]float64{3.34, .19}, [2]float64{3.72, 0})
	m.SetMat(MatMetal)
	crossA60(m, 4.15, tyc, 3.72, .14, false, cGold)
	m.SetMat(MatMarble)

	// 왼쪽 탑 자리의 로지아: 열린 아치 셋씩과 낮은 지붕
	const ly0, ly1 = cy - fw, cy - .34
	lyc := (ly0 + ly1) / 2
	m.Box(fx0, ly0, 2.0, fx1, ly1, 2.08, white, white)
	m.Box(fx0+.04, ly0+.04, 2.08, fx1-.04, ly1-.04, 2.4, hexc(0x3a3632), white)
	for i, w := range []wallA60{wxA60(m, fx1), wyA60(m, ly1)} {
		s0, s1 := []float64{ly0, fx0}[i], []float64{ly1, fx1}[i]
		d := (s1 - s0) / 3
		for k := 0; k <= 3; k++ {
			s := math.Min(math.Max(s0+d*float64(k), s0+.025), s1-.025)
			w.box(white, white, s-.025, s+.025, 2.08, 2.4, -.05, 0)
		}
		w.box(white, white, s0, s1, 2.34, 2.46, -.05, .02)
		for k := 0; k < 3; k++ {
			wi := w
			wi.o = wi.o.Add(w.n.Mul(-.04))
			wi.arch(dark, s0+d*(float64(k)+.5), 2.1, 2.33, d*.66, false)
		}
	}
	m.SetMat(MatSlate)
	m.Pyramid(fx0-.02, ly0-.02, fx1+.02, ly1+.02, 2.46, .16, slate)
	_ = lyc

	// 계단 양옆의 사자 상
	m.Begin(3)
	m.SetMat(MatMarble)
	if civ.heritageYear >= 1840 {
		for _, s := range []float64{-1, 1} {
			ly := cy + s*.74
			m.Box(4.46, ly-.06, .05, 4.72, ly+.06, .2, hexc(0xd8d4c8), hexc(0xe4e0d4))
			m.Ellipsoid(v3(4.5, ly, .26), v3(4.68, ly, .25), .05, 6, white)
			m.Sphere(4.68, ly, .31, .045, 6, white)
		}

	}
	// 포털 문설주의 가는 기둥, 처마 밑 작은 맹아치 줄, 옆벽의 줄무늬 벽기둥
	for _, q := range [][3]float64{{cy, .4, .88}, {cy - .56, .32, .76}, {cy + .56, .32, .76}} {
		for k, sd := range []float64{-1, 1, -1.22, 1.22} {
			y := q[0] + sd*q[1]*.5
			m.Cylinder(fx1+.03, y, zf, (q[2]-zf)*.6, .016, 6, ternRGB(k < 2, white, black))
			m.Box(fx1+.005, y-.024, zf+(q[2]-zf)*.6, fx1+.055, y+.024, zf+(q[2]-zf)*.6+.03, white, white)
		}
	}
	wfa := wxA60(m, fx1)
	for i := 0; i < 24; i++ {
		wfa.arch(dark, cy-fw+.045+.071*float64(i), 1.9, 1.96, .04, false)
	}
	for i, w := range []wallA60{wxA60(m, fx1), wyA60(m, ty1)} {
		s0 := []float64{ty0, fx0}[i]
		for k := 0; k < 7; k++ {
			w.arch(dark, s0+.045+.072*float64(k), 3.09, 3.15, .04, false)
		}
	}
	wcl := wyA60(m, cy+hw)
	for i := 0; i < 24; i++ {
		wcl.arch(black, .96+.122*float64(i), hC-.08, hC-.02, .07, false)
	}
	wal, wal2 := wyA60(m, cy+aw), wyA60(m, cy+aw+.03)
	for i := 0; i < 10; i++ {
		x := .92 + .325*float64(i)
		if i == 5 {
			continue
		}
		wal.box(white, white, x-.03, x+.03, zb, hA-.1, 0, .03)
		wal2.stripesA60(grey, x-.03, x+.03, zb+.04, hA-.12, .09, .04)
	}
	if civ.heritageYear >= 1840 {
		// 사자 상의 다리와 갈기
		for _, s := range []float64{-1, 1} {
			ly := cy + s*.74
			for _, x := range []float64{4.52, 4.66} {
				m.Box(x-.015, ly-.04, .2, x+.015, ly+.04, .24, white, white)
			}
			m.Sphere(4.66, ly, .285, .05, 5, hexc(0xdcd8cc))
		}

	}
	m.Flag(4.7, cy+1.15, .03, 1.0, pc)
	swapXYA60(m)
	m0.Append(m)
}

// ---- 부르고뉴: 브뤼셀 시청사 ----

// burgundiansWonderA60: 브뤼셀 시청사(그랑플라스).
// 근거: 왼쪽 날개(1401~21)가 오른쪽 날개(1444~49)보다 길어 탑이 한가운데에 있지 않은 비대칭 정면, 1층의 첨두 아케이드,
// 조각상으로 덮인 두 층의 창 줄과 총안 난간, 지붕창이 여러 줄 난 가파른 슬레이트 지붕, 모서리 팔각 소탑,
// 사각 몸통 위에 투각 팔각 등탑과 첨탑을 올린 96m 종탑(1455), 꼭대기의 금빛 성 미카엘 상. 뒤쪽은 18세기에 덧붙인 안뜰 날개. 정면이 +y.
func burgundiansWonderA60(m *Mesh, civ *CivData, pc RGB) {
	stone, trim := hexc(0xd9d3c2), hexc(0xb8b2a0)
	slate := hexc(0x4a5262)
	glass, dark := hexc(0x27324a), hexc(0x1e1c1e)
	statue := hexc(0xf0ead8)
	const zb = .04
	const x0, x1 = .6, 4.4      // 정면 양 끝
	const xt0, xt1 = 2.55, 3.05 // 탑
	const y0, y1 = 3.2, 4.15    // 앞채 깊이
	const hW, hR = 1.05, .66    // 벽 높이, 지붕 높이
	const f1, f2 = .4, .73      // 층 경계

	// 광장의 돌 포장
	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0x8a8680), hexc(0x97928a))

	if civ.heritageYear >= 1706 {
		// 뒤쪽 안뜰 날개(고전 양식, 낮은 우진각 슬레이트 지붕)
		m.Begin(1)
		m.SetMat(MatCut)
		rear := hexc(0xd2cdc0)
		m.Box(x0, 1.5, zb, x0+.75, y0, .92, rear, rear)
		m.Box(x1-.75, 1.5, zb, x1, y0, .92, rear, rear)
		m.Box(x0, 1.5, zb, x1, 2.2, .92, rear, rear)
		m.SetMat(MatSlate)
		m.Hip(x0, 1.5, x0+.75, y0+.2, .92, .3, .03, .7, slate)
		m.Hip(x1-.75, 1.5, x1, y0+.2, .92, .3, .03, .7, slate)
		m.Hip(x0, 1.5, x1, 2.2, .92, .3, .03, .8, slate)
		m.SetMat(MatCut)
		wr := wxA60(m, x1)
		wr.rect(trim, 1.5, y0, .86, .92)
		wr.rect(trim, 1.5, y0, .44, .47)
		for i := 0; i < 8; i++ {
			y := 1.62 + .2*float64(i)
			wr.rect(glass, y-.04, y+.04, .12, .36)
			wr.rect(glass, y-.04, y+.04, .54, .8)
		}
		wr.arch(dark, 2.42, zb, .36, .14, false)

	} else {
		// The open cloth-hall site, without the eighteenth-century south wing.
		m.Begin(1)
		m.SetMat(MatCut)
		for _, y := range []float64{1.5, 2.2} {
			m.Box(x0, y, zb, x1, y+.065, zb+.044, stone, stone)
		}
		for _, x := range []float64{x0, x1 - .064} {
			m.Box(x, 1.5, zb, x+.064, 2.2, zb+.044, stone, stone)
		}
		for i := 0; i < 5; i++ {
			x := x0 + .39 + .68*float64(i)
			m.SetMat(MatCloth)
			m.Rod(v3(x, 1.74, zb+.08), v3(x+.48, 1.74, zb+.08), .075, .075, 8, ternRGB(i%2 == 0, pc, cRed))
		}
		m.SetMat(MatCut)
	}
	// 앞채: 두 날개와 가파른 지붕
	m.Box(x0, y0, zb, x1, y1, hW, stone, stone)
	gableA60(m, true, x0, y0, x1, y1, hW, hR, .0, slate, stone, MatSlate)
	wf := wyA60(m, y1)
	wing := func(s0, s1 float64, n int) {
		d := (s1 - s0) / float64(n)
		for i := 0; i < n; i++ {
			s := s0 + d*(float64(i)+.5)
			// 1층 아케이드
			wf.arch(trim, s, zb, f1-.03, d*.86, true)
			wf.arch(dark, s, zb, f1-.06, d*.66, true)
			// 2·3층의 십자 창과 창 사이 조각상
			wf.rect(glass, s-d*.25, s+d*.25, f1+.07, f2-.05)
			wf.rect(trim, s-.006, s+.006, f1+.07, f2-.05)
			wf.rect(trim, s-d*.25, s+d*.25, f1+.185, f1+.2)
			wf.rect(glass, s-d*.25, s+d*.25, f2+.06, hW-.07)
			wf.rect(trim, s-.006, s+.006, f2+.06, hW-.07)
		}
		for i := 0; i <= n; i++ {
			s := math.Min(math.Max(s0+d*float64(i), s0+.02), s1-.02)
			wf.rect(trim, s-.02, s+.02, zb, hW)
			for _, z := range []float64{f1 + .1, f2 + .08} {
				wf.rect(dark, s-.016, s+.016, z-.01, z+.15)
				wf.rect(statue, s-.01, s+.01, z, z+.11)
			}
		}
		// 층 사이의 조각 띠와 처마 밑 띠
		for _, z := range []float64{f1 - .02, f2 - .02} {
			wf.box(trim, trim, s0, s1, z, z+.04, 0, .02)
		}
		// 총안 난간
		wf.box(stone, stone, s0, s1, hW-.03, hW+.03, 0, .03)
		nm := int((s1 - s0) / .085)
		dm := (s1 - s0) / float64(nm)
		for i := 0; i < nm; i++ {
			s := s0 + dm*(float64(i)+.5)
			wf.box(stone, stone, s-dm*.28, s+dm*.28, hW+.03, hW+.085, 0, .03)
		}
		// 지붕창 세 줄
		for r := 0; r < 3; r++ {
			t := .14 + .25*float64(r)
			wd := wyA60(m, y1-(y1-y0)/2*t)
			nd := n - r
			if r == 2 {
				nd = n / 2
			}
			dd := (s1 - s0 - .2) / float64(nd)
			for i := 0; i < nd; i++ {
				s := s0 + .1 + dd*(float64(i)+.5)
				z := hW + hR*t
				wd.box(stone, slate, s-.028, s+.028, z-.02, z+.07, 0, .075)
				wd.gablet(stone, slate, s, .075, z+.07, .05, -.04, .085)
				wg := wd
				wg.o = wg.o.Add(wd.n.Mul(.075))
				wg.rect(dark, s-.014, s+.014, z+.005, z+.06)
			}
		}
	}
	wing(x0+.09, xt0, 10)
	wing(xt1, x1-.09, 7)
	// 오른쪽 끝 박공 벽
	we := wxA60(m, x1)
	for _, z := range []float64{f1 - .02, f2 - .02, hW - .03} {
		we.rect(trim, y0, y1, z, z+.04)
	}
	for i := 0; i < 4; i++ {
		y := y0 + .14 + .22*float64(i)
		we.arch(dark, y, zb, f1-.08, .12, true)
		we.rect(glass, y-.045, y+.045, f1+.07, f2-.05)
		we.rect(glass, y-.045, y+.045, f2+.06, hW-.07)
	}
	we.win(glass, trim, (y0+y1)/2, hW+.1, hW+.34, .1, 2, true)
	we.arch(glass, (y0+y1)/2, hW+.42, hW+.54, .05, true)
	// 모서리 팔각 소탑
	for _, x := range []float64{x0 + .045, x1 - .045} {
		for _, y := range []float64{y0 + .045, y1 - .045} {
			loftA60(m, x, y, 8, 0, stone, false, [2]float64{zb, .09}, [2]float64{hW + .25, .09})
			loftA60(m, x, y, 8, 0, trim, false, [2]float64{hW + .2, .105}, [2]float64{hW + .26, .105})
			m.SetMat(MatSlate)
			loftA60(m, x, y, 8, 0, slate, false, [2]float64{hW + .26, .1}, [2]float64{hW + .72, 0})
			m.SetMat(MatCut)
			for _, w := range polyWallsA60(m, x, y, .09, 8, 0) {
				if w.vis() {
					for _, z := range []float64{f1 + .08, f2 + .07, hW + .04} {
						w.rect(dark, w.l/2-.012, w.l/2+.012, z, z+.14)
					}
				}
			}
		}
	}
	// 사자 계단(왼쪽 날개 앞)
	m.Box(1.9, y1, zb, 2.3, y1+.2, .12, trim, stone)
	m.Box(1.98, y1, .12, 2.22, y1+.12, .2, trim, stone)
	for _, x := range []float64{1.92, 2.28} {
		m.Box(x-.03, y1+.14, .12, x+.03, y1+.2, .22, stone, stone)
		m.Sphere(x, y1+.17, .25, .035, 5, stone)
	}

	// 종탑: 사각 몸통(정면에서 살짝 나온다)
	m.Begin(2)
	const ty0, ty1, tz = 3.7, 4.2, 2.5
	txc, tyc := (xt0+xt1)/2, (ty0+ty1)/2
	m.Box(xt0, ty0, zb, xt1, ty1, tz, stone, stone)
	for i, w := range []wallA60{wyA60(m, ty1), wxA60(m, xt1)} {
		s0, s1 := []float64{xt0, ty0}[i], []float64{xt1, ty1}[i]
		c0 := (s0 + s1) / 2
		if i == 0 {
			// 문(탑 축에서 조금 비켜나 있다)과 아래 두 층
			w.arch(trim, c0-.03, zb, f1+.02, .3, true)
			w.arch(dark, c0-.03, zb, f1-.03, .22, true)
			w.rect(hexc(0x4a3524), c0-.11, c0+.05, zb, .22)
			for _, z := range [][2]float64{{f1 + .09, f2 - .05}, {f2 + .06, hW - .05}} {
				for _, d := range []float64{-.11, .11} {
					w.rect(glass, c0+d-.05, c0+d+.05, z[0], z[1])
				}
				w.rect(dark, c0-.016, c0+.016, z[0], z[0]+.16)
				w.rect(statue, c0-.01, c0+.01, z[0]+.01, z[0]+.12)
			}
		}
		// 지붕 위 세 층: 층마다 높은 쌍 첨두창과 띠
		for k := 0; k < 3; k++ {
			z0 := hW + .08 + .46*float64(k)
			w.box(trim, trim, s0, s1, z0-.04, z0, 0, .02)
			for _, d := range []float64{-.11, .11} {
				w.win(ternRGB(k == 2, dark, glass), trim, c0+d, z0+.05, z0+.38, .12, 2, true)
			}
		}
		// 모서리 버팀기둥
		w.box(stone, trim, s0, s0+.05, zb, tz, 0, .035)
		w.box(stone, trim, s1-.05, s1, zb, tz, 0, .035)
	}
	m.Box(xt0-.03, ty0-.03, tz-.03, xt1+.03, ty1+.03, tz+.05, trim, trim)
	// 팔각 등탑 세 단(투각 창)과 모서리 소탑, 버팀 아치
	lant := [][3]float64{{tz + .05, 2.98, .2}, {2.98, 3.4, .17}, {3.4, 3.66, .14}}
	for k, l := range lant {
		loftA60(m, txc, tyc, 8, 0, stone, false, [2]float64{l[0], l[2]}, [2]float64{l[1], l[2]})
		loftA60(m, txc, tyc, 8, 0, trim, true, [2]float64{l[1] - .03, l[2] + .02}, [2]float64{l[1] + .02, l[2] + .02})
		for _, w := range polyWallsA60(m, txc, tyc, l[2], 8, 0) {
			if w.vis() {
				w.arch(dark, w.l/2, l[0]+.05, l[1]-.06, w.l*.56, true)
				if k < 2 {
					w.rect(trim, w.l/2-.006, w.l/2+.006, l[0]+.05, l[1]-.14)
				}
			}
		}
	}
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		px, py := txc+c[0]*.22, tyc+c[1]*.22
		loftA60(m, px, py, 8, 0, stone, false, [2]float64{tz + .05, .055}, [2]float64{2.9, .055})
		loftA60(m, px, py, 8, 0, trim, false, [2]float64{2.9, .07}, [2]float64{3.3, 0})
		m.Rod(v3(px, py, 2.86), v3(txc+c[0]*.13, tyc+c[1]*.13, 3.0), .014, .014, 4, trim)
	}
	// 투각 첨탑: 어두운 속과 밝은 여덟 갈빗대, 가로 고리
	const sz0, sz1 = 3.68, 4.3
	loftA60(m, txc, tyc, 8, 0, hexc(0x6e695e), false, [2]float64{sz0, .12}, [2]float64{sz1, .0})
	base := ringA60(txc, tyc, sz0, .145, 8, 0)
	for _, p := range base {
		m.Rod(p, v3(txc, tyc, sz1+.02), .016, .008, 4, stone)
	}
	for _, t := range []float64{.3, .58} {
		r := .145 * (1 - t)
		loftA60(m, txc, tyc, 8, 0, trim, false, [2]float64{sz0 + (sz1-sz0)*t, r + .008}, [2]float64{sz0 + (sz1-sz0)*t + .03, r})
	}
	// 꼭대기의 금빛 성 미카엘(칼을 든 대천사)
	m.SetMat(MatMetal)
	m.Sphere(txc, tyc, sz1+.03, .028, 6, cGold)
	m.Rod(v3(txc, tyc, sz1+.04), v3(txc, tyc, sz1+.15), .016, .012, 5, cGold)
	m.Sphere(txc, tyc, sz1+.17, .016, 5, cGold)
	m.Rod(v3(txc, tyc, sz1+.13), v3(txc+.035, tyc+.01, sz1+.24), .005, .003, 3, cGold)
	m.Face(cGold, v3(txc, tyc, sz1+.14), v3(txc-.06, tyc, sz1+.2), v3(txc-.03, tyc, sz1+.09))
	m.Face(cGold, v3(txc, tyc, sz1+.14), v3(txc, tyc-.06, sz1+.2), v3(txc, tyc-.03, sz1+.09))
	m.SetMat(MatCut)
	// 난간 위 소첨탑(칸 경계마다), 안뜰 쪽 뒤채의 창
	m.SetMat(MatCut)
	for _, q := range [][3]float64{{x0 + .09, xt0, 10}, {xt1, x1 - .09, 7}} {
		d := (q[1] - q[0]) / q[2]
		for i := 1; i < int(q[2]); i++ {
			pinA60(m, q[0]+d*float64(i), y1+.012, hW+.085, .036, .17, trim)
		}
	}
	if civ.heritageYear >= 1706 {
		wrc := wyA60(m, 2.2)
		for i := 0; i < 11; i++ {
			x := 1.5 + .2*float64(i)
			wrc.rect(glass, x-.04, x+.04, .56, .8)
		}
		wrc.rect(trim, x0+.75, x1-.75, .86, .92)

	}
	m.Begin(3)
	m.Flag(x1+.2, y1+.3, zb, 1.0, pc)
}

// archStrokeA60: 아치 테만 긋는다(맹아치·서로 엇갈린 아치). 굵기 th
func (w wallA60) archStrokeA60(c RGB, s, z0, z1, wd, th float64, pointed bool) {
	out := archPtsA60(s, z0, z1, wd, pointed)
	in := archPtsA60(s, z0, z1-th*1.3, wd-2*th, pointed)
	n := len(out)
	for i := 1; i < n; i++ {
		j := (i + 1) % n
		w.poly(c, [][2]float64{out[i], out[j], in[j], in[i]})
	}
}

// palmA60: 대추야자(줄기와 늘어진 잎)
func palmA60(m *Mesh, x, y, z0, h float64) {
	om := m.SetMat(MatBark)
	m.Rod(v3(x, y, z0), v3(x+h*.05, y, z0+h), h*.045, h*.03, 5, hexc(0x7a6444))
	m.SetMat(MatLeaf)
	top := v3(x+h*.05, y, z0+h)
	for k := 0; k < 8; k++ {
		a := 2 * math.Pi * float64(k) / 8
		c, s := math.Cos(a), math.Sin(a)
		mid := top.Add(v3(c*h*.2, s*h*.2, h*.08))
		end := top.Add(v3(c*h*.42, s*h*.42, -h*.12))
		sd := v3(-s*h*.06, c*h*.06, 0)
		m.Face(hexc(0x4f7e3a).Scale(1-.08*float64(k%2)), top, mid.Add(sd), end, mid.Sub(sd))
	}
	m.SetMat(om)
}

// ---- 시칠리아: 몬레알레 대성당 ----

// siciliansWonderA60: 몬레알레 대성당.
// 근거: 금빛 석회암 벽, 검은 용암석과 누런 응회암을 박아 첨두 아치를 서로 엇갈리게 세 단으로 두른 동쪽 세 제단부(가운데가 높다),
// 본랑보다 높은 성소 덩이, 낮은 물매의 붉은 기와지붕, 높이가 다른 서쪽 두 탑(북쪽 탑은 미완성),
// 남쪽에 붙은 정사각 회랑(쌍기둥 첨두 아케이드, 안뜰 모서리의 샘 정자와 야자나무). 동쪽 제단부가 +x, 남쪽 회랑이 +y.
func siciliansWonderA60(m *Mesh, civ *CivData, pc RGB) {
	gold, goldL := hexc(0xdcbe80), hexc(0xf0e2b8)
	lava := hexc(0x4a4038)
	tile := hexc(0xb8683c)
	dark := hexc(0x1e1a18)
	const cyc, zb = 1.35, .05
	const hw, aw = .3, .72
	const hA, hL, hC, hR = .8, 1.0, 1.45, .2
	const xT, xN, xS, xA = .35, .85, 2.9, 4.0

	m.Begin(0)
	m.SetMat(MatStone)
	m.Box(.1, .1, 0, 4.9, 4.9, zb, hexc(0xb8a67e), hexc(0xc8b68c))

	// interlace: 서로 엇갈린 첨두 맹아치 줄(s0~s1에 n칸, 아치 폭은 두 칸)
	interlace := func(w wallA60, s0, s1, z0, z1 float64, n int) {
		d := (s1 - s0) / float64(n)
		w.rect(lava, s0, s1, z0-.03, z0)
		for i := 0; i < n-1; i++ {
			w.archStrokeA60(lava, s0+d*float64(i+1), z0, z1, d*2-.01, math.Max(.016, d*.16), true)
		}
		for i := 0; i < n; i++ {
			w.rect(goldL, s0+d*float64(i)+d*.5-.008, s0+d*float64(i)+d*.5+.008, z0, z0+(z1-z0)*.45)
		}
	}

	m.Begin(1)
	m.SetMat(MatCut)
	// 본랑과 측랑
	basilicaA60(m, xN, xS, cyc, hw, aw, zb, hA, hL, hC, hR, gold, tile, MatTile)
	wa, wc := wyA60(m, cyc+aw), wyA60(m, cyc+hw)
	for i := 0; i < 9; i++ {
		x := xN + .13 + .225*float64(i)
		wa.arch(lava, x, .54, .76, .075, true)
		wa.arch(dark, x, .56, .74, .045, true)
		wc.arch(lava, x, hL+.1, hC-.08, .085, true)
		wc.arch(dark, x, hL+.12, hC-.1, .05, true)
	}
	wc.rect(lava, xN, xS, hC-.03, hC)
	// 서쪽 정면 박공과 두 탑(남쪽 탑은 높고 북쪽 탑은 미완성)
	m.Box(xT+.1, cyc-hw, zb, xN, cyc+hw, hC, gold, gold)
	gableA60(m, true, xT+.1, cyc-hw, xN, cyc+hw, hC, hR, 0, tile, gold, MatTile)
	m.Box(xT, cyc-.8, zb, xN, cyc-.3, 1.62, gold, gold)
	m.Crenel(xT, cyc-.8, xN, cyc-.3, 1.62, .05, gold)
	wxA60(m, xN).biforaA60(goldL, dark, cyc-.55, 1.22, 1.48, .16, 2, true)
	m.Begin(2)
	m.Box(xT, cyc+.3, zb, xN, cyc+.8, 2.0, gold, gold)
	m.Crenel(xT, cyc+.3, xN, cyc+.8, 2.0, .05, gold)
	m.Box(xT+.08, cyc+.38, 2.0, xN-.08, cyc+.72, 2.42, gold, gold)
	m.SetMat(MatTile)
	m.Pyramid(xT+.06, cyc+.36, xN-.06, cyc+.74, 2.42, .16, tile)
	m.SetMat(MatCut)
	for i, w := range []wallA60{wxA60(m, xN), wyA60(m, cyc+.8)} {
		c0 := []float64{cyc + .55, (xT + xN) / 2}[i]
		for _, z := range []float64{.72, 1.2, 1.64} {
			w.rect(lava, c0-.25, c0+.25, z, z+.03)
		}
		if i == 1 {
			w.arch(dark, c0, .3, .56, .06, true)
			w.biforaA60(goldL, dark, c0, .86, 1.1, .14, 2, true)
		}
		w.biforaA60(goldL, dark, c0, 1.3, 1.56, .18, 2, true)
		w.biforaA60(goldL, dark, c0, 1.72, 1.94, .22, 3, true)
		wu := w
		wu.o = wu.o.Add(w.n.Mul(-.08))
		wu.arch(lava, c0, 2.08, 2.36, .14, true)
		wu.arch(dark, c0, 2.1, 2.33, .1, true)
	}

	// 성소 덩이(트랜셉트와 성가대석): 본랑보다 높다. 윗부분에 엇갈린 맹아치 띠
	m.Begin(1)
	m.Box(xS, cyc-.8, zb, xA, cyc+.8, 1.5, gold, gold)
	leanA60(m, xS, cyc+.8, xA, cyc+.8, 0, -.46, 1.5, 1.62, tile, gold, MatTile)
	leanA60(m, xS, cyc-.8, xA, cyc-.8, 0, .46, 1.5, 1.62, tile, gold, MatTile)
	m.Box(xS, cyc-.34, zb, xA, cyc+.34, 1.9, gold, gold)
	gableA60(m, true, xS, cyc-.34, xA, cyc+.34, 1.9, .18, .02, tile, gold, MatTile)
	wss := wyA60(m, cyc+.8)
	interlace(wss, xS, xA, 1.08, 1.42, 9)
	wss.rect(lava, xS, xA, 1.46, 1.5)
	for _, x := range []float64{xS + .3, xS + .8} {
		wss.arch(lava, x, .5, .92, .12, true)
		wss.arch(dark, x, .53, .88, .075, true)
	}
	wss.arch(lava, xS+.55, zb, .44, .18, true)
	wss.arch(dark, xS+.55, zb, .4, .12, true)
	wsh := wyA60(m, cyc+.34)
	wsh.rect(lava, xS, xA, 1.86, 1.9)
	for i := 0; i < 4; i++ {
		wsh.arch(dark, xS+.16+.26*float64(i), 1.68, 1.84, .05, true)
	}
	wse := wxA60(m, xA)
	wse.rect(lava, cyc-.8, cyc+.8, 1.46, 1.5)
	wse.rect(lava, cyc-.34, cyc+.34, 1.86, 1.9)
	wse.disc(lava, cyc, 2.0, .04, 8)
	wse.disc(goldL, cyc, 2.0, .022, 8)

	// 동쪽 세 제단부: 세 단의 엇갈린 첨두 아치, 단 사이의 둥근 무늬
	apse := func(y, r, h float64, n int, tiers [][2]float64) {
		for _, w := range apseA60(m, xA, y, r, zb, h, 0, n, gold) {
			if !w.vis() {
				continue
			}
			w.rect(lava, 0, w.l, zb, zb+.07)
			for k, t := range tiers {
				w.rect(lava, 0, w.l, t[0]-.03, t[0])
				th := math.Max(.016, w.l*.07)
				w.archStrokeA60(lava, w.l*.34, t[0], t[1], w.l*.62, th, true)
				w.archStrokeA60(lava, w.l*.66, t[0], t[1], w.l*.62, th, true)
				w.rect(goldL, w.l*.03, w.l*.03+.014, t[0], t[0]+(t[1]-t[0])*.5)
				w.rect(goldL, w.l*.97-.014, w.l*.97, t[0], t[0]+(t[1]-t[0])*.5)
				if k > 0 {
					w.disc(lava, w.l/2, t[0]-.075, w.l*.13, 8)
					w.disc(goldL, w.l/2, t[0]-.075, w.l*.07, 8)
				}
				if k == 1 {
					w.arch(dark, w.l/2, t[0]+.04, t[1]-.16, w.l*.16, true)
				}
			}
			w.rect(lava, 0, w.l, h-.04, h)
		}
		m.SetMat(MatTile)
		apseRoofA60(m, xA, y, r+.02, h, r*.45, 0, n, tile)
		m.SetMat(MatCut)
	}
	apse(cyc, .33, 1.72, 7, [][2]float64{{.14, .56}, {.7, 1.12}, {1.26, 1.66}})
	apse(cyc-.57, .21, 1.25, 5, [][2]float64{{.14, .56}, {.7, 1.18}})
	apse(cyc+.57, .21, 1.25, 5, [][2]float64{{.14, .56}, {.7, 1.18}})

	// 회랑: 네 변의 달개지붕 통로, 안뜰 쪽 쌍기둥 첨두 아케이드
	const qx0, qx1, qy1 = xN, 2.95, 4.17
	const qy0 = cyc + aw
	const ww, ho, hi = .27, .5, .4
	m.Box(qx0-.4, qy0+.1, zb, qx0, qy1, .72, gold, gold)
	gableA60(m, false, qx0-.4, qy0+.1, qx0, qy1, .72, .16, .02, tile, gold, MatTile)
	wmr := wyA60(m, qy1)
	for _, x := range []float64{qx0 - .28, qx0 - .12} {
		wmr.arch(dark, x, .36, .56, .05, true)
	}
	m.Box(qx0, qy1-.05, zb, qx1, qy1, ho, gold, gold)
	m.Box(qx1-.05, qy0+.08, zb, qx1, qy1, ho, gold, gold)
	arcade := goldL.Scale(.97)
	m.Box(qx0+ww, qy0+ww-.04, zb, qx1-ww, qy0+ww, hi, arcade, arcade)
	m.Box(qx0+ww-.04, qy0+ww, zb, qx0+ww, qy1-ww, hi, arcade, arcade)
	m.Box(qx0+ww, qy1-ww, zb, qx1-ww, qy1-ww+.04, hi, arcade, arcade)
	m.Box(qx1-ww, qy0+ww, zb, qx1-ww+.04, qy1-ww, hi, arcade, arcade)
	leanA60(m, qx0, qy0+ww+.02, qx1, qy0+ww+.02, 0, -ww-.02, hi, ho+.06, tile, gold, MatTile)
	leanA60(m, qx0, qy1-ww-.02, qx1, qy1-ww-.02, 0, ww+.02, hi, ho, tile, gold, MatTile)
	leanA60(m, qx0+ww+.02, qy0, qx0+ww+.02, qy1, -ww-.02, 0, hi, ho, tile, gold, MatTile)
	leanA60(m, qx1-ww-.02, qy0, qx1-ww-.02, qy1, ww+.02, 0, hi, ho, tile, gold, MatTile)
	cloisterArc := func(w wallA60, s0, s1 float64, n int) {
		d := (s1 - s0) / float64(n)
		w.rect(lava, s0, s1, hi-.06, hi-.04)
		for i := 0; i < n; i++ {
			s := s0 + d*(float64(i)+.5)
			w.arch(dark, s, .11, hi-.08, d*.72, true)
		}
		for i := 0; i <= n; i++ {
			s := s0 + d*float64(i)
			w.rect(hexc(0xfaf2dc), s-d*.1, s+d*.1, .11, .25)
			w.rect(lava, s-d*.14, s+d*.14, .25, .268)
		}
	}
	cloisterArc(wyA60(m, qy0+ww), qx0+ww+.02, qx1-ww-.02, 13)
	cloisterArc(wxA60(m, qx0+ww), qy0+ww+.02, qy1-ww-.02, 13)
	wqs, wqe := wyA60(m, qy1), wxA60(m, qx1)
	wqs.rect(lava, qx0, qx1, ho-.04, ho)
	wqe.rect(lava, qy0+.08, qy1, ho-.04, ho)
	for i := 0; i < 5; i++ {
		wqs.rect(dark, qx0+.3+.4*float64(i)-.02, qx0+.3+.4*float64(i)+.02, .2, .34)
		wqe.rect(dark, qy0+.4+.38*float64(i)-.02, qy0+.4+.38*float64(i)+.02, .2, .34)
	}
	wqe.arch(dark, qy0+.22, zb, .32, .12, true)
	// 안뜰: 잔디, 십자 길, 야자나무, 남서쪽 모서리의 샘 정자
	m.Begin(0)
	m.SetMat(MatGround)
	gx0, gx1, gy0, gy1 := qx0+ww, qx1-ww, qy0+ww, qy1-ww
	flatA60(m, hexc(0x86a45a), gx0, gy0, gx1, gy1, zb+.004)
	m.SetMat(MatFlat)
	gxm, gym := (gx0+gx1)/2, (gy0+gy1)/2
	flatA60(m, hexc(0xd8c8a0), gx0, gym-.04, gx1, gym+.04, zb+.008)
	flatA60(m, hexc(0xd8c8a0), gxm-.04, gy0, gxm+.04, gy1, zb+.008)
	m.Begin(3)
	palmA60(m, gxm+.4, gym-.38, zb, .7)
	palmA60(m, gxm-.42, gym-.4, zb, .6)
	palmA60(m, gxm+.42, gym+.4, zb, .62)
	m.SetMat(MatLeaf)
	for _, q := range [][2]float64{{-.2, -.2}, {.2, .2}, {-.2, .22}, {.22, -.2}} {
		m.Sphere(gxm+q[0], gym+q[1], zb+.07, .07, 6, hexc(0x4a7436))
	}
	m.SetMat(MatMarble)
	fx, fy := gx0+.2, gy1-.2
	for _, q := range [][2]float64{{-.16, -.16}, {.16, -.16}, {-.16, .16}, {.16, .16}, {0, -.16}, {.16, 0}} {
		m.Cylinder(fx+q[0], fy+q[1], zb, .3, .014, 5, hexc(0xfaf2dc))
	}
	m.Box(fx-.18, fy-.18, zb+.3, fx+.18, fy-.14, zb+.4, arcade, arcade)
	m.Box(fx+.14, fy-.18, zb+.3, fx+.18, fy+.18, zb+.4, arcade, arcade)
	m.Cylinder(fx, fy, zb, .05, .08, 8, hexc(0xe0d8c0))
	m.Cylinder(fx, fy, zb, .3, .016, 5, hexc(0xfaf2dc))
	m.Sphere(fx, fy, zb+.31, .03, 5, hexc(0xfaf2dc))
	m.Flag(4.55, 2.6, zb, 1.0, pc)
}

// ---- 색슨: 얼스 바턴 올 세인츠 교회 ----

// saxonsWonderA60: 얼스 바턴 올 세인츠 교회.
// 근거: 10세기 앵글로색슨 서쪽 탑 — 위로 갈수록 조금씩 들어가는 네 단, 회반죽 벽을 가르는 돌 띠(세로 벽기둥, 반원 아치 줄, 삼각 머리 줄),
// 모서리의 길고 짧은 귓돌 쌓기, 꼭대기 단의 다섯 쪽 난간동자 종루 창, 후대의 총안 난간. 뒤로 철광석빛 본랑·측랑과 노르만 성단, 남쪽 포치, 묘지 둔덕.
// 탑(서쪽)이 +y, 남쪽 옆면이 +x.
func saxonsWonderA60(m0 *Mesh, civ *CivData, pc RGB) {
	m := NewMesh()
	render, strip := hexc(0xe6dabc), hexc(0x9c8868)
	iron, ironL := hexc(0xb89058), hexc(0xd4bc8c)
	lead := hexc(0x7c8488)
	glass, dark := hexc(0x27324a), hexc(0x1e1a18)
	grass := hexc(0x80a058)
	const cy, zb = 2.5, .14

	// 풀밭과 교회가 선 둔덕, 뒤쪽의 옛 성 둔덕(베리 마운트)
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, 4.9, .04, hexc(0x789650), hexc(0x7e9c54))
	m.Lathe(2.45, cy, .04, zb-.04, [][2]float64{{0, 2.38}, {1, 2.22}}, 24, grass, true)
	m.Lathe(1.25, .95, zb, .34, [][2]float64{{0, .62}, {.6, .5}, {1, .34}}, 14, grass.Scale(.95), true)
	m.SetMat(MatFlat)
	path := hexc(0xcabf9c)
	flatA60(m, path, 2.86, cy+1.3, 3.04, 4.6, zb+.004)
	flatA60(m, path, 4.5, cy-.1, 4.66, cy+.1, zb+.004)

	m.Begin(1)
	m.SetMat(MatStone)
	if civ.heritageYear >= 1100 {
		// 성단(노르만): 낮은 맹아치 띠와 좁은 창
		m.Box(.4, cy-.42, zb, 1.6, cy+.42, zb+.85, iron, iron)
		gableA60(m, true, .4, cy-.42, 1.6, cy+.42, zb+.85, .24, .03, lead, iron, MatSlate)
		wch := wyA60(m, cy+.42)
		for i := 0; i < 7; i++ {
			wch.archStrokeA60(ironL, .52+.16*float64(i), zb+.08, zb+.4, .14, .018, false)
		}
		for _, x := range []float64{.7, 1.25} {
			wch.win(glass, ironL, x, zb+.48, zb+.74, .07, 1, true)
		}
		wch.rect(ironL, .4, 1.6, zb+.8, zb+.85)
		wch.arch(dark, 1.0, zb, zb+.3, .09, false)
		// 본랑과 측랑: 장식식 창, 버팀벽, 낮은 납 지붕과 총안 난간
		const hA, hL, hC = zb + .7, zb + .86, zb + 1.25
		basilicaA60(m, 1.6, 3.5, cy, .42, .95, zb, hA, hL, hC, .12, iron, lead, MatSlate)
		wa, wc := wyA60(m, cy+.95), wyA60(m, cy+.42)
		wa.rect(ironL, 1.6, 3.5, hA-.05, hA)
		for i, x := range []float64{1.92, 2.45, 3.3} {
			wa.win(glass, ironL, x, zb+.2, zb+.55, .2, 3, true)
			_ = i
		}
		for _, x := range []float64{1.63, 2.18, 2.7, 3.47} {
			wa.butt(iron, x, .06, zb, hA-.04, .1)
		}
		wxA60(m, 3.5).win(glass, ironL, cy+.7, zb+.2, zb+.52, .16, 2, true)
		for i := 0; i < 4; i++ {
			x := 1.84 + .47*float64(i)
			wc.rect(ironL, x-.1, x+.1, hL+.07, hC-.1)
			wc.rect(glass, x-.085, x-.005, hL+.085, hC-.115)
			wc.rect(glass, x+.005, x+.085, hL+.085, hC-.115)
		}
		wc.box(ironL, ironL, 1.6, 3.5, hC-.03, hC+.03, 0, .025)
		for i := 0; i < 12; i++ {
			x := 1.68 + .158*float64(i)
			wc.box(ironL, ironL, x-.04, x+.04, hC+.03, hC+.09, 0, .025)
		}
		// 남쪽 포치
		m.Box(2.75, cy+.95, zb, 3.15, cy+1.3, zb+.52, iron, iron)
		gableA60(m, false, 2.75, cy+.95, 3.15, cy+1.3, zb+.52, .22, .02, lead, iron, MatSlate)
		wpo := wyA60(m, cy+1.3)
		wpo.arch(ironL, 2.95, zb, zb+.46, .24, true)
		wpo.arch(dark, 2.95, zb, zb+.42, .18, true)

	} else {
		// Hypothetical low timber nave. The later aisles and porch are absent.
		m.SetMat(MatPlank)
		m.Box(1, cy-.43, zb, 3.5, cy+.43, zb+.58, iron, iron)
		m.GableX(1, cy-.43, 3.5, cy+.43, zb+.58, .47, .065, lead, ironL)
		for i := 0; i < 10; i++ {
			x := 1.08 + .26*float64(i)
			m.Box(x-.034, cy+.43, zb, x+.034, cy+.48, zb+.58, strip, strip)
			if i%2 == 0 {
				wyA60(m, cy+.43).arch(dark, x+.12, zb+.24, zb+.49, .07, false)
			}
		}
		crossA60(m, 1, cy, zb+1.05, .15, false, ironL)
	}
	// 색슨 탑: 네 단
	m.Begin(2)
	m.SetMat(MatPlaster)
	const tx = 4.0
	stg := [][3]float64{{zb, 1.05, .5}, {1.05, 1.75, .485}, {1.75, 2.35, .47}, {2.35, 2.95, .455}}
	for k, s := range stg {
		z0, z1, h := s[0], s[1], s[2]
		m.Box(tx-h, cy-h, z0, tx+h, cy+h, z1, render, render)
		m.Box(tx-h-.015, cy-h-.015, z1-.035, tx+h+.015, cy+h+.015, z1, strip, strip)
		for i, w := range []wallA60{wxA60(m, tx+h), wyA60(m, cy+h)} {
			c0 := []float64{cy, tx}[i]
			f := h / .5
			// 모서리 귓돌: 길고 짧게 번갈아
			for j, z := 0, z0; z < z1-.12; j, z = j+1, z+.11 {
				for _, sd := range []float64{-1, 1} {
					if j%2 == 0 {
						w.rect(strip, c0+sd*h, c0+sd*(h-.035), z, z+.1)
					} else {
						w.rect(strip, c0+sd*h, c0+sd*(h-.09), z+.03, z+.07)
					}
				}
			}
			// 세로 벽기둥 띠
			ls := []float64{-.3 * f, -.15 * f, 0, .15 * f, .3 * f}
			for _, d := range ls {
				if k == 0 && math.Abs(d) < .2 && i == 0 {
					continue
				}
				w.rect(strip, c0+d-.013, c0+d+.013, z0, z1-.035)
			}
			switch k {
			case 0:
				if i == 0 {
					// 서쪽 문: 돌 띠를 두른 반원 아치
					w.archStrokeA60(strip, c0, zb, zb+.62, .34, .03, false)
					w.arch(dark, c0, zb, zb+.52, .2, false)
					w.rect(strip, c0-.17, c0+.17, zb+.33, zb+.36)
				} else {
					w.arch(dark, c0+.075*f, zb+.5, zb+.72, .05, false)
					w.arch(dark, c0-.075*f, zb+.5, zb+.72, .05, false)
				}
			case 1:
				// 단 아래쪽의 반원 아치 줄과 난간동자 쌍창
				for j := 0; j < 4; j++ {
					w.archStrokeA60(strip, c0+(-.225+.15*float64(j))*f, z0, z0+.22, .15*f+.026, .022, false)
				}
				w.arch(dark, c0-.075*f, z0+.32, z0+.56, .07, false)
				w.arch(dark, c0+.075*f, z0+.32, z0+.56, .07, false)
			case 2:
				// 삼각 머리 줄(돌 띠를 맞댄 뾰족 무늬)
				for j := 0; j < 4; j++ {
					s := c0 + (-.225+.15*float64(j))*f
					d := .075 * f
					w.poly(strip, [][2]float64{{s - d, z0}, {s - d + .024, z0}, {s + .012, z0 + .2}, {s - .012, z0 + .2}})
					w.poly(strip, [][2]float64{{s + d, z0}, {s + d - .024, z0}, {s - .012, z0 + .2}, {s + .012, z0 + .2}})
				}
				if i == 1 && civ.heritageYear >= 1650 {
					// 남쪽 면의 시계
					w.disc(hexc(0xd8b040), c0, z0+.4, .1, 12)
					w.disc(hexc(0x24304e), c0, z0+.4, .085, 12)
				} else {
					w.poly(dark, [][2]float64{{c0 - .035, z0 + .3}, {c0 + .035, z0 + .3}, {c0 + .035, z0 + .44}, {c0, z0 + .5}, {c0 - .035, z0 + .44}})
				}
			case 3:
				// 종루: 난간동자 기둥 사이의 좁은 아치 다섯
				for j := 0; j < 5; j++ {
					s := c0 + (-.24+.12*float64(j))*f
					w.arch(dark, s, z0+.14, z0+.46, .075, false)
				}
				for j := 0; j < 4; j++ {
					s := c0 + (-.18+.12*float64(j))*f
					w.rect(ironL, s-.014, s+.014, z0+.14, z0+.4)
				}
				w.rect(strip, c0-.3*f, c0+.3*f, z0+.1, z0+.13)
			}
		}
	}
	m.SetMat(MatStone)
	m.Box(tx-.47, cy-.47, 2.95, tx+.47, cy+.47, 3.0, ironL, lead)
	m.Crenel(tx-.47, cy-.47, tx+.47, cy+.47, 3.0, .075, ironL)
	m.Flag(tx-.3, cy-.3, 3.0, .7, pc)

	// 묘지: 비석들, 주목
	m.Begin(3)
	m.SetMat(MatCut)
	for i := 0; i < 22; i++ {
		a := float64(i)*2.4 + .5
		r := 1.55 + .45*math.Abs(math.Sin(float64(i)*1.7))
		x, y := 2.5+r*math.Cos(a)*1.05, cy+r*math.Sin(a)
		if y < cy+1.0 || x > 4.55 || (x > 2.7 && x < 3.2) {
			continue
		}
		m.Box(x-.035, y-.012, zb, x+.035, y+.012, zb+.1+.03*float64(i%3), hexc(0xa8a498), hexc(0xb8b4a8))
	}
	for _, q := range [][2]float64{{4.3, 3.3}, {4.45, 3.75}, {3.6, 4.1}, {3.9, 3.7}, {2.3, 4.2}, {1.7, 3.9}, {2.0, 4.45}, {1.3, 4.0}, {.9, 3.4}, {3.4, 4.45}} {
		m.Box(q[0]-.035, q[1]-.012, zb, q[0]+.035, q[1]+.012, zb+.12, hexc(0xa8a498), hexc(0xb8b4a8))
	}
	m.SetMat(MatLeaf)
	m.Cone(1.1, 3.6, zb+.1, .7, .26, 8, hexc(0x2f5a34))
	m.Cone(.75, 2.9, zb+.1, .6, .22, 8, hexc(0x346038))
	m.SetMat(MatBark)
	m.Rod(v3(1.1, 3.6, zb), v3(1.1, 3.6, zb+.15), .03, .03, 5, hexc(0x5a4530))
	m.Rod(v3(.75, 2.9, zb), v3(.75, 2.9, zb+.15), .03, .03, 5, hexc(0x5a4530))
	if civ.heritageYear >= 1100 {
		wa := wyA60(m, cy+.95)
		const hA, hC = zb + .7, zb + 1.25
		// 측랑 난간의 총안, 박공 십자가, 묘지 담과 문기둥, 무덤 십자가, 느릅나무
		m.SetMat(MatStone)
		for i := 0; i < 16; i++ {
			x := 1.68 + .118*float64(i)
			wa.box(ironL, ironL, x-.036, x+.036, hA, hA+.06, -.03, 0)
		}
		crossA60(m, .4, cy, zb+1.09, .16, false, ironL)
		crossA60(m, 1.6, cy, hC+.12, .14, false, ironL)
		crossA60(m, 2.95, cy+1.3, zb+.74, .12, true, ironL)

	}
	const nw = 26
	for i := 0; i < nw; i++ {
		a0, a1 := 2*math.Pi*float64(i)/nw, 2*math.Pi*float64(i+1)/nw
		p0 := v3(2.45+2.14*math.Cos(a0), cy+2.14*math.Sin(a0), 0)
		p1 := v3(2.45+2.14*math.Cos(a1), cy+2.14*math.Sin(a1), 0)
		if p0.Y > cy+1.9 && p0.X > 2.6 && p0.X < 3.4 {
			m.Box(p0.X-.03, p0.Y-.03, zb, p0.X+.03, p0.Y+.03, zb+.26, ironL, ironL)
			continue
		}
		w := wallA60{m, p0, p1.Sub(p0).Norm(), v3(math.Cos((a0+a1)/2), math.Sin((a0+a1)/2), 0), p1.Sub(p0).Len()}
		w.box(iron.Scale(.9), ironL, 0, w.l, zb-.04, zb+.13, -.04, 0)
	}
	m.SetMat(MatCut)
	for _, q := range [][2]float64{{4.2, 3.55}, {3.75, 4.3}, {2.1, 3.95}, {1.5, 4.25}, {2.45, 4.4}, {3.3, 3.9}, {4.5, 3.2}, {1.9, 4.5}} {
		crossA60(m, q[0], q[1], zb, .16, true, hexc(0xa8a498))
	}
	treeA60(m, 1.9, .75, zb, .8, hexc(0x4f7a3a))
	treeA60(m, .65, 2.0, zb, .7, hexc(0x58843e))
	treeA60(m, 3.1, .7, zb, .66, hexc(0x4a7436))
	swapXYA60(m)
	m0.Append(m)
}

// ---- 에스파냐: 세비야 황금의 탑 ----

// spanishWonderA60: 황금의 탑(토레 델 오로).
// 근거: 과달키비르 강가의 열두 모 망루. 알모하드 때(1220~21)의 굵은 첫째 몸통과 총안, 연대가 불확실한 가는 둘째 열두 모 몸통(녹색 타일 틀의 맹아치),
// 1760년의 원통 셋째 단과 금빛 돔. 금빛 석회 반죽 벽, 뾰족 지붕을 인 총안, 알카사르 쪽으로 이어지던 성벽(코라차, 1821년 철거 — 중세 모습으로 넣음).
func spanishWonderA60(m *Mesh, civ *CivData, pc RGB) {
	wall, trim := hexc(0xe4cc94), hexc(0xc6a468)
	brick := hexc(0xb8784e)
	green := hexc(0x3f8a6c)
	dark := hexc(0x221c18)
	gold := hexc(0xe6b62e)
	const cx, cy, zb = 2.2, 2.5, .14
	const r1, r2, r3 = .86, .44, .22
	const z1, z2, z3 = zb + 2.25, zb + 3.2, zb + 3.72

	// 강둑(알베로 흙 깐 선착장)과 강물
	m.Begin(0)
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 3.75, 4.9, zb, hexc(0xa89878), hexc(0xd6b878))
	m.SetMat(MatFlat)
	water := hexc(0x4f7f9c)
	m.Box(3.75, .1, 0, 4.9, 4.9, .03, water, water)
	for i := 0; i < 7; i++ {
		y := .5 + .62*float64(i)
		x := 4.0 + .3*math.Abs(math.Sin(float64(i)*1.9))
		flatA60(m, hexc(0x7fa8c0), x, y, x+.4, y+.03, .034)
	}
	m.SetMat(MatStone)
	m.Box(3.6, .1, 0, 3.75, 4.9, zb+.03, hexc(0xa8a090), hexc(0xb8b0a0))
	// 물로 내려가는 계단과 배 매는 말뚝
	for k := 0; k < 3; k++ {
		f := float64(k)
		m.Box(3.75+f*.07, 3.5, 0, 3.82+f*.07, 4.0, zb-.03-f*.035, hexc(0xa8a090), hexc(0xb8b0a0))
	}
	m.SetMat(MatPlank)
	for _, y := range []float64{.8, 1.6, 3.2} {
		m.Cylinder(3.68, y, zb+.03, .12, .025, 5, hexc(0x5a4530))
	}

	// 코라차 성벽: 알카사르 쪽으로 이어지던 성벽의 한 토막과 쪽문
	m.Begin(1)
	m.SetMat(MatPlaster)
	m.Box(.1, cy-.13, zb, cx-.7, cy+.13, zb+.95, wall.Scale(.95), wall.Scale(.9))
	m.Crenel(.1, cy-.13, cx-.7, cy+.13, zb+.95, .07, wall.Scale(.95))
	wco := wyA60(m, cy+.13)
	wco.arch(trim, .8, zb, zb+.5, .26, true)
	wco.arch(dark, .8, zb, zb+.44, .18, true)
	wco.rect(trim, .1, cx-.7, zb+.82, zb+.86)

	// 첫째 몸통: 열두 모, 살짝 벌어진 밑동, 위쪽 띠 안의 쌍 맹아치와 창
	loftA60(m, cx, cy, 12, 0, wall, true, [2]float64{zb, r1 + .05}, [2]float64{zb + .3, r1}, [2]float64{z1, r1})
	loftA60(m, cx, cy, 12, 0, trim, false, [2]float64{z1 - .08, r1 + .02}, [2]float64{z1, r1 + .02})
	loftA60(m, cx, cy, 12, 0, trim, false, [2]float64{zb + 1.42, r1 + .015}, [2]float64{zb + 1.47, r1 + .015})
	for k, w := range polyWallsA60(m, cx, cy, r1, 12, 0) {
		if w.vis() {
			c0 := w.l / 2
			w.rect(wall.Scale(1.06), .04, w.l-.04, zb+1.56, z1-.14)
			w.rect(trim, .04, w.l-.04, zb+2.04, zb+2.07)
			for _, d := range []float64{-.095, .095} {
				w.arch(brick, c0+d, zb+1.6, zb+2.0, .15, true)
				w.arch(wall.Scale(.9), c0+d, zb+1.6, zb+1.96, .11, true)
				if k%2 == 0 {
					w.arch(dark, c0+d, zb+1.66, zb+1.88, .05, true)
				}
			}
			if k%2 == 1 {
				w.arch(brick, c0, zb+.95, zb+1.3, .13, false)
				w.arch(dark, c0, zb+.98, zb+1.25, .08, false)
				w.rect(dark, c0-.012, c0+.012, zb+.45, zb+.68)
			} else {
				w.rect(dark, c0-.012, c0+.012, zb+.95, zb+1.2)
			}
			if k == 3 {
				// 문과 계단
				w.arch(trim, c0, zb, zb+.52, .24, false)
				w.arch(dark, c0, zb, zb+.46, .16, false)
			}
		}
		// 총안: 뾰족 지붕을 인 성가퀴(면마다 셋)
		for j := 0; j < 3; j++ {
			s := w.l * (float64(j) + .5) / 3
			w.box(wall, wall, s-.05, s+.05, z1, z1+.15, -.08, 0)
			w.gablet(wall, wall.Scale(.92), s, .1, z1+.15, .07, -.08, 0)
		}
	}
	// 둘째 몸통: 가는 열두 모, 녹색 타일 틀 속 맹아치
	m.Begin(2)
	loftA60(m, cx, cy, 12, 0, wall, true, [2]float64{z1, r2}, [2]float64{z2, r2})
	loftA60(m, cx, cy, 12, 0, trim, false, [2]float64{z2 - .06, r2 + .015}, [2]float64{z2, r2 + .015})
	loftA60(m, cx, cy, 12, 0, trim, false, [2]float64{z1, r2 + .02}, [2]float64{z1 + .1, r2 + .02})
	for k, w := range polyWallsA60(m, cx, cy, r2, 12, 0) {
		if w.vis() {
			c0 := w.l / 2
			w.rect(green, .025, w.l-.025, z1+.3, z2-.14)
			w.arch(brick, c0, z1+.32, z2-.18, w.l-.09, true)
			w.arch(wall.Scale(.92), c0, z1+.32, z2-.22, w.l-.13, true)
			if k%2 == 0 {
				w.arch(dark, c0, z1+.36, z2-.32, .05, true)
			}
		}
		w.box(wall, wall, w.l/2-.045, w.l/2+.045, z2, z2+.12, -.06, 0)
		w.gablet(wall, wall.Scale(.92), w.l/2, .09, z2+.12, .06, -.06, 0)
	}
	if civ.heritageYear >= 1760 {
		// 셋째 단: 원통과 금빛 돔, 꼭대기 장식
		m.Cylinder(cx, cy, z2, z3-z2, r3, 12, wall)
		m.Cylinder(cx, cy, z3-.05, .06, r3+.025, 12, trim)
		for k, w := range polyWallsA60(m, cx, cy, r3*1.02, 12, 0) {
			if w.vis() {
				if k%2 == 0 {
					w.rect(dark, w.l/2-.022, w.l/2+.022, z2+.16, z2+.36)
				} else {
					w.rect(trim, w.l/2-.016, w.l/2+.016, z2+.02, z3-.06)
				}
			}
		}
		m.SetMat(MatMetal)
		m.Dome(cx, cy, z3+.01, r3*.95, .22, 12, gold)
		m.Cylinder(cx, cy, z3+.22, .08, .03, 6, gold)
		m.Sphere(cx, cy, z3+.33, .035, 6, gold)
		m.Rod(v3(cx, cy, z3+.35), v3(cx, cy, z3+.52), .008, .005, 4, gold)

	}
	// 선착장의 야자나무, 강의 작은 배, 깃발
	m.Begin(3)
	palmA60(m, 3.2, 1.0, zb, .9)
	palmA60(m, .6, 4.5, zb, 1.0)
	palmA60(m, 1.25, 3.7, zb, .8)
	m.SetMat(MatPlank)
	hull := hexc(0x6a4a2c)
	bx, by := 4.3, 2.4
	m.Face(hull, v3(bx-.1, by-.4, .03), v3(bx+.1, by-.4, .03), v3(bx+.14, by, .03), v3(bx+.1, by+.4, .03), v3(bx-.1, by+.4, .03), v3(bx-.14, by, .03))
	for _, sd := range []float64{-1, 1} {
		m.Face(hull.Scale(.85), v3(bx+sd*.1, by-.4, .03), v3(bx+sd*.14, by, .03), v3(bx+sd*.16, by, .14), v3(bx+sd*.11, by-.46, .17))
		m.Face(hull.Scale(.85), v3(bx+sd*.1, by+.4, .03), v3(bx+sd*.14, by, .03), v3(bx+sd*.16, by, .14), v3(bx+sd*.11, by+.46, .17))
	}
	m.Face(hull.Scale(.8), v3(bx-.1, by+.4, .03), v3(bx+.1, by+.4, .03), v3(bx+.11, by+.46, .17), v3(bx-.11, by+.46, .17))
	m.Face(hull.Scale(.8), v3(bx-.1, by-.4, .03), v3(bx+.1, by-.4, .03), v3(bx+.11, by-.46, .17), v3(bx-.11, by-.46, .17))
	m.Rod(v3(bx, by, .05), v3(bx, by, .75), .015, .01, 4, hexc(0x5a4530))
	m.Rod(v3(bx, by-.3, .62), v3(bx, by+.3, .68), .01, .01, 4, hexc(0x5a4530))
	m.SetMat(MatCloth)
	m.Face(hexc(0xe8dcc0), v3(bx, by-.28, .62), v3(bx, by+.28, .67), v3(bx+.05, by+.24, .3), v3(bx+.05, by-.24, .28))
	// 흙다짐 벽의 켜 줄과 총안 밑 맹아치 띠, 문 앞 계단
	m.SetMat(MatFlat)
	for _, w := range polyWallsA60(m, cx, cy, r1, 12, 0) {
		if !w.vis() {
			continue
		}
		for _, z := range []float64{.45, .78, 1.1} {
			w.rect(trim.Scale(1.08), 0, w.l, zb+z, zb+z+.012)
		}
		for j := 0; j < 5; j++ {
			w.arch(brick, w.l*(float64(j)+.5)/5, z1-.2, z1-.1, w.l*.13, false)
		}
		w.rect(trim, 0, .018, zb+.3, z1-.08)
		w.rect(trim, w.l-.018, w.l, zb+.3, z1-.08)
	}
	m.SetMat(MatStone)
	for k := 0; k < 3; k++ {
		f := float64(k)
		m.Box(cx-.2, cy+r1*.966, 0, cx+.2, cy+r1*.966+.2-f*.06, zb+.1-f*.035, trim, trim.Scale(1.08))
	}
	// 코라차의 사각 망루
	m.SetMat(MatPlaster)
	m.Box(.3, cy-.26, zb, .82, cy+.26, zb+1.3, wall.Scale(.95), wall.Scale(.9))
	m.Crenel(.3, cy-.26, .82, cy+.26, zb+1.3, .07, wall.Scale(.95))
	wtw := wyA60(m, cy+.26)
	wtw.rect(trim, .3, .82, zb+1.14, zb+1.18)
	wtw.rect(dark, .545, .575, zb+.7, zb+.92)
	wxA60(m, .82).rect(dark, cy-.015, cy+.015, zb+.98, zb+1.14)
	// 강을 가로질러 걸던 쇠사슬, 선착장의 통과 궤짝, 노 젓는 배
	m.SetMat(MatMetal)
	chain := []V3{v3(cx+.84, cy-.2, zb+.5), v3(3.2, cy-.3, zb+.28), v3(3.68, cy-.36, zb+.2), v3(4.2, cy-.42, .08), v3(4.9, cy-.5, .04)}
	for i := 0; i+1 < len(chain); i++ {
		m.Rod(chain[i], chain[i+1], .013, .013, 4, hexc(0x3a3a3e))
	}
	m.SetMat(MatPlank)
	for i, q := range [][2]float64{{3.3, 2.9}, {3.42, 2.98}, {3.3, 3.08}, {3.38, 1.9}, {3.2, 1.75}} {
		m.Cylinder(q[0], q[1], zb, .13, .05, 8, hexc(0x7a5a36).Scale(1-.06*float64(i%2)))
		m.Cylinder(q[0], q[1], zb+.05, .02, .053, 8, hexc(0x3a3a3e))
	}
	m.Box(3.1, 3.3, zb, 3.28, 3.48, zb+.14, hexc(0x8a6a40), hexc(0x9a7a4c))
	m.Box(3.14, 3.34, zb+.14, 3.26, 3.46, zb+.24, hexc(0x7a5a36), hexc(0x8a6a40))
	gx, gy := 4.45, 4.0
	m.Face(hull, v3(gx-.08, gy-.5, .04), v3(gx+.08, gy-.5, .04), v3(gx+.12, gy, .04), v3(gx+.08, gy+.5, .04), v3(gx-.08, gy+.5, .04), v3(gx-.12, gy, .04))
	for _, sd := range []float64{-1, 1} {
		m.Face(hull.Scale(.85), v3(gx+sd*.08, gy-.5, .03), v3(gx+sd*.12, gy, .03), v3(gx+sd*.13, gy, .12), v3(gx+sd*.09, gy-.56, .15))
		m.Face(hull.Scale(.85), v3(gx+sd*.08, gy+.5, .03), v3(gx+sd*.12, gy, .03), v3(gx+sd*.13, gy, .12), v3(gx+sd*.09, gy+.56, .15))
		for k := 0; k < 5; k++ {
			y := gy - .3 + .15*float64(k)
			m.Rod(v3(gx+sd*.12, y, .12), v3(gx+sd*.34, y+.05, .03), .006, .006, 3, hexc(0xc8b080))
		}
	}
	palmA60(m, 3.25, 4.55, zb, .85)
	palmA60(m, .5, 1.2, zb, .9)
	m.Flag(cx+.36, cy+.1, z2, .5, pc)
}

// ---- 포르투갈: 벨렝 탑 ----

// bartizanA60: 벨렝 탑의 모서리 망대(구아리타). 까치발로 내민 원통과 골이 진 멜론 꼴 돔
func bartizanA60(m *Mesh, x, y, z0, r float64, stone, trim RGB) {
	m.Lathe(x, y, z0-r*2.6, r*2.6, [][2]float64{{0, r * .15}, {.5, r * .55}, {1, r * 1.05}}, 8, stone, false)
	m.Cylinder(x, y, z0, r*3, r, 8, stone)
	m.Cylinder(x, y, z0+r*2.7, r*.4, r*1.12, 8, trim)
	m.Lathe(x, y, z0+r*3.1, r*1.5, [][2]float64{{0, r * 1.05}, {.3, r * 1.0}, {.6, r * .75}, {.85, r * .4}, {1, 0}}, 8, stone, false)
	m.Sphere(x, y, z0+r*4.75, r*.28, 5, trim)
	for _, w := range polyWallsA60(m, x, y, r*.94, 8, math.Pi/8) {
		if w.vis() {
			w.rect(hexc(0x221c18), w.l/2-r*.14, w.l/2+r*.14, z0+r*.9, z0+r*2.1)
		}
	}
}

// portugueseWonderA60: 벨렝 탑.
// 근거: 타구스강 물 위에 선 리오스 석회암 요새(1514~19, 마누엘 양식). 강 쪽으로 뻗은 육각 보루(물가의 포문 줄, 그리스도 기사단 십자가를 새긴 방패 꼴 성가퀴,
// 모서리마다 멜론 돔 망대)와 뒤쪽의 네 층 사각 탑(남쪽 면의 일곱 아치 베네치아식 발코니, 다른 면의 작은 발코니, 3층 쌍창과 왕실 문장,
// 까치발 회랑과 모서리 망대, 물러난 꼭대기 층), 밧줄 무늬 돌림띠. 보루(남쪽, 강)가 +y, 동쪽 도개교와 나무 다리가 +x.
func portugueseWonderA60(m *Mesh, civ *CivData, pc RGB) {
	stone, trim := hexc(0xebe4d0), hexc(0xcabfa4)
	dark := hexc(0x221c18)
	cross := hexc(0xb02a22)
	const hB = .92 // 보루 테라스 높이
	const tx0, tx1, ty0, ty1 = 2.0, 3.0, .95, 1.95
	const tzT = 2.55 // 탑 회랑 높이

	// 강물과 뒤쪽 모래톱, 나무 다리
	m.Begin(0)
	m.SetMat(MatFlat)
	water := hexc(0x4a7896)
	m.Box(.1, .1, 0, 4.9, 4.9, .03, water, water)
	for i := 0; i < 10; i++ {
		x := .4 + .45*float64(i)
		y := 4.3 + .3*math.Sin(float64(i)*2.1)
		if i%2 == 0 {
			y = 2.0 + 1.6*math.Abs(math.Sin(float64(i)*1.3))
			x = .3 + .12*float64(i)
		}
		flatA60(m, hexc(0x7aa4bc), x, y, x+.35, y+.03, .034)
	}
	m.SetMat(MatGround)
	m.Box(.1, .1, 0, 4.9, .7, .07, hexc(0xc8b88c), hexc(0xd8c898))
	m.Box(3.9, .1, 0, 4.9, 1.2, .07, hexc(0xc8b88c), hexc(0xd8c898))
	m.SetMat(MatPlank)
	plank := hexc(0x7a5c3a)
	m.Box(3.62, 1.72, .3, 4.3, 1.9, .34, plank, plank.Scale(1.1))
	m.Box(4.12, 1.0, .3, 4.3, 1.72, .34, plank, plank.Scale(1.1))
	for _, q := range [][2]float64{{3.85, 1.74}, {3.85, 1.88}, {4.28, 1.88}, {4.14, 1.4}, {4.28, 1.4}} {
		m.Cylinder(q[0], q[1], .03, .36, .018, 4, plank.Scale(.8))
	}

	// 보루: 육각 평면
	m.Begin(1)
	m.SetMat(MatCut)
	bp := []V3{v3(1.45, 1.45, 0), v3(3.55, 1.45, 0), v3(3.82, 3.3, 0), v3(2.95, 4.35, 0), v3(2.05, 4.35, 0), v3(1.18, 3.3, 0)}
	ctr := v3(2.5, 2.9, 0)
	topPts := make([]V3, len(bp))
	for i, p := range bp {
		topPts[i] = v3(p.X, p.Y, hB)
	}
	m.primBegin()
	m.Face(stone.Scale(.97), topPts...)
	m.primEnd()
	for i := range bp {
		p0, p1 := bp[i], bp[(i+1)%len(bp)]
		u := p1.Sub(p0).Norm()
		n := v3(u.Y, -u.X, 0)
		if n.Dot(p0.Add(p1).Mul(.5).Sub(ctr)) < 0 {
			n = n.Mul(-1)
		}
		w := wallA60{m, p0, u, n, p1.Sub(p0).Len()}
		m.primBegin()
		m.Face(stone, w.p(0, .03, 0), w.p(w.l, .03, 0), w.p(w.l, hB, 0), w.p(0, hB, 0))
		m.primEnd()
		// 물가의 포문 줄, 밧줄 돌림띠, 방패 꼴 성가퀴
		w.box(trim, trim, 0, w.l, .56, .61, 0, .025)
		w.box(trim, trim, 0, w.l, hB-.04, hB+.02, 0, .03)
		if w.vis() {
			np := int(w.l/.42 + .5)
			for j := 0; j < np; j++ {
				s := w.l * (float64(j) + .5) / float64(np)
				w.rect(trim, s-.075, s+.075, .26, .46)
				w.rect(dark, s-.055, s+.055, .28, .42)
			}
			w.rect(trim.Scale(.9), 0, w.l, .03, .1)
		}
		nm := int(w.l/.22 + .5)
		for j := 0; j < nm; j++ {
			s := w.l * (float64(j) + .5) / float64(nm)
			if s < .16 || s > w.l-.16 {
				continue
			}
			w.box(stone, stone, s-.07, s+.07, hB+.02, hB+.2, -.05, .01)
			w.gablet(stone, stone, s, .14, hB+.2, .035, -.05, .01)
			if w.vis() {
				wm := w
				wm.o = wm.o.Add(w.n.Mul(.01))
				wm.rect(cross, s-.012, s+.012, hB+.06, hB+.18)
				wm.rect(cross, s-.04, s+.04, hB+.11, hB+.135)
			}
		}
		if i == 1 {
			// 동쪽 문과 도개교
			w.arch(trim, .34, .34, .82, .26, false)
			w.arch(dark, .34, .34, .76, .18, false)
		}
	}
	for i, p := range bp {
		if i < 2 {
			continue
		}
		d := p.Sub(ctr).Norm().Mul(.04)
		bartizanA60(m, p.X+d.X, p.Y+d.Y, hB-.05, .095, stone, trim)
	}
	// 테라스: 가운데 안뜰 구멍(난간과 소첨탑), 강을 보는 성모상 감실
	m.SetMat(MatFlat)
	flatA60(m, hexc(0x3a342c), 2.15, 2.55, 2.85, 3.35, hB+.004)
	m.SetMat(MatCut)
	m.Box(2.11, 2.51, hB, 2.89, 2.55, hB+.09, trim, stone)
	m.Box(2.11, 3.35, hB, 2.89, 3.39, hB+.09, trim, stone)
	m.Box(2.11, 2.51, hB, 2.15, 3.39, hB+.09, trim, stone)
	m.Box(2.85, 2.51, hB, 2.89, 3.39, hB+.09, trim, stone)
	for _, q := range [][2]float64{{2.13, 2.53}, {2.87, 2.53}, {2.13, 3.37}, {2.87, 3.37}, {2.5, 2.53}, {2.13, 2.95}, {2.87, 2.95}} {
		pinA60(m, q[0], q[1], hB+.09, .045, .12, stone)
	}
	m.Box(2.42, 3.4, hB, 2.58, 3.54, hB+.12, trim, stone)
	m.Rod(v3(2.5, 3.47, hB+.12), v3(2.5, 3.47, hB+.3), .028, .018, 5, stone)
	m.Sphere(2.5, 3.47, hB+.32, .024, 5, stone)
	for _, q := range [][2]float64{{-.07, -.06}, {.07, -.06}, {-.07, .06}, {.07, .06}} {
		m.Cylinder(2.5+q[0], 3.47+q[1], hB+.12, .26, .01, 4, trim)
	}
	m.Pyramid(2.41, 3.39, 2.59, 3.55, hB+.38, .14, stone)

	// 탑: 네 층
	m.Begin(2)
	m.Box(tx0, ty0, .03, tx1, ty1, tzT, stone, stone)
	const f2, f3 = 1.5, 2.02
	for _, z := range []float64{f2, f3} {
		m.Box(tx0-.02, ty0-.02, z-.04, tx1+.02, ty1+.02, z, trim, trim)
	}
	txc, tyc := (tx0+tx1)/2, (ty0+ty1)/2
	ws, we := wyA60(m, ty1), wxA60(m, tx1)
	// 남쪽 면: 1층 문, 2층 일곱 아치 발코니, 3층 쌍창과 왕실 문장
	ws.arch(trim, txc, hB, 1.32, .2, false)
	ws.arch(dark, txc, hB, 1.27, .14, false)
	for _, d := range []float64{-.32, .32} {
		ws.rect(dark, txc+d-.03, txc+d+.03, 1.08, 1.26)
	}
	ws.rect(dark, tx0+.1, tx1-.1, f2+.08, f2+.4)
	for j := 0; j < 6; j++ {
		ws.box(trim, trim, tx0+.12+.152*float64(j)-.02, tx0+.12+.152*float64(j)+.02, f2-.08, f2+.02, 0, .13)
	}
	ws.box(stone, stone, tx0+.06, tx1-.06, f2+.02, f2+.06, 0, .17)
	ws.box(stone, trim, tx0+.06, tx1-.06, f2+.06, f2+.16, .14, .17)
	ws.box(stone, trim, tx0+.06, tx0+.09, f2+.06, f2+.16, 0, .17)
	ws.box(stone, trim, tx1-.09, tx1-.06, f2+.06, f2+.16, 0, .17)
	for j := 0; j <= 7; j++ {
		s := tx0 + .075 + (tx1-tx0-.15)*float64(j)/7
		ws.box(stone, stone, s-.012, s+.012, f2+.16, f2+.36, .145, .168)
	}
	ws.box(stone, trim, tx0+.05, tx1-.05, f2+.36, f2+.42, .0, .18)
	wsb := wyA60(m, ty1+.17)
	for j := 0; j < 7; j++ {
		s := tx0 + .075 + (tx1-tx0-.15)*(float64(j)+.5)/7
		wsb.rect(dark, s-.03, s+.03, f2+.075, f2+.145)
		wsb.arch(trim, s, f2+.3, f2+.37, .1, false)
	}
	leanA60(m, tx0+.05, ty1+.18, tx1-.05, ty1+.18, 0, -.18, f2+.42, f2+.5, trim, stone, MatCut)
	for _, d := range []float64{-.27, .27} {
		ws.biforaA60(trim, dark, txc+d, f3+.12, f3+.36, .16, 2, false)
		ws.disc(hexc(0xd8b040), txc+d*.52, f3+.3, .028, 8)
	}
	ws.rect(trim, txc-.07, txc+.07, f3+.1, f3+.4)
	ws.poly(hexc(0xa8a08c), [][2]float64{{txc - .05, f3 + .36}, {txc + .05, f3 + .36}, {txc + .05, f3 + .2}, {txc, f3 + .13}, {txc - .05, f3 + .2}})
	ws.rect(cross, txc-.008, txc+.008, f3+.19, f3+.33)
	ws.rect(cross, txc-.03, txc+.03, f3+.26, f3+.275)
	// 동쪽 면: 작은 발코니와 창
	we.rect(dark, tyc-.03, tyc+.03, 1.08, 1.28)
	we.arch(trim, tyc, f2+.06, f2+.4, .2, false)
	we.arch(dark, tyc, f2+.06, f2+.36, .14, false)
	we.box(stone, stone, tyc-.16, tyc+.16, f2+.02, f2+.06, 0, .1)
	we.box(stone, trim, tyc-.16, tyc+.16, f2+.06, f2+.16, .08, .1)
	we.box(trim, trim, tyc-.1, tyc-.06, f2-.06, f2+.02, 0, .08)
	we.box(trim, trim, tyc+.06, tyc+.1, f2-.06, f2+.02, 0, .08)
	for _, d := range []float64{-.27, .27} {
		we.biforaA60(trim, dark, tyc+d, f3+.12, f3+.36, .16, 2, false)
	}
	we.disc(hexc(0xd8b040), tyc, f3+.26, .035, 8)
	// 까치발로 내민 회랑과 방패 성가퀴, 모서리 망대
	m.Box(tx0-.05, ty0-.05, tzT-.1, tx1+.05, ty1+.05, tzT+.03, trim, stone)
	for i, w := range []wallA60{wyA60(m, ty1+.05), wxA60(m, tx1+.05), wyA60(m, ty0-.05), wxA60(m, tx0-.05)} {
		s0 := []float64{tx0, ty0, tx0, ty0}[i]
		for j := 0; j < 9; j++ {
			s := s0 + (float64(j)+.5)/9
			if i < 2 {
				w.rect(dark, s-.03, s+.03, tzT-.1, tzT-.05)
			}
			if j == 0 || j == 8 {
				continue
			}
			d0, d1 := -.045, 0.
			if i >= 2 {
				d0, d1 = 0, .045
			}
			w.box(stone, stone, s-.042, s+.042, tzT+.03, tzT+.17, d0, d1)
			w.gablet(stone, stone, s, .084, tzT+.17, .03, d0, d1)
			if i < 2 {
				w.rect(cross, s-.009, s+.009, tzT+.06, tzT+.15)
				w.rect(cross, s-.028, s+.028, tzT+.1, tzT+.118)
			}
		}
	}
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		bartizanA60(m, txc+c[0]*.53, tyc+c[1]*.53, tzT-.08, .085, stone, trim)
	}
	// 물러난 꼭대기 층: 뾰족 성가퀴와 모서리 소탑
	const ux0, ux1, uy0, uy1, uz = tx0 + .2, tx1 - .2, ty0 + .2, ty1 - .2, tzT + .55
	m.Box(ux0, uy0, tzT, ux1, uy1, uz, stone, stone)
	m.Box(ux0-.02, uy0-.02, uz-.05, ux1+.02, uy1+.02, uz, trim, stone)
	wyA60(m, uy1).biforaA60(trim, dark, txc, tzT+.14, tzT+.38, .18, 2, false)
	wxA60(m, ux1).biforaA60(trim, dark, tyc, tzT+.14, tzT+.38, .18, 2, false)
	for i, w := range []wallA60{wyA60(m, uy1+.02), wxA60(m, ux1+.02), wyA60(m, uy0-.02), wxA60(m, ux0-.02)} {
		s0 := []float64{ux0, uy0, ux0, uy0}[i]
		d0, d1 := -.04, 0.
		if i >= 2 {
			d0, d1 = 0, .04
		}
		for j := 1; j < 5; j++ {
			s := s0 + .6*float64(j)/5
			w.box(stone, stone, s-.035, s+.035, uz, uz+.09, d0, d1)
			w.gablet(stone, stone, s, .07, uz+.09, .05, d0, d1)
		}
	}
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		px, py := txc+c[0]*.3, tyc+c[1]*.3
		m.Cylinder(px, py, uz-.1, .3, .05, 8, stone)
		m.Lathe(px, py, uz+.2, .12, [][2]float64{{0, .056}, {.4, .045}, {.8, .02}, {1, 0}}, 8, stone, false)
		m.Sphere(px, py, uz+.33, .014, 4, trim)
	}
	m.Begin(3)
	m.Flag(txc, tyc, uz, .8, pc)
}

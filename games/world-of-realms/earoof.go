package main

import "math"

// 동아시아 곡선 지붕(견본): 처마 곡선(앙곡·안허리곡), 오목한 지붕면, 팔작 합각, 용마루·추녀마루와
// 마루 끝 장식을 문명마다 다른 값으로 만든다. 지붕면 한 장을 격자로 쪼개 굽힌다.
// 용마루 방향을 a, 그와 직각을 b로 놓고 계산한 뒤 세계 좌표로 옮긴다.

const (
	eaHip      = iota // 우진각(무전·요세무네)
	eaHipGable        // 팔작(헐산·이리모야)
	eaGable           // 맞배(현산·기리즈마)
)

// 용마루 끝 장식
const (
	ornNone   = iota
	ornChiwen // 치미: 안으로 말린 큰 꼬리(당·송·요·고려)
	ornDragon // 정문: 용머리가 마루를 물고 꼬리가 바깥으로 말린다(명) + 추녀마루 잡상
	ornKorean // 취두 + 흰 양성 마루 + 추녀마루 잡상(조선 궁궐)
	ornOni    // 오니가와라: 마루 끝에 세운 판(일본)
	ornShachi // 샤치호코: 금빛 물고기(일본 성)
	ornHanUp  // 한대: 곧은 마루 끝이 살짝 들린다
)

type eaRoofP struct {
	form        int
	o           float64 // 처마 내밀기(벽선 밖)
	pitch       float64 // 용마루 높이 = 벽선에서 용마루까지 수평 거리 × pitch
	lift        float64 // 모서리 처마 들림
	liftL       float64 // 들림이 퍼지는 길이(모서리에서 처마를 따라)
	liftP       float64 // 들림 곡선 지수(클수록 모서리에 몰린다)
	flare       float64 // 모서리 처마가 평면에서 밖으로 뻗는 양(안허리곡)
	tip         float64 // 추녀 끝이 위로 말려 솟는 길이(강남식)
	sag         float64 // 지붕면 오목함(0 곧음 ~ 1)
	gableV      float64 // 팔작: 합각 아랫선 위치(처마→용마루 0~1)
	rSag        float64 // 용마루 가운데 처짐(+)
	roof        RGB     // 기와
	eave        RGB     // 처마 끝(서까래 마구리·박공널)
	gable       RGB     // 합각 벽
	ridge       RGB     // 마루 옆면(조선 양성은 흰색)
	ridgeT      RGB     // 마루 윗면
	ridgeH      float64 // 용마루 높이
	hips        bool    // 추녀·내림마루
	orn         int
	ornC        RGB
	eaveT       float64 // 처마 두께
	rollSpacing float64 // 우진각지붕 수키와 열의 간격(0이면 재질로만 표현)
	figs        int     // 추녀마루 잡상 수
	gLine       RGB     // 합각에 그을 세로 살·아랫 인방 색(0이면 처마 색)
	mat         Mat     // 지붕 재질(0이면 기와; 노송 껍질·널·이엉)
}

// eaRoof는 벽 위 사각형(x0..x1, y0..y1, 벽 높이 z0)에 지붕을 씌우고 용마루 꼭대기 높이(z0 기준)를 돌려준다.
func eaRoof(m *Mesh, p *eaRoofP, x0, y0, x1, y1, z0 float64) float64 {
	defer m.primBegin().primEnd()
	alongX := x1-x0 >= y1-y0
	var a0, a1, b0, b1 float64
	if alongX {
		a0, a1, b0, b1 = x0, x1, y0, y1
	} else {
		a0, a1, b0, b1 = y0, y1, x0, x1
	}
	W := func(a, b, z float64) V3 {
		if alongX {
			return v3(a, b, z)
		}
		return v3(b, a, z)
	}
	o := p.o
	A0, A1, B0, B1 := a0-o, a1+o, b0-o, b1+o
	r := (B1 - B0) / 2
	H := (b1 - b0) / 2 * p.pitch
	zR := z0 + H
	g := func(v float64) float64 { return (1-p.sag)*v + p.sag*v*v }
	// 처마 높이: 벽선(처마에서 o 들어온 곳)에서 지붕면이 벽 위를 살짝 덮도록 거꾸로 구한다
	gw := g(o / r)
	zE := (z0 + 0.02 - zR*gw) / (1 - gw)
	vg := 1.0
	switch p.form {
	case eaHipGable:
		vg = p.gableV
	case eaGable:
		vg = 0
	}
	lift, flare, tip := p.lift, p.flare, p.tip
	if p.form == eaGable {
		lift, flare, tip = 0, 0, 0
	}
	kd := func(v float64) float64 { return (1 - v) * (1 - v) }
	cw := func(dc, L float64) float64 {
		if L <= 1e-6 {
			return 0
		}
		w := clamp01(1 - dc/L)
		return math.Pow(w, p.liftP)
	}
	midA := (A0 + A1) / 2
	// 긴 면: side=+1 앞(b 큰 쪽), -1 뒤. (u,v) → 점
	long := func(side, u, v float64) V3 {
		d := v * r
		aL, aR := A0+math.Min(v, vg)*r, A1-math.Min(v, vg)*r
		a := aL + (aR-aL)*u
		b := ternF(side > 0, B1-d, B0+d)
		z := zE + (zR-zE)*g(v)
		if v >= 0.999 && p.rSag != 0 {
			t := (a - midA) / ((aR - aL) / 2)
			z -= p.rSag * (1 - t*t)
		}
		dc := math.Min(a-aL, aR-a)
		half := (aR - aL) / 2
		wl := cw(dc, p.liftL)
		ws := cw(dc, math.Min(p.liftL, half))
		k := kd(v)
		z += lift * wl * k
		b += side * flare * wl * k
		if a < midA {
			a -= flare * ws * k
		} else {
			a += flare * ws * k
		}
		return W(a, b, z)
	}
	// 끝면(우진각·팔작): side=-1 a0 쪽, +1 a1 쪽. v는 0~vg
	end := func(side, u, v float64) V3 {
		d := v * r
		a := ternF(side > 0, A1-d, A0+d)
		bL, bR := B0+d, B1-d
		b := bL + (bR-bL)*u
		z := zE + (zR-zE)*g(v)
		dc := math.Min(b-bL, bR-b)
		half := (bR - bL) / 2
		wl := cw(dc, p.liftL)
		ws := cw(dc, math.Min(p.liftL, half))
		k := kd(v)
		z += lift * wl * k
		a += side * flare * wl * k
		if b < (B0+B1)/2 {
			b -= flare * ws * k
		} else {
			b += flare * ws * k
		}
		return W(a, b, z)
	}
	nu, nv := 10, 7
	if !hdModels {
		nu, nv = 4, 3
	}
	grid := func(f func(u, v float64) V3, nu, nv int, v1 float64, c RGB) {
		defer m.SmoothEnd(m.smoothBeginN(16))
		pts := make([][]V3, nu+1)
		for i := range pts {
			pts[i] = make([]V3, nv+1)
			for j := range pts[i] {
				pts[i][j] = f(float64(i)/float64(nu), v1*float64(j)/float64(nv))
			}
		}
		for i := 0; i < nu; i++ {
			for j := 0; j < nv; j++ {
				q00, q10, q11, q01 := pts[i][j], pts[i+1][j], pts[i+1][j+1], pts[i][j+1]
				if q11.Sub(q01).Len() < 1e-7 {
					m.Face(c, q00, q10, q11)
				} else {
					m.Face(c, q00, q10, q11, q01)
				}
			}
		}
	}
	rmat := MatTile
	if p.mat != 0 {
		rmat = p.mat
	}
	old := m.SetMat(rmat)
	defer m.SetMat(old)
	for _, s := range []float64{1, -1} {
		s := s
		grid(func(u, v float64) V3 { return long(s, u, v) }, nu, nv, 1, p.roof.Scale(ternF(s > 0, 1, 0.97)))
	}
	if vg > 0 {
		ne := max(3, int(math.Round(float64(nv)*vg)))
		for _, s := range []float64{1, -1} {
			s := s
			grid(func(u, v float64) V3 { return end(s, u, v) }, 6, ne, vg, p.roof.Scale(0.99))
		}
	}
	// 처마 두께(서까래 마구리 띠)
	t := p.eaveT
	if t <= 0 {
		t = 0.04
	}
	m.SetMat(MatPlank)
	strip := func(f func(u float64) V3, n int) {
		for i := 0; i < n; i++ {
			a, b := f(float64(i)/float64(n)), f(float64(i+1)/float64(n))
			m.Face(p.eave, a, b, b.Add(v3(0, 0, -t)), a.Add(v3(0, 0, -t)))
		}
	}
	for _, s := range []float64{1, -1} {
		s := s
		strip(func(u float64) V3 { return long(s, u, 0) }, nu)
		if vg > 0 {
			strip(func(u float64) V3 { return end(s, u, 0) }, 6)
		}
	}
	// 합각(팔작)·박공(맞배) 벽
	m.SetMat(MatPlaster)
	gl := p.gable
	if gl == (RGB{}) {
		gl = p.eave
	}
	nvg := 6
	for _, s := range []float64{-1, 1} {
		var poly []V3
		if p.form == eaHipGable {
			// 아랫선은 끝면 윗변, 위는 앞뒤 긴 면의 박공 끝선
			for i := 0; i <= 6; i++ {
				poly = append(poly, end(s, float64(i)/6, vg))
			}
			uu := ternF(s > 0, 1, 0)
			for j := 1; j <= nvg; j++ {
				poly = append(poly, long(1, uu, vg+(1-vg)*float64(j)/float64(nvg)))
			}
			for j := nvg - 1; j >= 1; j-- {
				poly = append(poly, long(-1, uu, vg+(1-vg)*float64(j)/float64(nvg)))
			}
			in := ternF(s > 0, -0.03, 0.03)
			for i := range poly {
				poly[i] = poly[i].Add(W(in, 0, -0.01).Sub(W(0, 0, 0)))
			}
		} else if p.form == eaGable {
			aw := ternF(s > 0, a1, a0)
			poly = append(poly, W(aw, b0, z0), W(aw, b1, z0))
			for j := 1; j <= nvg; j++ {
				v := (o + ((b1-b0)/2)*float64(j)/float64(nvg)) / r
				q := long(1, 0, v)
				poly = append(poly, W(aw, ternF(alongX, q.Y, q.X), q.Z-0.02))
			}
			for j := nvg - 1; j >= 1; j-- {
				v := (o + ((b1-b0)/2)*float64(j)/float64(nvg)) / r
				q := long(-1, 0, v)
				poly = append(poly, W(aw, ternF(alongX, q.Y, q.X), q.Z-0.02))
			}
		}
		if len(poly) < 3 {
			continue
		}
		// 볼록 다각형이 아니므로 가운데 점에서 부채꼴로 나눈다
		var c V3
		for _, q := range poly {
			c = c.Add(q)
		}
		c = c.Mul(1 / float64(len(poly)))
		for i := range poly {
			m.Face(gl, c, poly[i], poly[(i+1)%len(poly)])
		}
		if p.form == eaHipGable {
			// 합각 아랫 인방과 세로 살(박공 벽이 구멍처럼 보이지 않게)
			lc := p.gLine
			if lc == (RGB{}) {
				lc = p.eave
			}
			nb := 7
			bot := poly[:nb]
			out := W(ternF(s > 0, 0.006, -0.006), 0, 0).Sub(W(0, 0, 0))
			for i := 0; i+1 < nb; i++ {
				a, b := bot[i].Add(out), bot[i+1].Add(out)
				m.Face(lc, a, b, b.Add(v3(0, 0, 0.025)), a.Add(v3(0, 0, 0.025)))
			}
			apex := poly[nb+nvg-1]
			for k := 1; k < 4; k++ {
				t := float64(k) / 4
				q := lerp3(bot[0], bot[nb-1], t).Add(out)
				top := q.Add(v3(0, 0, (apex.Z-q.Z)*(1-math.Abs(2*t-1))*0.88))
				d := W(0, 0.006, 0).Sub(W(0, 0, 0))
				m.Face(lc.Scale(0.9), q.Sub(d), q.Add(d), top.Add(d), top.Sub(d))
			}
		}
	}
	// 수키와 열은 처마에서 곧게 올라가다가 추녀마루나 용마루에서 끝난다.
	if p.form == eaHip && p.rollSpacing > 0 {
		m.SetMat(MatFlat)
		rows := func(surface func(float64, float64, float64) V3, side, span float64) {
			spacing := p.rollSpacing
			if !hdModels {
				spacing *= 1.5
			}
			count := max(1, int(math.Round(span/spacing)))
			for i := 0; i < count; i++ {
				pos := span * (float64(i) + .5) / float64(count)
				stop := .98 * math.Min(1, math.Min(pos, span-pos)/r)
				var line [4]V3
				for j := range line {
					v := stop * float64(j) / float64(len(line)-1)
					u := (pos - v*r) / (span - 2*v*r)
					line[j] = surface(side, u, v)
				}
				ridgeBeam(m, line[:], .015, .028, p.roof.Scale(.82), p.roof.Scale(1.18))
			}
		}
		for _, side := range []float64{-1, 1} {
			rows(long, side, A1-A0)
			rows(end, side, B1-B0)
		}
	}
	// 마루
	m.SetMat(MatTile)
	rt := p.ridgeT
	if rt == (RGB{}) {
		rt = p.roof.Scale(0.75)
	}
	rs := p.ridge
	if rs == (RGB{}) {
		rs = p.roof.Scale(0.6)
	}
	rh := p.ridgeH
	if rh <= 0 {
		rh = 0.05
	}
	var ridgePts []V3
	for i := 0; i <= nu; i++ {
		ridgePts = append(ridgePts, long(1, float64(i)/float64(nu), 1))
	}
	ridgeBeam(m, ridgePts, rh, rh*0.9, rs, rt)
	if p.hips && p.form != eaGable {
		hh := rh * 0.55
		for _, s := range []float64{1, -1} {
			for _, uu := range []float64{0, 1} {
				var hp []V3
				for j := 0; j <= nv; j++ {
					hp = append(hp, long(s, uu, float64(j)/float64(nv)))
				}
				ridgeBeam(m, hp, hh, hh*0.9, rs, rt)
				if p.figs > 0 {
					// 잡상: 추녀마루 아래쪽에 작은 상을 줄지어 앉힌다
					for k := 0; k < p.figs; k++ {
						q := long(s, uu, 0.08+0.07*float64(k))
						m.Box(q.X-0.012, q.Y-0.012, q.Z+hh, q.X+0.012, q.Y+0.012, q.Z+hh+0.03, rt.Scale(0.8), rt)
					}
				}
			}
		}
	}
	if p.form == eaGable {
		// 맞배: 박공널
		m.SetMat(MatPlank)
		for _, uu := range []float64{0, 1} {
			var hp []V3
			for j := 0; j <= nv; j++ {
				hp = append(hp, long(1, uu, float64(j)/float64(nv)))
			}
			for j := nv; j >= 0; j-- {
				hp = append(hp, long(-1, uu, float64(j)/float64(nv)))
			}
			ridgeBeam(m, hp, 0.012, 0.03, p.eave, p.eave)
		}
	}
	// 추녀 끝 솟음(강남식)
	if tip > 0 && p.form != eaGable {
		m.SetMat(MatTile)
		for _, s := range []float64{1, -1} {
			for _, uu := range []float64{0, 1} {
				c0, c1 := long(s, uu, 0), long(s, uu, 0.12)
				dir := c0.Sub(c1)
				dir.Z = 0
				dir = dir.Norm()
				pa := c0.Add(dir.Mul(tip * 0.6)).Add(v3(0, 0, tip*0.45))
				pb := pa.Add(dir.Mul(tip * 0.25)).Add(v3(0, 0, tip*0.45))
				m.Rod(c0, pa, 0.022, 0.016, 5, p.roof.Scale(0.8))
				m.Rod(pa, pb, 0.016, 0.006, 5, p.roof.Scale(0.8))
			}
		}
	}
	// 용마루 끝 장식
	e0, e1 := ridgePts[0], ridgePts[len(ridgePts)-1]
	ax := e1.Sub(e0).Norm()
	top := zR + rh
	for _, e := range []struct {
		p   V3
		out V3
	}{{e0, ax.Mul(-1)}, {e1, ax}} {
		hgt := ridgeOrn(m, p.orn, e.p.Add(v3(0, 0, rh)), e.out, rh, p.ornC, rt)
		top = math.Max(top, e.p.Z+rh+hgt)
	}
	return top - z0
}

// ridgeBeam은 지붕 위 점들을 따라 마루(옆면 side, 윗면 topC)를 올린다. h는 높이, w는 폭.
func ridgeBeam(m *Mesh, pts []V3, h, w float64, side, topC RGB) {
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		d := b.Sub(a)
		d.Z = 0
		if d.Len() < 1e-6 {
			continue
		}
		s := v3(-d.Y, d.X, 0).Norm().Mul(w / 2)
		up := v3(0, 0, h)
		down := v3(0, 0, -h*0.3)
		al, ar, bl, br := a.Add(s), a.Sub(s), b.Add(s), b.Sub(s)
		m.Face(topC, al.Add(up), bl.Add(up), br.Add(up), ar.Add(up))
		m.Face(side, al.Add(down), bl.Add(down), bl.Add(up), al.Add(up))
		m.Face(side, ar.Add(down), br.Add(down), br.Add(up), ar.Add(up))
	}
}

// ridgeOrn은 용마루 끝(p, 바깥 방향 out)에 장식을 세우고 높이를 돌려준다.
func ridgeOrn(m *Mesh, kind int, p, out V3, rh float64, c, topC RGB) float64 {
	old := m.SetMat(MatTile)
	defer m.SetMat(old)
	if c == (RGB{}) {
		c = topC
	}
	side := v3(-out.Y, out.X, 0).Norm()
	// arc: 바깥 방향 u, 위 z로 된 곡선 띠(두께 th)를 짧은 상자로 잇는다
	arc := func(path [][2]float64, w0, w1, th float64, col RGB) {
		for i := 0; i+1 < len(path); i++ {
			t0 := float64(i) / float64(len(path)-1)
			t1 := float64(i+1) / float64(len(path)-1)
			wa, wb := w0+(w1-w0)*t0, w0+(w1-w0)*t1
			pa := p.Add(out.Mul(path[i][0])).Add(v3(0, 0, path[i][1]))
			pb := p.Add(out.Mul(path[i+1][0])).Add(v3(0, 0, path[i+1][1]))
			d := pb.Sub(pa).Norm()
			n := d.Cross(side).Norm() // 띠 면 안의 직각
			sa, sb := side.Mul(th/2), side.Mul(th/2)
			a1, a2 := pa.Add(n.Mul(wa/2)), pa.Sub(n.Mul(wa/2))
			b1, b2 := pb.Add(n.Mul(wb/2)), pb.Sub(n.Mul(wb/2))
			m.Face(col, a1.Add(sa), b1.Add(sb), b2.Add(sb), a2.Add(sa))
			m.Face(col.Scale(0.92), a1.Sub(sa), b1.Sub(sb), b2.Sub(sb), a2.Sub(sa))
			m.Face(col.Scale(0.85), a1.Add(sa), b1.Add(sb), b1.Sub(sb), a1.Sub(sa))
			m.Face(col.Scale(0.85), a2.Add(sa), b2.Add(sb), b2.Sub(sb), a2.Sub(sa))
		}
	}
	s := rh / 0.05 // 마루 굵기에 맞춰 키운다
	switch kind {
	case ornChiwen:
		// 몸통은 곧게 서고 꼬리 끝이 안쪽(용마루 쪽)으로 말린다
		arc([][2]float64{{0, 0}, {0.01 * s, 0.06 * s}, {0, 0.11 * s}, {-0.03 * s, 0.14 * s}, {-0.06 * s, 0.13 * s}}, 0.06*s, 0.02*s, 0.03*s, c)
		return 0.14 * s
	case ornDragon:
		// 용머리(마루를 무는 덩어리) + 바깥으로 말린 꼬리
		m.Box(p.X-0.03*s, p.Y-0.03*s, p.Z, p.X+0.03*s, p.Y+0.03*s, p.Z+0.05*s, c, c.Scale(1.1))
		arc([][2]float64{{0, 0.04 * s}, {-0.01 * s, 0.09 * s}, {0.01 * s, 0.13 * s}, {0.035 * s, 0.12 * s}}, 0.035*s, 0.015*s, 0.025*s, c)
		return 0.13 * s
	case ornKorean:
		// 취두: 짧고 굵은 덩어리 위에 갈라진 머리
		m.Box(p.X-0.028*s, p.Y-0.028*s, p.Z-0.01, p.X+0.028*s, p.Y+0.028*s, p.Z+0.06*s, c, c.Scale(1.08))
		arc([][2]float64{{0, 0.06 * s}, {0.015 * s, 0.09 * s}, {0.03 * s, 0.1 * s}}, 0.04*s, 0.02*s, 0.03*s, c)
		return 0.1 * s
	case ornOni:
		// 세운 판: 위가 조금 벌어진 귀면와
		arc([][2]float64{{0, -0.005}, {0.004 * s, 0.07 * s}}, 0.06*s, 0.085*s, 0.02*s, c)
		return 0.07 * s
	case ornShachi:
		// 머리를 아래로, 꼬리를 하늘로 치켜든 금빛 물고기
		m.SetMat(MatMetal)
		arc([][2]float64{{0, 0}, {0.012 * s, 0.05 * s}, {0.004 * s, 0.1 * s}, {-0.02 * s, 0.13 * s}, {-0.005 * s, 0.155 * s}}, 0.05*s, 0.045*s, 0.03*s, c)
		return 0.155 * s
	case ornHanUp:
		arc([][2]float64{{-0.02 * s, 0}, {0.02 * s, 0.015 * s}, {0.045 * s, 0.045 * s}}, 0.035*s, 0.02*s, 0.03*s, topC)
		return 0.045 * s
	}
	return 0
}

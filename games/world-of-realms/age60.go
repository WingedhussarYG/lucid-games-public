package main

import (
	"math"
	"os"
)

// 6.0.0 시대별 건물 모양 변화 층.
// 견본 건축(5.0~)의 시대 변화가 재질 바꾸기뿐이라 나무·천막·흙집 문명은 시대가 올라도 거의 같아 보였다.
// 모든 견본 건물에 공통으로: 높이(암흑 낮고 소박 → 제국 높고 당당), 나무·천막의 낡음과 윤기,
// 시대마다 다른 둘레 소품(암흑 울타리·장작, 봉건 돌 경계·물통, 제국 깃대·화로·지붕 꼭대기 금 장식)을 더한다.
// 실행 중 부담: 스프라이트를 시대마다 한 번 굽는 것이라 그리기 비용은 늘지 않는다.

var (
	ageHeight60  = [4]float64{.68, .82, .96, 1.1}
	ageSpan60    = [4]float64{.72, .81, .9, .97}   // 가로세로: 시대마다 본채가 커진다
	ageSat60     = [4]float64{.72, .9, 1.05, 1.18} // 도색: 암흑은 바랜 색, 제국은 선명한 색
	annexN60     = [4]int{0, 1, 2, 3}              // 둘레에 붙는 그 문명의 집(천막) 수
	annexDepth60 int                               // 딸린 집을 만드는 중(되부름 막기)
	bldAge60     = -1                              // 지금 짓는 건물의 시대(천막 장식 tentDeco60이 읽는다)
	aged60       = map[*Mesh]bool{}                // ageShape60을 이미 거친 모형(굽는 동안만)
)

// saturate60: 색의 선명도를 f배로(밝기는 유지)
func saturate60(c RGB, f float64) RGB {
	l := .3*c.R + .59*c.G + .11*c.B
	return RGB{clamp01(l + (c.R-l)*f), clamp01(l + (c.G-l)*f), clamp01(l + (c.B-l)*f)}
}

// annexKind60: 딸린 집을 붙일 건물(성·탑·선착장·대기념물·밭·성벽은 제외)
func annexKind60(k BKind) bool {
	switch k {
	case BTownCenter, BHouse, BBarracks, BArchery, BStable, BMarket, BMonastery, BBlacksmith, BUniversity, BSiege, BMill, BLumber, BMining:
		return true
	}
	return false
}

// 비교 시트용: REALMS_AGE60=0이면 예전(재질만 바뀌던) 모습
var age60On = os.Getenv("REALMS_AGE60") != "0"

func ageShape60(m *Mesh, k BKind, civ *CivData, st *ArtStyle, age int, pc RGB, size float64) {
	if aged60[m] {
		return
	}
	aged60[m] = true
	if !age60On || k == BFarm || k == BPasture || k == BWonder || isWallK(k) || isGateK(k) || k == BFishTrap || k == BBombard || k == BNursery || age < 0 || age > 3 {
		return
	}
	// 1) 크기: 암흑은 작고 낮게, 제국은 높게
	zs, xs, c := ageHeight60[age], ageSpan60[age], size/2
	if zs != 1 || xs != 1 {
		m.Transform(func(p V3) V3 { return v3(c+(p.X-c)*xs, c+(p.Y-c)*xs, p.Z*zs) })
	}
	// 제국: 다듬은 돌 기단(축대) 위로 올린다
	if age == 3 && k != BDock {
		const lift = .08
		x0, y0, x1, y1 := footprint60(m)
		m.Transform(func(p V3) V3 { return v3(p.X, p.Y, p.Z+lift) })
		m.Begin(0)
		m.SetMat(MatCut)
		sc := st.Stone.Mix(hexc(0xe8e2d4), .35)
		x0, y0, x1, y1 = math.Max(x0-.06, .03), math.Max(y0-.06, .03), math.Min(x1+.06, size-.03), math.Min(y1+.06, size-.03)
		m.Box(x0, y0, 0, x1, y1, lift, sc.Scale(.88), sc)
		m.SetMat(MatFlat)
		m.Box(x0-.02, y0-.02, 0, x1+.02, y1+.02, .02, sc.Scale(.8), sc.Scale(.9)) // 아랫단
	}
	// 2) 나무·천막·짚 재질: 암흑은 낡고 바랜 색, 제국은 윤기 나는 짙은 색
	weather := hexc(0x8a8070)
	for _, pt := range m.Parts {
		for i := range pt.F {
			f := &pt.F[i]
			if f.Glow {
				continue
			}
			if f.M != MatGround && pt.Layer != 5 {
				// 도색: 시대가 오를수록 선명하고 밝게
				f.C = saturate60(f.C, ageSat60[age])
				if age == 0 {
					f.C = f.C.Scale(.93)
				} else if age == 3 {
					f.C = f.C.Scale(1.04)
				}
			}
			if civ != nil && civ.Key == "gojoseon" && age >= 2 && f.M == MatThatch {
				// 고조선: 기와는 낙랑(기원전 108년) 이후에 퍼지므로 청동기부터 너와(나무껍질 판) 지붕으로 발전(추정)
				f.M, f.C = MatPlank, ternRGB(age >= 3, hexc(0x4e443a), hexc(0x5e5244)).Mix(f.C, .15)
				continue
			}
			switch f.M {
			case MatPlank, MatCloth, MatThatch, MatFur, MatLeaf:
				switch age {
				case 0:
					f.C = f.C.Mix(weather, .3).Scale(.9)
				case 1:
					f.C = f.C.Mix(weather, .12)
				case 3:
					f.C = f.C.Scale(1.06).Mix(hexc(0x6a3a22), .08)
					if f.M == MatCloth {
						f.C = f.C.Mix(hexc(0xf4f0e6), .2) // 새 흰 펠트·천
					}
				}
			case MatMud:
				if age == 3 {
					f.C = f.C.Mix(hexc(0xece2cc), .3) // 회칠로 마감한 흙벽
				} else if age == 0 {
					f.C = f.C.Scale(.92)
				}
			}
		}
	}
	// 부두에는 연령별 잔교·하역기·등대가 이미 있다. 마당용 울타리나
	// 포석, 화로를 빈 수면에 띄우지 않는다.
	if k == BDock {
		return
	}
	if annexDepth60 > 0 {
		return // 딸린 집 자체에는 소품·축대·깃발을 달지 않는다
	}
	// 3) 평지붕 건물(흙벽돌·돌 상자형): 성주에 윗층, 제국에 더 높은 윗층과 색 띠·총안을 올린다
	top := topPoint60(m)
	if age >= 2 && (k == BTownCenter || k == BMonastery) && !reservedCourt(k, civ) {
		if upperStorey60(m, st, age, pc) {
			top = v3(0, 0, 0) // 윗층이 꼭대기 장식을 대신한다
		}
	}
	// 4) 딸린 집(천막): 시대마다 하나씩 늘어난다. 본채가 차지한 모서리는 건너뛴다
	if annexKind60(k) && civ != nil && !reservedCourt(k, civ) {
		addAnnexes60(m, k, civ, age, pc, size)
	}
	r := func(x, y float64) (float64, float64) {
		return math.Min(math.Max(x, .1), size-.1), math.Min(math.Max(y, .1), size-.1)
	}
	m.Begin(3)
	switch age {
	case 0:
		if k == BHouse {
			break // 집은 작고 소박한 오두막 하나뿐
		}
		// 엮은 나뭇가지 울타리(좌우 모서리)와 장작더미
		m.SetMat(MatPlank)
		wood := hexc(0x6a5038)
		for _, side := range []float64{-1, 1} {
			for i := 0; i < 5; i++ {
				t := .12 + float64(i)*.11
				x, y := r(size-t, .08+.02*side)
				if side > 0 {
					x, y = r(.08, size-t)
				}
				m.Rod(v3(x, y, 0), v3(x, y, .22), .012, .01, 5, wood)
			}
			x0, y0 := r(size-.12, .09)
			x1, y1 := r(size-.56, .09)
			if side > 0 {
				x0, y0 = r(.09, size-.12)
				x1, y1 = r(.09, size-.56)
			}
			for _, z := range []float64{.07, .15} {
				m.Rod(v3(x0, y0, z), v3(x1, y1, z), .008, .008, 4, wood.Scale(.85))
			}
		}
		if k != BMining && k != BMill {
			lx, ly := r(size*.5, .14)
			logPile(m, st, lx-.15, ly)
		}
	case 1:
		// 돌로 두른 경계와 물통
		m.SetMat(MatStone)
		stone := st.Stone.Mix(hexc(0x9a948a), .4)
		for i := 0; i < 7; i++ {
			t := .1 + float64(i)*(size-.2)/6
			x, y := r(t, .07)
			m.Box(x-.035, y-.03, 0, x+.035, y+.03, .05, stone.Scale(.92), stone)
			x, y = r(.07, t)
			m.Box(x-.03, y-.035, 0, x+.03, y+.035, .05, stone.Scale(.92), stone)
		}
		bx, by := r(size-.22, .22)
		barrel(m, bx, by, st)
	case 2:
		// 성주: 포장한 앞마당 띠와 짧은 장대의 세모 깃(제국의 큰 깃발 전 단계)
		m.Begin(0)
		m.SetMat(MatCut)
		pv := st.Stone.Mix(hexc(0xc8c0b0), .4)
		m.Box(.06, size-.2, 0, size-.06, size-.06, .02, pv.Scale(.9), pv)
		m.Box(size-.2, .06, 0, size-.06, size-.2, .02, pv.Scale(.9), pv)
		if k != BHouse && k != BMill && k != BLumber && k != BMining && k != BDock {
			m.Begin(3)
			for _, q := range [][2]float64{{size - .14, .14}, {.14, size - .14}} {
				h := .62 + .06*size
				m.SetMat(MatPlank)
				m.Rod(v3(q[0], q[1], 0), v3(q[0], q[1], h), .014, .012, 5, st.Wood)
				m.SetMat(MatCloth)
				m.Face(pc, v3(q[0], q[1], h), v3(q[0], q[1], h-.14), v3(q[0]+.16, q[1]+.03, h-.07))
			}
		}
	case 3:
		// 모서리 깃대(회관·성은 sampleAge가 이미 큰 깃발을 세운다)
		if k != BTownCenter && k != BCastle && k != BHouse && k != BMill && k != BLumber && k != BMining && k != BDock {
			h := 1.0 + .1*size
			m.SetMat(MatCloth)
			m.Flag(size-.14, .14, .02, h, pc)
			m.Flag(.14, size-.14, .02, h, pc)
		}
		// 화로(불빛)
		if k != BHouse {
			fx, fy := r(size-.18, size-.45)
			m.SetMat(MatMetal)
			m.Rod(v3(fx, fy, 0), v3(fx, fy, .28), .014, .012, 6, hexc(0x3a3430))
			m.Lathe(fx, fy, .28, .07, [][2]float64{{0, .03}, {1, .07}}, 10, hexc(0x4a4038), true)
			m.SetMat(MatFlat)
			m.Glow(hexc(0xffb040), v3(fx-.04, fy, .35), v3(fx+.04, fy, .35), v3(fx, fy, .45))
		}
		// 지붕 꼭대기 금빛 장식(실루엣이 높아진다)
		if top.Z > .3 && !reservedCourt(k, civ) {
			m.SetMat(MatMetal)
			gold := hexc(0xe0b848)
			m.Rod(top, top.Add(v3(0, 0, .16)), .012, .006, 6, gold)
			m.Sphere(top.X, top.Y, top.Z+.17, .03, 6, gold)
		}
	}
}

// footprint60: 건물 바닥 넓이(깃발 제외)
func footprint60(m *Mesh) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, pt := range m.Parts {
		if pt.Layer == 5 {
			continue
		}
		for _, f := range pt.F {
			for _, q := range f.P {
				if q.Z < .3 {
					x0, y0, x1, y1 = math.Min(x0, q.X), math.Min(y0, q.Y), math.Max(x1, q.X), math.Max(y1, q.Y)
				}
			}
		}
	}
	if math.IsInf(x0, 0) {
		return .2, .2, 1, 1
	}
	return
}

// topPoint60: 가장 높은 꼭짓점(지붕 마루·탑 끝)
func topPoint60(m *Mesh) V3 {
	best := v3(0, 0, -1)
	for _, pt := range m.Parts {
		if pt.Layer == 5 { // sampleAge가 세운 회관·성 깃발은 빼고
			continue
		}
		for _, f := range pt.F {
			if f.Glow {
				continue
			}
			for _, q := range f.P {
				if q.Z > best.Z {
					best = q
				}
			}
		}
	}
	return best
}

func addAnnexes60(m *Mesh, k BKind, civ *CivData, age int, pc RGB, size float64) {
	n := annexN60[age]
	if n == 0 {
		return
	}
	hs := float64(bdefs[BHouse].Size)
	w := math.Min(math.Max(.3*size, .62), 1.15)
	if k == BHouse {
		w = .6 * size / 2
	}
	annexDepth60++
	h := buildingMeshV(BHouse, civ, pc, age, 0)
	annexDepth60--
	f := w / hs
	g := .05 + w/2
	spots := [][2]float64{{g, g}, {size - g, g}, {g, size - g}, {size - g, size - g}}
	placed := 0
	for _, c := range spots {
		if placed >= n {
			break
		}
		if occupied60(m, c[0]-w/2, c[1]-w/2, c[0]+w/2, c[1]+w/2) {
			continue
		}
		a := NewMesh()
		a.Parts = clonePartsN60(h, f, c[0]-w/2, c[1]-w/2)
		m.Append(a)
		placed++
	}
}

// occupied60: 그 칸에 본채의 서 있는 부분(땅 위 0.08 이상)이 있는가
func occupied60(m *Mesh, x0, y0, x1, y1 float64) bool {
	hits := 0
	for _, pt := range m.Parts {
		if pt.Layer == 5 {
			continue
		}
		for _, f := range pt.F {
			for _, q := range f.P {
				if q.Z > .08 && q.X > x0 && q.X < x1 && q.Y > y0 && q.Y < y1 {
					hits++
					if hits > 4 {
						return true
					}
				}
			}
		}
	}
	return false
}

// clonePartsN60: 모형을 f배로 줄여 (ox, oy)로 옮긴 복사본(바닥 장식 부품은 뺀다)
func clonePartsN60(h *Mesh, f, ox, oy float64) []*Part {
	var out []*Part
	for _, pt := range h.Parts {
		np := &Part{Layer: pt.Layer, NoShad: pt.NoShad}
		for _, fc := range pt.F {
			c := fc
			c.P = make([]V3, len(fc.P))
			low := true
			for i, q := range fc.P {
				c.P[i] = v3(ox+q.X*f, oy+q.Y*f, q.Z*f)
				if q.Z > .02 {
					low = false
				}
			}
			if low {
				continue // 흙 토대·바닥 무늬
			}
			np.F = append(np.F, c)
		}
		if len(np.F) > 0 {
			out = append(out, np)
		}
	}
	return out
}

// upperStorey60: 평지붕 건물이면 지붕 위에 윗층을 올리고 true.
// 평지붕 판정: 꼭대기 근처의 수평면 넓이가 바닥 넓이의 35% 이상.
func upperStorey60(m *Mesh, st *ArtStyle, age int, pc RGB) bool {
	top := topPoint60(m).Z
	if top < .3 {
		return false
	}
	fx0, fy0, fx1, fy1 := footprint60(m)
	var area, zsum float64
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	type key struct {
		c RGB
		m Mat
	}
	walls := map[key]float64{}
	for _, pt := range m.Parts {
		if pt.Layer == 5 {
			continue
		}
		for _, f := range pt.F {
			if f.Glow || len(f.P) < 3 {
				continue
			}
			var nx, ny, nz float64
			for i := 1; i+1 < len(f.P); i++ {
				u, v := f.P[i].Sub(f.P[0]), f.P[i+1].Sub(f.P[0])
				nx += u.Y*v.Z - u.Z*v.Y
				ny += u.Z*v.X - u.X*v.Z
				nz += u.X*v.Y - u.Y*v.X
			}
			a := math.Sqrt(nx*nx+ny*ny+nz*nz) / 2
			if a < 1e-6 {
				continue
			}
			horiz := math.Abs(nz)/2 > a*.95
			zmin := math.Inf(1)
			for _, q := range f.P {
				zmin = math.Min(zmin, q.Z)
			}
			switch {
			case horiz && zmin > top*.72:
				area += a
				zsum += a * zmin
				for _, q := range f.P {
					x0, y0, x1, y1 = math.Min(x0, q.X), math.Min(y0, q.Y), math.Max(x1, q.X), math.Max(y1, q.Y)
				}
			case math.Abs(nz)/2 < a*.2 && (f.M == MatMud || f.M == MatBrick || f.M == MatPlaster || f.M == MatStone || f.M == MatCut || f.M == MatMarble):
				walls[key{f.C, f.M}] += a
			case !horiz && zmin > top*.5 && math.Abs(nz)/2 > a*.2:
				return false // 비탈 지붕이 있다
			}
		}
	}
	if area < (fx1-fx0)*(fy1-fy0)*.35 || len(walls) == 0 || x1-x0 < .5 || y1-y0 < .5 {
		return false
	}
	var wk key
	best := 0.0
	for k, a := range walls {
		if a > best || a == best && (k.c.R+k.c.G+k.c.B) > (wk.c.R+wk.c.G+wk.c.B) {
			wk, best = k, a
		}
	}
	z := zsum / area
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hw, hd := (x1-x0)*.29, (y1-y0)*.29
	h := ternF(age >= 3, .46, .3)
	wc := wk.c
	m.Begin(2)
	m.SetMat(wk.m)
	m.Box(cx-hw, cy-hd, z, cx+hw, cy+hd, z+h, wc.Scale(.97), wc.Scale(1.05))
	// 창과 문(앞쪽 두 면)
	m.SetMat(MatFlat)
	dark := hexc(0x2a2018)
	for _, t := range []float64{-.5, .5} {
		m.Face(dark, v3(cx+hw+.006, cy+t*hd-.04, z+h*.3), v3(cx+hw+.006, cy+t*hd+.04, z+h*.3), v3(cx+hw+.006, cy+t*hd+.04, z+h*.72), v3(cx+hw+.006, cy+t*hd-.04, z+h*.72))
		m.Face(dark, v3(cx+t*hw-.04, cy+hd+.006, z+h*.3), v3(cx+t*hw+.04, cy+hd+.006, z+h*.3), v3(cx+t*hw+.04, cy+hd+.006, z+h*.72), v3(cx+t*hw-.04, cy+hd+.006, z+h*.72))
	}
	// 색 띠(유약 벽돌·칠): 성주는 한 줄, 제국은 두 줄 + 총안
	band := saturate60(st.Accent, 1.3)
	if band.R+band.G+band.B < .5 || math.Abs(band.R-band.G)+math.Abs(band.G-band.B) < .12 {
		band = hexc(0x2a5aa0) // 강조색이 무채색이면 유약 벽돌의 파랑
	}
	m.Box(cx-hw-.012, cy-hd-.012, z+h*.82, cx+hw+.012, cy+hd+.012, z+h*.92, band, band)
	if age >= 3 {
		gold := hexc(0xe0b848)
		m.Box(cx-hw-.012, cy-hd-.012, z+h*.08, cx+hw+.012, cy+hd+.012, z+h*.16, gold, gold)
		m.SetMat(wk.m)
		m.Crenel(cx-hw, cy-hd, cx+hw, cy+hd, z+h, .07, wc.Scale(1.02))
		// 아래층 지붕 둘레에도 색 띠
		m.SetMat(MatFlat)
		for _, e := range [][4]float64{{x0, y1, x1, y1}, {x1, y0, x1, y1}} { // 앞쪽 두 변만(뒤는 보이지 않는다)
			o := .012
			ox, oy := 0.0, o
			if e[0] == e[2] {
				ox, oy = o, 0
			}
			m.Face(band, v3(e[0]+ox, e[1]+oy, z-.1), v3(e[2]+ox, e[3]+oy, z-.1), v3(e[2]+ox, e[3]+oy, z-.04), v3(e[0]+ox, e[1]+oy, z-.04))
		}
		// 옥상 차양
		m.SetMat(MatCloth)
		ax, ay := cx-hw*.5, cy+hd+.02
		m.Face(pc.Mix(hexc(0xf0e8d8), .25), v3(ax, ay, z+h*.78), v3(ax+hw, ay, z+h*.78), v3(ax+hw, ay+.2, z+h*.5), v3(ax, ay+.2, z+h*.5))
		for _, px := range []float64{ax, ax + hw} {
			m.Rod(v3(px, ay+.2, z), v3(px, ay+.2, z+h*.5), .01, .01, 4, st.Wood)
		}
	}
	return true
}

// tentDeco60: 천막(게르·펠트 천막)의 시대별 장식. 봉건: 붉은 띠, 성주: 무늬 띠와 붉은 천창 테,
// 제국: 금빛 천창 테와 지붕 끈, 꼭대기 술 장식. (cx, cy) 중심, r 반지름, wallH 벽 높이, topZ 지붕 꼭대기
func tentDeco60(m *Mesh, cx, cy, r, wallH, topZ float64) {
	age := bldAge60
	if !age60On || age < 1 {
		return
	}
	om := m.SetMat(MatFlat)
	defer m.SetMat(om)
	m.Begin(3)
	red, blue, gold := hexc(0xb03428), hexc(0x2a5a9a), hexc(0xe0b848)
	ring := func(z, h, rr float64, c RGB) {
		m.Lathe(cx, cy, z, h, [][2]float64{{0, rr}, {1, rr}}, 16, c, false)
	}
	ring(wallH*.78, wallH*.1, r*1.012, red)
	if age >= 2 {
		// 벽 무늬 띠: 파랑·금 번갈아
		const n = 16
		for i := 0; i < n; i++ {
			a0, a1 := 2*math.Pi*float64(i)/n, 2*math.Pi*(float64(i)+.55)/n
			rr := r * 1.014
			c := ternRGB(i%2 == 0, blue, gold)
			m.Face(c, v3(cx+math.Cos(a0)*rr, cy+math.Sin(a0)*rr, wallH*.38), v3(cx+math.Cos(a1)*rr, cy+math.Sin(a1)*rr, wallH*.38),
				v3(cx+math.Cos(a1)*rr, cy+math.Sin(a1)*rr, wallH*.62), v3(cx+math.Cos(a0)*rr, cy+math.Sin(a0)*rr, wallH*.62))
		}
		ring(topZ-.02, .045, r*.2, ternRGB(age >= 3, gold, red))
	}
	if age >= 3 {
		ring(wallH*.12, wallH*.1, r*1.012, blue)
		// 지붕을 누르는 붉은 끈 여덟 가닥
		for i := 0; i < 8; i++ {
			a := 2*math.Pi*float64(i)/8 + .2
			m.Rod(v3(cx+math.Cos(a)*r*.2, cy+math.Sin(a)*r*.2, topZ+.004), v3(cx+math.Cos(a)*r*1.04, cy+math.Sin(a)*r*1.04, wallH+.012), .012, .012, 3, red)
		}
		m.SetMat(MatMetal)
		m.Rod(v3(cx, cy, topZ), v3(cx, cy, topZ+.2), .012, .008, 5, gold)
		m.Sphere(cx, cy, topZ+.21, .035, 6, gold)
	}
}

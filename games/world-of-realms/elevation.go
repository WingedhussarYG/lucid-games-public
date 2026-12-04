package main

import (
	"math"
	"math/rand"
)

// ---- 땅 높이와 높은 산 ----
// 높이(Map.Hgt)는 지형 음영·바위 비탈·눈, 미니맵 음영, 높은 곳 공격 보너스에 쓴다.
// 유닛·건물은 평평한 땅에 그대로 그린다(그림자 눈속임만으로 언덕을 보인다).
// 산봉우리(NPeak)는 칸을 막는 자연물이라 땅 유닛·배 모두 지나가지 못한다(이 게임에는 공중 유닛이 없다).

// peakAt: 산봉우리를 세울 칸인가
func (c *mapCtx) peakAt(i int) bool { return c.peak != nil && c.peak[i] }

// nearStart: 시작 마을 둘레(산을 세우지 않는다)
func (c *mapCtx) nearStart(x, y int, r float64) bool {
	for _, s := range c.starts {
		if math.Hypot(float64(x-s.X-2), float64(y-s.Y-2)) < r {
			return true
		}
	}
	return false
}

// markPeak: 칸에 산봉우리를 세운다(바닥은 바위 흙·눈)
func (c *mapCtx) markPeak(x, y int) {
	if !c.in(x, y) || !isLandT(c.at(x, y)) || c.nearStart(x, y, 13) {
		return
	}
	if c.peak == nil {
		c.peak = make([]bool, c.n*c.n)
	}
	c.peak[c.m.I(x, y)] = true
	if c.biome == bSnow {
		c.set(x, y, TSnow)
	} else {
		c.set(x, y, TDirt)
	}
}

// raise: (cx,cy) 둘레 땅을 amt만큼 부드럽게 높인다(0~1 높이 단위)
func (c *mapCtx) raise(cx, cy, rad, amt float64) {
	if c.hb == nil {
		c.hb = make([]float32, c.n*c.n)
	}
	ri := int(rad) + 1
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			x, y := int(cx)+dx, int(cy)+dy
			if !c.in(x, y) {
				continue
			}
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy) / rad
			if d < 1 {
				f := 1 - d*d
				c.hb[c.m.I(x, y)] += float32(amt * f * f)
			}
		}
	}
}

// raiseAt: 한 칸 높이를 더한다
func (c *mapCtx) raiseAt(x, y int, amt float64) {
	if c.hb == nil {
		c.hb = make([]float32, c.n*c.n)
	}
	if c.in(x, y) {
		c.hb[c.m.I(x, y)] += float32(amt)
	}
}

// peakRidge: 두 점을 잇는 산줄기. 가운데는 봉우리, 양옆 기슭은 숲(forest) 또는 바위 흙. gaps개의 고갯길을 낸다.
func (c *mapCtx) peakRidge(a, b fpt, w float64, gaps int, forest bool) {
	L := math.Hypot(b.X-a.X, b.Y-a.Y)
	steps := int(L*2) + 1
	var gp []float64
	for k := 0; k < gaps; k++ {
		gp = append(gp, (float64(k)+0.5+(c.r.Float64()-0.5)*0.5)/float64(gaps))
	}
	nz := newNoise(c.r, 16, 5)
	for s := 0; s <= steps; s++ {
		f := float64(s) / float64(steps)
		skip := false
		for _, g := range gp {
			if math.Abs(f-g)*L < 3.5 {
				skip = true
			}
		}
		if skip {
			continue
		}
		x, y := a.X+(b.X-a.X)*f, a.Y+(b.Y-a.Y)*f
		ww := w * (0.8 + nz.at(x, y)*0.5)
		if forest {
			c.stamp(x, y, ww+1.5, TForest, isLandT)
		} else {
			c.stamp(x, y, ww+1, TDirt, isLandT)
		}
		ri := int(ww) + 1
		for dy := -ri; dy <= ri; dy++ {
			for dx := -ri; dx <= ri; dx++ {
				px, py := int(x)+dx, int(y)+dy
				if math.Hypot(float64(px)+0.5-x, float64(py)+0.5-y) <= ww*0.55 {
					c.markPeak(px, py)
				}
			}
		}
		c.raise(x, y, ww+5, 0.05)
	}
}

// peakMassif: 울퉁불퉁한 원 모양 산덩이. 둘레 rim 칸은 숲(forest) 또는 바위 흙 기슭.
func (c *mapCtx) peakMassif(cx, cy, rad float64, forest bool) {
	nz := newNoise(c.r, 16, math.Max(2.5, rad/2))
	ri := int(rad*1.6) + 2
	for dy := -ri; dy <= ri; dy++ {
		for dx := -ri; dx <= ri; dx++ {
			x, y := int(cx)+dx, int(cy)+dy
			if !c.in(x, y) || !isLandT(c.at(x, y)) {
				continue
			}
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)/rad + (nz.at(float64(x), float64(y))-0.5)*0.5
			switch {
			case d < 1:
				c.markPeak(x, y)
			case d < 1.4 && !c.nearStart(x, y, 11):
				if forest {
					c.set(x, y, TForest)
				} else if c.biome != bSnow {
					c.set(x, y, TDirt)
				}
			}
		}
	}
	c.raise(cx, cy, rad*2.2+4, 0.1)
}

// scatterMassifs: 시작 마을과 떨어진 곳에 작은 산덩이 k개
func (c *mapCtx) scatterMassifs(k int, r0, r1 float64, forest bool) {
	for n, try := 0, 0; n < k && try < k*30; try++ {
		p := c.polar(c.r.Float64()*2*math.Pi, c.r.Float64()*c.sc(0.42))
		x, y := int(p.X), int(p.Y)
		if !c.in(x, y) || !isLandT(c.at(x, y)) || c.nearStart(x, y, 22+r1) {
			continue
		}
		c.peakMassif(p.X, p.Y, r0+c.r.Float64()*(r1-r0), forest)
		n++
	}
}

// clearPeak: 길을 내려고 봉우리를 걷어 낸다
func (c *mapCtx) clearPeak(i int) {
	if c.peak != nil {
		c.peak[i] = false
	}
}

// genHeight: 칸마다 땅 높이를 만든다. 물가는 낮고, 숲·산 둘레는 높고, 시작 마을 둘레는 고르다.
// 지도 모양에서 씨앗을 얻어 g.rng 순서를 건드리지 않는다(같은 지도는 같은 높이).
func (c *mapCtx) genHeight() {
	m := c.m
	n := c.n
	seed := int64(1469598103)
	for i, t := range m.T {
		if i%7 == 0 {
			seed = seed*1099511 + int64(t) + 1
		}
	}
	for _, s := range c.starts {
		seed = seed*31 + int64(s.X*977+s.Y)
	}
	hr := rand.New(rand.NewSource(seed))
	big := newNoise(hr, 16, 24)
	mid := newNoise(hr, 16, 9)
	fine := newNoise(hr, 32, 4)
	amp := 1.0
	switch m.Kind {
	case "belnia_shelf", "abrin_pools", "hares_shelf", "lenir_grove", "karaun_shelf", "berno_shelf", "amral_plain", "kalor_pools",
		"highland", "alpinelakes", "mountainpass", "valley", "kilimanjaro", "hillfort", "acropolis", "craterlake":
		amp = 1.35
	case "aruen_plain", "karmin_plain", "nubiar_grove", "asil_plain", "taneb_confluence",
		"arabia", "steppe", "mongolia", "atacama", "goldrush":
		amp = 1.15
	case "ormit_isles", "shalin_isles", "enebi_isles", "karja_isles", "heron_isles", "miret_isles", "silven_moor",
		"islands", "teamislands", "archipelago", "migration", "pacificislands", "bogislands", "saltmarsh":
		amp = 0.7
	}
	// 물에서 떨어진 거리(칸): 물가는 낮게
	dw := make([]int32, n*n)
	q := make([]int32, 0, n*n)
	for i, t := range m.T {
		if t == TWater || t == TShallow {
			q = append(q, int32(i))
		} else {
			dw[i] = 1 << 20
		}
	}
	for h := 0; h < len(q); h++ {
		i := q[h]
		x, y := int(i)%n, int(i)/n
		for _, d := range dirs8[:4] {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= n || ny >= n {
				continue
			}
			j := ny*n + nx
			if dw[j] > dw[i]+1 {
				dw[j] = dw[i] + 1
				q = append(q, int32(j))
			}
		}
	}
	// 산봉우리에서 떨어진 거리(칸): 산 둘레는 높은 기슭
	dp := make([]int32, n*n)
	q = q[:0]
	for i := range dp {
		if c.peakAt(i) {
			q = append(q, int32(i))
		} else {
			dp[i] = 1 << 20
		}
	}
	for h := 0; h < len(q); h++ {
		i := q[h]
		x, y := int(i)%n, int(i)/n
		for _, d := range dirs8 {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= n || ny >= n {
				continue
			}
			j := ny*n + nx
			if dp[j] > dp[i]+1 {
				dp[j] = dp[i] + 1
				q = append(q, int32(j))
			}
		}
	}
	hf := make([]float64, n*n)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := y*n + x
			fx, fy := float64(x), float64(y)
			v := 0.16 + (0.3*big.at(fx, fy)+0.14*mid.at(fx, fy)+0.04*fine.at(fx, fy))*amp
			if m.T[i] == TForest {
				v += 0.03
			}
			// 물가: 바다·호수 쪽으로 낮아진다
			v *= 0.25 + 0.75*smooth01(float64(dw[i])/7)
			if c.hb != nil {
				v += float64(c.hb[i])
			}
			if d := dp[i]; d < 9 {
				foot := 0.82 * math.Exp(-float64(d)/2.6)
				v = math.Max(v, foot+0.05*fine.at(fx*2, fy*2))
			}
			if c.peakAt(i) {
				v = math.Max(v, 0.86+0.12*fine.at(fx*1.7, fy*1.7))
			}
			if m.T[i] == TWater {
				v = 0
			} else if m.T[i] == TShallow {
				v = math.Min(v, 0.02)
			}
			hf[i] = v
		}
	}
	// 시작 마을 둘레는 고르게(마을 가운데 높이로 모은다)
	for _, s := range c.starts {
		cx, cy := s.X+2, s.Y+2
		if !m.In(cx, cy) {
			continue
		}
		h0 := hf[m.I(cx, cy)]
		for dy := -15; dy <= 15; dy++ {
			for dx := -15; dx <= 15; dx++ {
				x, y := cx+dx, cy+dy
				if !m.In(x, y) {
					continue
				}
				i := m.I(x, y)
				if m.T[i] == TWater || m.T[i] == TShallow {
					continue
				}
				d := math.Hypot(float64(dx), float64(dy))
				f := 1 - smooth01((d-8)/7)
				hf[i] += (h0 - hf[i]) * f * 0.85
			}
		}
	}
	if len(m.Hgt) != n*n {
		m.Hgt = make([]uint8, n*n)
	}
	for i, v := range hf {
		m.Hgt[i] = uint8(math.Round(clamp01(v) * 255))
	}
}

func smooth01(t float64) float64 {
	t = clamp01(t)
	return t * t * (3 - 2*t)
}

// spawnPeaks: 표시해 둔 칸마다 산봉우리를 세운다(나무보다 먼저).
// Var 아래 3비트는 꼴(0~5), 8은 눈 덮인 봉우리.
func (g *Game) spawnPeaks(c *mapCtx, resv []bool) {
	if c == nil || c.peak == nil {
		return
	}
	m := g.Map
	// 둘레 봉우리 밀도(가까운 5×5, 넓은 9×9): 큰 산덩이 가운데일수록 높게, 가장자리·좁은 산줄기는 낮게
	dens := func(x, y, r int) float64 {
		k, n := 0, 0
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				n++
				if m.In(x+dx, y+dy) && c.peak[m.I(x+dx, y+dy)] {
					k++
				}
			}
		}
		return float64(k) / float64(n)
	}
	for i, ok := range c.peak {
		if !ok || m.Occ[i] != 0 || (resv != nil && resv[i]) {
			continue
		}
		x, y := i%m.W, i/m.W
		e := g.AddNature(NPeak, x, y, 0)
		if e == nil {
			continue
		}
		v := (x*7 + y*13 + x*y) % 6
		if c.biome == bSnow || m.Hgt[i] >= 238 || m.Kind == "karaun_shelf" || m.Kind == "abrin_pools" || m.Kind == "kilimanjaro" || m.Kind == "alpinelakes" {
			v |= 8
		}
		d5, d9 := dens(x, y, 2), dens(x, y, 4)
		lvl := min(int(3*math.Pow(d5, 1.5)+4.5*d9*d9+0.5), 7)
		if lvl > 0 && (x*5+y*11)%4 == 0 {
			lvl-- // 가운데도 들쭉날쭉하게
		}
		if lvl >= 2 && (x+y)%2 == 1 && (x*3+y*5)%3 != 0 {
			v = v&8 | 6 // 안쪽 칸 절반쯤은 낮고 넓은 바위 덩이(봉우리가 격자처럼 늘어서지 않게)
		}
		e.Var = v | lvl<<4
	}
}

// hgtBonus: 높은 곳에서 낮은 곳을 치면 +25%, 낮은 곳에서 높은 곳을 치면 -25%.
// 높이 차가 작으면(한 단계 미만) 보너스가 없다.
func (g *Game) hgtBonus(src int, t *Ent) float64 {
	a := g.E(src)
	if a == nil || t == nil {
		return 1
	}
	ha := g.Map.HgtAt(int(a.CX()), int(a.CY()))
	ht := g.Map.HgtAt(int(t.CX()), int(t.CY()))
	switch d := ha - ht; {
	case d >= hgtStep:
		return 1.25
	case d <= -hgtStep:
		return 0.75
	}
	return 1
}

// hgtStep: 공격 보너스가 붙는 높이 차(0~255 중)
const hgtStep = 26

// heightTex: 지형 그림자 그림판(R 빛, G 바위 비탈, B 눈, A 255). 지도마다 한 번 만든다.
func heightTex(m *Map, pix []byte) {
	n := m.W
	if len(m.Hgt) != n*m.H {
		for i := 0; i < len(pix); i += 4 {
			pix[i], pix[i+1], pix[i+2], pix[i+3] = 128, 0, 0, 255
		}
		return
	}
	// 두 번 흐려서 칸 모서리가 보이지 않게
	h := make([]float64, n*n)
	for i, v := range m.Hgt {
		h[i] = float64(v) / 255
	}
	tmp := make([]float64, n*n)
	for pass := 0; pass < 2; pass++ {
		for y := 0; y < n; y++ {
			for x := 0; x < n; x++ {
				s, w := 0.0, 0.0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						xx, yy := x+dx, y+dy
						if xx < 0 || yy < 0 || xx >= n || yy >= n {
							continue
						}
						k := 1.0
						if dx == 0 && dy == 0 {
							k = 2
						}
						s += h[yy*n+xx] * k
						w += k
					}
				}
				tmp[y*n+x] = s / w
			}
		}
		h, tmp = tmp, h
	}
	at := func(x, y int) float64 {
		x = clampi(x, 0, n-1)
		y = clampi(y, 0, n-1)
		return h[y*n+x]
	}
	// 지형 빛: 왼쪽 위(지도 -x, +y 쪽에 조금)에서 비춘다. 높이를 과장해 언덕이 보이게.
	const k = 13.0
	lx, ly, lz := -0.55, 0.3, 0.78
	ln := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/ln, ly/ln, lz/ln
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			i := y*n + x
			gx := (at(x+1, y) - at(x-1, y)) * 0.5 * k
			gy := (at(x, y+1) - at(x, y-1)) * 0.5 * k
			nl := math.Sqrt(gx*gx + gy*gy + 1)
			lit := (-gx*lx - gy*ly + lz) / nl / lz
			lit = 0.55 + 0.45*lit
			lit *= 0.94 + 0.12*h[i] // 높은 곳은 조금 밝고 메마르게
			sl := math.Hypot(gx, gy)
			rock := smooth01((sl - 0.9) / 1.2)
			snow := 0.0
			if t := m.T[i]; t == TSnow || m.Biome == bSnow || m.Kind == "karaun_shelf" || m.Kind == "abrin_pools" || m.Kind == "kilimanjaro" || m.Kind == "alpinelakes" {
				snow = smooth01((h[i] - 0.62) / 0.16)
			} else {
				snow = smooth01((h[i] - 0.84) / 0.1)
			}
			pix[i*4] = uint8(clamp01(lit/2) * 255)
			pix[i*4+1] = uint8(rock * 255)
			pix[i*4+2] = uint8(snow * 255)
			pix[i*4+3] = 255
		}
	}
}

// peakMesh: 높은 바위 봉우리. 칸마다 하나씩 서고 이웃 봉우리와 겹쳐 산줄기가 된다.
// v 아래 3비트 꼴(0~5, 6 낮고 넓은 바위 덩이), 8 눈 덮임, 16~112 산덩이 안쪽 깊이(0~7: 클수록 높다).
func peakMesh(v int) *Mesh {
	m := NewMesh()
	m.Edges = true
	m.SetMat(MatRock)
	shape, snowy, lvl := v&7, v&8 != 0, float64(v>>4&7)
	rocks := []RGB{hexc(0x8a7e6c), hexc(0x7d7468), hexc(0x948670), hexc(0x7a7066), hexc(0x887a66), hexc(0x827c72), hexc(0x847a6c)}
	rc := rocks[shape%len(rocks)]
	h := 1.1 + 0.85*lvl + 0.18*float64(shape%3)
	snowT := 0.88 - 0.045*lvl
	if snowy {
		snowT = 0.62 - 0.05*lvl
	}
	veg := !snowy
	// 칸 안에서 조금 비켜 세운다(격자 느낌을 줄인다)
	ox, oy := 0.18*math.Sin(float64(shape)*2.3+lvl), 0.18*math.Cos(float64(shape)*1.7+lvl*1.3)
	r := 0.8 + 0.17*lvl
	if shape == 6 {
		peakCrag(m, ox, oy, r*1.15, h*0.5, 9, int(lvl)+3, rc.Scale(0.93), snowT-0.1, veg)
		return m
	}
	// 낮은 어깨 봉우리 → 큰 봉우리(뒤에서 앞으로 겹친다)
	sa := float64(shape)*1.3 + 0.6
	peakCrag(m, ox+math.Cos(sa)*0.32, oy+math.Sin(sa)*0.32, r*0.7, h*0.6, 7, shape+11, rc.Scale(0.95), snowT+0.1, veg)
	peakCrag(m, ox, oy, r, h, 8, shape, rc, snowT, veg)
	// 기슭 돌무더기
	m.SetMat(MatRock)
	for i := 0; i < 3; i++ {
		a := sa + 2.2 + float64(i)*1.1
		m.Begin(1)
		m.rock(math.Cos(a)*0.62, math.Sin(a)*0.62, 0, 0.13+0.03*float64(i), 0.12+0.05*float64((i+shape)%3), a, 5, rc.Scale(0.9), i+shape)
	}
	return m
}

// peakCrag: 울퉁불퉁한 바위 봉우리 하나(층마다 꼭짓점을 흔든 원뿔). snowT(0~1) 위는 눈.
func peakCrag(m *Mesh, cx, cy, r, h float64, n, seed int, rc RGB, snowT float64, veg bool) {
	defer m.primBegin().primEnd()
	m.Begin(1)
	j := func(i, k int) float64 { return math.Sin(float64(seed*37+i*13+k*7)*1.7)*0.5 + 0.5 }
	lv := []float64{0, 0.22, 0.45, 0.66, 0.84}
	lean := float64(seed%3-1) * 0.08
	rings := make([][]V3, len(lv))
	for k, t := range lv {
		rr := r * math.Pow(1-t, 0.85)
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi + float64(seed)*0.7 + float64(k)*0.25
			f := 0.66 + 0.6*j(i, k)
			z := h * (t + (j(i+3, k)-0.5)*0.08*float64(min(k, 1)))
			rings[k] = append(rings[k], v3(cx+lean*t+math.Cos(a)*rr*f, cy-lean*t*0.5+math.Sin(a)*rr*f, z))
		}
	}
	// 꼭대기: 짧은 등마루 두 점
	ta := float64(seed) * 1.9
	top := []V3{v3(cx+lean+math.Cos(ta)*r*0.07, cy+math.Sin(ta)*r*0.07, h), v3(cx+lean-math.Cos(ta)*r*0.1, cy-math.Sin(ta)*r*0.1, h*0.95)}
	snow := hexc(0xeef2f6)
	scrub := hexc(0x5f6a3c)
	col := func(z0, z1 float64, i, k int) RGB {
		t := (z0 + z1) / 2 / h
		sh := 0.84 + 0.26*j(i+5, k+2)
		if k%2 == 1 {
			sh *= 0.94 // 지층 띠
		}
		switch {
		case t > snowT+0.06 || (t > snowT-0.08 && j(i+9, k) > 0.45):
			return snow.Scale(0.9 + 0.1*j(i, k+4))
		case veg && k == 0 && j(i+2, 7) > 0.3:
			return rc.Mix(scrub, 0.55).Scale(sh) // 기슭 덤불
		case veg && k == 1 && j(i+4, 8) > 0.6:
			return rc.Mix(scrub, 0.3).Scale(sh)
		}
		return rc.Scale(sh)
	}
	for k := 0; k+1 < len(rings); k++ {
		a, b := rings[k], rings[k+1]
		for i := 0; i < n; i++ {
			q := (i + 1) % n
			m.Face(col(a[i].Z, b[i].Z, i, k), a[i], a[q], b[q], b[i])
		}
	}
	last := rings[len(rings)-1]
	for i := 0; i < n; i++ {
		q := (i + 1) % n
		tp := top[0]
		if i >= n/2 {
			tp = top[1]
		}
		m.Face(col(last[i].Z, tp.Z, i, 9), last[i], last[q], tp)
	}
	m.Face(col(h, h, 1, 9), last[n/2], top[0], top[1])
	m.Face(col(h, h, 2, 9), last[0], top[1], top[0])
}

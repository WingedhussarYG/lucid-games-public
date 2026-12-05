package main

import "math"

// 눈·얼음 세계의 바다: 대부분은 배가 다니는 열린 바다이고, 좁은 물굽이·만·작은 못과
// 극지 가장자리 띠만 얼어붙은 바다(해빙)가 된다.
//
// 얼어붙은 바다 칸은 지형 값(TWater/TShallow)을 그대로 두고 Map.Ice 로만 표시한다.
//   - 배: 들어갈 수 없다(항구·어망·배 길찾기·AI 바닷길 모두 제외).
//   - 땅 유닛: 지형 값이 그대로라 예전과 똑같다(깊은 물 = 못 지나감, 얕은 물 = 지나감).
//     그래서 땅길·기지 배치·균형은 바뀌지 않는다. 깊은 해빙은 부서진 유빙·압력 능선(못 지나감)으로,
//     얕은 해빙은 평평한 연안 얼음(지나감)으로 그린다.
//   - 비행·부양 유닛: 물 위처럼 지나간다.
// 계산에는 난수를 쓰지 않으므로 지도 생성의 난수 순서는 그대로다.

// seaIceWorld: 눈 생물군계이거나 눈·얼음 잔무늬 행성인가(캠페인·도시 행성 제외).
func (g *Game) seaIceWorld() bool {
	if g.S.Campaign != nil || voidMap() {
		return false
	}
	if g.Map.Biome == bSnow {
		return true
	}
	if p := curPlanet; p != nil {
		if p.Biome == bSnow {
			return true
		}
		fx := planetFXs[p.Key]
		return fx.Detail == dtIce || fx.Detail == dtSnow
	}
	return false
}

// IsIce: 얼어붙은 바다 칸(나중에 땅으로 바뀐 칸은 표시가 남아 있어도 얼음이 아니다).
func (m *Map) IsIce(i int) bool { return i < len(m.Ice) && m.Ice[i] && shipWaterT(m.T[i]) }

// ShipWater: 배가 떠 있을 수 있는 칸(얼지 않은 깊은 물·얕은 물).
func (m *Map) ShipWater(i int) bool { return shipWaterT(m.T[i]) && !m.IsIce(i) }

// OpenSea: 얼지 않은 깊은 물(항구 자리 찾기용).
func (m *Map) OpenSea(i int) bool { return m.T[i] == TWater && !m.IsIce(i) }

const (
	seaIceMinOpen  = 60   // 이보다 작은 열린 물 조각은 쓸모가 없어 함께 언다
	seaIceMaxShare = 0.40 // 얼어붙은 바다가 전체 물의 이 비율을 넘으면 극지 띠를 빼고, 그래도 넘으면 좁은 곳만 남긴다
)

// freezeSea: 지형 생성 직후(자원 배치 전) 한 번 부른다.
func (g *Game) freezeSea() {
	m := g.Map
	m.Ice = nil
	if !g.seaIceWorld() {
		return
	}
	water := 0
	for _, t := range m.T {
		if shipWaterT(t) {
			water++
		}
	}
	if water == 0 {
		return
	}
	if m.Kind == wolfKey {
		m.Ice = wolfIceMask(m)
		return
	}
	r := max(3, m.W/40)
	try := func(r int, band bool) ([]bool, int) {
		ice := seaIceMask(m, r, band)
		n := 0
		for _, v := range ice {
			if v {
				n++
			}
		}
		return ice, n
	}
	ice, n := try(r, true)
	if float64(n) > seaIceMaxShare*float64(water) {
		ice, n = try(r, false)
	}
	for r > 2 && float64(n) > seaIceMaxShare*float64(water) {
		r--
		ice, n = try(r, false)
	}
	if float64(n) > seaIceMaxShare*float64(water) || n >= water {
		return // 물이 거의 다 좁은 물길뿐인 지도: 얼리지 않는다(바다가 전부 어는 일은 없다)
	}
	if n > 0 {
		m.Ice = ice
	}
}

// seaIceMask: r 칸 반경의 원판이 들어가지 못하는 좁은 물(물굽이·만·강·작은 못), 극지 띠, 작은 열린 물 조각.
func seaIceMask(m *Map, r int, band bool) []bool {
	W, H := m.W, m.H
	n := W * H
	wet := func(i int) bool { return shipWaterT(m.T[i]) }
	// 땅까지의 체비쇼프 거리(지도 밖은 바다가 이어진다고 본다)
	dist := make([]int16, n)
	q := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if wet(i) {
			dist[i] = math.MaxInt16
		} else {
			q = append(q, i)
		}
	}
	for h := 0; h < len(q); h++ {
		i := q[h]
		x, y := i%W, i/W
		for _, d := range dirs8 {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= W || ny >= H {
				continue
			}
			j := ny*W + nx
			if dist[j] > dist[i]+1 {
				dist[j] = dist[i] + 1
				q = append(q, j)
			}
		}
	}
	// 열림(opening): 거리 r 이상인 '중심' 칸에서 물을 따라 r-1 칸까지 퍼진 곳이 열린 바다
	open := make([]bool, n)
	step := make([]int16, n)
	q = q[:0]
	for i := 0; i < n; i++ {
		if wet(i) && int(dist[i]) >= r {
			open[i] = true
			q = append(q, i)
		}
	}
	for h := 0; h < len(q); h++ {
		i := q[h]
		if int(step[i]) >= r-1 {
			continue
		}
		x, y := i%W, i/W
		for _, d := range dirs8 {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= W || ny >= H {
				continue
			}
			j := ny*W + nx
			if !open[j] && wet(j) {
				open[j] = true
				step[j] = step[i] + 1
				q = append(q, j)
			}
		}
	}
	// 극지 띠: 위쪽(북쪽) 가장자리의 물결 모양 띠
	if band {
		for x := 0; x < W; x++ {
			fx := float64(x)
			b := int(float64(H) * (0.035 + 0.014*math.Sin(fx*0.21) + 0.008*math.Sin(fx*0.57+1.3)))
			for y := 0; y < b && y < H; y++ {
				open[y*W+x] = false
			}
		}
	}
	// 작은 열린 조각은 함께 언다
	seen := make([]bool, n)
	for i := 0; i < n; i++ {
		if !open[i] || seen[i] {
			continue
		}
		comp := []int{i}
		seen[i] = true
		for h := 0; h < len(comp); h++ {
			x, y := comp[h]%W, comp[h]/W
			for _, d := range dirs8 {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= W || ny >= H {
					continue
				}
				j := ny*W + nx
				if open[j] && !seen[j] {
					seen[j] = true
					comp = append(comp, j)
				}
			}
		}
		if len(comp) < seaIceMinOpen {
			for _, j := range comp {
				open[j] = false
			}
		}
	}
	ice := make([]bool, n)
	for i := 0; i < n; i++ {
		ice[i] = wet(i) && !open[i]
	}
	return ice
}

// dropIcedFish: 얼어붙은 바다 위 물고기를 치운다(지형 생성 중에 미리 놓인 것까지).
func (g *Game) dropIcedFish() {
	if len(g.Map.Ice) == 0 {
		return
	}
	out := g.Kuli[:0]
	for _, e := range g.Kuli {
		if e.T == ENature && e.NK == NFish && g.Map.In(int(e.X), int(e.Y)) && g.Map.IsIce(g.Map.I(int(e.X), int(e.Y))) {
			delete(g.byID, e.ID)
			continue
		}
		out = append(out, e)
	}
	g.Kuli = out
}

// renderTileID: 지형 텍스처의 칸 번호. 얼어붙은 깊은 물 8(유빙), 얼어붙은 얕은 물 9(연안 얼음).
func renderTileID(m *Map, i int) byte {
	if m.IsIce(i) {
		if m.T[i] == TShallow {
			return 9
		}
		return 8
	}
	return byte(m.T[i])
}

// 눈·얼음 행성의 열린 바다 색: 원래 물빛이 너무 밝으면(얼음처럼 보이면) 차가운 짙은 청록으로 바꾼다.
var (
	seaIceOpenLight = hexc(0x4f8ea6)
	seaIceOpenDeep  = hexc(0x1d4a6c)
	seaIcePack      = hexc(0xdfe9ef)
)

func seaIceWater(p *Planet, w [2]RGB, iced bool) [2]RGB {
	if !iced || p == nil || p.Void || p.Lava {
		return w
	}
	lum := func(c RGB) float64 { return c.R*0.3 + c.G*0.59 + c.B*0.11 }
	if lum(w[0]) > 0.52 {
		w[0] = seaIceOpenLight
	}
	if lum(w[1]) > 0.42 {
		w[1] = seaIceOpenDeep
	}
	return w
}

// seaIceMini: 작은 지도 색(얼어붙은 바다는 흰 얼음, 눈 세계의 열린 바다는 차가운 청록).
func seaIceMini(g *Game, i int, t Terrain) RGB {
	m := g.Map
	if m.IsIce(i) {
		if t == TShallow {
			return hexc(0xb4cad8)
		}
		return seaIcePack
	}
	if t == TWater && curPlanet != nil && g.seaIceWorld() {
		w := seaIceWater(curPlanet, curPlanet.Water, true)
		return w[1].Mix(w[0], 0.4)
	}
	return sfTerrainMini(t)
}

const seaIceWhy = "얼어붙은 바다에는 지을 수 없습니다. 열린 바다를 고르세요."

// iceUnder: 물 위 건물(항구·어망) 자리에 얼어붙은 바다가 끼어 있는가(거절 이유 표시용).
func (g *Game) iceUnder(k BKind, x, y, s int) bool {
	if !bdefs[k].Water || len(g.Map.Ice) == 0 {
		return false
	}
	for ty := y; ty < y+s; ty++ {
		for tx := x; tx < x+s; tx++ {
			if g.Map.In(tx, ty) && g.Map.IsIce(g.Map.I(tx, ty)) {
				return true
			}
		}
	}
	return false
}

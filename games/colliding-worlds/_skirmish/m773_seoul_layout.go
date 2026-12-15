package main

// 91, 92는 새 지도의 광장 바닥과 기념물이다. 기존 표식 번호와 점유 정보는 보존한다.
const (
	mkSeoulSquare int8 = 91
	mkSeoulStatue int8 = 92
)

// 남문과 광장의 중심선을 같은 칸 또는 반 칸에 놓는다.
// lanes는 시작 지점, 건물 블록, 자원 생성을 피하게 하되 실제 유닛과 건설은 허용한다.
func (c *mapCtx) seoulAxis(palace megaObj) {
	m := c.m
	x, y, f := int(palace.X), int(palace.Y), int(palace.FP)
	cy := y + f
	if cy+f > c.n || x < 1 || x+f >= c.n {
		return
	}
	c.g.megas = append(c.g.megas, megaObj{X: palace.X, Y: int16(cy), FP: palace.FP, K: mkSeoulSquare, Big: true})
	half := (f + 1) / 2
	pad := (f*32 + 99) / 100
	for j := cy; j < cy+f; j++ {
		for i := x + f - half - pad; i < x+half+pad; i++ {
			at := m.I(i, j)
			c.lanes[at] = true
			m.T[at] = TGrass2
		}
	}
	// 두 동상은 사방에 통로를 두고 주춧돌이 있는 칸만 막는다.
	side := max(3, f/6)
	if (side-f)%2 != 0 {
		side++
	}
	for v, percent := range []int{40, 79} {
		dy := (f*percent + 50) / 100
		c.marker(float64(x)+float64(f)*.5, float64(cy+dy), side, mkSeoulStatue, v, .54)
	}
	// 북쪽 능선과 이어지는 궁역은 평탄하게 만든다.
	for j := y; j <= cy+f; j++ {
		for i := x; i <= x+f; i++ {
			if j <= cy || abs(i-x-f/2) <= pad+1 {
				m.Relief[j*(c.n+1)+i] = m.Relief[cy*(c.n+1)+x+f/2]
			}
		}
	}
}

// 도심 전체를 비우지 않고 여섯 권역에서 기존 본진과 떨어진 평지를 선택한다.
// 생성기의 난수를 소비하지 않으며 이미 배치한 건물이나 지형을 지우지 않는다.
func (c *mapCtx) seoulOpenLots() {
	n, m := c.n, c.m
	r := clampi(n/30, 4, 6)
	var lots []Pt
	for _, anchor := range []Pt{{29, 43}, {66, 39}, {30, 66}, {65, 67}, {52, 81}, {82, 54}} {
		ax, ay := n*anchor.X/100, n*anchor.Y/100
		found := false
		for d := 0; d <= n/9 && !found; d++ {
			for dy := -d; dy <= d && !found; dy++ {
				for dx := -d; dx <= d; dx++ {
					if max(abs(dx), abs(dy)) != d {
						continue
					}
					x, y := ax+dx, ay+dy
					if x < r+2 || y < r+2 || x+r+2 >= n || y+r+2 >= n {
						continue
					}
					ok := true
					for _, s := range c.starts {
						if max(abs(x-s.X-2), abs(y-s.Y-2)) < r+10 {
							ok = false
							break
						}
					}
					for _, s := range lots {
						if max(abs(x-s.X), abs(y-s.Y)) < 2*r+5 {
							ok = false
							break
						}
					}
					if !ok {
						continue
					}
					for j := y - r; j <= y+r && ok; j++ {
						for i := x - r; i <= x+r; i++ {
							t := m.I(i, j)
							if c.lanes[t] || m.Occ[t] != 0 || !isLandT(m.T[t]) || int(m.Relief[j*(n+1)+i]) > n/7 {
								ok = false
								break
							}
						}
					}
					if !ok {
						continue
					}
					for j := y - r; j <= y+r; j++ {
						for i := x - r; i <= x+r; i++ {
							k := m.I(i, j)
							c.lanes[k] = true
							m.T[k] = TGrass2
						}
					}
					lots = append(lots, Pt{x, y})
					found = true
					break
				}
			}
		}
	}
}

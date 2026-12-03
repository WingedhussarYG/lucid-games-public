package main

import "math"

// 성벽·성문·화포 망루
//   성벽은 1칸짜리 조각을 끌어서 한 줄로 놓고, 이웃 조각과 이어진 모양으로 그린다.
//   성문은 길쭉한 건물(나무 3칸, 돌 4칸)로, 다 지으면 아군만 지나간다(잠그면 아무도 못 지나감).

func isWallK(k BKind) bool { return k == BPalisade || k == BWall }
func isGateK(k BKind) bool { return k == BPalGate || k == BGate }

// wallFam: 같은 계열끼리 이어진다(1 나무, 2 돌)
func wallFam(k BKind) int {
	switch k {
	case BPalisade, BPalGate:
		return 1
	case BWall, BGate:
		return 2
	}
	return 0
}

func gateLen(k BKind) int {
	if k == BGate {
		return 4
	}
	return 3
}

// footprint: 건물이 차지하는 칸(가로 x, 세로 y). 성문은 axis가 0이면 x 방향으로 길다.
func footprint(k BKind, axis int) (int, int) {
	if isGateK(k) {
		L := gateLen(k)
		if axis == 1 {
			return 1, L
		}
		return L, 1
	}
	s := bdefs[k].Size
	return s, s
}

func (e *Ent) fw() int {
	if e.FW > 0 {
		return e.FW
	}
	return e.Size
}

func (e *Ent) fh() int {
	if e.FH > 0 {
		return e.FH
	}
	return e.Size
}

// gateMark: 성문 칸의 통과 표시를 갱신한다.
func (g *Game) gateMark(e *Ent, on bool) {
	m := g.Map
	if len(m.Gate) != m.W*m.H {
		m.Gate = make([]int8, m.W*m.H)
	}
	v := int8(0)
	if on && e.Built && !e.Dead {
		if e.Locked {
			v = -1
		} else {
			v = int8(e.Owner + 1)
		}
	}
	for y := int(e.Y); y < int(e.Y)+e.fh(); y++ {
		for x := int(e.X); x < int(e.X)+e.fw(); x++ {
			if m.In(x, y) {
				m.Gate[m.I(x, y)] = v
			}
		}
	}
}

// ToggleGateLock: 성문을 잠그거나 연다.
func (g *Game) ToggleGateLock(e *Ent, lock bool) {
	if !isGateK(e.BK) {
		return
	}
	e.Locked = lock
	g.occupy(e, true)
}

// wallLine: 두 칸을 잇는 8방향 직선(대각선 조각은 서로 맞닿아 틈이 없다)
func wallLine(x0, y0, x1, y1 int) []Pt {
	var out []Pt
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		out = append(out, Pt{x0, y0})
		if x0 == x1 && y0 == y1 || len(out) > 400 {
			break
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
	return out
}

// PlaceWallLine: 끌어 놓은 줄을 따라 성벽 토대를 놓는다. 놓은 조각 수를 돌려준다.
func (g *Game) PlaceWallLine(p *Player, k BKind, x0, y0, x1, y1 int, builders []*Ent) int {
	if ok, _ := g.CanBuildKind(p, k); !ok {
		return 0
	}
	n := 0
	var first *Ent
	for _, t := range wallLine(x0, y0, x1, y1) {
		if !g.CanPlace(p, k, t.X, t.Y) {
			continue
		}
		if !p.Pay(p.BldCost(k)) {
			break
		}
		b := g.PlaceBuilding(p.ID, k, t.X, t.Y, false)
		if first == nil {
			first = b
		}
		n++
	}
	if first != nil {
		for _, v := range builders {
			g.CmdBuild(v, g.nearestFoundation(v.X, v.Y, p.ID, 999, wallFam(k)))
		}
	}
	return n
}

// nearestFoundation: 가장 가까운 짓다 만 성벽·성문(fam이 0이면 아무 계열)
func (g *Game) nearestFoundation(x, y float64, owner int, r float64, fam int) *Ent {
	var best *Ent
	bd := r
	for _, e := range g.Ents {
		if e.Dead || e.T != EBuilding || e.Built || e.Owner != owner || wallFam(e.BK) == 0 || fam != 0 && wallFam(e.BK) != fam {
			continue
		}
		if d := math.Hypot(e.CX()-x, e.CY()-y); d < bd {
			best, bd = e, d
		}
	}
	return best
}

// gateAxisAt: 그 자리에 놓인 성벽 방향을 보고 성문 방향을 고른다(없으면 def).
func (g *Game) gateAxisAt(p *Player, k BKind, cx, cy, def int) int {
	fam := wallFam(k)
	cnt := func(dx, dy int) int {
		n := 0
		for s := -2; s <= 2; s++ {
			x, y := cx+dx*s, cy+dy*s
			if !g.Map.In(x, y) {
				continue
			}
			if id := g.Map.Occ[g.Map.I(x, y)]; id != 0 {
				if o := g.byID[int(id)]; o != nil && o.Owner == p.ID && isWallK(o.BK) && wallFam(o.BK) == fam {
					n++
				}
			}
		}
		return n
	}
	ax, ay := cnt(1, 0), cnt(0, 1)
	switch {
	case ax > ay:
		return 0
	case ay > ax:
		return 1
	}
	return def
}

// gateOrigin: 커서 칸을 가운데로 하는 성문의 왼쪽 위 칸
func gateOrigin(k BKind, cx, cy, axis int) (int, int) {
	L := gateLen(k)
	if axis == 1 {
		return cx, cy - L/2
	}
	return cx - L/2, cy
}

// CanPlaceGate: 빈 땅이나 같은 계열의 내 성벽 위에만 놓을 수 있다.
func (g *Game) CanPlaceGate(p *Player, k BKind, x, y, axis int) bool {
	w, h := footprint(k, axis)
	fam := wallFam(k)
	for ty := y; ty < y+h; ty++ {
		for tx := x; tx < x+w; tx++ {
			if !g.Map.In(tx, ty) {
				return false
			}
			i := g.Map.I(tx, ty)
			if p.Explored != nil && !p.Explored[i] {
				return false
			}
			if g.Map.T[i] == TWater {
				return false
			}
			if id := g.Map.Occ[i]; id != 0 {
				o := g.byID[int(id)]
				if o == nil || o.Owner != p.ID || !isWallK(o.BK) || wallFam(o.BK) != fam {
					return false
				}
			}
			for _, id := range g.grid[i] {
				if o := g.byID[int(id)]; o != nil && o.T == EUnit && !o.Dead && o.Owner != p.ID && o.In == 0 {
					return false
				}
			}
		}
	}
	return true
}

// PlaceGateOrder: 성문 토대를 놓는다(밑에 있던 내 성벽은 걷어 낸다).
func (g *Game) PlaceGateOrder(p *Player, k BKind, x, y, axis int, builders []*Ent) *Ent {
	if ok, _ := g.CanBuildKind(p, k); !ok {
		return nil
	}
	if !g.CanPlaceGate(p, k, x, y, axis) {
		return nil
	}
	if !p.Pay(p.BldCost(k)) {
		return nil
	}
	w, h := footprint(k, axis)
	for ty := y; ty < y+h; ty++ {
		for tx := x; tx < x+w; tx++ {
			if id := g.Map.Occ[g.Map.I(tx, ty)]; id != 0 {
				if o := g.byID[int(id)]; o != nil {
					g.removeQuiet(o)
				}
			}
		}
	}
	b := g.PlaceBuildingA(p.ID, k, x, y, false, axis)
	for _, v := range builders {
		g.CmdBuild(v, b)
	}
	return b
}

// removeQuiet: 잃은 것으로 치지 않고 없앤다(성문 자리의 성벽 등)
func (g *Game) removeQuiet(e *Ent) {
	if e.Dead {
		return
	}
	e.Dead = true
	e.HP = 0
	e.Sel = false
	e.DeadT = 1e9
	g.occupy(e, false)
	g.dirty = true
}

// wallMask: 이웃한 같은 계열 성벽·성문 방향(dirs8 순서 비트). 대각선은 곧은 이웃이 없을 때만.
func (g *Game) wallMask(e *Ent) int {
	fam := wallFam(e.BK)
	x, y := int(e.X), int(e.Y)
	link := func(dx, dy int) bool {
		nx, ny := x+dx, y+dy
		if !g.Map.In(nx, ny) {
			return false
		}
		id := g.Map.Occ[g.Map.I(nx, ny)]
		if id == 0 {
			return false
		}
		o := g.byID[int(id)]
		return o != nil && o.Owner == e.Owner && wallFam(o.BK) == fam && o.ID != e.ID
	}
	mask := 0
	for d := 0; d < 4; d++ {
		if link(dirs8[d][0], dirs8[d][1]) {
			mask |= 1 << d
		}
	}
	for d := 4; d < 8; d++ {
		dx, dy := dirs8[d][0], dirs8[d][1]
		if link(dx, dy) && !link(dx, 0) && !link(0, dy) {
			mask |= 1 << d
		}
	}
	return mask
}

// gateOpen: 성문 근처에 지나갈 아군이 있으면 열린 모습
func (g *Game) gateOpen(e *Ent) bool {
	if !e.Built || e.Locked {
		return false
	}
	open := false
	g.near(e.CX(), e.CY(), float64(gateLen(e.BK))/2+1.6, func(o *Ent) bool {
		if o.T == EUnit && !o.Dead && o.In == 0 && g.Allied(o.Owner, e.Owner) && o.Moving {
			open = true
			return true
		}
		return false
	})
	return open
}

// ---- 모형 ----

// prism: 바닥 두 점(a→b)을 따라 폭 2hw, 높이 z0~z1인 기울어진 상자
func prism(m *Mesh, ax, ay, bx, by, hw, z0, z1 float64, side, top RGB) {
	dx, dy := bx-ax, by-ay
	l := math.Hypot(dx, dy)
	if l < 1e-6 {
		return
	}
	nx, ny := -dy/l*hw, dx/l*hw
	p := [4][2]float64{{ax + nx, ay + ny}, {bx + nx, by + ny}, {bx - nx, by - ny}, {ax - nx, ay - ny}}
	m.Face(top, v3(p[0][0], p[0][1], z1), v3(p[1][0], p[1][1], z1), v3(p[2][0], p[2][1], z1), v3(p[3][0], p[3][1], z1))
	for i := 0; i < 4; i++ {
		j := (i + 1) % 4
		m.Face(side, v3(p[i][0], p[i][1], z0), v3(p[j][0], p[j][1], z0), v3(p[j][0], p[j][1], z1), v3(p[i][0], p[i][1], z1))
	}
}

// wallMesh: 성벽 조각 하나(칸 가운데 0.5,0.5). mask는 이어진 방향.
func wallMesh(k BKind, st *ArtStyle, pc RGB, mask int, fort bool) *Mesh {
	m := NewMesh()
	m.Edges = true
	cx, cy := 0.5, 0.5
	var arms [][2]float64
	for d := 0; d < 8; d++ {
		if mask&(1<<d) != 0 {
			arms = append(arms, [2]float64{float64(dirs8[d][0]) * 0.5, float64(dirs8[d][1]) * 0.5})
		}
	}
	if k == BPalisade {
		m.Begin(1)
		m.SetMat(MatBark)
		log := st.Wood.Mix(hexc(0x8a6a44), 0.35)
		h := 0.72
		post := func(x, y float64, i int) {
			hh := h * (0.92 + 0.08*math.Sin(float64(i)*2.3+x*7+y*5))
			c := log.Scale(0.9 + 0.12*math.Sin(float64(i)*1.7+x*3))
			m.Rod(v3(x, y, 0), v3(x, y, hh), 0.075, 0.07, 6, c)
			m.Cone(x, y, hh, 0.12, 0.07, 6, c.Scale(1.1))
		}
		post(cx, cy, 0)
		for ai, a := range arms {
			l := math.Hypot(a[0], a[1])
			n := int(l/0.14 + 0.5)
			for i := 1; i <= n; i++ {
				f := float64(i) / float64(n)
				post(cx+a[0]*f, cy+a[1]*f, ai*10+i)
			}
			// 가로 받침목
			m.Rod(v3(cx, cy, h*0.35), v3(cx+a[0], cy+a[1], h*0.35), 0.025, 0.025, 4, st.Wood.Scale(0.75))
		}
		if len(arms) == 0 {
			post(cx+0.14, cy, 1)
			post(cx, cy+0.14, 2)
		}
		return m
	}
	// 석벽(문명 견본 성에 맞춘 재질·색·흉벽 꼴, wallKitOf)
	wk := wallKitOf(st)
	stone := wk.c
	if fort {
		stone = stone.Scale(0.92)
	}
	hw, h := 0.2, 0.78
	if fort {
		hw, h = 0.24, 0.92
	}
	m.Begin(1)
	m.SetMat(wk.mat)
	if fort && wk.mat == MatStone {
		m.SetMat(MatCut)
	}
	// 가운데 기둥(이음매)
	ph := h + 0.06
	m.Box(cx-hw-0.02, cy-hw-0.02, 0, cx+hw+0.02, cy+hw+0.02, ph, stone, stone.Scale(1.04))
	for _, a := range arms {
		prism(m, cx, cy, cx+a[0], cy+a[1], hw, 0, h, stone, stone.Scale(1.05))
		l := math.Hypot(a[0], a[1])
		nx, ny := -a[1]/l, a[0]/l
		at := func(f, sd, off float64) (float64, float64) {
			return cx + a[0]*f + nx*off*sd, cy + a[1]*f + ny*off*sd
		}
		if wk.band != (RGB{}) {
			// 벽 위 띠(벽돌 띠·붉은 띠)
			prism(m, cx, cy, cx+a[0], cy+a[1], hw+0.006, h*0.62, h*0.62+0.04, wk.band, wk.band)
		}
		switch wk.crown {
		case crCap:
			// 기와·널 덮개(동아시아 담·목책): 양쪽으로 비탈진 지붕
			ax, ay := at(0, 1, hw+0.05)
			bx, by := at(1, 1, hw+0.05)
			ax2, ay2 := at(0, -1, hw+0.05)
			bx2, by2 := at(1, -1, hw+0.05)
			rx0, ry0 := at(0, 1, 0)
			rx1, ry1 := at(1, 1, 0)
			m.SetMat(wk.capM)
			m.Face(wk.cap, v3(ax, ay, h-0.01), v3(bx, by, h-0.01), v3(rx1, ry1, h+0.11), v3(rx0, ry0, h+0.11))
			m.Face(wk.cap.Scale(0.85), v3(ax2, ay2, h-0.01), v3(bx2, by2, h-0.01), v3(rx1, ry1, h+0.11), v3(rx0, ry0, h+0.11))
			m.SetMat(wk.mat)
		case crPlain:
			prism(m, cx, cy, cx+a[0], cy+a[1], hw+0.015, h, h+0.04, stone.Scale(0.9), stone.Scale(1.06))
		default:
			n := int(l / 0.16)
			for i := 0; i < n; i++ {
				f0 := (float64(i) + 0.55) / float64(n)
				f1 := math.Min(1, f0+0.45/float64(n))
				fm := (f0 + f1) / 2
				for _, sd := range []float64{-1, 1} {
					x0, y0 := at(f0, sd, hw-0.035)
					x1, y1 := at(f1, sd, hw-0.035)
					switch wk.crown {
					case crSwallow:
						// 제비꼬리(기벨린) 흉벽: 가운데가 V로 파인 두 뿔
						xa, ya := at(fm-0.012, sd, hw-0.035)
						xb, yb := at(fm+0.012, sd, hw-0.035)
						prism(m, x0, y0, x1, y1, 0.035, h, h+0.07, stone.Scale(0.97), stone.Scale(1.08))
						prism(m, x0, y0, xa, ya, 0.035, h+0.07, h+0.14, stone.Scale(0.97), stone.Scale(1.08))
						prism(m, xb, yb, x1, y1, 0.035, h+0.07, h+0.14, stone.Scale(0.97), stone.Scale(1.08))
					case crStepped:
						// 계단 흉벽(페르시아·메소포타미아)
						prism(m, x0, y0, x1, y1, 0.035, h, h+0.05, stone.Scale(0.97), stone.Scale(1.08))
						xa, ya := at(f0+(f1-f0)*0.2, sd, hw-0.035)
						xb, yb := at(f1-(f1-f0)*0.2, sd, hw-0.035)
						prism(m, xa, ya, xb, yb, 0.035, h+0.05, h+0.09, stone.Scale(0.97), stone.Scale(1.08))
						xc, yc := at(f0+(f1-f0)*0.38, sd, hw-0.035)
						xd, yd := at(f1-(f1-f0)*0.38, sd, hw-0.035)
						prism(m, xc, yc, xd, yd, 0.035, h+0.09, h+0.13, stone.Scale(0.97), stone.Scale(1.08))
					case crRound:
						// 둥근·뾰족 흉벽(이슬람·인도·흙 성벽): 아래 몸 + 좁아지는 머리
						prism(m, x0, y0, x1, y1, 0.035, h, h+0.07, stone.Scale(0.97), stone.Scale(1.08))
						xa, ya := at(f0+(f1-f0)*0.22, sd, hw-0.035)
						xb, yb := at(f1-(f1-f0)*0.22, sd, hw-0.035)
						prism(m, xa, ya, xb, yb, 0.03, h+0.07, h+0.11, stone.Scale(0.97), stone.Scale(1.1))
						xc, yc := at(fm-0.006, sd, hw-0.035)
						xd, yd := at(fm+0.006, sd, hw-0.035)
						prism(m, xc, yc, xd, yd, 0.02, h+0.11, h+0.135, stone, stone.Scale(1.1))
					default:
						prism(m, x0, y0, x1, y1, 0.035, h, h+0.1, stone.Scale(0.97), stone.Scale(1.08))
					}
				}
			}
		}
	}
	switch wk.crown {
	case crCap:
		m.SetMat(wk.capM)
		m.Pyramid(cx-hw-0.06, cy-hw-0.06, cx+hw+0.06, cy+hw+0.06, ph, 0.14, wk.cap)
	case crPlain:
		m.Box(cx-hw-0.04, cy-hw-0.04, ph, cx+hw+0.04, cy+hw+0.04, ph+0.04, stone.Scale(0.9), stone.Scale(1.05))
	default:
		m.Crenel(cx-hw-0.02, cy-hw-0.02, cx+hw+0.02, cy+hw+0.02, ph, 0.07, stone)
		if len(arms) == 0 {
			m.Box(cx-hw-0.05, cy-hw-0.05, ph, cx+hw+0.05, cy+hw+0.05, ph+0.04, stone.Scale(0.95), stone)
		}
	}
	return m
}

// ---- 문명별 성벽 꼴(5.1) ----

const (
	crSquare = iota
	crSwallow
	crStepped
	crRound
	crCap
	crPlain
)

type wallKit struct {
	c     RGB
	mat   Mat
	crown int
	cap   RGB // 덮개(crCap) 색
	capM  Mat
	band  RGB // 벽 띠(0이면 없음)
}

// wallKitOf: 견본 성의 재질·색에 맞춘 성벽(견본 건축을 끄면 예전 회색 돌)
func wallKitOf(st *ArtStyle) wallKit {
	def := wallKit{c: st.Stone, mat: MatStone, crown: crSquare}
	if !archV2 {
		return def
	}
	brick := func(c uint32, cr int) wallKit { return wallKit{c: hexc(c), mat: MatBrick, crown: cr} }
	stoneK := func(c uint32, cr int) wallKit { return wallKit{c: hexc(c), mat: MatStone, crown: cr} }
	mud := func(c uint32, cr int) wallKit { return wallKit{c: hexc(c), mat: MatMud, crown: cr} }
	switch st.Civ {
	case "zhongyuan", "shuhan", "caowei", "dongwu", "jurchen_jin", "khitan_liao":
		return brick(0x8a8a86, crSquare) // 회색 벽돌 성가퀴
	case "haedong":
		return wallKit{c: hexc(0xa8a498), mat: MatStone, crown: crCap, cap: hexc(0x4a4a48), capM: MatTile} // 여장 위 기와
	case "nihon":
		return wallKit{c: hexc(0xeceae2), mat: MatPlaster, crown: crCap, cap: hexc(0x3a3a3c), capM: MatTile} // 흰 회벽 담
	case "daiviet":
		return wallKit{c: hexc(0xa8583a), mat: MatBrick, crown: crCap, cap: hexc(0x8a4a2e), capM: MatTile}
	case "comuni":
		return brick(0xa8583a, crSwallow)
	case "sicily":
		return stoneK(0xd8c49a, crSwallow)
	case "reich", "poland", "lithuania":
		return brick(0xa8583a, crSquare)
	case "slavia", "rusnorse":
		return wallKit{c: hexc(0x8a6040), mat: MatLog, crown: crCap, cap: hexc(0x6a5a48), capM: MatPlank} // 통나무 성벽 지붕
	case "eastrome":
		k := stoneK(0xd8c8a8, crSquare)
		k.band = hexc(0xa8583a) // 벽돌 띠(테오도시우스 성벽)
		return k
	case "eranshahr":
		return mud(0xd8c09a, crStepped)
	case "timurid":
		return brick(0xb07850, crStepped)
	case "caliphate":
		return stoneK(0xe8d6aa, crStepped)
	case "maghreb":
		return mud(0xc08a5a, crRound)
	case "manden":
		return mud(0xb07a4a, crRound)
	case "osman":
		return stoneK(0xe8e2d2, crRound)
	case "abyssinia":
		return stoneK(0xc8b898, crSquare)
	case "hindsultan":
		return stoneK(0xb8604a, crRound) // 붉은 사암 칸구라
	case "rajput":
		return stoneK(0xd8b890, crRound)
	case "tamil":
		return stoneK(0xb8a890, crRound)
	case "bengal":
		return brick(0xc87a54, crRound)
	case "irrawaddy":
		return brick(0xa8583a, crRound)
	case "angkor_realm":
		return stoneK(0xa0503a, crPlain) // 라테라이트
	case "nusantara":
		return wallKit{c: hexc(0x6a4a2a), mat: MatLog, crown: crCap, cap: hexc(0x3a3028), capM: MatThatch}
	case "mexica":
		k := wallKit{c: hexc(0xeee6d0), mat: MatPlaster, crown: crPlain}
		k.band = hexc(0xb8442a)
		return k
	case "maya_cities":
		k := wallKit{c: hexc(0xd8c8a8), mat: MatPlaster, crown: crPlain}
		k.band = hexc(0xb8503a)
		return k
	case "tawantin":
		return stoneK(0xa89a84, crPlain) // 짜 맞춘 돌
	case "arauco", "zipa", "tupinamba":
		return stoneK(0x9a8e7a, crPlain)
	case "ulus", "hunnic", "kipchaks":
		return mud(0xc8b48a, crPlain) // 다진 흙
	case "armenia":
		return stoneK(0xc08878, crSquare)
	case "georgia":
		return stoneK(0xd8c8a0, crSquare)
	}
	switch st.Key {
	case "mesopotamia", "persia_anc":
		return mud(0xc8a878, crStepped)
	case "egypt", "levant_anc":
		return mud(0xd0b088, crRound)
	case "anatolia_anc":
		return stoneK(0xa89c88, crRound)
	case "india_anc":
		return brick(0xb87a54, crRound)
	case "eastasia_anc", "yamato", "dongson":
		return mud(0xa8946c, crPlain)
	case "minoan":
		return stoneK(0xd8ccb0, crPlain)
	}
	return def
}

// gateMesh: 길이 L 칸의 성문. axis 1이면 y 방향. 양 끝에 망루, 가운데 문짝.
func gateMesh(k BKind, st *ArtStyle, pc RGB, axis int, open bool, fort bool) *Mesh {
	m := NewMesh()
	m.Edges = true
	L := float64(gateLen(k))
	// (u: 길이 방향, v: 폭 방향) → (x, y)
	box := func(u0, v0, z0, u1, v1, z1 float64, side, top RGB) {
		if axis == 1 {
			m.Box(v0, u0, z0, v1, u1, z1, side, top)
		} else {
			m.Box(u0, v0, z0, u1, v1, z1, side, top)
		}
	}
	pt := func(u, v, z float64) V3 {
		if axis == 1 {
			return v3(v, u, z)
		}
		return v3(u, v, z)
	}
	door := hexc(0x6a4a2a)
	if k == BPalGate {
		log := st.Wood.Mix(hexc(0x8a6a44), 0.35)
		m.Begin(1)
		m.SetMat(MatBark)
		// 양 끝 통나무 망루
		for _, u := range []float64{0.5, L - 0.5} {
			for _, d := range [][2]float64{{-0.22, -0.22}, {0.22, -0.22}, {-0.22, 0.22}, {0.22, 0.22}} {
				p0, p1 := pt(u+d[0], 0.5+d[1], 0), pt(u+d[0], 0.5+d[1], 1.15)
				m.Rod(p0, p1, 0.07, 0.065, 6, log)
			}
			box(u-0.32, 0.18, 0.95, u+0.32, 0.82, 1.02, st.Wood, st.Wood.Scale(1.1))
			for _, d := range [][2]float64{{-0.25, -0.25}, {0.25, -0.25}, {-0.25, 0.25}, {0.25, 0.25}, {0, -0.27}, {0, 0.27}, {-0.27, 0}, {0.27, 0}} {
				p0 := pt(u+d[0], 0.5+d[1], 1.02)
				m.Rod(p0, p0.Add(v3(0, 0, 0.22)), 0.04, 0.03, 5, log.Scale(1.05))
			}
		}
		// 위 가로대
		box(0.8, 0.38, 0.95, L-0.8, 0.62, 1.05, st.Wood.Scale(0.85), st.Wood)
		m.SetMat(MatPlank)
		dl := (L - 2) / 2
		if open {
			box(1.0, 0.1, 0, 1.08, 0.1+dl, 0.88, door, door.Scale(1.1))
			box(L-1.08, 0.1, 0, L-1.0, 0.1+dl, 0.88, door, door.Scale(1.1))
		} else {
			box(1.0, 0.46, 0, L/2-0.02, 0.54, 0.88, door, door.Scale(1.1))
			box(L/2+0.02, 0.46, 0, L-1.0, 0.54, 0.88, door, door.Scale(1.1))
		}
		m.Flag(pt(0.5, 0.5, 0).X, pt(0.5, 0.5, 0).Y, 1.2, 0.6, pc)
		return m
	}
	wk := wallKitOf(st)
	stone := wk.c
	if fort {
		stone = stone.Scale(0.92)
	}
	m.Begin(1)
	m.SetMat(ternMat(wk.mat == MatStone, MatCut, wk.mat))
	th := 1.45
	if fort {
		th = 1.6
	}
	for _, u := range []float64{0.5, L - 0.5} {
		box(u-0.45, 0.05, 0, u+0.45, 0.95, th, stone, stone.Scale(1.05))
		box(u-0.5, 0.0, th, u+0.5, 1.0, th+0.06, stone.Scale(0.95), stone)
		switch {
		case wk.crown == crCap:
			// 문루 지붕(동아시아·목책)
			p0, p1 := pt(u-0.55, -0.05, 0), pt(u+0.55, 1.05, 0)
			m.SetMat(wk.capM)
			m.Pyramid(math.Min(p0.X, p1.X), math.Min(p0.Y, p1.Y), math.Max(p0.X, p1.X), math.Max(p0.Y, p1.Y), th+0.06, 0.32, wk.cap)
			m.SetMat(ternMat(wk.mat == MatStone, MatCut, wk.mat))
		case wk.crown == crPlain:
		case axis == 1:
			m.Crenel(0, u-0.5, 1, u+0.5, th+0.06, 0.09, stone)
		default:
			m.Crenel(u-0.5, 0, u+0.5, 1, th+0.06, 0.09, stone)
		}
		// 활 구멍
		w := pt(u, 0.96, 0)
		if axis == 1 {
			m.WinX(w.X, w.Y, th*0.55, th*0.75, 0.06, hexc(0x1a1612), false)
		} else {
			m.WinY(w.Y, w.X, th*0.55, th*0.75, 0.06, hexc(0x1a1612), false)
		}
	}
	// 문 위 아치 다리
	box(0.95, 0.12, 0.95, L-0.95, 0.88, 1.2, stone, stone.Scale(1.06))
	if axis == 1 {
		m.Crenel(0.12, 0.95, 0.88, L-0.95, 1.2, 0.08, stone)
	} else {
		m.Crenel(0.95, 0.12, L-0.95, 0.88, 1.2, 0.08, stone)
	}
	m.SetMat(MatPlank)
	dl := (L - 2) / 2
	if open {
		box(1.0, 0.12, 0, 1.08, 0.12+dl*0.9, 0.92, door, door.Scale(1.1))
		box(L-1.08, 0.12, 0, L-1.0, 0.12+dl*0.9, 0.92, door, door.Scale(1.1))
	} else {
		box(0.95, 0.45, 0, L/2-0.02, 0.55, 0.95, door, door.Scale(1.1))
		box(L/2+0.02, 0.45, 0, L-0.95, 0.55, 0.95, door, door.Scale(1.1))
		// 쇠띠
		for _, z := range []float64{0.25, 0.65} {
			box(0.95, 0.44, z, L-0.95, 0.56, z+0.05, hexc(0x3a3a3a), hexc(0x4a4a4a))
		}
	}
	m.SetMat(MatFlat)
	f := pt(0.5, 0.5, 0)
	m.Flag(f.X, f.Y, th+0.06, 0.7, pc)
	return m
}

// bombardMesh: 대포를 얹은 굵은 돌탑
func bombardMesh(st *ArtStyle, pc RGB) *Mesh {
	m := NewMesh()
	m.Edges = true
	m.Begin(1)
	m.SetMat(MatCut)
	stone := st.Stone.Scale(0.95)
	h := 1.35
	if st.RoundTower {
		m.Cylinder(0.5, 0.5, 0, h, 0.42, 14, stone)
		m.Cylinder(0.5, 0.5, h, 0.08, 0.47, 14, stone.Scale(0.95))
	} else {
		m.Box(0.08, 0.08, 0, 0.92, 0.92, h, stone, stone.Scale(1.04))
		m.Box(0.03, 0.03, h, 0.97, 0.97, h+0.08, stone.Scale(0.95), stone)
	}
	m.Crenel(0.05, 0.05, 0.95, 0.95, h+0.08, 0.1, stone)
	m.WinX(0.93, 0.5, h*0.45, h*0.62, 0.08, hexc(0x1a1612), true)
	m.WinY(0.93, 0.5, h*0.45, h*0.62, 0.08, hexc(0x1a1612), true)
	// 대포
	m.Begin(2)
	m.SetMat(MatFlat)
	iron := hexc(0x2e3034)
	m.Box(0.36, 0.36, h+0.08, 0.64, 0.64, h+0.2, st.Wood, st.Wood.Scale(1.1))
	m.Rod(v3(0.5, 0.5, h+0.26), v3(0.98, 0.98, h+0.36), 0.08, 0.055, 10, iron)
	m.Sphere(0.5, 0.5, h+0.26, 0.09, 8, iron)
	// 화약통
	m.Rod(v3(0.25, 0.7, h+0.08), v3(0.25, 0.7, h+0.25), 0.07, 0.07, 8, st.Wood.Scale(0.8))
	m.Flag(0.2, 0.2, h+0.08, 0.7, pc)
	return m
}

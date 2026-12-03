package main

import "math"

// 고원 방목지는 두 목동이 공동으로 운영하는 계절 방목 시설이다.
const (
	pastureDataID   = 9310
	pastureAnimal   = 84.0 // 가축 한 마리의 식량
	pastureBase     = 4    // 기본 가축 수
	herderRate      = farmRate * .98
	pastureWood     = 96.0
	techDomestic    = 1014 // 가축화
	techPastoralism = 1013 // 유목
	techTranshum    = 1012 // 계절 이동 방목
)

// 목장을 쓰는 문명
var pastureCivs = map[string]bool{"khitan_liao": true, "jurchen_jin": true, "ulus": true, "kipchaks": true, "timurid": true}

func addPasture() {
	farm := GD.Blds[bdefs[BFarm].DataID]
	if farm == nil {
		return
	}
	p := *farm
	p.ID, p.Name, p.Int = pastureDataID, "고원 방목지", "PASTURE"
	p.Cost, p.Time, p.HP = Cost{W: pastureWood}, 26, 485
	p.Desc = "두 목동이 방목지를 함께 돌봅니다. 창고 표찰을 연구하면 다음 계절에 가축 두 마리가 더 들어옵니다."
	GD.Blds[pastureDataID] = &p
	for key := range pastureCivs {
		c := GD.CivByKey[key]
		if c == nil {
			continue
		}
		delete(c.bldSet, bdefs[BFarm].DataID)
		c.bldSet[pastureDataID] = true

	}
}

// farmKindOf: 이 플레이어가 짓는 밭(경작지 또는 목장)
func farmKindOf(p *Player) BKind {
	if p != nil && p.Civ != nil && p.Civ.HasBuilding(pastureDataID) {
		return BPasture
	}
	return BFarm
}

func isFarmK(k BKind) bool { return k == BFarm || k == BPasture }

// fieldFood: 새로 짓거나 다시 채운 밭의 식량
func fieldFood(p *Player, k BKind) float64 {
	if k == BPasture {
		animals := pastureBase
		if p.Techs[97201] {
			animals += 2
		}
		return float64(animals)*pastureAnimal + p.Eco.FarmFood + p.teamEco58.FarmFood // 동맹의 경작지 식량 팀 보너스는 목장에도
	}
	return 175 + p.Eco.FarmFood + p.teamEco58.FarmFood
}

// fieldSlots: 밭 하나에서 함께 일할 수 있는 사람 수
func fieldSlots(k BKind) int {
	if k == BPasture {
		return 2
	}
	return 1
}

// fieldWorking: 이 밭에서 지금 일하는 사람(e는 빼고)
func (g *Game) fieldWorking(t *Ent, e *Ent) int {
	n := 0
	for _, id := range []int{t.FarmerID, t.Farmer2} {
		if f := g.E(id); f != nil && (e == nil || f.ID != e.ID) && f.Tgt == t.ID && f.Ord != OIdle && !f.Dead {
			n++
		}
	}
	return n
}

// fieldFree: 이 밭에 일손 자리가 남았는가
func (g *Game) fieldFree(t *Ent, e *Ent) bool { return g.fieldWorking(t, e) < fieldSlots(t.BK) }

// takeField: 일꾼을 밭의 빈자리에 적는다
func (g *Game) takeField(t *Ent, e *Ent) {
	if t.BK != BPasture {
		t.FarmerID = e.ID
		return
	}
	if t.FarmerID == e.ID || t.Farmer2 == e.ID {
		return
	}
	busy := func(id int) bool {
		f := g.E(id)
		return f != nil && f.Tgt == t.ID && f.Ord != OIdle && !f.Dead
	}
	switch {
	case !busy(t.FarmerID):
		t.FarmerID = e.ID
	case !busy(t.Farmer2):
		t.Farmer2 = e.ID
	default:
		t.Farmer2 = e.ID
	}
}

// pastureAnimals: 목장에 남은 가축 수(그림용)
func pastureAnimals(e *Ent) int {
	if e.FoodLeft <= 0 {
		return 0
	}
	return clampi(int(math.Ceil(e.FoodLeft/pastureAnimal-0.001)), 1, 9)
}

// herderSpot: 목동이 서는 자리(두 번째 목동은 다른 가축 곁에)
func herderSpot(t *Ent, e *Ent) (float64, float64) {
	if t.BK == BPasture && t.Farmer2 == e.ID {
		return t.X + 2.9, t.Y + 1.2
	}
	if t.BK == BPasture {
		return t.X + 1.2, t.Y + 2.9
	}
	return t.CX(), t.CY()
}

// ---- 모형 ----

// pastureMesh: 4×4칸 목장. 낮은 나무 울타리, 풀밭, 가운데 펠트 천막(게르)과 물통, 가축(n마리).
func pastureMesh(m *Mesh, st *ArtStyle, pc RGB, age, n int) {
	m.Begin(0)
	m.parts0NoShadow()
	m.SetMat(MatGround)
	grass := hexc(0x7a8a46)
	m.Face(grass, v3(0.1, 0.1, 0.01), v3(3.9, 0.1, 0.01), v3(3.9, 3.9, 0.01), v3(0.1, 3.9, 0.01))
	// 밟힌 흙길(입구에서 천막까지)
	m.SetMat(MatMud)
	m.Face(hexc(0x8a7050), v3(2.6, 1.75, 0.012), v3(3.9, 1.75, 0.012), v3(3.9, 2.25, 0.012), v3(2.6, 2.25, 0.012))
	m.Face(hexc(0x8a7050).Scale(0.95), v3(1.7, 1.6, 0.013), v3(2.4, 1.6, 0.013), v3(2.4, 2.4, 0.013), v3(1.7, 2.4, 0.013))
	// 울타리: 기둥 + 가로대 두 줄(동쪽 가운데는 입구)
	m.Begin(1)
	m.SetMat(MatPlank)
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.4)
	post := func(x, y float64) { m.Rod(v3(x, y, 0), v3(x, y, 0.32), 0.022, 0.02, 4, wood.Scale(0.85)) }
	rail := func(a, b V3) {
		for _, z := range []float64{0.14, 0.27} {
			m.Rod(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), 0.012, 0.012, 3, wood)
		}
	}
	corners := []V3{v3(0.18, 0.32, 0), v3(3.44, 0.12, 0), v3(3.86, 3.47, 0), v3(0.24, 3.86, 0)}
	for i := 0; i < 4; i++ {
		a, b := corners[i], corners[(i+1)%4]
		steps := 6
		for k := 0; k <= steps; k++ {
			p := lerp3(a, b, float64(k)/float64(steps))
			post(p.X, p.Y)
		}
		if i == 1 { // 동쪽(+x): 가운데를 비운 입구
			rail(a, lerp3(a, b, 0.4))
			rail(lerp3(a, b, 0.6), b)
		} else {
			rail(a, b)
		}
	}
	// 사면의 비를 가리는 개방형 나무 쉼터 두 채.
	for _, base := range [][2]float64{{.41, .50}, {.60, 2.02}} {
		x, y := base[0], base[1]
		m.Begin(2)
		m.SetMat(MatPlank)
		for _, dx := range []float64{0, .76} {
			for _, dy := range []float64{0, .48} {
				h := .49 + .22*(dy/.48)
				m.Box(x+dx, y+dy, 0, x+dx+.05, y+dy+.05, h, wood, wood.Scale(.9))
			}
		}
		m.SetMat(MatThatch)
		m.Face(hexc(0xb6a36e), v3(x-.08, y-.08, .46), v3(x+.90, y-.08, .46), v3(x+.90, y+.61, .78), v3(x-.08, y+.61, .78))
	}
	// 건초 더미와 나무 물통
	m.SetMat(MatThatch)
	m.Lathe(0.55, 3.35, 0, 0.32, [][2]float64{{0, 0.24}, {0.6, 0.2}, {1, 0.04}}, 10, hexc(0xc8a456), false)
	m.SetMat(MatPlank)
	m.Box(2.0, 3.3, 0, 2.7, 3.5, 0.12, wood, wood.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(hexc(0x4a7a9a), v3(2.04, 3.33, 0.11), v3(2.66, 3.33, 0.11), v3(2.66, 3.47, 0.11), v3(2.04, 3.47, 0.11))
	// 깃대(주인 색)
	m.SetMat(MatCloth)
	m.Flag(0.3, 0.3, 0, 0.75, pc)
	// 가축: 양·염소·말을 섞어 남은 마릿수만큼
	spots := [][3]float64{{2.6, 0.8, 0.3}, {3.2, 1.2, 2.2}, {2.3, 2.8, 4.0}, {3.1, 3.0, 1.0}, {1.2, 2.6, 5.2}, {0.8, 2.0, 0.5}, {3.3, 2.4, 3.3}, {1.9, 0.6, 2.7}, {2.9, 1.9, 5.8}}
	for i := 0; i < n && i < len(spots); i++ {
		s := spots[i]
		sub := NewMesh()
		switch i % 3 {
		case 0, 1:
			livestockMesh(sub, i%3 == 1)
		default:
			ponyMesh(sub)
		}
		a := s[2]
		sub.Transform(func(p V3) V3 { return rotZ(p.Mul(1.4), a).Add(v3(s[0], s[1], 0)) })
		m.Append(sub)
	}
}

// livestockMesh: 양(흰 털) 또는 염소(갈색, 뿔)
func livestockMesh(m *Mesh, goat bool) {
	m.Begin(1)
	m.SetMat(MatFur)
	body := hexc(0xf0ece0)
	if goat {
		body = hexc(0x8a6a4a)
	}
	m.Ellipsoid(v3(-0.13, 0, 0.17), v3(0.12, 0, 0.17), 0.085, 8, body)
	m.SetMat(MatFlat)
	for _, lg := range [][2]float64{{0.08, 0.04}, {0.08, -0.04}, {-0.09, 0.04}, {-0.09, -0.04}} {
		m.Rod(v3(lg[0], lg[1], 0.12), v3(lg[0], lg[1], 0), 0.013, 0.011, 4, hexc(0x2a2420))
	}
	head := ternRGB(goat, hexc(0x5a4632), hexc(0x2a2a2a))
	m.Ellipsoid(v3(0.13, 0, 0.21), v3(0.22, 0, 0.18), 0.038, 7, head)
	if goat {
		for _, sd := range []float64{-1, 1} {
			m.Rod(v3(0.15, sd*0.02, 0.24), v3(0.1, sd*0.04, 0.31), 0.008, 0.003, 3, hexc(0xc8b890))
		}
	} else {
		for _, sd := range []float64{-1, 1} {
			m.Face(head, v3(0.15, sd*0.03, 0.22), v3(0.14, sd*0.08, 0.2), v3(0.16, sd*0.03, 0.19))
		}
	}
}

// ponyMesh: 몽골 말(작고 다부진 초원 말)
func ponyMesh(m *Mesh) {
	m.Begin(1)
	m.SetMat(MatFur)
	coat := hexc(0x9a6a3a)
	m.Ellipsoid(v3(-0.18, 0, 0.3), v3(0.16, 0, 0.3), 0.11, 8, coat)
	m.SetMat(MatFlat)
	for _, lg := range [][2]float64{{0.11, 0.05}, {0.11, -0.05}, {-0.13, 0.05}, {-0.13, -0.05}} {
		m.Rod(v3(lg[0], lg[1], 0.24), v3(lg[0], lg[1], 0), 0.02, 0.016, 4, coat.Scale(0.8))
	}
	m.Rod(v3(0.14, 0, 0.34), v3(0.24, 0, 0.44), 0.05, 0.04, 6, coat)
	m.Ellipsoid(v3(0.22, 0, 0.45), v3(0.34, 0, 0.4), 0.045, 7, coat.Scale(0.95))
	m.Rod(v3(0.13, 0, 0.42), v3(0.23, 0, 0.5), 0.015, 0.01, 3, hexc(0x2a1e14))
	m.Rod(v3(-0.2, 0, 0.32), v3(-0.27, 0, 0.14), 0.02, 0.008, 3, hexc(0x2a1e14))
}

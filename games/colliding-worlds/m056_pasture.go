package main

import "math"

const (
	pastureDataID   = 9310
	pastureAnimal   = 115.0
	pastureBase     = 3
	herderRate      = farmRate * 1.03
	pastureWood     = 110.0
	techDomestic    = 9411
	techPastoralism = 9412
	techTranshum    = 9413
)

var pastureCivs = map[string]bool{"Khitans": true}

func addPasture() {
	farm := GD.Blds[bdefs[BFarm].DataID]
	if farm == nil {
		return
	}
	p := *farm
	p.ID, p.Name, p.Int = pastureDataID, "방목장", "PASTURE"
	p.Cost, p.Time, p.HP = Cost{W: pastureWood}, 22, 560
	p.Desc = "가축 떼를 기르는 울타리와 펠트 천막. 목동 두 명이 함께 일하고, 가축은 썩지 않습니다. 농장 대신 짓습니다."
	GD.Blds[pastureDataID] = &p
	for _, t := range []TechData{
		{ID: techDomestic, Name: "가축화", Int: "DOMESTIC", Cost: Cost{F: 50, W: 100}, Time: 20, Desc: "새로 짓거나 다시 채우는 목장의 가축 +1마리(식량 +115)."},
		{ID: techPastoralism, Name: "유목", Int: "PASTORAL", Cost: Cost{F: 100, W: 150}, Time: 40, Desc: "새로 짓거나 다시 채우는 목장의 가축 +2마리(식량 +230)."},
		{ID: techTranshum, Name: "계절 이동 방목", Int: "TRANSHUM", Cost: Cost{F: 175, W: 325}, Time: 60, Desc: "새로 짓거나 다시 채우는 목장의 가축 +3마리(식량 +345)."},
	} {
		t := t
		GD.Techs[t.ID] = &t
	}
	for key := range pastureCivs {
		c := GD.CivByKey[key]
		if c == nil {
			continue
		}
		delete(c.bldSet, bdefs[BFarm].DataID)
		c.bldSet[pastureDataID] = true
		for _, id := range []int{14, 13, 12} {
			delete(c.techSet, id)
		}
		for _, id := range []int{techDomestic, techPastoralism, techTranshum} {
			c.techSet[id] = true
		}
		c.Bonuses = append([]string{"농장 대신 목장을 짓습니다(4×4칸, 가축 3마리, 목동 2명)."}, c.Bonuses...)
	}
}

var pastureTechDefs = []TechDef{
	{ID: techDomestic, Bld: BMill, Age: 1, Apply: eco(func(p *Player) { p.Eco.PastureAnimals += 1 })},
	{ID: techPastoralism, Bld: BMill, Age: 2, Req: techDomestic, Apply: eco(func(p *Player) { p.Eco.PastureAnimals += 2 })},
	{ID: techTranshum, Bld: BMill, Age: 3, Req: techPastoralism, Apply: eco(func(p *Player) { p.Eco.PastureAnimals += 3 })},
}

func farmKindOf(p *Player) BKind {
	if p != nil && p.Civ != nil && p.Civ.HasBuilding(pastureDataID) {
		return BPasture
	}
	return BFarm
}

func isFarmK(k BKind) bool { return k == BFarm || k == BPasture }

func fieldFood(p *Player, k BKind) float64 {
	if k == BPasture {
		return float64(pastureBase+p.Eco.PastureAnimals) * pastureAnimal
	}
	return 175 + p.Eco.FarmFood
}

func fieldSlots(k BKind) int {
	if k == BPasture {
		return 2
	}
	return 1
}

func (g *Game) fieldWorking(t *Ent, e *Ent) int {
	n := 0
	for _, id := range []int{t.FarmerID, t.Farmer2} {
		if f := g.E(id); f != nil && (e == nil || f.ID != e.ID) && f.Tgt == t.ID && f.Ord != OIdle && !f.Dead {
			n++
		}
	}
	return n
}

func (g *Game) fieldFree(t *Ent, e *Ent) bool { return g.fieldWorking(t, e) < fieldSlots(t.BK) }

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

func pastureAnimals(e *Ent) int {
	if e.FoodLeft <= 0 {
		return 0
	}
	return clampi(int(math.Ceil(e.FoodLeft/pastureAnimal-0.001)), 1, 9)
}

func herderSpot(t *Ent, e *Ent) (float64, float64) {
	if t.BK == BPasture && t.Farmer2 == e.ID {
		return t.X + 2.9, t.Y + 1.2
	}
	if t.BK == BPasture {
		return t.X + 1.2, t.Y + 2.9
	}
	return t.CX(), t.CY()
}

func pastureMesh(m *Mesh, st *ArtStyle, pc RGB, age, n int) {
	m.Begin(0)
	m.parts0NoShadow()
	m.SetMat(MatGround)
	grass := hexc(0x7a8a46)
	m.Face(grass, v3(0.1, 0.1, 0.01), v3(3.9, 0.1, 0.01), v3(3.9, 3.9, 0.01), v3(0.1, 3.9, 0.01))

	m.SetMat(MatMud)
	m.Face(hexc(0x8a7050), v3(2.6, 1.75, 0.012), v3(3.9, 1.75, 0.012), v3(3.9, 2.25, 0.012), v3(2.6, 2.25, 0.012))
	m.Face(hexc(0x8a7050).Scale(0.95), v3(1.7, 1.6, 0.013), v3(2.4, 1.6, 0.013), v3(2.4, 2.4, 0.013), v3(1.7, 2.4, 0.013))

	m.Begin(1)
	m.SetMat(MatPlank)
	wood := st.Wood.Mix(hexc(0x8a6a44), 0.4)
	post := func(x, y float64) { m.Rod(v3(x, y, 0), v3(x, y, 0.32), 0.022, 0.02, 4, wood.Scale(0.85)) }
	rail := func(a, b V3) {
		for _, z := range []float64{0.14, 0.27} {
			m.Rod(a.Add(v3(0, 0, z)), b.Add(v3(0, 0, z)), 0.012, 0.012, 3, wood)
		}
	}
	corners := []V3{v3(0.15, 0.15, 0), v3(3.85, 0.15, 0), v3(3.85, 3.85, 0), v3(0.15, 3.85, 0)}
	for i := 0; i < 4; i++ {
		a, b := corners[i], corners[(i+1)%4]
		steps := 6
		for k := 0; k <= steps; k++ {
			p := lerp3(a, b, float64(k)/float64(steps))
			post(p.X, p.Y)
		}
		if i == 1 {
			rail(a, lerp3(a, b, 0.4))
			rail(lerp3(a, b, 0.6), b)
		} else {
			rail(a, b)
		}
	}

	m.Begin(1)
	m.SetMat(MatCloth)
	felt := hexc(0xe8e0cc)
	cx, cy := 1.25, 1.3
	m.Cylinder(cx, cy, 0, 0.32, 0.5, 14, felt)
	m.Lathe(cx, cy, 0.32, 0.3, [][2]float64{{0, 0.53}, {0.5, 0.36}, {1, 0.1}}, 14, felt.Scale(0.95), false)
	m.SetMat(MatFlat)
	m.Lathe(cx, cy, 0.32, 0.03, [][2]float64{{0, 0.52}, {1, 0.52}}, 14, pc.Mix(hexc(0x8a2a2a), 0.5), false)
	m.Lathe(cx, cy, 0.6, 0.04, [][2]float64{{0, 0.11}, {1, 0.09}}, 10, st.Wood, false)
	m.Face(hexc(0xa83a2a), v3(cx+0.5, cy-0.1, 0), v3(cx+0.5, cy+0.1, 0), v3(cx+0.5, cy+0.1, 0.24), v3(cx+0.5, cy-0.1, 0.24))

	m.SetMat(MatThatch)
	m.Lathe(0.55, 3.35, 0, 0.32, [][2]float64{{0, 0.24}, {0.6, 0.2}, {1, 0.04}}, 10, hexc(0xc8a456), false)
	m.SetMat(MatPlank)
	m.Box(2.0, 3.3, 0, 2.7, 3.5, 0.12, wood, wood.Scale(1.1))
	m.SetMat(MatFlat)
	m.Face(hexc(0x4a7a9a), v3(2.04, 3.33, 0.11), v3(2.66, 3.33, 0.11), v3(2.66, 3.47, 0.11), v3(2.04, 3.47, 0.11))

	m.SetMat(MatCloth)
	m.Flag(0.3, 0.3, 0, 0.75, pc)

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

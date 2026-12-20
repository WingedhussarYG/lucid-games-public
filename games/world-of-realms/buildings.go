package main

import "math"

type BKind int

const (
	BTownCenter BKind = iota
	BHouse
	BLumber
	BMining
	BMill
	BFarm
	BDock
	BBarracks
	BArchery
	BStable
	BBlacksmith
	BMarket
	BMonastery
	BUniversity
	BSiege
	BCastle
	BTower
	BWonder
	BPalisade     // 목책(1칸)
	BPalGate      // 목책문
	BWall         // 석벽(강화 석벽 연구 후 강화 석벽)
	BGate         // 성문
	BBombard      // 화포 망루
	BFishTrap     // 어살(고깃배가 물 위에 짓는 바다 경작지)
	BPasture      // 목장(요나라: 경작지 대신)
	BFeitoria     // 해외 상관(포르투갈)
	BCaravanserai // 대상 숙소(힌두스탄·페르시아)
	BKrepost      // 변경 보루(불가리아)
	BNursery      // 축사: 저장 호환을 위해 새 종류는 끝에만 추가
	NumBKinds
)

type BDef struct {
	Kind     BKind
	DataID   int
	Size     int
	Age      int
	Military bool
	Drop     [4]bool // 식량, 나무, 금, 석재 하차 가능
	Pop      int
	Water    bool
	Req      BKind // 먼저 있어야 하는 건물(-1 없음)
}

var bdefs = [NumBKinds]BDef{
	BNursery:      {BNursery, barnData58, 3, 0, false, [4]bool{}, 0, false, BMill},
	BTownCenter:   {BTownCenter, 109, 4, 2, false, [4]bool{true, true, true, true}, 5, false, -1},
	BHouse:        {BHouse, 70, 2, 0, false, [4]bool{}, 5, false, -1},
	BLumber:       {BLumber, 562, 2, 0, false, [4]bool{false, true, false, false}, 0, false, -1},
	BMining:       {BMining, 584, 2, 0, false, [4]bool{false, false, true, true}, 0, false, -1},
	BMill:         {BMill, 68, 2, 0, false, [4]bool{true, false, false, false}, 0, false, -1},
	BFarm:         {BFarm, 50, 3, 0, false, [4]bool{}, 0, false, BMill},
	BDock:         {BDock, 45, 3, 0, false, [4]bool{true, false, false, false}, 0, true, -1},
	BBarracks:     {BBarracks, 12, 3, 0, true, [4]bool{}, 0, false, -1},
	BArchery:      {BArchery, 87, 3, 1, true, [4]bool{}, 0, false, BBarracks},
	BStable:       {BStable, 101, 3, 1, true, [4]bool{}, 0, false, BBarracks},
	BBlacksmith:   {BBlacksmith, 103, 3, 1, false, [4]bool{}, 0, false, -1},
	BMarket:       {BMarket, 84, 4, 1, false, [4]bool{}, 0, false, BMill},
	BMonastery:    {BMonastery, 104, 3, 2, false, [4]bool{}, 0, false, -1},
	BUniversity:   {BUniversity, 209, 3, 2, false, [4]bool{}, 0, false, -1},
	BSiege:        {BSiege, 49, 4, 2, true, [4]bool{}, 0, false, BBlacksmith},
	BCastle:       {BCastle, 82, 4, 2, true, [4]bool{}, 20, false, -1},
	BTower:        {BTower, 79, 1, 1, true, [4]bool{}, 0, false, -1},
	BWonder:       {BWonder, 276, 8, 3, false, [4]bool{}, 0, false, -1}, // 5칸 모형을 1.5배로 키워 8칸
	BPalisade:     {BPalisade, 72, 1, 0, true, [4]bool{}, 0, false, -1},
	BPalGate:      {BPalGate, 792, 1, 0, true, [4]bool{}, 0, false, -1},
	BWall:         {BWall, 117, 1, 1, true, [4]bool{}, 0, false, -1},
	BGate:         {BGate, 487, 1, 1, true, [4]bool{}, 0, false, -1},
	BBombard:      {BBombard, 236, 1, 3, true, [4]bool{}, 0, false, -1},
	BFishTrap:     {BFishTrap, 199, 3, 0, false, [4]bool{}, 0, true, BDock},
	BPasture:      {BPasture, pastureDataID, 4, 0, false, [4]bool{}, 0, false, BMill},
	BFeitoria:     {BFeitoria, bFeitoria, 4, 3, false, [4]bool{}, 0, false, -1},
	BCaravanserai: {BCaravanserai, bCaravan, 3, 3, false, [4]bool{}, 0, false, BMarket},
	BKrepost:      {BKrepost, bKrepost, 3, 2, true, [4]bool{}, 0, false, -1},
}

// 어살 한 번에 나오는 식량과 수리(재설치) 진행 시작점
const (
	trapFood       = 710.0
	trapRepairFrom = 0.5 // 수리는 건설의 절반만 하면 된다
)

// isFieldK: 바닥에 깔리는 식량 시설(경작지·어살)
func isFieldK(k BKind) bool { return k == BFarm || k == BFishTrap || k == BPasture }

// 주민 건설 메뉴(경제 / 군사)
var ecoBuildMenu = []BKind{BHouse, BMill, BNursery, BLumber, BMining, BFarm, BDock, BTownCenter, BBlacksmith, BMarket, BMonastery, BUniversity, BFeitoria, BCaravanserai, BWonder}
var milBuildMenu = []BKind{BBarracks, BArchery, BStable, BSiege, BCastle, BKrepost, BTower, BPalisade, BPalGate, BWall, BGate, BBombard}

func (k BKind) Data() *BuildingData { return GD.Blds[bdefs[k].DataID] }

func (k BKind) Name() string {
	if n := modBldName(nil, k); n != "" {
		return n
	}
	if k == BTower {
		return "망루"
	}
	if k == BGate {
		return "석조 관문"
	}
	return k.Data().Name
}

func wallOf(st *ArtStyle, age int) RGB {
	if age >= 2 {
		return st.Stone
	}
	return st.Wall
}

// roofOn은 양식에 맞는 지붕을 씌운다. big은 큰 건물 여부(장식 추가).
func roofOn(m *Mesh, st *ArtStyle, x0, y0, x1, y1, z0 float64, big bool) float64 {
	old := m.SetMat(st.RoofM)
	defer m.SetMat(old)
	w, d := x1-x0, y1-y0
	short := math.Min(w, d)
	o := 0.08
	cx, cy := (x0+x1)/2, (y0+y1)/2
	alongX := w >= d
	gold := hexc(0xd8b040)
	if h, ok := ancientRoof(m, st, x0, y0, x1, y1, z0, big); ok {
		return h
	}
	switch {
	case st.Has(FBangla) && st.RoofK != RoofTent:
		// 벵골: 가운데가 볼록하고 처마 끝이 처지는 휜 지붕
		h := short * 0.42
		saddleRoof(m, x0, y0, x1, y1, z0, h, 0.1, 0.32, st.Roof, wallOfZ(st))
		if big && st.Age >= 2 {
			m.Begin(3)
			saddleRoof(m, cx-0.3, cy-0.3, cx+0.3, cy+0.3, z0+h*0.75, 0.3, 0.06, 0.3, st.Roof, st.Stone)
		}
		return h
	case st.Has(FHornRoof) && (st.RoofK == RoofTiered || st.RoofK == RoofGable):
		// 말레이: 양끝이 뿔처럼 솟은 안장 지붕
		h := short * 0.5
		saddleRoof(m, x0, y0, x1, y1, z0, h, 0.12, -0.55, st.Roof, st.Wood)
		return h * 1.4
	}
	switch st.RoofK {
	case RoofGable, RoofOnion:
		h := short * 0.55 * st.Pitch
		if alongX {
			m.GableX(x0, y0, x1, y1, z0, h, o, st.Roof, wallOfZ(st))
			ridgeCap(m, v3(x0-o, cy, z0+h+0.005), v3(x1+o, cy, z0+h+0.005), st.Roof.Scale(0.72))
		} else {
			m.GableY(x0, y0, x1, y1, z0, h, o, st.Roof, wallOfZ(st))
			ridgeCap(m, v3(cx, y0-o, z0+h+0.005), v3(cx, y1+o, z0+h+0.005), st.Roof.Scale(0.72))
		}
		if st.Age >= 1 {
			if st.Has(FPattern) {
				diamondPattern(m, alongX, x0, y0, x1, y1, z0, h, o, st.Roof2)
			}
			if st.Has(FStepGable) {
				c := wallOfZ(st)
				if st.Age >= 2 {
					c = st.Stone
				}
				stepGable(m, c, alongX, x0, y0, x1, y1, z0, h)
			}
			if st.Has(FDormer) && math.Max(w, d) >= 1.1 {
				n := int(math.Max(w, d) / 0.8)
				for i := 0; i < n; i++ {
					t := (float64(i) + 0.5) / float64(n)
					if alongX {
						dormer(m, st, true, x0, y0, x1, y1, z0, h, o, x0+w*t)
					} else {
						dormer(m, st, false, x0, y0, x1, y1, z0, h, o, y0+d*t)
					}
				}
			}
		}
		if st.Age >= 3 {
			// 통치 개혁기: 용마루 양끝 장식
			m.SetMat(MatMetal)
			for _, p := range [][2]float64{{-1, 0}, {1, 0}} {
				var q V3
				if alongX {
					q = v3(cx+p[0]*(w/2+o), cy, z0+h)
				} else {
					q = v3(cx, cy+p[0]*(d/2+o), z0+h)
				}
				m.Rod(q, q.Add(v3(0, 0, 0.14)), 0.014, 0.008, 4, gold)
				m.Sphere(q.X, q.Y, q.Z+0.06, 0.025, 5, gold)
			}
			m.SetMat(st.RoofM)
		}
		if st.Has(FSpire) && big && st.Age >= 1 {
			m.Begin(3)
			spireTower(m, st, cx, cy, z0+h*0.85, 0.14, 0.75+0.15*float64(st.Age))
		}
		if st.RoofK == RoofOnion && big {
			m.Begin(2)
			m.Cylinder(cx, cy, z0+h*0.7, 0.35, 0.16, 10, st.Wall)
			m.Onion(cx, cy, z0+h*0.7+0.35, 0.22, 0.5, 12, st.Roof2)
			m.Rod(v3(cx, cy, z0+h*0.7+0.85), v3(cx, cy, z0+h*0.7+1.0), 0.015, 0.01, 4, gold)
			if st.Age >= 3 {
				for _, dd := range [][2]float64{{-1, -1}, {1, 1}} {
					px, py := cx+dd[0]*w*0.3, cy+dd[1]*d*0.3
					m.Cylinder(px, py, z0+h*0.4, 0.3, 0.1, 8, st.Wall)
					m.Onion(px, py, z0+h*0.4+0.3, 0.13, 0.32, 10, st.Roof2)
				}
			}
		}
		return h
	case RoofNordic:
		h := short * 0.6 * st.Pitch
		if alongX {
			m.GableX(x0, y0, x1, y1, z0, h, o*2, st.Roof, st.Wood)
			ridgeCap(m, v3(x0-o*2, cy, z0+h+0.005), v3(x1+o*2, cy, z0+h+0.005), st.Wood.Scale(0.8))
			m.Rod(v3(x1+0.1, cy, z0+h), v3(x1+0.3, cy-0.1, z0+h+0.25), 0.03, 0.01, 4, st.Trim)
			m.Rod(v3(x0-0.1, cy, z0+h), v3(x0-0.3, cy+0.1, z0+h+0.25), 0.03, 0.01, 4, st.Trim)
		} else {
			m.GableY(x0, y0, x1, y1, z0, h, o*2, st.Roof, st.Wood)
			ridgeCap(m, v3(cx, y0-o*2, z0+h+0.005), v3(cx, y1+o*2, z0+h+0.005), st.Wood.Scale(0.8))
			m.Rod(v3(cx, y1+0.1, z0+h), v3(cx-0.1, y1+0.3, z0+h+0.25), 0.03, 0.01, 4, st.Trim)
			m.Rod(v3(cx, y0-0.1, z0+h), v3(cx+0.1, y0-0.3, z0+h+0.25), 0.03, 0.01, 4, st.Trim)
		}
		if st.Age >= 2 && big {
			// 스타브 교회처럼 겹친 작은 지붕 탑
			m.Begin(3)
			m.Box(cx-0.18, cy-0.18, z0+h*0.6, cx+0.18, cy+0.18, z0+h+0.2, st.Wood, st.Wood)
			m.Pyramid(cx-0.24, cy-0.24, cx+0.24, cy+0.24, z0+h+0.2, 0.5+0.15*float64(st.Age-2), st.Roof)
		}
		if st.Has(FDomes) && big && st.Age >= 2 {
			m.Begin(3)
			m.Cylinder(cx, cy, z0+h*0.6, 0.4, 0.14, 10, st.Wall)
			m.Onion(cx, cy, z0+h*0.6+0.4, 0.2, 0.45, 12, st.Roof2)
		}
		return h
	case RoofTerra:
		h := short * 0.32 * st.Pitch * 1.6
		m.Hip(x0, y0, x1, y1, z0, h, o, 0.45, st.Roof)
		rl := 0.45
		if alongX {
			ridgeCap(m, v3(cx-(w+2*o)*rl/2, cy, z0+h-0.02), v3(cx+(w+2*o)*rl/2, cy, z0+h-0.02), st.Roof.Scale(0.8))
		} else {
			ridgeCap(m, v3(cx, cy-(d+2*o)*rl/2, z0+h-0.02), v3(cx, cy+(d+2*o)*rl/2, z0+h-0.02), st.Roof.Scale(0.8))
		}
		if st.Has(FDomes) && big && st.Age >= 1 {
			m.Begin(3)
			m.SetMat(MatCut)
			dr := short * 0.24
			m.Prism(cx, cy, z0+h*0.5, 0.3, dr*1.05, 12, st.Stone)
			for i := 0; i < 8; i++ {
				a := float64(i) / 8 * 2 * math.Pi
				m.Face(st.Win, v3(cx+math.Cos(a)*dr*1.06, cy+math.Sin(a)*dr*1.06, z0+h*0.5+0.08), v3(cx+math.Cos(a+0.2)*dr*1.06, cy+math.Sin(a+0.2)*dr*1.06, z0+h*0.5+0.08), v3(cx+math.Cos(a+0.2)*dr*1.06, cy+math.Sin(a+0.2)*dr*1.06, z0+h*0.5+0.22), v3(cx+math.Cos(a)*dr*1.06, cy+math.Sin(a)*dr*1.06, z0+h*0.5+0.22))
			}
			m.SetMat(MatMetal)
			m.Dome(cx, cy, z0+h*0.5+0.3, dr*1.1, dr*1.05, 14, st.Roof2)
			m.Rod(v3(cx, cy, z0+h*0.5+0.3+dr*1.05), v3(cx, cy, z0+h*0.5+0.45+dr*1.05), 0.012, 0.008, 4, gold)
		}
		return h
	case RoofConeDome:
		h := short * 0.35
		m.Hip(x0, y0, x1, y1, z0, h, 0.04, 0.3, st.Roof)
		if big {
			m.Begin(2)
			dh := 0.5 + 0.12*float64(st.Age-1)
			m.SetMat(st.StoneM)
			m.Prism(cx, cy, z0+h*0.5, dh, 0.3, 8, st.Stone)
			m.SetMat(MatFlat)
			for i := 0; i < 8; i += 2 {
				a := float64(i)/8*2*math.Pi + math.Pi/8
				p := v3(cx+math.Cos(a)*0.305, cy+math.Sin(a)*0.305, z0+h*0.5+dh*0.35)
				m.Face(st.Win, p.Add(v3(-math.Sin(a)*0.03, math.Cos(a)*0.03, 0)), p.Add(v3(math.Sin(a)*0.03, -math.Cos(a)*0.03, 0)), p.Add(v3(math.Sin(a)*0.03, -math.Cos(a)*0.03, dh*0.4)), p.Add(v3(-math.Sin(a)*0.03, math.Cos(a)*0.03, dh*0.4)))
			}
			m.SetMat(st.RoofM)
			m.Cone(cx, cy, z0+h*0.5+dh, 0.45, 0.34, 8, st.Roof)
		}
		return h
	case RoofFlat, RoofChhatri, RoofStepped, RoofMud:
		rim := 0.06
		c := st.Roof
		if st.RoofK == RoofStepped {
			c = st.Wall
		}
		// 평지붕: 다진 흙·회반죽(벽돌 드러남 무늬 없이)
		m.SetMat(MatMud)
		m.Box(x0, y0, z0, x1, y1, z0+0.03, c, c)
		m.SetMat(wallM(st, st.Age))
		pz := 0.12
		if st.Age >= 2 && st.RoofK != RoofMud {
			pz = 0.16
		}
		m.Box(x0, y0, z0, x1, y0+rim, z0+pz, wallOfZ(st), wallOfZ(st))
		m.Box(x0, y1-rim, z0, x1, y1, z0+pz, wallOfZ(st), wallOfZ(st))
		m.Box(x0, y0, z0, x0+rim, y1, z0+pz, wallOfZ(st), wallOfZ(st))
		m.Box(x1-rim, y0, z0, x1, y1, z0+pz, wallOfZ(st), wallOfZ(st))
		if st.RoofK == RoofStepped {
			// 붉은 띠 장식
			m.Box(x0-0.01, y0-0.01, z0-0.12, x1+0.01, y1+0.01, z0-0.04, st.Trim, st.Trim)
			if st.Age >= 3 {
				m.Box(x0-0.01, y0-0.01, z0-0.2, x1+0.01, y1+0.01, z0-0.16, st.Roof2, st.Roof2)
			}
		}
		if st.RoofK == RoofMud {
			for i := 0; i < 4; i++ {
				t := (float64(i) + 0.5) / 4
				m.Rod(v3(x0+(x1-x0)*t, y1+0.01, z0-0.25), v3(x0+(x1-x0)*t, y1+0.12, z0-0.25), 0.015, 0.015, 4, st.Wood)
				m.Rod(v3(x1+0.01, y0+(y1-y0)*t, z0-0.25), v3(x1+0.12, y0+(y1-y0)*t, z0-0.25), 0.015, 0.015, 4, st.Wood)
			}
		}
		if st.Has(FToron) {
			m.Begin(2)
			toron(m, st, x0, y0, x1, y1, z0)
		}
		if st.Has(FKasbah) {
			kasbahCrenel(m, wallOfZ(st), x0, y0, x1, y1, z0+pz)
		}
		if st.Has(FWindCatcher) && st.Age >= 1 {
			m.Begin(2)
			windCatcher(m, st, x0+0.22, y0+0.22, z0, 0.35+0.08*float64(st.Age))
		}
		if st.RoofK == RoofChhatri && big {
			m.Begin(2)
			chhatri(m, st, x1-0.3, y1-0.3, z0+0.03, 0.22)
			chhatri(m, st, x0+0.3, y0+0.3, z0+0.03, 0.22)
			if st.Age >= 3 {
				chhatri(m, st, x1-0.3, y0+0.3, z0+0.03, 0.18)
				chhatri(m, st, x0+0.3, y1-0.3, z0+0.03, 0.18)
			}
		}
		if st.RoofK == RoofFlat && big {
			m.Begin(2)
			m.SetMat(wallM(st, st.Age))
			m.Cylinder(cx, cy, z0, 0.15, short*0.28, 12, st.Wall)
			m.SetMat(MatTile)
			m.Dome(cx, cy, z0+0.15, short*0.28, short*0.3, 12, st.Roof2)
		}
		return pz
	case RoofCurved:
		h := short * 0.42 * st.Pitch * 1.4
		m.CurvedHip(x0, y0, x1, y1, z0, h, 0.1, st.Roof)
		// 용마루(안쪽 우진각의 용마루)와 끝 장식
		ix0, iy0, ix1, iy1 := x0+0.05, y0+0.05, x1-0.05, y1-0.05
		var r0, r1, out V3
		if ix1-ix0 >= iy1-iy0 {
			l := (ix1 - ix0) * 0.45
			r0, r1, out = v3(cx-l/2, cy, z0+h), v3(cx+l/2, cy, z0+h), v3(1, 0, 0)
		} else {
			l := (iy1 - iy0) * 0.45
			r0, r1, out = v3(cx, cy-l/2, z0+h), v3(cx, cy+l/2, z0+h), v3(0, 1, 0)
		}
		ridgeCap(m, r0, r1, st.Roof.Scale(0.7))
		if st.Upturn > 0 {
			lo := 0.16
			eaveTips(m, x0-lo, y0-lo, x1+lo, y1+lo, z0+h*0.22, st.Upturn, st.Roof.Scale(0.95))
		}
		if st.Has(FIrimoya) {
			sd := math.Min(ix1-ix0, iy1-iy0)
			irimoyaGables(m, r0, r1, sd*0.17, h*0.24, st.Wall, st.Trim)
		}
		if st.Has(FRidgeOrn) || st.Age >= 3 {
			oc := st.Roof.Scale(0.6)
			if st.Has(FRidgeOrn) && st.Roof2 != (RGB{}) {
				oc = st.Roof2.Mix(st.Roof, 0.4)
			}
			ridgeHorn(m, r1, out, oc)
			ridgeHorn(m, r0, out.Mul(-1), oc)
		}
		if big && st.Age >= 2 {
			// 위층 지붕(중층 누각)
			m.Begin(3)
			ins := short * 0.24
			m.SetMat(wallM(st, st.Age))
			m.Box(x0+ins, y0+ins, z0+h*0.6, x1-ins, y1-ins, z0+h*0.6+0.32, st.Wall, st.Wall)
			m.SetMat(st.RoofM)
			m.CurvedHip(x0+ins, y0+ins, x1-ins, y1-ins, z0+h*0.6+0.32, h*0.7, 0.08, st.Roof)
			if isViet(st) {
				vietRoofExtras(m, st, x0, y0, x1, y1, z0, h, big)
			}
			return h*1.3 + 0.32
		}
		if isViet(st) {
			vietRoofExtras(m, st, x0, y0, x1, y1, z0, h, big)
		}
		return h
	case RoofTiered:
		return seaRoof(m, st, x0, y0, x1, y1, z0, big)
	case RoofTent:
		h := short * 0.5 * st.Pitch
		m.Hip(x0, y0, x1, y1, z0, h, 0.05, 0.2, st.Roof)
		m.Rod(v3(cx, cy, z0+h), v3(cx, cy, z0+h+0.25), 0.02, 0.01, 4, st.Wood)
		return h
	case RoofThatch:
		h := short * 0.7 * st.Pitch
		m.Hip(x0, y0, x1, y1, z0, h, 0.14, 0.35, st.Roof)
		return h
	}
	return 0
}

func wallOfZ(st *ArtStyle) RGB { return st.Wall.Scale(0.95) }

func chhatri(m *Mesh, st *ArtStyle, cx, cy, z0, r float64) {
	for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		m.Rod(v3(cx+d[0]*r*0.7, cy+d[1]*r*0.7, z0), v3(cx+d[0]*r*0.7, cy+d[1]*r*0.7, z0+r*1.3), 0.02, 0.02, 4, st.Trim)
	}
	m.Box(cx-r, cy-r, z0+r*1.3, cx+r, cy+r, z0+r*1.45, st.Trim, st.Trim)
	m.Dome(cx, cy, z0+r*1.45, r*0.85, r*0.9, 10, st.Roof)
	m.Rod(v3(cx, cy, z0+r*2.3), v3(cx, cy, z0+r*2.6), 0.012, 0.005, 4, hexc(0xd8b040))
}

// hall은 벽체(상자) + 창문 + 지붕으로 된 기본 건물이다. 지붕 꼭대기 높이를 돌려준다.
// 시대에 따라 모습이 바뀐다: 암흑(낮은 흙벽·초가·작은 창) → 봉건(양식 본래 벽·목조 골조) →
// 성주(석조·모서리 돌·아치 창) → 제국(다듬은 돌·더 높은 벽·코니스·두 줄 창·유리창).
func hall(m *Mesh, st *ArtStyle, age int, x0, y0, x1, y1, h float64, big bool) float64 {
	st = ageStyle(st, age)
	h *= [4]float64{0.82, 1, 1.08, 1.22}[max(0, min(age, 3))]
	wall := wallOf(st, age)
	wm := wallM(st, age)
	podium := st.Has(FPodium) && st.RoofK == RoofCurved && age >= 1
	if podium {
		// 동아시아: 돌 기단 위의 목조·회벽 건물(시대가 올라도 벽은 회벽, 기단이 높아진다)
		wall, wm = st.Wall, MatPlaster
		if st.Has(FBrick) && age >= 2 {
			wall, wm = st.Stone, MatBrick
		}
	}
	m.Begin(1)
	old := m.SetMat(wm)
	defer m.SetMat(old)
	zb := 0.0
	if st.RoofK == RoofTiered {
		// 동남아: 기둥 위 마루(크메르는 연맹기부터 사암 기단)
		h += 0.25
		x0, y0, x1, y1, zb = seaBase(m, st, age, x0, y0, x1, y1, h, wall)
	} else if st.RoofK == RoofCurved {
		zb = 0.12
		if podium {
			zb = []float64{0.12, 0.14, 0.2, 0.26}[min(age, 3)]
			h += zb - 0.12
		}
		m.SetMat(MatCut)
		m.Box(x0-0.07, y0-0.07, 0, x1+0.07, y1+0.07, zb, st.Stone, st.Stone.Scale(1.06))
		if zb > 0.15 {
			// 기단 앞 돌계단
			m.Box(x1+0.07, (y0+y1)/2-0.18, 0, x1+0.16, (y0+y1)/2+0.18, zb*0.5, st.Stone.Scale(0.95), st.Stone)
		}
		m.SetMat(wm)
		m.Box(x0, y0, zb, x1, y1, h, wall, wall)
		m.SetMat(MatPlank)
		for _, p := range [][2]float64{{x1, y1}, {x0, y1}, {x1, y0}} {
			m.Rod(v3(p[0], p[1], zb), v3(p[0], p[1], h), 0.035, 0.035, 6, st.Trim)
		}
	} else {
		m.Box(x0, y0, 0, x1, y1, h, wall, wall)
	}
	stoneWall := age >= 2 && (wm == MatStone || wm == MatCut || wm == MatBrick || wm == MatMarble)
	timber := st.Has(FHalfTimber) || st.Key == "west" || st.Key == "central"
	switch {
	case age == 0 && st.RoofK != RoofCurved:
		// 거친 통나무 모서리 기둥
		m.SetMat(MatBark)
		for _, p := range [][2]float64{{x1, y1}, {x0, y1}, {x1, y0}} {
			m.Rod(v3(p[0], p[1], zb), v3(p[0], p[1], h+0.02), 0.032, 0.028, 5, st.Wood.Scale(0.9))
		}
	case age == 1 && timber && wm != MatLog:
		halfTimber(m, st, x0, y0, x1, y1, zb, h)
	case stoneWall && st.Has(FHalfTimber) && h > 0.65:
		// 돌로 쌓은 1층 위에 목조 골조 2층
		zm := zb + (h-zb)*0.5
		m.SetMat(MatPlaster)
		wface{'y', y1}.quad(m, st.base.Wall, x0, zm, x1, h, 0.004)
		wface{'x', x1}.quad(m, st.base.Wall, y0, zm, y1, h, 0.004)
		halfTimber(m, st, x0, y0, x1, y1, zm, h)
		quoins(m, wall.Mix(hexc(0xfff8ec), 0.2), x0, y0, x1, y1, zb, zm)
	case stoneWall && st.Has(FStriped):
		stripes(m, st.Accent.Mix(wall, 0.35), x0, y0, x1, y1, zb, h)
	case stoneWall:
		quoins(m, wall.Mix(hexc(0xfff8ec), 0.2), x0, y0, x1, y1, zb, h)
	}
	if st.Has(FShinkabe) && age >= 1 {
		shinkabe(m, st, x0, y0, x1, y1, zb, h)
	}
	if st.Has(FMonkeyHead) && age >= 1 && h-zb > 0.45 {
		monkeyHeads(m, st, x0, y0, x1, y1, zb, h)
	}
	if st.Key == "nordic" && age < 2 {
		m.SetMat(MatLog)
		for z := zb + 0.08; z < h; z += 0.12 {
			m.Face(st.Trim, v3(x0, y1+0.01, z), v3(x1, y1+0.01, z), v3(x1, y1+0.01, z+0.015), v3(x0, y1+0.01, z+0.015))
			m.Face(st.Trim, v3(x1+0.01, y0, z), v3(x1+0.01, y1, z), v3(x1+0.01, y1, z+0.015), v3(x1+0.01, y0, z+0.015))
		}
	}
	// 처마 밑 띠
	if age >= 1 {
		switch {
		case st.Has(FDancheong):
			band(m, st.Trim, x0, y0, x1, y1, h-0.1, h-0.055, 0)
			band(m, st.Accent, x0, y0, x1, y1, h-0.055, h-0.02, 0)
		case st.Has(FTileBand):
			band(m, st.Accent, x0, y0, x1, y1, h-0.1, h-0.04, 0)
		}
	}
	if age >= 3 && st.RoofK != RoofCurved && st.RoofK != RoofTiered && st.RoofK != RoofTent {
		// 통치 개혁기: 코니스와 층 띠
		m.SetMat(MatCut)
		cc := wall.Mix(hexc(0xfff8ec), 0.25)
		band(m, cc, x0, y0, x1, y1, h-0.045, h, 0.03)
		zm := zb + (h-zb)*0.5
		band(m, cc, x0, y0, x1, y1, zm-0.02, zm+0.015, 0.012)
	}
	// 창과 문
	arch := (st.RoofK == RoofFlat || st.RoofK == RoofTerra || st.RoofK == RoofChhatri || st.RoofK == RoofConeDome || age >= 2) && !st.Has(FLintel)
	ym, xm := (y0+y1)/2, (x0+x1)/2
	fy, fx := wface{'y', y1}, wface{'x', x1}
	hh := h - zb
	if age == 0 {
		opening(m, st, fy, xm, zb+hh*0.45, zb+hh*0.68, 0.08, false, false)
		opening(m, st, fx, ym, zb, zb+hh*0.66, 0.18, false, true)
	} else {
		rows := [][2]float64{{0.45, 0.78}}
		if age >= 3 && hh > 0.75 {
			rows = [][2]float64{{0.2, 0.42}, {0.6, 0.82}}
		}
		useArcade := st.Has(FArcade) && big
		useIwan := st.Has(FIwan) && big
		for ri, r := range rows {
			if useArcade && ri == 0 && len(rows) > 1 {
				continue
			}
			n := int(math.Max(1, math.Round((x1-x0)/0.6)))
			for i := 0; i < n; i++ {
				x := x0 + (x1-x0)*(float64(i)+0.5)/float64(n)
				opening(m, st, fy, x, zb+hh*r[0], zb+hh*r[1], 0.12, arch, false)
			}
			n = int(math.Max(1, math.Round((y1-y0)/0.6)))
			for i := 0; i < n; i++ {
				y := y0 + (y1-y0)*(float64(i)+0.5)/float64(n)
				if i == n/2 && ri == 0 {
					if useIwan || useArcade {
						continue
					}
					opening(m, st, fx, y, zb, zb+hh*0.62, 0.2, arch, true)
				} else if !(useIwan && math.Abs(y-ym) < 0.45) {
					opening(m, st, fx, y, zb+hh*r[0], zb+hh*r[1], 0.12, arch, false)
				}
			}
		}
		if useArcade {
			arcade(m, st, x0, y0, x1, y1, zb, hh*0.45)
		}
		if useIwan {
			iwan(m, st, x1, ym, 0.4, h+0.3)
		}
		if st.Has(FPortico) && big {
			portico(m, st, x1, ym-math.Min(0.6, (y1-y0)*0.35), ym+math.Min(0.6, (y1-y0)*0.35), h*0.85)
		}
	}
	m.SetMat(wallM(st, age))
	m.Begin(2)
	rh := roofOn(m, st, x0, y0, x1, y1, h, big)
	// 굴뚝
	if age >= 1 && (st.RoofK == RoofGable || st.RoofK == RoofOnion || st.RoofK == RoofNordic) && !st.Has(FBangla) {
		m.Begin(3)
		chimney(m, st, x1-0.22, y0+(y1-y0)*0.28, h, h+rh*0.8+0.1)
		if st.Has(FChimney) && x1-x0 > 1.2 {
			chimney(m, st, x0+0.25, y0+(y1-y0)*0.72, h, h+rh*0.8+0.1)
		}
	}
	return h + rh
}

func yurt(m *Mesh, st *ArtStyle, cx, cy, r, h float64) {
	m.Begin(1)
	defer m.SetMat(m.SetMat(MatCloth))
	m.Cylinder(cx, cy, 0, h, r, 14, st.Wall)
	m.Face(st.Roof2, v3(cx+r*0.3, cy+r*0.96, h*0.55), v3(cx-r*0.3, cy+r*0.96, h*0.55), v3(cx-r*0.3, cy+r*0.96, h*0.7), v3(cx+r*0.3, cy+r*0.96, h*0.7))
	m.WinX(cx+r, cy, 0, h*0.75, r*0.4, st.Trim, false)
	m.Begin(2)
	m.Lathe(cx, cy, h, r*0.55, [][2]float64{{0, r * 1.03}, {0.7, r * 0.35}, {1, r * 0.12}}, 14, st.Roof, true)
	m.Lathe(cx, cy, h-0.02, 0.06, [][2]float64{{0, r * 1.04}, {1, r * 1.04}}, 14, st.Roof2, false)
	tentDeco60(m, cx, cy, r, h, h+r*0.55)
}

func roundHut(m *Mesh, st *ArtStyle, cx, cy, r, h float64) {
	m.Begin(1)
	om := m.SetMat(MatMud)
	defer m.SetMat(om)
	m.Cylinder(cx, cy, 0, h, r, 12, st.Wall)
	m.WinX(cx+r, cy, 0, h*0.7, r*0.4, st.Win, true)
	m.Begin(2)
	m.SetMat(MatThatch)
	m.Cone(cx, cy, h-0.05, r*1.5, r*1.3, 12, st.Roof)
}

// 장식 소품
func logPile(m *Mesh, st *ArtStyle, x, y float64) {
	m.Begin(1)
	defer m.SetMat(m.SetMat(MatBark))
	for i := 0; i < 3; i++ {
		for j := 0; j < 3-i; j++ {
			yy := y + float64(j)*0.13 + float64(i)*0.065
			z := 0.06 + float64(i)*0.11
			m.Rod(v3(x, yy, z), v3(x+0.6, yy, z), 0.06, 0.06, 6, st.Wood.Mix(hexc(0x9a7a50), 0.3))
		}
	}
}

func orePile(m *Mesh, x, y float64, c RGB) {
	m.Begin(1)
	defer m.SetMat(m.SetMat(MatRock))
	m.Sphere(x, y, 0.05, 0.14, 6, c)
	m.Sphere(x+0.15, y+0.08, 0.04, 0.1, 6, c.Scale(0.9))
	m.Sphere(x+0.05, y+0.16, 0.03, 0.09, 6, c.Scale(1.1))
}

func fence(m *Mesh, st *ArtStyle, x0, y0, x1, y1 float64) {
	m.Begin(0)
	defer m.SetMat(m.SetMat(MatBark))
	post := func(x, y float64) { m.Rod(v3(x, y, 0), v3(x, y, 0.22), 0.02, 0.02, 4, st.Wood) }
	for x := x0; x <= x1+1e-6; x += 0.35 {
		post(x, y1)
		post(x, y0)
	}
	for y := y0; y <= y1+1e-6; y += 0.35 {
		post(x1, y)
		post(x0, y)
	}
	m.Box(x0, y1-0.01, 0.15, x1, y1+0.01, 0.18, st.Wood, st.Wood)
	m.Box(x1-0.01, y0, 0.15, x1+0.01, y1, 0.18, st.Wood, st.Wood)
	m.Box(x0, y0-0.01, 0.15, x1, y0+0.01, 0.18, st.Wood, st.Wood)
	m.Box(x0-0.01, y0, 0.15, x0+0.01, y1, 0.18, st.Wood, st.Wood)
}

// 시대별: 봉건(1) 나무 망루 → 성주(2) 석조 경비탑 → 제국(3) 더 높고 돌출 총안(마시쿨리)이 있는 탑.
func towerMesh(m *Mesh, st *ArtStyle, age int, cx, cy, r, h float64, round bool) float64 {
	st = ageStyle(st, age)
	wall := wallOf(st, age)
	m.SetMat(wallM(st, age))
	wooden := age < 2 && st.RoofK != RoofStepped && st.RoofK != RoofMud
	if wooden {
		m.SetMat(MatPlank)
		wall = st.Wood
	}
	defer m.SetMat(MatFlat)
	if age >= 3 {
		h *= 1.15
	}
	m.Begin(1)
	if round {
		m.Cylinder(cx, cy, 0, h, r, 12, wall)
		m.WinX(cx+r*0.98, cy, h*0.6, h*0.75, 0.06, st.Win, true)
		m.WinY(cy+r*0.98, cx, h*0.35, h*0.5, 0.06, st.Win, true)
	} else {
		m.Box(cx-r, cy-r, 0, cx+r, cy+r, h, wall, wall)
		m.WinX(cx+r, cy, h*0.6, h*0.75, 0.07, st.Win, true)
		m.WinY(cy+r, cx, h*0.35, h*0.5, 0.07, st.Win, true)
	}
	if wooden {
		// 나무 망루: 버팀 다리와 가새
		m.SetMat(MatBark)
		for _, d := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			m.Rod(v3(cx+d[0]*r*1.25, cy+d[1]*r*1.25, 0), v3(cx+d[0]*r, cy+d[1]*r, h*0.55), 0.025, 0.02, 4, st.Wood.Scale(0.85))
		}
		m.Rod(v3(cx+r*1.2, cy+r, 0.1), v3(cx+r, cy-r, h*0.45), 0.015, 0.015, 4, st.Wood.Scale(0.8))
	} else if age >= 2 {
		// 돌출 총안대(마시쿨리)와 화살 구멍
		m.SetMat(wallM(st, age))
		mr := r * 1.14
		mz := h - 0.12
		if age < 3 {
			mz = h - 0.06
		}
		if round {
			m.Frustum(cx, cy, mz-0.05, 0.05, r, mr, 12, wall.Scale(0.95))
			m.Cylinder(cx, cy, mz, h-mz, mr, 12, wall)
		} else {
			m.Box(cx-mr, cy-mr, mz, cx+mr, cy+mr, h, wall, wall)
		}
		m.SetMat(MatFlat)
		for _, z := range []float64{h * 0.25, h * 0.5} {
			m.Face(hexc(0x1e1814), v3(cx+r*1.0+0.012, cy-0.012, z), v3(cx+r*1.0+0.012, cy+0.012, z), v3(cx+r*1.0+0.012, cy+0.012, z+0.12), v3(cx+r*1.0+0.012, cy-0.012, z+0.12))
		}
		if round {
			m.Cylinder(cx, cy, h, 0.0001, r*1.14, 12, wall)
		}
		r *= 1.14
	}
	m.Begin(2)
	if !wooden {
		// 나라별 탑 지붕
		if hh, ok := capOn(m, st, cx, cy, r, h, round, wall); ok {
			return h + hh
		}
	}
	m.SetMat(st.RoofM)
	switch st.RoofK {
	case RoofGable, RoofNordic, RoofOnion, RoofThatch:
		if st.RoofK == RoofOnion {
			m.Cylinder(cx, cy, h, 0.08, r*1.15, 10, st.Wood)
			m.Onion(cx, cy, h+0.08, r*1.1, r*2.6, 12, st.Roof2)
			return h + r*2.7
		}
		if round {
			m.Cylinder(cx, cy, h, 0.06, r*1.12, 12, wall.Scale(0.95))
			m.Cone(cx, cy, h+0.06, r*2.8, r*1.18, 12, st.Roof)
		} else {
			m.Box(cx-r*1.1, cy-r*1.1, h, cx+r*1.1, cy+r*1.1, h+0.06, wall, wall)
			m.Pyramid(cx-r*1.15, cy-r*1.15, cx+r*1.15, cy+r*1.15, h+0.06, r*2.8, st.Roof)
		}
		return h + r*2.8
	case RoofTerra, RoofConeDome:
		m.Box(cx-r*1.1, cy-r*1.1, h, cx+r*1.1, cy+r*1.1, h+0.05, wall, wall)
		if st.RoofK == RoofConeDome {
			m.Cone(cx, cy, h+0.05, r*1.6, r*1.05, 8, st.Roof)
		} else {
			m.Pyramid(cx-r*1.2, cy-r*1.2, cx+r*1.2, cy+r*1.2, h+0.05, r*0.9, st.Roof)
		}
		return h + r*1.6
	case RoofCurved:
		m.CurvedHip(cx-r, cy-r, cx+r, cy+r, h, r*1.6, 0.06, st.Roof)
		return h + r*1.6
	case RoofTiered:
		m.Hip(cx-r, cy-r, cx+r, cy+r, h, r*1.2, 0.08, 0.2, st.Roof)
		m.Hip(cx-r*0.6, cy-r*0.6, cx+r*0.6, cy+r*0.6, h+r*0.9, r*1.4, 0.05, 0.1, st.Roof)
		return h + r*2.4
	case RoofTent:
		m.Cone(cx, cy, h, r*1.6, r*1.3, 12, st.Roof)
		return h + r*1.6
	default:
		m.Crenel(cx-r, cy-r, cx+r, cy+r, h, 0.06, wall)
		if st.RoofK == RoofFlat || st.RoofK == RoofChhatri {
			m.Dome(cx, cy, h, r*0.7, r*0.7, 10, st.Roof2)
		}
		return h + 0.1
	}
}

// buildingMesh는 건물 종류와 양식으로 3D 모형을 만든다. 원점은 건물 차지 영역의 위쪽 모서리다.
func buildingMesh(k BKind, civ *CivData, pc RGB, age int) *Mesh {
	return buildingMeshV(k, civ, pc, age, defaultVariant(k))
}

// 성벽·성문 모양 변형값
//
//	성벽: 이어진 방향 비트(dirs8 순서) | 256(강화 석벽)
//	성문: 1(y 방향) | 2(열림) | 4(강화 석벽)
const (
	vFort     = 256
	vGateY    = 1
	vGateOpen = 2
	vGateFort = 4
)

func defaultVariant(k BKind) int {
	if isWallK(k) {
		return 1 | 4 // x 방향으로 곧게(아이콘·미리 보기)
	}
	if k == BPasture {
		return pastureBase
	}
	return 0
}

func buildingMeshV(k BKind, civ *CivData, pc RGB, age int, v int) *Mesh {
	// 6.0.0: 어느 경로로 그린 건물이든 시대별 모양 층(age60.go)을 한 번 거친다
	prev := bldAge60
	bldAge60 = age
	m := buildingMeshV59(k, civ, pc, age, v)
	bldAge60 = prev
	ageShape60(m, k, civ, ageStyle(styleOf(civ), age), age, pc, float64(bdefs[k].Size))
	delete(aged60, m)
	return m
}

func buildingMeshV59(k BKind, civ *CivData, pc RGB, age int, v int) *Mesh {
	if k == BNursery {
		m := nurseryMesh58(civ, age, pc)
		nurseryPens(m, civ, ageStyle(styleOf(civ), age))
		return m
	}
	st := ageStyle(styleOf(civ), age)
	switch k {
	case BPalisade, BWall:
		return localFinish(wallMesh(k, st, pc, v&255, v&vFort != 0), k, st, civ, v)
	case BPalGate, BGate:
		axis := 0
		if v&vGateY != 0 {
			axis = 1
		}
		return localFinish(gateMesh(k, st, pc, axis, v&vGateOpen != 0, v&vGateFort != 0), k, st, civ, v)
	case BFishTrap:
		return localFinish(fishTrapMesh(st, pc, v == 1), k, st, civ, v)
	case BBombard:
		m := bombardMesh(st, pc)
		decorateBuilding(m, k, st, pc, age, 1)
		return m
	}
	m := NewMesh()
	m.Edges = true
	m.SetMat(wallM(st, age))
	s := float64(bdefs[k].Size)
	if k == BCastle && revision57Fortress(m, civ, st, pc) {
		finishCourt(m, k, civ, st, pc, age)
		decorateSample(m, k, st, age, s)
		return m
	}
	// Only these three variants used to be hidden by a generic sample.
	// A donjon, harbour or other special building keeps its own routing.
	switch civVariant(civ, k) {
	case bFolwark, bFortChurch, bSettlement:
		uniqueBldMesh(m, k, civ, st, age, pc)
		sampleAge(m, k, age, pc, s)
		ageShape60(m, k, civ, st, age, pc, s)
		decorateSample(m, k, st, age, s)
		return m
	}
	if heritageBuilding(m, k, civ, st, pc, age, v) || archV2 && planBuilding(m, k, civ, st, pc, age) {
		s := float64(bldSize(civ, k))
		sampleAge(m, k, age, pc, s)
		ageShape60(m, k, civ, st, age, pc, s)
		decorateSample(m, k, st, age, s)
		return m
	}
	if siamBuilding52(m, k, civ, st, pc, age) {
		finishCourt(m, k, civ, st, pc, age)
		sampleAge(m, k, age, pc, s)
		decorateSample(m, k, st, age, s)
		return m
	}
	if archV2 && (eaSampleMesh(m, k, civ, st, age, pc) || ancSampleMesh(m, k, civ, st, age, pc) || kitMesh(m, k, civ, st, pc)) {
		finishCourt(m, k, civ, st, pc, age)
		sampleAge(m, k, age, pc, s)
		ageShape60(m, k, civ, st, age, pc, s) // 6.0.0 시대별 크기·딸린 집·소품·꼭대기 장식
		decorateSample(m, k, st, age, s)      // 견본(archsample.go): 흙 토대만
		return m
	}
	if uniqueBldMesh(m, k, civ, st, age, pc) {
		return m // 문명 고유 건물(unique_mesh.go)
	}
	switch k {
	case BHouse:
		if houseByCiv(m, st, civ, age) {
			break
		}
		switch {
		case civ.Key == "tupinamba":
			// 말로카: 땅까지 덮은 둥근 등 초가 긴집
			longHouse(m, st, 0.25, 0.45, 1.75, 1.55, 0.1, 0.75, true)
		case civ.Key == "arauco":
			// 루카: 낮은 벽 위 가파른 초가 긴집
			longHouse(m, st, 0.25, 0.4, 1.75, 1.6, 0.22, 0.75, false)
		case civ.Key == "zipa":
			roundHouse(m, st, 1, 1, 0.6, 0.5, MatMud, st.Wall)
		case civ.Key == "abyssinia":
			// 투쿨: 원형 벽(연맹기부터 돌) + 원뿔 초가
			wmat, wc, r, hh := MatMud, st.base.Wall, 0.58, 0.45
			if age >= 2 {
				wmat, wc, r, hh = MatStone, st.Stone.Mix(hexc(0xd8ccb0), 0.3), 0.62, 0.52
			}
			if age >= 3 {
				r, hh = 0.66, 0.6
			}
			roundHouse(m, st, 1, 1, r, hh, wmat, wc)
		case st.Has(FRoundHouse) && age == 0:
			// 켈트 원형집
			roundHouse(m, st, 1, 1, 0.62, 0.42, MatStone, st.base.Stone.Mix(hexc(0x9a8a70), 0.3))
		}
		if civ.Key == "tupinamba" || civ.Key == "arauco" || civ.Key == "zipa" || civ.Key == "abyssinia" || st.Has(FRoundHouse) && age == 0 {
			break
		}
		switch st.RoofK {
		case RoofTent:
			yurt(m, st, 1, 1, 0.7, 0.5)
		case RoofThatch:
			if civ.Key == "tawantin" {
				hall(m, st, age, 0.35, 0.35, 1.65, 1.65, 0.6, false)
			} else {
				roundHut(m, st, 1, 1, 0.65, 0.45)
			}
		case RoofMud:
			if age < 2 {
				roundHut(m, st, 1, 1, 0.62, 0.5)
			} else {
				hall(m, st, age, 0.3, 0.3, 1.7, 1.7, 0.7, false)
			}
		default:
			hall(m, st, age, 0.3, 0.3, 1.7, 1.7, 0.7, false)
		}
	case BLumber:
		m.Begin(1)
		for _, p := range [][2]float64{{0.3, 0.3}, {1.3, 0.3}, {1.3, 1.2}, {0.3, 1.2}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.65), 0.04, 0.04, 6, st.Wood)
		}
		m.Box(0.3, 0.3, 0, 0.42, 1.2, 0.6, st.Wood, st.Wood)
		m.Begin(2)
		roofOn(m, st, 0.25, 0.25, 1.35, 1.25, 0.65, false)
		logPile(m, st, 0.5, 1.35)
		m.Begin(1)
		m.Rod(v3(1.55, 0.6, 0), v3(1.55, 0.6, 0.15), 0.12, 0.12, 8, st.Wood.Mix(hexc(0xb08a5a), 0.4))
		m.Rod(v3(1.55, 0.6, 0.15), v3(1.7, 0.5, 0.4), 0.015, 0.015, 4, st.Wood)
	case BMining:
		m.Begin(1)
		for _, p := range [][2]float64{{0.3, 0.3}, {1.4, 0.3}, {1.4, 1.1}, {0.3, 1.1}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 0.6), 0.04, 0.04, 6, st.Wood)
		}
		m.Box(0.3, 0.3, 0, 1.4, 0.42, 0.55, st.Wood, st.Wood)
		m.Begin(2)
		roofOn(m, st, 0.25, 0.25, 1.45, 1.15, 0.6, false)
		orePile(m, 0.5, 1.4, hexc(0xd8b040))
		orePile(m, 1.2, 1.45, hexc(0x9a9a9a))
		m.Begin(1)
		m.Box(1.45, 0.6, 0.1, 1.8, 0.95, 0.3, st.Wood, st.Wood)
		m.Rod(v3(1.45, 0.62, 0.08), v3(1.45, 0.92, 0.08), 0.08, 0.08, 8, st.Wood.Scale(0.7))
	case BMill:
		switch st.RoofK {
		case RoofGable, RoofNordic, RoofOnion, RoofTerra, RoofConeDome:
			m.Begin(1)
			m.Frustum(1, 1, 0, 1.1, 0.55, 0.42, 12, wallOf(st, age))
			m.WinX(1.55, 1, 0, 0.45, 0.18, st.Win, true)
			m.Begin(2)
			m.Cone(1, 1, 1.1, 0.45, 0.48, 12, st.Roof)
			m.Begin(3)
			hub := v3(1.45, 1.45, 1.05)
			for i := 0; i < 4; i++ {
				a := float64(i)*math.Pi/2 + 0.3
				dir := v3(math.Cos(a)*0.7, -math.Cos(a)*0.7, math.Sin(a)).Norm()
				side := v3(0.707, 0.707, 0).Cross(dir).Norm()
				tip := hub.Add(dir.Mul(0.95))
				m.Rod(hub, tip, 0.015, 0.015, 4, st.Wood)
				p1 := hub.Add(dir.Mul(0.25)).Add(side.Mul(0.12))
				p2 := tip.Add(side.Mul(0.12))
				m.Face(hexc(0xe8e0cc), hub.Add(dir.Mul(0.25)), tip, p2, p1)
			}
		default:
			hall(m, st, age, 0.3, 0.3, 1.5, 1.5, 0.6, false)
			m.Begin(1)
			m.Cylinder(1.72, 0.9, 0, 0.12, 0.2, 10, hexc(0x9a948a))
			m.Rod(v3(1.72, 0.9, 0.12), v3(1.72, 0.9, 0.3), 0.02, 0.02, 4, st.Wood)
			for _, p := range [][2]float64{{0.6, 1.75}, {0.9, 1.78}} {
				m.Lathe(p[0], p[1], 0, 0.3, [][2]float64{{0, 0.09}, {0.5, 0.12}, {1, 0.08}}, 8, hexc(0xc8a870), true)
			}
		}
	case BPasture:
		pastureMesh(m, st, pc, age, v)
	case BFarm:
		fieldRows(m, st, age)
	case BDock:
		dockMesh(m, st, civ, age, pc)
	case BBarracks:
		top := hall(m, st, age, 0.25, 0.25, 2.0, 1.65, 0.85, true)
		_ = top
		fence(m, st, 2.15, 0.3, 2.85, 2.8)
		m.Begin(1)
		m.Rod(v3(1.0, 2.3, 0), v3(1.0, 2.3, 0.5), 0.03, 0.03, 5, st.Wood)
		m.Rod(v3(0.85, 2.3, 0.4), v3(1.15, 2.3, 0.4), 0.025, 0.025, 4, st.Wood)
		m.Sphere(1.0, 2.3, 0.56, 0.07, 6, hexc(0xc8b080))
		for i := 0; i < 4; i++ {
			x := 0.4 + float64(i)*0.12
			m.Rod(v3(x, 2.0, 0), v3(x+0.02, 2.05, 0.75), 0.012, 0.008, 4, st.Wood)
		}
		m.Flag(0.3, 1.7, 0, 1.6, pc)
	case BArchery:
		hall(m, st, age, 0.25, 0.25, 1.9, 1.5, 0.8, true)
		m.Begin(1)
		for i, y := range []float64{0.7, 1.6, 2.5} {
			_ = i
			m.Rod(v3(2.55, y, 0), v3(2.55, y, 0.35), 0.03, 0.03, 4, st.Wood)
			m.LatheAxis(v3(2.5, y, 0.4), v3(1, 0.3, 0), 0.05, [][2]float64{{0, 0.2}, {1, 0.2}}, 12, hexc(0xe0d0a0), true)
			m.LatheAxis(v3(2.555, y+0.0165, 0.4), v3(1, 0.3, 0), 0.01, [][2]float64{{0, 0.1}, {1, 0.1}}, 12, hexc(0xb83a2a), true)
		}
		m.Flag(0.3, 1.6, 0, 1.5, pc)
	case BStable:
		hall(m, st, age, 0.25, 0.25, 2.75, 1.35, 0.7, false)
		fence(m, st, 0.4, 1.6, 2.7, 2.8)
		m.Begin(1)
		m.Box(0.6, 1.9, 0, 0.95, 2.2, 0.25, hexc(0xd8b860), hexc(0xe8c870))
		m.Box(1.1, 2.0, 0, 1.45, 2.3, 0.25, hexc(0xd8b860), hexc(0xe8c870))
		m.Flag(0.3, 1.4, 0, 1.4, pc)
	case BBlacksmith:
		hall(m, st, age, 0.3, 0.3, 2.3, 1.9, 0.8, false)
		m.Begin(3)
		m.Box(1.8, 0.45, 0.6, 2.05, 0.7, 1.7, st.Stone, st.Stone)
		m.Glow(hexc(0xff8a2a), v3(2.06, 0.5, 0.15), v3(2.06, 0.65, 0.15), v3(2.06, 0.65, 0.4), v3(2.06, 0.5, 0.4))
		m.Begin(1)
		m.Box(2.45, 1.1, 0, 2.7, 1.25, 0.18, hexc(0x4a4a4a), hexc(0x5a5a5a))
		m.Box(2.4, 1.05, 0.18, 2.75, 1.3, 0.26, hexc(0x3a3a3a), hexc(0x6a6a6a))
	case BMarket:
		hall(m, st, age, 1.2, 1.2, 2.8, 2.8, 0.9, true)
		for _, p := range [][2]float64{{0.35, 0.35}, {3.05, 0.35}, {0.35, 3.05}, {3.05, 3.05}, {1.7, 3.35}, {3.35, 1.7}} {
			m.Begin(1)
			for _, d := range [][2]float64{{0, 0}, {0.55, 0}, {0, 0.45}, {0.55, 0.45}} {
				m.Rod(v3(p[0]+d[0], p[1]+d[1], 0), v3(p[0]+d[0], p[1]+d[1], 0.45), 0.02, 0.02, 4, st.Wood)
			}
			m.Box(p[0], p[1], 0, p[0]+0.55, p[1]+0.45, 0.2, st.Wood, st.Wood.Scale(1.1))
			m.Begin(2)
			awn, awn2 := pc.Mix(hexc(0xffffff), 0.25), pc
			if archV2 {
				// 견본: 노점 천을 문명 강조색으로(모든 문명이 같은 플레이어 색 차양이던 것을 가른다)
				awn, awn2 = st.Accent.Mix(hexc(0xf0ece0), 0.4), st.Accent.Scale(0.8)
			}
			m.GableX(p[0], p[1], p[0]+0.55, p[1]+0.45, 0.45, 0.15, 0.04, awn, awn2)
		}
	case BMonastery:
		monasteryMesh(m, st, civ, age)
	case BUniversity:
		top := hall(m, st, age, 0.3, 0.3, 2.6, 1.9, 1.0, false)
		m.Begin(3)
		switch st.RoofK {
		case RoofFlat, RoofChhatri, RoofMud, RoofTerra, RoofConeDome:
			m.Cylinder(1.45, 1.1, 1.0, 0.3, 0.45, 14, wallOf(st, 2))
			m.Dome(1.45, 1.1, 1.3, 0.45, 0.5, 14, st.Roof2)
		default:
			m.Box(2.0, 1.95, 0, 2.5, 2.45, top+0.3, wallOf(st, 2), wallOf(st, 2))
			roofOn(m, st, 2.0, 1.95, 2.5, 2.45, top+0.3, false)
		}
		m.Begin(1)
		m.Box(2.75, 2.3, 0, 2.85, 2.4, 0.3, st.Stone, st.Stone)
	case BSiege:
		m.Begin(1)
		for _, p := range [][2]float64{{0.3, 0.3}, {3.0, 0.3}, {3.0, 2.4}, {0.3, 2.4}, {1.65, 2.4}, {1.65, 0.3}} {
			m.Rod(v3(p[0], p[1], 0), v3(p[0], p[1], 1.0), 0.06, 0.06, 6, st.Wood)
		}
		m.Box(0.3, 0.3, 0, 3.0, 0.45, 1.0, st.Wood, st.Wood)
		m.Box(0.3, 0.3, 0, 0.45, 2.4, 1.0, st.Wood, st.Wood)
		m.Begin(2)
		roofOn(m, st, 0.2, 0.2, 3.1, 2.5, 1.0, false)
		m.Begin(1)
		m.Rod(v3(3.4, 3.2, 0), v3(3.4, 3.2, 1.6), 0.05, 0.04, 5, st.Wood)
		m.Rod(v3(3.4, 3.2, 1.55), v3(2.6, 3.4, 1.3), 0.04, 0.03, 5, st.Wood)
		m.Rod(v3(1.0, 3.1, 0.12), v3(2.2, 3.4, 0.12), 0.1, 0.1, 8, st.Wood.Scale(0.85))
		m.Flag(0.4, 2.5, 0, 1.9, pc)
	case BCastle:
		castleMesh(m, st, civ, age, pc)
	case BTower:
		towerMesh(m, st, age, 0.5, 0.5, 0.32, 1.7, st.RoundTower)
		m.Flag(0.5, 0.5, 0, 0, pc)
	case BTownCenter:
		tcMesh(m, st, civ, age, pc)
	case BWonder:
		// 대기념물 모형은 5칸 기준으로 짜여 있다: 1.5배로 키워 8칸 가운데에 놓는다
		wm := NewMesh()
		wm.Edges = true
		wonderMesh(wm, civ, pc)
		wm.Transform(func(p V3) V3 { return V3{p.X*1.5 + 0.25, p.Y*1.5 + 0.25, p.Z * 1.5} })
		m.Append(wm)
	}
	finishCourt(m, k, civ, st, pc, age)
	decorateBuilding(m, k, st, pc, age, s)
	return m
}

func (m *Mesh) parts0NoShadow() { m.cur.NoShad = true }

func tcMesh(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	m.Begin(0)
	// 기단: 개척기 다진 흙, 도시 성장기 나무 마루, 연맹기부터 돌
	switch {
	case age == 0:
		m.SetMat(MatGround)
		m.Box(0.2, 0.2, 0, 3.8, 3.8, 0.05, hexc(0x8a7454), hexc(0x9a8462))
	case age == 1 && st.RoofK != RoofStepped:
		m.SetMat(MatPlank)
		w := st.Wood.Mix(hexc(0xa08060), 0.35)
		m.Box(0.15, 0.15, 0, 3.85, 3.85, 0.1, w.Scale(0.85), w)
	default:
		m.SetMat(MatCut)
		base := st.Stone.Scale(0.92)
		if st.Has(FBrick) || st.StoneM == MatBrick {
			base = st.base.Stone.Mix(hexc(0xb8b0a0), 0.5)
		}
		m.Box(0.15, 0.15, 0, 3.85, 3.85, 0.1, base, base.Scale(1.05))
	}
	if isSeaStyle(st) {
		seaTC(m, st, civ, age, pc)
		return
	}
	if isViet(st) && age >= 1 {
		// 베트남: 큰 정(亭) + 앞 삼문
		hall(m, st, age, 0.8, 0.8, 2.9, 3.0, 1.1, true)
		m.Begin(2)
		vietTamQuan(m, st, 3.55, 1.9)
		m.Begin(3)
		m.SetMat(MatCloth)
		m.Flag(3.7, 3.7, 0.1, 1.6, pc)
		return
	}
	if tcFamily(m, st, civ, age, pc) {
		return // 건축 계열 고유 중심 회당(tc_family.go)
	}
	switch st.RoofK {
	case RoofTent:
		yurt(m, st, 2, 2, 1.25, 0.8)
		yurt(m, st, 3.2, 1.0, 0.45, 0.35)
		yurt(m, st, 1.0, 3.2, 0.45, 0.35)
	case RoofThatch, RoofMud:
		if civ.Key == "tawantin" || age >= 2 {
			hall(m, st, age, 0.9, 0.9, 3.1, 3.1, 1.1, true)
		} else {
			roundHut(m, st, 2, 2, 1.1, 0.8)
			roundHut(m, st, 3.3, 1.0, 0.35, 0.3)
			roundHut(m, st, 1.0, 3.3, 0.35, 0.3)
		}
	case RoofStepped:
		m.Begin(1)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.3
			m.Box(0.7+f, 0.7+f, float64(i)*0.3+0.1, 3.3-f, 3.3-f, float64(i)*0.3+0.4, st.Stone, st.Stone.Scale(1.05))
		}
		m.Face(st.Trim, v3(3.31, 1.6, 0.1), v3(3.31, 2.4, 0.1), v3(3.31, 2.4, 0.4), v3(3.31, 1.6, 0.4))
		m.Begin(2)
		hall(m, st, age, 1.5, 1.5, 2.5, 2.5, 1.5, false)
	default:
		top := hall(m, st, age, 0.95, 0.95, 3.05, 3.05, 1.25, true)
		_ = top
		// 둘레의 회랑(기둥 + 낮은 지붕): 연맹기부터 돌기둥
		m.Begin(1)
		for _, p := range [][2]float64{{0.45, 3.55}, {3.55, 3.55}, {3.55, 0.45}, {2.0, 3.55}, {3.55, 2.0}, {1.25, 3.55}, {2.75, 3.55}, {3.55, 1.25}, {3.55, 2.75}} {
			if age >= 2 {
				m.SetMat(MatCut)
				m.Box(p[0]-0.06, p[1]-0.06, 0.1, p[0]+0.06, p[1]+0.06, 0.65, st.Stone, st.Stone)
				m.Box(p[0]-0.08, p[1]-0.08, 0.6, p[0]+0.08, p[1]+0.08, 0.66, st.Stone.Scale(1.1), st.Stone.Scale(1.1))
			} else if age == 1 || (p[0] != 1.25 && p[0] != 2.75 && p[1] != 1.25 && p[1] != 2.75) {
				m.SetMat(MatBark)
				m.Rod(v3(p[0], p[1], 0.1), v3(p[0], p[1], 0.65), 0.05, 0.045, 6, st.Wood)
			}
		}
		// 연맹기: 종탑 하나, 통치 개혁기: 탑 둘(더 높게)
		if age >= 2 {
			m.Begin(2)
			towerMesh(m, st, age, 3.3, 0.7, 0.3, 1.9, st.RoundTower)
			if age >= 3 {
				towerMesh(m, st, age, 0.7, 3.3, 0.3, 1.9, st.RoundTower)
			}
		}
		m.Begin(2)
		switch st.RoofK {
		case RoofFlat, RoofChhatri, RoofMud, RoofStepped, RoofPlain:
			// 평지붕 양식: 나무 들보 위 차양(연맹기부터 회반죽 평지붕)
			if age >= 2 {
				m.SetMat(MatMud)
				c := st.Wall.Scale(0.97)
				m.Face(c, v3(0.35, 3.65, 0.72), v3(3.65, 3.65, 0.72), v3(3.05, 3.05, 0.76), v3(0.95, 3.05, 0.76))
				m.Face(c, v3(3.65, 0.35, 0.72), v3(3.65, 3.65, 0.72), v3(3.05, 3.05, 0.76), v3(3.05, 0.95, 0.76))
				m.SetMat(wallM(st, age))
				m.Box(0.35, 3.58, 0.65, 3.65, 3.68, 0.75, st.Stone, st.Stone)
				m.Box(3.58, 0.35, 0.65, 3.68, 3.65, 0.75, st.Stone, st.Stone)
			} else {
				m.SetMat(MatPlank)
				for t := 0.4; t < 3.6; t += 0.22 {
					m.Rod(v3(t, 3.0, 0.78), v3(t, 3.62, 0.66), 0.018, 0.018, 4, st.Wood)
					m.Rod(v3(3.0, t, 0.78), v3(3.62, t, 0.66), 0.018, 0.018, 4, st.Wood)
				}
				m.SetMat(MatCloth)
				aw := st.Accent.Mix(hexc(0xe8dcc0), 0.55)
				m.Face(aw, v3(1.2, 3.68, 0.64), v3(2.8, 3.68, 0.64), v3(2.8, 3.05, 0.8), v3(1.2, 3.05, 0.8))
			}
		default:
			m.SetMat(st.RoofM)
			pr := st.Roof.Scale(0.95)
			m.Face(pr, v3(0.35, 3.65, 0.65), v3(3.65, 3.65, 0.65), v3(3.0, 3.0, 0.95), v3(0.95, 3.0, 0.95))
			m.Face(pr, v3(3.65, 0.35, 0.65), v3(3.65, 3.65, 0.65), v3(3.0, 3.0, 0.95), v3(3.0, 0.95, 0.95))
		}
	}
	m.Begin(3)
	m.SetMat(MatCloth)
	m.Flag(3.7, 3.7, 0.1, 1.6, pc)
	m.Flag(0.3, 3.7, 0.1, 1.2, pc)
}

func castleMesh(m *Mesh, st *ArtStyle, civ *CivData, age int, pc RGB) {
	if isSeaStyle(st) || isViet(st) {
		seaCastle(m, st, civ, age, pc)
		return
	}
	m.SetMat(st.StoneM)
	if st.StoneM == MatMarble || st.StoneM == MatMud {
		m.SetMat(MatCut)
	}
	wall := st.Stone
	if st.RoofK == RoofMud || st.RoofK == RoofThatch {
		wall = st.Wall.Mix(st.Stone, 0.5)
	}
	m.Begin(0)
	m.Box(0.05, 0.05, 0, 3.95, 3.95, 0.08, wall.Scale(0.9), wall.Scale(0.95))
	if st.RoofK == RoofStepped {
		m.Begin(1)
		for i := 0; i < 4; i++ {
			f := float64(i) * 0.32
			m.Box(0.3+f, 0.3+f, float64(i)*0.38, 3.7-f, 3.7-f, float64(i)*0.38+0.38, wall, wall.Scale(1.04))
		}
		m.Face(wall.Scale(0.85), v3(3.71, 1.7, 0), v3(3.71, 2.3, 0), v3(2.75, 2.3, 1.52), v3(2.75, 1.7, 1.52))
		m.Begin(2)
		hall(m, st, max(age, 2), 1.55, 1.55, 2.45, 2.45, 2.1, false)
		m.Flag(2.0, 2.0, 2.3, 1.0, pc)
		return
	}
	imp := age >= 3
	// 외벽
	m.Begin(1)
	t := 0.28
	h := 0.95
	if imp {
		h = 1.12
	}
	m.Box(0.3, 0.3, 0, 3.7, 0.3+t, h, wall, wall)
	m.Box(0.3, 0.3, 0, 0.3+t, 3.7, h, wall, wall)
	m.Box(0.3, 3.7-t, 0, 3.7, 3.7, h, wall, wall)
	m.Box(3.7-t, 0.3, 0, 3.7, 3.7, h, wall, wall)
	m.Crenel(0.3, 0.3, 3.7, 3.7, h, 0.09, wall)
	m.WinX(3.7, 2.0, 0, 0.6, 0.45, hexc(0x2a1f18), true)
	if imp {
		// 통치 개혁기: 문루(성문 양옆의 작은 탑)와 내리닫이 쇠창살
		for _, y := range []float64{1.55, 2.45} {
			m.Box(3.55, y-0.2, 0, 3.92, y+0.2, h+0.4, wall, wall)
			m.Crenel(3.55, y-0.2, 3.92, y+0.2, h+0.4, 0.07, wall)
		}
		m.SetMat(MatMetal)
		for y := 1.82; y < 2.2; y += 0.07 {
			m.Face(hexc(0x3a3a3c), v3(3.715, y-0.008, 0.25), v3(3.715, y+0.008, 0.25), v3(3.715, y+0.008, 0.6), v3(3.715, y-0.008, 0.6))
		}
		m.SetMat(st.StoneM)
	}
	// 본성
	m.Begin(2)
	kh := 1.8
	if imp {
		kh = 2.15
	}
	if st.Keep != kDefault {
		keepByCiv(m, st, kh, wall, imp)
	} else if st.RoofK == RoofCurved {
		// 일본·중국식 천수각: 석축 위 여러 겹 지붕
		m.Box(1.0, 1.0, 0, 3.0, 3.0, 0.7, wall, wall)
		hall(m, st, max(age, 2), 1.25, 1.25, 2.75, 2.75, 1.3, false)
		m.Begin(3)
		m.Box(1.55, 1.55, 1.6, 2.45, 2.45, 2.1, st.Wall, st.Wall)
		m.CurvedHip(1.55, 1.55, 2.45, 2.45, 2.1, 0.55, 0.08, st.Roof)
	} else {
		m.Box(1.2, 1.2, 0, 2.8, 2.8, kh, wall, wall)
		m.WinY(2.8, 1.6, 1.2, 1.45, 0.1, st.Win, true)
		m.WinY(2.8, 2.4, 1.2, 1.45, 0.1, st.Win, true)
		m.WinX(2.8, 2.0, 1.2, 1.45, 0.1, st.Win, true)
		m.Begin(3)
		switch st.RoofK {
		case RoofFlat, RoofChhatri, RoofMud:
			m.Crenel(1.2, 1.2, 2.8, 2.8, kh, 0.1, wall)
			m.Cylinder(2.0, 2.0, kh, 0.2, 0.55, 14, wall)
			m.Dome(2.0, 2.0, kh+0.2, 0.55, 0.6, 14, st.Roof2)
		case RoofTiered:
			m.Hip(1.2, 1.2, 2.8, 2.8, kh, 0.6, 0.12, 0.3, st.Roof)
			m.Hip(1.5, 1.5, 2.5, 2.5, kh+0.5, 0.8, 0.08, 0.1, st.Roof)
		case RoofTent:
			m.Crenel(1.2, 1.2, 2.8, 2.8, kh, 0.1, wall)
			m.Lathe(2.0, 2.0, kh, 0.7, [][2]float64{{0, 0.6}, {0.6, 0.3}, {1, 0}}, 12, st.Roof2, false)
		default:
			m.Crenel(1.2, 1.2, 2.8, 2.8, kh, 0.1, wall)
			if st.RoofK == RoofGable || st.RoofK == RoofNordic {
				m.Pyramid(1.5, 1.5, 2.5, 2.5, kh, 0.6, st.Roof2)
			}
		}
	}
	// 모서리 탑
	th := 1.35
	if imp {
		th = 1.65
	}
	for _, p := range [][2]float64{{0.45, 0.45}, {3.55, 0.45}, {3.55, 3.55}, {0.45, 3.55}} {
		m.Begin(2)
		r := 0.38
		if st.RoundTower {
			m.Cylinder(p[0], p[1], 0, th, r, 12, wall)
			if imp {
				m.Frustum(p[0], p[1], th-0.2, 0.06, r, r*1.12, 12, wall.Scale(0.95))
				m.Cylinder(p[0], p[1], th-0.14, 0.14, r*1.12, 12, wall)
			}
		} else {
			m.Box(p[0]-r, p[1]-r, 0, p[0]+r, p[1]+r, th, wall, wall)
			if imp {
				m.Box(p[0]-r*1.12, p[1]-r*1.12, th-0.14, p[0]+r*1.12, p[1]+r*1.12, th, wall, wall)
			}
		}
		if st.Has(FPrang) {
			m.Begin(3)
			prang(m, st, p[0], p[1], th, r*0.8, 0.9)
			continue
		}
		m.Begin(3)
		if _, ok := capOn(m, st, p[0], p[1], r, th, st.RoundTower, wall); ok {
			continue
		}
		m.Begin(3)
		om := m.SetMat(st.RoofM)
		switch st.RoofK {
		case RoofGable, RoofNordic, RoofThatch:
			if st.RoundTower {
				m.Cone(p[0], p[1], th, 0.8, r*1.15, 12, st.Roof)
			} else {
				m.Pyramid(p[0]-r*1.1, p[1]-r*1.1, p[0]+r*1.1, p[1]+r*1.1, th, 0.8, st.Roof)
			}
		case RoofOnion:
			m.Onion(p[0], p[1], th, r*0.9, 0.85, 12, st.Roof2)
		case RoofCurved:
			m.CurvedHip(p[0]-r, p[1]-r, p[0]+r, p[1]+r, th, 0.45, 0.05, st.Roof)
		case RoofTiered:
			m.Hip(p[0]-r, p[1]-r, p[0]+r, p[1]+r, th, 0.6, 0.06, 0.1, st.Roof)
		case RoofConeDome:
			m.Cone(p[0], p[1], th, 0.55, r*1.05, 10, st.Roof)
		case RoofFlat, RoofChhatri, RoofMud:
			m.Crenel(p[0]-r, p[1]-r, p[0]+r, p[1]+r, th, 0.07, wall)
			if st.RoofK == RoofChhatri {
				chhatri(m, st, p[0], p[1], th, 0.25)
			}
		default:
			m.Crenel(p[0]-r, p[1]-r, p[0]+r, p[1]+r, th, 0.07, wall)
		}
		m.SetMat(om)
	}
	m.Begin(4)
	m.Flag(2.0, 2.0, kh+0.6, 0.9, pc)
	if imp {
		m.Flag(3.55, 3.55, th+0.3, 0.7, pc)
		m.Flag(0.45, 0.45, th+0.3, 0.7, pc)
	}
}

func monasteryMesh(m *Mesh, st *ArtStyle, civ *CivData, age int) {
	age = max(age, 2)
	imp := age >= 3
	gold := hexc(0xd8b040)
	// 문명 고유 종교 건축이 있으면 그것을 먼저 쓴다
	if ancientTemple(m, st, civ, age) {
		return
	}
	switch {
	case isViet(st):
		vietMonastery(m, st, age)
		return
	case civ.Key == "nusantara":
		malayMosque(m, st, age)
		return
	case st.Has(FGopuram):
		hall(m, st, age, 0.3, 1.1, 2.0, 2.7, 0.8, false)
		m.Begin(3)
		gopuram(m, st, 2.2, 1.5, 0, 1.2, 0.8, ternF(imp, 2.1, 1.7))
		return
	case st.Has(FShikhara):
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(0.3, 0.3, 0, 2.7, 2.7, 0.25, st.Stone, st.Stone.Scale(1.05))
		hall(m, st, age, 0.5, 0.9, 1.7, 2.1, 0.7, false)
		m.Begin(3)
		shikhara(m, st, 2.05, 1.5, 0.25, 0.42, ternF(imp, 1.9, 1.5))
		if imp {
			shikhara(m, st, 1.1, 2.4, 0.25, 0.22, 0.8)
		}
		return
	case st.Has(FPrang):
		m.Begin(1)
		m.SetMat(MatCut)
		for i := 0; i < 3; i++ {
			f := float64(i) * 0.25
			m.Box(0.3+f, 0.3+f, float64(i)*0.22, 2.7-f, 2.7-f, float64(i)*0.22+0.22, st.Stone, st.Stone.Scale(1.05))
		}
		m.Begin(3)
		prang(m, st, 1.5, 1.5, 0.66, 0.42, ternF(imp, 2.0, 1.6))
		for _, p := range [][2]float64{{0.65, 0.65}, {2.35, 2.35}, {0.65, 2.35}, {2.35, 0.65}} {
			if !imp && p[0] != p[1] {
				continue
			}
			prang(m, st, p[0], p[1], 0.44, 0.17, 0.75)
		}
		return
	case st.Has(FGoldSpire):
		hall(m, st, age, 0.4, 0.4, 2.0, 2.0, 0.6, false)
		m.Begin(3)
		m.SetMat(MatMetal)
		m.Lathe(2.3, 2.3, 0, ternF(imp, 1.9, 1.5), [][2]float64{{0, 0.45}, {0.15, 0.42}, {0.3, 0.3}, {0.55, 0.2}, {0.8, 0.08}, {1, 0.01}}, 14, st.Roof2, false)
		return
	case st.Has(FPencil):
		hall(m, st, age, 0.4, 0.4, 2.4, 2.4, 0.9, false)
		m.Begin(3)
		m.SetMat(MatCut)
		m.Cylinder(1.4, 1.4, 1.0, 0.18, 0.7, 16, st.Stone)
		m.SetMat(MatMetal)
		m.Dome(1.4, 1.4, 1.18, 0.7, 0.62, 16, st.Roof2)
		m.Rod(v3(1.4, 1.4, 1.8), v3(1.4, 1.4, 2.0), 0.015, 0.01, 4, gold)
		for _, p := range [][2]float64{{0.7, 0.7}, {2.1, 0.7}, {0.7, 2.1}, {2.1, 2.1}} {
			m.Dome(p[0], p[1], 0.95, 0.2, 0.18, 10, st.Roof2)
		}
		pencilMinaret(m, st, 2.7, 2.7, 2.3)
		if imp {
			pencilMinaret(m, st, 2.7, 0.3, 2.3)
		}
		return
	case st.Has(FRoofComb):
		m.Begin(1)
		for i := 0; i < 4; i++ {
			f := float64(i) * 0.25
			m.Box(0.3+f, 0.3+f, float64(i)*0.3, 2.7-f, 2.7-f, float64(i)*0.3+0.3, st.Stone, st.Stone.Scale(1.05))
		}
		m.Face(st.Stone.Scale(0.8), v3(2.71, 1.3, 0), v3(2.71, 1.7, 0), v3(1.96, 1.7, 1.2), v3(1.96, 1.3, 1.2))
		m.Begin(2)
		top := hall(m, st, age, 1.15, 1.15, 1.85, 1.85, 1.6, false)
		m.Begin(3)
		roofComb(m, st, 1.2, 1.8, 1.5, top, ternF(imp, 0.75, 0.55))
		return
	}
	switch st.RoofK {
	case RoofGable, RoofNordic, RoofOnion:
		top := hall(m, st, age, 0.4, 0.8, 2.6, 1.9, 1.1, false)
		m.Begin(3)
		w := st.Stone
		th := top + 0.5
		if imp {
			th += 0.35
		}
		m.SetMat(wallM(st, age))
		m.Box(0.35, 1.95, 0, 0.95, 2.55, th, w, w)
		quoins(m, w.Mix(hexc(0xfff8ec), 0.2), 0.35, 1.95, 0.95, 2.55, 0, th)
		m.SetMat(MatFlat)
		m.WinX(0.95, 2.25, th-0.6, th-0.2, 0.12, st.Win, true)
		m.WinY(2.55, 0.65, th-0.6, th-0.2, 0.12, st.Win, true)
		if imp {
			// 통치 개혁기: 장미창
			m.SetMat(MatCut)
			m.LatheAxis(v3(2.6, 1.35, 1.25), v3(1, 0, 0), 0.02, [][2]float64{{0, 0.2}, {1, 0.2}}, 12, w.Scale(1.1), true)
			m.SetMat(MatFlat)
			m.LatheAxis(v3(2.62, 1.35, 1.25), v3(1, 0, 0), 0.01, [][2]float64{{0, 0.15}, {1, 0.15}}, 12, hexc(0x3a4a8a), true)
		}
		m.SetMat(st.RoofM)
		switch {
		case st.RoofK == RoofOnion:
			m.Onion(0.65, 2.25, th, 0.36, 0.9, 12, st.Roof2)
		case st.Has(FSpire):
			spireTower(m, st, 0.65, 2.25, th, 0.36, 1.5)
		default:
			m.Pyramid(0.3, 1.9, 1.0, 2.6, th, ternF(imp, 1.5, 1.1), ternRGB(st.Roof2 != RGB{}, st.Roof2, st.Roof))
		}
		m.SetMat(MatMetal)
		m.Rod(v3(2.3, 1.35, 1.1+0.55), v3(2.3, 1.35, 1.1+0.95), 0.02, 0.02, 4, hexc(0xd8c070))
	case RoofTerra, RoofConeDome:
		hall(m, st, age, 0.4, 0.4, 2.6, 2.6, 0.9, false)
		m.Begin(3)
		dz := ternF(imp, 0.25, 0)
		if st.RoofK == RoofConeDome {
			m.SetMat(wallM(st, age))
			m.Prism(1.5, 1.5, 1.2, 0.6+dz, 0.45, 10, st.Stone)
			m.SetMat(st.RoofM)
			m.Cone(1.5, 1.5, 1.8+dz, 0.6, 0.5, 10, st.Roof)
		} else {
			m.SetMat(wallM(st, age))
			m.Cylinder(1.5, 1.5, 1.1, 0.25+dz, 0.6, 16, st.Stone)
			m.SetMat(MatTile)
			m.Dome(1.5, 1.5, 1.35+dz, 0.6, 0.55, 16, ternRGB(st.Has(FDomes), st.Roof2, st.Roof))
		}
		m.SetMat(wallM(st, age))
		m.Box(2.4, 2.4, 0, 2.85, 2.85, 1.6+dz, st.Stone, st.Stone)
		m.SetMat(st.RoofM)
		m.Pyramid(2.35, 2.35, 2.9, 2.9, 1.6+dz, 0.35, st.Roof)
	case RoofFlat, RoofChhatri:
		hall(m, st, age, 0.3, 0.3, 2.4, 2.4, 0.9, false)
		m.Begin(3)
		dc := st.Roof2
		if st.RoofK == RoofChhatri {
			dc = hexc(0xf0ebe0)
		}
		m.SetMat(wallM(st, age))
		m.Cylinder(1.35, 1.35, 1.0, 0.2, 0.62, 16, st.Stone)
		m.SetMat(MatTile)
		m.Dome(1.35, 1.35, 1.2, 0.62, 0.75, 16, dc)
		m.SetMat(MatMetal)
		m.Rod(v3(1.35, 1.35, 1.95), v3(1.35, 1.35, 2.15), 0.015, 0.01, 4, gold)
		// 미너렛(통치 개혁기 둘)
		mins := [][2]float64{{2.6, 2.6}}
		if imp {
			mins = append(mins, [2]float64{2.6, 0.2})
		}
		for _, p := range mins {
			m.SetMat(wallM(st, age))
			m.Cylinder(p[0], p[1], 0, 2.3, 0.14, 10, st.Stone)
			m.Cylinder(p[0], p[1], 1.7, 0.08, 0.2, 10, st.Trim)
			m.SetMat(MatTile)
			m.Cone(p[0], p[1], 2.3, 0.35, 0.16, 10, dc)
		}
		if st.Has(FIwan) {
			iwan(m, st, 2.4, 1.35, 0.42, 1.35)
		}
	case RoofMud:
		m.Begin(1)
		m.Frustum(1.5, 1.5, 0, 0.9, 1.1, 1.0, 4, st.Wall)
		m.Begin(2)
		mh := ternF(imp, 2.3, 1.9)
		m.Lathe(2.3, 2.3, 0, mh, [][2]float64{{0, 0.42}, {0.8, 0.28}, {1, 0.1}}, 4, st.Wall.Scale(1.05), true)
		for z := 0.3; z < mh-0.2; z += 0.35 {
			for _, d := range [][2]float64{{0.38, 0}, {0, 0.38}} {
				k := 1 - z/(mh*1.25)
				m.Rod(v3(2.3+d[0]*k, 2.3+d[1]*k, z), v3(2.3+d[0]*k+d[0]*0.35, 2.3+d[1]*k+d[1]*0.35, z), 0.015, 0.015, 4, st.Wood)
			}
		}
		if st.Has(FToron) {
			toron(m, st, 1.05, 1.05, 1.95, 1.95, 0.95)
		}
		if civ.Key == "abyssinia" {
			// 바위를 깎은 십자 모양 교회 지붕
			m.SetMat(MatCut)
			m.Box(1.3, 0.95, 1.0, 1.7, 2.05, 1.08, st.Stone, st.Stone)
			m.Box(0.95, 1.3, 1.0, 2.05, 1.7, 1.08, st.Stone, st.Stone)
		}
	case RoofCurved:
		hall(m, st, age, 0.4, 0.4, 2.4, 2.0, 0.85, false)
		m.Begin(3)
		n := 3
		if imp {
			n = 5
		}
		for i := 0; i < n; i++ {
			z := float64(i) * 0.45
			r := 0.32 - float64(i)*0.035
			m.SetMat(MatPlank)
			m.Box(2.55-r, 2.4-r, z, 2.55+r, 2.4+r, z+0.35, st.Trim, st.Trim)
			m.SetMat(st.RoofM)
			m.CurvedHip(2.55-r, 2.4-r, 2.55+r, 2.4+r, z+0.35, 0.18, 0.05, st.Roof)
		}
		m.SetMat(MatMetal)
		top := float64(n)*0.45 + 0.1
		m.Rod(v3(2.55, 2.4, top-0.1), v3(2.55, 2.4, top+0.3), 0.02, 0.01, 5, gold)
	case RoofTiered:
		m.Begin(1)
		m.Box(0.4, 0.4, 0, 2.6, 2.6, 0.25, st.Stone, st.Stone)
		m.Lathe(1.5, 1.5, 0.25, ternF(imp, 2.3, 1.9), [][2]float64{{0, 0.85}, {0.25, 0.8}, {0.45, 0.55}, {0.7, 0.25}, {1, 0.02}}, 16, st.Roof2, false)
		hall(m, st, age, 2.0, 0.2, 2.8, 0.9, 0.5, false)
	case RoofStepped:
		m.Begin(1)
		for i := 0; i < 4; i++ {
			f := float64(i) * 0.25
			m.Box(0.3+f, 0.3+f, float64(i)*0.3, 2.7-f, 2.7-f, float64(i)*0.3+0.3, st.Stone, st.Stone.Scale(1.05))
		}
		m.Face(st.Stone.Scale(0.8), v3(2.71, 1.3, 0), v3(2.71, 1.7, 0), v3(1.96, 1.7, 1.2), v3(1.96, 1.3, 1.2))
		m.Begin(2)
		if civ.Key == "mexica" {
			// 쌍둥이 신전(붉은 신전과 푸른 신전)
			t1 := hall(m, st, age, 1.1, 1.0, 1.85, 1.45, 1.65, false)
			t2 := hall(m, st, age, 1.1, 1.55, 1.85, 2.0, 1.65, false)
			m.SetMat(MatPlaster)
			m.Box(1.12, 1.02, t1, 1.83, 1.43, t1+0.14, st.Trim, st.Trim)
			m.Box(1.12, 1.57, t2, 1.83, 1.98, t2+0.14, st.Roof2, st.Roof2)
		} else {
			hall(m, st, age, 1.15, 1.15, 1.85, 1.85, 1.75, false)
		}
	case RoofTent:
		m.Begin(1)
		m.Box(0.5, 0.5, 0, 2.5, 2.5, 0.2, st.Stone, st.Stone)
		m.Lathe(1.5, 1.5, 0.2, ternF(imp, 1.9, 1.6), [][2]float64{{0, 0.7}, {0.15, 0.7}, {0.3, 0.5}, {0.65, 0.42}, {0.8, 0.12}, {1, 0.02}}, 16, hexc(0xf0ece0), false)
		yurt(m, st, 2.4, 2.4, 0.4, 0.35)
		if imp {
			yurt(m, st, 0.6, 2.4, 0.35, 0.3)
		}
	case RoofThatch:
		m.Begin(1)
		m.Box(0.3, 0.3, 0, 2.7, 2.7, 0.35, st.Stone, st.Stone)
		m.Box(0.7, 0.7, 0.35, 2.3, 2.3, 0.7, st.Stone, st.Stone)
		if imp {
			m.Box(0.9, 0.9, 0.7, 2.1, 2.1, 0.95, st.Stone, st.Stone)
		}
		hall(m, st, age, 1.0, 1.0, 2.0, 2.0, 1.3, false)
	}
}

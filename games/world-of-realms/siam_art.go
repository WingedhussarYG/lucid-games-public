package main

// 아유타야 양식 안에서 목조·초가 → 기와·벽돌 → 회벽·겹지붕으로 발전한다.
// 게임의 네 시대를 읽기 위한 단계이며 특정 연도의 실측 복원도는 아니다.
func siamKit(age int) *sKit {
	a := max(0, min(age, 3))
	k := *sampleKits["siam_realm"]
	r := *k.roof
	k.roof = &r
	r.pitch = []float64{.68, .84, 1.0, 1.16}[a]
	r.o = []float64{.10, .13, .17, .21}[a]
	r.lift = []float64{0, .05, .12, .19}[a]
	r.ridgeH = []float64{.015, .025, .04, .06}[a]
	switch a {
	case 0:
		k.wall, k.wmat, k.base, k.trim = hexc(0x967046), MatPlank, RGB{}, k.wood
		k.stilt, k.feat = .16, featNone
		r.roof, r.gable, r.eave, r.mat = hexc(0xb89b58), k.wall, k.wood, MatThatch
	case 1:
		k.wall, k.wmat, k.trim, k.feat = hexc(0x805338), MatPlank, hexc(0x713526), featBeams
		r.roof, r.gable, r.eave = cTerra.Scale(.85), k.wall, k.trim
	case 2:
		k.feat = featBeams
		k.trim, r.eave, r.gable = hexc(0x963d29), cGold.Scale(.65), hexc(0x963d29)
	case 3:
		k.wall, k.feat = hexc(0xf1e6cb), featCorner
		k.trim, r.eave, r.gable = cGold.Scale(.8), cGold, hexc(0xad3828)
	}
	return &k
}

func siamRoof(m *Mesh, kt *sKit, age, tiers int, x0, y0, x1, y1, z, h float64) {
	m.Begin(2)
	m.SetMat(kt.roof.mat)
	for i := 0; i < tiers; i++ {
		f := float64(i)
		xa, xb := x0+f*.13, x1-f*.13
		ya, yb := y0+f*.07, y1-f*.07
		zz := z + f*h*.27
		m.GableX(xa, ya, xb, yb, zz, h*.7, .09, kt.roof.roof, kt.roof.gable)
		if age < 2 {
			continue
		}
		// ช่อฟ้า(초파): 지붕 양끝의 위로 치솟는 장식.
		for _, x := range []float64{xa - .09, xb + .09} {
			sign := ternF(x < (xa+xb)/2, -1, 1)
			p := v3(x, (ya+yb)/2, zz+h*.7)
			q := p.Add(v3(sign*.06, 0, .16))
			m.Rod(p, q, .03, .02, 6, kt.roof.eave)
			m.Rod(q, q.Add(v3(sign*.09, 0, .13)), .02, .003, 6, kt.roof.eave)
		}
	}
}

// siamVeranda: 앞마루와 기둥. 제국 단계에서만 난간과 금빛 기둥머리를 보탠다.
func siamVeranda(m *Mesh, kt *sKit, age int, x0, y0, x1, y1, z, h float64) {
	m.Begin(1)
	m.SetMat(MatPlank)
	m.Box(x0, y0, z-.06, x1, y1, z, kt.wood, kt.wood.Scale(1.15))
	for _, x := range []float64{x0 + .08, (x0 + x1) / 2, x1 - .08} {
		m.Box(x-.035, y1-.10, z, x+.035, y1-.03, z+h, kt.trim, kt.trim)
		if age >= 3 {
			m.Box(x-.06, y1-.12, z+h-.08, x+.06, y1-.01, z+h-.03, cGold, cGold)
		}
	}
	if age >= 2 {
		for _, x := range []float64{x0, x1} {
			m.Rod(v3(x, y0, z+.2), v3(x, y1, z+.2), .025, .025, 4, kt.trim)
			for y := y0; y <= y1; y += .18 {
				m.Rod(v3(x, y, z), v3(x, y, z+.2), .014, .014, 4, kt.wood)
			}
		}
	}
}

func siamBuilding(m *Mesh, k BKind, st *ArtStyle, pc RGB, age int) bool {
	a := max(0, min(age, 3))
	kt := siamKit(a)
	switch k {
	case BHouse:
		// 민가는 후기에도 목조 고상 가옥을 유지하고 앞마루·지붕을 확장한다.
		kt.wall, kt.wmat = hexc(0x8d5836), MatPlank
		kt.stilt = .18 + float64(a)*.07
		endY := 1.55
		if a >= 1 {
			endY = 1.28
		}
		kitHall(m, kt, .25, .25, 1.70, endY, .50+float64(a)*.05, 1, true)
		if a >= 1 {
			siamVeranda(m, kt, a, .25, 1.28, 1.7, 1.76, kt.stilt, .45)
			siamRoof(m, kt, a, 1, .2, 1.18, 1.75, 1.82, kt.stilt+.45, .26)
		}
		if a >= 3 {
			siamRoof(m, kt, a, 1, .5, .4, 1.45, 1.05, 1.4, .30)
		}
	case BTownCenter:
		z, h := .14+float64(a)*.07, .6+float64(a)*.12
		m.SetMat(ternMat(a == 0, MatPlank, MatBrick))
		base := ternRGB(a == 0, kt.wood, kt.base)
		m.Box(.4, .35, 0, 3.6, 3.6, z, base, base)
		m.SetMat(kt.wmat)
		m.Box(.75, .55, z, 3.25, 2.5, z+h, kt.wall, kt.wall)
		m.WinY(2.505, 2, z+.02, z+h*.8, .42, cDark, false)
		siamRoof(m, kt, a, max(1, a), .63, .43, 3.37, 2.63, z+h, .72)
		siamVeranda(m, kt, a, .65, 2.5, 3.35, 3.38, z, h*.68)
		siamRoof(m, kt, a, 1, .55, 2.4, 3.45, 3.48, z+h*.68, .36)
		stairs52(m, 1.7, 3.38, 2.3, 3.95, z, ternRGB(a == 0, kt.wood, cBrick))
		if a >= 2 {
			m.SetMat(kt.wmat)
			m.Box(.18, .65, z, .65, 2.4, z+.50, kt.wall, kt.wall)
			siamRoof(m, kt, a, 1, .12, .60, .70, 2.45, z+.50, .3)
		}
		if a >= 3 {
			m.SetMat(kt.wmat)
			m.Box(3.35, .65, z, 3.82, 2.4, z+.55, kt.wall, kt.wall)
			siamRoof(m, kt, a, 1, 3.30, .60, 3.88, 2.45, z+.55, .3)
		}
	case BMonastery:
		z, h := .12+float64(a)*.04, .65+float64(a)*.08
		m.SetMat(MatBrick)
		m.Box(.12, .12, 0, 2.88, 2.88, z, cBrick, cBrick)
		m.SetMat(kt.wmat)
		m.Box(.55, .55, z, 2.45, 2.3, z+h, kt.wall, kt.wall)
		m.WinY(2.305, 1.5, z+.02, z+h*.85, .3, cDark, true)
		siamRoof(m, kt, a, max(1, a), .42, .42, 2.58, 2.44, z+h, .72)
		stairs52(m, 1.25, 2.3, 1.75, 2.94, z, cBrick)
		if a >= 2 {
			m.SetMat(MatPlaster)
			prang52(m, .35, 2.55, z, .17, .85+float64(a-2)*.25, kt.wall)
		}
		if a >= 3 {
			m.SetMat(MatPlaster)
			prang52(m, 2.65, 2.55, z, .17, 1.10, kt.wall)
			siamVeranda(m, kt, a, .65, 2.3, 2.35, 2.65, z, .55)
		}
	case BCastle:
		z, h := .12+float64(a)*.05, 1.05+float64(a)*.18
		m.SetMat(MatBrick)
		m.Box(.1, .1, 0, 3.9, 3.9, z, cBrick, cBrick)
		m.SetMat(kt.wmat)
		m.Box(.6, .6, z, 3.4, 3.4, z+h, kt.wall, kt.wall)
		siamRoof(m, kt, a, max(1, a), .48, .48, 3.52, 3.52, z+h, .86)
		m.SetMat(kt.wmat)
		for _, p := range [][2]float64{{.38, .38}, {3.62, .38}, {.38, 3.62}, {3.62, 3.62}} {
			w, top := .22+float64(a)*.015, z+h+.22
			m.Box(p[0]-w, p[1]-w, z, p[0]+w, p[1]+w, top, kt.wall, kt.wall)
			m.Crenel(p[0]-w, p[1]-w, p[0]+w, p[1]+w, top, .10, kt.wall)
			m.WinY(p[1]+w+.005, p[0], top-.45, top-.22, .06, cDark, false)
			if a >= 3 {
				band(m, cBrick, p[0]-w, p[1]-w, p[0]+w, p[1]+w, top-.20, top-.13, .02)
			}
		}
		m.WinY(3.405, 2, z, z+.8, .55, cDark, true)
		stairs52(m, 1.65, 3.4, 2.35, 3.98, z, cBrick)
		if a >= 3 {
			siamRoof(m, kt, a, 1, 1.55, 3.32, 2.45, 3.86, z+.9, .35)
		}
	case BTower:
		h := 1.2 + float64(a)*.22
		m.SetMat(kt.wmat)
		m.Box(.18, .18, 0, .82, .82, h, kt.wall, kt.wall)
		m.WinY(.825, .5, h-.5, h-.2, .08, cDark, false)
		m.Crenel(.15, .15, .85, .85, h, .12, kt.wall)
		if a >= 2 {
			band(m, cBrick, .16, .16, .84, .84, h-.22, h-.16, .015)
		}
		if a >= 3 {
			siamRoof(m, kt, a, 1, .12, .12, .88, .88, h+.15, .40)
		}
	default:
		return kitMeshWithKit(m, k, kt, st, pc)
	}
	return true
}

// 일반 병종의 업그레이드 단계는 그대로 쓰되 지역 투구·방패·복식을 유지한다.
func siamUnitLook(u *UnitData, l *Look, st *ArtStyle) {
	if st.Civ != "siam_realm" || l.Ship != "" || l.Siege != "" || l.Cart != "" || l.Robe || u.Cat == "villager" {
		return
	}
	if isKrabi(u) {
		l.Elite = u.ID == krabiEliteID
		l.Tier = ternI(l.Elite, 1, 0)
		l.Helm, l.Armor, l.WLen, l.Plume = HelmNone, .18, 1, false
		if l.Elite {
			l.Helm, l.Armor, l.WLen, l.Plume = HelmConical, .6, 1.12, true
		}
		return
	}
	if u.ID == elephantGunID || u.ID == elephantGunEliteID {
		l.Elite = u.ID == elephantGunEliteID
		l.Tier = ternI(l.Elite, 1, 0)
		l.Scale = ternF(l.Elite, 1.06, 1)
		l.Armor = ternF(l.Elite, .5, .16)
	}
	if t, ok := tierOf[u.Int]; ok {
		switch t.line {
		case "levy", "spear", "archer", "javelin", "scout", "mountedbow", "knight", "elephant":
			l.Helm = HelmCap
			if l.Tier > 0 || t.line == "knight" {
				l.Helm = HelmConical
			}
			if l.Shield > 0 {
				l.Shield = 1
			}
			l.Cape = false
		}
	}
}

// 정예 코끼리는 이마 보호판·가마 테·매듭 깔개로 구분한다. 몸 크기만 키우지 않는다.
func siamElephantTack(m *Mesh, l Look, st *ArtStyle, pc RGB) {
	if st.Civ != "siam_realm" || !l.Elite {
		return
	}
	s := l.Scale
	P := func(x, y, z float64) V3 { return v3(x*s, y*s, z*s) }
	m.Begin(1)
	m.SetMat(MatMetal)
	c := cGold.Mix(st.Metal, .35)
	m.Face(c, P(.53, -.09, .78), P(.53, .09, .78), P(.57, .07, .63), P(.59, 0, .55), P(.57, -.07, .63))
	for _, side := range []float64{-1, 1} {
		for i := 0; i < 4; i++ {
			x := -.23 + float64(i)*.13
			m.Rod(P(x, side*.29, .47), P(x, side*.30, .38), .009*s, .015*s, 5, c)
		}
		if l.Howdah > 0 {
			m.Rod(P(-.18, side*.16, 1.02), P(.14, side*.16, 1.02), .018*s, .018*s, 5, c)
		}
	}
}

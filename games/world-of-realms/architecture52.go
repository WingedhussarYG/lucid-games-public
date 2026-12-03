package main

import "math"

// 기존 도형 기반 렌더러 안에서 구조·비례를 다시 짠 대기념물. 세부 조각은 축척상 생략한다.
func wonderRevision52(m *Mesh, c *CivData, pc RGB) bool {
	r := c.Wonder.Recipe
	switch r {
	case "samarra":
		brick := hexc(0xc9a776)
		m.SetMat(MatBrick)
		wplatform(m, hexc(0xd9c5a1), .07)
		// 직사각형 예배 안뜰, 반원형 버팀탑. 첨탑은 본당과 떨어진 북쪽 기단에 선다.
		for _, b := range [][4]float64{{.2, .2, 4.8, .4}, {.2, .2, .4, 2.55}, {4.6, .2, 4.8, 2.55}, {.2, 2.35, 4.8, 2.55}} {
			m.Box(b[0], b[1], .07, b[2], b[3], .55, brick, brick)
		}
		for x := .4; x < 4.8; x += .55 {
			for _, y := range []float64{.2, 2.55} {
				m.Cylinder(x, y, .07, .53, .1, 8, brick)
			}
		}
		for x := .65; x < 4.5; x += .35 {
			m.Cylinder(x, .8, .07, .38, .035, 6, brick)
		}
		m.Box(.4, .4, .45, 4.6, .95, .53, brick.Scale(.95), brick)
		m.Box(1.25, 2.65, .07, 3.75, 4.95, .28, brick, brick.Scale(1.06))
		cx, cy := 2.5, 3.8
		// 5바퀴 연속 경사로: 속을 꽉 채운 원뿔에 선만 그리던 모형을 실제 돌출 보행면으로 대체.
		n := 320
		for i := 0; i < n; i++ {
			t0, t1 := float64(i)/float64(n), float64(i+1)/float64(n)
			a0, a1 := t0*10*math.Pi, t1*10*math.Pi
			r0, r1 := 1.12-.88*t0, 1.12-.88*t1
			z0, z1 := .29+2.65*t0, .29+2.65*t1
			P := func(a, r, z float64) V3 { return v3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, z) }
			m.Face(brick.Scale(1.12), P(a0, r0, z0), P(a1, r1, z1), P(a1, math.Max(.06, r1-.23), z1), P(a0, math.Max(.06, r0-.23), z0))
			m.Face(brick.Scale(.88), P(a0, r0, .28), P(a1, r1, .28), P(a1, r1, z1), P(a0, r0, z0))
		}
		m.Cylinder(cx, cy, 2.92, .28, .22, 16, brick)
		for i := 0; i < 8; i++ {
			a := float64(i) * math.Pi / 4
			m.Rod(v3(cx+.2*math.Cos(a), cy+.2*math.Sin(a), 2.98), v3(cx+.2*math.Cos(a), cy+.2*math.Sin(a), 3.13), .028, .028, 4, brick.Scale(.55))
		}
		return true
	case "temple_heaven":
		m.SetMat(MatMarble)
		for i := 0; i < 3; i++ {
			z := float64(i) * .17
			rr := 2.25 - float64(i)*.3
			m.Cylinder(2.5, 2.5, z, .17, rr, 48, cMarble)
			roundRail52(m, 2.5, 2.5, z+.17, rr-.08, .18, cMarble)
		}
		m.SetMat(MatPlank)
		m.Cylinder(2.5, 2.5, .51, 1.1, 1.16, 32, cRed.Scale(.75))
		for i := 0; i < 28; i++ {
			a := float64(i) * 2 * math.Pi / 28
			x, y := 2.5+1.19*math.Cos(a), 2.5+1.19*math.Sin(a)
			m.Cylinder(x, y, .52, 1.0, .035, 6, cRed)
			m.Rod(v3(x, y, 1.25), v3(x, y, 1.46), .02, .02, 4, cGold)
		}
		for i, rr := range []float64{1.57, 1.24, .9} {
			z := 1.40 + float64(i)*.59
			m.SetMat(MatTile)
			top := rr * .43
			if i == 2 {
				top = .07
			}
			m.Lathe(2.5, 2.5, z, .52, [][2]float64{{0, rr}, {.08, rr * .88}, {.3, rr * .72}, {1, top}}, 48, cBlueT, false)
			if i < 2 {
				m.Cylinder(2.5, 2.5, z+.48, .17, rr*.44, 32, cRed)
			}
		}
		m.Sphere(2.5, 2.5, 3.17, .08, 10, cGold)
		stairs52(m, 2.20, 4.06, 2.80, 4.93, .51, cMarble)
		return true
	case "shwezigon":
		m.SetMat(MatCut)
		wplatform(m, cSand, .08)
		steppedPyramid(m, .35, .35, 4.65, 4.65, 3, .28, cGold.Scale(.8))
		stairs52(m, 2.2, 3.7, 2.8, 4.8, .85, cGold.Scale(.85))
		m.SetMat(MatMetal)
		m.Lathe(2.5, 2.5, .84, 1.75, [][2]float64{{0, 1.12}, {.08, 1.12}, {.12, 1.0}, {.2, .97}, {.35, .91}, {.5, .83}, {.66, .68}, {.8, .45}, {1, .30}}, 32, cGold, false)
		m.Lathe(2.5, 2.5, 2.59, .75, [][2]float64{{0, .3}, {.45, .16}, {1, .025}}, 32, cGold, false)
		for i := 0; i < 9; i++ {
			z := 2.62 + float64(i)*.085
			rr := .34 - float64(i)*.035
			m.Cylinder(2.5, 2.5, z, .033, rr, 24, cGold.Scale(.78))
		}
		m.Rod(v3(2.5, 2.5, 3.3), v3(2.5, 2.5, 3.6), .018, .006, 6, cGold)
		for _, p := range [][2]float64{{.65, .65}, {4.35, .65}, {.65, 4.35}, {4.35, 4.35}} {
			m.Box(p[0]-.18, p[1]-.18, .12, p[0]+.18, p[1]+.18, .6, cSand, cSand)
			m.Cone(p[0], p[1], .6, .45, .22, 8, cGold)
		}
		return true
	case "angkor", "wat_mahathat":
		thai := r == "wat_mahathat"
		wall := hexc(0x9d9277)
		if thai {
			wall = hexc(0xe6d5ba)
		}
		m.SetMat(MatCut)
		wplatform(m, wall.Scale(.8), .08)
		// 四周回廊と中央礼拝塔。アユタヤは煉瓦基壇と白い漆喰、アンコールは石造五塔。
		for _, b := range [][4]float64{{.3, .3, 4.7, .72}, {.3, 4.28, 4.7, 4.7}, {.3, .7, .72, 4.3}, {4.28, .7, 4.7, 4.3}} {
			m.Box(b[0], b[1], .08, b[2], b[3], .4, wall, wall)
			m.Hip(b[0]-.05, b[1]-.05, b[2]+.05, b[3]+.05, .4, .22, .02, 0, ternRGB(thai, cTerra, wall.Scale(.75)))
		}
		for x := .9; x < 4.3; x += .32 {
			for _, y := range []float64{.75, 4.25} {
				m.Rod(v3(x, y, .12), v3(x, y, .4), .025, .025, 5, wall.Scale(.8))
			}
		}
		steppedPyramid(m, 1.05, 1.05, 3.95, 3.95, 3, .20, ternRGB(thai, cBrick, wall))
		for _, p := range [][2]float64{{1.35, 1.35}, {3.65, 1.35}, {1.35, 3.65}, {3.65, 3.65}} {
			prang52(m, p[0], p[1], .55, .28, 1.4, wall)
		}
		prang52(m, 2.5, 2.5, .60, .52, 2.65, wall)
		stairs52(m, 2.25, 3.3, 2.75, 4.25, .6, ternRGB(thai, cBrick, wall))
		if thai {
			m.Box(.9, 3.75, .10, 2.0, 4.2, .45, cBrick, cBrick)
			thaiRoof52(m, .8, 3.7, 2.1, 4.25, .45, .4)
		}
		return true
	case "inca_temple":
		m.SetMat(MatCut)
		wplatform(m, hexc(0x8b9070), .08)
		for i := 0; i < 3; i++ {
			z := float64(i) * .18
			m.Box(.25+.15*float64(i), .3+.15*float64(i), z, 4.7-.15*float64(i), 4.6-.15*float64(i), z+.18, cGrey, cGrey)
		}
		// Torreón: curved fine-masonry wall on rock; no invented conical roof.
		m.Lathe(2.3, 2.4, .54, .5, [][2]float64{{0, 1.5}, {1, 1.3}}, 18, cGrey.Scale(.75), true)
		for i := 0; i < 24; i++ {
			a0, a1 := float64(i)*math.Pi/24, float64(i+1)*math.Pi/24
			p0, p1 := v3(2.4+1.4*math.Cos(a0), 2.4+1.4*math.Sin(a0), .9), v3(2.4+1.4*math.Cos(a1), 2.4+1.4*math.Sin(a1), .9)
			m.Face(cGrey, p0, p1, p1.Add(v3(0, 0, 1.1)), p0.Add(v3(0, 0, 1.1)))
		}
		m.Box(1, 1.8, .9, 3.8, 2, 2, cGrey, cGrey)
		m.Box(1, 1.8, .9, 1.18, 2.5, 2, cGrey, cGrey)
		m.WinY(2.01, 1.7, 1.2, 1.7, .16, cDark, false)
		m.WinY(2.01, 2.7, 1.2, 1.7, .16, cDark, false)
		return true
	case "dome_minarets":
		wplatform(m, cGrey, .1)
		m.SetMat(MatBrick)
		w := hexc(0xb89072)
		m.Box(.65, .9, .1, 4.35, 4.1, 1.3, w, w)
		m.Box(1.2, 1.1, 1.3, 3.8, 3.9, 1.95, w, w)
		m.Cylinder(2.5, 2.5, 1.95, .20, 1.08, 32, cSand)
		m.Dome(2.5, 2.5, 2.15, 1.15, .72, 32, cLead)
		for _, x := range []float64{.95, 4.05} {
			m.Dome(x, 2.5, 1.3, .8, .5, 24, cLead)
			for _, y := range []float64{1.3, 3.7} {
				m.Box(x-.22, y-.22, .1, x+.22, y+.22, 1.85, w, w)
			}
		}
		for x := 1.; x < 4.2; x += .4 {
			m.WinY(4.11, x, .65, 1.1, .13, cDark, true)
		}
		// Byzantine basilica phase: Ottoman minarets are deliberately absent.
		return true
	case "great_hall":
		st := styleOf(c)
		wplatform(m, cGrey, .16)
		m.SetMat(MatPlank)
		m.Box(.65, .8, .16, 4.35, 4.2, 1.55, cWoodD, cWoodD)
		for x := .7; x < 4.4; x += .32 {
			m.Cylinder(x, 4.22, .17, 1.4, .035, 6, cRed.Scale(.6))
		}
		m.CurvedHip(.35, .5, 4.65, 4.5, 1.2, .85, .22, hexc(0x585e56))
		m.Box(1.15, 1.2, 1.6, 3.85, 3.8, 2.1, st.Wood, st.Wood)
		m.CurvedHip(.65, .8, 4.35, 4.2, 2.12, .9, .18, hexc(0x585e56))
		m.Rod(v3(1.5, 2.5, 3.06), v3(3.5, 2.5, 3.06), .025, .025, 5, cGold)
		for _, x := range []float64{1.5, 3.5} {
			m.Rod(v3(x, 2.5, 3.06), v3(x, 2.5, 3.35), .055, .01, 6, cGold)
		}
		// Two roof levels; the former third stacked roof obscured the hall silhouette.
		m.Cylinder(2.5, 4.75, .08, .32, .055, 8, hexc(0x65734f))
		m.Prism(2.5, 4.75, .4, .18, .12, 8, hexc(0x65734f))
		m.Cone(2.5, 4.75, .58, .12, .16, 8, hexc(0x65734f))
		stairs52(m, 2.05, 4.2, 2.95, 4.9, .16, cGrey)
		return true
	case "observatory":
		m.SetMat(MatBrick)
		wplatform(m, cBrick.Scale(.8), .08)
		for i := 0; i < 3; i++ {
			z := .08 + float64(i)*.7
			m.Cylinder(2.5, 2.5, z, .7, 1.85-float64(i)*.08, 40, cBrick)
			roundRail52(m, 2.5, 2.5, z+.62, 1.85-float64(i)*.08, .08, cTeal)
		}
		for i := 0; i < 24; i++ {
			a := float64(i) * 2 * math.Pi / 24
			x, y := 2.5+1.70*math.Cos(a), 2.5+1.70*math.Sin(a)
			m.Rod(v3(x, y, 1.55), v3(x, y, 1.95), .035, .035, 4, cDark)
		}
		m.Box(2.1, 3.7, .08, 2.9, 4.65, 1.05, cSand, cSand)
		m.GableY(2.1, 3.7, 2.9, 4.65, 1.05, .4, .04, cTeal, cSand)
		return true
	case "roman_temple":
		// Temple of Venus and Roma: opposite cellae in a long peristyle.
		wplatform(m, cMarble, .28)
		m.SetMat(MatMarble)
		m.Box(.95, 1.55, .28, 4.05, 3.45, 1.55, cMarble, cMarble)
		for x := .6; x < 4.6; x += .32 {
			for _, y := range []float64{1.15, 3.85} {
				m.Cylinder(x, y, .28, 1.55, .065, 8, cMarble)
				m.Box(x-.09, y-.09, 1.72, x+.09, y+.09, 1.83, cMarble, cMarble)
			}
		}
		for y := 1.15; y < 3.9; y += .3 {
			for _, x := range []float64{.6, 4.45} {
				m.Cylinder(x, y, .28, 1.55, .065, 8, cMarble)
			}
		}
		m.Box(.45, 1, 1.82, 4.6, 4, 1.98, cMarble, cMarble)
		m.GableX(.45, 1, 4.6, 4, 1.98, .65, .06, cTerra, cMarble)
		m.WinX(4.06, 2.5, .35, 1.5, .4, cDark, false)
		stairs52(m, 1.9, 4.02, 3.1, 4.95, .28, cMarble)
		return true
	case "norman_cathedral":
		// Monreale: long basilica, twin western towers, patterned eastern apses.
		w := hexc(0xc7b88d)
		wplatform(m, w.Scale(.85), .12)
		m.SetMat(MatCut)
		m.Box(.65, 1.3, .12, 4.3, 3.25, 1.3, w, w)
		m.Box(.8, 1.75, 1.25, 4.2, 2.8, 1.95, w, w)
		m.GableX(.7, 1.65, 4.25, 2.9, 1.95, .45, .08, cTerra, w)
		for _, y := range []float64{1.3, 2.7} {
			m.Box(3.75, y, .12, 4.5, y+.55, 2.35, w, w)
			m.Crenel(3.75, y, 4.5, y+.55, 2.35, .08, w)
		}
		for _, y := range []float64{1.6, 2.27, 2.95} {
			m.Cylinder(.72, y, .12, 1.55, .38, 16, w)
			m.Dome(.72, y, 1.67, .4, .22, 16, cTerra)
			for _, z := range []float64{.65, 1.15} {
				m.Cylinder(.72, y, z, .045, .385, 16, w.Scale(.45))
			}
		}
		m.WinX(4.31, 2.25, .15, 1.05, .4, cDark, true)
		for x := 1.0; x < 3.5; x += .38 {
			m.WinY(3.26, x, .42, 1.02, .14, cDark, true)
		}
		// Side cloister; a square ambulatory around an open court.
		for _, b := range [][4]float64{{.8, 3.55, 3.5, 3.8}, {.8, 4.45, 3.5, 4.7}, {.8, 3.8, 1.05, 4.45}, {3.25, 3.8, 3.5, 4.45}} {
			m.Box(b[0], b[1], .55, b[2], b[3], .65, cTerra, cTerra)
			for x := b[0] + .05; x < b[2]; x += .23 {
				m.Cylinder(x, b[1]+.12, .12, .43, .025, 6, w)
			}
		}
		return true
	}
	return false
}
func roundRail52(m *Mesh, x, y, z, r, h float64, c RGB) {
	for i := 0; i < 40; i++ {
		a, b := float64(i)*2*math.Pi/40, float64(i+1)*2*math.Pi/40
		p, q := v3(x+r*math.Cos(a), y+r*math.Sin(a), z), v3(x+r*math.Cos(b), y+r*math.Sin(b), z)
		m.Rod(p, p.Add(v3(0, 0, h)), .018, .018, 4, c)
		m.Rod(p.Add(v3(0, 0, h)), q.Add(v3(0, 0, h)), .016, .016, 4, c)
	}
}
func stairs52(m *Mesh, x0, y0, x1, y1, h float64, c RGB) {
	for i := 0; i < 8; i++ {
		f := float64(i) / 8
		m.Box(x0, y0+(y1-y0)*f, 0, x1, y0+(y1-y0)*(f+1./8), h*(1-f), c, c.Scale(1.08))
	}
}
func prang52(m *Mesh, x, y, z, r, h float64, c RGB) {
	m.Box(x-r, y-r, z, x+r, y+r, z+h*.36, c, c)
	for _, sd := range []float64{-1, 1} {
		m.Box(x-r*.45, y+sd*r-r*.12, z, x+r*.45, y+sd*r+r*.12, z+h*.40, c, c)
	}
	for i := 0; i < 8; i++ {
		f := float64(i) / 8
		rr := r * []float64{1.10, 1.08, 1.03, .95, .81, .65, .44, .23}[i]
		zz := z + h*(.35+.65*f)
		m.Prism(x, y, zz, h*.085, rr, 12, c)
		m.Prism(x, y, zz, h*.02, rr*1.13, 12, c.Scale(.86))
		for j := 0; j < 8; j++ {
			a := float64(j) * math.Pi / 4
			m.Cone(x+rr*.85*math.Cos(a), y+rr*.85*math.Sin(a), zz, h*.10, r*.13, 6, c)
		}
	}
	m.Cone(x, y, z+h, r*.45, r*.15, 8, cGold.Scale(.7))
}
func thaiRoof52(m *Mesh, x0, y0, x1, y1, z, h float64) {
	m.SetMat(MatTile)
	for i := 0; i < 3; i++ {
		f := float64(i)
		xx0, xx1 := x0+f*.13, x1-f*.13
		yy0, yy1 := y0+f*.06, y1-f*.06
		zz := z + f*h*.24
		m.GableX(xx0, yy0, xx1, yy1, zz, h*.65, .10, cTerra, cGold.Scale(.65))
		for _, x := range []float64{xx0 - .1, xx1 + .1} {
			p := v3(x, (yy0+yy1)/2, zz+h*.65)
			sign := 1.
			if x < (xx0+xx1)/2 {
				sign = -1
			}
			q := p.Add(v3(sign*.07, 0, .2))
			m.Rod(p, q, .04, .025, 6, cGold)
			m.Rod(q, q.Add(v3(sign*.13, 0, .15)), .025, .004, 6, cGold)
		}
	}
}
func siamArchitecture52() {
	st := *styles["seasia"]
	st.Key, st.Name = "ayutthaya", "아유타야"
	st.Stone = hexc(0xe6d8bc)
	st.Roof = cTerra
	st.Roof2 = hexc(0x517155)
	st.Trim = cGold
	st.Cloth = hexc(0xb54832)
	st.Pants = hexc(0x754028)
	st.Helm = HelmConical
	st.StoneM = MatPlaster
	styles["ayutthaya"] = &st
	sampleKits["siam_realm"] = &sKit{wall: hexc(0xe6d8bc), wmat: MatPlaster, base: cBrick, trim: cGold, wood: cWoodD, pave: cSand, awn: hexc(0xb54832), arch: 0, roof: &eaRoofP{form: eaGable, o: .15, pitch: 1.15, sag: .24, lift: .12, liftL: .4, liftP: 2, roof: cTerra, eave: cGold, gable: cGold.Scale(.7), ridgeH: .04, mat: MatTile}, tower: towerShikhara, tallC: hexc(0xe6d8bc)}
}
func siamBuilding52(m *Mesh, k BKind, c *CivData, st *ArtStyle, pc RGB, age int) bool {
	if c.Key != "siam_realm" || k == BWonder {
		return false
	}
	return siamBuilding(m, k, st, pc, age)
}

// 既存の各建物にも実構造に対応する細部を補う。塔の数や平面を無差別に増やさない。
func wonderDetails52(m *Mesh, c *CivData) {
	r := c.Wonder.Recipe
	switch r {
	case "gothic_cathedral", "reims", "norman_cathedral", "maria_laach", "genoa", "georgian_church", "wawel":
		for x := 1.; x < 4.3; x += .4 {
			m.Rod(v3(x, 3.5, .1), v3(x, 3.1, 1.4), .05, .04, 5, cGrey)
			m.WinY(3.205, x, .5, 1.2, .09, cDark, true)
		}
		stairs52(m, 4.1, 2.1, 4.9, 2.9, .15, cGrey)
	case "hwangnyong", "fogong", "pagoda_forest", "wu_tower":
		m.SetMat(MatCut)
		stairs52(m, 2.18, 4.05, 2.82, 4.9, .28, cGrey)
	case "belem", "hassan_tower", "powder_tower", "torre_del_oro", "saxon_tower":
		for y := 1.4; y < 3.6; y += .4 {
			m.WinX(3.41, y, .4, .7, .07, cDark, true)
		}
	case "templo_mayor", "tikal", "pyramid", "ziggurat", "ziggurat_ur", "vimana", "kalasan", "shikhara":
		// 기존 계단/성소는 보존하고 앞의 접근로를 명확하게 한다.
		m.SetMat(MatCut)
		m.Box(2.15, 4.35, .02, 2.85, 4.98, .055, cSand, cSand)
	case "greek_temple", "roman_temple", "acropolis", "apadana", "persepolis":
		m.SetMat(MatMarble)
		stairs52(m, 1.75, 3.9, 3.25, 4.9, .25, cMarble)
	}
}

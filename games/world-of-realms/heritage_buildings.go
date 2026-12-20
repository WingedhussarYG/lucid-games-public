package main

// House variants are visual and deterministic. Building coordinates, collision,
// training, selection and reconstruction from a save are unchanged.
func heritageHouseVariant(g *Game, e *Ent, c *CivData) int {
	switch c.Key {
	case "georgia":
		if g.Map != nil && g.Map.HgtAt(int(e.X), int(e.Y)) >= 164 {
			return 1
		}
	case "sicily":
		return e.ID & 1
	}
	return 0
}

func heritageBuilding(m *Mesh, k BKind, c *CivData, st *ArtStyle, pc RGB, age, v int) bool {
	if c == nil {
		return false
	}
	year := c.heritageYear
	switch k {
	case BHouse:
		switch c.Key {
		case "georgia":
			if v == 1 {
				svanTower(m, .75, .86, .35, 1.43, st.Stone, cLead)
				m.Begin(1)
				m.SetMat(MatStone)
				m.Box(1.04, .7, 0, 1.65, 1.49, .46, st.Stone, st.Stone)
				door(m, wface{'y', 1.49}, 1.35, .17, 0, .32)
				m.SetMat(MatSlate)
				m.GableY(1.04, .7, 1.65, 1.49, .46, .19, .06, cLead, st.Stone)
			} else {
				m.Begin(1)
				m.SetMat(MatStone)
				m.Box(.37, .34, 0, 1.61, 1.54, .48, st.Stone, st.Stone)
				door(m, wface{'y', 1.54}, .9, .23, 0, .36)
				m.Begin(2)
				m.SetMat(MatLog)
				for i := 0; i < 5; i++ {
					d := float64(i) * .111
					z := .48 + .092*float64(i)
					m.Box(.32+d, .29+d, z, 1.66-d, 1.59-d, z+.092, st.Wood.Scale(.84), st.Wood)
				}
				m.SetMat(MatFlat)
				m.Box(.89, .84, .94, 1.09, 1.04, .947, darkDoor, darkDoor)
			}
		case "denmark":
			if year >= 1100 {
				return false
			}
			vikingHall(m, .19, .52, 1.79, 1.34, hexc(0xa68a54), hexc(0x69472d))
			m.Begin(1)
			m.SetMat(MatPlank)
			for _, x := range []float64{.4, .77, 1.22, 1.6} {
				m.Rod(v3(x, 1.54, 0), v3(x, 1.33, .48), .035, .03, 5, cWoodD)
			}
		case "bohemia":
			if year >= 1475 {
				return false
			}
			m.Begin(1)
			m.SetMat(MatPlaster)
			m.Box(.48, .2, 0, 1.47, 1.58, .64, cWhite, cWhite)
			door(m, wface{'y', 1.58}, 1, .21, 0, .4)
			m.WinX(1.47, .81, .29, .51, .18, darkDoor, false)
			m.Begin(2)
			m.SetMat(MatSlate)
			m.GableY(.48, .2, 1.47, 1.58, .64, .62, .079, hexc(0x865441), cWhite)
			m.WinY(1.58, 1, .76, .91, .14, darkDoor, false)
		case "sicily":
			lime := hexc(0xe5cc9d)
			m.Begin(1)
			flatBox(m, .31, .39, 1.57, 1.56, 0, .69, MatCut, lime, parLip, .05, RGB{})
			archDoor(m, wface{'y', 1.56}, 1.12, .19, .42)
			m.WinX(1.57, .9, .29, .51, .13, darkDoor, true)
			m.Begin(2)
			if v == 1 {
				m.SetMat(MatTile)
				m.GableX(.28, .37, 1.6, 1.59, .73, .25, .06, cTerra, lime)
			} else {
				stairD60(m, 1.56, 1.4, 0, -1, 0, .71, .92, .29, 7, lime)
			}
		default:
			return false
		}
	case BTower:
		if c.Key != "sicily" || civVariant(c, k) != bDonjon {
			return false
		}
		// Square basalt keep with corner quoins and upper twin lights.
		basalt, trim := hexc(0x78675d), hexc(0xdbc29c)
		m.Begin(1)
		m.SetMat(MatCut)
		m.Box(.21, .21, 0, 1.79, 1.79, .19, basalt, trim)
		m.Box(.34, .34, .19, 1.66, 1.66, 1.98, basalt, trim)
		for _, x := range []float64{.34, 1.57} {
			for _, y := range []float64{.34, 1.57} {
				for j := 0; j < 8; j++ {
					z := .19 + .22*float64(j)
					m.Box(x-.019, y-.019, z, x+.107, y+.107, z+.209, trim, trim)
				}
			}
		}
		m.Begin(2)
		for _, w := range []wallA60{wxA60(m, 1.66), wyA60(m, 1.66)} {
			for _, u := range []float64{.72, 1.28} {
				w.biforaA60(trim, darkDoor, u, 1.28, 1.71, .25, 2, false)
			}
			w.rect(trim, .32, 1.68, 1.86, 1.92)
		}
		m.Crenel(.34, .34, 1.66, 1.66, 1.98, .124, trim)
		archDoor(m, wface{'y', 1.66}, 1, .31, .77)
		m.Flag(.61, .59, 1.98, .67, pc)
	case BCastle:
		switch c.Key {
		case "heptarchy", "rusnorse":
			wood := hexc(0x785132)
			m.Begin(0)
			m.SetMat(MatGround)
			taperH60(m, .08, .08, 3.92, 3.92, 0, .29, .31, cMud, hexc(0x999050))
			p := len(m.Parts)
			m.Begin(1)
			eaFenceRect(m, 3, .45, .45, 3.55, 3.55, .79, .11, .68, wood, RGB{}, false)
			for _, x := range []float64{.58, 3.42, 1.5, 2.5} {
				woodTower(m, x, 3.36, .19, 1.07, wood, wood.Scale(.66))
			}
			if c.Key == "rusnorse" {
				m.Begin(1)
				m.SetMat(MatLog)
				m.Box(.95, .82, 0, 2.91, 2.29, .85, wood, wood)
				m.Begin(2)
				m.SetMat(MatPlank)
				m.GableX(.95, .82, 2.91, 2.29, .85, .76, .14, cWoodD, wood)
				for i := 0; i < 7; i++ {
					m.Rod(v3(.91, 2.3, .093*float64(i)+.08), v3(2.96, 2.3, .093*float64(i)+.08), .046, .046, 5, wood)
				}
				door(m, wface{'y', 2.35}, 1.96, .34, 0, .58)
			} else {
				vikingHall(m, .86, .91, 3.14, 2.34, hexc(0xb79753), wood)
				m.Begin(1)
				m.SetMat(MatPlank)
				m.Box(1.47, 3.26, .87, 2.53, 3.52, 1.04, wood, wood)
			}
			liftParts(m, p, 0, 0, .29)
			m.Begin(1)
			m.SetMat(MatGround)
			stairD60(m, 2, 3.52, 0, 1, 0, .29, .46, .61, 4, cMud)
			flagAt(m, 1.51, 3.31, 2.1, pc)
		case "hindsultan":
			// Retain the predecessor's rubble fort in early campaigns.
			if year > 0 && year < 1565 || year == 0 && age < 3 {
				return false
			}
			red := hexc(0xa84430)
			f := rev57FortKit{m: m, st: st, mat: MatCut, wall: red, roof: red}
			f.rect(.38, .38, 3.62, 3.62, 0, .94, .25)
			for _, x := range []float64{.48, 3.52} {
				for _, y := range []float64{.48, 3.52} {
					f.tower(x, y, 0, 1.15, .34, true, false)
				}
			}
			for _, x := range []float64{1.24, 2.76} {
				f.tower(x, 3.38, 0, 1.6, .37, true, false)
				chhatri(m, st, x, 3.38, 1.72, .27)
			}
			f.block(1.53, 3.11, 2.47, 3.62, 0, 1.52)
			pishtaq(m, wface{'y', 3.62}, 2, .91, 1.46, marble, red)
			pointedArch(m, wface{'y', 3.69}, 2, 0, .46, 1.06, darkDoor)
			f.hall(.97, .82, 2.98, 1.92, 0, 1.08, .17, MatCut)
			f.columns(1, 2, 2.95, 0, 1.02, 6, marble)
			flagAt(m, 1.22, 3.38, 2.44, pc)
		case "rajput":
			if year == 0 || year >= 1448 {
				return false
			}
			return rajputBuilding(m, k, st, pc, false)
		case "tamil", "daiviet":
			if c.Key == "tamil" && year >= 1300 || c.Key == "daiviet" && (year == 0 || year >= 1397) {
				return false
			}
			earth, wood := hexc(0xad8052), hexc(0x6b462e)
			m.Begin(0)
			m.SetMat(MatGround)
			taperH60(m, .07, .07, 3.93, 3.93, 0, .27, .24, earth, earth.Scale(1.11))
			m.Begin(1)
			p := len(m.Parts)
			m.Begin(1)
			if c.Key == "daiviet" {
				eaFenceRect(m, 3, .38, .38, 3.62, 3.62, .58, .09, .83, wood, RGB{}, false)
				for _, x := range []float64{1.49, 2.51} {
					woodTower(m, x, 3.49, .14, .86, wood, cLead)
				}
				m.Begin(2)
				m.SetMat(MatTile)
				m.CurvedHip(1.33, 3.2, 2.67, 3.69, 1.08, .33, .12, cLead)
				m.SetMat(MatPlank)
				m.Box(.86, .84, 0, 3.1, 2.11, .67, wood, wood)
				m.SetMat(MatTile)
				m.CurvedHip(.86, .84, 3.1, 2.11, .67, .46, .19, cLead)
			} else {
				wallLoop(m, .33, .33, 3.67, 3.67, .62, .18, MatBrick, cBrick, parSquare, .06, .28, .82, .65, 0, RGB{}, .84)
				for _, x := range []float64{1.45, 2.55} {
					m.Box(x-.11, 3.4, 0, x+.11, 3.8, .99, earth, earth)
				}
				m.Box(1.33, 3.39, .92, 2.67, 3.81, 1.09, cSand, cSand)
				m.SetMat(MatTile)
				m.Hip(1.28, 3.32, 2.72, 3.84, 1.09, .24, .04, .64, cTerra)
				m.SetMat(MatCut)
				m.Box(.93, .91, 0, 3.07, 1.79, .94, cSand, cSand)
				for i := 0; i < 7; i++ {
					m.Cylinder(1+.33*float64(i), 2.12, 0, .87, .06, 6, cSand)
				}
				m.SetMat(MatTile)
				m.Hip(.84, .83, 3.16, 2.28, .92, .42, .09, .64, cTerra)
			}
			liftParts(m, p, 0, 0, .27)
			m.Begin(1)
			stairD60(m, 2, 3.58, 0, 1, 0, .27, .4, .85, 4, earth)
			flagAt(m, 3.48, .43, 1.65, pc)
		default:
			return false
		}
	case BTownCenter, BMonastery:
		if c.Key == "caliphate" && year != 0 && year < 1472 {
			stone := hexc(0xe7d3a0)
			size := float64(bdefs[k].Size)
			pave(m, .13, .13, size-.13, size-.13, stone.Scale(.81))
			meBox(m, .36, .42, size-.63, size-.91, .81, MatCut, stone, parLip, 1)
			m.Begin(2)
			domeP(m, size*.44, size*.4, .87, .48, .11, 0, stone.Scale(.89), stone, false)
			if k == BTownCenter {
				pishtaq(m, wface{'y', size - .91}, 1.62, .86, 1.24, stone, darkDoor)
				flagAt(m, 3.65, .4, 1.24, pc)
			}
			minaretRound(m, size-.4, size-.48, 1.47, .18, 1, 1, stone, stone, false)
			return true
		}
		if k != BMonastery {
			return false
		}
		switch c.Key {
		case "norse":
			if year == 0 || year >= 1000 {
				return false
			}
			wood, gilt := hexc(0x654434), hexc(0xc2934c)
			pave(m, .14, .14, 2.86, 2.86, hexc(0x998858))
			vikingHall(m, .39, .43, 2.66, 1.6, hexc(0x9e8749), wood)
			m.Begin(2)
			m.SetMat(MatLog)
			for _, x := range []float64{.57, 2.45} {
				m.Cylinder(x, 2.13, 0, 1.12, .085, 8, wood)
				for _, z := range []float64{.42, .88, 1.08} {
					m.Cylinder(x, 2.13, z, .049, .1, 8, gilt)
				}
				m.Ellipsoid(v3(x, 2.13, 1.08), v3(x, 2.13, 1.37), .11, 8, wood)
			}
			m.SetMat(MatStone)
			m.Box(1.14, 2.04, 0, 1.84, 2.42, .19, st.Stone, st.Stone)
			m.Box(1.08, 1.99, .19, 1.9, 2.47, .26, st.Stone, st.Stone)
			m.SetMat(MatMetal)
			m.Frustum(1.49, 2.2, .26, .11, .077, .14, 10, gilt)
		case "timurid":
			blue := hexc(0x1969a1)
			pave(m, .15, .15, 2.85, 2.85, cSand)
			meBox(m, .55, .22, 2.42, 1.73, .83, MatBrick, cBrick, parLip, 0)
			m.Begin(2)
			domeP(m, 1.48, .96, .87, .66, .23, 1, cTeal, blue, true)
			m.Begin(3)
			m.SetMat(MatBrick)
			m.Box(.79, 2.01, 0, 2.21, 2.4, 1.69, cBrick, blue)
			pishtaq(m, wface{'y', 2.4}, 1.5, 1.36, 1.73, blue, hexc(0xa5c9c6))
			pointedArch(m, wface{'y', 2.47}, 1.5, 0, .69, 1.26, darkDoor)
			for _, x := range []float64{.89, 2.11} {
				for i := 0; i < 10; i++ {
					z := .07 + .155*float64(i)
					m.WinY(2.47, x, z, z+.092, .08, cTeal, false)
				}
			}
		case "bengal":
			if year >= 1200 || year == 0 && age >= 3 {
				return false
			}
			pave(m, .14, .14, 2.86, 2.86, cSand)
			m.Begin(1)
			m.SetMat(MatBrick)
			for i := 0; i < 7; i++ {
				u := .27 + .352*float64(i)
				for _, y := range []float64{.21, 2.44} {
					if y > 2 && i == 3 {
						continue
					}
					m.Box(u, y, 0, u+.341, y+.34, .4, cBrick, cBrick.Scale(1.14))
					m.WinY(y+.34, u+.17, 0, .27, .12, darkDoor, false)
				}
				if i > 0 && i < 6 {
					for _, x := range []float64{.25, 2.39} {
						m.Box(x, u, 0, x+.34, u+.342, .4, cBrick, cBrick.Scale(1.14))
					}
				}
			}
			m.Begin(2)
			for i := 0; i < 3; i++ {
				d := .49 - .093*float64(i)
				z := .14 * float64(i)
				m.Box(1.5-d, 1.26, z, 1.5+d, 1.74, z+.14, cBrick, cSand)
				m.Box(1.26, 1.5-d, z, 1.74, 1.5+d, z+.145, cBrick, cSand)
			}
		case "manden":
			if year == 0 || year >= 1300 {
				return false
			}
			pave(m, .15, .15, 2.85, 2.85, cSand)
			flatBox(m, .31, .38, 2.64, 1.47, 0, .6, MatMud, cMud, parLip, .055, RGB{})
			for i := 0; i < 7; i++ {
				x := .45 + .34*float64(i)
				m.Rod(v3(x, 1.44, .5), v3(x, 1.68, .5), .033, .033, 5, cWoodD)
				if i%2 == 1 {
					door(m, wface{'y', 1.47}, x, .19, 0, .41)
				}
			}
			eaFenceRect(m, 2, .26, .32, 2.72, 2.75, .29, .12, .73, cMud, cMud, false)
		default:
			return false
		}
	default:
		return false
	}
	return true
}

// Raised bodies, forked horns and a long arched neck distinguish the bull
// from the dragon. Use the same outlines on the gate and the sacred precinct.
func glazedBeast(m *Mesh, x, y, z, w, s float64, dragon bool, col RGB) {
	point := func(u, h float64) V3 { return v3(x+s*w*u, y, z+w*h) }
	strip := func(u, v, a, b, t float64) {
		m.Face(col, point(u-t, v), point(u+t, v), point(a+t, b), point(a-t, b))
	}
	m.Face(col, point(-.32, .47), point(-.18, .52), point(.24, .47), point(.22, .21), point(-.26, .24))
	for _, u := range []float64{-.24, .17} {
		strip(u, .27, u-.1, .02, .03)
		strip(u+.08, .28, u+.11, .05, .027)
	}
	strip(-.28, .45, -.45, .28, .019)
	if dragon {
		strip(.17, .4, .28, .69, .048)
		strip(.28, .69, .38, .51, .038)
		strip(-.45, .28, -.48, .55, .019)
		m.Face(col, point(.29, .57), point(.49, .59), point(.45, .47), point(.33, .46))
	} else {
		m.Face(col, point(.14, .44), point(.29, .53), point(.47, .35), point(.43, .26), point(.24, .29))
		strip(.28, .48, .18, .67, .019)
		strip(.32, .48, .46, .63, .021)
	}
}

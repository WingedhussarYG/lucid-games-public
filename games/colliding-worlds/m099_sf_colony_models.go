package main

import "math"

var colonyModelKinds = [cbCount]BKind{
	cbHome: BHouse, cbFarm: BFarm, cbMine: BMining, cbFactory: BSiege,
	cbMarket: BMarket, cbPower: BPowerGen, cbWater: BMill,
	cbClinic: BMonastery, cbSchool: BUniversity, cbPolice: BTower,
	cbPark: BNursery, cbWarehouse: BLumber, cbSpaceport: BAirbase,
	cbResearch: BTech, cbBarracks: BBarracks, cbDefense: BCastle,
	cbTransit: BStable, cbRecycle: BBlacksmith, cbMegaTower: BHouse,
	cbArcology: BWonder, cbFusion: BPowerGen, cbWorldFair: BWonder,
	cbOrbitalLift: BAirbase,
}

func colonyFitMesh(m *Mesh, width, height float64) *Mesh {
	lo, hi := v3(math.Inf(1), math.Inf(1), math.Inf(1)), v3(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for _, part := range m.Parts {
		for _, face := range part.F {
			for _, p := range face.P {
				lo.X, lo.Y, lo.Z = math.Min(lo.X, p.X), math.Min(lo.Y, p.Y), math.Min(lo.Z, p.Z)
				hi.X, hi.Y, hi.Z = math.Max(hi.X, p.X), math.Max(hi.Y, p.Y), math.Max(hi.Z, p.Z)
			}
		}
	}
	if math.IsInf(lo.X, 0) {
		return m
	}
	s := width / math.Max(.01, math.Max(hi.X-lo.X, hi.Y-lo.Y))
	zs := s
	if height > 0 {
		zs = height / math.Max(.01, hi.Z-lo.Z)
	}
	cx, cy := (lo.X+hi.X)*.5, (lo.Y+hi.Y)*.5
	m.Transform(func(p V3) V3 { return v3((p.X-cx)*s, (p.Y-cy)*s, (p.Z-lo.Z)*zs) })
	return m
}

func colonyModelPlanet(civ *CivData, env string) *Planet {
	p := Planet{Spire: spSleek, Tower: hexc(0x697d8b), Lights: hexc(0x67dfec)}
	if src := sfPlanetByKey[env]; src != nil {
		p = *src
	}
	if f := sfOf(civ); f != nil {
		p.Tower, p.Lights = f.Pal.Main, f.Pal.Glow
		switch f.Franchise {
		case "exu":
			p.Spire = spGothic
		case "ith", "stp", "ffr":
			p.Spire = spSleek
		default:
			p.Spire = spBlock
		}
	}
	return &p
}

func colonyBuildingMesh(civ *CivData, pc RGB, env string, kind, level int) *Mesh {
	m := publicCityForm(civ, pc, env, kind, level)
	return bldV1Apply(publicFitStructure(m, civ, kind, 'c', level == 2), civ, "city", kind)
}

func publicCityForm(civ *CivData, pc RGB, env string, kind, level int) *Mesh {
	level = clampi(level, 1, 3)
	kind = clampi(kind, cbHome, cbCount-1)
	if kind >= cbPart && kind != cbHarbor {
		return r24cWideMesh(civ, pc, env, kind)
	}
	if qfCityFaction(civ) != nil {
		return fantasyCityBuildingMesh(civ, pc, env, kind, level)
	}
	p := colonyModelPlanet(civ, env)
	if kind == cbPark {
		m := NewMesh()
		m.SetMat(MatFerro)
		m.Box(-.44, -.44, 0, .44, .44, .025, hexc(0x526b66), hexc(0x668e75))
		for i, pos := range []V3{v3(-.2, -.15, .03), v3(.22, .12, .03), v3(-.13, .24, .03)} {
			tree := colonyFitMesh(sfPlantMesh(p.Plant, p.PlantA, p.PlantB, i), .25, .35+.12*float64(level))
			tree.Transform(func(v V3) V3 { return v.Add(pos) })
			m.Append(tree)
		}
		m.ZBuf = true
		return m
	}
	m := colonyFitMesh(buildingMesh(colonyModelKinds[kind], civ, pc, level-1), .86, 0)

	if kind == cbHome && level > 1 {
		m.Transform(func(v V3) V3 { return v.Mul(.72).Add(v3(.14, .14, 0)) })
		tower := colonyFitMesh(sfSpireMesh(p, 2, 4+level, level%3), .53, .65+.38*float64(level))
		tower.Transform(func(v V3) V3 { return v.Add(v3(-.17, -.17, 0)) })
		m.Append(tower)
	}
	switch kind {
	case cbMegaTower:
		m.Transform(func(v V3) V3 { return v.Mul(.85).Add(v3(.1, .1, 0)) })
		tower := colonyFitMesh(sfSpireMesh(p, 3, 7+min(2, level-1), level%3), .66, 1.8+.35*float64(level))
		tower.Transform(func(v V3) V3 { return v.Add(v3(-.11, -.11, 0)) })
		m.Append(tower)
	case cbArcology:
		m = colonyFitMesh(m, .91, 1.05+.22*float64(level))
		m.Begin(20)
		m.SetMat(MatGlass)
		m.Dome(0, 0, .28, .48, .22, 10, p.Lights.Mix(hexc(0x4a766c), .65))
	case cbFusion:
		m = colonyFitMesh(m, .82, 1.1)
		m.Begin(30)
		m.SetMat(MatMetal)
		m.Torus(v3(0, 0, .8), v3(0, 0, 1), .38, .032, 12, 4, p.Lights)
	case cbWorldFair:
		m = colonyFitMesh(m, .83, 1.2)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			m.Begin(30 + i)
			m.Flag(math.Cos(a)*.35, math.Sin(a)*.35, 0, .66, pc)
		}
	case cbOrbitalLift:
		m = colonyFitMesh(m, .92, .45)
		tower := colonyFitMesh(sfSpireMesh(p, 2, 8, 1), .28, 2.65)
		m.Append(tower)
		m.Begin(40)
		m.Rod(v3(0, 0, 2.5), v3(0, 0, 4.0), .018, .006, 4, p.Lights)
		m.Torus(v3(0, 0, 2.4), v3(0, 0, 1), .25, .025, 10, 4, p.Lights)
	case cbClinic:
		m.Begin(30)
		m.Glow(hexc(0x81f4cd), v3(-.1, .35, .35), v3(.1, .35, .35), v3(.1, .35, .43), v3(-.1, .35, .43))
		m.Glow(hexc(0x81f4cd), v3(-.04, .351, .29), v3(.04, .351, .29), v3(.04, .351, .49), v3(-.04, .351, .49))
	}
	m.ZBuf = true
	return m
}

func colonyTrafficMesh(civ *CivData, pc RGB, air bool, dir int) *Mesh {
	f := sfOf(civ)
	var ud *UnitData
	if f != nil {
		for _, role := range []Role{RTrader, RLightVeh, RScout} {
			if air {
				role = RAirTrans
			}
			for _, su := range f.Units {
				if su.Role == role && su.U != nil {
					ud = su.U
					break
				}
			}
			if ud != nil {
				break
			}
		}
		if ud == nil && air {
			for _, su := range f.Units {
				if su.U != nil && su.U.Fly {
					ud = su.U
					break
				}
			}
		}
	}
	if ud == nil {
		ud = GD.Units[83]
	}
	m := unitMesh(ud, civ, pc, float64(dir)*math.Pi/2, 0, 0)
	if air {
		return colonyFitMesh(m, .62, .21)
	}
	return colonyFitMesh(m, .29, .12)
}

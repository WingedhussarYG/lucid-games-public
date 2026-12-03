package main

import (
	"math"
)

func pvInitBM() {
	pvBldMesh["sn_league"] = snBuilding
	pvBldMesh["sn_rebels"] = snBuilding
	pvBldMesh["fwc_iron"] = mavaBuilding
	pvBldMesh["fwc_atlantica"] = mavaBuilding
	pvBldMesh["fwc_cavern"] = mavaBuilding
	pvBldMesh["fwc_north"] = mavaBuilding
	pvBldMesh["fwc_aurelian"] = fwgBuilding
	pvBldMesh["fwc_veinguard"] = fwgBuilding
	pvBldMesh["fwc_transylvania"] = fwgBuilding
	pvBldMesh["krasia"] = exuUAKrsShrine
	pvBldMesh["barbarians"] = exuUABrbShrine
	pvBldMesh["fhb_sect"] = fwdBuilding
	pvBldMesh["fhb_cults"] = fwdBuilding
	pvBldMesh["fhb_horned"] = fwdBuilding
	pvBldMesh["fhb_romulia"] = fhboBuildingMesh
	pvBldMesh["fhb_seonhwan"] = fhboBuildingMesh
	pvBldMesh["fhb_silien"] = fhboBuildingMesh
	pvBldMesh["fhb_wasteland"] = fhbwBuildingMesh
	pvBldMesh["fhb_deep"] = fhbwBuildingMesh
	pvBldMesh["fhb_orius"] = fhbwBuildingMesh
}

func pvInit011() {
	pvStyleMesh["bdac_iloin"] = bdaIloBld
}

func pvInit016() {
	pvStyleMesh["ryp_capasia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		return rypBld(m, k, c, 0)
	}
	pvStyleMesh["ryp_velokia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		return rypBld(m, k, c, 1)
	}
	pvStyleMesh["ryp_eva"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		return rypBld(m, k, c, 2)
	}
}

func pvInit019() {
	for _, key := range []string{"fwc_iron", "fwc_atlantica", "fwc_cavern", "fwc_north"} {
		pvHDWall[key] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
			if mask == 0 {
				mask = 1 | 4
			}
			m := NewMesh()
			b := fleStyle(sfBCtx(f, BWall, pc, sfWallAge, mask))
			fleWall(m, b, mask, fort)
			return m
		}
		pvHDGate[key] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
			m := NewMesh()
			b := fleStyle(sfBCtx(f, BGate, pc, sfWallAge, 0))
			fleGate(m, b, axis, open, fort)
			return m
		}
	}
}

func pvInit020() {
	for _, key := range []string{"fwc_aurelian", "fwc_veinguard", "fwc_transylvania"} {
		pvHDWall[key] = flgWallMesh
		pvHDGate[key] = flgGateMesh
	}
}

func pvInit029() {
	for _, key := range fwdFactions3 {
		k := key
		pvHDWall[k] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
			if mask == 0 {
				mask = 1 | 4
			}
			v := mask
			if fort {
				v |= vFort
			}
			m := NewMesh()
			fwdWall(m, sfBCtx(f, BWall, pc, pw3WallAge(), v))
			return m
		}
		pvHDGate[k] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
			v := 0
			if axis == 1 {
				v |= vGateY
			}
			if open {
				v |= vGateOpen
			}
			if fort {
				v |= vGateFort
			}
			m := NewMesh()
			fwdGate(m, sfBCtx(f, BGate, pc, pw3WallAge(), v))
			return m
		}
	}
}

func pvInit030() {
	for _, k := range fwoFactions {
		fwoBldDone[k] = map[BKind]bool{}
		pvHDBld[k] = fwoBuilding
	}
}

func pvInit031() {
	for _, k := range fwoFactions {
		pvHDWall[k] = fwoWall
		pvHDGate[k] = fwoGate
		for _, bk := range []BKind{BWall, BGate, BPalisade, BPalGate} {
			fwoBldDone[k][bk] = true
		}
	}
}

func pvInit040() {
	for _, k := range []string{"fhb_wasteland", "fhb_deep", "fhb_orius"} {
		pvHDWall[k] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
			if mask == 0 {
				mask = 5
			}
			m := NewMesh()
			m.ZBuf = true
			age := pw3WallAge()
			b := fwwNewB(m, sfBCtx(f, BWall, pc, age, 0))
			st := pw3StyFor(f.Key, pc, b.glow)
			h := 0.85
			if fort {
				h = 1.1
			}
			for d := 0; d < 8; d++ {
				if mask&(1<<d) == 0 {
					continue
				}
				ax, ay := float64(dirs8[d][0])*0.5, float64(dirs8[d][1])*0.5
				l := math.Hypot(ax, ay)
				dir := v3(ax/l, ay/l, 0)
				fr := Frame{v3(0.5, 0.5, 0).Add(dir.Mul(l / 2)), dir, v3(-dir.Y, dir.X, 0), v3(0, 0, 1)}
				b.wallSeg(fr, l/2+0.01, h, d, fort)
				b.wallSeg2(fr, l/2+0.01, h, d, fort)
				b.pwWallSeg3(fr, l/2+0.01, h, d, fort)
				pw3WallGrow(m, st, fr.P(-l/2+0.2, 0, 0), fr.P(l/2, 0, 0), h, 0.18, age)
			}
			b.wallPost(0.5, 0.5, h)
			pw3PostGrow(m, st, v3(0.5, 0.5, 0), 0.21, h+0.1, age)
			return m
		}
		pvHDGate[k] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
			m := NewMesh()
			m.ZBuf = true
			age := pw3WallAge()
			b := fwwNewB(m, sfBCtx(f, BGate, pc, age, 0))
			L := float64(gateLen(BGate))
			h := 1.2
			if fort {
				h = 1.45
			}
			fr := Frame{v3(0, 0.5, 0), v3(1, 0, 0), v3(0, 1, 0), v3(0, 0, 1)}
			if axis == 1 {
				fr = Frame{v3(0.5, 0, 0), v3(0, 1, 0), v3(-1, 0, 0), v3(0, 0, 1)}
			}
			b.gateAt(fr, L, h, open)
			b.gate2(fr, L, h)
			b.pwGate3(fr, L, h)
			pw3GateGrow(m, pw3StyFor(f.Key, pc, b.glow), fr, L, h, 0.38, age)
			return m
		}
	}
}

func pvInit052() {
	for _, d := range []struct {
		key, name, en, style, desc string
		main, sec, glow            uint32
		build                      func(*SFFaction)
	}{{"sn_league", "", "", "", "", 0, 0, 0, nil}, {"sn_rebels", "", "", "", "", 0, 0, 0, nil}} {
		pvHDBld[d.key] = snBuilding
		pvHDWall[d.key] = snWall
		pvHDGate[d.key] = snGate
	}
}

func pvInit064() {
	pvStyleMesh["ffr_columbia"] = ithStyle(hwuBld)
}

func pvInit066() {
	arbAdd("obsidianguild", arbBSHQ, BTownCenter)
	arbAdd("obsidianguild", arbBSMech, BStable)
	arbAdd("obsidianguild", arbBSWar, BBlacksmith)
	arbAdd("obsidianguild", arbBSHeavy, BSiege)
	arbAdd("obsidianguild", arbBSAir, BAirbase)
	arbAdd("obsidianguild", arbBSHeavyTurret, BDefVeh)
	arbAdd("obsidianguild", arbBSOre, BMining)
	arbAdd("obsidianguild", arbBSFood, BMill)
}

func pvInit072() {
	arbAdd("bronzex", arbZHouse, BHouse)
	arbAdd("bronzex", arbZBarracks, BBarracks)
	arbAdd("bronzex", arbZWar, BBlacksmith)
	arbAdd("bronzex", arbZHeavy, BSiege)
	arbAdd("bronzex", arbZAir, BAirbase)
	arbAdd("bronzex", arbZFood, BMill)
}

func pvInit076() {
	ardReg("columbia", BCastle, ardUArmory)
	ardReg("columbia", BNursery, ardUPen)
	ardReg("columbia", BSpecA, ardUDropBase)
	ardReg("ironcohort", BCastle, ardWRelay)
}

func pvInit077() {
	ardReg("guard", BLumber, ardWYard)
	ardReg("guard", BMill, ardWGranary)
	for _, k := range []string{"ironcohort", "krasia", "guard", "eltha"} {
		ardReg(k, BNursery, ardWGrox)
	}
	ardReg("guard", BCastle, ardWRegiment)
	ardReg("eltha", BSiege, ardWSTankGate)
}

func pvInit078() {
	ardReg("columbia", BLumber, ardUHeavyPad)
	ardReg("columbia", BDock, ardUShipyard)
	ardReg("columbia", BStable, ardUVehicleDepot)
	ardReg("columbia", BSiege, ardUAssembly)
	ardReg("columbia", BBlacksmith, ardUFieldArmory)
}

func pvInit079() {
	for _, k := range []string{"ironcohort", "krasia", "eltha"} {
		ardReg(k, BLumber, ardWYard)
		ardReg(k, BMill, ardWGranary)
	}
	ardReg("eltha", BMining, ardWListenTower)
	for _, k := range []string{"ironcohort", "krasia", "guard", "eltha"} {
		ardReg(k, BMarket, ardWDepot)
	}
}

func pvInit080() {
	ardReg("ironcohort", BStable, ardWForgeTemple)
	ardReg("krasia", BStable, ardWForgeTemple)
	ardReg("ironcohort", BBlacksmith, ardWArsenal)
	ardReg("ironcohort", BSpecA, ardWHeavyCult)
	ardReg("krasia", BCastle, ardWTribunal)
	ardReg("guard", BSiege, ardWTankBays)
	ardReg("eltha", BStable, ardWSManufactorum)
	ardReg("eltha", BBlacksmith, ardWCloister)
	ardReg("eltha", BMonastery, ardWTriptych)
	ardReg("eltha", BUniversity, ardWReliquary)
	ardReg("eltha", BSpecA, ardWHereticus)
}

func pvInit081() {
	pvHDBld["iloin"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hccIloYard(m, c)
			return true
		case BBarracks:
			hccIloBarracks(m, c)
			return true
		}
		return false
	}
}

func pvInit084() {
	pvHDBld["capasia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hdnCapYard(m, c)
			return true
		case BBarracks:
			hdnCapBarracks(m, c)
			return true
		}
		return false
	}
	pvHDBld["velokia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hdnHkYard(m, c)
			return true
		case BBarracks:
			hdnHkBarracks(m, c)
			return true
		}
		return false
	}
	pvHDBld["eva"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hdnCorBase(m, c)
			return true
		case BArchery:
			hdnCorSardBarracks(m, c)
			return true
		case BCastle:
			hdnCorPalace(m, c)
			return true
		}
		return false
	}
}

func pvInit088() {
	pvHDBld["columbia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hhlFirebase(m, c)
			return true
		case BBarracks:
			hhlUBarracks(m, c)
			return true
		}
		return false
	}
}

func pvInit093() {
	hs2RegBrz()
}

func pvInit094() {
	pvHDBld["obsidianguild"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hs3BSHQ(m, c)
			return true
		case BBarracks:
			hs3BSBarracks(m, c)
			return true
		}
		return false
	}
}

func pvInit096() {
	pvHDBld["remnant"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hs3IRHQ(m, c)
			return true
		case BBarracks:
			hs3IRBarracks(m, c)
			return true
		}
		return false
	}
}

func pvInit097() {
	pvHDBld["reconcorps"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hs3NRHQ(m, c)
			return true
		case BBarracks:
			hs3NRBarracks(m, c)
			return true
		}
		return false
	}
}

func pvInit098() {
	pvHDBld["resistance"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hs3ResHQ(m, c)
			return true
		case BBarracks:
			hs3ResBarracks(m, c)
			return true
		}
		return false
	}
}

func pvInit101() {
	pvHDBld["barbarians"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BTownCenter:
			hwcBrbFort(m, c)
			return true
		case BBarracks:
			hwcBoyzHut(m, c)
			return true
		}
		return false
	}
}

func pvInit102() {
	pvHDBld["ironcohort"] = hwiMarBld
	pvHDBld["eltha"] = hwiSisBld
	pvHDBld["krasia"] = hwiKrsBld
	pvHDBld["guard"] = hwiGuardBld
}

func pvInit110() {
	for _, key := range []string{"capasia", "velokia", "eva"} {
		prev := pvHDBld[key]
		pvHDBld[key] = func(m *Mesh, k BKind, c *SFBCtx) bool {
			if prev != nil && prev(m, k, c) {
				return true
			}
			if fn := xduBlds[k]; fn != nil {
				fn(m, c)
				return m.ZBuf
			}
			return false
		}
	}
}

func pvInit117() {
	for key, k := range map[string]int{"capasia": xduAtr, "velokia": xduHk, "eva": xduCor} {
		k := k
		pvHDWall[key] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
			if mask == 0 {
				mask = 5
			}
			m := NewMesh()
			xduWall(m, pc, mask, fort, k)
			return m
		}
		pvHDGate[key] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
			m := NewMesh()
			xduGate(m, pc, axis, open, fort, k)
			return m
		}
	}
}

func pvInit120() {
	prev := pvHDBld["iloin"]
	pvHDBld["iloin"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		if fn := xgnIloBlds[k]; fn != nil {
			fn(m, c)
			return true
		}
		return prev != nil && prev(m, k, c)
	}
}

func pvInit136() {
	for k, fn := range xgnHDWall {
		w := fn
		pvHDWall[k] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
			if mask == 0 {
				mask = 5
			}
			m := NewMesh()
			m.Edges = true
			w(m, pc, mask, fort)
			return m
		}
	}
	for k, fn := range xgnHDGate {
		g := fn
		pvHDGate[k] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
			m := NewMesh()
			m.Edges = true
			g(m, pc, axis, open, fort)
			return m
		}
	}
}

func pvInit151() {
	prev := pvHDBld["columbia"]
	pvHDBld["columbia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BHouse:
			xhuUGenerator(m, c)
		case BMining:
			xhuUSupplyPad(m, c, false)
		case BLumber:
			xhuUSupplyPad(m, c, true)
		case BMill:
			xhuUFoodDepot(m, c)
		case BFarm:
			xhuUFarm(m, c)
		case BDock:
			xhuUDock(m, c)
		case BStable:
			xhuUGarage(m, c, false)
		case BSiege:
			xhuUGarage(m, c, true)
		case BAirbase:
			xhuUAirPad(m, c)
		case BTech:
			xhuUReactor(m, c)
		default:
			return prev != nil && prev(m, k, c)
		}
		return true
	}
}

func pvInit152() {
	prev := pvHDBld["columbia"]
	pvHDBld["columbia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		if ardBld(m, k, c) {
			return true
		}
		switch k {
		case BBlacksmith:
			xhuUFieldArmory(m, c)
		case BMarket:
			xhuUSpaceport(m, c)
		case BMonastery:
			xhuURelicLab(m, c)
		case BUniversity:
			xhuULab(m, c)
		case BCastle:
			xhuUArmory(m, c)
		case BTower:
			xhuUWatchTower(m, c)
		case BWonder:
			xhuUGroundMAC(m, c)
		case BNursery:
			xhuUPen(m, c)
		case BDefInf:
			xhuUTurret(m, c, 0)
		case BDefVeh:
			xhuUTurret(m, c, 1)
		case BDefAir:
			xhuUTurret(m, c, 2)
		case BSpecA:
			xhuUSpecOps(m, c)
		case BSpecB:
			xhuUUplink(m, c)
		default:
			return prev != nil && prev(m, k, c)
		}
		return true
	}
}

func pvInit157() {
	pvHDWall["columbia"] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
		m := NewMesh()
		xhuUWallHD(m, pc, xhuWallMask(mask), fort)
		return m
	}
	pvHDGate["columbia"] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
		m := NewMesh()
		xhuUGateHD(m, pc, axis, open, fort)
		return m
	}
}

func pvInit175() {
	for key, k := range xsaFactions {
		key, k := key, k
		prev := pvHDBld[key]
		pvHDBld[key] = func(m *Mesh, b BKind, c *SFBCtx) bool {
			if xsaBld(m, b, c, k) {
				return true
			}
			return prev != nil && prev(m, b, c)
		}
	}
}

func pvInit176() {
	for key, k := range xsaFactions {
		k := k
		pvHDWall[key] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
			return xsaWallMesh(f, pc, mask, fort, k)
		}
		pvHDGate[key] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
			return xsaGateMesh(f, pc, axis, open, fort, k)
		}
	}
}

func pvInit178() {
	for _, key := range []string{"reconcorps", "resistance"} {
		prev := pvHDBld[key]
		pvHDBld[key] = func(m *Mesh, k BKind, c *SFBCtx) bool {
			if prev != nil && prev(m, k, c) {
				return true
			}
			return xsbBld(m, k, c)
		}
	}
}

func pvInit179() {
	for _, k := range []string{"reconcorps", "resistance"} {
		pvHDWall[k] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
			if mask == 0 {
				mask = 5
			}
			return xsbWallMesh(xsbStyle(f.Key), pc, mask, fort)
		}
		pvHDGate[k] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
			return xsbGateMesh(xsbStyle(f.Key), pc, axis, open, fort)
		}
	}
}

func pvInit203() {
	prev := pvHDBld["obsidianguild"]
	pvHDBld["obsidianguild"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BHouse:
			xseBHouse(m, c)
		case BLumber:
			xseBCarbon(m, c)
		case BMining:
			xseBOre(m, c)
		case BMill:
			xseBFood(m, c)
		case BFarm:
			xseBFarm(m, c)
		case BDock:
			xseBDock(m, c)
		case BStable:
			xseBMech(m, c)
		case BBlacksmith:
			xseBWar(m, c)
		case BMarket:
			xseBPort(m, c)
		case BMonastery:
			xseBTemple(m, c)
		case BUniversity:
			xseBResearch(m, c)
		case BSiege:
			xseBHeavy(m, c)
		case BCastle:
			xseBFort(m, c)
		case BTower:
			xseBSentry(m, c)
		case BWonder:
			xseBMonument(m, c)
		case BAirbase:
			xseBAir(m, c)
		case BNursery:
			xseBNursery(m, c)
		case BDefInf, BDefVeh, BDefAir:
			xseBTurret(m, k, c)
		case BSpecA:
			xseBPower(m, c)
		default:
			return prev != nil && prev(m, k, c)
		}
		return true
	}
}

func pvInit206() {
	pvHDWall["bronzex"] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
		return xseWallMesh(1, pc, mask, fort)
	}
	pvHDWall["obsidianguild"] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
		return xseWallMesh(2, pc, mask, fort)
	}
	pvHDGate["bronzex"] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
		return xseGateMesh(1, pc, axis, open, fort)
	}
	pvHDGate["obsidianguild"] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
		return xseGateMesh(2, pc, axis, open, fort)
	}
}

func pvInit209() {
	prev := pvHDBld["bronzex"]
	pvHDBld["bronzex"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BHouse:
			xseZHouse(m, c)
		case BLumber:
			xseZCarbon(m, c)
		case BMining:
			xseZOre(m, c)
		case BMill:
			xseZFood(m, c)
		case BFarm:
			xseZFarm(m, c)
		case BDock:
			xseZDock(m, c)
		case BStable:
			xseZMech(m, c)
		case BBlacksmith:
			xseZWar(m, c)
		case BMarket:
			xseZPort(m, c)
		case BMonastery:
			xseZTemple(m, c)
		case BUniversity:
			xseZResearch(m, c)
		case BSiege:
			xseZHeavy(m, c)
		case BCastle:
			xseZFort(m, c)
		case BTower:
			xseZSentry(m, c)
		case BWonder:
			xseZMonument(m, c)
		case BAirbase:
			xseZAir(m, c)
		case BNursery:
			xseZNursery(m, c)
		case BDefInf, BDefVeh, BDefAir:
			xseZTurret(m, k, c)
		case BSpecA:
			xseZPower(m, c)
		default:
			return prev != nil && prev(m, k, c)
		}
		return true
	}
	arbWrapAll()
}

func pvInit251() {
	prevG := pvHDBld["guard"]
	pvHDBld["guard"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		if ardBld(m, k, c) {
			return true
		}
		if xwgGuardBld(m, k, c) {
			return true
		}
		return prevG != nil && prevG(m, k, c)
	}
	prevS := pvHDBld["eltha"]
	pvHDBld["eltha"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		if ardBld(m, k, c) {
			return true
		}
		if xwgSisBld(m, k, c) {
			return true
		}
		return prevS != nil && prevS(m, k, c)
	}
}

func pvInit252() {
	pvHDWall["guard"] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
		return xwgWallMesh(f, pc, mask, fort, false)
	}
	pvHDWall["eltha"] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
		return xwgWallMesh(f, pc, mask, fort, true)
	}
	pvHDGate["guard"] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
		return xwgGateMesh(f, pc, axis, open, fort, false)
	}
	pvHDGate["eltha"] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
		return xwgGateMesh(f, pc, axis, open, fort, true)
	}
}

func pvInit253() {
	for _, key := range []string{"ironcohort", "krasia"} {
		prev := pvHDBld[key]
		pvHDBld[key] = func(m *Mesh, k BKind, c *SFBCtx) bool {
			if ardBld(m, k, c) {
				return true
			}
			if xwmBld(m, k, c) {
				return true
			}
			return prev != nil && prev(m, k, c)
		}
	}
}

func pvInit261() {
	for _, k := range []string{"ironcohort", "krasia"} {
		pvHDWall[k] = xwmWallMesh
		pvHDGate[k] = xwmGateMesh
	}
}

func pvInit278() {
	prev := pvHDBld["barbarians"]
	pvHDBld["barbarians"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		switch k {
		case BHouse:
			xwoOkWarcryBanner(m, c)
		case BLumber:
			xwoOkScrapPile(m, c)
		case BMining:
			xwoOkListen(m, c)
		case BMill:
			xwoOkGrubButcher(m, c)
		case BFarm:
			xwoOkGrubFarm(m, c)
		case BDock:
			xwoOkDock(m, c)
		case BStable:
			xwoOkMekShop(m, c)
		case BBlacksmith:
			xwoOkPileOGuns(m, c)
		default:
			return xwoOkBld2(m, k, c) || (prev != nil && prev(m, k, c))
		}
		return true
	}
}

func pvInit282() {
	pvHDWall["barbarians"] = xwoOkWall
	pvHDGate["barbarians"] = xwoOkGate
}

func pvInit300() {
	for _, key := range []string{"ironcohort", "krasia"} {
		g10Bld(key, map[BKind]func(m *Mesh, c *SFBCtx){BMining: g10SMListenPost})
	}
}

func pvInit301() {
	g10Bld("bronzex", map[BKind]func(m *Mesh, c *SFBCtx){BDock: g10BrzDock})
	g10Bld("obsidianguild", map[BKind]func(m *Mesh, c *SFBCtx){BDock: g10BSDock})
	g10Bld("eva", map[BKind]func(m *Mesh, c *SFBCtx){BNursery: g10CorPen})
}

func pvInit304() {
	for _, k := range []string{"bronzex", "obsidianguild"} {
		key := k
		g10Bld(key, map[BKind]func(m *Mesh, c *SFBCtx){BDefInf: func(m *Mesh, c *SFBCtx) {
			g10TurPost(m, c, key)
		}, BDefAir: func(m *Mesh, c *SFBCtx) {
			g10TurAA(m, c, key)
		}})
	}
}

func pvInit305() {
	for _, k := range []string{"ironcohort", "krasia", "guard", "eltha"} {
		key := k
		g10Bld(key, map[BKind]func(m *Mesh, c *SFBCtx){BDefInf: func(m *Mesh, c *SFBCtx) {
			g10Tur2Post(m, c, key)
		}, BDefAir: func(m *Mesh, c *SFBCtx) {
			g10Tur2AA(m, c, key)
		}})
	}
}

func pvInit306() {
	for _, k := range []string{"capasia", "velokia", "eva", "columbia"} {
		key := k
		fns := map[BKind]func(m *Mesh, c *SFBCtx){BDefVeh: func(m *Mesh, c *SFBCtx) {
			g10Tur3Heavy(m, c, key)
		}, BDefAir: func(m *Mesh, c *SFBCtx) {
			g10Tur3AA(m, c, key)
		}}
		g10Bld(key, fns)
	}
}

func pvInit311() {
	defs := []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
		bonus               v21FactionBonus
	}{{"fwc_iron", "", "", "", SFPal{}, nil, v21FactionBonus{}}, {"fwc_atlantica", "", "", "", SFPal{}, nil, v21FactionBonus{}}, {"fwc_cavern", "", "", "", SFPal{}, nil, v21FactionBonus{}}, {"fwc_north", "", "", "", SFPal{}, nil, v21FactionBonus{}}}
	for _, d := range defs {
		f := &SFFaction{Key: d.key}
		pvHDBld[f.Key] = mavaBuilding
	}
}

func pvInit312() {
	for _, d := range []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
	}{{"fwc_aurelian", "", "", "", SFPal{}, nil}, {"fwc_veinguard", "", "", "", SFPal{}, nil}, {"fwc_transylvania", "", "", "", SFPal{}, nil}} {
		pvHDBld[d.key] = fwgBuilding
	}
}

func pvInit336() {
	pvHDBld["cw_allies"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		fn := raaBld[k]
		if fn == nil {
			return false
		}
		m.ZBuf = true
		fn(m, c)
		return true
	}
}

func pvInit341() {
	pvHDWall["cw_allies"] = raaWallMesh
	pvHDGate["cw_allies"] = raaGateMesh
}

func pvInit345() {
	pvHDBld["cw_panasia"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		if fn := raeBldFns[k]; fn != nil {
			fn(m, c)
			return true
		}
		return false
	}
}

func pvInit350() {
	pvHDWall["cw_panasia"] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
		if mask == 0 {
			mask = 5
		}
		m := NewMesh()
		m.Edges = true
		raeWall(m, pc, mask, fort)
		return m
	}
	pvHDGate["cw_panasia"] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
		m := NewMesh()
		m.Edges = true
		raeGate(m, pc, axis, open, fort)
		return m
	}
}

func pvInit353() {
	pvHDBld["cw_soviets"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		if fn := rasBldFns[k]; fn != nil {
			fn(m, c)
			return true
		}
		return false
	}
}

func pvInit359() {
	pvHDWall["cw_soviets"] = func(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
		if mask == 0 {
			mask = 5
		}
		m := NewMesh()
		m.Edges = true
		rasWallM(m, pc, mask, fort)
		return m
	}
	pvHDGate["cw_soviets"] = func(f *SFFaction, pc RGB, axis int, open, fort bool) *Mesh {
		m := NewMesh()
		m.Edges = true
		rasGateM(m, pc, axis, open, fort)
		return m
	}
}

func pvInit377() {
	for st, k := range []string{"stp_resistance", "stp_reconcorps", "stp_remnant"} {
		st := st
		pvStyleMesh[k] = func(m *Mesh, b BKind, c *SFBCtx) bool {
			return stpCBld(m, b, c, st)
		}
	}
}

func pvInit379() {
	pvStyleMesh["stp_bronzex"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		return stpDBld(m, k, c, stpDZ)
	}
	pvStyleMesh["stp_obsidianguild"] = func(m *Mesh, k BKind, c *SFBCtx) bool {
		return stpDBld(m, k, c, stpDB)
	}
}

func pvInit425() {
	for _, key := range []string{"fva_valentine", "fva_tribes"} {
		func(f *SFFaction) {
			pvBldMesh[f.Key] = v22FvaBuilding
			pvHDBld[f.Key] = v22FvaBuilding
			pvHDWall[f.Key] = v22FvaWall
			pvHDGate[f.Key] = v22FvaGate
		}(&SFFaction{Key: key})
	}
}

func pvInit426() {
	for _, d := range []struct {
		key, name, en string
		pal           SFPal
		build         func(*SFFaction)
	}{{"fva_valentine", "", "", SFPal{}, nil}, {"fva_tribes", "", "", SFPal{}, nil}} {
		f := &SFFaction{Key: d.key}
		pvHDBld[f.Key] = fvaAHBuildingMesh
	}
}

func pvInit437() {
	for i, k := range []string{"exu_ironcohort", "exu_guard", "exu_eltha", "exu_krasia"} {
		kind := i
		pvStyleMesh[k] = func(m *Mesh, b BKind, c *SFBCtx) bool {
			return exuIBld(m, b, c, exuIStyle(kind, c))
		}
	}
}

func pvInit445() {
	pvStyleMesh["exu_barbarians"] = exuWBrbBld
}

func pvInit447() {
	for _, d := range []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
	}{{"fhb_sect", "", "", "", SFPal{}, nil}, {"fhb_cults", "", "", "", SFPal{}, nil}, {"fhb_horned", "", "", "", SFPal{}, nil}} {
		f := &SFFaction{Key: d.key}
		pvHDBld[f.Key] = fwdBuilding
	}
}

func pvInit449() {
	for _, d := range []struct {
		key, name, en, desc string
		pal                 SFPal
		build               func(*SFFaction)
		bonus               v21FactionBonus
	}{{"fhb_wasteland", "", "", "", SFPal{}, nil, v21FactionBonus{}}, {"fhb_deep", "", "", "", SFPal{}, nil, v21FactionBonus{}}, {"fhb_orius", "", "", "", SFPal{}, nil, v21FactionBonus{}}} {
		f := &SFFaction{Key: d.key}
		pvHDBld[f.Key] = fhbwBuildingMesh
	}
}

func pvTables01() {
	xduBlds[BHouse] = xduWindTrap
	xduBlds[BLumber] = xduSilo
	xduBlds[BMining] = xduRefinery
	xduBlds[BMill] = xduWater
	xduBlds[BFarm] = xduFarm
	xduBlds[BDock] = xduDock
	xduBlds[BBarracks] = xduMilBase
	xduBlds[BStable] = xduFactory
	xduBlds[BSiege] = arcRypAnnex
	xduBlds[BAirbase] = arcCapHangar
	xduBlds[BBlacksmith] = xduRepair
	xduBlds[BMarket] = xduStarport
	xduBlds[BUniversity] = xduResearch
	xduBlds[BCastle] = arcCapPalace
	xduBlds[BTower] = xduOutpost
	xduBlds[BDefInf] = arcCapMGPost
	xduBlds[BDefVeh] = xduDefVeh
	xduBlds[BDefAir] = xduDefAir
	xduBlds[BSpecA] = arcCapCouncil
	xduBlds[BWonder] = xduWonder
	xgnIloBlds[BHouse] = xgnIloPower
	xgnIloBlds[BMining] = xgnIloRefinery
	xgnIloBlds[BMill] = xgnIloSilo
	xgnIloBlds[BLumber] = xgnIloCrane
	xgnIloBlds[BStable] = func(m *Mesh, c *SFBCtx) {
		xgnIloFactory(m, c, false)
	}
	xgnIloBlds[BSiege] = arcIloHeavyFactory
	xgnIloBlds[BAirbase] = xgnIloAirfield
	xgnIloBlds[BBlacksmith] = xgnIloArmory
	xgnIloBlds[BMarket] = xgnIloUplink
	xgnIloBlds[BUniversity] = xgnIloTech
	xgnIloBlds[BCastle] = xgnIloCmdPost
	xgnIloBlds[BTower] = xgnIloSonic
	xgnIloBlds[BDefInf] = xgnIloWatch
	xgnIloBlds[BDefVeh] = xgnIloGuardian
	xgnIloBlds[BDefAir] = xgnGDIAA
	xgnIloBlds[BFarm] = xgnIloFarm
	xgnIloBlds[BDock] = xgnIloDock
	xgnIloBlds[BWonder] = xgnIloIon
	xgnIloBlds[BNursery] = xgnIloPen
	xgnIloBlds[BSpecA] = xgnIloSubHQ
	xgnIloBlds[BSpecB] = xgnIloReclaim
	xduBlds[BNursery] = dupenModel
	raaBld[BTownCenter] = raaConYard
	raaBld[BHouse] = raaPowerPlant
	raaBld[BBarracks] = raaBarracks
	raaBld[BMining] = raaRefinery
	raaBld[BStable] = raaWarFactory
	raaBld[BAirbase] = raaAirCommand
	raaBld[BDock] = raaShipyard
	raaBld[BBlacksmith] = raaServiceDepot
	raaBld[BTech] = raaBattleLab
	raaBld[BUniversity] = raaSpySat
	raaBld[BLumber] = raaPurifier
	raaBld[BMill] = raaSupplyDepot
	raaBld[BFarm] = raaFarm
	raaBld[BNursery] = raaPen
	raaBld[BTower] = raaGapGen
	raaBld[BDefInf] = raaPillbox
	raaBld[BDefVeh] = raaPrismTower
	raaBld[BDefAir] = raaPatriot
	raaBld[BCastle] = raaGrandCannon
	raaBld[BSpecA] = raaChronosphere
	raaBld[BSpecB] = raaWeatherCtrl
	raaBld[BMarket] = raaRobotCtrl
	raaBld[BArchery] = raaBootCamp
	raaBld[BSiege] = raaArmorFac
	raaBld[BWonder] = raaLiberty
	raeBldFns[BTownCenter] = raeConYard
	raeBldFns[BHouse] = raePowerGen
	raeBldFns[BBarracks] = raeDojo
	raeBldFns[BStable] = raeMechaBay
	raeBldFns[BMining] = raeRefinery
	raeBldFns[BDock] = raeDocks
	raeBldFns[BBlacksmith] = raeMainframe
	raeBldFns[BLumber] = raeDepot
	raeBldFns[BMill] = raeStorehouse
	raeBldFns[BFarm] = raePaddy
	raeBldFns[BNursery] = raePen
	raeBldFns[BMarket] = raeHarbor
	raeBldFns[BTower] = raeBunkerBld
	raeBldFns[BDefInf] = func(m *Mesh, c *SFBCtx) {
		raeDefender(m, c, false)
	}
	raeBldFns[BDefAir] = func(m *Mesh, c *SFBCtx) {
		raeDefender(m, c, true)
	}
	raeBldFns[BDefVeh] = raeWaveTower
	raeBldFns[BUniversity] = raeNanoHive
	raeBldFns[BSpecA] = raeDecimator
	raeBldFns[BCastle] = raePalace
	raeBldFns[BWonder] = raeKeep
	rasBldFns[BTownCenter] = rasConYard
	rasBldFns[BHouse] = rasReactor
	rasBldFns[BBarracks] = rasBarracks
	rasBldFns[BMining] = rasRefinery
	rasBldFns[BStable] = func(m *Mesh, c *SFBCtx) {
		rasFactory(m, c, false)
	}
	rasBldFns[BSiege] = func(m *Mesh, c *SFBCtx) {
		rasFactory(m, c, true)
	}
	rasBldFns[BDefInf] = rasSentry
	rasBldFns[BDefVeh] = rasCoilDef
	rasBldFns[BDefAir] = rasFlakCannon
	rasBldFns[BTech] = rasRadar
	rasBldFns[BTower] = rasBunker
	rasBldFns[BSpecA] = rasIronCurtain
	rasBldFns[BSpecB] = rasSilo
	rasBldFns[BUniversity] = rasBattleLab
	rasBldFns[BBlacksmith] = rasDepot
	rasBldFns[BLumber] = rasIndustrial
	rasBldFns[BMill] = rasGrain
	rasBldFns[BFarm] = rasFarm
	rasBldFns[BNursery] = rasBarn
	rasBldFns[BDock] = rasDock
	rasBldFns[BMarket] = rasMarket
	rasBldFns[BMonastery] = rasCloning
	rasBldFns[BAirbase] = rasAirfield
	rasBldFns[BCastle] = rasKremlin
	rasBldFns[BWonder] = rasStBasil
	rasBldFns[BRANuclear] = func(m *Mesh, c *SFBCtx) {
		cc := *c
		cc.S = 2
		cc.K = BRANuclear
		rasReactor(m, &cc)
	}
	rasBldFns[BRAVacuum] = cwV17VacuumMesh
}

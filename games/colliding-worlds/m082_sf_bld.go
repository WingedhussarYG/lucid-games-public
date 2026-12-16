package main

var sfBldNames = map[BKind]string{
	BTownCenter: "시설", BHouse: "시설", BLumber: "시설", BMining: "시설", BMill: "시설",
	BFarm: "시설", BDock: "시설", BBarracks: "시설", BArchery: "시설", BStable: "시설", BBlacksmith: "시설",
	BMarket: "시설", BMonastery: "시설", BUniversity: "시설", BSiege: "시설", BCastle: "시설", BTower: "시설",
	BWonder: "시설", BPalisade: "시설", BPalGate: "시설", BWall: "시설", BGate: "시설",
	BAirbase: "시설", BNursery: "시설", BDefInf: "시설", BDefVeh: "시설", BDefAir: "시설",
	BSpecA: "시설", BSpecB: "시설",
	BTech:      "시설",
	BShieldGen: "시설", BPowerGen: "시설",
}

var sfBldDescs = map[BKind]string{
	BTownCenter: "시설",
	BHouse:      "시설",
	BLumber:     "시설",
	BMining:     "시설",
	BMill:       "시설",
	BFarm:       "시설",
	BDock:       "시설",
	BBarracks:   "시설",
	BArchery:    "시설",
	BStable:     "시설",
	BBlacksmith: "시설",
	BMarket:     "시설",
	BMonastery:  "시설",
	BUniversity: "시설",
	BSiege:      "시설",
	BCastle:     "시설",
	BTower:      "시설",
	BWonder:     "시설",
	BWall:       "시설",
	BGate:       "시설",
	BAirbase:    "시설",
	BNursery:    "시설",
	BDefInf:     "시설",
	BDefVeh:     "시설",
	BDefAir:     "시설",
	BSpecA:      "시설",
	BSpecB:      "시설",
	BTech:       "시설",
	BShieldGen:  "시설",
	BPowerGen:   "시설",
}

var sfOffByDefault = map[BKind]bool{BPalisade: true, BPalGate: true, BBombard: true, BFishTrap: true, BPasture: true,
	BFeitoria: true, BCaravanserai: true, BKrepost: true, BArchery: true, BSpecA: true, BSpecB: true, BMonastery: true, BTech: true,
	BShieldGen: true, BPowerGen: true}

var sfEcoMenu = []BKind{BHouse, BMill, BLumber, BMining, BFarm, BNursery, BDock, BTownCenter, BBlacksmith, BMarket, BMonastery, BUniversity, BTech, BWonder, BPowerGen, BRANuclear}
var sfMilMenu = []BKind{BBarracks, BArchery, BStable, BSiege, BAirbase, BCastle, BSpecA, BSpecB, BTower, BDefInf, BDefVeh, BDefAir, BWall, BGate, BShieldGen, BRAVacuum}

type SFBCtx struct {
	F                           *SFFaction
	K                           BKind
	PC                          RGB
	Age                         int
	S                           float64
	Main, Sec, Acc, Metal, Glow RGB
	Dark                        RGB
	Variant                     int
}

func sfBldData(k BKind) int { return bdefs[k].DataID }

func sfBldOK(f *SFFaction, k BKind) bool {
	if k == BRANuclear || k == BRAVacuum {
		return f.Key == "cw_soviets"
	}
	if f.NoBld[k] {
		return false
	}
	if k == BTech && f.BldName[BTech] != "" {
		return true
	}
	if k == BShieldGen || k == BPowerGen {
		return g6BldOK(f, k)
	}
	if sfOffByDefault[k] {
		for _, u := range f.Units {
			if u.Bld == k {
				return true
			}
		}
		return false
	}
	return true
}

func addSFBuildings() {
	mk := func(k BKind, name string, hp, atk, rng, rel, los float64, cost Cost, time float64, garrison int, arm [][2]int, atks [][2]int) {
		id := sfBldData(k)
		GD.Blds[id] = &BuildingData{ID: id, Name: name, Int: "SFB", Cost: cost, Time: time, HP: hp, Atk: atk, MA: 1, PA: 6, Rng: rng, Reload: rel,
			LOS: los, Garrison: garrison, Armors: arm, Attacks: atks, Desc: sfBldDescs[k]}
	}
	bArm := func(m, p int) [][2]int {
		return [][2]int{{clsMelee, m}, {clsPierce, p}, {clsBld, 0}, {clsBld2, 0}, {clsDefense, 0}}
	}
	mk(BRANuclear, "핵 원자로", 2200, 0, 0, 0, 7, Cost{W: 200, S: 250}, 70, 0, bArm(2, 9), nil)
	mk(BRAVacuum, "진공 붕괴 장치", 3600, 0, 0, 0, 8, Cost{W: 300, G: 300, S: 250}, 90, 0, bArm(3, 10), nil)
	mk(BAirbase, "공군 기지", 2100, 0, 0, 0, 6, Cost{W: 200}, 50, 0, bArm(1, 8), nil)
	mk(BNursery, "동물농장", 1200, 0, 0, 0, 5, Cost{W: 150}, 40, 10, bArm(0, 7), nil)
	mk(BDefInf, "대인 포탑", 800, 6, 7, 1.6, 9, Cost{W: 30, S: 100}, 60, 0, bArm(1, 8),
		[][2]int{{clsPierce, 6}, {clsInf, 7}, {clsMount, 2}})
	mk(BDefVeh, "대차량 포탑", 1300, 16, 8, 3.2, 10, Cost{W: 60, S: 175}, 75, 0, bArm(2, 9),
		[][2]int{{clsPierce, 16}, {clsHeavy, 22}, {clsMount, 10}, {clsShip, 10}, {clsSiege, 12}})
	mk(BDefAir, "대공 포탑", 900, 12, 9, 1.4, 11, Cost{W: 50, S: 125}, 60, 0, bArm(1, 7),
		[][2]int{{clsPierce, 12}, {clsAir, 20}})
	mk(BSpecA, "특수 생산 시설", 2600, 0, 0, 0, 7, Cost{W: 200, G: 150, S: 100}, 60, 0, bArm(2, 9), nil)
	mk(BSpecB, "고대 병기 시설", 3600, 0, 0, 0, 8, Cost{W: 300, G: 300, S: 250}, 90, 0, bArm(3, 10), nil)
	mk(BTech, "고급 기술 시설", 1800, 0, 0, 0, 6, Cost{W: 150, G: 150}, 55, 0, bArm(1, 8), nil)
	mk(BShieldGen, "실드 발생기", 1400, 0, 0, 0, 7, Cost{W: 60, G: 150, S: 125}, 60, 0, bArm(1, 8), nil)
	mk(BPowerGen, "발전기", 1100, 0, 0, 0, 5, Cost{S: 175}, 45, 0, bArm(1, 7), nil)
}

func sfBldShoots(k BKind) bool { return k == BDefInf || k == BDefVeh || k == BDefAir }

func sfBldAA(k BKind) int {
	switch k {
	case BDefAir:
		return 2
	case BCastle:
		return 1
	}
	return 0
}

func sfBldName(f *SFFaction, k BKind) string {
	if n, ok := f.BldName[k]; ok && !publicBldPlaceholder(n) {
		return n
	}
	if n, ok := publicStructureTitle(f, k); ok { // m757_public_bld_desc.go
		return n
	}
	if n, ok := sfBldNames[k]; ok {
		return n
	}
	return k.Name()
}

func sfBldDesc(f *SFFaction, k BKind) string {
	d, ok := f.BldDesc[k]
	if !ok {
		d = sfBldDescs[k]
	}
	return publicBldDesc(f, k, d, func(d string) string { // m757_public_bld_desc.go
		return g8DescMore(f, k, relicStoreDesc(k, g6DescMore(f, k, d)))
	})
}

func sfArtStyle(f *SFFaction) *ArtStyle {
	p := f.Pal
	return &ArtStyle{Key: "sf_" + f.Key, Name: f.Name, Wall: p.Main, Stone: p.Main, Wood: p.Dark, Roof: p.Sec, Roof2: p.Sec.Scale(0.85),
		Trim: p.Acc, Win: p.Glow.Scale(0.6), RoofK: RoofFlat, Pitch: 0.4, Skin: hexc(0xe0b090), Cloth: p.Sec, Pants: p.Dark, Helm: HelmNone,
		Metal: p.Metal, Tree: 0, WallM: MatMetal, StoneM: MatMetal, RoofM: MatMetal, Civ: "sf_" + f.Key, Accent: p.Acc, Tunic: p.Acc,
		Sail: p.Sec, Band: p.Acc}
}

func sfBCtx(f *SFFaction, k BKind, pc RGB, age, v int) *SFBCtx {
	p := f.Pal
	c := &SFBCtx{F: f, K: k, PC: pc, Age: age, S: float64(bdefs[k].Size), Main: p.Main, Sec: p.Sec, Acc: p.Acc, Metal: p.Metal, Glow: p.Glow, Dark: p.Dark, Variant: v}
	if c.Glow == (RGB{}) {
		c.Glow = hexc(0x80d0ff)
	}
	if c.Dark == (RGB{}) {
		c.Dark = p.Main.Scale(0.4)
	}
	return c
}

func sfBuildingMesh(k BKind, civ *CivData, pc RGB, age, v int) *Mesh {
	m := sfBuildingForm(k, civ, pc, age, v)
	if k == BDock && len(civ.SF.Units) > 0 {
		if dim, ok := publicDockDimensions(civ.SF.Units[0].ID, age); ok {
			publicFitDock(m, dim)
		}
	}
	return m
}

func sfBuildingForm(k BKind, civ *CivData, pc RGB, age, v int) *Mesh {
	f := civ.SF
	m := NewMesh()
	m.Edges = true
	m.SetMat(MatMetal)
	c := sfBCtx(f, k, pc, age, v)
	if periodBuilding41(m, k, c) {
		return m
	}
	if serniaBuilding(m, k, c) { // 세르니아 연방: drawn in code, fitted to its old footprint (m760_public_sernia_bld.go)
		return bldV1Apply(m, civ, "rts", int(k))
	}
	if !publicGrammarBuilding(m, k, c) && !portedBuilding(m, k, c) && !publicHDBuilding(m, k, c) && !publicCouncilBuilding(m, k, c) && !publicCityCenter(m, k, c) {
		publicSettlement(m, k, c)
	}
	easternWorks42(m, c)
	return bldV1Apply(publicFitStructure(m, civ, int(k), 'b', age == 3 && v == 0), civ, "rts", int(k)) // v1 structures: m753_bld_v1.go
}

var sfOnly = true

func sfBdata(f *SFFaction, k BKind) *BuildingData {
	if f.blds == nil {
		f.blds = map[BKind]*BuildingData{}
	}
	if d := f.blds[k]; d != nil {
		return d
	}
	src := GD.Blds[bdefs[k].DataID]
	if src == nil {
		return k.Data()
	}
	d := *src
	d.Name, d.Desc = sfBldName(f, k), sfBldDesc(f, k)
	if t, ok := f.BldTune[k]; ok {
		t(&d)
	}
	f.blds[k] = &d
	return &d
}

const (
	nurseryFood = 0.15
)

func (g *Game) nurseryTick(b *Ent, p *Player, dt float64) {
	n := len(b.Inside)
	if n == 0 {
		b.WorkT = 0
		return
	}
	p.Res[RFood] += nurseryFood * float64(n) * dt
	p.Gathered[RFood] += nurseryFood * float64(n) * dt

}

var sfHerdID int

func sfHerdUnit() int {
	if sfHerdID != 0 {
		return sfHerdID
	}
	id := sfStableUnitID("herd")
	ud := &UnitData{ID: id, Name: "가축", Int: "SHEEP", Cat: "herdable", HP: 7, Spd: 0.7, LOS: 2, Reload: 2, Cost: Cost{W: 35}, Time: 20,
		Armors: [][2]int{{clsMelee, 0}, {clsPierce, 0}}, Desc: "동물농장에서 기르는 가축. 일꾼이 잡으면 식량 100. 동물농장에 넣어 두면 식량이 조금씩 늡니다(최대 15마리, 번식하지 않음).", SFH: 1}
	GD.Units[id] = ud
	sfUnitByID[id] = &SFUnit{Key: "herd", Name: "항목", Role: RHerd, Bld: BNursery, H: 1, ID: id, U: ud}
	sfHerdID = id
	return id
}

func ternBK(c bool, a, b []BKind) []BKind {
	if c {
		return a
	}
	return b
}

func sfWallMesh(f *SFFaction, pc RGB, mask int, fort bool) *Mesh {
	if w := publicGrammarWall(f, pc, mask, fort); w != nil {
		return w
	}
	if w := portedWall(f, pc, mask, fort); w != nil {
		return w
	}
	return publicWall(f, pc, mask, fort)
}

func sfGateMesh(f *SFFaction, pc RGB, axis int, open bool, fort bool) *Mesh {
	if w := publicGrammarGate(f, pc, axis, open, fort); w != nil {
		return w
	}
	if w := portedGate(f, pc, axis, open, fort); w != nil {
		return w
	}
	return publicGate(f, pc, axis, open, fort)
}

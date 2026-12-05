package main

import (
	"math"
	"sort"
	"strings"
)

const (
	sfUnitBase = 50000
	sfBldBase  = 60000
	sfTechBase = 70000
)

type SFPal struct {
	Main, Sec, Acc, Metal, Glow, Dark RGB
}

type SFFaction struct {
	Key, Name, NameEn string
	Franchise         string
	Origin            string
	Pal               SFPal
	Style             string
	Type              string
	Desc              string
	Bonuses           []string
	BldName           map[BKind]string
	BldDesc           map[BKind]string
	NoBld             map[BKind]bool
	BldReq            map[BKind]BKind
	Supers            []SFSuper
	Techs             []SFTech
	AgeReq            map[int][]int

	AgeNames []string
	ProjCol  RGB
	Voice    SFVoice
	Units    []*SFUnit
	Worker   int
	Leader   int
	Scout    int
	ScoutKey string
	Herd     int
	Fisher   int
	Trader   int
	TradeSh  int
	Trans    int
	Build    func(f *SFFaction)
	BldTune  map[BKind]func(d *BuildingData)
	civ      *CivData
	blds     map[BKind]*BuildingData
	lines    []Line
	byKey    map[string]*SFUnit
}

type SFTech struct {
	ID       int
	Bld      BKind
	Age, Req int
	Name     string
	Desc     string
	Cost     Cost
	Time     float64
	Bonus    []string
}

type SFUnit struct {
	Key, Name, Desc string
	Role            Role
	Bld             BKind
	Age             int
	Line            string
	H               float64
	R               float64
	Pow             float64
	HP, Atk         float64
	Rng, Spd        float64
	Arm             [2]float64
	Cost            *Cost
	Time            float64
	Src             string
	Note            string
	AA              int
	Fly             bool
	Alt             float64
	Hero            bool
	Hover           bool
	Size            float64
	displaySize     float64
	NeedTech        bool
	NeedRelics      int
	Volley          int
	VolleyAt        float64
	VolleySpread    float64
	VolleyPts       sfXYZs
	VolleyLook      []int
	Blast           float64
	Heal            float64
	Proj            int
	ProjCol         RGB
	Bonus           [][2]int

	Tune      func(u *UnitData)
	Abilities []*SFAbility
	Dig       *SFDig
	ID        int
	U         *UnitData
	f         *SFFaction
}

type Role int

const (
	RWorker Role = iota
	RTrooper
	RHeavyInf
	RAntiArmor
	RAntiAir
	RSniper
	RMelee
	RElite
	RDuelist
	RCaster
	RMedic
	RScout
	RMounted
	RBeast
	RLightVeh
	RTank
	RWalker
	RAssault
	RSuper
	RArtillery
	RMobileAA
	RFighter
	RBomber
	RGunship
	RAirTrans
	RCapital
	RNavalLight
	RNaval
	RNavalHeavy
	RNavalAA
	RTransport
	RFisher
	RTrader
	RDetector
	RHero
	RLeader
	RHerd
	RSuicide
	RHarvester
	NumRoles
)

const (
	clsInf     = 1
	clsPierce  = 3
	clsMelee   = 4
	clsMount   = 8
	clsBld     = 11
	clsRanged  = 15
	clsShip    = 16
	clsSiege   = 20
	clsBld2    = 21
	clsCaster  = 25
	clsAir     = 40
	clsHeavy   = 41
	clsHero    = 42
	clsDefense = 43
)

type roleTmpl struct {
	cat                  string
	hp, atk, ma, pa      float64
	rng, minr, rel, spd  float64
	los, blast           float64
	cost                 Cost
	time                 float64
	aa                   int
	fly                  bool
	alt                  float64
	proj                 int
	bonus                [][2]int
	cls                  []int
	melee                bool
	h                    float64
	r                    float64
	garrison             int
	heal                 float64
	hero, convert, noAtk bool
}

var roleTmpls = [NumRoles]roleTmpl{
	RWorker:     {cat: "villager", hp: 25, atk: 3, pa: 1, rng: 0, rel: 2, spd: 0.8, los: 4, cost: Cost{F: 50}, time: 25, melee: true, cls: []int{clsInf}, h: 1, r: 0.2},
	RTrooper:    {cat: "archer", hp: 45, atk: 5, pa: 1, rng: 5, rel: 2, spd: 0.96, los: 7, cost: Cost{F: 35, G: 25}, time: 24, aa: 0, proj: 6, bonus: [][2]int{{clsInf, 1}}, cls: []int{clsInf, clsRanged}, h: 1, r: 0.2},
	RHeavyInf:   {cat: "archer", hp: 55, atk: 6, pa: 1, rng: 5, rel: 3, spd: 0.85, los: 7, blast: 0.5, cost: Cost{F: 50, G: 35}, time: 30, proj: 7, bonus: [][2]int{{clsInf, 3}, {clsBld2, 4}}, cls: []int{clsInf, clsRanged}, h: 1.05, r: 0.22},
	RAntiArmor:  {cat: "archer", hp: 50, atk: 4, pa: 2, rng: 5, rel: 3, spd: 0.9, los: 7, cost: Cost{F: 45, G: 40}, time: 28, proj: 7, bonus: [][2]int{{clsMount, 5}, {clsHeavy, 10}, {clsSiege, 6}}, cls: []int{clsInf, clsRanged}, h: 1.05, r: 0.22},
	RAntiAir:    {cat: "archer", hp: 45, atk: 3, pa: 1, rng: 6, rel: 2.5, spd: 0.92, los: 8, cost: Cost{F: 40, W: 35}, time: 26, aa: 1, proj: 7, bonus: [][2]int{{clsAir, 10}}, cls: []int{clsInf, clsRanged}, h: 1.05, r: 0.22},
	RSniper:     {cat: "archer", hp: 40, atk: 12, rng: 8, rel: 4, spd: 0.9, los: 10, cost: Cost{F: 55, G: 60}, time: 32, proj: 6, bonus: [][2]int{{clsInf, 10}}, cls: []int{clsInf, clsRanged}, h: 1, r: 0.2},
	RMelee:      {cat: "infantry", hp: 70, atk: 9, ma: 1, pa: 1, rel: 1.8, spd: 1.0, los: 5, cost: Cost{F: 60, G: 20}, time: 22, melee: true, bonus: [][2]int{{clsBld2, 3}}, cls: []int{clsInf}, h: 1, r: 0.22},
	RElite:      {cat: "archer", hp: 120, atk: 10, ma: 2, pa: 3, rng: 5, rel: 2, spd: 1.0, los: 8, cost: Cost{F: 90, G: 110}, time: 40, proj: 6, bonus: [][2]int{{clsInf, 4}, {clsBld2, 10}}, cls: []int{clsInf, clsRanged}, h: 1.05, r: 0.22},
	RDuelist:    {cat: "infantry", hp: 140, atk: 13, ma: 3, pa: 6, rel: 1.6, spd: 1.15, los: 7, cost: Cost{F: 80, G: 110}, time: 38, melee: true, aa: 0, bonus: [][2]int{{clsInf, 4}, {clsCaster, 10}}, cls: []int{clsInf, clsCaster}, h: 1, r: 0.22},
	RCaster:     {cat: "monk", hp: 60, atk: 0, rel: 2, spd: 0.8, los: 11, rng: 9, cost: Cost{G: 120}, time: 51, noAtk: true, convert: true, cls: []int{clsCaster}, h: 1, r: 0.2},
	RMedic:      {cat: "medic", hp: 50, atk: 0, pa: 2, spd: 0.95, los: 8, cost: Cost{F: 40, G: 40}, time: 30, noAtk: true, heal: 3, cls: []int{clsMount}, h: 0.8, r: 0.22},
	RScout:      {cat: "horsearcher", hp: 70, atk: 3, pa: 2, rng: 3, rel: 2, spd: 1.6, los: 10, cost: Cost{F: 60, W: 20}, time: 30, proj: 6, bonus: [][2]int{{clsCaster, 6}}, cls: []int{clsMount}, h: 1.0, r: 0.3},
	RMounted:    {cat: "horsearcher", hp: 95, atk: 6, ma: 1, pa: 1, rng: 3, rel: 2, spd: 1.45, los: 7, cost: Cost{F: 60, G: 60}, time: 32, proj: 6, bonus: [][2]int{{clsRanged, 3}, {clsSiege, 5}}, cls: []int{clsMount}, h: 1.4, r: 0.32},
	RBeast:      {cat: "cavalry", hp: 110, atk: 8, ma: 2, pa: 1, rel: 1.8, spd: 1.4, los: 5, cost: Cost{F: 70, G: 50}, time: 28, melee: true, bonus: [][2]int{{clsRanged, 3}}, cls: []int{clsMount}, h: 1.3, r: 0.34},
	RLightVeh:   {cat: "horsearcher", hp: 140, atk: 7, pa: 3, rng: 5, rel: 2, spd: 1.35, los: 8, cost: Cost{W: 60, G: 70}, time: 30, proj: 6, bonus: [][2]int{{clsInf, 3}}, cls: []int{clsMount}, h: 1.3, r: 0.4},
	RTank:       {cat: "vehicle", hp: 300, atk: 15, ma: 2, pa: 5, rng: 6, rel: 3, spd: 0.85, los: 8, cost: Cost{W: 110, G: 110, S: 30}, time: 40, proj: 7, bonus: [][2]int{{clsHeavy, 6}, {clsMount, 4}, {clsBld2, 6}}, cls: []int{clsHeavy}, h: 1.6, r: 0.6},
	RWalker:     {cat: "vehicle", hp: 200, atk: 10, ma: 1, pa: 3, rng: 5, rel: 2, spd: 0.95, los: 8, cost: Cost{W: 90, G: 80}, time: 35, proj: 6, bonus: [][2]int{{clsInf, 5}}, cls: []int{clsHeavy}, h: 2.2, r: 0.45},
	RAssault:    {cat: "vehicle", hp: 750, atk: 30, ma: 4, pa: 6, rng: 7, rel: 4, spd: 0.6, los: 10, cost: Cost{W: 250, G: 200, S: 100}, time: 70, proj: 7, bonus: [][2]int{{clsBld2, 30}, {clsHeavy, 10}}, cls: []int{clsHeavy}, h: 4, r: 1.0},
	RSuper:      {cat: "vehicle", hp: 2500, atk: 60, ma: 8, pa: 10, rng: 9, rel: 4, spd: 0.5, los: 12, blast: 1.2, cost: Cost{W: 600, G: 600, S: 400}, time: 150, proj: 7, bonus: [][2]int{{clsBld2, 80}, {clsHeavy, 25}}, cls: []int{clsHeavy, clsHero}, h: 7, r: 1.6},
	RArtillery:  {cat: "siege", hp: 120, atk: 35, pa: 4, rng: 11, minr: 3, rel: 6, spd: 0.65, los: 12, blast: 1.0, cost: Cost{W: 160, G: 120, S: 60}, time: 50, proj: 1, bonus: [][2]int{{clsBld2, 60}, {clsInf, 4}}, cls: []int{clsSiege, clsHeavy}, h: 1.5, r: 0.6},
	RMobileAA:   {cat: "vehicle", hp: 160, atk: 8, pa: 4, rng: 7, rel: 1.5, spd: 1.0, los: 10, cost: Cost{W: 80, G: 90}, time: 32, aa: 2, proj: 7, bonus: [][2]int{{clsAir, 14}}, cls: []int{clsHeavy}, h: 1.5, r: 0.5},
	RFighter:    {cat: "air", hp: 130, atk: 8, pa: 3, rng: 4, rel: 1.5, spd: 2.2, los: 9, cost: Cost{W: 80, G: 70}, time: 32, aa: 1, fly: true, alt: 1.8, proj: 6, bonus: [][2]int{{clsAir, 8}}, cls: []int{clsAir}, h: 1.6, r: 0.45},
	RBomber:     {cat: "air", hp: 200, atk: 30, pa: 3, rng: 1, rel: 4, spd: 1.5, los: 9, blast: 1.0, cost: Cost{W: 140, G: 110}, time: 45, aa: 0, fly: true, alt: 2.0, proj: 8, bonus: [][2]int{{clsBld2, 40}, {clsHeavy, 10}}, cls: []int{clsAir}, h: 2.0, r: 0.55},
	RGunship:    {cat: "air", hp: 220, atk: 12, pa: 4, rng: 5, rel: 2, spd: 1.5, los: 9, cost: Cost{W: 120, G: 120}, time: 40, aa: 0, fly: true, alt: 1.4, proj: 7, bonus: [][2]int{{clsHeavy, 8}, {clsMount, 6}}, cls: []int{clsAir}, h: 2.0, r: 0.6},
	RAirTrans:   {cat: "air", hp: 250, pa: 6, spd: 1.6, los: 8, cost: Cost{W: 150, G: 50}, time: 45, fly: true, alt: 1.7, noAtk: true, garrison: 8, cls: []int{clsAir}, h: 2.2, r: 0.7},
	RCapital:    {cat: "air", hp: 1500, atk: 25, ma: 3, pa: 6, rng: 7, rel: 1.6, spd: 0.75, los: 12, cost: Cost{W: 400, G: 400, S: 150}, time: 110, aa: 1, fly: true, alt: 2.6, proj: 6, bonus: [][2]int{{clsBld2, 15}}, cls: []int{clsAir, clsHeavy}, h: 4.5, r: 1.3},
	RNavalLight: {cat: "ship", hp: 120, atk: 6, pa: 6, rng: 6, rel: 3, spd: 1.43, los: 8, cost: Cost{W: 90, G: 30}, time: 36, proj: 6, bonus: [][2]int{{clsShip, 6}}, cls: []int{clsShip}, h: 2.2, r: 0.8},
	RNaval:      {cat: "ship", hp: 240, atk: 9, pa: 6, rng: 7, rel: 3, spd: 1.3, los: 9, cost: Cost{W: 120, G: 70}, time: 45, proj: 7, bonus: [][2]int{{clsShip, 9}, {clsBld2, 10}}, cls: []int{clsShip}, h: 2.8, r: 1.0},
	RNavalHeavy: {cat: "ship", hp: 420, atk: 40, pa: 8, rng: 13, minr: 3, rel: 8, spd: 1.0, los: 14, blast: 0.8, cost: Cost{W: 200, G: 150, S: 50}, time: 60, proj: 1, bonus: [][2]int{{clsBld2, 70}}, cls: []int{clsShip}, h: 3.4, r: 1.2},
	RNavalAA:    {cat: "ship", hp: 200, atk: 7, pa: 6, rng: 8, rel: 1.6, spd: 1.35, los: 11, cost: Cost{W: 110, G: 70}, time: 40, aa: 2, proj: 7, bonus: [][2]int{{clsAir, 14}}, cls: []int{clsShip}, h: 2.6, r: 1.0},
	RTransport:  {cat: "ship", hp: 150, pa: 8, spd: 1.46, los: 6, cost: Cost{W: 125}, time: 46, noAtk: true, garrison: 10, cls: []int{clsShip}, h: 2.4, r: 0.9},
	RFisher:     {cat: "ship", hp: 60, pa: 4, spd: 1.26, los: 5, cost: Cost{W: 75}, time: 40, noAtk: true, cls: []int{clsShip}, h: 1.8, r: 0.65},
	RTrader:     {cat: "other", hp: 70, spd: 1.0, los: 6, cost: Cost{W: 100, F: 50}, time: 50, noAtk: true, cls: []int{clsMount}, h: 1.2, r: 0.35},
	RDetector:   {cat: "air", hp: 120, pa: 2, spd: 1.4, los: 13, cost: Cost{W: 60, G: 80}, time: 30, fly: true, alt: 1.6, noAtk: true, cls: []int{clsAir}, h: 1.3, r: 0.4},
	RHero:       {cat: "infantry", hp: 500, atk: 22, ma: 4, pa: 6, rel: 1.5, spd: 1.2, los: 9, cost: Cost{F: 200, G: 250}, time: 60, melee: true, hero: true, bonus: [][2]int{{clsInf, 8}, {clsMount, 6}}, cls: []int{clsInf, clsHero}, h: 1.1, r: 0.24},
	RLeader:     {cat: "other", hp: 160, atk: 6, pa: 3, rng: 4, rel: 2, spd: 1.1, los: 8, cost: Cost{}, time: 0, proj: 6, cls: []int{clsInf, clsHero}, h: 1.05, r: 0.22},
	RHerd:       {cat: "herdable", hp: 7, spd: 0.7, los: 2, cost: Cost{W: 50}, time: 20, noAtk: true, cls: []int{}, h: 1, r: 0.25},
	RSuicide:    {cat: "infantry", hp: 40, atk: 200, rel: 1, spd: 1.2, los: 5, blast: 1.6, cost: Cost{F: 60, G: 60}, time: 25, melee: true, bonus: [][2]int{{clsBld2, 400}}, cls: []int{clsInf}, h: 0.9, r: 0.2},
	RHarvester:  {cat: "villager", hp: 300, pa: 4, spd: 0.7, los: 6, cost: Cost{W: 150, G: 100}, time: 45, noAtk: true, cls: []int{clsHeavy}, h: 2.2, r: 0.7},
}

const sfH = 0.8

var (
	sfDefs      []*SFFaction
	sfByKey     = map[string]*SFFaction{}
	sfUnitByID  = map[int]*SFUnit{}
	sfNextUnit  = sfUnitBase
	sfFranchise = []struct{ Key, Name string }{
		{"stp", "성간 조약"}, {"bdac", "국경 협정"}, {"ryp", "왕실 조약"},
		{"ith", "독립 전구"}, {"exu", "원정 연합"}, {"ffr", "원거리 개척지"},
		{"cw", "근대 전구"}, {"skyframe", "기동 연맹"}, {"badamaz", "대륙 연대"},
		{"fhb", "고원 협약"}, {"fwc", "서부 동맹"},
	}
)

func sfDefine(f *SFFaction) *SFFaction {
	row, found := publicFactionRecords[f.Key]
	if !found {
		panic("missing public faction: " + f.Key)
	}
	f.Name, f.NameEn, f.Origin = row.name, row.english, row.credit
	f.Type = row.name
	f.Desc = row.credit
	if lore, ok := publicFactionLore[f.Key]; ok {
		f.Desc = lore
	}
	f.AgeNames = nil
	sfDefs = append(sfDefs, f)
	sfByKey[f.Key] = f
	return f
}

func sfOf(c *CivData) *SFFaction {
	if c == nil {
		return nil
	}
	return c.SF
}

func (f *SFFaction) U(u SFUnit) *SFUnit {
	n := u
	n.f = f
	if f.byKey == nil {
		f.byKey = map[string]*SFUnit{}
	}
	if old := f.byKey[n.Key]; old != nil {
		panic("SF 유닛 키 중복: " + n.Key)
	}
	f.byKey[n.Key] = &n
	f.Units = append(f.Units, &n)
	return &n
}

func (f *SFFaction) ID(key string) int {
	if u := f.byKey[key]; u != nil {
		return u.ID
	}
	return 0
}

func sfRoleOf(u *UnitData) (Role, bool) {
	if s := sfUnitByID[u.ID]; s != nil {
		return s.Role, true
	}
	return 0, false
}

func addSFFactions() {
	addSFBuildings()
	addSFTechs()
	for _, f := range sfDefs {
		if f.Build != nil && len(f.Units) == 0 {
			sfBuildUnits(f)
		}
		v22FactionBonusText(f)
		publicProgression(f)
		addSFFactionTechs(f)
		g6FactionSetup(f)
		sfBuildFaction(f)
		publicRosterTitles(f)
	}
	addSFCheatUnits()
	sfInitDisplaySizes()
	sfFitAltitudes()
	stvSyncAlt()
	sfG7Assign()
	sfG9Assign()
	sfUnifyTraders()
	publicBossSummons()
	r24aKdauxHellspawnStats()
	publicAbilityTitles()
}

func sfBuildFaction(f *SFFaction) {
	publicStaffFortress(f)
	c := &CivData{Key: "sf_" + f.Key, Name: f.Name, DLC: f.Origin, Type: f.Type, Bonuses: f.Bonuses, Art: "sf_" + f.Key, SF: f}
	c.Team = v21TeamText(f)
	c.Wonder.Name = sfWonderName(f)
	c.unitSet, c.techSet, c.bldSet = map[int]bool{}, map[int]bool{}, map[int]bool{}
	f.civ = c
	styles[c.Art] = sfArtStyle(f)
	lineOrder := []string{}
	lines := map[string]*Line{}
	for _, su := range f.Units {
		if su.Bld == BCastle && !publicFortressUnit(su) {
			su.Bld = publicBranchFacility(f, su)
		}
		ud := sfMakeUnit(f, su)
		su.ID, su.U = ud.ID, ud
		GD.Units[ud.ID] = ud
		sfUnitByID[ud.ID] = su
		c.unitSet[ud.ID] = true
		switch su.Role {
		case RWorker:
			if f.Worker == 0 {
				f.Worker = ud.ID
			}
		case RLeader:
			f.Leader = ud.ID
			continue
		case RHerd:
			f.Herd = ud.ID
			continue
		case RFisher:
			f.Fisher = ud.ID
		case RTrader:
			if su.Bld == BDock {
				f.TradeSh = ud.ID
			} else {
				f.Trader = ud.ID
			}
		case RTransport:
			if f.Trans == 0 {
				f.Trans = ud.ID
			}
		}
		if zraV17MorphOnly(su.Key) || ith17MorphOnly[su.Key] {
			continue
		}
		key := su.Line
		if key == "" {
			key = su.Key
		}
		key = "sf:" + key
		l := lines[key]
		if l == nil {
			l = &Line{Key: key, Bld: su.Bld, Hero: su.Hero || su.Role == RHero}
			lines[key] = l
			lineOrder = append(lineOrder, key)
		}
		l.Tiers = append(l.Tiers, []int{ud.ID})
		l.Ages = append(l.Ages, su.Age)
		if len(l.Tiers) > 1 {

			c3 := ud.Cost.Scale(2.6)
			GD.Upgrades[ud.ID] = &UpgradeData{Cost: Cost{math.Round(c3.F), math.Round(c3.W), math.Round(c3.G), math.Round(c3.S)}, Time: math.Max(30, ud.Time*1.6)}
		}
	}
	f.Scout = sfStartingScout(f)

	herd := f.Herd
	if herd == 0 {
		herd = sfHerdUnit()
	}
	c.unitSet[herd] = true
	lines["sf:herd"] = &Line{Key: "sf:herd", Bld: BNursery, Tiers: [][]int{{herd}}, Ages: []int{0}}
	lineOrder = append(lineOrder, "sf:herd")
	for _, k := range lineOrder {
		f.lines = append(f.lines, *lines[k])
	}
	for id := range c.unitSet {
		c.Units = append(c.Units, id)
	}
	sort.Ints(c.Units)
	for k := BKind(0); k < NumBKinds; k++ {
		if sfBldOK(f, k) {
			c.bldSet[sfBldData(k)] = true
		}
	}
	for _, t := range sfTechDefs {
		c.techSet[t.ID] = true
	}
	for _, t := range f.Techs {
		c.techSet[t.ID] = true
	}
	for _, id := range ageTechs {
		c.techSet[id] = true
	}
	c.Index = len(GD.Civs)
	GD.Civs = append(GD.Civs, c)
	GD.CivByKey[c.Key] = c
}

func sfMakeUnit(f *SFFaction, su *SFUnit) *UnitData {
	t := roleTmpls[su.Role]
	id := sfStableUnitID(su.Key)
	pow := su.Pow
	if pow == 0 {
		pow = 1
	}
	h := su.H
	if h == 0 {
		h = t.h
	}
	su.H = h
	sz := sfSizeOf(su)
	hp := t.hp * pow
	if su.HP != 0 {
		hp = su.HP
	}
	atk := t.atk * math.Sqrt(pow)
	if su.Atk != 0 {
		atk = su.Atk
	}
	rng := t.rng
	if su.Rng != 0 {
		rng = su.Rng
	}
	spd := t.spd
	if su.Spd != 0 {
		spd = su.Spd
	}
	cost := t.cost.Scale(math.Pow(pow, 0.8))
	if su.Cost != nil {
		cost = *su.Cost
	}
	cost = Cost{math.Round(cost.F/5) * 5, math.Round(cost.W/5) * 5, math.Round(cost.G/5) * 5, math.Round(cost.S/5) * 5}
	tm := t.time * math.Pow(pow, 0.4)
	if su.Time != 0 {
		tm = su.Time
	}
	ma, pa := t.ma+su.Arm[0], t.pa+su.Arm[1]
	if pow > 1.5 {
		ma += math.Floor((pow - 1) * 0.8)
		pa += math.Floor((pow - 1) * 0.8)
	}
	ud := &UnitData{ID: id, Name: su.Name, Int: "SF_" + strings.ToUpper(su.Key), Cost: cost, Time: math.Round(tm), HP: math.Round(hp), Atk: math.Round(atk), MA: ma, PA: pa,
		Rng: rng, MinR: t.minr, Reload: t.rel, Spd: spd, LOS: math.Max(t.los, rng+2), Acc: 85, Blast: t.blast, Cat: t.cat, Desc: su.Desc}
	if su.Blast != 0 {
		ud.Blast = su.Blast
	}
	if t.noAtk && su.Atk == 0 {
		ud.Atk = 0
	} else if t.melee || ud.Rng < 1 {
		ud.Attacks = append(ud.Attacks, [2]int{clsMelee, int(ud.Atk)})
	} else {
		ud.Attacks = append(ud.Attacks, [2]int{clsPierce, int(ud.Atk)})
	}
	if ud.Atk > 0 {
		for _, b := range t.bonus {
			ud.Attacks = append(ud.Attacks, [2]int{b[0], int(math.Round(float64(b[1]) * math.Sqrt(pow)))})
		}
		ud.Attacks = append(ud.Attacks, su.Bonus...)
	}
	ud.Armors = [][2]int{{clsMelee, int(ma)}, {clsPierce, int(pa)}}
	for _, cl := range t.cls {
		ud.Armors = append(ud.Armors, [2]int{cl, 0})
	}
	ud.Fly = t.fly || su.Fly
	ud.AA = t.aa
	if su.AA != 0 {
		ud.AA = su.AA
	}
	if su.AA < 0 {
		ud.AA = t.aa
	}
	ud.Alt = t.alt
	if su.Alt != 0 {
		ud.Alt = su.Alt
	}
	if ud.Fly && ud.Alt == 0 {
		ud.Alt = 1.6
	}
	ud.SFH = h * sz
	ud.Radius = su.R
	if ud.Radius == 0 {
		ud.Radius = math.Max(t.r, math.Min(1.8, 0.2*math.Sqrt(h)*ternF(h > 1.3, 1.2, 1)))
		if t.r > 0 && h > t.h {
			ud.Radius = math.Min(2.0, t.r*math.Sqrt(h/t.h))
		}
	}
	if sz != 1 && su.R == 0 {
		ud.Radius = math.Min(math.Max(ud.Radius, 2.4), ud.Radius*sz)
	}
	ud.Heal = t.heal
	if su.Heal != 0 {
		ud.Heal = su.Heal
	}
	ud.Proj = t.proj
	if su.Proj != 0 {
		ud.Proj = su.Proj
	}
	ud.ProjCol = f.ProjCol
	if su.ProjCol != (RGB{}) {
		ud.ProjCol = su.ProjCol
	}
	if ud.ProjCol == (RGB{}) {
		ud.ProjCol = hexc(0xff4030)
	}
	ud.Garrison = t.garrison
	ud.FacKey = f.Key

	switch su.Role {
	case RFisher:
		ud.Int = "h_fishing_skiff"
	case RTrader:
		ud.Int = ternS(su.Bld == BDock, "h_merchant_sailer", "h_trade_wagon")
	case RTransport:
		ud.Int = "h_troop_ferry"
	case RHerd:
		ud.Int = "SHEEP"
	}
	if su.Tune != nil {
		su.Tune(ud)
	}
	return ud
}

func sfLines(f *SFFaction) []Line { return f.lines }

func workerID(c *CivData) int {
	if f := sfOf(c); f != nil && f.Worker != 0 {
		return f.Worker
	}
	return 83
}

func sfStartingScoutOK(su *SFUnit) bool {
	if r24bScoutPick(su) {
		return true
	}
	return su != nil && su.U != nil && su.U.Spd > 0 && !su.U.Fly && su.U.Cat != "ship" &&
		su.Age == 0 && !su.Hero && su.Role != RHero && su.Role != RLeader &&
		su.Bld >= 0 && su.Bld < NumBKinds && !ith17MorphOnly[su.Key] && !zraV17MorphOnly(su.Key)
}

func sfStartingScout(f *SFFaction) int {
	if su := f.byKey[f.ScoutKey]; sfStartingScoutOK(su) {
		return su.ID
	}
	for _, su := range f.Units {
		if su.Role == RScout && sfStartingScoutOK(su) {
			return su.ID
		}
	}
	return f.Worker
}

var sfAgeNames = []string{"기술 레벨 1", "기술 레벨 2", "기술 레벨 3", "기술 레벨 4"}

func sfAgeName(f *SFFaction, a int) string {
	if len(f.AgeNames) == 4 {
		return f.AgeNames[a]
	}
	return sfAgeNames[a]
}

func sfCivs() []*CivData {
	var out []*CivData
	for _, fr := range sfFranchise {
		for _, f := range sfDefs {
			if f.Franchise == fr.Key && f.civ != nil {
				out = append(out, f.civ)
			}
		}
	}
	return append(out, modAddedCivs()...) // factions user mods added (m734_mods.go)
}

func sfFranchiseName(k string) string {
	for _, fr := range sfFranchise {
		if fr.Key == k {
			return fr.Name
		}
	}
	return k
}

func sfWonderName(f *SFFaction) string {
	if f.Key == "empire" {
		return "제국 성궁"
	}
	if n, ok := f.BldName[BWonder]; ok {
		return n
	}
	return f.Name + " 기념물"
}

func sfSubst(c *CivData, uid int) int {
	f := sfOf(c)
	if f == nil {
		return uid
	}
	pick := func(id int) int {
		if id != 0 {
			return id
		}
		return uid
	}
	switch uid {
	case 83:
		return pick(f.Worker)
	case 448, 751:
		return pick(f.Scout)
	case kingUnitID:
		return pick(f.Leader)
	case 13:
		return pick(f.Fisher)
	case 128:
		return pick(f.Trader)
	case 17:
		return pick(f.TradeSh)
	case 545:
		return pick(f.Trans)
	}
	return uid
}

var sfDefaultMap = "arabia"

func sfDefaultCiv(i int) string {
	cs := sfCivs()
	if len(cs) == 0 {
		return "Britons"
	}
	return cs[i%len(cs)].Key
}

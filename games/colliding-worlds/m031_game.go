package main

import (
	"fmt"
	"math"
	"math/rand"
)

type EType uint8

const (
	EUnit EType = iota
	EBuilding
	ENature
)

type Order uint8

const (
	OIdle Order = iota
	OMove
	OAttack
	OAttackMove
	OGather
	OReturn
	OBuild
	OHeal
	OConvert
	OPickRelic
	ODeliverRelic
	OGarrison
	OUnload
	OTrade
	OAttackGround
)

type QItem struct {
	Unit int
	Tech int
	Line string
	Prog float64
	Cost Cost
	Hero bool
}

type Stats struct {
	HP, Atk, MA, PA, Rng, MinR, Reload, Spd, LOS, Acc, Blast float64
	Attacks                                                  map[int]float64
	Armors                                                   map[int]float64
	Regen                                                    float64
	Trample                                                  float64
	ExtraProj                                                int
	Carry                                                    float64
	Work                                                     float64
	ConvRes                                                  float64
	Shield                                                   float64
}

type Ent struct {
	game             *Game
	V17Other         *V17OtherEnt
	MobileBld        *V21MobileBldState
	GroundX, GroundY float64
	ID               int
	T                EType
	Owner            int
	U                *UnitData
	BK               BKind
	NK               NatKind
	X, Y             float64
	Size             int
	FW               int
	FH               int
	Locked           bool
	noPath           bool
	sndT             float64
	Stand            bool
	AutoTgt          bool
	stuckT           float64
	land             float64
	HP               float64
	St               *Stats
	Dead             bool
	DeadT            float64

	Path    []Pt
	PathI   int
	GoalX   float64
	GoalY   float64
	Dir     float64
	Moving  bool
	Anim    int
	AnimT   float64
	RepathT float64
	chaseID int
	Stuck   float64

	Ord        Order
	Tgt        int
	TgtX, TgtY float64
	Cool       float64
	Queue      []Order
	Task       ResKind
	Carry      float64
	CarryK     ResKind
	LastRes    int
	WorkT      float64
	ConvT      float64
	FaithT     float64
	HasRelic   bool
	Expire     float64
	BuffT      float64
	BuffMul    float64
	StunT      float64
	Packed     bool
	PackT      float64
	PackDir    int8
	FormSpd    float64
	Hero       bool
	King       bool
	CheatUnit  string
	Garrison   []int
	In         int
	Inside     []int
	Label      string
	Boost      float64
	BurnT      float64
	BurnDPS    float64
	BurnBy     int
	Shield     float64
	HitT       float64
	g6         uint8
	shT        float64

	Built    bool
	Progress float64
	Builders int
	builders int
	BQueue   []QItem
	Rally    bool
	RX, RY   float64
	FoodLeft float64
	FarmerID int
	Farmer2  int
	AutoRe   bool

	THome int
	TAway int
	Age   int

	Amount float64
	ResK   ResKind
	Var    int
	Prey   NatKind

	Sel bool

	Ab *AbState

	// 전술 전투: 분대 번호(0이면 분대 아님), 숙련도, 건물의 전술 역할, 퇴각 중
	Squad   int
	Vet     uint8
	TacRole uint8
	tacRet  bool
}

func (e *Ent) Alive() bool { return !e.Dead && e.HP > 0 }

func (e *Ent) CX() float64 {
	if e.T == EUnit {
		return e.X
	}
	return e.X + float64(e.fw())/2
}
func (e *Ent) CY() float64 {
	if e.T == EUnit {
		return e.Y
	}
	return e.Y + float64(e.fh())/2
}

func (e *Ent) IsVillager() bool { return e.T == EUnit && e.U.Cat == "villager" }
func (e *Ent) IsShip() bool     { return e.T == EUnit && e.U.Cat == "ship" }
func (e *Ent) IsMonk() bool {
	return e.T == EUnit && (e.U.Cat == "monk" || e.U.Int == "h_itinerant_cleric") && e.U.Int != "h_malkhazian_regiment"
}

func (e *Ent) CanCarryRelic() bool {
	if e.IsMonk() {
		return true
	}
	if e.T != EUnit || e.IsVillager() || sfUnitByID[e.U.ID] == nil || e.U.Fly {
		return false
	}
	switch e.U.Cat {
	case "infantry", "archer", "gunner":
		return true
	}
	return false
}

func (e *Ent) IsMilitary() bool {
	return e.T == EUnit && !e.IsVillager() && !e.IsMonk() && e.U.Cat != "herdable" && e.U.Int != "h_fishing_skiff" && e.U.Int != "h_trade_wagon" && e.U.Int != "h_merchant_sailer" && e.U.Int != "h_troop_ferry" && e.U.Int != "h_supply_cart"
}
func (e *Ent) Fisher() bool { return e.T == EUnit && e.U.Int == "h_fishing_skiff" }

func (e *Ent) IsMedic() bool {
	return e.T == EUnit && e.U != nil && e.U.Heal > 0 && (e.U.Cat == "medic" || v21SkyframeUnit(e.U))
}

func (e *Ent) Name() string {
	switch e.T {
	case EUnit:
		if e.Label != "" {
			return e.Label
		}
		if e.CheatUnit != "" {
			return e.CheatUnit
		}
		if e.King {
			return "왕"
		}
		return e.U.Name
	case EBuilding:
		if e.TacRole != 0 {
			return tacBldName(e)
		}
		if g := e.game; g != nil && e.Owner >= 0 && e.Owner < len(g.P) && g.P[e.Owner] != nil {
			return bldNameFor(g.P[e.Owner], e.BK)
		}
		return e.BK.Name()
	}
	if e.NK == NMonument && e.game != nil && e.game.Tac != nil {
		if n := tacPointName(e); n != "" {
			return n
		}
	}
	return sfNatName(e.NK)
}

var natNames = map[NatKind]string{NTree: "나무", NGold: "금광", NStone: "석재 광산", NBerry: "열매 덤불", NSheep: "양", NDeer: "사슴", NBoar: "멧돼지", NFish: "물고기", NRelic: "유물", NCarcass: "고기", NMonument: "기념비"}

func edgeDist(a, b *Ent) float64 {
	ax0, ay0, ax1, ay1 := bounds(a)
	bx0, by0, bx1, by1 := bounds(b)
	dx := math.Max(0, math.Max(bx0-ax1, ax0-bx1))
	dy := math.Max(0, math.Max(by0-ay1, ay0-by1))
	return math.Hypot(dx, dy)
}

func bounds(e *Ent) (float64, float64, float64, float64) {
	switch e.T {
	case EUnit:
		r := g9BoundR(e)
		return e.X - r, e.Y - r, e.X + r, e.Y + r
	case ENature:
		return e.X - 0.45, e.Y - 0.45, e.X + 0.45, e.Y + 0.45
	}
	return e.X, e.Y, e.X + float64(e.fw()), e.Y + float64(e.fh())
}

type Mod struct {
	Sel  func(u *UnitData) bool
	Stat string
	Mul  bool
	Val  float64
}

type Eco struct {
	Gather         [4]float64
	FarmFood       float64
	PastureAnimals int
	RepairSpeed    float64
	BuildSpeed     float64
	TrainSpeed     map[BKind]float64
	ResearchSpd    float64
	TechCost       float64
	BldCost        map[BKind]float64
	AgeCost        float64
	NoHouses       bool
	PopBonus       int
	RelicGold      float64
	FreeTechs      map[int]bool
	TradeFee       float64
	TradeSpd       float64
	HouseLimitUp   int
	FoodPerTick    float64
	GoldPerKill    float64
	LootPct        float64
	WoodGold       float64
	FarmGold       float64
	StoneGold      float64
	BerryWood      float64
	HuntBonus      float64
	CarryBonus     float64
	DropBonus      float64
	ShepherdMul    float64
	LumberMul      float64
	FishMul        float64
	BldHP          float64
	DefHP          float64
	TowerArrows    int
	CastleArrows   int
	TCArrows       int
	Instant        bool
	Invincible     bool
}

type Player struct {
	tac         bool // 전술 전투
	v21Team     *v21TeamBonusState
	ChurchRelic bool
	ID          int
	Name        string
	Civ         *CivData
	Color       RGB
	ColorIdx    int
	Team        int
	Res         [4]float64
	Pop         int
	PopCap      int
	PopMax      int
	Age         int
	Techs       map[int]bool
	Busy        map[int]bool
	Tier        map[string]int
	Human       bool
	AI          *AI
	Defeated    bool
	Explored    []bool
	Visible     []bool
	Mods        []Mod
	Eco         Eco
	cache       map[int]*Stats
	Kills       int
	Lost        int
	Gathered    [4]float64
	TradeGold   float64
	NoFarmRe    bool
	NoTrapRe    bool
	Score       float64

	Trained   int
	Built     int
	BldLost   int
	Razed     int
	KillValue float64
	TechCount int
	TechValue float64
	AgeT      [4]float64
	Hist      []Snap
	RevealAll bool
	NoFog     bool
	WonderT   float64
	RelicT    float64
	HillT     float64
	HeroMade  map[int]bool
	Price     [4]float64
	Diplomacy []int
	Cheats    map[string]bool
	SupT      map[string]float64
}

func (p *Player) Enemy(o int) bool {
	if o < 0 || o == p.ID {
		return false
	}

	if p.Diplomacy != nil && p.Diplomacy[o] != 0 {
		return false
	}
	return true
}

func (p *Player) invalidate() { p.cache = map[int]*Stats{} }

func (p *Player) Stats(u *UnitData) *Stats {
	if s, ok := p.cache[u.ID]; ok {
		return s
	}
	s := &Stats{HP: u.HP, Atk: u.Atk, MA: u.MA, PA: u.PA, Rng: u.Rng, MinR: u.MinR, Reload: u.Reload, Spd: u.Spd, LOS: u.LOS, Acc: u.Acc, Blast: u.Blast,
		Attacks: classMap(u.Attacks), Armors: classMap(u.Armors), Carry: 10, Work: 1}
	if s.Reload <= 0 {
		s.Reload = 2
	}
	if n := hwachaVolley(u); n > 0 {
		s.ExtraProj = n - 1
	}
	if su := sfUnitByID[u.ID]; su != nil && su.Volley > 1 {
		s.ExtraProj = su.Volley - 1
	}
	if u.Int == "h_counterweight_engine" || u.Int == "h_counterweight_engine_2" {
		tb := GD.Units[42]
		s.Atk, s.Rng, s.MinR, s.Reload, s.Attacks = tb.Atk, tb.Rng, tb.MinR, tb.Reload, classMap(tb.Attacks)
		s.Spd = GD.Units[331].Spd
	}
	for _, m := range p.Mods {
		if m.Sel != nil && !m.Sel(u) {
			continue
		}
		applyMod(s, m)
	}
	sfShieldSplit(p, s)
	p.cache[u.ID] = s
	return s
}

func applyMod(s *Stats, m Mod) {
	add := func(v *float64) {
		if m.Mul {
			*v *= m.Val
		} else {
			*v += m.Val
		}
	}
	switch m.Stat {
	case "hp":
		add(&s.HP)
	case "atk":
		add(&s.Atk)
		if _, ok := s.Attacks[4]; ok && s.Rng <= 1 {
			add2(s.Attacks, 4, m)
		} else if _, ok := s.Attacks[3]; ok {
			add2(s.Attacks, 3, m)
		} else if _, ok := s.Attacks[4]; ok {
			add2(s.Attacks, 4, m)
		}
	case "ma":
		add(&s.MA)
		add2(s.Armors, 4, m)
	case "pa":
		add(&s.PA)
		add2(s.Armors, 3, m)
	case "rng":
		add(&s.Rng)
		add(&s.LOS)
	case "reload":
		add(&s.Reload)
	case "spd":
		add(&s.Spd)
	case "los":
		add(&s.LOS)
	case "acc":
		add(&s.Acc)
	case "regen":
		add(&s.Regen)
	case "trample":
		add(&s.Trample)
	case "proj":
		s.ExtraProj += int(m.Val)
	case "carry":
		add(&s.Carry)
	case "work":
		add(&s.Work)
	case "convres":
		add(&s.ConvRes)
	case "blast":
		add(&s.Blast)
	default:
		if len(m.Stat) > 2 && m.Stat[:2] == "vs" {
			c := atoiSafe(m.Stat[2:])
			add2(s.Attacks, c, m)
		} else if len(m.Stat) > 3 && m.Stat[:3] == "arm" {
			c := atoiSafe(m.Stat[3:])
			if _, ok := s.Armors[c]; ok {
				add2(s.Armors, c, m)
			}
		}
	}
}

func add2(mp map[int]float64, k int, m Mod) {
	if m.Mul {
		mp[k] *= m.Val
	} else {
		mp[k] += m.Val
	}
}

func atoiSafe(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func (p *Player) UnitCost(u *UnitData) Cost {
	c := u.Cost
	for _, m := range p.Mods {
		if m.Stat != "cost" && m.Stat != "costg" && m.Stat != "costf" && m.Stat != "costw" {
			continue
		}
		if m.Sel != nil && !m.Sel(u) {
			continue
		}
		switch m.Stat {
		case "cost":
			c = c.Scale(m.Val)
		case "costg":
			c.G *= m.Val
		case "costf":
			c.F *= m.Val
		case "costw":
			c.W *= m.Val
		}
	}
	if p.tac {
		return tacSquadCost(p, u, c)
	}
	return Cost{math.Round(c.F), math.Round(c.W), math.Round(c.G), math.Round(c.S)}
}

func (p *Player) TrainTime(u *UnitData, bk BKind) float64 {
	t := u.Time
	for _, m := range p.Mods {
		if m.Stat == "time" && (m.Sel == nil || m.Sel(u)) {
			t *= m.Val
		}
	}
	if f, ok := p.Eco.TrainSpeed[bk]; ok && f > 0 {
		t /= f
	}
	return t
}

func (p *Player) BldCost(k BKind) Cost {
	if p.tac {
		if c, ok := tacBldCost[k]; ok {
			return c
		}
	}
	c := p.bdata(k).Cost
	if f, ok := p.Eco.BldCost[k]; ok {
		c = c.Scale(f)
	}
	return Cost{math.Round(c.F), math.Round(c.W), math.Round(c.G), math.Round(c.S)}
}

func (p *Player) CanAfford(c Cost) bool {
	return p.Res[0] >= c.F-1e-6 && p.Res[1] >= c.W-1e-6 && p.Res[2] >= c.G-1e-6 && p.Res[3] >= c.S-1e-6
}

func (p *Player) Pay(c Cost) bool {
	if !p.CanAfford(c) {
		return false
	}
	p.Res[0] -= c.F
	p.Res[1] -= c.W
	p.Res[2] -= c.G
	p.Res[3] -= c.S
	return true
}

func (p *Player) Refund(c Cost) {
	p.Res[0] += c.F
	p.Res[1] += c.W
	p.Res[2] += c.G
	p.Res[3] += c.S
}

type Projectile struct {
	Ground  bool
	X, Y, Z float64
	SX, SY  float64
	TX, TY  float64
	T, Dur  float64
	Tgt     int
	Owner   int
	St      *Stats
	Src     int
	SrcUnit int
	Kind    int
	Miss    bool
	Splash  float64
	Arc     float64
	Delay   float64
	Home    bool
	BurnDPS float64
	BurnDur float64
	Z0, TZ  float64
	Col     RGB
	Air     bool
	Look    int
}

type FX struct {
	X, Y, Z float64
	T, Dur  float64
	Kind    int
	Text    string
	Col     RGB
	DX, DY  float64
}

type Msg struct {
	Text string
	T    float64
	Col  RGB
}

type Settings struct {
	FactionFamily string
	Mode          string
	MapType       string
	MapSize       int
	Players       []PlayerSetup
	Difficulty    int
	StartRes      int
	StartAge      int
	PopLimit      int
	Speed         float64
	Reveal        int
	Treaty        float64
	Seed          int64
	Campaign      *Mission
	Turbo         bool
	Starts        []fpt
	AllTech       bool
	RandStart     bool
	Ancient       bool
	Sandbox       bool
}

type PlayerSetup struct {
	CivKey string
	Human  bool
	Team   int
	Color  int
}

type Game struct {
	Tac        *TacState // 전술 전투 상태(nil 이면 기존 모드)
	V17Other   V17OtherWorld
	cheatView  *V3
	specB      []*Ent
	S          Settings
	Map        *Map
	Kuli       []*Ent
	byID       map[int]*Ent
	reachC     map[int]*homeReach
	tradeReach map[[3]int]tradeReachMemo
	sfx        sfGameExt
	g6         sfG6State
	r24t       r24t2State
	nextID     int
	P          []*Player
	Human      int
	Time       float64
	Proj       []*Projectile
	Snd        []SndEv
	FX         []*FX
	TreeStumps []V21TreeStump
	Scorch     []Scorch `json:"-"`
	Sup        []*SupFX `json:"-"`
	ab         abWorld
	Msgs       []Msg
	rng        *rand.Rand
	mctx       *mapCtx
	Remains    []*Remain
	loading    bool
	grid       [][]int32
	visT       float64
	aiT        float64
	Over       bool
	Winner     int
	WinText    string
	ModNotice  string // 불러온 저장 파일의 모드가 꺼져 있다는 안내(m734_mods.go, 저장하지 않음)
	Paused     bool
	Hill       *Ent
	HillOwner  int
	relics     int
	megas      []megaObj
	storm      float64
	ModeT      float64
	Script     *Mission
	Flags      map[string]bool
	dirty      bool
	alertT     float64
	AlertX     float64
	AlertY     float64
}

func (p *Player) MarketBuy(r int) bool {
	if p.Price[r] == 0 {
		p.Price[r] = 100
	}
	cost := math.Round(p.Price[r] * 1.3)
	if p.Res[RGold] < cost {
		return false
	}
	p.Res[RGold] -= cost
	p.Res[r] += 100
	p.Price[r] = math.Min(9999, p.Price[r]+3)
	return true
}

func (p *Player) MarketSell(r int) bool {
	if p.Price[r] == 0 {
		p.Price[r] = 100
	}
	if p.Res[r] < 100 {
		return false
	}
	p.Res[r] -= 100
	p.Res[RGold] += math.Round(p.Price[r] * 0.7)
	p.Price[r] = math.Max(20, p.Price[r]-3)
	return true
}

func (g *Game) E(id int) *Ent {
	e := g.byID[id]
	if e == nil || e.Dead {
		return nil
	}
	return e
}

func (g *Game) msg(text string, col RGB) {
	g.Msgs = append(g.Msgs, Msg{Text: text, T: g.Time, Col: col})
	if len(g.Msgs) > 40 {
		g.Msgs = g.Msgs[len(g.Msgs)-40:]
	}
}

func (g *Game) newEnt(t EType, owner int) *Ent {
	g.nextID++
	e := &Ent{game: g, ID: g.nextID, T: t, Owner: owner, Tgt: 0, LastRes: 0, FarmerID: 0}
	g.Kuli = append(g.Kuli, e)
	g.byID[e.ID] = e
	g.dirty = true
	return e
}

func (g *Game) SpawnUnit(owner int, uid int, x, y float64) *Ent {
	if owner >= 0 && owner < len(g.P) {
		uid = sfSubst(g.P[owner].Civ, uid)
	}
	u := GD.Units[uid]
	if u == nil {
		return nil
	}
	e := g.newEnt(EUnit, owner)
	e.U = u
	e.X, e.Y = x, y
	p := g.P[owner]
	e.St = entStats(p, e)
	e.HP = e.St.HP
	e.Shield = e.St.Shield
	e.Dir = math.Pi * 0.25
	if u.Int == "h_counterweight_engine_2" {
		e.Packed = true
	}
	g.v17OtherStats(e)
	return e
}

func (g *Game) PlaceBuilding(owner int, k BKind, x, y int, built bool) *Ent {
	return g.PlaceBuildingA(owner, k, x, y, built, 0)
}

func (g *Game) PlaceBuildingA(owner int, k BKind, x, y int, built bool, axis int) *Ent {
	e := g.newEnt(EBuilding, owner)
	e.BK = k
	e.X, e.Y = float64(x), float64(y)
	e.Size = bdefs[k].Size
	e.FW, e.FH = footprint(k, axis)
	if sz := bldSize(g.P[owner].Civ, k); sz != e.Size {
		e.Size, e.FW, e.FH = sz, sz, sz
	}
	d := k.Data()
	e.St = buildingStats(g.P[owner], k)
	e.Built = built
	if built {
		e.HP = e.St.HP
		e.Shield = e.St.Shield
		e.Progress = 1
	} else {
		e.HP = 1
	}
	e.Age = g.P[owner].Age
	if !isFieldK(k) {
		g.occupy(e, true)
	}
	if isFarmK(k) {
		e.FoodLeft = fieldFood(g.P[owner], k)
	}
	if k == BFishTrap && built {
		e.FoodLeft = trapFood
	}
	if built {
		g.churchRelic(e)
	}
	_ = d
	return e
}

func buildingStats(p *Player, k BKind) *Stats {
	d := p.bdata(k)
	s := &Stats{HP: d.HP, Atk: d.Atk, MA: d.MA, PA: d.PA, Rng: d.Rng, MinR: d.MinR, Reload: d.Reload, LOS: d.LOS, Acc: 80,
		Attacks: classMap(d.Attacks), Armors: classMap(d.Armors)}
	if s.Reload <= 0 {
		s.Reload = 2
	}
	vr := civVariant(p.Civ, k)
	if k == BDock && vr == 0 {
		s.Atk = 0
		s.Attacks = map[int]float64{}
	}
	buildingTweaks(p, k, s)
	if k == BTower && vr == 0 {
		lv := 0
		if p.Techs[140] {
			lv = 1
			bd := GD.Blds[234]
			s.HP, s.Atk, s.MA, s.PA, s.Attacks = bd.HP, bd.Atk, bd.MA, bd.PA, classMap(bd.Attacks)
		}
		if p.Techs[63] {
			lv = 2
			bd := GD.Blds[235]
			s.HP, s.Atk, s.MA, s.PA, s.Attacks = bd.HP, bd.Atk, bd.MA, bd.PA, classMap(bd.Attacks)
		}
		_ = lv
	}
	switch k {
	case BTower:
		if p.Techs[608] {
			n := 1.0
			if p.Techs[63] {
				n = 3
			} else if p.Techs[140] {
				n = 2
			}
			s.Atk += n
			s.Attacks[3] += n
		}
		if p.Techs[380] {
			s.Attacks[16] += s.Atk * 1.25
		}
	case BCastle, BKrepost:
		if p.Techs[380] {
			s.Attacks[16] += 4
		}
	case BWall:
		if p.Techs[194] {
			bd := GD.Blds[155]
			s.HP, s.MA, s.PA, s.Armors = bd.HP, bd.MA, bd.PA, classMap(bd.Armors)
		}
	case BGate:
		if p.Techs[194] {
			s.HP *= 5.0 / 3
			s.Armors[11] += 4
			s.MA += 4
			s.PA += 4
		}
	}
	if p.Techs[322] && (k == BTownCenter || k == BTower || k == BCastle || k == BBombard || k == BKrepost) {
		s.MinR = 0
	}
	sfBuildingTweaks(p, k, s)
	sfCheatBldTweak(p, k, s)
	if p.Eco.BldHP != 0 {
		s.HP *= 1 + p.Eco.BldHP
	}
	for _, t := range []int{50, 51} {
		if p.Techs[t] {
			s.HP *= 1.1
			s.MA++
			s.PA++
			s.Armors[4]++
			s.Armors[3]++
		}
	}
	if (k == BTownCenter || k == BTower || k == BCastle || k == BKrepost || vr != 0) && s.Atk > 0 {
		for _, t := range []int{199, 200, 201} {
			if p.Techs[t] {
				s.Atk++
				s.Attacks[3]++
				s.Rng++
			}
		}
	}
	sfShieldSplit(p, s)
	return s
}

func (g *Game) occupy(e *Ent, on bool) {
	var v int32
	if on {
		v = int32(e.ID)
	}
	for y := int(e.Y); y < int(e.Y)+e.fh(); y++ {
		for x := int(e.X); x < int(e.X)+e.fw(); x++ {
			if g.Map.In(x, y) {
				if on || g.Map.Occ[g.Map.I(x, y)] == int32(e.ID) {
					g.Map.Occ[g.Map.I(x, y)] = v
				}
			}
		}
	}
	if e.T == EBuilding && isGateK(e.BK) {
		g.gateMark(e, on)
	}
}

func (g *Game) AddNature(k NatKind, x, y int, amount float64) *Ent {
	if !g.Map.In(x, y) || g.Map.Occ[g.Map.I(x, y)] != 0 {
		return nil
	}
	if k == NFish && voidMap() {
		return nil
	}
	e := g.newEnt(ENature, -1)
	e.NK = k
	e.X, e.Y = float64(x)+0.5, float64(y)+0.5
	e.Size = 1
	e.Amount = amount
	e.Var = g.rng.Intn(3)
	e.HP = 1
	switch k {
	case NTree:
		e.ResK = RWood
	case NGold:
		e.ResK = RGold
	case NStone:
		e.ResK = RStone
	default:
		e.ResK = RFood
	}
	switch k {
	case NSheep:
		e.HP = 7
	case NDeer:
		e.HP = 5
	case NBoar:
		e.HP = 75
	case NRelic, NFish, NCarcass:
	}
	if k != NFish && k != NSheep && k != NDeer && k != NBoar && k != NRelic && k != NCarcass {
		g.Map.Occ[g.Map.I(x, y)] = int32(e.ID)
	}
	return e
}

func ageNeedKinds(p *Player) []BKind {
	if p.Civ.SF != nil {
		return sfAgeNeedMerged(p.Civ.SF, map[int][]BKind{
			0: {BMill, BLumber, BMining, BBarracks, BDock, BNursery},
			1: {BStable, BBlacksmith, BMarket, BAirbase, BArchery},
			2: {BUniversity, BSiege, BMonastery, BSpecA},
		}[p.Age])
	}
	return map[int][]BKind{
		0: {BMill, BLumber, BMining, BBarracks, BDock},
		1: {BArchery, BStable, BBlacksmith, BMarket},
		2: {BUniversity, BSiege, BMonastery},
	}[p.Age]
}

func (g *Game) AgeReady(p *Player) (bool, string) {
	if p.Age >= 3 {
		return false, "최고 시대"
	}
	if miss := sfAgeReq(p); miss != "" {
		return false, fmt.Sprintf("%s 연구 필요", miss)
	}
	need := ageNeedKinds(p)
	have := map[BKind]bool{}
	castle := false
	for _, e := range g.Kuli {
		if e.T == EBuilding && e.Owner == p.ID && e.Built && !e.Dead {
			have[e.BK] = true
			if e.BK == BCastle {
				castle = true
			}
		}
	}
	n := 0
	for _, k := range need {
		if have[k] {
			n++
		}
	}
	if n >= 2 || (p.Age == 2 && castle) {
		return true, ""
	}
	names := ""
	for _, k := range need {
		if p.Civ.SF != nil && !p.Civ.HasBuilding(sfBldData(k)) {
			continue
		}
		if names != "" {
			names += ", "
		}
		names += bldNameFor(p, k)
	}
	return false, "다음 중 2개 필요: " + names
}

var ageTechs = [3]int{101, 102, 103}

type Snap struct {
	T             float64
	Pop, Vil, Mil int
	Score         float64
	Res           [4]float64
}

func (g *Game) ScoreParts(p *Player) (mil, ec, tech, soc float64) {
	mil = p.KillValue/10 + float64(p.Razed)*10
	ec = (p.Gathered[0] + p.Gathered[1] + p.Gathered[2] + p.Gathered[3]) / 10
	tech = p.TechValue / 10
	soc = float64(p.Age) * 100
	for _, e := range g.Kuli {
		if e.Dead || e.Owner != p.ID || e.T != EBuilding {
			continue
		}
		if e.BK == BWonder && e.Built {
			soc += 1000
		}
		if e.BK == BCastle && e.Built {
			soc += 50
		}
		if e.BK == BMonastery {
			soc += float64(len(e.Garrison)) * 50
		}
	}
	return
}

func (g *Game) ScoreOf(p *Player) float64 {
	a, b, c, d := g.ScoreParts(p)
	return math.Round(a + b + c + d)
}

func (g *Game) recordHistory() {
	for _, p := range g.P {
		s := Snap{T: g.Time, Score: g.ScoreOf(p), Res: p.Res}
		for _, e := range g.Kuli {
			if e.Dead || e.Owner != p.ID || e.T != EUnit || e.IsHerd() {
				continue
			}
			s.Pop++
			if e.IsVillager() {
				s.Vil++
			} else if e.IsMilitary() {
				s.Mil++
			}
		}
		p.Score = s.Score
		p.Hist = append(p.Hist, s)
	}
}

func (g *Game) setAge(p *Player, age int) {
	p.AgeT[clampi(age, 0, 3)] = g.Time
	p.Age = age
	p.invalidate()
	g.refreshStats(p)
	if p.ID == g.Human {
		g.sndAlert(sFanfare, p.ID)
		g.msg(p.AgeName(age)+"에 진입했습니다.", hexc(0xf0d070))
	} else {
		g.msg(p.Name+"("+p.Civ.Name+")이(가) "+p.AgeName(age)+"에 진입했습니다.", hexc(0xd0c0a0))
	}
	applyAgeBonuses(g, p)
	g.grantFreeTechs(p)
	g.ageBuildings(p)
}

func (g *Game) ageBuildings(p *Player) {
	for _, e := range g.Kuli {
		if (e.T == EBuilding || e.MobileBld != nil) && e.Owner == p.ID && !e.Dead {
			e.Age = p.Age
			g.v21MobileAge(e)
		}
	}
	g.dirty = true
}

func entStats(p *Player, e *Ent) *Stats {
	s := r24t2EthStats(p, e, entStatsBase(p, e))
	if e.Vet != 0 {
		return tacVetStats(e, s)
	}
	return s
}

func entStatsBase(p *Player, e *Ent) *Stats {
	if s := v21MobileStats(p, e); s != nil {
		return s
	}
	s := p.Stats(e.U)
	if e.Boost <= 1 {
		return s
	}
	c := *s
	c.Attacks, c.Armors = map[int]float64{}, map[int]float64{}
	for k, v := range s.Attacks {
		c.Attacks[k] = v * (1 + (e.Boost-1)*0.4)
	}
	for k, v := range s.Armors {
		c.Armors[k] = v + 2
	}
	c.HP *= e.Boost
	c.Shield *= e.Boost
	c.Atk *= 1 + (e.Boost-1)*0.4
	c.Regen += 20
	return &c
}

func (g *Game) grantFreeTechs(p *Player) {
	for id := range p.Eco.FreeTechs {
		if id > 0 {
			if p.Techs[id] || p.Busy[id] {
				continue
			}
			t := techByID[id]
			if t == nil || p.Age < t.Age || (t.Req != 0 && !p.Techs[t.Req]) {
				continue
			}
			g.researchDone(p, QItem{Tech: id})
			continue
		}
		uid := -id
		for _, l := range LinesFor(p.Civ) {
			for ti, tier := range l.Tiers {
				if tier[0] == uid && ti > 0 && p.Tier[l.Key] == ti-1 && p.Age >= l.Ages[ti] {
					g.researchDone(p, QItem{Tech: id, Line: l.Key})
				}
			}
		}
	}
}

func (g *Game) refreshStats(p *Player) {
	p.invalidate()
	for _, e := range g.Kuli {
		if e.Owner != p.ID || e.Dead {
			continue
		}
		var ns *Stats
		if e.T == EUnit {
			ns = entStats(p, e)
			ns = v20CombatPermanentStats(p, e, ns)
		} else if e.T == EBuilding {
			ns = buildingStats(p, e.BK)
			if e.TacRole != 0 {
				ns = tacBldStats(e, ns)
			}
		} else {
			continue
		}
		if e.St != nil && e.St.HP > 0 {
			e.HP = e.HP / e.St.HP * ns.HP
		}
		if e.St != nil && e.St.Shield > 0 {
			e.Shield = e.Shield / e.St.Shield * ns.Shield
		}
		e.St = ns
	}
}

func (g *Game) rebuildGrid() {
	n := g.Map.W * g.Map.H
	if len(g.grid) != n {
		g.grid = make([][]int32, n)
	}
	for i := range g.grid {
		g.grid[i] = g.grid[i][:0]
	}
	for _, e := range g.Kuli {
		if e.Dead || e.T == ENature || e.In != 0 {
			continue
		}
		if e.T == EUnit {
			x, y := int(e.X), int(e.Y)
			if g.Map.In(x, y) {
				i := g.Map.I(x, y)
				g.grid[i] = append(g.grid[i], int32(e.ID))
			}
		} else {
			for y := int(e.Y); y < int(e.Y)+e.fh(); y++ {
				for x := int(e.X); x < int(e.X)+e.fw(); x++ {
					if g.Map.In(x, y) {
						i := g.Map.I(x, y)
						g.grid[i] = append(g.grid[i], int32(e.ID))
					}
				}
			}
		}
	}
}

func (g *Game) near(x, y, r float64, f func(e *Ent) bool) {
	x0, y0 := int(x-r)-1, int(y-r)-1
	x1, y1 := int(x+r)+1, int(y+r)+1
	seen := map[int32]bool{}
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			if !g.Map.In(tx, ty) {
				continue
			}
			for _, id := range g.grid[g.Map.I(tx, ty)] {
				if seen[id] {
					continue
				}
				seen[id] = true
				e := g.byID[int(id)]
				if e == nil || e.Dead {
					continue
				}
				if f(e) {
					return
				}
			}
		}
	}
}

func (g *Game) updateVisibility() {
	for _, p := range g.P {
		if p.Visible == nil {
			p.Visible = make([]bool, g.Map.W*g.Map.H)
			p.Explored = make([]bool, g.Map.W*g.Map.H)
		}
		for i := range p.Visible {
			p.Visible[i] = p.NoFog
		}
		if p.RevealAll {
			for i := range p.Explored {
				p.Explored[i] = true
			}
		}
	}
	for _, e := range g.Kuli {
		if e.Dead || e.Owner < 0 || e.T == ENature {
			continue
		}
		p := g.P[e.Owner]
		los := 4.0
		if e.St != nil && e.St.LOS > 0 {
			los = e.St.LOS
		}
		if e.T == EBuilding && !e.Built {
			los = 2
		}
		cx, cy := e.CX(), e.CY()
		r := int(math.Ceil(los))
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if float64(dx*dx+dy*dy) > los*los+0.5 {
					continue
				}
				x, y := int(cx)+dx, int(cy)+dy
				if !g.Map.In(x, y) {
					continue
				}
				i := g.Map.I(x, y)
				p.Visible[i] = true
				p.Explored[i] = true

				for _, q := range g.P {
					if q.ID != p.ID && q.Team == p.Team && p.Team != 0 {
						if q.Visible != nil {
							q.Visible[i] = true
							q.Explored[i] = true
						}
					}
				}
			}
		}
	}
	g.abVisibility()
}

func (g *Game) VisibleTo(p *Player, e *Ent) bool {
	if e.Ab != nil && g.abHidden(p, e) {
		return false
	}
	if p.NoFog {
		return true
	}
	x, y := int(e.CX()), int(e.CY())
	if !g.Map.In(x, y) {
		return false
	}
	return p.Visible[g.Map.I(x, y)]
}

func (g *Game) count(owner int, f func(e *Ent) bool) int {
	n := 0
	for _, e := range g.Kuli {
		if !e.Dead && e.Owner == owner && f(e) {
			n++
		}
	}
	return n
}

func (g *Game) updatePop() {
	if g.Tac != nil {
		g.tacPop()
		return
	}
	for _, p := range g.P {
		p.Pop, p.PopCap = 0, 0
	}
	for _, e := range g.Kuli {
		if e.Dead || e.Owner < 0 {
			continue
		}
		p := g.P[e.Owner]
		if v21IsMobileProxy(e) {
			p.PopCap += bldPop(p.Civ, e.MobileBld.Kind)
		} else if e.T == EUnit {
			if e.U.Cat == "herdable" || e.Ab != nil && e.Ab.Illu || ith17NoPop(e) || v20BDACNoPop(e) {
				continue
			}
			if n := sfPopGive(e.U); n > 0 {
				p.PopCap += n
				continue
			}
			if e.U.Cat == "villager" && p.Civ.Key == "Bengalis" && p.Techs[834] {
				p.Pop++
				continue
			}
			p.Pop += unitPop(e.U)
		} else if e.T == EBuilding && e.Built {
			p.PopCap += bldPop(p.Civ, e.BK)
			if e.BK == BFeitoria {
				p.Pop += feitoriaPop
			}
		}
		for _, q := range e.BQueue {
			if q.Unit != 0 && q.Prog > 0 && sfPopGive(GD.Units[q.Unit]) == 0 {
				p.Pop += unitPop(GD.Units[q.Unit])
				break
			}
		}
	}
	for _, p := range g.P {
		if p.Eco.NoHouses {
			p.PopCap = p.PopMax
		}
		p.PopCap += p.Eco.PopBonus
		if p.PopCap > p.PopMax {
			p.PopCap = p.PopMax
		}
	}
}

func depthOf(e *Ent) float64 {
	if e.Flies() && !e.Dead {
		return e.X + e.Y + 1000
	}
	if e.T == EBuilding {
		s := float64(e.fw()+e.fh()) / 2
		if isFieldK(e.BK) {
			return e.X + e.Y - 100
		}
		if isGateK(e.BK) {

			return e.X + e.Y + float64(e.fw()+e.fh()-1)*0.5 + 0.9
		}
		return e.X + e.Y + s*0.9
	}
	return e.X + e.Y
}
